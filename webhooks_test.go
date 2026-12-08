package ziph_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/spikenardco/ziph-go"
)

func TestVerifyWebhook(t *testing.T) {
	t.Parallel()

	const secret = "test-endpoint-secret"
	const body = "{\n  \"text\": \"Hello, 世界\"\n}\n"

	now := strconv.FormatInt(time.Now().Unix(), 10)
	signed := func(timestamp, payload string) http.Header {
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(timestamp + "." + payload))

		return http.Header{
			"X-Ziph-Timestamp": {timestamp},
			"X-Ziph-Signature": {"sha256=" + hex.EncodeToString(mac.Sum(nil))},
		}
	}

	valid := signed(now, body)
	tampered := valid.Clone()
	tampered.Set("X-Ziph-Timestamp", "0"+now)

	type testCase struct {
		name    string
		body    string
		secret  string
		headers http.Header
		wantErr bool
	}

	tests := []testCase{
		{"valid", body, secret, valid, false},
		{"leading zero signed verbatim", body, secret, signed("0"+now, body), false},
		{"tampered timestamp", body, secret, tampered, true},
		{"non-JSON body", "\xff\x00", secret, signed(now, "\xff\x00"), false},
		{"empty body", "", secret, signed(now, ""), false},
		{"tampered body", body + " ", secret, valid, true},
		{"wrong secret", body, "wrong-secret", valid, true},
		{"empty secret", body, "", valid, true},
		{"blank secret", body, " \t", valid, true},
		{"no headers", body, secret, nil, true},
	}

	for _, offset := range []int64{-301, -299, 299, 301} {
		timestamp := strconv.FormatInt(time.Now().Unix()+offset, 10)
		tests = append(tests, testCase{"timestamp offset " + strconv.FormatInt(offset, 10), body, secret, signed(timestamp, body), offset < -300 || offset > 300})
	}

	for _, timestamp := range []string{"", "-1", "+123", "123.5", " 123", "9223372036854775808", "9223372036854775807"} {
		tests = append(tests, testCase{"invalid timestamp " + timestamp, body, secret, signed(timestamp, body), true})
	}

	for _, signature := range []string{"", "sha256=deadbeef", "sha256=" + strings.Repeat("g", 64), "sha256=" + strings.Repeat("A", 64), strings.Repeat("a", 64)} {
		headers := valid.Clone()
		headers.Set("X-Ziph-Signature", signature)

		tests = append(tests, testCase{"invalid signature " + signature, body, secret, headers, true})
	}

	for _, header := range []string{"X-Ziph-Timestamp", "X-Ziph-Signature"} {
		headers := valid.Clone()
		headers.Add(header, headers.Get(header))

		tests = append(tests, testCase{"duplicate " + header, body, secret, headers, true})

		headers = valid.Clone()
		headers.Del(header)

		tests = append(tests, testCase{"missing " + header, body, secret, headers, true})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ziph.VerifyWebhook([]byte(tt.body), tt.headers, tt.secret); (err != nil) != tt.wantErr {
				t.Fatalf("VerifyWebhook() error = %v, want error %v", err, tt.wantErr)
			}
		})
	}
}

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
		{
			name:    "downloadable document",
			message: `{"provider_message_id":"wa-10","sender":"123@lid","conversation":"123@lid","text":"","media":{"id":"d33db059-2c0d-4725-b927-35434215ee31","type":"document","mime_type":"application/pdf","size":12345,"filename":"receipt.pdf","caption":"Your receipt","expires_at":"2026-12-04T17:00:00Z"}}`,
			want: ziph.ReceivedMessage{
				ProviderMessageID: "wa-10", Sender: "123@lid", Conversation: "123@lid",
				Media: &ziph.IncomingMedia{
					ID: "d33db059-2c0d-4725-b927-35434215ee31", Type: ziph.MediaTypeDocument,
					MIMEType: "application/pdf", Size: 12345, Filename: "receipt.pdf",
					Caption: "Your receipt", ExpiresAt: "2026-12-04T17:00:00Z",
				},
			},
		},
		{
			name:    "media download failure",
			message: `{"provider_message_id":"wa-11","sender":"123@lid","conversation":"123@lid","text":"","media":{"type":"image","size":20000000,"error":"size_limit"}}`,
			want: ziph.ReceivedMessage{
				ProviderMessageID: "wa-11", Sender: "123@lid", Conversation: "123@lid",
				Media: &ziph.IncomingMedia{
					Type: ziph.MediaTypeImage, Size: 20000000, Error: ziph.MediaErrorSizeLimit,
				},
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
