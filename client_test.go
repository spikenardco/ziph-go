package ziph_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/spikenardco/ziph-go"
)

func TestNewClient(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		key  string
		opts []ziph.Option
	}{
		{"empty key", "", nil},
		{"blank key", " \t", nil},
		{"unsupported scheme", "test-key", []ziph.Option{ziph.WithBaseURL("ftp://example.com")}},
		{"missing host", "test-key", []ziph.Option{ziph.WithBaseURL("https:///missing")}},
		{"malformed URL", "test-key", []ziph.Option{ziph.WithBaseURL("https://%")}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ziph.NewClient(tt.key, tt.opts...); err == nil {
				t.Fatal("invalid options accepted")
			}
		})
	}
	if _, err := ziph.NewClient("test-key"); err != nil {
		t.Fatal(err)
	}
}

func TestSendMessageRejectsRedirects(t *testing.T) {
	for _, status := range []int{301, 302, 303, 307, 308} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			t.Parallel()
			var redirected atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/v1/messages" {
					http.Redirect(w, r, "/redirected", status)
					return
				}
				redirected.Add(1)
				fmt.Fprint(w, `{"data":{"id":"unexpected"},"meta":{"timestamp":"now"}}`)
			}))
			defer server.Close()
			client, err := ziph.NewClient("test-key", ziph.WithBaseURL(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.SendMessage(context.Background(), ziph.SendMessageInput{IdempotencyKey: "order-42"})
			var apiErr *ziph.Error
			if err == nil || errors.As(err, &apiErr) || redirected.Load() != 0 {
				t.Fatalf("error = %v, redirected requests = %d, want rejection without following", err, redirected.Load())
			}
		})
	}
}

func TestSendMessageCancellation(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
	}))
	defer server.Close()
	client, err := ziph.NewClient("test-key", ziph.WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = client.SendMessage(ctx, ziph.SendMessageInput{IdempotencyKey: "order-42"})
	var apiErr *ziph.Error
	if !errors.Is(err, context.Canceled) || errors.As(err, &apiErr) || calls.Load() != 0 {
		t.Fatalf("error = %v, requests = %d, want unwrapped cancellation and no request", err, calls.Load())
	}
}

func TestSendMessageMalformedSuccess(t *testing.T) {
	for _, tt := range []struct{ name, body string }{
		{"HTML", "<html>Unexpected proxy response</html>"},
		{"truncated JSON", `{"data":`},
		{"trailing JSON", `{"data":{"id":"msg-42"},"meta":{"timestamp":"now"}} {}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, tt.body)
			}))
			defer server.Close()
			client, err := ziph.NewClient("test-key", ziph.WithBaseURL(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.SendMessage(context.Background(), ziph.SendMessageInput{IdempotencyKey: "order-42"})
			var apiErr *ziph.Error
			if err == nil || errors.As(err, &apiErr) {
				t.Fatalf("error = %v, want non-API decoding error", err)
			}
		})
	}
}

func TestSendMessageErrors(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		apiErr bool
	}{
		{"API error", `{"data":null,"error":{"code":"SEND_OUTCOME_UNKNOWN","message":"Acceptance could not be confirmed."},"meta":{"timestamp":"2026-12-01T09:00:00Z","request_id":"req-42"}}`, true},
		{"unknown future code", `{"data":null,"error":{"code":"NEW_CODE","message":"New failure"},"meta":{"timestamp":""}}`, true},
		{"proxy HTML", `<html>Bad gateway</html>`, false},
		{"empty response", ``, false},
		{"missing data", `{"error":{"code":"CONFLICT","message":"Conflict"},"meta":{"timestamp":"now"}}`, false},
		{"nonnull data", `{"data":{},"error":{"code":"CONFLICT","message":"Conflict"},"meta":{"timestamp":"now"}}`, false},
		{"missing error", `{"data":null,"meta":{"timestamp":"now"}}`, false},
		{"blank code", `{"data":null,"error":{"code":" ","message":"Conflict"},"meta":{"timestamp":"now"}}`, false},
		{"blank message", `{"data":null,"error":{"code":"CONFLICT","message":" "},"meta":{"timestamp":"now"}}`, false},
		{"missing meta", `{"data":null,"error":{"code":"CONFLICT","message":"Conflict"}}`, false},
		{"null timestamp", `{"data":null,"error":{"code":"CONFLICT","message":"Conflict"},"meta":{"timestamp":null}}`, false},
		{"null request ID", `{"data":null,"error":{"code":"CONFLICT","message":"Conflict"},"meta":{"timestamp":"now","request_id":null}}`, false},
		{"trailing JSON", `{"data":null,"error":{"code":"CONFLICT","message":"Conflict"},"meta":{"timestamp":"now"}} {}`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.WriteHeader(http.StatusBadGateway)
				fmt.Fprint(w, tt.body)
			}))
			defer server.Close()
			client, err := ziph.NewClient("test-key", ziph.WithBaseURL(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.SendMessage(context.Background(), ziph.SendMessageInput{IdempotencyKey: "order-42"})
			var apiErr *ziph.Error
			if errors.As(err, &apiErr) != tt.apiErr {
				t.Fatalf("error = %v (%T), want API error: %v", err, err, tt.apiErr)
			}
			if !tt.apiErr && (err == nil || err.Error() != "ziph: invalid API response (HTTP 502)") {
				t.Errorf("malformed response error = %v", err)
			}
			if tt.name == "API error" && (apiErr.Status != 502 || apiErr.Code != "SEND_OUTCOME_UNKNOWN" ||
				apiErr.Message != "Acceptance could not be confirmed." || apiErr.Meta == nil ||
				apiErr.Meta.RequestID != "req-42" || apiErr.Meta.Timestamp != "2026-12-01T09:00:00Z") {
				t.Errorf("API error lost fields: %+v", apiErr)
			}
			if calls.Load() != 1 {
				t.Errorf("requests = %d, want 1 (no retries)", calls.Load())
			}
		})
	}
}
