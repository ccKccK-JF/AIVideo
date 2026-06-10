import { useEffect, useRef, useState } from 'react';
import { Danmaku, fetchDanmakus, sendDanmaku, WS_HOST } from '../utils/api';
import { Send, Settings } from 'lucide-react';
import { motion } from 'framer-motion';
import { useStore } from '../store/useStore';

interface DanmakuOverlayProps {
  episodeId: number;
  currentTimeMs: number;
  isPlaying: boolean;
}

interface ActiveDanmaku extends Danmaku {
  uniqueId: string;
  top: number;
  speed: number;
}

export const DanmakuOverlay = ({ episodeId, currentTimeMs, isPlaying }: DanmakuOverlayProps) => {
  const { userId } = useStore();
  const [danmakus, setDanmakus] = useState<Danmaku[]>([]);
  const [activeDanmakus, setActiveDanmakus] = useState<ActiveDanmaku[]>([]);
  const [inputValue, setInputValue] = useState('');
  const [isInputVisible, setIsInputVisible] = useState(false);
  
  // Track loaded segments (e.g., every 30s)
  const loadedSegments = useRef<Set<number>>(new Set());
  const containerRef = useRef<HTMLDivElement>(null);
  
  // WebSocket connection for real-time danmaku
  const ws = useRef<WebSocket | null>(null);

  useEffect(() => {
    // Setup WebSocket
    const wsUrl = `${WS_HOST}/ws?episode_id=${episodeId}`;
    ws.current = new WebSocket(wsUrl);
    ws.current.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        if (data.type === 'danmaku_new') {
          const newD: Danmaku = {
            id: data.id,
            user_id: '',
            content: data.content,
            time_point_ms: data.time_point_ms,
            color: data.color,
            type: data.danmaku_type
          };
          if (Math.abs(data.time_point_ms - currentTimeMs) < 2000) {
            spawnDanmaku(newD);
          } else {
            setDanmakus(prev => [...prev, newD]);
          }
        }
      } catch (e) {
        console.error('Failed to parse websocket message:', e);
      }
    };
    return () => ws.current?.close();
  }, [episodeId]);

  // Load danmaku segments based on current time
  useEffect(() => {
    const segment = Math.floor(currentTimeMs / 30000); // 30s segments
    if (!loadedSegments.current.has(segment)) {
      loadedSegments.current.add(segment);
      fetchDanmakus(episodeId, segment * 30000, (segment + 1) * 30000)
        .then(res => {
          // 确保 res 是一个可迭代的数组
          if (Array.isArray(res)) {
            setDanmakus(prev => [...prev, ...res]);
          } else {
            console.warn('fetchDanmakus did not return an array:', res);
          }
        })
        .catch(console.error);
    }
  }, [currentTimeMs, episodeId]);

  // Spawn danmaku that should appear at current time
  useEffect(() => {
    if (!isPlaying) return;
    
    // Find danmakus that should appear in the last 200ms window
    const toSpawn = danmakus.filter(d => 
      d.time_point_ms <= currentTimeMs && 
      d.time_point_ms > currentTimeMs - 300 &&
      !activeDanmakus.some(ad => ad.id === d.id)
    );

    toSpawn.forEach(spawnDanmaku);
  }, [currentTimeMs, danmakus, isPlaying]);

  const spawnDanmaku = (d: Danmaku) => {
    const top = Math.floor(Math.random() * 60) + 10; // 10% to 70% from top
    const speed = Math.random() * 3 + 5; // 5-8 seconds duration
    
    const active: ActiveDanmaku = {
      ...d,
      uniqueId: `${d.id || Date.now()}-${Math.random()}`,
      top,
      speed
    };
    
    setActiveDanmakus(prev => [...prev, active]);
    
    // Remove after it finishes scrolling
    setTimeout(() => {
      setActiveDanmakus(prev => prev.filter(ad => ad.uniqueId !== active.uniqueId));
    }, speed * 1000);
  };

  const handleSend = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!inputValue.trim()) return;
    
    const newDanmaku: Danmaku = {
      user_id: userId,
      content: inputValue,
      time_point_ms: currentTimeMs,
      color: '#FFFFFF',
      type: 0
    };
    
    try {
      await sendDanmaku(episodeId, newDanmaku);
      setInputValue('');
      setIsInputVisible(false);
      // It will be echoed back via WebSocket or we can optimistically spawn it
      spawnDanmaku(newDanmaku);
    } catch (err) {
      console.error('Failed to send danmaku:', err);
    }
  };

  return (
    <div className="absolute inset-0 z-[45] pointer-events-none overflow-hidden" ref={containerRef}>
      {/* Danmaku Tracks */}
      {activeDanmakus.map(d => (
        <div
          key={d.uniqueId}
          className="absolute whitespace-nowrap font-bold text-lg drop-shadow-[0_2px_2px_rgba(0,0,0,0.8)] text-white"
          style={{
            top: `${d.top}%`,
            right: '-100%',
            color: d.color || '#FFF',
            animation: isPlaying ? `danmaku-scroll ${d.speed}s linear forwards` : 'none',
            animationPlayState: isPlaying ? 'running' : 'paused'
          }}
        >
          {d.content}
        </div>
      ))}

      {/* Input UI */}
      <div className="absolute bottom-6 left-4 right-20 pointer-events-auto">
        {!isInputVisible ? (
          <button 
            onClick={() => setIsInputVisible(true)}
            className="w-full bg-black/30 backdrop-blur-sm border border-white/20 text-white/70 py-2 px-4 rounded-full text-left text-sm"
          >
            发送弹幕一起互动...
          </button>
        ) : (
          <form onSubmit={handleSend} className="flex items-center gap-2">
            <input
              autoFocus
              type="text"
              value={inputValue}
              onChange={e => setInputValue(e.target.value)}
              onBlur={() => !inputValue && setIsInputVisible(false)}
              className="flex-1 bg-black/60 backdrop-blur-md border border-white/30 text-white py-2 px-4 rounded-full text-sm outline-none focus:border-rose-gold transition-colors"
              placeholder="发送弹幕..."
              maxLength={50}
            />
            <button 
              type="submit"
              className="p-2.5 bg-rose-gold rounded-full text-white hover:bg-rose-gold/90 transition-colors"
            >
              <Send className="w-4 h-4" />
            </button>
          </form>
        )}
      </div>
      
      <style>{`
        @keyframes danmaku-scroll {
          from { transform: translateX(0); }
          to { transform: translateX(calc(-100vw - 100%)); }
        }
      `}</style>
    </div>
  );
};
