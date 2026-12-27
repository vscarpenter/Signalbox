package stream

import "github.com/vscarpenter/Signalbox/internal/domain"

// entityKey says which entity an event carries.
type entityKey struct {
	event domain.StreamEventName
	id    string
}

// window is the time after a heartbeat event of an entity in which its next
// heartbeats are held back.
type window struct{}
