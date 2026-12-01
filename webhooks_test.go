package ziph_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/spikenardco/ziph-go"
)

func TestMessageReceivedEvent(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		message string
		want    ziph.ReceivedMessage
	}{
		{
			name:    "text from opaque sender without phone",
			message: `{"provider_message_id":"wa-7","sender":"123@lid","conversation":"123@lid","text":"Hello"}`,
			want: ziph.ReceivedMessage{
				ProviderMessageID: "wa-7", Sender: "123@lid", Conversation: "123@lid", Text: "Hello",
			},
		},
		{
			name:    "reply action with sender identity and quoted message",
			message: `{"provider_message_id":"wa-8","sender":"123@lid","sender_name":"Customer","sender_phone":"+23276123456","sender_lid":"123@lid","conversation":"123@lid","text":"Confirm","selection":{"source":"buttons","id":"confirm-42","label":"Confirm","quoted_provider_message_id":"outbound-42"}}`,
			want: ziph.ReceivedMessage{
				ProviderMessageID: "wa-8", Sender: "123@lid", Conversation: "123@lid", Text: "Confirm",
				SenderName: "Customer", SenderPhone: "+23276123456", SenderLID: "123@lid",
				Selection: &ziph.Selection{
					Source: ziph.SelectionSourceButtons, ID: "confirm-42", Label: "Confirm",
					QuotedProviderMessageID: "outbound-42",
				},
			},
		},
		{
			name:    "menu selection without quoted message",
			message: `{"provider_message_id":"wa-9","sender":"123@lid","conversation":"123@lid","text":"Support","selection":{"source":"menu","id":"support","label":"Support"}}`,
			want: ziph.ReceivedMessage{
				ProviderMessageID: "wa-9", Sender: "123@lid", Conversation: "123@lid", Text: "Support",
				Selection: &ziph.Selection{Source: ziph.SelectionSourceMenu, ID: "support", Label: "Support"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := `{"version":1,"id":"event-42","event":"message.received","channel_id":"channel-42","timestamp":"2026-12-01T09:00:00Z","message":` + tt.message + `}`
			var event ziph.MessageReceivedEvent
			if err := json.Unmarshal([]byte(body), &event); err != nil {
				t.Fatal(err)
			}
			want := ziph.MessageReceivedEvent{
				Version: 1, ID: "event-42", Event: "message.received", ChannelID: "channel-42",
				Timestamp: "2026-12-01T09:00:00Z", Message: tt.want,
			}
			if !reflect.DeepEqual(event, want) {
				t.Errorf("event = %+v, want %+v", event, want)
			}
		})
	}
}
