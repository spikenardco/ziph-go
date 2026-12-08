package ziph

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const maxMediaSize = 10 << 20

// DownloadMedia retrieves a temporary incoming attachment by the ID from
// message.media. Use an API key from the receiving channel's workspace and call
// it before IncomingMedia.ExpiresAt. Missing or expired media return *Error with
// code NOT_FOUND. The returned bytes are untrusted.
func (c *Client) DownloadMedia(ctx context.Context, id string) ([]byte, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("ziph: media id must not be empty")
	}

	endpoint := c.baseURL + "/v1/media/" + url.PathEscape(id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("ziph: creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// Network errors remain unwrapped as API errors.
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, decodeAPIError(resp)
	}

	if resp.ContentLength > maxMediaSize {
		return nil, fmt.Errorf("ziph: media exceeds 10 MiB")
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxMediaSize+1))
	if err != nil {
		return nil, fmt.Errorf("ziph: reading media: %w", err)
	}

	if len(data) > maxMediaSize {
		return nil, fmt.Errorf("ziph: media exceeds 10 MiB")
	}

	return data, nil
}
