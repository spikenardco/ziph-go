# ziph-go

A server-side Go SDK for sending WhatsApp and SMS messages with
[Ziph](https://ziph.dev). No third-party dependencies. Requires Go 1.24 or newer.

Supports text, WhatsApp images, documents, audio/voice notes, menus, incoming
webhook verification, and temporary media downloads.

## Install

```sh
go get github.com/spikenardco/ziph-go@v0.2.2
```

## Quick start

Set `ZIPH_API_KEY` in your server environment. Reuse the client and set a context
deadline for sends; the SDK has no default timeout.

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    "github.com/spikenardco/ziph-go"
)

func main() {
    client, err := ziph.NewClient(os.Getenv("ZIPH_API_KEY"))
    if err != nil {
        log.Fatal(err)
    }

    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()

    result, err := client.SendMessage(ctx, ziph.SendMessageInput{
        ChannelType:    ziph.ChannelTypeWhatsApp,
        To:             "+23276123456",
        Text:           "Your order is ready.",
        IdempotencyKey: "order-123-ready",
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(result.Data.ID, result.Data.Status)
    // Acceptance does not confirm delivery.
}
```

`SendText` takes `SendTextInput` with the same fields, except Image and Menu.
Both methods require an explicit `ChannelType`: use `ChannelTypeSMS` for SMS.
WhatsApp uses the default channel unless you set `ChannelID` to a `*string`.
SMS is text-only and must omit `ChannelID` and interaction/media fields.

Use `WithBaseURL("http://localhost:8080")` for a local API. The URL is the API
root, without `/v1`; the default is `https://api.ziph.dev`. Redirects are rejected.

### Idempotency and errors

Every send requires an `IdempotencyKey`. Use a new key per logical message.
After a timeout or uncertain outcome, retry only with the **same key and
unchanged input**. The SDK does not automatically retry.

Valid API error responses return `*ziph.Error`, carrying `Status`, `Code`,
`Message`, and `Meta` (including the request ID). Match codes rather than parsing
human-readable messages:

```go
var apiErr *ziph.Error
if errors.As(err, &apiErr) {
    switch apiErr.Code {
    case ziph.ErrorCodeSendOutcomeUnknown:
        // Acceptance is uncertain; do not resend with a new key.
    case ziph.ErrorCodeIdempotencyConflict:
        // This key was already used with different request content.
    }
}
```

Import `errors` from the standard library. Transport errors and malformed
responses are not `*ziph.Error`; use `errors.Is` for context cancellation.

## Actions, images, and menus

Add `Actions: []ziph.MessageAction{...}` to WhatsApp text or image inputs.
Only use the fields belonging to each action type:

| Type | Fields |
| --- | --- |
| Omitted or `ActionTypeReply` | `ID`, `Label` |
| `ActionTypeURL` | `Label`, `URL` (absolute HTTP(S)) |
| `ActionTypeCopy` | `Label`, `Code` |
| `ActionTypeCall` | `Label`, `PhoneNumber` (international +digits) |

Use 1–3 actions with unique reply IDs. URL, copy, and call actions do not emit
click webhooks. See the [API docs](https://ziph.dev/docs) for content limits.

`SendImage` sets WhatsApp automatically. Use a public JPEG or PNG URL, up to
5 MiB, accessible without redirects. Put accompanying text in `Image.Caption`:

```go
result, err := client.SendImage(ctx, ziph.SendImageInput{
    To: "+23276123456",
    Image: ziph.MessageImage{
        URL:     "https://example.com/receipt.png",
        Caption: "Your receipt",
    },
    Actions: []ziph.MessageAction{{ID: "confirm", Label: "Confirm"}},
    IdempotencyKey: "receipt-123",
})
```

For image bytes, replace `URL` with `Base64: base64.StdEncoding.EncodeToString(imageBytes)`
(import `encoding/base64`). PNG/JPEG data URLs also work. A non-empty `URL` takes
precedence over `Base64`. The image limit is 5 MiB decoded; the request limit is
8 MiB of JSON.

`SendDocument` sends one PDF up to 10 MiB from a direct public HTTP(S) URL.
`Filename` defaults to `document.pdf`:

```go
result, err := client.SendDocument(ctx, ziph.SendDocumentInput{
    To: "+23276123456",
    Document: ziph.MessageDocument{
        URL:      "https://example.com/invoice.pdf",
        Filename: "invoice-42.pdf",
        Caption:  "Your invoice",
    },
    IdempotencyKey: "invoice-42",
})
```

`SendAudio` sends MP3 or Ogg/Opus audio up to 10 MiB. Set `VoiceNote` for a voice
note, which requires Ogg/Opus. Audio has no caption:

```go
result, err := client.SendAudio(ctx, ziph.SendAudioInput{
    To:             "+23276123456",
    Audio:          ziph.MessageAudio{URL: "https://example.com/update.ogg", VoiceNote: true},
    IdempotencyKey: "update-42",
})
```

Send each document or audio attachment on its own, without `Text`, actions, a
menu, or another attachment. The API validates content and combinations.

`SendMenu` also sets WhatsApp automatically. Provide nonblank text and exactly
one of flat `Options` or labeled `Groups`:

```go
result, err := client.SendMenu(ctx, ziph.SendMenuInput{
    To:   "+23276123456",
    Text: "How can we help?",
    Menu: ziph.MessageMenu{
        Label: "Services",
        Options: []ziph.MenuOption{
            {ID: "track", Label: "Track order", Description: "Find your delivery"},
            {ID: "support", Label: "Support"},
        },
    },
    IdempotencyKey: "services-123",
})
```

For groups, replace `Options` with `Groups: []ziph.MenuGroup{...}`, where each
group has a `Label` and `Options`. Menus allow 1–10 options total with unique IDs
and cannot be combined with actions or images.

Content validation is handled by the API. Leave unused slices nil; explicitly
empty slices are sent as empty arrays. Interactive rendering is experimental
and depends on the recipient's WhatsApp client.

## Incoming webhooks

Call `VerifyWebhook(body, headers, signingSecret)` before decoding. Use the
endpoint's signing secret, **not your API key**, and the exact raw request body:

```go
func handleWebhook(w http.ResponseWriter, r *http.Request) {
    // Choose a body limit appropriate for your endpoint.
    r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
    body, err := io.ReadAll(r.Body)
    if err != nil {
        http.Error(w, "Invalid body", http.StatusBadRequest)
        return
    }

    if err := ziph.VerifyWebhook(body, r.Header, signingSecret); err != nil {
        http.Error(w, "Invalid webhook", http.StatusBadRequest)
        return
    }

    var event ziph.MessageReceivedEvent
    if err := json.Unmarshal(body, &event); err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }

    // Validate the event type/version and contents, deduplicate event.ID,
    // and durably hand off work before acknowledging the webhook.
    w.WriteHeader(http.StatusNoContent)
}
```

Import `encoding/json`, `io`, and `net/http` alongside the SDK. Load
`signingSecret` from server configuration and reject missing values at startup.

Verification checks HMAC-SHA256 and rejects delivery timestamps more than five
minutes in the past or future. Keep your clock synchronized. It does not decode
JSON, validate event contents, or prevent duplicates within that window: validate
and deduplicate events before processing. Do not parse/reserialize the body
before verification.

`MessageReceivedEvent.Message.Selection` contains reply action or menu selections
and is nil for ordinary text. Use `SenderPhone` as a recipient only when present;
`Sender` and `SenderLID` may be opaque addresses, and `SenderName` is unverified.

`Message.Media` contains incoming images, audio/voice notes, videos, and
documents. Captions are in `Media.Caption` and `Text` is empty. Successful files
include `ID` and `ExpiresAt`; download them before expiry with
`client.DownloadMedia(ctx, media.ID)` using an API key from the receiving
channel's workspace. Missing or expired files return `*ziph.Error` with
`ErrorCodeNotFound`. Failed downloads include `Media.Error` instead of an ID.
Treat attachment metadata and contents as untrusted.

## Development

Run `go test -race ./...` and `go vet ./...`. Tests use local HTTP fixtures and
do not send real messages or require credentials.
