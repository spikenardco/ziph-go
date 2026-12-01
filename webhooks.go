package ziph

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
	// Text contains incoming text or the selected action/menu label.
	Text      string     `json:"text"`
	Selection *Selection `json:"selection,omitempty"`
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
