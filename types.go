package ziph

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

// MessageImage supplies a JPEG or PNG up to 5 MiB decoded via URL or Base64.
// URL must be public without redirects and takes precedence when non-empty.
// Base64 accepts standard padded encoding or a matching PNG/JPEG data URL.
// Use Caption (up to 4096 bytes) instead of top-level Text.
type MessageImage struct {
	URL     string `json:"url,omitempty"`
	Base64  string `json:"base64,omitempty"`
	Caption string `json:"caption,omitempty"`
}

// MessageDocument supplies one PDF up to 10 MiB from a direct public HTTP(S) URL.
// Filename is optional and defaults to document.pdf. Caption allows up to 4096
// bytes. Documents cannot be combined with text, actions, a menu, or another
// attachment.
type MessageDocument struct {
	URL      string `json:"url"`
	Filename string `json:"filename,omitempty"`
	Caption  string `json:"caption,omitempty"`
}

// MessageAudio supplies MP3 or Ogg/Opus audio up to 10 MiB from a direct public
// HTTP(S) URL. Set VoiceNote for a voice note, which requires Ogg/Opus. Audio
// has no caption and cannot be combined with text, actions, a menu, or another
// attachment.
type MessageAudio struct {
	URL       string `json:"url"`
	VoiceNote bool   `json:"voice_note,omitempty"`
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

// SendMessageInput supports SMS text or WhatsApp text, image, document, audio,
// or menu messages. ChannelType is required. SMS is text-only and must omit
// ChannelID. WhatsApp uses the default channel when ChannelID is nil.
// Content and combinations are validated by the API, not the SDK.
type SendMessageInput struct {
	To             string           `json:"to"`
	ChannelType    ChannelType      `json:"channel_type"`
	ChannelID      *string          `json:"channel_id,omitempty"`
	Text           string           `json:"text,omitempty"`
	Actions        []MessageAction  `json:"actions,omitzero"`
	Image          *MessageImage    `json:"image,omitempty"`
	Document       *MessageDocument `json:"document,omitempty"`
	Audio          *MessageAudio    `json:"audio,omitempty"`
	Menu           *MessageMenu     `json:"menu,omitempty"`
	IdempotencyKey string           `json:"-"`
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

type SendDocumentInput struct {
	To             string          `json:"to"`
	ChannelID      *string         `json:"channel_id,omitempty"`
	Document       MessageDocument `json:"document"`
	IdempotencyKey string          `json:"-"`
}

type SendAudioInput struct {
	To             string       `json:"to"`
	ChannelID      *string      `json:"channel_id,omitempty"`
	Audio          MessageAudio `json:"audio"`
	IdempotencyKey string       `json:"-"`
}

type SendMenuInput struct {
	To             string      `json:"to"`
	ChannelID      *string     `json:"channel_id,omitempty"`
	Text           string      `json:"text"`
	Menu           MessageMenu `json:"menu"`
	IdempotencyKey string      `json:"-"`
}
