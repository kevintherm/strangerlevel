package realtime

import (
	"sync"
	"testing"

	"github.com/coder/websocket"

	"app/domain/stats"
)

// memoryCounter stands in for models.Stats.
type memoryCounter struct {
	mu     sync.Mutex
	counts map[string]int
}

func newMemoryCounter() *memoryCounter { return &memoryCounter{counts: map[string]int{}} }

func (c *memoryCounter) Add(name string, n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counts[name] += n
}

func (c *memoryCounter) get(name string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.counts[name]
}

func TestChatsAreCounted(t *testing.T) {
	h, base := testHub(t)
	count := h.count.(*memoryCounter)
	a, b := pair(t, base)

	b.ws.Close(websocket.StatusGoingAway, "tab closed")
	a.expect(TypeAway)
	b2 := dial(t, base, "device-b", "SG")
	b2.expect(TypeRoom)
	a.expect(TypeBack)

	a.send(Message{Type: TypeLeave})
	a.expect(TypeEnded)
	b2.expect(TypeEnded)

	for name, want := range map[string]int{
		stats.ChatsStarted: 1, stats.ChatsEnded: 1, stats.QuickSkips: 1,
		stats.AwayHeld: 1, stats.AwayBack: 1, "ended_at_lv1": 1, "length_under_1m": 1,
	} {
		if got := count.get(name); got != want {
			t.Errorf("%s = %d, want %d", name, got, want)
		}
	}
}
