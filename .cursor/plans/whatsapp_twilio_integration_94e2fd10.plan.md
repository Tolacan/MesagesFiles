---
name: WhatsApp Twilio Integration
overview: Integrate Twilio WhatsApp messaging to send result notifications and download verification codes, replace the debug_code mechanism in production, handle incoming opt-in messages, and process status webhooks.
todos:
  - id: twilio-dep
    content: Add `github.com/twilio/twilio-go` dependency to go.mod
    status: pending
  - id: domain-errors
    content: Add ErrWhatsAppMessageNotFound and ErrWhatsAppNotVerified to domain errors
    status: pending
  - id: twilio-provider
    content: Create TwilioProvider implementing MessagingProvider in internal/infrastructure/messaging/twilio_provider.go
    status: pending
  - id: wa-message-repo
    content: Create WhatsAppMessageRepository in internal/infrastructure/database/repositories/whatsapp_message_repo.go
    status: pending
  - id: notification-service
    content: Create NotificationService in internal/services/notification_service.go with send+log+degradation logic
    status: pending
  - id: modify-result-service
    content: Add NotificationService to ResultService; call NotifyResultReady in Publish()
    status: pending
  - id: modify-download-service
    content: Add NotificationService to DownloadService; call SendDownloadCode in Initiate()
    status: pending
  - id: webhook-dtos
    content: Create webhook request/response DTOs (Twilio form payloads and TwiML responses)
    status: pending
  - id: webhook-handler
    content: Create WebhookHandler with Status and Incoming endpoints
    status: pending
  - id: twilio-middleware
    content: Create Twilio signature validation middleware
    status: pending
  - id: resend-optin
    content: Add POST /clients/:id/resend-optin endpoint to ClientHandler
    status: pending
  - id: wiring
    content: Wire everything in main.go and router.go
    status: pending
  - id: docs
    content: Update docs/api-reference.md with webhook endpoints, opt-in flow, and notification docs
    status: pending
isProject: false
---

# WhatsApp/Twilio Integration Plan

## Context

The project already has all the foundational pieces defined but not yet implemented:

- **Port**: `[internal/domain/ports/messaging.go](internal/domain/ports/messaging.go)` defines `MessagingProvider` with `SendVerificationOptIn`, `SendResultNotification`, and `SendDownloadCode`
- **Entity**: `[internal/domain/entities/whatsapp_message.go](internal/domain/entities/whatsapp_message.go)` defines the `WhatsAppMessage` entity with template types and statuses
- **DB migration**: `[007_create_whatsapp_messages.up.sql](internal/infrastructure/database/migrations/007_create_whatsapp_messages.up.sql)` already creates the `whatsapp_messages` table
- **Repository port**: `[internal/domain/ports/repositories.go](internal/domain/ports/repositories.go)` defines `WhatsAppMessageRepository` interface
- **Config**: `[internal/config/config.go](internal/config/config.go)` already loads all Twilio env vars (`TWILIO_ACCOUNT_SID`, `TWILIO_AUTH_TOKEN`, `TWILIO_WHATSAPP_FROM`, template SIDs, webhook URL)

What is **missing**: concrete implementations, service orchestration, webhook handlers, and wiring.

---

## Architecture

```mermaid
flowchart TB
    subgraph handlers [Handlers]
        RH[ResultHandler]
        DH[DownloadHandler]
        WH[WebhookHandler]
    end

    subgraph services [Services]
        RS[ResultService]
        DS[DownloadService]
        NS[NotificationService]
    end

    subgraph infra [Infrastructure]
        TP[TwilioProvider]
        WR[WhatsAppMessageRepo]
    end

    RH --> RS
    DH --> DS
    WH --> NS

    RS -->|"Publish: notify result ready"| NS
    DS -->|"Initiate: send code"| NS
    NS --> TP
    NS --> WR
    NS -->|"decrypt phone"| CP[CryptoProvider]
    NS -->|"get client"| CR[ClientRepository]
    TP -->|"Twilio REST API"| TW[Twilio WhatsApp]
```



---

## Files to Create (7 new files)


| File                                                                     | Purpose                                                           |
| ------------------------------------------------------------------------ | ----------------------------------------------------------------- |
| `internal/infrastructure/messaging/twilio_provider.go`                   | Implements `ports.MessagingProvider` using Twilio Go SDK          |
| `internal/infrastructure/database/repositories/whatsapp_message_repo.go` | Implements `ports.WhatsAppMessageRepository`                      |
| `internal/services/notification_service.go`                              | Orchestrates send + log + phone decryption + graceful degradation |
| `internal/handlers/webhook_handler.go`                                   | Twilio status and incoming webhook endpoints                      |
| `internal/dto/requests/webhook_req.go`                                   | DTOs for Twilio webhook form payloads                             |
| `internal/dto/responses/webhook_resp.go`                                 | TwiML response DTOs                                               |
| `internal/middleware/twilio_signature.go`                                | Validates `X-Twilio-Signature` header for webhook security        |


## Files to Modify (5 existing files)


| File                                    | Change                                                                                |
| --------------------------------------- | ------------------------------------------------------------------------------------- |
| `internal/services/result_service.go`   | Add `NotificationService` dependency; call `NotifyResultReady` after publish          |
| `internal/services/download_service.go` | Add `NotificationService` dependency; call `SendDownloadCode` after generating code   |
| `cmd/server/main.go`                    | Wire `TwilioProvider`, `WhatsAppMessageRepo`, `NotificationService`, `WebhookHandler` |
| `internal/router/router.go`             | Add webhook routes and `WebhookHandler` parameter                                     |
| `docs/api-reference.md`                 | Document webhook endpoints, opt-in flow, and notification behavior                    |


---

## Detailed Design

### 1. TwilioProvider (`internal/infrastructure/messaging/twilio_provider.go`)

Implements `ports.MessagingProvider`. Uses `github.com/twilio/twilio-go` SDK.

```go
type TwilioProvider struct {
    client        *twilio.RestClient
    fromNumber    string
    resultTplSID  string
    codeTplSID    string
    optInTplSID   string
}
```

- `SendVerificationOptIn` -- sends opt-in template via Content API
- `SendResultNotification` -- sends result-ready template with download link
- `SendDownloadCode` -- sends the 6-digit code via template
- All methods return the Twilio `MessageSID`
- Phone numbers formatted as `whatsapp:+52XXXXXXXXXX`

### 2. WhatsAppMessageRepository (`internal/infrastructure/database/repositories/whatsapp_message_repo.go`)

Standard repository following the existing patterns (see `[admin_user_repo.go](internal/infrastructure/database/repositories/admin_user_repo.go)`):

- `Create`, `GetBySID`, `Update`, `List`
- Maps `pgx.ErrNoRows` to a new domain error `ErrWhatsAppMessageNotFound`

### 3. NotificationService (`internal/services/notification_service.go`)

Orchestration layer between the services and Twilio:

```go
type NotificationService struct {
    messaging   ports.MessagingProvider
    messageRepo ports.WhatsAppMessageRepository
    clientRepo  ports.ClientRepository
    crypto      ports.CryptoProvider
    labName     string
    downloadURL string
    enabled     bool
}
```

Key methods:

- `**NotifyResultReady(ctx, clientID, resultID, downloadToken)**`
  - Decrypts client phone, builds download URL
  - Calls `messaging.SendResultNotification`
  - Logs the `WhatsAppMessage` with `template_type = result_notification`
  - If `enabled == false` (no Twilio creds), logs a warning and returns nil
- `**SendDownloadCode(ctx, clientID, resultID, code)**`
  - Decrypts client phone
  - Calls `messaging.SendDownloadCode`
  - Logs with `template_type = download_code`
  - Graceful degradation if not enabled
- `**SendOptInRequest(ctx, clientID)**`
  - Decrypts client phone
  - Calls `messaging.SendVerificationOptIn`
  - Logs with `template_type = verification_optin`
- `**HandleStatusUpdate(ctx, messageSID, status, errorCode, errorMessage)**`
  - Finds message by SID, updates status and timestamps
- `**HandleIncomingOptIn(ctx, fromPhone, body)**`
  - If body (trimmed, uppercased) == "SI", find client by phone hash
  - Set `WhatsAppVerified = true`, `WhatsAppOptedInAt = now`
  - Return response indicating opt-in success

### 4. Modify ResultService

Add `NotificationService` as optional dependency:

```go
type ResultService struct {
    // ... existing fields ...
    notifier *NotificationService  // can be nil
}
```

In `Publish()`, after `ensureDownload`, call:

```go
if s.notifier != nil {
    go s.notifier.NotifyResultReady(ctx, result.ClientID, result.ID, download.DownloadToken)
}
```

The notification is fire-and-forget (goroutine with its own context) so publishing is not blocked by Twilio.

### 5. Modify DownloadService

Add `NotificationService` as optional dependency:

```go
type DownloadService struct {
    // ... existing fields ...
    notifier *NotificationService  // can be nil
}
```

In `Initiate()`, after storing the code hash, call:

```go
if s.notifier != nil {
    go s.notifier.SendDownloadCode(ctx, download.ClientID, &download.ResultID, code)
}
```

The `debug_code` in development mode stays as-is for local testing.

### 6. WebhookHandler (`internal/handlers/webhook_handler.go`)

Two endpoints:

- `**POST /webhooks/twilio/status**` -- Twilio sends form-encoded status callbacks
  - Parse: `MessageSid`, `MessageStatus`, `ErrorCode`, `ErrorMessage`
  - Call `NotificationService.HandleStatusUpdate`
  - Return 200 OK (empty TwiML or 204)
- `**POST /webhooks/twilio/incoming**` -- Twilio sends incoming messages
  - Parse: `From`, `Body`, `MessageSid`
  - Call `NotificationService.HandleIncomingOptIn`
  - Return TwiML response (confirmation or instruction message)

### 7. Twilio Signature Middleware (`internal/middleware/twilio_signature.go`)

- Validates `X-Twilio-Signature` header using `TWILIO_AUTH_TOKEN`
- Applied only to `/webhooks/twilio/*` routes
- Skipped in development mode for easier testing

### 8. Router Changes

Add webhook group in `[router.go](internal/router/router.go)`:

```go
webhooks := api.Group("/webhooks/twilio")
webhooks.Post("/status", webhookHandler.Status)
webhooks.Post("/incoming", webhookHandler.Incoming)
```

Optionally apply signature validation middleware to this group.

### 9. Opt-in Resend Endpoint

Add to clients group in router:

```go
clients.Post("/:id/resend-optin", middleware.RequireRoles(...), clientHandler.ResendOptIn)
```

This calls `NotificationService.SendOptInRequest` to re-send the opt-in template.

### 10. Wiring in main.go

```go
twilioProvider := messaging.NewTwilioProvider(cfg.TwilioAccountSID, cfg.TwilioAuthToken, ...)
waMessageRepo := repositories.NewWhatsAppMessageRepository(dbPool)
notificationService := services.NewNotificationService(twilioProvider, waMessageRepo, clientRepo, cryptoProvider, cfg.LabName, cfg.DownloadBaseURL)

resultService := services.NewResultService(resultRepo, orderRepo, downloadRepo, storage, cfg.DownloadLinkTTL, notificationService)
downloadService := services.NewDownloadService(downloadRepo, resultRepo, storage, cfg.VerificationCodeTTL, 5*time.Minute, cfg.IsDevelopment(), notificationService)

webhookHandler := handlers.NewWebhookHandler(notificationService)
```

### 11. Dependency

Add `github.com/twilio/twilio-go` to `go.mod`.

### 12. New Domain Error

Add to `[errors.go](internal/domain/errors/errors.go)`:

```go
ErrWhatsAppMessageNotFound = NewDomainError("WA_MESSAGE_NOT_FOUND", "whatsapp message not found", 404)
ErrWhatsAppNotVerified     = NewDomainError("WHATSAPP_NOT_VERIFIED", "client has not opted in to whatsapp", 422)
```

---

## Graceful Degradation Strategy

The system must work without Twilio credentials (local dev):

- `NotificationService.enabled` is `false` when `TWILIO_ACCOUNT_SID` is empty
- When disabled, all send methods log a warning with the message details and return nil
- The `debug_code` mechanism in `DownloadService` remains active in development mode
- This ensures zero breaking changes to the existing dev workflow

---

## Documentation

Update `[docs/api-reference.md](docs/api-reference.md)` to add:

- WhatsApp / Webhooks section with `POST /webhooks/twilio/status` and `POST /webhooks/twilio/incoming`
- Opt-in flow description
- `POST /clients/:id/resend-optin` endpoint
- Updated Download section noting WhatsApp code delivery in production
- WhatsAppMessage reference model

