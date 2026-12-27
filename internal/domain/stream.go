package domain

// StreamEventName is the name of an event of the stream. It stands in the
// event line and never in the JSON of the data line.
type StreamEventName string

const (
	StreamEventNameSnapshot      StreamEventName = "snapshot"
	StreamEventNameRepo          StreamEventName = "repo"
	StreamEventNameRepoHealth    StreamEventName = "repo_health"
	StreamEventNameTask          StreamEventName = "task"
	StreamEventNameEscalation    StreamEventName = "escalation"
	StreamEventNameTimelineEvent StreamEventName = "timeline_event"
	StreamEventNameFreeze        StreamEventName = "freeze"
	StreamEventNameMetrics       StreamEventName = "metrics"
	StreamEventNameKeepAlive     StreamEventName = "keep_alive"
)

// StreamData is what one event of the stream carries: a whole entity, or the
// data of snapshot and keep_alive. Each type of data has one event name.
type StreamData interface {
	streamEventName() StreamEventName
}

func (Snapshot) streamEventName() StreamEventName  { return StreamEventNameSnapshot }
func (Repo) streamEventName() StreamEventName      { return StreamEventNameRepo }
func (TaskCard) streamEventName() StreamEventName  { return StreamEventNameTask }
func (KeepAlive) streamEventName() StreamEventName { return StreamEventNameKeepAlive }

// StreamEvent is one event of the stream, the pair of name and data. It is not
// a JSON value itself: the name goes into the event line, and the JSON of the
// data into the data line.
type StreamEvent struct {
	name StreamEventName
	data StreamData
}

// NewStreamEvent returns the event for data, under the name that belongs to
// its type.
//
// Pass a value, never a pointer or nil. A pointer compiles, but Data then
// returns the pointer, and a type switch on the value types skips it. Nil panics.
func NewStreamEvent(data StreamData) StreamEvent {
	return StreamEvent{name: data.streamEventName(), data: data}
}

// Name returns the text for the event line.
func (e StreamEvent) Name() StreamEventName { return e.name }

// Data returns the value whose JSON is the data line.
func (e StreamEvent) Data() StreamData { return e.data }

// KeepAlive tells a client that the connection works, and the time of the daemon.
type KeepAlive struct {
	ServerTime Timestamp `json:"serverTime"` // when the event was sent
}
