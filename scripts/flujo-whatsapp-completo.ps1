# =============================================================================
# Flujo completo: mismo numero - validacion + link descarga
# 1. Marcar telefono como validado (opt-in SI)
# 2. Subir resultado, verificar, publicar
# 3. Al publicar: envia LINK de descarga por WhatsApp
# 4. Al iniciar descarga: envia CODIGO por WhatsApp
# 5. Usuario ingresa codigo y obtiene PDF
# =============================================================================

param(
    [string]$BaseUrl = "http://localhost:8080",
    [string]$Phone = "+529996090293",
    [string]$PdfPath = ""
)

$base = "$BaseUrl/api/v1"
$ErrorActionPreference = "Stop"

# Resolver ruta PDF y crear copia unica (evitar DUPLICATE_FILE)
if (-not $PdfPath) {
    $scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
    $PdfPath = Join-Path $scriptDir "test-result.pdf"
}
if (-not (Test-Path $PdfPath)) {
    Write-Host "ERROR: No existe PDF en $PdfPath" -ForegroundColor Red
    exit 1
}
$pdfContent = Get-Content $PdfPath -Raw
$pdfContent = $pdfContent -replace "% unique-.*", "% unique-$([guid]::NewGuid().ToString('N').Substring(0,12))"
$pdfTemp = Join-Path $env:TEMP "test-result-$([guid]::NewGuid().ToString('N').Substring(0,8)).pdf"
[System.IO.File]::WriteAllText($pdfTemp, $pdfContent)
$PdfPath = $pdfTemp

Write-Host "`n=== FLUJO WHATSAPP COMPLETO (mismo numero: $Phone) ===" -ForegroundColor Cyan

# --- Paso 1: Login Admin ---
Write-Host "`n[1] Login Admin..." -ForegroundColor Yellow
$adminLogin = Invoke-RestMethod -Uri "$base/auth/login" -Method Post -Body '{"email":"admin@example.com","password":"SuperSecret123"}' -ContentType "application/json"
$adminToken = $adminLogin.data.tokens.access_token
$adminH = @{ Authorization = "Bearer $adminToken" }
Write-Host "  OK" -ForegroundColor Green

# --- Paso 2: Simular opt-in (validar numero) ---
Write-Host "`n[2] Validando numero ($Phone) - simulando respuesta SI al opt-in..." -ForegroundColor Yellow
$form = @{ MessageSid = "SM" + [guid]::NewGuid().ToString("N").Substring(0,20); From = "whatsapp:$Phone"; Body = "SI" }
Invoke-RestMethod -Uri "$base/webhooks/twilio/incoming" -Method Post -Body $form | Out-Null
Write-Host "  Cliente marcado whatsapp_verified. Ahora puede recibir mensajes." -ForegroundColor Green

# --- Paso 3: Obtener orden del cliente ---
Write-Host "`n[3] Obteniendo orden del cliente..." -ForegroundColor Yellow
$clients = Invoke-RestMethod -Uri "$base/clients?per_page=5" -Method Get -Headers $adminH
$client = $clients.data | Where-Object { $_.phone_number -eq $Phone } | Select-Object -First 1
if (-not $client) {
    $client = $clients.data[0]
    Write-Host "  Usando cliente: $($client.full_name) - $($client.phone_number)" -ForegroundColor Gray
}
$orders = Invoke-RestMethod -Uri "$base/orders?per_page=10" -Method Get -Headers $adminH
$order = $orders.data | Where-Object { $_.client_id -eq $client.id } | Select-Object -First 1
if (-not $order) {
    Write-Host "  ERROR: No hay orden para este cliente" -ForegroundColor Red
    exit 1
}
Write-Host "  Orden: $($order.order_number) (id: $($order.id))" -ForegroundColor Green

# --- Paso 4: Login Chemist ---
Write-Host "`n[4] Login Chemist..." -ForegroundColor Yellow
$chemistLogin = Invoke-RestMethod -Uri "$base/auth/login" -Method Post -Body '{"email":"chemist.validator@example.com","password":"SuperSecret123"}' -ContentType "application/json"
$chemistToken = $chemistLogin.data.tokens.access_token
$chemistH = @{ Authorization = "Bearer $chemistToken" }
Write-Host "  OK" -ForegroundColor Green

# --- Paso 5: Subir resultado (admin sube) ---
Write-Host "`n[5] Subiendo resultado PDF..." -ForegroundColor Yellow
$pdfFullPath = (Resolve-Path $PdfPath).Path
$uploadJson = $null
try {
    $curlOut = & curl.exe -s -X POST "$base/results" `
        -H "Authorization: Bearer $adminToken" `
        -F "order_id=$($order.id)" `
        -F "pdf=@$pdfFullPath" 2>&1
    $uploadJson = $curlOut | ConvertFrom-Json
} catch { }
if (-not $uploadJson -or -not $uploadJson.success) {
    if ($curlOut -match "DUPLICATE_FILE") {
        Write-Host "  PDF duplicado. Buscando resultado existente..." -ForegroundColor Yellow
    } else {
        Write-Host "  Fallo upload. Buscando resultado existente para esta orden..." -ForegroundColor Yellow
    }
}

# Obtener resultId
if ($uploadJson -and $uploadJson.success) {
    $resultId = $uploadJson.data.id
    $resultStatus = $uploadJson.data.status
} else {
    $results = Invoke-RestMethod -Uri "$base/results?per_page=10" -Method Get -Headers $chemistH
    $candidate = $results.data | Where-Object { $_.order_id -eq $order.id } | Select-Object -First 1
    if (-not $candidate) { throw "No hay resultado para esta orden. Ejecuta el upload manualmente." }
    $resultId = $candidate.id
    $resultStatus = $candidate.status
}
Write-Host "  Resultado: $resultId (estado: $resultStatus)" -ForegroundColor Green

# --- Paso 6: Verificar (chemist) si esta en draft ---
if ($resultStatus -eq "draft") {
    Write-Host "`n[6] Verificando resultado (chemist)..." -ForegroundColor Yellow
    Invoke-RestMethod -Uri "$base/results/$resultId/verify" -Method Post -Headers $chemistH | Out-Null
    Write-Host "  Verificado" -ForegroundColor Green
} else {
    Write-Host "`n[6] Resultado ya verificado, omitiendo" -ForegroundColor Gray
}

# --- Paso 7: Publicar (ENVIA LINK POR WHATSAPP) ---
Write-Host "`n[7] Publicando resultado -> ENVIA LINK DE DESCARGA POR WHATSAPP a $Phone" -ForegroundColor Yellow
$pubResp = Invoke-RestMethod -Uri "$base/results/$resultId/publish" -Method Post -Headers $chemistH
$downloadToken = $pubResp.data.download_token
Write-Host "  Publicado. Token descarga: $downloadToken" -ForegroundColor Green
Write-Host "  >> El usuario debe recibir un mensaje en WhatsApp con el LINK para descargar" -ForegroundColor Cyan

# --- Paso 8: Iniciar descarga (ENVIA CODIGO POR WHATSAPP) ---
Write-Host "`n[8] Iniciando descarga -> ENVIA CODIGO DE 6 DIGITOS POR WHATSAPP a $Phone" -ForegroundColor Yellow
$initResp = Invoke-RestMethod -Uri "$base/download/$downloadToken" -Method Get
$code = $initResp.data.debug_code
Write-Host "  Codigo generado: $code" -ForegroundColor Green
Write-Host "  >> El usuario debe recibir el codigo en WhatsApp" -ForegroundColor Cyan
Write-Host "  >> (En dev tambien aparece debug_code en la respuesta)" -ForegroundColor Gray

# --- Paso 9: Verificar codigo y obtener URL del PDF ---
Write-Host "`n[9] Verificando codigo y obteniendo URL del PDF..." -ForegroundColor Yellow
$verifyBody = @{ code = $code } | ConvertTo-Json
$verifyResp = Invoke-RestMethod -Uri "$base/download/$downloadToken/verify" -Method Post -Body $verifyBody -ContentType "application/json"
Write-Host "  OK. URL firmada obtenida (valida 5 min)" -ForegroundColor Green
Write-Host "  download_url: $($verifyResp.data.download_url.Substring(0, [Math]::Min(80, $verifyResp.data.download_url.Length)))..." -ForegroundColor Gray

Write-Host "`n========================================" -ForegroundColor Cyan
Write-Host "FLUJO COMPLETADO" -ForegroundColor Green
Write-Host "Resumen:"
Write-Host "  1. Numero validado (whatsapp_verified)"
Write-Host "  2. Link de descarga enviado por WhatsApp"
Write-Host "  3. Codigo enviado por WhatsApp"
Write-Host "  4. PDF disponible tras verificar codigo"
Write-Host "`nEl numero $Phone debe haber recibido 2 mensajes en WhatsApp (link + codigo)" -ForegroundColor Yellow
Write-Host "Sandbox: el numero debe haber enviado join al numero Twilio antes" -ForegroundColor Gray
Write-Host "NOTA: Si DOWNLOAD_BASE_URL es localhost, el link en WhatsApp no abrira en el movil." -ForegroundColor Gray
Write-Host "      Configura DOWNLOAD_BASE_URL con tu URL publica (ej. ngrok) en .env" -ForegroundColor Gray
