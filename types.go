package ziph

import "encoding/json"

type ChannelType string

const (
	ChannelTypeWhatsApp ChannelType = "whatsapp"
	ChannelTypeSMS      ChannelType = "sms"
)

type MessageStatus string

const (
	MessageStatusProcessing MessageStatus = "processing"
	MessageStatusAccepted   MessageStatus = "accepted"
	MessageStatusDelivered  MessageStatus = "delivered"
	MessageStatusRead       MessageStatus = "read"
	MessageStatusFailed     MessageStatus = "failed"
	MessageStatusUnknown    MessageStatus = "unknown"
)

// Message is a send result. Acceptance does not confirm delivery.
type Message struct {
	ID                string        `json:"id"`
	ChannelID         *string       `json:"channel_id"`
	ChannelType       ChannelType   `json:"channel_type"`
	RecipientMasked   string        `json:"recipient_masked"`
	Status            MessageStatus `json:"status"`
	ProviderMessageID *string       `json:"provider_message_id"`
	FailureCode       *string       `json:"failure_code"`
	CreatedAt         string        `json:"created_at"`
	UpdatedAt         string        `json:"updated_at"`
}

type MessageEnvelope struct {
	Data Message `json:"data"`
	Meta Meta    `json:"meta"`
}

type ActionType string

const (
	ActionTypeReply ActionType = "reply"
	ActionTypeURL   ActionType = "url"
	ActionTypeCopy  ActionType = "copy"
	ActionTypeCall  ActionType = "call"
)

// MessageAction uses only the fields for its type: ID for reply, URL for url,
// Code for copy, or PhoneNumber for call. An omitted type means reply.
// WhatsApp text and image messages allow 1–3 actions, with 1–25 character labels.
type MessageAction struct {
	Type        ActionType `json:"type,omitempty"`
	ID          string     `json:"id,omitempty"`
	Label       string     `json:"label"`
	URL         string     `json:"url,omitempty"`
	Code        string     `json:"code,omitempty"`
	PhoneNumber string     `json:"phone_number,omitempty"`
}

// MessageImage references a public JPEG or PNG, up to 5 MiB, without redirects.
// Use Caption (up to 4096 bytes) instead of top-level Text.
type MessageImage struct {
	URL     string `json:"url"`
	Caption string `json:"caption,omitempty"`
}

type MenuOption struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

type MenuGroup struct {
	Label   string       `json:"label"`
	Options []MenuOption `json:"options"`
}

// MessageMenu requires exactly one of Options or Groups, with 1–10 options total.
// Labels allow 1–20 characters for the opener and 1–24 for groups/options;
// descriptions allow up to 72. IDs must be unique and 1–128 UTF-8 bytes.
type MessageMenu struct {
	Label   string       `json:"label"`
	Options []MenuOption `json:"options,omitzero"`
	Groups  []MenuGroup  `json:"groups,omitzero"`
}

// SendMessageInput supports SMS text or WhatsApp text, image, or menu messages.
// ChannelType is required. SMS is text-only and must omit ChannelID.
// WhatsApp uses the default channel when ChannelID is nil.
// Content and combinations are validated by the API, not the SDK.
type SendMessageInput struct {
	To             string          `json:"to"`
	ChannelType    ChannelType     `json:"channel_type"`
	ChannelID      *string         `json:"channel_id,omitempty"`
	Text           string          `json:"text,omitempty"`
	Actions        []MessageAction `json:"actions,omitzero"`
	Image          *MessageImage   `json:"image,omitempty"`
	Menu           *MessageMenu    `json:"menu,omitempty"`
	IdempotencyKey string          `json:"-"`
}

type SendTextInput struct {
	To             string          `json:"to"`
	ChannelType    ChannelType     `json:"channel_type"`
	ChannelID      *string         `json:"channel_id,omitempty"`
	Text           string          `json:"text"`
	Actions        []MessageAction `json:"actions,omitzero"`
	IdempotencyKey string          `json:"-"`
}

type SendImageInput struct {
	To             string          `json:"to"`
	ChannelID      *string         `json:"channel_id,omitempty"`
	Image          MessageImage    `json:"image"`
	Actions        []MessageAction `json:"actions,omitzero"`
	IdempotencyKey string          `json:"-"`
}

type SendMenuInput struct {
	To             string      `json:"to"`
	ChannelID      *string     `json:"channel_id,omitempty"`
	Text           string      `json:"text"`
	Menu           MessageMenu `json:"menu"`
	IdempotencyKey string      `json:"-"`
}

// The omitzero option requires Go 1.24. These marshalers keep Go 1.22 support
// while preserving the documented behavior: nil slices are omitted, while
// explicitly empty slices are sent as empty arrays.

func (m MessageMenu) MarshalJSON() ([]byte, error) {
	type alias MessageMenu
	return marshalDropNil(alias(m), "options", "groups")
}

func (s SendMessageInput) MarshalJSON() ([]byte, error) {
	type alias SendMessageInput
	return marshalDropNil(alias(s), "actions")
}

func (s SendTextInput) MarshalJSON() ([]byte, error) {
	type alias SendTextInput
	return marshalDropNil(alias(s), "actions")
}

func (s SendImageInput) MarshalJSON() ([]byte, error) {
	type alias SendImageInput
	return marshalDropNil(alias(s), "actions")
}

// marshalDropNil marshals v and drops the named fields when they encode as
// null. Callers pass an alias type so json.Marshal does not recurse.
func marshalDropNil(v any, fields ...string) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, err
	}
	for _, field := range fields {
		if string(obj[field]) == "null" {
			delete(obj, field)
		}
	}
	return json.Marshal(obj)
}
