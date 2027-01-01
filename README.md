# Robase Go SDK

Official Go client for the [Robase](https://robase.dev) SMS OTP and transactional SMS API.

No third-party dependencies — standard library only.

## Install

```bash
go get github.com/mantissatech/robase-sdk-go
```

```go
import robase "github.com/mantissatech/robase-sdk-go"
```

## Quick start

```go
client, err := robase.New(os.Getenv("ROBASE_API_KEY"))
if err != nil {
    log.Fatal(err)
}

sent, err := client.OTP.Send(ctx, robase.SendOTPParams{
    PhoneNumber: "+2348012345678",
})
if err != nil {
    log.Fatal(err)
}
fmt.Println(sent.ID, sent.ExpiresAt)

// ...after the user types in the code they received:
result, err := client.OTP.Verify(ctx, robase.VerifyOTPParams{
    OTPID: sent.ID,
    Code:  "123456",
})
if err != nil {
    log.Fatal(err)
}
if result.Valid {
    fmt.Println("verified")
}
```

## Client options

```go
client, err := robase.New(apiKey,
    robase.WithBaseURL("http://localhost:8080"), // default: https://api.robase.dev
    robase.WithTimeout(10*time.Second),          // default: 30s
    robase.WithMaxRetries(3),                    // default: 2
    robase.WithHTTPClient(myClient),             // full control over transport
    robase.WithUserAgent("acme-billing/2.1"),
)
```

`Client` is safe for concurrent use — build one and share it.

## API

### OTP

| Method | Endpoint |
|---|---|
| `client.OTP.Send(ctx, params, opts...)` | `POST /v1/otp/send` |
| `client.OTP.Verify(ctx, params, opts...)` | `POST /v1/otp/verify` |
| `client.OTP.Get(ctx, id, opts...)` | `GET /v1/otp/{id}` |

```go
sent, err := client.OTP.Send(ctx, robase.SendOTPParams{
    PhoneNumber: "+2348012345678", // required, E.164
    Code:        "908172",          // optional, 4 to 8 digits; omit to generate
    CodeLength:  6,                // optional, 4–8, defaults to 6
    TTLSeconds:  600,              // optional, ≤3600, defaults to 600
    Metadata:    map[string]any{"user_id": "u_123"},
})
```

Send the code by email in place of SMS. Set `PhoneNumber` or `Email`, never both:

```go
mailed, err := client.OTP.Send(ctx, robase.SendOTPParams{Email: "user@example.com"})
```

A wrong-but-not-yet-exhausted code is **not** an error — `Verify` returns
successfully with `Valid: false` and `AttemptsRemaining` set:

```go
result, err := client.OTP.Verify(ctx, robase.VerifyOTPParams{OTPID: id, Code: code})
switch {
case err == nil && result.Valid:
    // success
case err == nil:
    fmt.Printf("wrong code, %d attempts left\n", *result.AttemptsRemaining)
case errors.Is(err, robase.ErrOTPExpired):
    // the code timed out — send a new one
case errors.Is(err, robase.ErrMaxAttempts):
    // too many wrong guesses; this OTP is dead
default:
    return err
}
```

### SMS

| Method | Endpoint |
|---|---|
| `client.SMS.Send(ctx, params, opts...)` | `POST /v1/sms/send` |
| `client.SMS.Get(ctx, id, opts...)` | `GET /v1/sms/{id}` |

```go
msg, err := client.SMS.Send(ctx, robase.SendSMSParams{
    PhoneNumber: "+2348012345678",
    Message:     "Your order #12345 has shipped.", // ≤918 characters
    Metadata:    map[string]any{"order_id": "12345"},
})
```

`Send` returns as soon as the message is queued and charged — `msg.Status` is
always `pending`. Subscribe to the `sms.delivered` / `sms.failed` webhooks, or
poll `SMS.Get`, to learn the outcome.

### Sender IDs

| Method | Endpoint |
|---|---|
| `client.SenderIDs.List(ctx)` | `GET /v1/sender-ids` |

With more than one approved sender ID, set `SenderID` to choose one for a
request. Without it, the workspace default is used.

```go
names, _ := client.SenderIDs.List(ctx)

msg, err := client.SMS.Send(ctx, robase.SendSMSParams{
	PhoneNumber: "+2348012345678",
	Message:     "Your order #12345 has shipped.",
	SenderID:    "MAVIPAY",
})
if errors.Is(err, robase.ErrSenderIDNotApproved) {
	// the name is not approved for the country; nothing is charged
}
_ = msg.SenderID // the name that was used
```

### Email

| Method | Endpoint |
|---|---|
| `client.Emails.Send(ctx, params)` | `POST /v1/emails` |
| `client.Emails.SendBatch(ctx, emails)` | `POST /v1/emails/batch` |
| `client.Emails.Get(ctx, id)` | `GET /v1/emails/{id}` |
| `client.Emails.Reschedule(ctx, id, at)` | `PATCH /v1/emails/{id}` |
| `client.Emails.Cancel(ctx, id)` | `POST /v1/emails/{id}/cancel` |
| `client.Emails.List(ctx, params)` | `GET /v1/emails` |
| `client.Domains.Create(ctx, name)` | `POST /v1/domains` |
| `client.Domains.List(ctx)` | `GET /v1/domains` |
| `client.Domains.Get(ctx, id)` | `GET /v1/domains/{id}` |
| `client.Domains.Verify(ctx, id)` | `POST /v1/domains/{id}/verify` |
| `client.Domains.Delete(ctx, id)` | `DELETE /v1/domains/{id}` |

Add a domain, put its DNS records at your DNS host, then verify it. A key
needs the `email:send` scope to send.

```go
domain, _ := client.Domains.Create(ctx, "mail.acme.com")
// domain.Records has the DNS records to add.
client.Domains.Verify(ctx, domain.ID)

sent, err := client.Emails.Send(ctx, robase.SendEmailParams{
	From:    "Acme <hello@mail.acme.com>",
	To:      []string{"ada@example.com"},
	Subject: "Your receipt",
	HTML:    "<p>Thank you for your order.</p>",
})

email, _ := client.Emails.Get(ctx, sent.ID)
// email.LastEvent is "queued", "sent", "delivered", "bounced", ...
```

A batch has 1 to 100 emails. Each email is checked before one is sent.

Send a file, or send at a later time:

```go
client.Emails.Send(ctx, robase.SendEmailParams{
	From: "Acme <orders@mail.acme.com>", To: []string{"ada@example.com"},
	Subject: "Your receipt", HTML: "<p>Thank you.</p>",
	Attachments: []robase.EmailAttachment{{Filename: "receipt.pdf", Content: pdf}},
})

at := time.Now().Add(24 * time.Hour)
sent, _ := client.Emails.Send(ctx, robase.SendEmailParams{
	From: "Acme <billing@mail.acme.com>", To: []string{"ada@example.com"},
	Subject: "Your invoice is due tomorrow", Text: "Pay invoice 1042.",
	ScheduledAt: &at,
})
client.Emails.Cancel(ctx, sent.ID) // refunds the credits
```

An email takes 20 files and 10 MB at most. A scheduled email takes no
attachments.

### Templates

| Method | Endpoint |
|---|---|
| `client.Templates.Create(ctx, params)` | `POST /v1/templates` |
| `client.Templates.List(ctx, page)` | `GET /v1/templates` |
| `client.Templates.Get(ctx, id)` | `GET /v1/templates/{id}` |
| `client.Templates.Update(ctx, id, params)` | `PATCH /v1/templates/{id}` |
| `client.Templates.Publish(ctx, id)` | `POST /v1/templates/{id}/publish` |
| `client.Templates.Duplicate(ctx, id)` | `POST /v1/templates/{id}/duplicate` |
| `client.Templates.Delete(ctx, id)` | `DELETE /v1/templates/{id}` |

```go
id, err := client.Templates.Create(ctx, robase.TemplateParams{
	Name: "Receipt", Alias: "receipt",
	Subject:   "Your receipt for order {{{ORDER}}}",
	HTML:      "<p>Thank you for order {{{ORDER}}}.</p>",
	Variables: []robase.TemplateVariable{{Key: "ORDER", Type: "string"}},
})
err = client.Templates.Publish(ctx, id)

client.Emails.Send(ctx, robase.SendEmailParams{
	From: "Acme <billing@mail.acme.com>", To: []string{"ada@example.com"},
	Template: &robase.EmailTemplateRef{ID: "receipt", Variables: map[string]any{"ORDER": "A-1042"}},
})
```

A send uses the published content. Publish again after a change.

### Contacts, segments and broadcasts

| Method | Endpoint |
|---|---|
| `client.Segments.Create(ctx, name)` | `POST /v1/segments` |
| `client.Segments.List(ctx, page)` | `GET /v1/segments` |
| `client.Segments.Get(ctx, id)` | `GET /v1/segments/{id}` |
| `client.Segments.Rename(ctx, id, name)` | `PATCH /v1/segments/{id}` |
| `client.Segments.Delete(ctx, id)` | `DELETE /v1/segments/{id}` |
| `client.Segments.Contacts(ctx, id, page)` | `GET /v1/segments/{id}/contacts` |
| `client.Contacts.Create(ctx, params)` | `POST /v1/contacts` |
| `client.Contacts.Import(ctx, contacts, segmentID)` | `POST /v1/contacts/import` |
| `client.Contacts.List(ctx, page)` | `GET /v1/contacts` |
| `client.Contacts.Get(ctx, idOrEmail)` | `GET /v1/contacts/{id}` |
| `client.Contacts.Update(ctx, idOrEmail, params)` | `PATCH /v1/contacts/{id}` |
| `client.Contacts.Delete(ctx, idOrEmail)` | `DELETE /v1/contacts/{id}` |
| `client.Contacts.Segments(ctx, idOrEmail, page)` | `GET /v1/contacts/{id}/segments` |
| `client.Contacts.AddToSegment(ctx, idOrEmail, segmentID)` | `POST /v1/contacts/{id}/segments/{segment_id}` |
| `client.Contacts.RemoveFromSegment(ctx, idOrEmail, segmentID)` | `DELETE /v1/contacts/{id}/segments/{segment_id}` |
| `client.Broadcasts.Create(ctx, params)` | `POST /v1/broadcasts` |
| `client.Broadcasts.List(ctx, page)` | `GET /v1/broadcasts` |
| `client.Broadcasts.Get(ctx, id)` | `GET /v1/broadcasts/{id}` |
| `client.Broadcasts.Update(ctx, id, params)` | `PATCH /v1/broadcasts/{id}` |
| `client.Broadcasts.Test(ctx, id, to)` | `POST /v1/broadcasts/{id}/test` |
| `client.Broadcasts.Send(ctx, id)` | `POST /v1/broadcasts/{id}/send` |
| `client.Broadcasts.Schedule(ctx, id, at)` | `POST /v1/broadcasts/{id}/send` |
| `client.Broadcasts.Cancel(ctx, id)` | `POST /v1/broadcasts/{id}/cancel` |
| `client.Broadcasts.Duplicate(ctx, id)` | `POST /v1/broadcasts/{id}/duplicate` |
| `client.Broadcasts.Delete(ctx, id)` | `DELETE /v1/broadcasts/{id}` |

```go
segment, err := client.Segments.Create(ctx, "Newsletter")
_, err = client.Contacts.Create(ctx, robase.ContactParams{
	Email: "ada@example.com", FirstName: "Ada",
	Segments: []robase.SegmentRef{{ID: segment.ID}},
})

id, err := client.Broadcasts.Create(ctx, robase.BroadcastParams{
	SegmentID: segment.ID,
	From:      "Acme <news@mail.acme.com>",
	Subject:   "Hi {{{contact.first_name|there}}}",
	HTML:      "<p>News of the month.</p>",
})
err = client.Broadcasts.Send(ctx, id)

broadcast, err := client.Broadcasts.Get(ctx, id)
// broadcast.Status is "queued", "sending", "sent" or "failed".
```

A broadcast sends one email to each subscribed contact of the segment. Each
email has an unsubscribe link. A second `Contacts.Create` with the same email
is refused, so an import cannot subscribe a person again.

### Sandbox

A test key starts with `robe_test_`. With a test key, no message reaches a phone
and no real credit is used. `client.TestMode()` reports a test key.

| Method | Endpoint |
|---|---|
| `client.Sandbox.Inbox(ctx, params)` | `GET /v1/sandbox/inbox` |
| `client.Sandbox.Reset(ctx)` | `POST /v1/sandbox/reset` |

```go
client, _ := robase.New(os.Getenv("ROBASE_TEST_KEY"))

sent, _ := client.OTP.Send(ctx, robase.SendOTPParams{PhoneNumber: "+2348030000000"})
code := sent.Sandbox.Code // test keys only

page, _ := client.Sandbox.Inbox(ctx, robase.SandboxInboxParams{PhoneNumber: "+2348030000000"})
text := page.Data[0].Body // the full message text
```

The last 4 digits of the phone number select the result:

| Ending | Result |
|---|---|
| `0001` | Failed delivery report, credit refunded |
| `0002` | No delivery report |
| `0003` | Delivered by the fallback route |
| `0004` | Delivered after 60 seconds |
| `0005` | Blocked (SMS only) |
| `0006` | `402 insufficient_credits` |
| `0007` | `429 rate_limited` |
| other | Delivered after 2 seconds |

A test key can call `OTP`, `SMS`, `Sandbox`, `Requests` and `Events`. Other calls
return `robase.ErrSandboxUnsupported`.

### Requests and events

Read the API requests of the workspace and the webhook events Robase sent. A test
key reads the sandbox.

| Method | Endpoint |
|---|---|
| `client.Requests.List(ctx, params)` | `GET /v1/requests` |
| `client.Requests.Get(ctx, id)` | `GET /v1/requests/{id}` |
| `client.Events.List(ctx, params)` | `GET /v1/events` |
| `client.Events.Get(ctx, id)` | `GET /v1/events/{id}` |
| `client.Events.Replay(ctx, id)` | `POST /v1/events/{id}/replay` |

```go
// Find the refused requests of the last hour.
refused, _ := client.Requests.List(ctx, robase.ListRequestsParams{
	Status:     "error",
	ListParams: robase.ListParams{From: time.Now().Add(-time.Hour)},
})

// Send each failed webhook again, after you fix the endpoint.
failed, _ := client.Events.List(ctx, robase.ListEventsParams{Status: robase.EventFailed})
for _, event := range failed.Data {
	if _, err := client.Events.Replay(ctx, event.ID); err != nil {
		return err
	}
}
```

A request ID is the `Robase-Request-Id` response header. An event ID is the
`X-Robase-Delivery-Id` header of the webhook. A replay goes to the endpoint URL
that is saved now, has the same delivery ID, and needs a full API key.

## Errors

Every non-2xx response comes back as `*robase.Error`. Match on the sentinels
rather than on message text:

```go
if errors.Is(err, robase.ErrInsufficientCredits) {
    // top up and retry
}

var apiErr *robase.Error
if errors.As(err, &apiErr) {
    log.Printf("%s: %s (HTTP %d)", apiErr.Type, apiErr.Message, apiErr.StatusCode)
}
```

| Sentinel | HTTP | Meaning |
|---|---|---|
| `ErrValidation` | 400 | Request body failed validation |
| `ErrInvalidPhone` | 400 | `phone_number` isn't valid E.164 |
| `ErrCountryNotSupported` | 400 | No route to that destination |
| `ErrUnauthorized` | 401 | Missing or unknown API key |
| `ErrInsufficientCredits` | 402 | Balance below the send cost |
| `ErrSpamDetected` | 403 | Anti-spam blocked the message |
| `ErrOTPNotFound` / `ErrSMSNotFound` | 404 | No such record |
| `ErrSenderIDRequired` | 422 | The workspace needs its own approved sender ID |
| `ErrSenderIDNotApproved` | 422 | `SenderID` is not an approved name for the country |
| `ErrSenderIDNetworkPending` | 422 | The network has not approved the sender ID |
| `ErrOTPExpired` | 409 | OTP TTL elapsed |
| `ErrOTPAlreadyVerified` | 409 | OTP already consumed |
| `ErrMaxAttempts` | 409 | Too many wrong codes |
| `ErrRateLimited` | 429 | Rate limit tripped; see `Error.RetryAfter` |
| `ErrInternal` | 5xx | Server-side failure |

When anti-spam blocks a message, `Error.Detail` carries `score`, `category` and
`reason`.

## Retries and idempotency

Network errors, `429`s and `5xx`s are retried with exponential backoff and full
jitter, honouring `Retry-After` when the server sends it. Every `POST` carries an
auto-generated `Idempotency-Key`, and a retry reuses the same key — so a retried
send replays the original response instead of charging you twice.

To reuse a key across processes (say, keyed on your own order ID), pass it
explicitly:

```go
client.SMS.Send(ctx, params, robase.WithIdempotencyKey("order-"+orderID))
```

Keys are honoured for 24 hours.

## Webhooks

Robase signs every delivery with `X-Robase-Signature` — a hex HMAC-SHA256 of the
raw body under your webhook secret.

```go
func handler(w http.ResponseWriter, r *http.Request) {
    body, err := io.ReadAll(r.Body)
    if err != nil {
        http.Error(w, "bad request", http.StatusBadRequest)
        return
    }

    payload, err := robase.ParseWebhook(body, r.Header.Get(robase.SignatureHeader), secret)
    if err != nil {
        http.Error(w, "bad signature", http.StatusUnauthorized)
        return
    }

    switch payload.Event {
    case robase.EventOTPVerified:
        data, _ := payload.OTPData()
        log.Println("verified", data.ID)
    case robase.EventSMSDelivered:
        data, _ := payload.SMSData()
        log.Println("delivered", data.ID)
    case robase.EventCreditLow:
        data, _ := payload.CreditData()
        log.Println("balance low", data.Balance)
    }

    w.WriteHeader(http.StatusOK)
}
```

Verify against the **raw** bytes — re-encoding the JSON changes the signature.

Events: `otp.sent`, `otp.delivered`, `otp.verified`, `otp.expired`, `otp.failed`,
`sms.sent`, `sms.delivered`, `sms.failed`, `credit_balance.low`,
`credit_balance.exhausted`, `credit_balance.topped_up`.

## Command line

The `robase` command sends email and manages domains from a terminal. It uses this SDK.

```bash
go install github.com/mantissatech/robase-sdk-go/cmd/robase@latest
export ROBASE_API_KEY=robe_...

robase emails send --from "Acme <hello@mail.acme.com>" --to ada@example.com \
  --subject "Your receipt" --text "Thank you for your order"
robase emails list --limit 10
robase emails get EMAIL_ID

robase domains create mail.acme.com   # prints the DNS records
robase domains verify DOMAIN_ID
robase domains list
```

Add `--json` to a command to print the API answer as JSON. `--to`, `--cc` and `--bcc` take more than one address, with commas or as a repeated flag. `--html-file` reads the HTML body from a file. A test key (`robe_test_`) sends no real email.

The exit code is 0 for success, 1 for an API error and 2 for a wrong command.

## Countries and guides

Robase lists prepaid routes for Nigeria, Ghana, Kenya, South Africa, Benin,
Côte d'Ivoire, the United Kingdom and the United States. The current list and
prices are on the [pricing page](https://robase.dev/pricing) and at
`GET /v1/pricing`.

| Country | SMS OTP API | Transactional SMS API |
| --- | --- | --- |
| Nigeria | [Guide](https://robase.dev/guides/sms-otp-api-nigeria) | [Guide](https://robase.dev/guides/transactional-sms-api-nigeria) |
| Ghana | [Page](https://robase.dev/sms-otp-api/ghana) | [Page](https://robase.dev/transactional-sms-api/ghana) |
| Kenya | [Page](https://robase.dev/sms-otp-api/kenya) | [Page](https://robase.dev/transactional-sms-api/kenya) |
| South Africa | [Page](https://robase.dev/sms-otp-api/south-africa) | [Page](https://robase.dev/transactional-sms-api/south-africa) |
| Benin | [Page](https://robase.dev/sms-otp-api/benin) | [Page](https://robase.dev/transactional-sms-api/benin) |
| Côte d'Ivoire | [Page](https://robase.dev/sms-otp-api/cote-divoire) | [Page](https://robase.dev/transactional-sms-api/cote-divoire) |

API reference: [docs.robase.dev](https://docs.robase.dev).

## Development

```bash
go test ./...
go vet ./...
```

## License

MIT
