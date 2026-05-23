package handler

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"shortvideo/pkg/logger"
	"shortvideo/pkg/utils"
	"go.uber.org/zap"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Hub struct {
	rooms map[string]map[*Client]bool
	mu    sync.RWMutex
	broadcast chan *BroadcastMsg
}

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
	roomID string
}

type BroadcastMsg struct {
	RoomID string
	Data   []byte
}

func NewHub() *Hub {
	h := &Hub{
		rooms:     make(map[string]map[*Client]bool),
		broadcast: make(chan *BroadcastMsg, 1024),
	}
	go h.run()
	return h
}

func (h *Hub) run() {
	defer utils.MustRecover()
	for msg := range h.broadcast {
		h.mu.RLock()
		clients, ok := h.rooms[msg.RoomID]
		if ok {
			for client := range clients {
				select {
				case client.send <- msg.Data:
				default:
					close(client.send)
					delete(clients, client)
				}
			}
		}
		h.mu.RUnlock()
	}
}

func (h *Hub) Subscribe(roomID string, client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.rooms[roomID]; !ok {
		h.rooms[roomID] = make(map[*Client]bool)
	}
	h.rooms[roomID][client] = true
}

func (h *Hub) Unsubscribe(roomID string, client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if clients, ok := h.rooms[roomID]; ok {
		delete(clients, client)
		if len(clients) == 0 {
			delete(h.rooms, roomID)
		}
	}
}

func (h *Hub) Broadcast(msg *BroadcastMsg) {
	h.broadcast <- msg
}

func (c *Client) readPump() {
	defer func() {
		c.hub.Unsubscribe(c.roomID, c)
		c.conn.Close()
	}()
	c.conn.SetReadLimit(512)
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})
	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			c.conn.WriteMessage(websocket.TextMessage, message)
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func WsHandler(hub *Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := utils.GenTraceID()
		log := logger.WithTraceID(traceID)
		episodeID := c.Query("episode_id")
		if episodeID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"code": 4000, "msg": "episode_id required"})
			return
		}
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			log.Error("ws upgrade failed", zap.Error(err))
			return
		}
		client := &Client{
			hub:    hub,
			conn:   conn,
			send:   make(chan []byte, 256),
			roomID: episodeID,
		}
		hub.Subscribe(episodeID, client)
		log.Info("new ws client connected", zap.String("episode_id", episodeID))
		go client.writePump()
		go client.readPump()
		select {}
	}
}
