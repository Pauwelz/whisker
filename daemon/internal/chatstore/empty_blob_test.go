package chatstore_test

import (
	"testing"

	"github.com/Pauwelz/whisker/daemon/internal/chatstore"
	"github.com/Pauwelz/whisker/daemon/internal/media"
	"github.com/Pauwelz/whisker/daemon/internal/whatsapp"
)

// The driver binds a nil slice as NULL. Media without a key or a thumbnail must still be stored, on each path that writes it.
func TestMediaWithoutKeyOrThumbnailIsStored(t *testing.T) {
	s, _ := newStore(t)
	const chat = "a@s.whatsapp.net"
	bare := &whatsapp.Media{Kind: media.Image, Mime: "image/jpeg"}
	msg := whatsapp.Message{ID: "m1", Sender: chat, Time: 1, Media: bare}
	if _, _, err := s.PutLive(whatsapp.NewMessage{Chat: chat, Message: msg}, chatstore.LivePolicy{MediaState: chatstore.MediaNone}); err != nil {
		t.Fatalf("PutLive: %v", err)
	}
	if changed, err := s.ReplaceMedia(whatsapp.MediaReplaced{Chat: chat, ID: "m1", Sender: chat, Media: bare}, chatstore.MediaNone); err != nil || !changed {
		t.Errorf("ReplaceMedia = %v, %v; want true", changed, err)
	}
	if _, err := s.SetThumbnail(chat, "m1", nil); err != nil {
		t.Errorf("SetThumbnail: %v", err)
	}
	if _, err := s.AddPendingMedia(chat, "m2", "", bare); err != nil {
		t.Errorf("AddPendingMedia: %v", err)
	}
	if err := s.AddRetry(chat, "m1", "", "text", nil); err != nil {
		t.Errorf("AddRetry: %v", err)
	}
	for _, id := range []string{"m1", "m2"} {
		if r, err := s.MediaOf(chat, id); err != nil || len(r.Key) != 0 || len(r.Thumbnail) != 0 {
			t.Errorf("MediaOf(%s) = %+v, %v; want an empty key and thumbnail", id, r.Media, err)
		}
	}
}
