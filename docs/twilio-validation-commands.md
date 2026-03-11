# Comandos de validacion Twilio / WhatsApp (PowerShell)

Comandos individuales para validar la integracion. Base URL: `http://localhost:8080/api/v1`

## 1. Health

```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/health" -Method Get
```

## 2. Login (obtener token)

**Admin (para resend-optin, clientes):**
```powershell
$login = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/login" -Method Post -Body '{"email":"admin@example.com","password":"SuperSecret123"}' -ContentType "application/json"
$adminToken = $login.data.tokens.access_token
```

**Chemist (para resultados, publish):**
```powershell
$login = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/login" -Method Post -Body '{"email":"chemist.validator@example.com","password":"SuperSecret123"}' -ContentType "application/json"
$chemistToken = $login.data.tokens.access_token
```

## 3. Listar clientes

```powershell
$headers = @{ Authorization = "Bearer $adminToken" }
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/clients?per_page=5" -Method Get -Headers $headers
```

## 4. Resend Opt-In (envio real a Twilio)

Reemplaza `CLIENT_ID` con el UUID del cliente (ej: `3e597317-0aba-4c2e-82c9-51e2db0809a4`):

```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/clients/CLIENT_ID/resend-optin" -Method Post -Headers $headers
```

## 5. Webhook Incoming (simular respuesta SI)

Reemplaza `PHONE` con el telefono E.164 del cliente (ej: `+529996090293`):

```powershell
$form = @{ MessageSid = "SM1234567890"; From = "whatsapp:PHONE"; Body = "SI" }
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/webhooks/twilio/incoming" -Method Post -Body $form
```

## 6. Webhook Status (simular callback de entrega)

```powershell
$form = @{ MessageSid = "SM123"; MessageStatus = "delivered"; ErrorCode = ""; ErrorMessage = "" }
Invoke-WebRequest -Uri "http://localhost:8080/api/v1/webhooks/twilio/status" -Method Post -Body $form -UseBasicParsing
```

## 7. Publish resultado (dispara notificacion WhatsApp)

Requiere token de chemist. Reemplaza `RESULT_ID` con UUID del resultado en estado `verified`:

```powershell
$chemistHeaders = @{ Authorization = "Bearer $chemistToken" }
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/results/RESULT_ID/publish" -Method Post -Headers $chemistHeaders
```

## 8. Flujo descarga (envio de codigo por WhatsApp)

Al llamar `GET /download/:token`, el backend genera un codigo de 6 digitos y lo envia por WhatsApp usando la plantilla `TWILIO_CODE_TEMPLATE_SID`. Requiere que el cliente tenga `whatsapp_verified = true`.

```powershell
# 1. Iniciar descarga - DISPARA ENVIO DE CODIGO A WHATSAPP
$init = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/download/TOKEN" -Method Get

# En dev: la respuesta incluye debug_code (para pruebas sin telefono)
# En prod: el usuario recibe el codigo por WhatsApp
$init.data.debug_code
$init.data.verification_required

# 2. Verificar codigo (el que llego por WhatsApp o debug_code)
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/download/TOKEN/verify" -Method Post -Body '{"code":"123456"}' -ContentType "application/json"
```

## 9. Flujo completo: probar envio de codigo al telefono

Secuencia para enviar el codigo de descarga al WhatsApp del cliente:

```powershell
$base = "http://localhost:8080/api/v1"

# Paso 1: Login admin
$login = Invoke-RestMethod -Uri "$base/auth/login" -Method Post -Body '{"email":"admin@example.com","password":"SuperSecret123"}' -ContentType "application/json"
$adminToken = $login.data.tokens.access_token
$adminH = @{ Authorization = "Bearer $adminToken" }

# Paso 2: Obtener cliente y marcar whatsapp_verified (simular opt-in SI)
$clients = Invoke-RestMethod -Uri "$base/clients?per_page=1" -Method Get -Headers $adminH
$client = $clients.data[0]
$phone = $client.phone_number
Write-Host "Cliente: $($client.full_name) - $phone"

# Simular que el cliente respondio SI al opt-in
$form = @{ MessageSid = "SMsim"; From = "whatsapp:$phone"; Body = "SI" }
Invoke-RestMethod -Uri "$base/webhooks/twilio/incoming" -Method Post -Body $form
Write-Host "Cliente marcado whatsapp_verified"

# Paso 3: Login chemist y publicar un resultado
$chemistLogin = Invoke-RestMethod -Uri "$base/auth/login" -Method Post -Body '{"email":"chemist.validator@example.com","password":"SuperSecret123"}' -ContentType "application/json"
$chemistToken = $chemistLogin.data.tokens.access_token
$chemistH = @{ Authorization = "Bearer $chemistToken" }

# Listar resultados y buscar uno verified
$results = Invoke-RestMethod -Uri "$base/results?per_page=10" -Method Get -Headers $chemistH
$toPublish = ($results.data | Where-Object { $_.status -eq "verified" })[0]
if ($toPublish) {
    $pub = Invoke-RestMethod -Uri "$base/results/$($toPublish.id)/publish" -Method Post -Headers $chemistH
    $downloadToken = $pub.data.download_token
    Write-Host "Resultado publicado. Token: $downloadToken"
} else {
    Write-Host "No hay resultado verified. Sube uno, verificalo con otro quimico, luego publicalo."
}

# Paso 4: Iniciar descarga - ENVIA CODIGO POR WHATSAPP AL TELEFONO
$init = Invoke-RestMethod -Uri "$base/download/$downloadToken" -Method Get
Write-Host "Codigo generado. En dev tambien en respuesta: $($init.data.debug_code)"
Write-Host "El usuario con $phone debe recibir el codigo en WhatsApp"

# Paso 5: Verificar con el codigo (el de WhatsApp o debug_code)
$code = $init.data.debug_code
$verify = Invoke-RestMethod -Uri "$base/download/$downloadToken/verify" -Method Post -Body "{`"code`":`"$code`"}" -ContentType "application/json"
Write-Host "Descarga OK. URL: $($verify.data.download_url.Substring(0,50))..."
```

Nota: si no hay resultado `verified`, sube un PDF, verificalo con otro usuario (quimico), y luego publicalo.

## Plantillas Twilio - orden de variables

Verificar en la consola de Twilio que las plantillas aprobadas usen el mismo orden:

| Plantilla | SID | Variable 1 | Variable 2 | Variable 3 |
|-----------|-----|------------|------------|------------|
| Opt-in | HX199c24c... | Nombre lab | - | - |
| Resultado listo | HXac15941... | Nombre lab | No. orden | URL descarga |
| **Codigo descarga** | **HX5fcfec4e...** | **Codigo 6 digitos** | - | - |

Si la plantilla en Twilio tiene otro orden (ej. variable "codigo" o distinto index), el mapeo en `twilio_provider.go` debe ajustarse.

**Sandbox Twilio**: El numero del cliente (+52...) debe haber enviado `join <codigo>` al numero de Twilio (+14155238886) desde WhatsApp antes de poder recibir mensajes.

## Script automatico

Para ejecutar todas las validaciones de una vez:

```powershell
# Sin envio real a WhatsApp (evita gastar cuota Twilio)
.\scripts\validate-twilio.ps1 -SkipRealWhatsApp

# Con envio real (resend-optin a Twilio)
.\scripts\validate-twilio.ps1

# Con URL distinta
.\scripts\validate-twilio.ps1 -BaseUrl "https://mi-api.example.com"
```

## Notas

- **Sandbox Twilio**: El numero destino debe enviar `join <codigo>` al numero de Twilio antes de recibir mensajes.
- **Firma Twilio**: En `SERVER_ENV=development` la validacion de firma `X-Twilio-Signature` se omite.
- **Webhook URL**: Configurar en Twilio la URL publica (ej: ngrok) apuntando a `/api/v1/webhooks/twilio` o `/api/v1/webhooks/twilio/incoming`.
