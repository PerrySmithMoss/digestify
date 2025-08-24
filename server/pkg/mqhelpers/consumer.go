package mqhelpers

type HandlerFunc func(body []byte) error

type Consumer interface {
	Start(queue string, handler HandlerFunc) error
}
