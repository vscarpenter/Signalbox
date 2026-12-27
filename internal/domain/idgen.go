package domain

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"sync"
	"uuid"

	"github.com/vscarpenter/Signalbox/internal/clock"
)

// The fixed bits of a version 7 UUID (RFC 9562), and the largest value of the
// 12 bits between them, which hold the counter.
const (
	uuidVersion = 0b0111
	uuidVariant = 0b10
	maxCounter  = 1<<12 - 1
)

// IDGenerator makes the ids of new entities. A daemon has one, and only the
// server makes ids: no request creates an entity under an id of its choice.
//
// Ids of one type from one generator sort as strings in the order they were
// made, also when the clock stands still or moves back. The methods may be
// called from several goroutines at once. They panic when the random source
// returns an error, which crypto/rand never does.
//
// uuid.NewV7 is not used, because it takes no clock and no random source. Its
// ids could not follow a manual clock or repeat from a seed.
type IDGenerator struct {
	clock  clock.Clock
	marker string // simulatedMarker or ""

	mu      sync.Mutex // guards random and the two fields below
	random  io.Reader
	milli   int64 // Unix milliseconds in the last id, -1 before the first
	counter int64 // the counter in the last id
}

// NewIDGenerator returns a generator that takes the time from c and random
// bytes from random. A nil random means crypto/rand. With simulated, every id
// carries the marker of simulate mode.
//
// The same random bytes and the same clock readings give the same ids.
func NewIDGenerator(c clock.Clock, random io.Reader, simulated bool) *IDGenerator {
	g := &IDGenerator{clock: c, random: random, milli: -1}
	if random == nil {
		g.random = rand.Reader
	}
	if simulated {
		g.marker = simulatedMarker
	}
	return g
}

func (g *IDGenerator) NewRepoID() RepoID             { return newID[RepoID](g) }
func (g *IDGenerator) NewTaskID() TaskID             { return newID[TaskID](g) }
func (g *IDGenerator) NewSessionID() SessionID       { return newID[SessionID](g) }
func (g *IDGenerator) NewCheckID() CheckID           { return newID[CheckID](g) }
func (g *IDGenerator) NewEscalationID() EscalationID { return newID[EscalationID](g) }
func (g *IDGenerator) NewHoldID() HoldID             { return newID[HoldID](g) }
func (g *IDGenerator) NewEventID() EventID           { return newID[EventID](g) }
func (g *IDGenerator) NewCommandID() CommandID       { return newID[CommandID](g) }

func newID[T entityID](g *IDGenerator) T {
	var none T
	return T(g.marker + none.prefix() + "_" + g.nextUUID().String())
}

// nextUUID writes the layout of version 7: 48 bits of Unix milliseconds, the
// version, the counter, the variant and 62 random bits.
func (g *IDGenerator) nextUUID() uuid.UUID {
	g.mu.Lock()
	defer g.mu.Unlock()
	var id uuid.UUID
	if _, err := io.ReadFull(g.random, id[8:]); err != nil {
		panic(fmt.Sprintf("domain: read random bytes for an id: %v", err))
	}
	g.advance()
	binary.BigEndian.PutUint64(id[:8], uint64(g.milli<<16|uuidVersion<<12|g.counter))
	id[8] = uuidVariant<<6 | id[8]&0x3f
	return id
}

// advance moves on to the time and counter of the next id. The time never
// falls. When the clock has not passed the last id, the counter rises instead,
// and when the counter is full, the time runs ahead of the clock.
func (g *IDGenerator) advance() {
	// The layout has no room for a time before 1970.
	now := max(g.clock.Now().UnixMilli(), 0)
	switch {
	case now > g.milli:
		g.milli, g.counter = now, 0
	case g.counter == maxCounter:
		g.milli, g.counter = g.milli+1, 0
	default:
		g.counter++
	}
}
