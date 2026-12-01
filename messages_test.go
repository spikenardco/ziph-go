package ziph_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/spikenardco/ziph-go"
)

func TestSendMethods(t *testing.T) {
	channelID := "channel-42"
	tests := []struct {
		name string
		send func(*ziph.Client) (*ziph.MessageEnvelope, error)
		body string
	}{
		{
			name: "generic send",
			send: func(c *ziph.Client) (*ziph.MessageEnvelope, error) {
				return c.SendMessage(context.Background(), ziph.SendMessageInput{
					To: "+23276123456", ChannelType: ziph.ChannelTypeWhatsApp,
					Text: "Ready", IdempotencyKey: "order-42",
				})
			},
			body: `{"to":"+23276123456","channel_type":"whatsapp","text":"Ready"}`,
		},
		{
			name: "SMS text omits WhatsApp fields",
			send: func(c *ziph.Client) (*ziph.MessageEnvelope, error) {
				return c.SendText(context.Background(), ziph.SendTextInput{
					To: "+23276123456", ChannelType: ziph.ChannelTypeSMS,
					Text: "Ready", IdempotencyKey: "order-42",
				})
			},
			body: `{"to":"+23276123456","channel_type":"sms","text":"Ready"}`,
		},
		{
			name: "WhatsApp text with reply and URL actions",
			send: func(c *ziph.Client) (*ziph.MessageEnvelope, error) {
				return c.SendText(context.Background(), ziph.SendTextInput{
					To: "+23276123456", ChannelType: ziph.ChannelTypeWhatsApp, ChannelID: &channelID,
					Text: "Ready", IdempotencyKey: "order-42",
					Actions: []ziph.MessageAction{
						{ID: "confirm", Label: "Confirm"},
						{Type: ziph.ActionTypeURL, Label: "View", URL: "https://example.com/42"},
					},
				})
			},
			body: `{"to":"+23276123456","channel_type":"whatsapp","channel_id":"channel-42","text":"Ready","actions":[{"id":"confirm","label":"Confirm"},{"type":"url","label":"View","url":"https://example.com/42"}]}`,
		},
		{
			name: "image caption with copy and call actions",
			send: func(c *ziph.Client) (*ziph.MessageEnvelope, error) {
				return c.SendImage(context.Background(), ziph.SendImageInput{
					To: "+23276123456", ChannelID: &channelID, IdempotencyKey: "order-42",
					Image: ziph.MessageImage{URL: "https://example.com/image.png", Caption: "Receipt"},
					Actions: []ziph.MessageAction{
						{Type: ziph.ActionTypeCopy, Label: "Copy", Code: "SAVE42"},
						{Type: ziph.ActionTypeCall, Label: "Call", PhoneNumber: "+23276987654"},
					},
				})
			},
			body: `{"to":"+23276123456","channel_type":"whatsapp","channel_id":"channel-42","image":{"url":"https://example.com/image.png","caption":"Receipt"},"actions":[{"type":"copy","label":"Copy","code":"SAVE42"},{"type":"call","label":"Call","phone_number":"+23276987654"}]}`,
		},
		{
			name: "flat menu",
			send: func(c *ziph.Client) (*ziph.MessageEnvelope, error) {
				return c.SendMenu(context.Background(), ziph.SendMenuInput{
					To: "+23276123456", ChannelID: &channelID, Text: "Choose", IdempotencyKey: "order-42",
					Menu: ziph.MessageMenu{Label: "Services", Options: []ziph.MenuOption{
						{ID: "track", Label: "Track", Description: "Track your order"},
					}},
				})
			},
			body: `{"to":"+23276123456","channel_type":"whatsapp","channel_id":"channel-42","text":"Choose","menu":{"label":"Services","options":[{"id":"track","label":"Track","description":"Track your order"}]}}`,
		},
		{
			name: "grouped menu",
			send: func(c *ziph.Client) (*ziph.MessageEnvelope, error) {
				return c.SendMenu(context.Background(), ziph.SendMenuInput{
					To: "+23276123456", Text: "Choose", IdempotencyKey: "order-42",
					Menu: ziph.MessageMenu{Label: "Services", Groups: []ziph.MenuGroup{
						{Label: "Orders", Options: []ziph.MenuOption{{ID: "track", Label: "Track"}}},
						{Label: "Help", Options: []ziph.MenuOption{{ID: "support", Label: "Support"}}},
					}},
				})
			},
			body: `{"to":"+23276123456","channel_type":"whatsapp","text":"Choose","menu":{"label":"Services","groups":[{"label":"Orders","options":[{"id":"track","label":"Track"}]},{"label":"Help","options":[{"id":"support","label":"Support"}]}]}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/v1/messages" {
					t.Errorf("request = %s %s", r.Method, r.URL.Path)
				}
				if r.Header.Get("Authorization") != "Bearer test-key" ||
					r.Header.Get("Content-Type") != "application/json" ||
					r.Header.Get("Idempotency-Key") != "order-42" {
					t.Errorf("unexpected headers: %v", r.Header)
				}
				var got, want any
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
					t.Error(err)
				}
				if err := json.Unmarshal([]byte(tt.body), &want); err != nil {
					t.Error(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("body = %#v, want %#v", got, want)
				}
				w.WriteHeader(http.StatusAccepted)
				fmt.Fprint(w, `{"data":{"id":"msg-42","channel_id":null,"channel_type":"sms","recipient_masked":"+23276****56","status":"accepted","provider_message_id":"provider-7","failure_code":null,"created_at":"2026-12-01T09:00:00Z","updated_at":"2026-12-01T09:00:01Z"},"meta":{"request_id":"req-42","timestamp":"2026-12-01T09:00:02Z"}}`)
			}))
			defer server.Close()
			client, err := ziph.NewClient("test-key", ziph.WithBaseURL(server.URL+"///"))
			if err != nil {
				t.Fatal(err)
			}
			result, err := tt.send(client)
			if err != nil {
				t.Fatal(err)
			}
			providerMessageID := "provider-7"
			want := ziph.Message{
				ID: "msg-42", ChannelType: ziph.ChannelTypeSMS, RecipientMasked: "+23276****56",
				Status: ziph.MessageStatusAccepted, ProviderMessageID: &providerMessageID,
				CreatedAt: "2026-12-01T09:00:00Z", UpdatedAt: "2026-12-01T09:00:01Z",
			}
			if !reflect.DeepEqual(result.Data, want) || result.Meta.RequestID != "req-42" || result.Meta.Timestamp != "2026-12-01T09:00:02Z" {
				t.Errorf("response = %+v, want data %+v and request metadata", result, want)
			}
		})
	}
}

func TestSendInputNilActions(t *testing.T) {
	t.Parallel()
	marshal := func(actions []ziph.MessageAction) map[string]any {
		t.Helper()
		data, err := json.Marshal(ziph.SendTextInput{
			To: "+23276123456", ChannelType: ziph.ChannelTypeSMS, Text: "Ready", Actions: actions,
		})
		if err != nil {
			t.Fatal(err)
		}
		var got map[string]any
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		return got
	}

	if _, ok := marshal(nil)["actions"]; ok {
		t.Error("nil actions should be omitted")
	}
	actions, ok := marshal([]ziph.MessageAction{})["actions"]
	if !ok {
		t.Fatal("empty actions should be sent as an empty array")
	}
	if len(actions.([]any)) != 0 {
		t.Errorf("actions = %#v, want empty array", actions)
	}
}

func TestSendMessageRejectsBlankKey(t *testing.T) {
	t.Parallel()
	client, err := ziph.NewClient("test-key")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ name, key string }{{"empty", ""}, {"whitespace", " \t\n"}} {
		t.Run(tt.name, func(t *testing.T) {
			// A canceled context distinguishes local validation from an HTTP attempt.
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			_, err := client.SendMessage(ctx, ziph.SendMessageInput{IdempotencyKey: tt.key})
			if err == nil || err.Error() != "ziph: idempotency key must not be empty" {
				t.Fatalf("error = %v", err)
			}
		})
	}
}
