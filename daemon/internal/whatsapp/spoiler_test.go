package whatsapp

import (
	"testing"

	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waHistorySync"
	"go.mau.fi/whatsmeow/proto/waWeb"
	"google.golang.org/protobuf/proto"
)

func spoiler(m *waE2E.Message) *waE2E.Message {
	return &waE2E.Message{SpoilerMessage: &waE2E.FutureProofMessage{Message: m}}
}

// whatsmeow unwraps a spoiler. whisker cannot hide text behind a click, so it shows a placeholder, never the content.
func TestASpoilerShowsAPlaceholder(t *testing.T) {
	for name, m := range map[string]*waE2E.Message{
		"text":  {Conversation: proto.String("the butler did it")},
		"image": {ImageMessage: &waE2E.ImageMessage{Caption: proto.String("the butler did it")}},
	} {
		t.Run(name, func(t *testing.T) {
			c := systemClient()
			evt := groupMessage("s1", nil)
			evt.RawMessage = spoiler(m)
			c.handle(evt.UnwrapRaw())
			var got *NewMessage
			for len(c.events) > 0 {
				if msg, ok := (<-c.events).(NewMessage); ok {
					got = &msg
				}
			}
			if got == nil || got.Message.Text != spoilerText || got.Message.Media != nil {
				t.Errorf("live: got %+v, want only the placeholder", got)
			}

			batch, _ := c.historySync(&waHistorySync.HistorySync{Conversations: []*waHistorySync.Conversation{{
				ID: proto.String("9@s.whatsapp.net"),
				Messages: []*waHistorySync.HistorySyncMsg{{Message: &waWeb.WebMessageInfo{
					Key:              &waCommon.MessageKey{RemoteJID: proto.String("9@s.whatsapp.net"), FromMe: proto.Bool(false), ID: proto.String("s1")},
					MessageTimestamp: proto.Uint64(5), Message: spoiler(m),
				}}},
			}}})
			if len(batch.Chats) != 1 || len(batch.Chats[0].Messages) != 1 {
				t.Fatalf("history: got %+v, want one Message", batch.Chats)
			}
			if got := batch.Chats[0].Messages[0]; got.Text != spoilerText || got.Media != nil {
				t.Errorf("history: got %+v, want only the placeholder", got)
			}
		})
	}
}

// An edit that is a spoiler must not replace the placeholder with the hidden text.
func TestASpoilerEditKeepsThePlaceholder(t *testing.T) {
	c := systemClient()
	evt := groupMessage("e1", nil)
	evt.RawMessage = spoiler(&waE2E.Message{ProtocolMessage: &waE2E.ProtocolMessage{
		Type: waE2E.ProtocolMessage_MESSAGE_EDIT.Enum(), Key: &waCommon.MessageKey{ID: proto.String("s1")},
		EditedMessage: &waE2E.Message{Conversation: proto.String("the butler did it")},
	}})
	c.handle(evt.UnwrapRaw())
	for len(c.events) > 0 {
		if edit, ok := (<-c.events).(MessageEdited); ok {
			t.Errorf("got %+v, want no edit", edit)
		}
	}
}
