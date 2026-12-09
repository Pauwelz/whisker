package contract

import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/Pauwelz/whisker/daemon/internal/whatsapp"
)

// A paired child that waits for its parent holds memory. These limits bound it: a parent comes within seconds of its child.
const (
	OrphanMaxAge   = 10 * time.Minute
	OrphanMaxCount = 64
	OrphanMaxBytes = 1 << 20 // of the child Messages as JSON: an inline thumbnail is the large part
)

// orphan is a live paired child that came before its parent. Its line is in the store.
type orphan struct {
	ev    whatsapp.MediaReplaced
	at    time.Time
	seq   uint64
	bytes int
}

// addOrphan keeps a child that arrived at the given time for its parent, then applies the limits.
func (s *session) addOrphan(ev whatsapp.MediaReplaced, arrived time.Time) {
	data, _ := json.Marshal(ev.Child) // a Message always marshals
	s.orphanSeq++
	s.orphans[messageKey(ev.Chat, ev.ID)] = orphan{ev: ev, at: arrived, seq: s.orphanSeq, bytes: len(data)}
	s.pruneOrphans()
}

// pruneOrphans drops the orphans that are no longer live, then the oldest until the count and byte limits hold.
func (s *session) pruneOrphans() {
	total := 0
	for key, o := range s.orphans {
		if !s.orphanLive(o) {
			delete(s.orphans, key)
			continue
		}
		total += o.bytes
	}
	for len(s.orphans) > OrphanMaxCount || total > OrphanMaxBytes {
		oldest := ""
		for key, o := range s.orphans {
			if oldest == "" || o.seq < s.orphans[oldest].seq {
				oldest = key
			}
		}
		total -= s.orphans[oldest].bytes
		delete(s.orphans, oldest)
	}
}

// orphanLive reports whether an orphan is younger than OrphanMaxAge and its child line still holds its Media.
// The store check covers every way a line goes: delete for me, clear, delete Chat, Disappearing Messages and revoke.
func (s *session) orphanLive(o orphan) bool {
	if Clock.Now().Sub(o.at) > OrphanMaxAge {
		return false
	}
	ref, err := s.chats.MediaOf(o.ev.Chat, o.ev.Child.Message.ID)
	return err == nil && bytes.Equal(ref.FileEncSHA256, o.ev.Media.FileEncSHA256)
}
