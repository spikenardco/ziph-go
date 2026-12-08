package ziph_test

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/spikenardco/ziph-go"
)

func TestDownloadMedia(t *testing.T) {
	t.Parallel()

	want := []byte{0x25, 0x50, 0x44, 0x46, 0x00, 0xff}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/media/media-42" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}

		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("authorization = %q", r.Header.Get("Authorization"))
		}

		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(http.StatusOK)
		w.Write(want)
	}))
	defer server.Close()

	client, err := ziph.NewClient("test-key", ziph.WithBaseURL(server.URL+"/"))
	if err != nil {
		t.Fatal(err)
	}

	got, err := client.DownloadMedia(t.Context(), "media-42")
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(got, want) {
		t.Errorf("media = %v, want %v", got, want)
	}
}

func TestDownloadMediaErrors(t *testing.T) {
	t.Parallel()

	t.Run("empty ID", func(t *testing.T) {
		var calls atomic.Int32

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
		}))
		defer server.Close()

		client, err := ziph.NewClient("test-key", ziph.WithBaseURL(server.URL))
		if err != nil {
			t.Fatal(err)
		}

		_, err = client.DownloadMedia(t.Context(), " \t")
		if err == nil || err.Error() != "ziph: media id must not be empty" || calls.Load() != 0 {
			t.Fatalf("error = %v, requests = %d", err, calls.Load())
		}
	})

	t.Run("API error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"data":null,"error":{"code":"NOT_FOUND","message":"Media not found."},"meta":{"timestamp":"2026-12-04T17:00:00Z","request_id":"req-42"}}`)
		}))
		defer server.Close()

		client, err := ziph.NewClient("test-key", ziph.WithBaseURL(server.URL))
		if err != nil {
			t.Fatal(err)
		}

		_, err = client.DownloadMedia(t.Context(), "media-42")

		var apiErr *ziph.Error
		if !errors.As(err, &apiErr) || apiErr.Status != http.StatusNotFound ||
			apiErr.Code != ziph.ErrorCodeNotFound || apiErr.Message != "Media not found." ||
			apiErr.Meta == nil || apiErr.Meta.RequestID != "req-42" {
			t.Fatalf("error = %#v", err)
		}
	})

	t.Run("redirect rejected", func(t *testing.T) {
		var redirected atomic.Int32

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/v1/media/media-42" {
				http.Redirect(w, r, "/redirected", http.StatusFound)

				return
			}

			redirected.Add(1)
		}))
		defer server.Close()

		client, err := ziph.NewClient("test-key", ziph.WithBaseURL(server.URL))
		if err != nil {
			t.Fatal(err)
		}

		_, err = client.DownloadMedia(t.Context(), "media-42")

		var apiErr *ziph.Error
		if err == nil || errors.As(err, &apiErr) || redirected.Load() != 0 {
			t.Fatalf("error = %v, redirected requests = %d", err, redirected.Load())
		}
	})

	t.Run("oversized", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write(make([]byte, (10<<20)+1))
		}))
		defer server.Close()

		client, err := ziph.NewClient("test-key", ziph.WithBaseURL(server.URL))
		if err != nil {
			t.Fatal(err)
		}

		_, err = client.DownloadMedia(t.Context(), "media-42")
		if err == nil || err.Error() != "ziph: media exceeds 10 MiB" {
			t.Fatalf("error = %v", err)
		}
	})
}
