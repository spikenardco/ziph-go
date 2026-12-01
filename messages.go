package ziph

import "context"

func (c *Client) SendText(
	ctx context.Context,
	input SendTextInput,
) (*MessageEnvelope, error) {

	key := input.IdempotencyKey
	input.IdempotencyKey = ""

	return c.SendMessage(ctx, key, input)
}

func (c *Client) SendImage(
	ctx context.Context,
	input SendImageInput,
) (*MessageEnvelope, error) {

	key := input.IdempotencyKey
	input.IdempotencyKey = ""

	request := struct {
		To          string `json:"to"`
		ChannelType string `json:"channel_type"`
		Image       any    `json:"image"`
	}{
		To:          input.To,
		ChannelType: "whatsapp",
		Image:       input.Image,
	}

	return c.SendMessage(ctx, key, request)
}

func (c *Client) SendMenu(
	ctx context.Context,
	input SendMenuInput,
) (*MessageEnvelope, error) {

	key := input.IdempotencyKey
	input.IdempotencyKey = ""

	request := struct {
		To          string `json:"to"`
		ChannelType string `json:"channel_type"`
		Text        string `json:"text"`
		Menu        any    `json:"menu"`
	}{
		To:          input.To,
		ChannelType: "whatsapp",
		Text:        input.Text,
		Menu:        input.Menu,
	}

	return c.SendMessage(ctx, key, request)
}
