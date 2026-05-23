package errcode

const (
	Success         = 200
	BadRequest      = 4000
	Unauthorized    = 4001
	NotFound        = 4004
	TooManyRequests = 4029
	ParamError      = 4010

	InternalServer = 5000
	DBError        = 5001
	RedisError     = 5002
	NetworkError   = 5003

	VideoNotFound        = 6001
	EpisodeNotFound      = 6002
	HighlightNotFound    = 6003
	InteractionDuplicate = 6004
	AIGCError            = 6005
)

var msgMap = map[int]string{
	Success:         "success",
	BadRequest:      "bad request",
	Unauthorized:    "unauthorized",
	NotFound:        "resource not found",
	TooManyRequests: "too many requests",
	ParamError:      "param error",

	InternalServer: "internal server error",
	DBError:        "database error",
	RedisError:     "redis error",
	NetworkError:   "network error",

	VideoNotFound:        "video not found",
	EpisodeNotFound:      "episode not found",
	HighlightNotFound:    "highlight not found",
	InteractionDuplicate: "duplicate interaction",
	AIGCError:            "aigc generation failed",
}

func GetMsg(code int) string {
	if v, ok := msgMap[code]; ok {
		return v
	}
	return "unknown error"
}
