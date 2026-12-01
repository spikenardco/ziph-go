package ziph_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"ziph"
)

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
			_, err = client.SendMessage(t.Context(), ziph.SendMessageInput{IdempotencyKey: "order-42"})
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
