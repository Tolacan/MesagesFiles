# Plan de Desarrollo: Backend API en Go
Sistema de laboratorio clínico con entrega de resultados vía WhatsApp. Este plan cubre exclusivamente la arquitectura, estructura, capas, validaciones y protocolos del servicio backend.
## 1. Arquitectura de Software
### 1.1 Patrón: Clean Architecture (adaptada)
Se organiza el backend en capas concéntricas con dependencias hacia adentro. La capa interna (dominio) no depende de ninguna externa.
```warp-runnable-command
┌──────────────────────────────────────────────┐
│              HTTP / Handlers                 │  ← Capa de Transporte
│  (Fiber routes, request/response DTOs)       │
├──────────────────────────────────────────────┤
│              Services (Use Cases)             │  ← Capa de Aplicación
│  (Lógica de negocio, orquestación)           │
├──────────────────────────────────────────────┤
│              Domain (Entities + Interfaces)   │  ← Capa de Dominio
│  (Modelos, reglas de negocio, ports)         │
├──────────────────────────────────────────────┤
│              Infrastructure (Adapters)        │  ← Capa de Infraestructura
│  (PostgreSQL, Redis, Supabase Storage,       │
│   Twilio, JWT, Crypto)                       │
└──────────────────────────────────────────────┘
```
**Razón**: Permite testear la lógica de negocio sin dependencias externas, intercambiar proveedores (ej: Supabase → Azure) implementando la misma interfaz, y mantener el código organizado a medida que crece.
### 1.2 Framework HTTP: Fiber v2
* Alto rendimiento (basado en fasthttp).
* API similar a Express (familiar para quienes vienen de Node).
* Soporte nativo de middleware, grupos de rutas, rate limiting.
* Alternativa viable: Echo. Ambos son buenos; Fiber tiene ventaja en throughput para este volumen.
## 2. Estructura de Directorios del Proyecto
```warp-runnable-command
lab-api/
├── cmd/
│   └── server/
│       └── main.go                 # Punto de entrada, bootstrap, DI
├── internal/
│   ├── config/
│   │   └── config.go               # Carga de env vars, validación de config
│   ├── domain/
│   │   ├── entities/
│   │   │   ├── client.go            # Entidad Client
│   │   │   ├── admin_user.go        # Entidad AdminUser
│   │   │   ├── order.go             # Entidad Order + OrderItem
│   │   │   ├── result.go            # Entidad Result
│   │   │   ├── service_catalog.go   # Entidad ServiceCatalog
│   │   │   ├── whatsapp_message.go  # Entidad WhatsAppMessage
│   │   │   ├── result_download.go   # Entidad ResultDownload
│   │   │   └── audit_log.go         # Entidad AuditLog
│   │   ├── errors/
│   │   │   └── errors.go            # Errores de dominio tipados
│   │   └── ports/
│   │       ├── repositories.go      # Interfaces de repositorios (DB)
│   │       ├── storage.go           # Interface StorageProvider
│   │       ├── messaging.go         # Interface MessagingProvider (WhatsApp/SMS)
│   │       ├── cache.go             # Interface CacheProvider
│   │       └── crypto.go            # Interface CryptoProvider
│   ├── services/
│   │   ├── auth_service.go          # Login, refresh, logout, MFA
│   │   ├── client_service.go        # CRUD clientes, verificación WhatsApp
│   │   ├── order_service.go         # Gestión de órdenes
│   │   ├── result_service.go        # Upload, verify, publish, delivery flow
│   │   ├── catalog_service.go       # CRUD catálogo
│   │   ├── admin_user_service.go    # CRUD usuarios administrativos
│   │   ├── download_service.go      # Generación de tokens, validación de códigos
│   │   ├── whatsapp_service.go      # Orquestación de envío de mensajes
│   │   └── audit_service.go         # Registro de auditoría
│   ├── handlers/
│   │   ├── auth_handler.go
│   │   ├── client_handler.go
│   │   ├── order_handler.go
│   │   ├── result_handler.go
│   │   ├── catalog_handler.go
│   │   ├── admin_user_handler.go
│   │   ├── download_handler.go      # Endpoints públicos de descarga
│   │   ├── webhook_handler.go       # Twilio status callbacks
│   │   └── health_handler.go
│   ├── middleware/
│   │   ├── auth.go                  # JWT validation
│   │   ├── rbac.go                  # Role-based access control
│   │   ├── rate_limiter.go          # Rate limiting (Redis-backed)
│   │   ├── request_logger.go        # Structured logging + correlation ID
│   │   ├── cors.go                  # CORS configuration
│   │   ├── request_id.go            # X-Request-ID generation
│   │   └── error_handler.go         # Global error handler
│   ├── dto/
│   │   ├── requests/
│   │   │   ├── auth_req.go          # LoginRequest, RefreshRequest
│   │   │   ├── client_req.go        # CreateClientRequest, UpdateClientRequest
│   │   │   ├── order_req.go         # CreateOrderRequest
│   │   │   ├── result_req.go        # UploadResultRequest, VerifyResultRequest
│   │   │   ├── catalog_req.go
│   │   │   └── download_req.go      # VerifyCodeRequest
│   │   └── responses/
│   │       ├── common.go            # APIResponse[T], PaginatedResponse[T], ErrorResponse
│   │       ├── auth_resp.go
│   │       ├── client_resp.go
│   │       ├── order_resp.go
│   │       ├── result_resp.go
│   │       └── download_resp.go
│   ├── infrastructure/
│   │   ├── database/
│   │   │   ├── postgres.go          # Conexión pool, pgx
│   │   │   ├── migrations/          # SQL migrations (golang-migrate)
│   │   │   │   ├── 001_create_clients.up.sql
│   │   │   │   ├── 001_create_clients.down.sql
│   │   │   │   ├── 002_create_admin_users.up.sql
│   │   │   │   ├── ...
│   │   │   └── repositories/
│   │   │       ├── client_repo.go   # Implementación PostgreSQL
│   │   │       ├── order_repo.go
│   │   │       ├── result_repo.go
│   │   │       ├── catalog_repo.go
│   │   │       ├── admin_user_repo.go
│   │   │       ├── download_repo.go
│   │   │       ├── whatsapp_msg_repo.go
│   │   │       └── audit_repo.go
│   │   ├── storage/
│   │   │   └── supabase_storage.go  # Implementa ports.StorageProvider
│   │   ├── messaging/
│   │   │   ├── twilio_whatsapp.go   # Implementa ports.MessagingProvider
│   │   │   └── twilio_sms.go        # Fallback SMS
│   │   ├── cache/
│   │   │   └── redis_cache.go       # Implementa ports.CacheProvider (Upstash)
│   │   └── crypto/
│   │       └── aes_crypto.go        # AES-256-GCM encrypt/decrypt
│   ├── router/
│   │   └── router.go                # Definición de rutas y middleware groups
│   └── validator/
│       └── validator.go             # Validaciones custom + go-playground/validator
├── pkg/
│   ├── jwt/
│   │   └── jwt.go                   # Generación y validación de JWT
│   ├── hash/
│   │   └── hash.go                  # Bcrypt para passwords, SHA-256 para checksums
│   └── utils/
│       ├── pagination.go            # Helpers de paginación
│       ├── phone.go                 # Normalización y validación de teléfonos
│       └── order_number.go          # Generación de números de orden (LAB-YYYY-NNNNN)
├── migrations/                      # Directorio alternativo para migraciones standalone
├── scripts/
│   ├── seed.go                      # Datos de prueba
│   └── migrate.go                   # CLI helper para migraciones
├── .env.example
├── .env
├── Dockerfile
├── docker-compose.yml               # Para desarrollo local
├── Makefile
├── go.mod
├── go.sum
└── README.md
```
## 3. Dependencias Principales (Go Modules)
* **gofiber/fiber/v2** — Framework HTTP
* **jackc/pgx/v5** — Driver PostgreSQL (pool nativo, preparado para alto rendimiento)
* **golang-migrate/migrate** — Migraciones de BD
* **go-playground/validator/v10** — Validación de structs
* **golang-jwt/jwt/v5** — JWT
* **redis/go-redis/v9** — Cliente Redis
* **twilio/twilio-go** — SDK oficial Twilio
* **google/uuid** — Generación de UUID v4
* **rs/zerolog** — Structured logging (JSON, bajo overhead)
* **joho/godotenv** — Carga de .env en desarrollo
* **stretchr/testify** — Testing
## 4. Capas en Detalle
### 4.1 Capa de Dominio (internal/domain/)
Contiene las entidades de negocio y las interfaces (ports) que las capas externas deben implementar. **Cero dependencias externas.**
**Entidades** — Structs que representan los objetos de negocio con sus reglas de validación internas:
```go
// Ejemplo: domain/entities/result.go
type ResultStatus string
const (
    ResultStatusDraft     ResultStatus = "draft"
    ResultStatusVerified  ResultStatus = "verified"
    ResultStatusPublished ResultStatus = "published"
    ResultStatusDelivered ResultStatus = "delivered"
)
type Result struct {
    ID           uuid.UUID
    OrderID      uuid.UUID
    ClientID     uuid.UUID
    UploadedBy   uuid.UUID
    FilePath     string
    FileChecksum string
    VerifiedBy   *uuid.UUID    // nil hasta que otro químico verifique
    Status       ResultStatus
    UploadedAt   time.Time
    PublishedAt  *time.Time
    DeliveredAt  *time.Time
}
// Regla de negocio: solo otro químico puede verificar
func (r *Result) CanBeVerifiedBy(chemistID uuid.UUID) error {
    if r.Status != ResultStatusDraft {
        return ErrResultNotInDraft
    }
    if r.UploadedBy == chemistID {
        return ErrCannotVerifyOwnResult
    }
    return nil
}
```
**Ports (interfaces)** — Contratos que la infraestructura debe cumplir:
```go
// domain/ports/repositories.go
type ClientRepository interface {
    Create(ctx context.Context, client *entities.Client) error
    GetByID(ctx context.Context, id uuid.UUID) (*entities.Client, error)
    GetByPhoneHash(ctx context.Context, hash string) (*entities.Client, error)
    Update(ctx context.Context, client *entities.Client) error
    List(ctx context.Context, filter ClientFilter, page Pagination) ([]*entities.Client, int64, error)
}
// domain/ports/messaging.go
type MessagingProvider interface {
    SendVerificationOptIn(ctx context.Context, phoneNumber, labName string) (messageSID string, err error)
    SendResultNotification(ctx context.Context, phoneNumber, labName, orderNumber, downloadURL string) (string, error)
    SendDownloadCode(ctx context.Context, phoneNumber, code string) (string, error)
}
// domain/ports/storage.go
type StorageProvider interface {
    UploadPDF(ctx context.Context, filePath string, data io.Reader, contentType string) error
    GetSignedURL(ctx context.Context, filePath string, expiresIn time.Duration) (string, error)
    Delete(ctx context.Context, filePath string) error
}
```
### 4.2 Capa de Servicios / Casos de Uso (internal/services/)
Orquesta la lógica de negocio usando los ports. Cada servicio recibe sus dependencias por inyección (interfaces, no implementaciones concretas).
**Ejemplo: Flujo de publicación de resultado**
```go
// services/result_service.go
func (s *ResultService) PublishResult(ctx context.Context, resultID, publisherID uuid.UUID) error {
    result, err := s.resultRepo.GetByID(ctx, resultID)
    // 1. Validar que está en status "verified"
    if result.Status != entities.ResultStatusVerified {
        return domain.ErrResultNotVerified
    }
    // 2. Cambiar a "published"
    result.Status = entities.ResultStatusPublished
    result.PublishedAt = timePtr(time.Now())
    if err := s.resultRepo.Update(ctx, result); err != nil { ... }
    // 3. Programar envío de WhatsApp (con periodo de gracia de 30 min)
    s.scheduler.ScheduleAfter(30*time.Minute, func() {
        s.whatsappService.NotifyResultReady(ctx, result)
    })
    // 4. Audit log
    s.auditService.Log(ctx, AuditEntry{
        UserID: publisherID, Action: "result.published",
        EntityType: "result", EntityID: resultID,
    })
    return nil
}
```
**Ejemplo: Flujo de descarga con código de verificación**
```go
// services/download_service.go
func (s *DownloadService) InitiateDownload(ctx context.Context, token uuid.UUID) error {
    download, err := s.downloadRepo.GetByToken(ctx, token)
    // 1. Validar token no expirado
    if time.Now().After(download.ExpiresAt) {
        return domain.ErrDownloadLinkExpired
    }
    // 2. Validar que no haya sido usado
    if download.DownloadedAt != nil {
        return domain.ErrDownloadAlreadyUsed
    }
    // 3. Generar código de 6 dígitos, hashear y guardar
    code := generateSecureCode(6)
    download.VerificationCodeHash = hash.SHA256(code)
    download.CodeExpiresAt = time.Now().Add(10 * time.Minute)
    s.downloadRepo.Update(ctx, download)
    // 4. Enviar código por WhatsApp
    client, _ := s.clientRepo.GetByID(ctx, download.ClientID)
    phone := s.crypto.Decrypt(client.PhoneNumberEncrypted)
    s.messaging.SendDownloadCode(ctx, phone, code)
    return nil
}
func (s *DownloadService) VerifyAndDownload(ctx context.Context, token uuid.UUID, code string, ip string) (io.Reader, error) {
    download, _ := s.downloadRepo.GetByToken(ctx, token)
    // 1. Validar intentos (máx 3)
    if download.Attempts >= 3 {
        return nil, domain.ErrMaxAttemptsExceeded
    }
    download.Attempts++
    // 2. Validar código no expirado
    if time.Now().After(download.CodeExpiresAt) {
        return nil, domain.ErrCodeExpired
    }
    // 3. Verificar hash del código
    if hash.SHA256(code) != download.VerificationCodeHash {
        s.downloadRepo.Update(ctx, download)
        return nil, domain.ErrInvalidCode
    }
    // 4. Marcar como descargado
    download.DownloadedAt = timePtr(time.Now())
    download.IPAddress = ip
    s.downloadRepo.Update(ctx, download)
    // 5. Obtener URL firmada del PDF
    result, _ := s.resultRepo.GetByID(ctx, download.ResultID)
    signedURL, _ := s.storage.GetSignedURL(ctx, result.FilePath, 5*time.Minute)
    return signedURL, nil
}
```
### 4.3 Capa de Handlers / Transporte (internal/handlers/)
Recibe HTTP requests, valida input con DTOs, llama al servicio correspondiente, y transforma la respuesta.
```go
// handlers/result_handler.go
func (h *ResultHandler) Upload(c *fiber.Ctx) error {
    // 1. Parsear multipart form
    file, err := c.FormFile("pdf")
    // 2. Validar: solo PDF, max 10MB
    if err := validatePDFFile(file); err != nil {
        return fiber.NewError(fiber.StatusBadRequest, err.Error())
    }
    // 3. Parsear request body (orden, confirmación)
    var req requests.UploadResultRequest
    if err := c.BodyParser(&req); err != nil { ... }
    if err := h.validator.Validate(req); err != nil { ... }
    // 4. Extraer user del JWT (middleware ya validó)
    userID := c.Locals("user_id").(uuid.UUID)
    // 5. Llamar al servicio
    result, err := h.resultService.Upload(c.Context(), userID, req, file)
    // 6. Responder
    return c.Status(fiber.StatusCreated).JSON(responses.APIResponse[responses.ResultResponse]{
        Success: true,
        Data:    toResultResponse(result),
    })
}
```
### 4.4 Capa de Infraestructura (internal/infrastructure/)
Implementaciones concretas de los ports. Es la única capa que conoce detalles de tecnologías externas.
**Repositorios** — Usan pgx directamente (sin ORM) para máximo control y rendimiento:
```go
// infrastructure/database/repositories/client_repo.go
func (r *PostgresClientRepo) GetByPhoneHash(ctx context.Context, hash string) (*entities.Client, error) {
    query := `SELECT id, full_name, phone_number_encrypted, phone_number_hash,
              date_of_birth, government_id_encrypted, email, whatsapp_verified,
              status, created_at
              FROM clients WHERE phone_number_hash = $1`
    row := r.pool.QueryRow(ctx, query, hash)
    // scan into entity...
}
```
**Storage** — Supabase Storage via REST API (S3-compatible):
```go
// infrastructure/storage/supabase_storage.go
type SupabaseStorage struct {
    baseURL    string
    apiKey     string
    bucketName string
    httpClient *http.Client
}
func (s *SupabaseStorage) UploadPDF(ctx context.Context, path string, data io.Reader, contentType string) error {
    // POST a {baseURL}/storage/v1/object/{bucket}/{path}
}
func (s *SupabaseStorage) GetSignedURL(ctx context.Context, path string, exp time.Duration) (string, error) {
    // POST a {baseURL}/storage/v1/object/sign/{bucket}/{path}
}
```
## 5. Esquema de Base de Datos y Migraciones
### 5.1 Estrategia de Migraciones
* Herramienta: **golang-migrate** con driver pgx.
* Archivos `.up.sql` y `.down.sql` numerados secuencialmente.
* Se ejecutan al inicio de la aplicación (auto-migrate) o manualmente vía CLI/Makefile.
* En producción: ejecutar migraciones en un paso separado antes del deploy, nunca automáticamente.
### 5.2 Migración Inicial — Tablas Core
**001_create_clients.up.sql**
```SQL
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE TYPE client_status AS ENUM ('pending', 'verified', 'suspended');
CREATE TABLE clients (
    id                      UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    full_name               VARCHAR(200) NOT NULL,
    phone_number_encrypted  BYTEA NOT NULL,
    phone_number_hash       VARCHAR(64) NOT NULL UNIQUE,
    date_of_birth           DATE NOT NULL,
    government_id_encrypted BYTEA,
    email                   VARCHAR(254),
    whatsapp_verified       BOOLEAN NOT NULL DEFAULT FALSE,
    whatsapp_opted_in_at    TIMESTAMPTZ,
    status                  client_status NOT NULL DEFAULT 'pending',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_clients_phone_hash ON clients(phone_number_hash);
CREATE INDEX idx_clients_status ON clients(status);
CREATE INDEX idx_clients_created_at ON clients(created_at DESC);
```
**002_create_admin_users.up.sql**
```SQL
CREATE TYPE admin_role AS ENUM ('superadmin', 'chemist', 'receptionist');
CREATE TABLE admin_users (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    full_name        VARCHAR(200) NOT NULL,
    email            VARCHAR(254) NOT NULL UNIQUE,
    password_hash    VARCHAR(255) NOT NULL,
    role             admin_role NOT NULL,
    license_number   VARCHAR(50),
    mfa_secret       VARCHAR(64),
    mfa_enabled      BOOLEAN NOT NULL DEFAULT FALSE,
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    last_login_at    TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_admin_users_email ON admin_users(email);
CREATE INDEX idx_admin_users_role ON admin_users(role);
```
**003_create_service_catalog.up.sql**
```SQL
CREATE TABLE service_catalog (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name             VARCHAR(200) NOT NULL,
    description      TEXT,
    category         VARCHAR(100) NOT NULL,
    sample_type      VARCHAR(100) NOT NULL,
    turnaround_hours INTEGER NOT NULL DEFAULT 24,
    price            DECIMAL(10,2) NOT NULL,
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_catalog_category ON service_catalog(category);
CREATE INDEX idx_catalog_active ON service_catalog(is_active);
```
**004_create_orders.up.sql**
```SQL
CREATE TYPE order_status AS ENUM ('pending', 'in_progress', 'completed', 'delivered');
CREATE TABLE orders (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    client_id    UUID NOT NULL REFERENCES clients(id),
    order_number VARCHAR(20) NOT NULL UNIQUE,
    created_by   UUID NOT NULL REFERENCES admin_users(id),
    status       order_status NOT NULL DEFAULT 'pending',
    notes        TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_orders_client ON orders(client_id);
CREATE INDEX idx_orders_number ON orders(order_number);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_created_at ON orders(created_at DESC);
CREATE TABLE order_items (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id   UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    service_id UUID NOT NULL REFERENCES service_catalog(id),
    status     VARCHAR(20) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_order_items_order ON order_items(order_id);
```
**005_create_results.up.sql**
```SQL
CREATE TYPE result_status AS ENUM ('draft', 'verified', 'published', 'delivered');
CREATE TABLE results (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id      UUID NOT NULL REFERENCES orders(id),
    client_id     UUID NOT NULL REFERENCES clients(id),
    uploaded_by   UUID NOT NULL REFERENCES admin_users(id),
    file_path     VARCHAR(500) NOT NULL,
    file_checksum VARCHAR(64) NOT NULL,
    verified_by   UUID REFERENCES admin_users(id),
    status        result_status NOT NULL DEFAULT 'draft',
    uploaded_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    verified_at   TIMESTAMPTZ,
    published_at  TIMESTAMPTZ,
    delivered_at  TIMESTAMPTZ
);
CREATE INDEX idx_results_order ON results(order_id);
CREATE INDEX idx_results_client ON results(client_id);
CREATE INDEX idx_results_status ON results(status);
CREATE INDEX idx_results_uploaded_at ON results(uploaded_at DESC);
CREATE UNIQUE INDEX idx_results_checksum ON results(file_checksum);
```
**006_create_result_downloads.up.sql**
```SQL
CREATE TABLE result_downloads (
    id                      UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    result_id               UUID NOT NULL REFERENCES results(id),
    client_id               UUID NOT NULL REFERENCES clients(id),
    download_token          UUID NOT NULL UNIQUE DEFAULT uuid_generate_v4(),
    verification_code_hash  VARCHAR(64),
    code_expires_at         TIMESTAMPTZ,
    attempts                SMALLINT NOT NULL DEFAULT 0,
    max_attempts            SMALLINT NOT NULL DEFAULT 3,
    expires_at              TIMESTAMPTZ NOT NULL,
    downloaded_at           TIMESTAMPTZ,
    ip_address              INET,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_downloads_token ON result_downloads(download_token);
CREATE INDEX idx_downloads_result ON result_downloads(result_id);
CREATE INDEX idx_downloads_expires ON result_downloads(expires_at);
```
**007_create_whatsapp_messages.up.sql**
```SQL
CREATE TYPE wa_template_type AS ENUM ('verification_optin', 'result_notification', 'download_code');
CREATE TYPE wa_message_status AS ENUM ('queued', 'sent', 'delivered', 'read', 'failed');
CREATE TABLE whatsapp_messages (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    client_id     UUID NOT NULL REFERENCES clients(id),
    result_id     UUID REFERENCES results(id),
    message_sid   VARCHAR(64),
    template_type wa_template_type NOT NULL,
    status        wa_message_status NOT NULL DEFAULT 'queued',
    error_code    VARCHAR(20),
    error_message TEXT,
    sent_at       TIMESTAMPTZ,
    delivered_at  TIMESTAMPTZ,
    read_at       TIMESTAMPTZ,
    cost          DECIMAL(8,5),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_wa_messages_client ON whatsapp_messages(client_id);
CREATE INDEX idx_wa_messages_result ON whatsapp_messages(result_id);
CREATE INDEX idx_wa_messages_sid ON whatsapp_messages(message_sid);
CREATE INDEX idx_wa_messages_status ON whatsapp_messages(status);
```
**008_create_audit_log.up.sql**
```SQL
CREATE TABLE audit_log (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id     UUID NOT NULL,
    user_type   VARCHAR(10) NOT NULL CHECK (user_type IN ('admin', 'system')),
    action      VARCHAR(100) NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    entity_id   UUID,
    ip_address  INET,
    user_agent  VARCHAR(500),
    details     JSONB,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_audit_user ON audit_log(user_id);
CREATE INDEX idx_audit_entity ON audit_log(entity_type, entity_id);
CREATE INDEX idx_audit_action ON audit_log(action);
CREATE INDEX idx_audit_created_at ON audit_log(created_at DESC);
```
**009_create_refresh_tokens.up.sql**
```SQL
CREATE TABLE refresh_tokens (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id     UUID NOT NULL REFERENCES admin_users(id) ON DELETE CASCADE,
    token_hash  VARCHAR(64) NOT NULL UNIQUE,
    expires_at  TIMESTAMPTZ NOT NULL,
    revoked_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ip_address  INET,
    user_agent  VARCHAR(500)
);
CREATE INDEX idx_refresh_tokens_user ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_hash ON refresh_tokens(token_hash);
```
## 6. Sistema de Autenticación y Autorización
### 6.1 JWT — Access + Refresh Tokens
**Access Token** (corta vida):
* TTL: 15 minutos.
* Payload: `{ sub: user_id, role: "chemist", iat, exp }`.
* Firmado con HS256 (secreto en env var) o RS256 (par de llaves).
* Se envía en header `Authorization: Bearer <token>`.
**Refresh Token** (larga vida):
* TTL: 7 días.
* Se almacena hasheado en tabla `refresh_tokens`.
* Rotativo: al usarlo, se invalida el anterior y se emite uno nuevo.
* Se envía como httpOnly cookie (portal web) o en body (si fuera necesario).
**Flujo**:
```warp-runnable-command
POST /api/v1/auth/login   → { access_token, refresh_token }
POST /api/v1/auth/refresh  → { access_token, refresh_token } (rota el anterior)
POST /api/v1/auth/logout   → invalida el refresh token actual
```
### 6.2 RBAC — Control de Acceso por Rol
Tres roles: `superadmin`, `chemist`, `receptionist`.
Matriz de permisos por recurso:
```warp-runnable-command
Recurso              superadmin    chemist        receptionist
──────────────────────────────────────────────────────────────
Clients CRUD         ✓ full        ✗ read-only    ✓ create/read/update
Orders CRUD          ✓ full        ✗ read-only    ✓ full
Results upload       ✓             ✓              ✗
Results verify       ✓             ✓ (no propios) ✗
Results publish      ✓             ✓              ✗
Catalog CRUD         ✓ full        ✗ read-only    ✗ read-only
Admin Users CRUD     ✓ full        ✗              ✗
Audit Logs read      ✓             ✗              ✗
WhatsApp Messages    ✓             ✓ read-only    ✓ read-only
Reenviar WhatsApp    ✓             ✓              ✓
```
Implementación: Middleware que extrae el rol del JWT y verifica contra la ruta/método.
```go
// middleware/rbac.go
func RequireRoles(roles ...string) fiber.Handler {
    return func(c *fiber.Ctx) error {
        userRole := c.Locals("user_role").(string)
        for _, r := range roles {
            if r == userRole { return c.Next() }
        }
        return fiber.NewError(fiber.StatusForbidden, "insufficient permissions")
    }
}
```
### 6.3 MFA (TOTP) para Administradores
* Implementación con `pquerna/otp` (librería Go para TOTP).
* Flujo: login con email+password → si MFA habilitado → requiere código TOTP → emite JWT.
* Obligatorio para roles `superadmin` y `chemist`. Opcional (pero recomendado) para `receptionist`.
## 7. Validaciones
### 7.1 Validaciones de Input (DTO layer)
Usando `go-playground/validator` con tags y validaciones custom:
```go
// dto/requests/client_req.go
type CreateClientRequest struct {
    FullName     string `json:"full_name"     validate:"required,min=3,max=200"`
    PhoneNumber  string `json:"phone_number"  validate:"required,e164"`          // formato E.164: +521234567890
    DateOfBirth  string `json:"date_of_birth" validate:"required,date_past"`     // custom: fecha en pasado
    GovernmentID string `json:"government_id" validate:"omitempty,min=6,max=20"` // opcional
    Email        string `json:"email"         validate:"omitempty,email,max=254"`
}
type UploadResultRequest struct {
    OrderID            string `form:"order_id"             validate:"required,uuid"`
    ConfirmClientName  string `form:"confirm_client_name"  validate:"required"` // doble confirmación
    ConfirmDateOfBirth string `form:"confirm_date_of_birth" validate:"required,date_past"`
    ConfirmOrderNumber string `form:"confirm_order_number" validate:"required"`
}
```
### 7.2 Validaciones de Negocio (Service layer)
* **Resultado → solo puede ser verificado por un químico diferente al que lo subió.**
* **Resultado → solo se puede publicar si está en status `verified`.**
* **Orden → no se puede crear sin client_id válido con status `verified`.**
* **Cliente → no puede recibir resultados si `whatsapp_verified = false`.**
* **Descarga → máximo 3 intentos de código por token.**
* **Descarga → token expira en 48h, código expira en 10 min.**
* **Archivo → solo se aceptan PDFs (validar MIME type y magic bytes, no solo extensión).**
* **Archivo → máximo 10MB.**
* **Archivo → checksum SHA-256 para detectar duplicados.**
* **Orden → número generado por el sistema (LAB-YYYY-NNNNN), no input del usuario.**
### 7.3 Validación de PDF (Magic Bytes)
```go
func ValidatePDF(file multipart.File) error {
    buf := make([]byte, 5)
    file.Read(buf)
    file.Seek(0, 0) // reset reader
    if string(buf) != "%PDF-" {
        return ErrNotAPDF
    }
    return nil
}
```
## 8. Protocolo de Comunicación con Twilio (WhatsApp)
### 8.1 Envío de Mensajes (Backend → Twilio → WhatsApp)
Todos los mensajes se envían usando **Content Templates** pre-aprobados por Meta.
```go
// infrastructure/messaging/twilio_whatsapp.go
func (t *TwilioWhatsApp) SendResultNotification(ctx context.Context, phone, lab, order, url string) (string, error) {
    params := &twilioApi.CreateMessageParams{}
    params.SetFrom("whatsapp:" + t.fromNumber)
    params.SetTo("whatsapp:" + phone)
    params.SetContentSid(t.resultNotificationTemplateSID)
    params.SetContentVariables(`{"1":"` + lab + `","2":"` + order + `","3":"` + url + `"}`)
    msg, err := t.client.Api.CreateMessage(params)
    return *msg.Sid, err
}
```
### 8.2 Recepción de Status Callbacks (Twilio → Backend)
Twilio envía webhooks POST cuando el status del mensaje cambia.
```warp-runnable-command
POST /api/v1/webhooks/twilio
Content-Type: application/x-www-form-urlencoded
Body: MessageSid=SM...&MessageStatus=delivered&To=whatsapp:+52...
```
**Validación del webhook** — Se verifica la firma de Twilio para evitar spoofing:
```go
func (h *WebhookHandler) TwilioCallback(c *fiber.Ctx) error {
    // 1. Verificar firma X-Twilio-Signature
    signature := c.Get("X-Twilio-Signature")
    if !twilio.ValidateSignature(h.authToken, h.webhookURL, c.Body(), signature) {
        return fiber.NewError(fiber.StatusUnauthorized, "invalid signature")
    }
    // 2. Actualizar status en whatsapp_messages
    sid := c.FormValue("MessageSid")
    status := c.FormValue("MessageStatus")
    h.whatsappService.UpdateMessageStatus(c.Context(), sid, status)
    return c.SendStatus(fiber.StatusOK)
}
```
### 8.3 Recepción de Respuestas del Cliente (Opt-in "SI")
Cuando el cliente responde "SI" al mensaje de verificación, Twilio envía un webhook con el mensaje entrante.
```go
func (h *WebhookHandler) TwilioIncoming(c *fiber.Ctx) error {
    from := c.FormValue("From")     // "whatsapp:+5212345..."
    body := c.FormValue("Body")     // "SI" o "NO"
    body = strings.TrimSpace(strings.ToUpper(body))
    if body == "SI" {
        phone := strings.TrimPrefix(from, "whatsapp:")
        h.clientService.ConfirmWhatsAppOptIn(c.Context(), phone)
    }
    return c.SendStatus(fiber.StatusOK)
}
```
## 9. Seguridad en Detalle
### 9.1 Encriptación de Campos Sensibles (AES-256-GCM)
```go
// infrastructure/crypto/aes_crypto.go
type AESCrypto struct {
    key []byte // 32 bytes desde env var ENCRYPTION_KEY
}
func (a *AESCrypto) Encrypt(plaintext string) ([]byte, error) {
    block, _ := aes.NewCipher(a.key)
    gcm, _ := cipher.NewGCM(block)
    nonce := make([]byte, gcm.NonceSize())
    io.ReadFull(rand.Reader, nonce)
    return gcm.Seal(nonce, nonce, []byte(plaintext), nil), nil
}
func (a *AESCrypto) Decrypt(ciphertext []byte) (string, error) {
    block, _ := aes.NewCipher(a.key)
    gcm, _ := cipher.NewGCM(block)
    nonceSize := gcm.NonceSize()
    nonce, ct := ciphertext[:nonceSize], ciphertext[nonceSize:]
    plaintext, err := gcm.Open(nil, nonce, ct, nil)
    return string(plaintext), err
}
```
Campos encriptados: `clients.phone_number_encrypted`, `clients.government_id_encrypted`.
Para búsquedas: `clients.phone_number_hash` = SHA-256 del número normalizado.
### 9.2 Rate Limiting (Redis-backed)
```go
// middleware/rate_limiter.go
// Configuración por grupo de endpoints:
//   - Auth (login):        5 requests / 1 min / IP
//   - API general:        60 requests / 1 min / user
//   - Download (público): 10 requests / 1 min / IP
//   - Webhooks (Twilio):  100 requests / 1 min / IP
```
Usa `gofiber/fiber/v2/middleware/limiter` con store en Redis para persistencia distribuida.
### 9.3 CORS
```go
app.Use(cors.New(cors.Config{
    AllowOrigins:     cfg.CORSAllowedOrigins, // solo el dominio del portal web
    AllowMethods:     "GET,POST,PUT,PATCH,DELETE",
    AllowHeaders:     "Authorization,Content-Type,X-Request-ID",
    AllowCredentials: true,
    MaxAge:           3600,
}))
```
### 9.4 Protección de Endpoints Públicos (Descarga)
Los endpoints `/download/{token}` y `/download/{token}/verify` son públicos pero protegidos por:
* Rate limiting agresivo (10 req/min/IP).
* Token UUID v4 no predecible.
* Código de verificación hasheado con máximo 3 intentos.
* Expiración del link (48h) y del código (10 min).
* Registro de IP en cada intento.
* El token se invalida después de descarga exitosa.
## 10. Configuración y Variables de Entorno
```env
# Server
SERVER_PORT=8080
SERVER_ENV=development  # development | staging | production
# Database
DATABASE_URL=postgresql://user:pass@host:5432/labdb?sslmode=require
DATABASE_MAX_CONNS=25
DATABASE_MIN_CONNS=5
# Redis
REDIS_URL=rediss://default:pass@host:6379
# JWT
JWT_SECRET=<random-64-chars>
JWT_ACCESS_TTL=15m
JWT_REFRESH_TTL=168h
# Encryption
ENCRYPTION_KEY=<32-bytes-base64>
# Twilio
TWILIO_ACCOUNT_SID=AC...
TWILIO_AUTH_TOKEN=...
TWILIO_WHATSAPP_FROM=+14155238886
TWILIO_RESULT_TEMPLATE_SID=HX...
TWILIO_CODE_TEMPLATE_SID=HX...
TWILIO_OPTIN_TEMPLATE_SID=HX...
TWILIO_WEBHOOK_URL=https://api.lab.xyz/api/v1/webhooks/twilio
# Supabase Storage
SUPABASE_URL=https://xxxx.supabase.co
SUPABASE_SERVICE_KEY=eyJ...
SUPABASE_BUCKET=results-pdf
# Application
LAB_NAME=Laboratorio XYZ
DOWNLOAD_BASE_URL=https://lab.xyz/r
DOWNLOAD_LINK_TTL=48h
VERIFICATION_CODE_TTL=10m
RESULT_GRACE_PERIOD=30m
CORS_ALLOWED_ORIGINS=https://admin.lab.xyz
```
Todas las variables se validan al iniciar la aplicación. Si falta alguna requerida, el servidor no arranca.
## 11. Manejo de Errores
### 11.1 Errores de Dominio Tipados
```go
// domain/errors/errors.go
var (
    ErrClientNotFound       = NewDomainError("CLIENT_NOT_FOUND", "client not found", 404)
    ErrClientNotVerified    = NewDomainError("CLIENT_NOT_VERIFIED", "client whatsapp not verified", 422)
    ErrOrderNotFound        = NewDomainError("ORDER_NOT_FOUND", "order not found", 404)
    ErrResultNotInDraft     = NewDomainError("RESULT_NOT_DRAFT", "result is not in draft status", 422)
    ErrCannotVerifyOwnResult = NewDomainError("CANNOT_VERIFY_OWN", "cannot verify your own result", 403)
    ErrResultNotVerified    = NewDomainError("RESULT_NOT_VERIFIED", "result must be verified first", 422)
    ErrDownloadLinkExpired  = NewDomainError("LINK_EXPIRED", "download link has expired", 410)
    ErrDownloadAlreadyUsed  = NewDomainError("LINK_USED", "download link already used", 410)
    ErrCodeExpired          = NewDomainError("CODE_EXPIRED", "verification code expired", 410)
    ErrInvalidCode          = NewDomainError("INVALID_CODE", "invalid verification code", 401)
    ErrMaxAttemptsExceeded  = NewDomainError("MAX_ATTEMPTS", "max verification attempts exceeded", 429)
    ErrDuplicateChecksum    = NewDomainError("DUPLICATE_FILE", "this file has already been uploaded", 409)
    ErrInvalidPDF           = NewDomainError("INVALID_PDF", "file is not a valid PDF", 400)
    ErrFileTooLarge         = NewDomainError("FILE_TOO_LARGE", "file exceeds 10MB limit", 413)
    ErrConfirmationMismatch = NewDomainError("CONFIRMATION_MISMATCH", "confirmation data does not match", 422)
)
```
### 11.2 Error Handler Global
```go
// middleware/error_handler.go
func ErrorHandler(c *fiber.Ctx, err error) error {
    var domainErr *domain.DomainError
    if errors.As(err, &domainErr) {
        return c.Status(domainErr.HTTPStatus).JSON(responses.ErrorResponse{
            Success: false, Code: domainErr.Code, Message: domainErr.Message,
        })
    }
    var fiberErr *fiber.Error
    if errors.As(err, &fiberErr) {
        return c.Status(fiberErr.Code).JSON(responses.ErrorResponse{...})
    }
    // Error inesperado → log + 500 genérico
    log.Error().Err(err).Str("request_id", c.Locals("request_id").(string)).Msg("unhandled error")
    return c.Status(500).JSON(responses.ErrorResponse{
        Success: false, Code: "INTERNAL_ERROR", Message: "an unexpected error occurred",
    })
}
```
## 12. Respuestas API Estandarizadas
```go
// dto/responses/common.go
type APIResponse[T any] struct {
    Success   bool   `json:"success"`
    Data      T      `json:"data,omitempty"`
    RequestID string `json:"request_id"`
}
type PaginatedResponse[T any] struct {
    Success    bool   `json:"success"`
    Data       []T    `json:"data"`
    Total      int64  `json:"total"`
    Page       int    `json:"page"`
    PerPage    int    `json:"per_page"`
    TotalPages int    `json:"total_pages"`
    RequestID  string `json:"request_id"`
}
type ErrorResponse struct {
    Success   bool   `json:"success"`
    Code      string `json:"code"`
    Message   string `json:"message"`
    Details   any    `json:"details,omitempty"` // errores de validación
    RequestID string `json:"request_id"`
}
```
## 13. Logging y Observabilidad
* **zerolog**: JSON structured logging.
* Cada request tiene un `X-Request-ID` (generado o propagado). Se incluye en todos los logs y responses.
* Log levels: `debug` (dev), `info` (staging), `warn`/`error` (production).
* Acciones sensibles (login, upload, publish, verify, download) se loguean explícitamente.
* Métricas expuestas en `/metrics` (formato Prometheus) para Grafana en fase 3.
## 14. Testing
### 14.1 Estrategia
* **Unit tests**: Servicios con repositorios mock. Validaciones de dominio.
* **Integration tests**: Repositorios contra PostgreSQL real (testcontainers-go).
* **E2E tests**: Flujos completos (upload → verify → publish → download) contra servidor levantado en test.
### 14.2 Mocks
Gracias a las interfaces (ports), se generan mocks con `mockery` o `gomock`:
```go
// Ejemplo: test del servicio de resultados
func TestResultService_Verify_CannotVerifyOwnResult(t *testing.T) {
    mockRepo := new(mocks.MockResultRepository)
    svc := services.NewResultService(mockRepo, ...)
    result := &entities.Result{ID: uuid.New(), UploadedBy: chemistID, Status: entities.ResultStatusDraft}
    mockRepo.On("GetByID", mock.Anything, result.ID).Return(result, nil)
    err := svc.VerifyResult(ctx, result.ID, chemistID) // mismo químico
    assert.ErrorIs(t, err, domain.ErrCannotVerifyOwnResult)
}
```
## 15. Docker y Desarrollo Local
**docker-compose.yml** para desarrollo:
```yaml
services:
  api:
    build: .
    ports: ["8080:8080"]
    env_file: .env
    depends_on: [postgres, redis]
    volumes: ["./:/app"]
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: labdb
      POSTGRES_USER: labuser
      POSTGRES_PASSWORD: labpass
    ports: ["5432:5432"]
    volumes: ["pgdata:/var/lib/postgresql/data"]
  redis:
    image: redis:7-alpine
    ports: ["6379:6379"]
volumes:
  pgdata:
```
**Makefile** targets:
```makefile
run:          go run cmd/server/main.go
build:        go build -o bin/lab-api cmd/server/main.go
test:         go test ./... -v -cover
lint:         golangci-lint run ./...
migrate-up:   migrate -path migrations -database $(DATABASE_URL) up
migrate-down: migrate -path migrations -database $(DATABASE_URL) down 1
generate-mocks: mockery --all --dir internal/domain/ports --output internal/mocks
docker-up:    docker-compose up -d
docker-down:  docker-compose down
```
## 16. Endpoints API — Especificación Completa
### 16.1 Auth
* `POST /api/v1/auth/login` — Email + password. Si MFA activo, retorna `mfa_required: true`.
* `POST /api/v1/auth/login/mfa` — Email + password + TOTP code. Emite tokens.
* `POST /api/v1/auth/refresh` — Rota refresh token.
* `POST /api/v1/auth/logout` — Invalida refresh token.
* `POST /api/v1/auth/mfa/setup` — Genera secreto TOTP + QR. Requiere confirmación con código para activar.
* `POST /api/v1/auth/mfa/verify` — Confirma setup de MFA.
### 16.2 Clients
* `POST   /api/v1/clients` — Crear cliente (receptionist+). Envía WhatsApp opt-in.
* `GET    /api/v1/clients` — Listar con paginación y filtros.
* `GET    /api/v1/clients/:id` — Detalle de un cliente.
* `PUT    /api/v1/clients/:id` — Actualizar datos.
* `PATCH  /api/v1/clients/:id/suspend` — Suspender cliente.
* `POST   /api/v1/clients/:id/resend-verification` — Reenviar mensaje opt-in.
### 16.3 Orders
* `POST   /api/v1/orders` — Crear orden con items (receptionist+).
* `GET    /api/v1/orders` — Listar con paginación, filtros por status/fecha/cliente.
* `GET    /api/v1/orders/:id` — Detalle con items y resultados asociados.
* `PATCH  /api/v1/orders/:id/status` — Actualizar status.
### 16.4 Results
* `POST   /api/v1/results` — Subir PDF (chemist). Multipart form con datos de confirmación.
* `GET    /api/v1/results` — Listar con filtros.
* `GET    /api/v1/results/:id` — Detalle de resultado.
* `POST   /api/v1/results/:id/verify` — Verificar resultado (otro chemist).
* `POST   /api/v1/results/:id/publish` — Publicar resultado. Inicia grace period.
* `POST   /api/v1/results/:id/revoke` — Revocar dentro del grace period.
* `POST   /api/v1/results/:id/resend` — Reenviar WhatsApp con nuevo link.
### 16.5 Catalog
* `GET    /api/v1/catalog` — Listar servicios activos.
* `POST   /api/v1/catalog` — Crear servicio (superadmin).
* `PUT    /api/v1/catalog/:id` — Actualizar.
* `DELETE /api/v1/catalog/:id` — Soft delete (is_active = false).
### 16.6 Admin Users
* `POST   /api/v1/admin/users` — Crear usuario (superadmin).
* `GET    /api/v1/admin/users` — Listar.
* `GET    /api/v1/admin/users/:id` — Detalle.
* `PUT    /api/v1/admin/users/:id` — Actualizar.
* `PATCH  /api/v1/admin/users/:id/deactivate` — Desactivar.
### 16.7 Audit & Messages
* `GET /api/v1/admin/audit` — Consulta de logs con filtros (superadmin).
* `GET /api/v1/admin/messages` — Historial de WhatsApp enviados.
### 16.8 Download (público, sin auth JWT)
* `GET  /api/v1/download/:token` — Valida token, envía código de verificación por WhatsApp.
* `POST /api/v1/download/:token/verify` — Valida código → retorna PDF o URL firmada.
### 16.9 Webhooks
* `POST /api/v1/webhooks/twilio/status` — Status callback (delivered/read/failed).
* `POST /api/v1/webhooks/twilio/incoming` — Mensajes entrantes (opt-in "SI").
### 16.10 Health
* `GET /api/v1/health` — Healthcheck (DB + Redis + Storage connectivity).
## 17. Inyección de Dependencias (Bootstrap)
En `cmd/server/main.go` se construye todo el árbol de dependencias manualmente (no se necesita framework DI en Go):
```go
func main() {
    cfg := config.Load()
    // Infrastructure
    dbPool := database.NewPool(cfg.DatabaseURL)
    redisClient := cache.NewRedisClient(cfg.RedisURL)
    storage := storage.NewSupabaseStorage(cfg.Supabase)
    messaging := messaging.NewTwilioWhatsApp(cfg.Twilio)
    crypto := crypto.NewAESCrypto(cfg.EncryptionKey)
    // Repositories
    clientRepo := repositories.NewPostgresClientRepo(dbPool)
    orderRepo  := repositories.NewPostgresOrderRepo(dbPool)
    // ... etc
    // Services
    auditSvc    := services.NewAuditService(auditRepo)
    clientSvc   := services.NewClientService(clientRepo, messaging, crypto, auditSvc)
    resultSvc   := services.NewResultService(resultRepo, clientRepo, storage, messaging, auditSvc)
    downloadSvc := services.NewDownloadService(downloadRepo, resultRepo, clientRepo, storage, messaging, crypto)
    // ... etc
    // Handlers
    clientHandler   := handlers.NewClientHandler(clientSvc, validator)
    resultHandler   := handlers.NewResultHandler(resultSvc, validator)
    downloadHandler := handlers.NewDownloadHandler(downloadSvc)
    // Router
    app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
    router.Setup(app, cfg, clientHandler, resultHandler, downloadHandler, ...)
    app.Listen(":" + cfg.ServerPort)
}
```
## 18. Orden de Implementación Sugerido
**Fase 1 — Fundamentos (semanas 1-2)**
1. Scaffold del proyecto, config, Docker, Makefile.
2. Conexión a PostgreSQL (pgx pool) + Redis.
3. Migraciones de BD.
4. Sistema de autenticación (JWT + refresh tokens).
5. Middleware stack (auth, RBAC, logger, CORS, rate limiter, error handler).
6. CRUD de admin_users + seed de superadmin.
**Fase 2 — Core de Negocio (semanas 3-4)**
7. CRUD de clientes con encriptación de campos.
8. Integración Twilio WhatsApp: envío de opt-in + webhook de respuesta.
9. CRUD de catálogo de servicios.
10. CRUD de órdenes + order_items.
**Fase 3 — Resultados y Entrega (semanas 5-6)**
11. Upload de resultados con validación PDF + doble confirmación.
12. Flujo verify → publish con grace period.
13. Integración Supabase Storage (upload + signed URLs).
14. Generación de download tokens + envío de notificación WhatsApp.
15. Endpoints públicos de descarga con código de verificación.
**Fase 4 — Robustez (semana 7)**
16. Audit log completo.
17. MFA (TOTP) para admins.
18. Dashboard endpoints (métricas).
19. Panel de mensajes WhatsApp.
20. Tests unitarios e integración.
