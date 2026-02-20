package XServerContext

type contextKey int

const (
	RequestContextKey contextKey = iota
)

// RequestContextData is a struct that holds the context data for a request.
// Extend this to have structures for the context, but right now, YAGNI.
type RequestContextData struct {
	UserEmailAddress string
	RequestPath      string
}
