package ziph

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// VerifyWebhook authenticates the exact raw body using the endpoint signing
// secret (not the API key). It requires a single X-Ziph-Timestamp header in Unix
// seconds within five minutes of the current time, and a single X-Ziph-Signature
// header containing sha256= followed by 64 lowercase hexadecimal digits.
// It does not decode or validate the body, or deduplicate events. Keep the
// receiver's clock synchronized and verify before decoding or processing.
func VerifyWebhook(body []byte, headers http.Header, signingSecret string) error {
	if strings.TrimSpace(signingSecret) == "" {
		return fmt.Errorf("ziph: webhook signing secret must not be empty")
	}

	if len(headers.Values("X-Ziph-Timestamp")) != 1 || len(headers.Values("X-Ziph-Signature")) != 1 {
		return fmt.Errorf("ziph: webhook requires exactly one timestamp and signature header")
	}

	timestamp := headers.Get("X-Ziph-Timestamp")
	if timestamp == "" {
		return fmt.Errorf("ziph: invalid webhook timestamp")
	}

	for _, digit := range timestamp {
		if digit < '0' || digit > '9' {
			return fmt.Errorf("ziph: invalid webhook timestamp")
		}
	}

	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return fmt.Errorf("ziph: invalid webhook timestamp")
	}

	age := time.Since(time.Unix(seconds, 0))
	if age < -5*time.Minute || age > 5*time.Minute {
		return fmt.Errorf("ziph: webhook timestamp outside five-minute tolerance")
	}

	signature := headers.Get("X-Ziph-Signature")
	if len(signature) != len("sha256=")+sha256.Size*2 || !strings.HasPrefix(signature, "sha256=") {
		return fmt.Errorf("ziph: invalid webhook signature")
	}

	digest := strings.TrimPrefix(signature, "sha256=")
	for _, digit := range digest {
		if !(digit >= '0' && digit <= '9' || digit >= 'a' && digit <= 'f') {
			return fmt.Errorf("ziph: invalid webhook signature")
		}
	}

	received, err := hex.DecodeString(digest)
	if err != nil {
		return fmt.Errorf("ziph: invalid webhook signature")
	}

	mac := hmac.New(sha256.New, []byte(signingSecret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)

	if !hmac.Equal(received, mac.Sum(nil)) {
		return fmt.Errorf("ziph: webhook signature mismatch")
	}

	return nil
}

type SelectionSource string

const (
	// Reply actions use "buttons", not "actions", in incoming selections.
	SelectionSourceButtons SelectionSource = "buttons"
	SelectionSourceMenu    SelectionSource = "menu"
)

// Selection is a reply action or menu answer. URL, copy, and call actions do
// not generate click webhooks.
type Selection struct {
	Source                  SelectionSource `json:"source"`
	ID                      string          `json:"id"`
	Label                   string          `json:"label"`
	QuotedProviderMessageID string          `json:"quoted_provider_message_id,omitempty"`
}

type MediaType string

const (
	MediaTypeImage    MediaType = "image"
	MediaTypeAudio    MediaType = "audio"
	MediaTypeVideo    MediaType = "video"
	MediaTypeDocument MediaType = "document"
)

// MediaErrorCode explains why an incoming attachment is not downloadable.
type MediaErrorCode string

const (
	MediaErrorSizeLimit      MediaErrorCode = "size_limit"
	MediaErrorStorageFull    MediaErrorCode = "storage_full"
	MediaErrorDownloadFailed MediaErrorCode = "download_failed"
	MediaErrorQueueFull      MediaErrorCode = "queue_full"
)

// IncomingMedia describes a temporary inbound attachment. Successful files have
// ID and ExpiresAt; failed downloads have Error and no downloadable ID. Metadata
// and file contents are untrusted. Download before ExpiresAt with DownloadMedia.
type IncomingMedia struct {
	ID        string         `json:"id,omitempty"`
	Type      MediaType      `json:"type"`
	MIMEType  string         `json:"mime_type,omitempty"`
	Size      uint64         `json:"size"`
	Filename  string         `json:"filename,omitempty"`
	Caption   string         `json:"caption,omitempty"`
	VoiceNote bool           `json:"voice_note,omitempty"`
	ExpiresAt string         `json:"expires_at,omitempty"`
	Error     MediaErrorCode `json:"error,omitempty"`
}

type ReceivedMessage struct {
	ProviderMessageID string `json:"provider_message_id"`
	// Sender is the original address; an @lid address is not a phone number.
	Sender string `json:"sender"`
	// SenderName is an unverified display name, omitted when unavailable.
	SenderName string `json:"sender_name,omitempty"`
	// SenderPhone is an international +digits number, omitted when unknown.
	SenderPhone  string `json:"sender_phone,omitempty"`
	SenderLID    string `json:"sender_lid,omitempty"`
	Conversation string `json:"conversation"`
	// Text contains incoming text or the selected action/menu label. It is empty
	// for media; use Media.Caption instead.
	Text      string         `json:"text"`
	Selection *Selection     `json:"selection,omitempty"`
	Media     *IncomingMedia `json:"media,omitempty"`
}

// MessageReceivedEvent describes a version 1 "message.received" webhook.
// These types do not validate payloads or verify signatures. Verify the raw
// body and timestamp, then validate and deduplicate events before acting.
type MessageReceivedEvent struct {
	Version   int             `json:"version"`
	ID        string          `json:"id"`
	Event     string          `json:"event"`
	ChannelID string          `json:"channel_id"`
	Timestamp string          `json:"timestamp"`
	Message   ReceivedMessage `json:"message"`
}
