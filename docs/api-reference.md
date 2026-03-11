# API Reference — Lab API v1

Base URL: `http://localhost:8080/api/v1`

---

## Convenciones generales

### Autenticación

Todos los endpoints protegidos requieren el header:

```
Authorization: Bearer <access_token>
```

El `access_token` se obtiene de los endpoints `/auth/login` o `/auth/refresh`.

### Formato de respuesta exitosa

```json
{
  "success": true,
  "data": { ... },
  "request_id": "uuid"
}
```

### Formato de respuesta paginada

```json
{
  "success": true,
  "data": [ ... ],
  "total": 42,
  "page": 1,
  "per_page": 20,
  "total_pages": 3,
  "request_id": "uuid"
}
```

### Formato de error

```json
{
  "success": false,
  "code": "ERROR_CODE",
  "message": "descripción del error",
  "request_id": "uuid"
}
```

### Rate limiting

Algunos endpoints aplican límites por ventana de tiempo. Cuando se exceden, la API responde:

- HTTP `429`
- `code: "RATE_LIMIT_EXCEEDED"`
- Header `Retry-After` con los segundos sugeridos de espera
- Headers informativos `X-RateLimit-Limit`, `X-RateLimit-Remaining` y `X-RateLimit-Reset`

**Ejemplo**
```json
{
  "success": false,
  "code": "RATE_LIMIT_EXCEEDED",
  "message": "rate limit exceeded",
  "request_id": "uuid"
}
```

**Notas frontend**

- Para `429`, conviene mostrar mensaje temporal y permitir reintento automático o manual.
- `X-RateLimit-Reset` llega en epoch seconds UTC; puede usarse para countdown en UI.
- Los límites no son necesariamente iguales en todos los grupos de rutas.

### Códigos de error comunes

| Código | HTTP | Descripción |
|---|---|---|
| `TOKEN_INVALID` | 401 | Token ausente, malformado o inválido |
| `TOKEN_EXPIRED` | 401 | Token vencido, usar `/auth/refresh` |
| `FORBIDDEN` | 403 | Rol sin permisos para esta acción |
| `INVALID_BODY` | 400 | Body no parseable |
| `VALIDATION_ERROR` | 400 | Campo inválido (ver `message`) |
| `ADMIN_USER_NOT_FOUND` | 404 | Usuario administrador no encontrado |
| `RATE_LIMIT_EXCEEDED` | 429 | Se excedió el límite temporal de peticiones |
| `WHATSAPP_NOT_VERIFIED` | 422 | El cliente no ha confirmado su opt-in de WhatsApp |
| `WHATSAPP_SANDBOX_NOT_JOINED` | 422 | El número destino no se ha unido al sandbox de Twilio |
| `WHATSAPP_DAILY_LIMIT_EXCEEDED` | 429 | La cuenta Twilio alcanzó su límite diario de mensajes |
| `WHATSAPP_PROVIDER_ERROR` | 502 | Twilio rechazó o no pudo procesar el envío |
| `INTERNAL_ERROR` | 500 | Error inesperado del servidor |

---

## Health

### GET /health

Verifica conectividad con base de datos y Redis. No requiere autenticación.

**Respuesta 200**
```json
{
  "status": "healthy",
  "services": {
    "postgres": "healthy",
    "redis": "healthy"
  }
}
```

---

## Auth

### POST /auth/register

> **Solo disponible una vez** para crear el primer superadmin (bootstrap). Queda deshabilitado después.

**Body**
```json
{
  "full_name": "Admin Principal",
  "email": "admin@example.com",
  "password": "MinOcho1!",
  "role": "superadmin",
  "license_number": ""
}
```

| Campo | Tipo | Requerido | Descripción |
|---|---|---|---|
| `full_name` | string | ✅ | Mínimo 3 caracteres |
| `email` | string | ✅ | Email válido |
| `password` | string | ✅ | Mínimo 8 caracteres |
| `role` | string | ❌ | `superadmin` \| `chemist` \| `receptionist`. Omitir en bootstrap lo asigna como `superadmin` |
| `license_number` | string | ⚠️ | Requerido si `role = chemist` |

**Respuesta 201** — igual al objeto de `/auth/login`

**Errores específicos**

| Código | Descripción |
|---|---|
| `REGISTRATION_DISABLED` | Ya existe un usuario; registro bloqueado |
| `EMAIL_ALREADY_EXISTS` | Email duplicado |

---

### POST /auth/login

**Body**
```json
{
  "email": "admin@example.com",
  "password": "MinOcho1!"
}
```

**Respuesta 200**
```json
{
  "success": true,
  "data": {
    "user": {
      "id": "uuid",
      "full_name": "Admin Principal",
      "email": "admin@example.com",
      "role": "superadmin",
      "license_number": "",
      "mfa_enabled": false,
      "is_active": true,
      "last_login_at": "2026-03-09T03:41:00Z"
    },
    "tokens": {
      "token_type": "Bearer",
      "access_token": "eyJ...",
      "refresh_token": "eyJ...",
      "access_expires_at": "2026-03-09T03:56:00Z",
      "refresh_expires_at": "2026-03-16T03:41:00Z"
    }
  },
  "request_id": "uuid"
}
```

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `INVALID_CREDENTIALS` | 401 | Email o password incorrectos |
| `USER_NOT_ACTIVE` | 403 | Cuenta desactivada |

---

### POST /auth/refresh

Rota el refresh token. El token anterior queda invalidado.

**Body**
```json
{
  "refresh_token": "eyJ..."
}
```

**Respuesta 200** — misma estructura que `/auth/login`

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `TOKEN_INVALID` | 401 | Refresh token inválido o ya rotado |
| `TOKEN_EXPIRED` | 401 | Refresh token vencido, re-login requerido |

---

### POST /auth/logout

Revoca el `refresh_token` actual del usuario autenticado.

> Requiere `Authorization: Bearer <access_token>`.

**Body**
```json
{
  "refresh_token": "eyJ..."
}
```

**Respuesta 200**
```json
{
  "success": true,
  "data": {
    "message": "logged out successfully"
  },
  "request_id": "uuid"
}
```

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `TOKEN_INVALID` | 401 | El refresh token no pertenece al usuario autenticado o ya fue invalidado |
| `TOKEN_EXPIRED` | 401 | El refresh token ya venció |

---

## Admin Users

> Todos los endpoints de administración de usuarios requieren `Authorization: Bearer <token>`.
> Solo `superadmin`.

### Roles y permisos

| Acción | superadmin | chemist | receptionist |
|---|---|---|---|
| Listar usuarios admin | ✅ | ❌ | ❌ |
| Ver usuario admin por ID | ✅ | ❌ | ❌ |
| Crear usuario admin | ✅ | ❌ | ❌ |
| Actualizar usuario admin | ✅ | ❌ | ❌ |
| Desactivar usuario admin | ✅ | ❌ | ❌ |

### GET /admin/users

Lista usuarios administradores con paginación y filtros opcionales.

**Query params**

| Parámetro | Tipo | Default | Descripción |
|---|---|---|---|
| `page` | int | `1` | Número de página |
| `per_page` | int | `20` | Resultados por página (máx 100) |
| `role` | string | — | Filtrar por `superadmin` \| `chemist` \| `receptionist` |
| `is_active` | bool | — | Filtrar por estatus activo |

**Ejemplo**
```
GET /admin/users?page=1&per_page=10&role=chemist&is_active=true
```

**Respuesta 200**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "full_name": "Quimico Validador",
      "email": "chemist.validator@example.com",
      "role": "chemist",
      "license_number": "CHEM-DEV-001",
      "mfa_enabled": false,
      "is_active": true,
      "last_login_at": "2026-03-10T10:00:00Z",
      "created_at": "2026-03-10T09:00:00Z",
      "updated_at": "2026-03-10T10:00:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "per_page": 10,
  "total_pages": 1,
  "request_id": "uuid"
}
```

**Notas frontend**

- `license_number` puede venir vacío para roles distintos de `chemist`.
- `last_login_at` puede ser `null` si el usuario aún no ha iniciado sesión.
- La vista de listado puede reutilizar el mismo modelo de detalle.

### POST /admin/users

Crea un nuevo usuario administrador.

**Body**
```json
{
  "full_name": "Quimico Validador",
  "email": "chemist.validator@example.com",
  "password": "SuperSecret123",
  "role": "chemist",
  "license_number": "CHEM-DEV-001"
}
```

**Respuesta 201** y **GET /admin/users/:id**
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "full_name": "Quimico Validador",
    "email": "chemist.validator@example.com",
    "role": "chemist",
    "license_number": "CHEM-DEV-001",
    "mfa_enabled": false,
    "is_active": true,
    "last_login_at": null,
    "created_at": "2026-03-10T12:00:00Z",
    "updated_at": "2026-03-10T12:00:00Z"
  },
  "request_id": "uuid"
}
```

### PUT /admin/users/:id

Actualiza nombre, email, rol, licencia y opcionalmente password.

> Un usuario no puede cambiar su propio rol.

**Body**
```json
{
  "full_name": "Quimico Principal",
  "email": "chemist.validator@example.com",
  "password": "SuperSecret123",
  "role": "chemist",
  "license_number": "CHEM-DEV-001"
}
```

**Notas frontend**

- `password` es opcional en update; si se omite o va vacío, no cambia.
- Si `role = chemist`, `license_number` vuelve a ser obligatorio.

### PATCH /admin/users/:id/deactivate

Desactiva al usuario y revoca todos sus refresh tokens activos.

**Respuesta 200**
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "full_name": "Quimico Principal",
    "email": "chemist.validator@example.com",
    "role": "chemist",
    "license_number": "CHEM-DEV-001",
    "mfa_enabled": false,
    "is_active": false,
    "last_login_at": "2026-03-10T10:00:00Z",
    "created_at": "2026-03-10T09:00:00Z",
    "updated_at": "2026-03-10T11:00:00Z"
  },
  "request_id": "uuid"
}
```

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `ADMIN_USER_NOT_FOUND` | 404 | No existe usuario administrador con ese ID |
| `EMAIL_ALREADY_EXISTS` | 409 | Email duplicado |
| `FORBIDDEN` | 403 | No se permite cambiar el propio rol |
| `VALIDATION_ERROR` | 400 | Rol, email, password o licencia inválidos |

---

## Audit Log

> Requiere `Authorization: Bearer <token>`.
> Solo `superadmin`.

### GET /admin/audit

Lista eventos de auditoría con filtros.

**Query params**

| Parámetro | Tipo | Default | Descripción |
|---|---|---|---|
| `user_id` | UUID | — | Filtrar por usuario actor |
| `action` | string | — | Filtrar por acción exacta |
| `entity_type` | string | — | Filtrar por tipo de entidad |
| `from` | string | — | Fecha inicial `RFC3339` o `YYYY-MM-DD` |
| `to` | string | — | Fecha final `RFC3339` o `YYYY-MM-DD` |
| `page` | int | `1` | Número de página |
| `per_page` | int | `20` | Resultados por página (máx 100) |

**Ejemplo**
```
GET /admin/audit?page=1&per_page=20&entity_type=admin_user&action=admin_user.updated
```

**Respuesta 200**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "user_id": "uuid",
      "user_type": "admin",
      "action": "result.published",
      "entity_type": "result",
      "entity_id": "uuid",
      "ip_address": "127.0.0.1",
      "user_agent": "PostmanRuntime/7.43.0",
      "details": {
        "status": "published",
        "order_id": "uuid",
        "download_token": "uuid"
      },
      "created_at": "2026-03-10T12:30:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "per_page": 20,
  "total_pages": 1,
  "request_id": "uuid"
}
```

**Notas frontend**

- `details` es un objeto dinámico; conviene tratarlo como metadata libre.
- `entity_id` puede ser `null` para eventos que no apuntan a un registro concreto.
- `from` y `to` aceptan fecha simple (`YYYY-MM-DD`) o timestamp completo (`RFC3339`).
- Útil para vistas con filtros combinados y paginación tradicional.

### Acciones de auditoría actualmente registradas

Valores frecuentes que el frontend puede mostrar tal cual o mapear a etiquetas legibles:

- `auth.register`
- `auth.login`
- `auth.login_failed`
- `auth.logout`
- `client.created`
- `client.updated`
- `client.suspended`
- `order.created`
- `order.status_updated`
- `result.uploaded`
- `result.verified`
- `result.published`
- `download.initiated`
- `download.verified`
- `admin_user.created`
- `admin_user.updated`
- `admin_user.deactivated`

---

## Clients

> Todos los endpoints de clientes requieren `Authorization: Bearer <token>`.

### Roles y permisos

| Acción | superadmin | chemist | receptionist |
|---|---|---|---|
| Crear cliente | ✅ | ❌ | ✅ |
| Listar clientes | ✅ | ✅ | ✅ |
| Ver cliente por ID | ✅ | ✅ | ✅ |
| Actualizar cliente | ✅ | ❌ | ✅ |
| Suspender cliente | ✅ | ❌ | ❌ |
| Reenviar opt-in WhatsApp | ✅ | ❌ | ✅ |

---

### POST /clients

Crea un nuevo cliente. El teléfono y el ID de gobierno se almacenan cifrados (AES-256-GCM). El número de teléfono se devuelve descifrado en la respuesta.

**Body**
```json
{
  "full_name": "Juan Perez",
  "phone_number": "+521234567890",
  "date_of_birth": "1990-05-15",
  "government_id": "CURP123456",
  "email": "juan@example.com"
}
```

| Campo | Tipo | Requerido | Descripción |
|---|---|---|---|
| `full_name` | string | ✅ | Mínimo 3 caracteres |
| `phone_number` | string | ✅ | Formato E.164 (ej: `+521234567890`) |
| `date_of_birth` | string | ✅ | Formato `YYYY-MM-DD`, debe ser pasado |
| `government_id` | string | ❌ | 6–20 caracteres si se envía |
| `email` | string | ❌ | Email válido, máx 254 chars |

**Respuesta 201**
```json
{
  "success": true,
  "data": {
    "id": "3e597317-0aba-4c2e-82c9-51e2db0809a4",
    "full_name": "Juan Perez",
    "phone_number": "+521234567890",
    "date_of_birth": "1990-05-15",
    "government_id": "CURP123456",
    "email": "juan@example.com",
    "whatsapp_verified": false,
    "whatsapp_opted_in_at": null,
    "status": "pending",
    "created_at": "2026-03-09T03:41:25Z",
    "updated_at": "2026-03-09T03:41:25Z"
  },
  "request_id": "uuid"
}
```

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `PHONE_ALREADY_EXISTS` | 409 | Número de teléfono ya registrado |
| `VALIDATION_ERROR` | 400 | Campo inválido (ver `message`) |

---

### GET /clients

Lista clientes con paginación y filtros opcionales.

**Query params**

| Parámetro | Tipo | Default | Descripción |
|---|---|---|---|
| `page` | int | `1` | Número de página |
| `per_page` | int | `20` | Resultados por página (máx 100) |
| `status` | string | — | Filtrar por `pending` \| `verified` \| `suspended` |
| `search` | string | — | Búsqueda por nombre o email (ILIKE). Si el valor es un número E.164 válido, también busca por hash de teléfono |

**Ejemplo**
```
GET /clients?page=1&per_page=20&status=pending&search=Juan
```

**Respuesta 200**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "full_name": "Juan Perez",
      "phone_number": "+521234567890",
      "date_of_birth": "1990-05-15",
      "government_id": "CURP123456",
      "email": "juan@example.com",
      "whatsapp_verified": false,
      "whatsapp_opted_in_at": null,
      "status": "pending",
      "created_at": "2026-03-09T03:41:25Z",
      "updated_at": "2026-03-09T03:41:25Z"
    }
  ],
  "total": 1,
  "page": 1,
  "per_page": 20,
  "total_pages": 1,
  "request_id": "uuid"
}
```

---

### GET /clients/:id

Devuelve el detalle de un cliente por UUID.

**Path param:** `id` — UUID del cliente

**Respuesta 200** — mismo objeto `data` que en `POST /clients`

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `CLIENT_NOT_FOUND` | 404 | No existe cliente con ese ID |
| `VALIDATION_ERROR` | 400 | El `id` no es un UUID válido |

---

### PUT /clients/:id

Actualiza todos los datos editables del cliente. Vuelve a cifrar el teléfono y el ID de gobierno.

> Si el `phone_number` cambia, se verifica que no esté ya registrado por otro cliente.
> Si el `phone_number` cambia, también se reinicia el consentimiento de WhatsApp: `whatsapp_verified = false` y `whatsapp_opted_in_at = null`.

**Path param:** `id` — UUID del cliente

**Body** — misma estructura que `POST /clients`

**Respuesta 200** — mismo objeto `data` con `updated_at` actualizado

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `CLIENT_NOT_FOUND` | 404 | No existe cliente con ese ID |
| `PHONE_ALREADY_EXISTS` | 409 | El teléfono ya pertenece a otro cliente |

---

### PATCH /clients/:id/suspend

Suspende al cliente (`status → suspended`). Solo `superadmin`.

**Path param:** `id` — UUID del cliente

**Body:** ninguno

**Respuesta 200**
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "status": "suspended",
    "updated_at": "2026-03-09T03:41:48Z",
    ...
  },
  "request_id": "uuid"
}
```

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `CLIENT_NOT_FOUND` | 404 | No existe cliente con ese ID |
| `FORBIDDEN` | 403 | Rol sin permiso para suspender |

---

### POST /clients/:id/resend-optin

Reenvía al cliente la plantilla de consentimiento de WhatsApp para que confirme su opt-in respondiendo `SI`.

**Path param:** `id` — UUID del cliente

**Body:** ninguno

**Respuesta 200**
```json
{
  "success": true,
  "data": {
    "message": "Opt-in WhatsApp reenviado correctamente"
  },
  "request_id": "uuid"
}
```

**Notas**

- Si Twilio no está configurado en el entorno, el endpoint responde exitosamente pero solo registra una advertencia en logs.
- Cuando el cliente responde `SI` al mensaje entrante, `whatsapp_verified` pasa a `true` y `status` a `verified` si el cliente no está suspendido.
- Si el cliente ya estaba verificado para ese mismo número, Twilio puede reenviar el webhook y el backend responde de forma idempotente.
- En sandbox de Twilio, el número destino debe haberse unido previamente al sandbox.

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `CLIENT_NOT_FOUND` | 404 | No existe cliente con ese ID |
| `VALIDATION_ERROR` | 400 | El `id` no es un UUID válido |
| `FORBIDDEN` | 403 | Rol sin permiso para ejecutar la acción |
| `WHATSAPP_SANDBOX_NOT_JOINED` | 422 | El número todavía no se unió al sandbox de WhatsApp |
| `WHATSAPP_DAILY_LIMIT_EXCEEDED` | 429 | Twilio alcanzó el límite diario de la cuenta |
| `WHATSAPP_PROVIDER_ERROR` | 502 | Error devuelto por Twilio al intentar enviar |

---

## Catalog

> Todos los endpoints de catálogo requieren `Authorization: Bearer <token>`.

### Roles y permisos

| Acción | superadmin | chemist | receptionist |
|---|---|---|---|
| Listar catálogo | ✅ | ✅ | ✅ |
| Ver ítem por ID | ✅ | ✅ | ✅ |
| Crear ítem | ✅ | ❌ | ✅ |
| Actualizar ítem | ✅ | ❌ | ✅ |
| Eliminar ítem | ✅ | ❌ | ❌ |

---

### POST /catalog

Crea un nuevo servicio del catálogo.

**Body**
```json
{
  "name": "Biometría hemática",
  "description": "Conteo sanguíneo completo",
  "category": "hematologia",
  "sample_type": "sangre",
  "turnaround_hours": 24,
  "price": 350.00,
  "is_active": true
}
```

| Campo | Tipo | Requerido | Descripción |
|---|---|---|---|
| `name` | string | ✅ | Mínimo 3 caracteres |
| `description` | string | ❌ | Descripción del estudio |
| `category` | string | ✅ | Categoría del servicio |
| `sample_type` | string | ✅ | Tipo de muestra |
| `turnaround_hours` | int | ✅ | Debe ser mayor a 0 |
| `price` | number | ✅ | Debe ser mayor a 0 |
| `is_active` | bool | ❌ | Default `true` si se omite |

**Respuesta 201**
```json
{
  "success": true,
  "data": {
    "id": "f2f4e02a-a8fe-4d91-ae95-1afc18fdb7d1",
    "name": "Biometría hemática",
    "description": "Conteo sanguíneo completo",
    "category": "hematologia",
    "sample_type": "sangre",
    "turnaround_hours": 24,
    "price": 350,
    "is_active": true,
    "created_at": "2026-03-09T04:18:12Z",
    "updated_at": "2026-03-09T04:18:12Z"
  },
  "request_id": "uuid"
}
```

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `VALIDATION_ERROR` | 400 | Campo inválido (ver `message`) |
| `FORBIDDEN` | 403 | Rol sin permiso para crear |

---

### GET /catalog

Lista los servicios del catálogo con paginación.

**Query params**

| Parámetro | Tipo | Default | Descripción |
|---|---|---|---|
| `page` | int | `1` | Número de página |
| `per_page` | int | `20` | Resultados por página (máx 100) |

**Ejemplo**
```
GET /catalog?page=1&per_page=20
```

**Respuesta 200**
```json
{
  "success": true,
  "data": [
    {
      "id": "f2f4e02a-a8fe-4d91-ae95-1afc18fdb7d1",
      "name": "Biometría hemática",
      "description": "Conteo sanguíneo completo",
      "category": "hematologia",
      "sample_type": "sangre",
      "turnaround_hours": 24,
      "price": 350,
      "is_active": true,
      "created_at": "2026-03-09T04:18:12Z",
      "updated_at": "2026-03-09T04:18:12Z"
    }
  ],
  "total": 1,
  "page": 1,
  "per_page": 20,
  "total_pages": 1,
  "request_id": "uuid"
}
```

---

### GET /catalog/:id

Devuelve el detalle de un servicio del catálogo por UUID.

**Path param:** `id` — UUID del ítem de catálogo

**Respuesta 200** — mismo objeto `data` que en `POST /catalog`

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `CATALOG_NOT_FOUND` | 404 | No existe un servicio con ese ID |
| `VALIDATION_ERROR` | 400 | El `id` no es un UUID válido |

---

### PUT /catalog/:id

Actualiza todos los datos editables del servicio del catálogo.

**Path param:** `id` — UUID del ítem de catálogo

**Body** — misma estructura que `POST /catalog`

**Respuesta 200** — mismo objeto `data` con `updated_at` actualizado

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `CATALOG_NOT_FOUND` | 404 | No existe un servicio con ese ID |
| `VALIDATION_ERROR` | 400 | Campo inválido (ver `message`) |
| `FORBIDDEN` | 403 | Rol sin permiso para actualizar |

---

### DELETE /catalog/:id

Elimina un servicio del catálogo. Solo `superadmin`.

**Path param:** `id` — UUID del ítem de catálogo

**Body:** ninguno

**Respuesta 200**
```json
{
  "success": true,
  "request_id": "uuid"
}
```

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `CATALOG_NOT_FOUND` | 404 | No existe un servicio con ese ID |
| `VALIDATION_ERROR` | 400 | El `id` no es un UUID válido |
| `FORBIDDEN` | 403 | Rol sin permiso para eliminar |

---

## Orders

> Todos los endpoints de órdenes requieren `Authorization: Bearer <token>`.

### Roles y permisos

| Acción | superadmin | chemist | receptionist |
|---|---|---|---|
| Crear orden | ✅ | ❌ | ✅ |
| Listar órdenes | ✅ | ✅ | ✅ |
| Ver orden por ID | ✅ | ✅ | ✅ |
| Cambiar estado | ✅ | ✅ | ✅ |

---

### POST /orders

Crea una nueva orden. El backend genera automáticamente `order_number` con formato `LAB-YYYY-NNNNN`.

**Body**
```json
{
  "client_id": "3e597317-0aba-4c2e-82c9-51e2db0809a4",
  "notes": "Paciente prioritario",
  "items": [
    {
      "service_id": "48e4405c-40fd-44cf-a8a7-5e1ae17e1956"
    }
  ]
}
```

| Campo | Tipo | Requerido | Descripción |
|---|---|---|---|
| `client_id` | string (UUID) | ✅ | UUID del cliente |
| `notes` | string | ❌ | Notas internas de la orden |
| `items` | array | ✅ | Debe contener al menos un servicio |
| `items[].service_id` | string (UUID) | ✅ | UUID del servicio del catálogo |

**Respuesta 201**
```json
{
  "success": true,
  "data": {
    "id": "9c21d015-0997-4b4e-be96-88e727cf9873",
    "client_id": "3e597317-0aba-4c2e-82c9-51e2db0809a4",
    "order_number": "LAB-2026-00001",
    "created_by": "0f2ff8fa-6cd5-4b0a-b16a-6f2d25d550df",
    "status": "pending",
    "notes": "Paciente prioritario",
    "created_at": "2026-03-09T04:34:12.345678Z",
    "updated_at": "2026-03-09T04:34:12.345678Z",
    "items": [
      {
        "id": "a4ddb5ec-f685-40c7-b040-e1197a59c793",
        "service_id": "48e4405c-40fd-44cf-a8a7-5e1ae17e1956",
        "status": "pending",
        "created_at": "2026-03-09T04:34:12.345678Z"
      }
    ]
  },
  "request_id": "uuid"
}
```

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `VALIDATION_ERROR` | 400 | `client_id` inválido, `items` vacío o `service_id` inválido |
| `CLIENT_NOT_FOUND` | 404 | No existe cliente con ese ID |
| `CATALOG_NOT_FOUND` | 404 | No existe servicio con ese ID |
| `FORBIDDEN` | 403 | Rol sin permiso para crear |

---

### GET /orders

Lista órdenes con paginación.

**Query params**

| Parámetro | Tipo | Default | Descripción |
|---|---|---|---|
| `page` | int | `1` | Número de página |
| `per_page` | int | `20` | Resultados por página (máx 100) |

**Ejemplo**
```
GET /orders?page=1&per_page=10
```

**Respuesta 200**
```json
{
  "success": true,
  "data": [
    {
      "id": "9c21d015-0997-4b4e-be96-88e727cf9873",
      "client_id": "3e597317-0aba-4c2e-82c9-51e2db0809a4",
      "order_number": "LAB-2026-00001",
      "created_by": "0f2ff8fa-6cd5-4b0a-b16a-6f2d25d550df",
      "status": "in_progress",
      "notes": "Paciente prioritario",
      "created_at": "2026-03-09T04:34:12.345678Z",
      "updated_at": "2026-03-09T04:35:01.123456Z",
      "items": [
        {
          "id": "a4ddb5ec-f685-40c7-b040-e1197a59c793",
          "service_id": "48e4405c-40fd-44cf-a8a7-5e1ae17e1956",
          "status": "pending",
          "created_at": "2026-03-09T04:34:12.345678Z"
        }
      ]
    }
  ],
  "total": 1,
  "page": 1,
  "per_page": 10,
  "total_pages": 1,
  "request_id": "uuid"
}
```

---

### GET /orders/:id

Devuelve el detalle de una orden por UUID.

**Path param:** `id` — UUID de la orden

**Respuesta 200** — mismo objeto `data` que en `POST /orders`

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `ORDER_NOT_FOUND` | 404 | No existe orden con ese ID |
| `VALIDATION_ERROR` | 400 | El `id` no es un UUID válido |

---

### PATCH /orders/:id/status

Actualiza el estado general de la orden.

**Path param:** `id` — UUID de la orden

**Body**
```json
{
  "status": "in_progress"
}
```

**Valores permitidos**
- `pending`
- `in_progress`
- `completed`
- `delivered`

**Respuesta 200** — mismo objeto `data` que en `POST /orders`, con `status` y `updated_at` actualizados

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `ORDER_NOT_FOUND` | 404 | No existe orden con ese ID |
| `VALIDATION_ERROR` | 400 | Estado inválido o `id` mal formado |

---
## Results

> Todos los endpoints de resultados requieren `Authorization: Bearer <token>`.

### Roles y permisos

| Acción | superadmin | chemist | receptionist |
|---|---|---|---|
| Subir resultado | ✅ | ✅ | ❌ |
| Listar resultados | ✅ | ✅ | ❌ |
| Verificar resultado | ✅ | ✅ | ❌ |
| Publicar resultado | ✅ | ✅ | ❌ |

### Flujo funcional

1. `POST /results` crea el resultado en estado `draft`.
2. `POST /results/:id/verify` cambia a `verified`.
3. `POST /results/:id/publish` cambia a `published` y genera `download_token`.
4. Al publicar, el backend intenta enviar una notificación de WhatsApp con el enlace de descarga al cliente verificado.
5. Cuando el paciente descarga correctamente el PDF, el resultado pasa a `delivered`.

### Reglas importantes

- El upload usa `multipart/form-data`.
- El archivo debe ser PDF real, validado por magic bytes `%PDF-`.
- Tamaño máximo permitido: `10MB`.
- El checksum `SHA-256` se calcula en backend.
- No se permite subir un archivo duplicado por checksum.
- El químico que sube el resultado no puede verificarlo.
- `download_token` solo aparece a partir de `publish`.

---

### POST /results

Sube un PDF de resultado y lo registra en Supabase Storage.

**Content-Type**
```http
multipart/form-data
```

**Campos del form**

| Campo | Tipo | Requerido | Descripción |
|---|---|---|---|
| `order_id` | string (UUID) | ✅ | UUID de la orden asociada |
| `pdf` | file | ✅ | Archivo PDF del resultado |

**Ejemplo con curl**
```bash
curl -X POST "http://localhost:8080/api/v1/results" \
  -H "Authorization: Bearer <access_token>" \
  -F "order_id=9c21d015-0997-4b4e-be96-88e727cf9873" \
  -F "pdf=@resultado.pdf;type=application/pdf"
```

**Respuesta 201**
```json
{
  "success": true,
  "data": {
    "id": "4c9bc5d5-894d-4917-8510-dfd74d1186c4",
    "order_id": "9c21d015-0997-4b4e-be96-88e727cf9873",
    "client_id": "3e597317-0aba-4c2e-82c9-51e2db0809a4",
    "uploaded_by": "188d340e-4e83-4e10-9593-a5e5f00bf5a8",
    "file_path": "results/LAB-2026-00001/4c9bc5d5-894d-4917-8510-dfd74d1186c4.pdf",
    "file_checksum": "87fd531c34ce57d525703c84cc78e1cc82291aad1db92c4f3f00abb20afead7f",
    "status": "draft",
    "uploaded_at": "2026-03-09T19:00:13.600664Z"
  },
  "request_id": "uuid"
}
```

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `VALIDATION_ERROR` | 400 | `order_id` inválido o archivo faltante |
| `INVALID_PDF` | 400 | El archivo no es un PDF válido |
| `FILE_TOO_LARGE` | 413 | El archivo excede 10MB |
| `ORDER_NOT_FOUND` | 404 | La orden no existe |
| `DUPLICATE_FILE` | 409 | Ya existe un resultado con el mismo checksum |

---

### GET /results

Lista resultados con paginación.

**Query params**

| Parámetro | Tipo | Default | Descripción |
|---|---|---|---|
| `page` | int | `1` | Número de página |
| `per_page` | int | `20` | Resultados por página (máx 100) |

**Ejemplo**
```
GET /results?page=1&per_page=20
```

**Respuesta 200**
```json
{
  "success": true,
  "data": [
    {
      "id": "4c9bc5d5-894d-4917-8510-dfd74d1186c4",
      "order_id": "9c21d015-0997-4b4e-be96-88e727cf9873",
      "client_id": "3e597317-0aba-4c2e-82c9-51e2db0809a4",
      "uploaded_by": "188d340e-4e83-4e10-9593-a5e5f00bf5a8",
      "file_path": "results/LAB-2026-00001/4c9bc5d5-894d-4917-8510-dfd74d1186c4.pdf",
      "file_checksum": "87fd531c34ce57d525703c84cc78e1cc82291aad1db92c4f3f00abb20afead7f",
      "verified_by": "742dd24e-ffb1-4074-b06c-e3523ab3fcc0",
      "status": "delivered",
      "uploaded_at": "2026-03-09T19:00:13.600664Z",
      "verified_at": "2026-03-09T19:00:14.445156Z",
      "published_at": "2026-03-09T19:00:14.449892Z",
      "delivered_at": "2026-03-09T19:00:14.465069Z"
    }
  ],
  "total": 1,
  "page": 1,
  "per_page": 20,
  "total_pages": 1,
  "request_id": "uuid"
}
```

---

### POST /results/:id/verify

Verifica un resultado en estado `draft`. Debe hacerlo un químico distinto al uploader.

**Path param:** `id` — UUID del resultado

**Body:** ninguno

**Respuesta 200**
```json
{
  "success": true,
  "data": {
    "id": "4c9bc5d5-894d-4917-8510-dfd74d1186c4",
    "status": "verified",
    "verified_by": "742dd24e-ffb1-4074-b06c-e3523ab3fcc0",
    "verified_at": "2026-03-09T19:00:14.445156Z"
  },
  "request_id": "uuid"
}
```

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `RESULT_NOT_FOUND` | 404 | No existe resultado con ese ID |
| `RESULT_NOT_DRAFT` | 422 | El resultado ya no está en `draft` |
| `CANNOT_VERIFY_OWN` | 403 | El uploader no puede auto-verificar |
| `VALIDATION_ERROR` | 400 | El `id` no es un UUID válido |

---

### POST /results/:id/publish

Publica un resultado verificado y asegura la existencia de un `download_token` para la descarga pública.

> Si el resultado ya estaba `published` o `delivered`, el endpoint puede reutilizarse para recuperar el `download_token`.
> Si Twilio está configurado y el cliente ya confirmó su opt-in, el backend dispara una notificación de WhatsApp en segundo plano.

**Path param:** `id` — UUID del resultado

**Body:** ninguno

**Respuesta 200**
```json
{
  "success": true,
  "data": {
    "id": "4c9bc5d5-894d-4917-8510-dfd74d1186c4",
    "status": "published",
    "download_token": "aeff1d3f-0dc9-45c5-b971-188e18b1f920",
    "published_at": "2026-03-09T19:00:14.449892Z"
  },
  "request_id": "uuid"
}
```

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `RESULT_NOT_FOUND` | 404 | No existe resultado con ese ID |
| `RESULT_NOT_VERIFIED` | 422 | El resultado debe estar verificado antes de publicar |
| `VALIDATION_ERROR` | 400 | El `id` no es un UUID válido |

**Notas frontend**

- El endpoint devuelve `200` aunque la notificación de WhatsApp se ejecute en segundo plano.
- Si Twilio falla, el resultado sigue publicado; el error del proveedor se registra en backend y puede verse reflejado después en `whatsapp_messages` o callbacks de estado.

---

## Download

> Los endpoints de descarga son públicos. No requieren `Authorization`.

### Flujo recomendado para frontend

1. Recibir o recuperar el `download_token`.
2. Llamar `GET /download/:token` para iniciar la descarga y disparar el código de verificación.
3. Pedir al usuario el código de 6 dígitos.
4. Llamar `POST /download/:token/verify`.
5. Abrir o redirigir a `download_url`.

### Reglas importantes

- El token es UUID y funciona como identificador público del enlace.
- El link expira según `expires_at`.
- El código de verificación es de 6 dígitos.
- Máximo de intentos: `3`.
- Una vez usado correctamente, el link queda invalidado.
- En desarrollo, la respuesta de inicio incluye `debug_code`.
- En producción, `debug_code` no debe estar presente; el código se enviará por WhatsApp.
- Si el cliente no ha confirmado su opt-in de WhatsApp, el envío del código puede fallar y el usuario no recibirá el mensaje hasta completar el consentimiento.
- El inicio de descarga no falla si Twilio rechaza el envío del código; el backend sigue devolviendo `200` y el error queda del lado del proveedor/logs.

---

### GET /download/:token

Inicia el proceso de descarga y genera el código temporal de verificación.

**Path param:** `token` — UUID del token público de descarga

**Body:** ninguno

**Respuesta 200**
```json
{
  "success": true,
  "data": {
    "token": "aeff1d3f-0dc9-45c5-b971-188e18b1f920",
    "verification_required": true,
    "expires_at": "2026-03-11T19:00:14.450053Z",
    "code_expires_at": "2026-03-09T19:10:14.460000Z",
    "debug_code": "897169"
  },
  "request_id": "uuid"
}
```

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `DOWNLOAD_NOT_FOUND` | 404 | El token no existe |
| `LINK_EXPIRED` | 410 | El enlace ya venció |
| `LINK_USED` | 410 | El enlace ya fue usado exitosamente |
| `MAX_ATTEMPTS` | 429 | El enlace alcanzó el límite de intentos |
| `VALIDATION_ERROR` | 400 | El `token` no es un UUID válido |

---

### POST /download/:token/verify

Valida el código de 6 dígitos y devuelve una URL firmada temporal para descargar el PDF.

**Path param:** `token` — UUID del token público de descarga

**Body**
```json
{
  "code": "897169"
}
```

| Campo | Tipo | Requerido | Descripción |
|---|---|---|---|
| `code` | string | ✅ | Código de verificación de 6 dígitos |

**Respuesta 200**
```json
{
  "success": true,
  "data": {
    "download_url": "https://mjdrbraykttfcdbphgrt.supabase.co/storage/v1/object/sign/results-pdf/results/LAB-2026-00001/4c9bc5d5-894d-4917-8510-dfd74d1186c4.pdf?token=eyJ...",
    "expires_at": "2026-03-09T19:05:14.465069Z"
  },
  "request_id": "uuid"
}
```

**Notas frontend**

- `download_url` ya es una URL lista para abrir en navegador.
- La URL firmada expira rápidamente; no debe persistirse por largo tiempo.
- Si el usuario vuelve a intentar con el mismo token tras una descarga exitosa, recibirá `LINK_USED`.

**Errores específicos**

| Código | HTTP | Descripción |
|---|---|---|
| `INVALID_BODY` | 400 | Body inválido |
| `VALIDATION_ERROR` | 400 | `code` vacío o token inválido |
| `INVALID_CODE` | 401 | Código incorrecto |
| `CODE_EXPIRED` | 410 | El código venció o no existe uno activo |
| `LINK_EXPIRED` | 410 | El enlace ya venció |
| `LINK_USED` | 410 | El enlace ya fue usado |
| `MAX_ATTEMPTS` | 429 | Se alcanzó el máximo de intentos |

---
## Webhooks Twilio / WhatsApp

> Estos endpoints no usan `Authorization`. En producción deben ser invocados por Twilio y validar la firma `X-Twilio-Signature`.
> Para compatibilidad operativa, el backend acepta webhook entrante tanto en `POST /webhooks/twilio` como en `POST /webhooks/twilio/incoming`.

### Flujo de opt-in

1. El personal del laboratorio llama `POST /clients/:id/resend-optin`.
2. Twilio entrega la plantilla al paciente.
3. El paciente responde `SI` desde WhatsApp. El backend también tolera variantes como `Sí`, `si!` o mayúsculas/minúsculas.
4. Twilio envía el webhook entrante al backend.
5. El backend marca `whatsapp_verified = true` y guarda `whatsapp_opted_in_at`.

### POST /webhooks/twilio/status

Recibe callbacks de estado de entrega para mensajes salientes de WhatsApp.

**Content-Type**
```http
application/x-www-form-urlencoded
```

**Campos principales**

| Campo | Tipo | Descripción |
|---|---|---|
| `MessageSid` | string | SID del mensaje en Twilio |
| `MessageStatus` | string | Estado reportado por Twilio |
| `ErrorCode` | string | Código de error Twilio, si aplica |
| `ErrorMessage` | string | Mensaje descriptivo del error, si aplica |

**Respuesta 204**

Sin body.

**Notas**

- Si Twilio reintenta un callback para un `MessageSid` desconocido, el backend responde `204` y lo ignora.

### POST /webhooks/twilio

Alias funcional del webhook entrante. Puede usarse cuando la consola de Twilio esté configurada con la URL base del grupo en lugar de `/incoming`.

### POST /webhooks/twilio/incoming

Recibe mensajes entrantes de WhatsApp. Actualmente se usa para confirmar opt-in cuando el cuerpo del mensaje es `SI`.

**Content-Type**
```http
application/x-www-form-urlencoded
```

**Campos principales**

| Campo | Tipo | Descripción |
|---|---|---|
| `MessageSid` | string | SID del mensaje entrante |
| `From` | string | Número origen en formato `whatsapp:+52...` |
| `Body` | string | Texto recibido |

**Respuesta 200**

Devuelve TwiML XML con el mensaje de confirmación o instrucción para el paciente.

**Comportamiento**

- Si el número no existe en la base, el backend responde un TwiML informativo y no falla.
- Si el número ya estaba verificado, el backend responde un TwiML confirmando que ya estaba activo.
- Si el mensaje no representa consentimiento, el backend responde un TwiML pidiendo contestar `SI`.

**Ejemplo**
```xml
<?xml version="1.0" encoding="UTF-8"?>
<Response>
  <Message>Laboratorio XYZ: tu numero ha sido verificado correctamente para recibir mensajes por WhatsApp.</Message>
</Response>
```

---
## Modelos de referencia

### Client

| Campo | Tipo | Descripción |
|---|---|---|
| `id` | string (UUID) | Identificador único |
| `full_name` | string | Nombre completo |
| `phone_number` | string | Número E.164 (descifrado en respuesta) |
| `date_of_birth` | string (`YYYY-MM-DD`) | Fecha de nacimiento |
| `government_id` | string | ID de gobierno (descifrado, opcional) |
| `email` | string | Email de contacto (opcional) |
| `whatsapp_verified` | bool | Si el cliente confirmó opt-in de WhatsApp |
| `whatsapp_opted_in_at` | string (ISO 8601) \| null | Fecha de confirmación de WhatsApp |
| `status` | string | `pending` \| `verified` \| `suspended` |
| `created_at` | string (ISO 8601) | Fecha de creación |
| `updated_at` | string (ISO 8601) | Última modificación |

### ServiceCatalog

| Campo | Tipo | Descripción |
|---|---|---|
| `id` | string (UUID) | Identificador único |
| `name` | string | Nombre del estudio/servicio |
| `description` | string | Descripción opcional |
| `category` | string | Categoría del servicio |
| `sample_type` | string | Tipo de muestra |
| `turnaround_hours` | int | Tiempo estimado de entrega en horas |
| `price` | number | Precio del servicio |
| `is_active` | bool | Si el servicio está disponible |
| `created_at` | string (ISO 8601) | Fecha de creación |
| `updated_at` | string (ISO 8601) | Última modificación |

### Result

| Campo | Tipo | Descripción |
|---|---|---|
| `id` | string (UUID) | Identificador único del resultado |
| `order_id` | string (UUID) | Orden asociada |
| `client_id` | string (UUID) | Cliente asociado |
| `uploaded_by` | string (UUID) | Usuario que subió el archivo |
| `download_token` | string (UUID) \| null | Token de descarga pública; aparece al publicar |
| `file_path` | string | Ruta del archivo PDF en storage |
| `file_checksum` | string | SHA-256 del archivo |
| `verified_by` | string (UUID) \| null | Usuario que verificó el resultado |
| `status` | string | `draft` \| `verified` \| `published` \| `delivered` |
| `uploaded_at` | string (ISO 8601) | Fecha de upload |
| `verified_at` | string (ISO 8601) \| null | Fecha de verificación |
| `published_at` | string (ISO 8601) \| null | Fecha de publicación |
| `delivered_at` | string (ISO 8601) \| null | Fecha de descarga exitosa |

### DownloadInit

| Campo | Tipo | Descripción |
|---|---|---|
| `token` | string (UUID) | Token público del enlace |
| `verification_required` | bool | Indica si se requiere código |
| `expires_at` | string (ISO 8601) | Fecha de expiración del enlace |
| `code_expires_at` | string (ISO 8601) \| null | Expiración del código actual |
| `debug_code` | string | Solo en desarrollo, para pruebas locales |

### DownloadVerify

| Campo | Tipo | Descripción |
|---|---|---|
| `download_url` | string | URL firmada temporal para descargar el PDF |
| `expires_at` | string (ISO 8601) | Expiración de la URL firmada |

### WhatsAppMessage

| Campo | Tipo | Descripción |
|---|---|---|
| `id` | string (UUID) | Identificador único del registro |
| `client_id` | string (UUID) | Cliente relacionado |
| `result_id` | string (UUID) \| null | Resultado relacionado, si aplica |
| `message_sid` | string \| null | SID del mensaje en Twilio |
| `template_type` | string | `verification_optin` \| `result_notification` \| `download_code` |
| `status` | string | `queued` \| `sent` \| `delivered` \| `read` \| `failed` |
| `error_code` | string \| null | Código de error reportado por Twilio |
| `error_message` | string \| null | Descripción del error |
| `sent_at` | string (ISO 8601) \| null | Fecha de envío |
| `delivered_at` | string (ISO 8601) \| null | Fecha de entrega |
| `read_at` | string (ISO 8601) \| null | Fecha de lectura |
| `cost` | number \| null | Costo reportado del mensaje, si se almacena |
| `created_at` | string (ISO 8601) | Fecha de creación del registro |

### Order

| Campo | Tipo | Descripción |
|---|---|---|
| `id` | string (UUID) | Identificador único de la orden |
| `client_id` | string (UUID) | Cliente asociado |
| `order_number` | string | Folio generado por backend (`LAB-YYYY-NNNNN`) |
| `created_by` | string (UUID) | Usuario admin que creó la orden |
| `status` | string | `pending` \| `in_progress` \| `completed` \| `delivered` |
| `notes` | string | Notas internas opcionales |
| `created_at` | string (ISO 8601) | Fecha de creación |
| `updated_at` | string (ISO 8601) | Última modificación |
| `items` | `OrderItem[]` | Servicios incluidos en la orden |

### OrderItem

| Campo | Tipo | Descripción |
|---|---|---|
| `id` | string (UUID) | Identificador único del item |
| `service_id` | string (UUID) | Servicio del catálogo asociado |
| `status` | string | Estado actual del item |
| `created_at` | string (ISO 8601) | Fecha de creación |

### AdminRole

| Valor | Descripción |
|---|---|
| `superadmin` | Acceso total |
| `chemist` | Químico — sube y verifica resultados |
| `receptionist` | Recepcionista — gestiona clientes y órdenes |
