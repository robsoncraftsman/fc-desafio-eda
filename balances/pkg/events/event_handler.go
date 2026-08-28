package events

type EventHandler interface {
	Handle(msg string) (error)
}