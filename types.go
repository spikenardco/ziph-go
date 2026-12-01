package ziph

type MessageEnvelope struct {
	Data  any       `json:"data"`
	Error *APIError `json:"error"`
	Meta  Meta      `json:"meta"`
}

type SendMessageInput struct {
	To             string `json:"to"`
	ChannelType    string `json:"channel_type,omitempty"`
	Text           string `json:"text,omitempty"`
	IdempotencyKey string `json:"-"`
}

type SendTextInput struct {
	To             string `json:"to"`
	ChannelType    string `json:"channel_type,omitempty"`
	Text           string `json:"text"`
	IdempotencyKey string `json:"-"`
}

type SendImageInput struct {
	To             string `json:"to"`
	Image          any    `json:"image"`
	IdempotencyKey string `json:"-"`
}

type SendMenuInput struct {
	To             string `json:"to"`
	Text           string `json:"text"`
	Menu           any    `json:"menu"`
	IdempotencyKey string `json:"-"`
}
