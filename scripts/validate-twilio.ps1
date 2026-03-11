# =============================================================================
# Script de validacion de API Twilio / WhatsApp - Laboratorio XYZ
# Uso: .\scripts\validate-twilio.ps1 [-BaseUrl "http://localhost:8080"]
# =============================================================================

param(
    [string]$BaseUrl = "http://localhost:8080",
    [string]$AdminEmail = "admin@example.com",
    [string]$AdminPassword = "SuperSecret123",
    [string]$ChemistEmail = "chemist.validator@example.com",
    [string]$ChemistPassword = "SuperSecret123",
    [switch]$SkipRealWhatsApp,
    [switch]$VerboseOutput
)

$ApiBase = "$BaseUrl/api/v1"
$ErrorActionPreference = "Stop"
$script:ClientId = $null
$script:ClientPhone = $null
$script:VerifiedResultId = $null
$script:DownloadToken = $null

function Write-Step { param([string]$Msg) Write-Host "`n>> $Msg" -ForegroundColor Cyan }
function Write-Ok   { param([string]$Msg) Write-Host "  OK: $Msg" -ForegroundColor Green }
function Write-Warn { param([string]$Msg) Write-Host "  WARN: $Msg" -ForegroundColor Yellow }
function Write-Err  { param([string]$Msg) Write-Host "  ERROR: $Msg" -ForegroundColor Red }

# --- 1. Health Check ---
Write-Step "1. Health Check"
try {
    $health = Invoke-RestMethod -Uri "$ApiBase/health" -Method Get
    if ($health.status -eq "healthy") {
        Write-Ok "API saludable. Postgres: $($health.services.postgres), Redis: $($health.services.redis)"
    } else { throw "Status no healthy" }
} catch {
    Write-Err "Health fallo: $_"
    exit 1
}

# --- 2. Login Admin ---
Write-Step "2. Login Admin"
try {
    $loginBody = @{ email = $AdminEmail; password = $AdminPassword } | ConvertTo-Json
    $loginResp = Invoke-RestMethod -Uri "$ApiBase/auth/login" -Method Post -Body $loginBody -ContentType "application/json"
    $adminToken = $loginResp.data.tokens.access_token
    Write-Ok "Admin logueado (rol: $($loginResp.data.user.role))"
} catch {
    Write-Err "Login admin fallo: $_"
    exit 1
}

# --- 3. Listar clientes ---
Write-Step "3. Listar clientes"
try {
    $headers = @{ Authorization = "Bearer $adminToken" }
    $clients = Invoke-RestMethod -Uri "$ApiBase/clients?per_page=5" -Method Get -Headers $headers
    $clientList = @($clients.data)
    $clientCount = $clientList.Count
    if ($clientCount -eq 0) {
        Write-Warn "No hay clientes. Crea uno con: POST $ApiBase/clients (receptionist/admin)"
    } else {
        $firstClient = $clientList[0]
        $script:ClientId = $firstClient.id
        $script:ClientPhone = $firstClient.phone_number
        Write-Ok "Clientes encontrados: $($clients.total). Usando cliente: $($firstClient.full_name) (ID: $ClientId, Tel: $ClientPhone)"
    }
} catch {
    Write-Err "Listar clientes fallo: $_"
    exit 1
}

# --- 4. Resend Opt-In (envio real a WhatsApp) ---
Write-Step "4. Resend Opt-In"
if ($SkipRealWhatsApp) {
    Write-Warn "Omitting resend-optin (flag -SkipRealWhatsApp). Para probar envio real, quita el flag."
} elseif (-not $script:ClientId) {
    Write-Warn "No hay cliente para probar resend-optin."
} else {
    try {
        $optinResp = Invoke-RestMethod -Uri "$ApiBase/clients/$script:ClientId/resend-optin" -Method Post -Headers $headers
        Write-Ok $optinResp.data.message
        Write-Host "  >> El paciente debe recibir el mensaje en WhatsApp y responder SI." -ForegroundColor Gray
        Write-Host "  >> En sandbox Twilio, el numero debe haber ejecutado join antes." -ForegroundColor Gray
    } catch {
        $err = $_.ErrorDetails.Message | ConvertFrom-Json -ErrorAction SilentlyContinue
        $code = if ($err) { $err.code } else { "UNKNOWN" }
        $msg = if ($err) { $err.message } else { $_.Exception.Message }
        Write-Warn "Resend-optin: $code - $msg"
        if ($code -eq "WHATSAPP_SANDBOX_NOT_JOINED") {
            Write-Host "  >> El numero $script:ClientPhone debe unirse al sandbox de Twilio desde WhatsApp." -ForegroundColor Gray
        }
    }
}

# --- 5. Webhook Incoming (simular respuesta SI del paciente) ---
Write-Step "5. Webhook Incoming (simulacion opt-in SI)"
if (-not $script:ClientPhone) {
    Write-Warn "No hay telefono de cliente. Omitiendo simulacion de webhook incoming."
} else {
    $fromPhone = "whatsapp:$script:ClientPhone"
    $body = "SI"
    try {
        $formData = @{
            MessageSid = "SM" + [guid]::NewGuid().ToString("N").Substring(0, 32)
            From       = $fromPhone
            Body       = $body
        }
        $webhookResp = Invoke-RestMethod -Uri "$ApiBase/webhooks/twilio/incoming" -Method Post -Body $formData
        Write-Ok "Webhook incoming aceptado. TwiML devuelto (XML)."
        if ($VerboseOutput) { $webhookResp | ConvertTo-Json -Depth 2 }
    } catch {
        Write-Err "Webhook incoming fallo: $_"
    }
}

# --- 6. Webhook Incoming (respuesta NO opt-in) ---
Write-Step "6. Webhook Incoming (respuesta no-SI)"
$formDataNo = @{
    MessageSid = "SM" + [guid]::NewGuid().ToString("N").Substring(0, 32)
    From       = "whatsapp:+521234567890"
    Body       = "no"
}
try {
    $webhookNo = Invoke-RestMethod -Uri "$ApiBase/webhooks/twilio/incoming" -Method Post -Body $formDataNo
    Write-Ok "Webhook con Body=no aceptado (debe pedir responder SI)."
} catch {
    Write-Warn "Webhook no-SI: $_"
}

# --- 7. Webhook Status ---
Write-Step "7. Webhook Status (callback de entrega)"
$statusForm = @{
    MessageSid   = "SM1234567890abcdef1234567890abcdef"
    MessageStatus = "delivered"
    ErrorCode    = ""
    ErrorMessage = ""
}
try {
    $statusResp = Invoke-WebRequest -Uri "$ApiBase/webhooks/twilio/status" -Method Post -Body $statusForm -UseBasicParsing
    if ($statusResp.StatusCode -eq 204) {
        Write-Ok "Webhook status aceptado (204). MessageSid desconocido se ignora correctamente."
    } else {
        Write-Warn "Status code inesperado: $($statusResp.StatusCode)"
    }
} catch {
    Write-Err "Webhook status fallo: $_"
}

# --- 8. Login Chemist y flujo de resultados ---
Write-Step "8. Login Chemist"
try {
    $chemistBody = @{ email = $ChemistEmail; password = $ChemistPassword } | ConvertTo-Json
    $chemistResp = Invoke-RestMethod -Uri "$ApiBase/auth/login" -Method Post -Body $chemistBody -ContentType "application/json"
    $chemistToken = $chemistResp.data.tokens.access_token
    Write-Ok "Chemist logueado (license: $($chemistResp.data.user.license_number))"
} catch {
    Write-Err "Login chemist fallo: $_"
}

# --- 9. Listar ordenes y resultados ---
Write-Step "9. Listar ordenes y resultados"
$chemistHeaders = @{ Authorization = "Bearer $chemistToken" }
try {
    $orders = Invoke-RestMethod -Uri "$ApiBase/orders?per_page=5" -Method Get -Headers $chemistHeaders
    Write-Ok "Ordenes: $($orders.total)"
    $results = Invoke-RestMethod -Uri "$ApiBase/results?per_page=5" -Method Get -Headers $chemistHeaders
    Write-Ok "Resultados: $($results.total)"
    if ($results.total -gt 0) {
        $resultsList = @($results.data)
        $verified = $resultsList | Where-Object { $_.status -eq "verified" }
        if ($verified) {
            $script:VerifiedResultId = (@($verified)[0]).id
            Write-Ok "Hay resultado verified para publicar: $script:VerifiedResultId"
        }
        $withToken = $resultsList | Where-Object { $_.download_token }
        if ($withToken) {
            $script:DownloadToken = (@($withToken)[0]).download_token
            Write-Ok "Hay resultado publicado. Token descarga: $script:DownloadToken"
        }
    }
} catch {
    Write-Warn "Listar ordenes/resultados: $_"
}

# --- 10. Publish (dispara notificacion WhatsApp si cliente verificado) ---
if ($script:VerifiedResultId) {
    Write-Step "10. Publish resultado (envia notificacion WhatsApp si cliente whatsapp_verified)"
    try {
        $publishResp = Invoke-RestMethod -Uri "$ApiBase/results/$script:VerifiedResultId/publish" -Method Post -Headers $chemistHeaders
        Write-Ok "Publicado. download_token: $($publishResp.data.download_token)"
    } catch {
        Write-Warn "Publish: $_"
    }
}

# --- 11. Flujo descarga (GET + verify) ---
if ($script:DownloadToken) {
    Write-Step "11. Flujo descarga (GET + verify)"
    try {
        $init = Invoke-RestMethod -Uri "$ApiBase/download/$script:DownloadToken" -Method Get
        $code = $init.data.debug_code
        Write-Ok "Inicio descarga. debug_code (dev): $code"
        $verifyBody = @{ code = $code } | ConvertTo-Json
        $verify = Invoke-RestMethod -Uri "$ApiBase/download/$script:DownloadToken/verify" -Method Post -Body $verifyBody -ContentType "application/json"
        Write-Ok "Codigo verificado. download_url recibida."
    } catch {
        Write-Warn "Descarga: $_"
    }
} else {
    Write-Step "11. Flujo descarga"
    Write-Warn "No hay resultado publicado con token. Publica uno antes para probar descarga."
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Validacion Twilio completada." -ForegroundColor Green
Write-Host "Pruebas WhatsApp real: quita -SkipRealWhatsApp" -ForegroundColor Gray
Write-Host "Detalle: -VerboseOutput" -ForegroundColor Gray
