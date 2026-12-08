package ziph

import "context"

// SendText sends WhatsApp or SMS text. ChannelType and Text are required.
func (c *Client) SendText(ctx context.Context, input SendTextInput) (*MessageEnvelope, error) {
	return c.SendMessage(ctx, SendMessageInput{
		To:             input.To,
		ChannelType:    input.ChannelType,
		ChannelID:      input.ChannelID,
		Text:           input.Text,
		Actions:        input.Actions,
		IdempotencyKey: input.IdempotencyKey,
	})
}

// SendImage sends a WhatsApp image. Use Image.Caption for accompanying text.
func (c *Client) SendImage(ctx context.Context, input SendImageInput) (*MessageEnvelope, error) {
	return c.SendMessage(ctx, SendMessageInput{
		To:             input.To,
		ChannelType:    ChannelTypeWhatsApp,
		ChannelID:      input.ChannelID,
		Image:          &input.Image,
		Actions:        input.Actions,
		IdempotencyKey: input.IdempotencyKey,
	})
}

// SendDocument sends a WhatsApp PDF document from a public URL.
func (c *Client) SendDocument(ctx context.Context, input SendDocumentInput) (*MessageEnvelope, error) {
	return c.SendMessage(ctx, SendMessageInput{
		To:             input.To,
		ChannelType:    ChannelTypeWhatsApp,
		ChannelID:      input.ChannelID,
		Document:       &input.Document,
		IdempotencyKey: input.IdempotencyKey,
	})
}

// SendAudio sends a WhatsApp audio attachment or, when VoiceNote is set, a
// voice note.
func (c *Client) SendAudio(ctx context.Context, input SendAudioInput) (*MessageEnvelope, error) {
	return c.SendMessage(ctx, SendMessageInput{
		To:             input.To,
		ChannelType:    ChannelTypeWhatsApp,
		ChannelID:      input.ChannelID,
		Audio:          &input.Audio,
		IdempotencyKey: input.IdempotencyKey,
	})
}

// SendMenu sends a WhatsApp menu. Both Text and Menu are required.
func (c *Client) SendMenu(ctx context.Context, input SendMenuInput) (*MessageEnvelope, error) {
	return c.SendMessage(ctx, SendMessageInput{
		To:             input.To,
		ChannelType:    ChannelTypeWhatsApp,
		ChannelID:      input.ChannelID,
		Text:           input.Text,
		Menu:           &input.Menu,
		IdempotencyKey: input.IdempotencyKey,
	})
}
