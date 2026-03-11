---
name: Final Backend Features
overview: "Implement the three remaining backend feature groups: Admin Users CRUD (service + handler + routes), Audit Log (repo + service + handler + integration), and transversal features (logout endpoint + Redis-backed rate limiting)."
todos:
  - id: logout
    content: Add Logout method to AuthService, LogoutRequest DTO, Logout handler, and /auth/logout route
    status: pending
  - id: admin-users-dtos
    content: Create request/response DTOs for admin user CRUD (CreateAdminUserRequest, UpdateAdminUserRequest, AdminUserResponse)
    status: pending
  - id: admin-users-service
    content: Create AdminUserService with Create, GetByID, List, Update, Deactivate. Add RevokeAllByUserID to RefreshTokenRepository
    status: pending
  - id: admin-users-handler
    content: Create AdminUserHandler with HTTP handlers, wire in main.go and router.go
    status: pending
  - id: audit-repo
    content: Implement AuditLogRepository (pgx), add AuditLogFilter to ports, create audit_log_repo.go
    status: pending
  - id: audit-service
    content: Create AuditService with Log() and List() methods, create AuditHandler and audit DTOs
    status: pending
  - id: audit-integration
    content: Inject AuditService into AuthService, ClientService, OrderService, ResultService, AdminUserService, DownloadService and add audit log calls
    status: pending
  - id: rate-limiting
    content: Create rate_limiter.go middleware with Redis store, apply rate limits to auth/api/download/webhook route groups
    status: pending
isProject: false
---

# Final Backend Features -- Admin Users, Audit Log, Logout, Rate Limiting

## Current State Summary

Infrastructure already in place:

- `AdminUser` entity, `AdminUserRepository` (port + pgx implementation) -- full CRUD methods exist
- `AuditLog` entity, `AuditLogRepository` port interface (Create + List) -- **no implementation file**
- Migration `008_create_audit_log` -- table already in DB
- `RefreshTokenRepository` has `RevokeByTokenHash` -- ready for logout
- Redis connected via `RedisCache` in `[internal/infrastructure/cache/redis_cache.go](internal/infrastructure/cache/redis_cache.go)`
- Fiber v2 with `gofiber/fiber/v2/middleware/limiter` available (not yet imported)

---

## Feature 1: Admin Users CRUD

The repository layer (`AdminUserRepository`) is already complete. We need the service, handler, DTOs, and routes.

### Files to create

- `internal/services/admin_user_service.go` -- `AdminUserService` with Create, GetByID, List, Update, Deactivate
- `internal/handlers/admin_user_handler.go` -- `AdminUserHandler` with HTTP handlers
- `internal/dto/requests/admin_user_req.go` -- `CreateAdminUserRequest`, `UpdateAdminUserRequest`
- `internal/dto/responses/admin_user_resp.go` -- `AdminUserResponse`

### Files to modify

- `[internal/router/router.go](internal/router/router.go)` -- add `/admin/users` group (superadmin only per RBAC matrix)
- `[cmd/server/main.go](cmd/server/main.go)` -- wire `AdminUserService` and `AdminUserHandler`

### Key logic

- `Create`: validate input, hash password, enforce license_number for chemist role, create via repo. Only superadmin can create users (RBAC at route level)
- `Update`: update name, email, role, license_number. Password change optional (only if provided). Cannot change own role
- `Deactivate`: set `is_active = false`, revoke all active refresh tokens for that user
- `List`: paginated listing with role filter support

### Routes (all under `AuthRequired` + `RequireRoles(superadmin)`)

```
POST   /api/v1/admin/users              -> Create
GET    /api/v1/admin/users              -> List
GET    /api/v1/admin/users/:id          -> GetByID
PUT    /api/v1/admin/users/:id          -> Update
PATCH  /api/v1/admin/users/:id/deactivate -> Deactivate
```

### Port changes

- Add `RevokeAllByUserID(ctx, userID)` to `RefreshTokenRepository` interface and implementation (needed for deactivate)
- Optionally add `AdminUserFilter` struct with `Role` and `IsActive` fields to `ports.AdminUserRepository.List`

---

## Feature 2: Audit Log

The entity and DB migration exist. We need the repository implementation, service, handler, DTOs, and integration into existing services.

### Files to create

- `internal/infrastructure/database/repositories/audit_log_repo.go` -- implements `AuditLogRepository`
- `internal/services/audit_service.go` -- `AuditService` wrapping the repo with convenience methods
- `internal/handlers/audit_handler.go` -- `AuditHandler` for listing
- `internal/dto/responses/audit_resp.go` -- `AuditLogResponse`

### Files to modify

- `[internal/domain/ports/repositories.go](internal/domain/ports/repositories.go)` -- enhance `AuditLogRepository.List` to accept an `AuditLogFilter` (user_id, action, entity_type, date range)
- `[internal/router/router.go](internal/router/router.go)` -- add `GET /admin/audit` route (superadmin only)
- `[cmd/server/main.go](cmd/server/main.go)` -- wire `AuditLogRepository`, `AuditService`, `AuditHandler`

### Audit integration into existing services

Inject `AuditService` into these services and log key actions:

- `AuthService`: login success/failure, register, logout
- `ClientService`: create, update, suspend
- `OrderService`: create, update status
- `ResultService`: upload, verify, publish
- `AdminUserService`: create, update, deactivate
- `DownloadService`: initiate, verify (successful download)

Each audit entry captures: `user_id`, `user_type` (admin/system), `action` string (e.g. `"client.created"`), `entity_type`, `entity_id`, `ip_address`, `user_agent`, and optional `details` JSONB.

### Route

```
GET /api/v1/admin/audit  -> List (superadmin only, paginated, filterable)
```

Query params: `?user_id=&action=&entity_type=&from=&to=&page=&per_page=`

---

## Feature 3: POST /auth/logout

### Files to modify

- `[internal/services/auth_service.go](internal/services/auth_service.go)` -- add `Logout(ctx, refreshToken)` method: hash the token, revoke via repo
- `[internal/handlers/auth_handler.go](internal/handlers/auth_handler.go)` -- add `Logout` handler
- `[internal/dto/requests/auth_req.go](internal/dto/requests/auth_req.go)` -- add `LogoutRequest` DTO (contains `refresh_token`)
- `[internal/router/router.go](internal/router/router.go)` -- add `auth.Post("/logout", middleware.AuthRequired(jwtManager), authHandler.Logout)`

### Logic

1. Parse `refresh_token` from body
2. Hash it with SHA-256
3. Look up in DB, verify it belongs to the authenticated user (`c.Locals("user_id")`)
4. Revoke via `RevokeByTokenHash`
5. Return `200 { success: true, message: "logged out successfully" }`

---

## Feature 4: Rate Limiting with Redis

### Files to create

- `internal/middleware/rate_limiter.go` -- factory functions that return configured Fiber limiter middleware

### Files to modify

- `[internal/router/router.go](internal/router/router.go)` -- apply rate limiters to route groups
- `[cmd/server/main.go](cmd/server/main.go)` -- pass Redis client to router for rate limiter store

### Implementation

Use `github.com/gofiber/fiber/v2/middleware/limiter` with `github.com/gofiber/storage/redis/v3` as the backing store. This provides distributed rate limiting out of the box.

### Rate limit tiers (per the original plan)

- **Auth endpoints** (login, register, refresh): 5 requests / 1 min / IP
- **API general** (all authenticated routes): 60 requests / 1 min / user (keyed by JWT user_id)
- **Download (public)**: 10 requests / 1 min / IP
- **Webhooks (Twilio)**: 100 requests / 1 min / IP

### Dependency

Add `github.com/gofiber/storage/redis/v3` to `go.mod` for the Fiber Redis storage adapter.

---

## Dependency Graph

```mermaid
graph TD
    subgraph feature1 [Admin Users CRUD]
        AUS[AdminUserService] --> AUR[AdminUserRepository already exists]
        AUH[AdminUserHandler] --> AUS
        AUDto[Admin User DTOs]
    end
    subgraph feature2 [Audit Log]
        ALR[AuditLogRepository impl] --> ALPort[AuditLogRepository port]
        ALS[AuditService] --> ALR
        ALH[AuditHandler] --> ALS
        ALDto[Audit Log DTOs]
    end
    subgraph feature3 [Logout]
        AuthLogout[AuthService.Logout] --> RTR[RefreshTokenRepository already exists]
    end
    subgraph feature4 [Rate Limiting]
        RLM[rate_limiter.go middleware] --> RedisStore[Redis storage adapter]
    end
    feature2 --> feature1
    feature2 --> feature3
```



Feature 2 (Audit Log) depends on features 1 and 3 being built first because it integrates audit logging calls into those services. Feature 4 (Rate Limiting) is independent and can be done in parallel.

---

## Implementation Order

1. **Logout** -- smallest change, modifies `AuthService` which Feature 2 will inject into
2. **Admin Users CRUD** -- service + handler + DTOs + routes
3. **Audit Log** -- repo + service + handler + integration across all services
4. **Rate Limiting** -- independent middleware + router wiring

