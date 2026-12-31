package whatsapp

import (
	"testing"

	"go.mau.fi/whatsmeow/types/events"
)

func TestPairCodeRefreshEvent(t *testing.T) {
	for _, manual := range []bool{false, true} {
		c := &Client{events: make(chan Event, 1)}
		c.handle(&events.PairCodeRefresh{ForceManualRefresh: manual})
		if len(c.events) != 1 {
			t.Fatalf("manual=%t: no event", manual)
		}
		if got := <-c.events; got != (PairCodeRefresh{Manual: manual}) {
			t.Errorf("event = %#v, want Manual %t", got, manual)
		}
	}
}
