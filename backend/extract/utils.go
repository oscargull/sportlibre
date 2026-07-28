package extract

// ServerFormat is the standard JSON envelope returned by every API route.
type ServerFormat struct {
	Status  string      `json:"status"`
	Message interface{} `json:"data"`
}

// FormatMessage wraps data in the standard envelope. Mirrors safetwitch-backend.
func FormatMessage(data interface{}, ok bool) ServerFormat {
	if ok {
		return ServerFormat{Status: "ok", Message: data}
	}
	return ServerFormat{Status: "error", Message: data}
}
