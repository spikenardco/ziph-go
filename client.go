package ziph

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const defaultBaseURL = "https://api.ziph.dev"

type Client struct {
	apiKey     string
	baseURL    string
	httpClient http.Client
}

func NewClient(apiKey string, opts ...Option) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("ziph: api key must not be empty")
	}

	client := &Client{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		httpClient: http.Client{
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return fmt.Errorf("ziph: redirects are not allowed")
			},
		},
	}

	for _, opt := range opts {
		opt(client)
	}

	parsed, err := url.Parse(client.baseURL)
	if err != nil {
		return nil, fmt.Errorf("ziph: invalid base URL: %w", err)
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("ziph: base URL must use HTTP or HTTPS")
	}

	if parsed.Host == "" {
		return nil, fmt.Errorf("ziph: base URL must include a host")
	}

	client.baseURL = strings.TrimRight(client.baseURL, "/")

	return client, nil
}

// SendMessage sends once, without automatic retries. Reuse the same key and
// unchanged input when retrying an uncertain outcome. The key is header-only.
func (c *Client) SendMessage(ctx context.Context, input SendMessageInput) (*MessageEnvelope, error) {
	if strings.TrimSpace(input.IdempotencyKey) == "" {
		return nil, fmt.Errorf("ziph: idempotency key must not be empty")
	}

	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("ziph: encoding request: %w", err)
	}

	endpoint := c.baseURL + "/v1/messages"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("ziph: creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", input.IdempotencyKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// Network errors remain unwrapped as API errors.
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, decodeAPIError(resp)
	}

	var envelope MessageEnvelope

	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&envelope); err != nil {
		return nil, fmt.Errorf("ziph: decoding response: %w", err)
	}

	if decoder.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("ziph: decoding response: expected exactly one JSON value")
	}

	return &envelope, nil
}

func decodeAPIError(resp *http.Response) error {
	var body struct {
		Data  json.RawMessage `json:"data"`
		Error *APIError       `json:"error"`
		Meta  *struct {
			Timestamp *string         `json:"timestamp"`
			RequestID json.RawMessage `json:"request_id"`
		} `json:"meta"`
	}

	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&body); err != nil {
		return fmt.Errorf("ziph: invalid API response (HTTP %d)", resp.StatusCode)
	}

	if string(body.Data) != "null" || body.Error == nil || strings.TrimSpace(string(body.Error.Code)) == "" ||
		strings.TrimSpace(body.Error.Message) == "" || body.Meta == nil || body.Meta.Timestamp == nil ||
		decoder.Decode(new(any)) != io.EOF {
		return fmt.Errorf("ziph: invalid API response (HTTP %d)", resp.StatusCode)
	}

	meta := &Meta{Timestamp: *body.Meta.Timestamp}

	if body.Meta.RequestID != nil {
		var requestID *string

		if err := json.Unmarshal(body.Meta.RequestID, &requestID); err != nil || requestID == nil {
			return fmt.Errorf("ziph: invalid API response (HTTP %d)", resp.StatusCode)
		}

		meta.RequestID = *requestID
	}

	return &Error{
		Status:  resp.StatusCode,
		Code:    body.Error.Code,
		Message: body.Error.Message,
		Meta:    meta,
	}
}
