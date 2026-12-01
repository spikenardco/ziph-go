# ziph-go

A server-side Go SDK for sending WhatsApp and SMS messages with
[Ziph](https://ziph.dev). No third-party dependencies. Requires Go 1.26.1 or newer.

Like `ziphjs`, this SDK covers sending messages and typing incoming webhooks.
It does not list messages, fetch their status, manage channels, or configure
webhooks. Base64 images, documents, audio, and video are not supported.

The module is currently named `ziph` for local development. Set its published
repository module path before distributing it; the examples below use the
current `ziph` import path.

## Quick start

Keep `ZIPH_API_KEY` in your server environment, not in source control or browser
code. Reuse a client across requests. Every send accepts a context; set a deadline
to bound how long the request can take. There is no SDK-wide default timeout.

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    "ziph"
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

Every send requires a nonblank `IdempotencyKey`, sent only as the
`Idempotency-Key` header. The API enforces its 255-byte limit. Use a new key per
logical message. After a timeout, network error, or uncertain outcome, retry only
with the **same key and unchanged input**. The SDK does not automatically retry.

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

Import `errors` from the standard library for this example. Unknown future API
codes are preserved. Network and cancellation errors remain ordinary transport
errors, not `*ziph.Error`; context cancellation is detectable with `errors.Is`.
Malformed error envelopes and invalid JSON responses return non-API errors.

## Actions, images, and menus

Add `Actions: []ziph.MessageAction{...}` to WhatsApp text or image inputs.
Only use the fields belonging to each action type:

| Type | Fields |
| --- | --- |
| Omitted or `ActionTypeReply` | `ID`, `Label` |
| `ActionTypeURL` | `Label`, `URL` (absolute HTTP(S)) |
| `ActionTypeCopy` | `Label`, `Code` |
| `ActionTypeCall` | `Label`, `PhoneNumber` (international +digits) |

Use 1–3 actions. Reply IDs must be unique within the message and contain 1–128
UTF-8 bytes. Labels allow 1–25 characters. Required values must be nonblank and
contain no control characters. URL, copy, and call actions do not emit click
webhooks.

`SendImage` sets WhatsApp automatically. Use a public JPEG or PNG URL, up to
5 MiB, accessible without redirects. Put accompanying text in `Image.Caption`
(up to 4096 bytes), not top-level text:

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
group has a `Label` and `Options`. Menus allow 1–10 options total, with unique
1–128 byte IDs. Opener labels allow 1–20 characters; group/option labels allow
1–24, and descriptions up to 72. Required values must be nonblank and contain no
control characters. Menus cannot be combined with actions or images.

The SDK leaves content limits and combinations to API validation. Nil `Actions`,
`MessageMenu.Options`, and `MessageMenu.Groups` slices are omitted; explicitly
empty slices are sent as empty arrays and rejected by the API. Each group's
required `Options` must be nonempty. Leave unused fields unset. Interactive
rendering is experimental and depends on the recipient's WhatsApp client;
acceptance does not guarantee rendering.

## Incoming webhooks

Decode a verified payload into `MessageReceivedEvent`. Its `Message` contains
sender information and an optional `*Selection` for reply actions or menus.
Selections use `SelectionSourceButtons` (`"buttons"`, not `"actions"`) or
`SelectionSourceMenu`. Ordinary text has a nil selection. The selected label is
also in `Message.Text`.

`SenderPhone`, `SenderName`, `SenderLID`, and `QuotedProviderMessageID` are empty
when absent. Check `SenderPhone` before using it as a recipient: `Sender` and
`SenderLID` may be opaque WhatsApp addresses, and `SenderName` is unverified.

These structs do not verify signatures or validate event contents. Before
parsing, verify HMAC-SHA256 over the exact `X-Ziph-Timestamp + "." + raw body`
using the endpoint signing secret. Compare against the hex digest after
`sha256=` in `X-Ziph-Signature` in constant time, enforce timestamp freshness,
validate the event, and deduplicate event IDs before business actions.

## Development

Run `go test -race ./...` and `go vet ./...`. Tests use local HTTP fixtures and
do not send real messages or require credentials.

### Changes from the initial scaffold

`SendMessage(ctx, key, payload)` is now `SendMessage(ctx, SendMessageInput{...})`;
put the key in `IdempotencyKey`. `Image`, `Menu`, and response `Data` are concrete
types instead of `any`. API failures are returned as errors rather than through
a successful envelope's `Error` field.
