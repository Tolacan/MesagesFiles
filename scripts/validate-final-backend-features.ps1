# =============================================================================
# Validacion final de features backend:
# - auth/logout
# - admin users CRUD
# - audit log
# - rate limit (opcional)
#
# Uso:
#   .\scripts\validate-final-backend-features.ps1
#   .\scripts\validate-final-backend-features.ps1 -TestRateLimit
# =============================================================================

param(
    [string]$BaseUrl = "http://localhost:8080",
    [string]$AdminEmail = "admin@example.com",
    [string]$AdminPassword = "SuperSecret123",
    [switch]$TestRateLimit
)

$ErrorActionPreference = "Stop"
$ApiBase = "$BaseUrl/api/v1"
$script:AdminAccessToken = $null
$script:AdminRefreshToken = $null
$script:AdminHeaders = $null
$script:TempUserId = $null
$script:TempUserEmail = $null
$script:AuditActionCreatedFound = $false
$script:AuditActionUpdatedFound = $false
$script:AuditActionDeactivatedFound = $false

function Write-Step { param([string]$Msg) Write-Host "`n>> $Msg" -ForegroundColor Cyan }
function Write-Ok   { param([string]$Msg) Write-Host "  OK: $Msg" -ForegroundColor Green }
function Write-Warn { param([string]$Msg) Write-Host "  WARN: $Msg" -ForegroundColor Yellow }
function Write-Err  { param([string]$Msg) Write-Host "  ERROR: $Msg" -ForegroundColor Red }

function Assert-True {
    param(
        [bool]$Condition,
        [string]$Message
    )

    if (-not $Condition) {
        throw $Message
    }
}

function Login-Admin {
    Write-Step "1. Login admin"

    $body = @{
        email    = $AdminEmail
        password = $AdminPassword
    } | ConvertTo-Json

    $resp = Invoke-RestMethod -Uri "$ApiBase/auth/login" -Method Post -ContentType "application/json" -Body $body
    $script:AdminAccessToken = $resp.data.tokens.access_token
    $script:AdminRefreshToken = $resp.data.tokens.refresh_token
    $script:AdminHeaders = @{ Authorization = "Bearer $script:AdminAccessToken" }

    Assert-True ($resp.data.user.role -eq "superadmin") "El usuario autenticado no es superadmin"
    Write-Ok "Login correcto. Role: $($resp.data.user.role)"
}

function Test-AdminUserValidation {
    Write-Step "2. Validacion: chemist sin license_number"

    $body = @{
        full_name = "Chemist Sin Licencia"
        email = "chemist-no-license-$([guid]::NewGuid().ToString('N').Substring(0,8))@example.com"
        password = "SuperSecret123"
        role = "chemist"
    } | ConvertTo-Json

    try {
        Invoke-RestMethod -Uri "$ApiBase/admin/users" -Method Post -Headers $script:AdminHeaders -ContentType "application/json" -Body $body | Out-Null
        throw "Se esperaba VALIDATION_ERROR al crear chemist sin licencia"
    } catch {
        $raw = $_.ErrorDetails.Message
        $err = $null
        if ($raw) {
            $err = $raw | ConvertFrom-Json -ErrorAction SilentlyContinue
        }

        if (-not $err) {
            throw
        }

        Assert-True ($err.code -eq "VALIDATION_ERROR") "Codigo inesperado: $($err.code)"
        Write-Ok "La API exige license_number para rol chemist"
    }
}

function Create-TempAdminUser {
    Write-Step "3. Crear usuario temporal"

    $suffix = [guid]::NewGuid().ToString("N").Substring(0, 8)
    $script:TempUserEmail = "recep.final.$suffix@example.com"
    $body = @{
        full_name = "Recepcion Final $suffix"
        email = $script:TempUserEmail
        password = "SuperSecret123"
        role = "receptionist"
    } | ConvertTo-Json

    $resp = Invoke-RestMethod -Uri "$ApiBase/admin/users" -Method Post -Headers $script:AdminHeaders -ContentType "application/json" -Body $body
    $script:TempUserId = $resp.data.id

    Assert-True ($resp.data.email -eq $script:TempUserEmail) "El email devuelto no coincide"
    Assert-True ($resp.data.role -eq "receptionist") "El rol creado no coincide"
    Assert-True ($resp.data.is_active -eq $true) "El usuario nuevo no quedo activo"
    Write-Ok "Usuario temporal creado: $script:TempUserId"
}

function Get-TempAdminUser {
    Write-Step "4. Obtener usuario por ID"

    $resp = Invoke-RestMethod -Uri "$ApiBase/admin/users/$script:TempUserId" -Method Get -Headers $script:AdminHeaders
    Assert-True ($resp.data.id -eq $script:TempUserId) "El ID consultado no coincide"
    Assert-True ($resp.data.email -eq $script:TempUserEmail) "El email consultado no coincide"
    Write-Ok "GET /admin/users/:id correcto"
}

function List-And-FilterAdminUsers {
    Write-Step "5. Listar y filtrar admin users"

    $allResp = Invoke-RestMethod -Uri "$ApiBase/admin/users?page=1&per_page=10" -Method Get -Headers $script:AdminHeaders
    Assert-True ($allResp.total -ge 1) "La lista de admin users deberia tener registros"

    $filteredResp = Invoke-RestMethod -Uri "$ApiBase/admin/users?page=1&per_page=10&role=receptionist&is_active=true" -Method Get -Headers $script:AdminHeaders
    $emails = @($filteredResp.data | ForEach-Object { $_.email })
    Assert-True ($emails -contains $script:TempUserEmail) "El usuario temporal no aparecio en el filtro"
    Write-Ok "List y filtros de admin users correctos"
}

function Update-TempAdminUser {
    Write-Step "6. Actualizar usuario temporal a chemist"

    $body = @{
        full_name = "Quimico Final Validado"
        email = $script:TempUserEmail
        password = "SuperSecret123"
        role = "chemist"
        license_number = "CHEM-FINAL-001"
    } | ConvertTo-Json

    $resp = Invoke-RestMethod -Uri "$ApiBase/admin/users/$script:TempUserId" -Method Put -Headers $script:AdminHeaders -ContentType "application/json" -Body $body
    Assert-True ($resp.data.role -eq "chemist") "El rol no cambio a chemist"
    Assert-True ($resp.data.license_number -eq "CHEM-FINAL-001") "La licencia no se actualizo"
    Write-Ok "PUT /admin/users/:id correcto"
}

function Deactivate-TempAdminUser {
    Write-Step "7. Desactivar usuario temporal"

    $resp = Invoke-RestMethod -Uri "$ApiBase/admin/users/$script:TempUserId/deactivate" -Method Patch -Headers $script:AdminHeaders
    Assert-True ($resp.data.is_active -eq $false) "El usuario no quedo desactivado"
    Write-Ok "PATCH /admin/users/:id/deactivate correcto"
}

function Check-AuditLog {
    Write-Step "8. Consultar audit log"

    $resp = Invoke-RestMethod -Uri "$ApiBase/admin/audit?page=1&per_page=50&entity_type=admin_user" -Method Get -Headers $script:AdminHeaders
    $items = @($resp.data)

    foreach ($item in $items) {
        if ($item.entity_id -eq $script:TempUserId -and $item.action -eq "admin_user.created") { $script:AuditActionCreatedFound = $true }
        if ($item.entity_id -eq $script:TempUserId -and $item.action -eq "admin_user.updated") { $script:AuditActionUpdatedFound = $true }
        if ($item.entity_id -eq $script:TempUserId -and $item.action -eq "admin_user.deactivated") { $script:AuditActionDeactivatedFound = $true }
    }

    Assert-True $script:AuditActionCreatedFound "No se encontro auditoria admin_user.created"
    Assert-True $script:AuditActionUpdatedFound "No se encontro auditoria admin_user.updated"
    Assert-True $script:AuditActionDeactivatedFound "No se encontro auditoria admin_user.deactivated"
    Write-Ok "Audit log contiene create, update y deactivate"
}

function Test-Logout {
    Write-Step "9. Logout"

    $body = @{
        refresh_token = $script:AdminRefreshToken
    } | ConvertTo-Json

    $resp = Invoke-RestMethod -Uri "$ApiBase/auth/logout" -Method Post -Headers $script:AdminHeaders -ContentType "application/json" -Body $body
    Assert-True ($resp.data.message -eq "logged out successfully") "Mensaje de logout inesperado"
    Write-Ok "Logout correcto"
}

function Test-RateLimit {
    Write-Step "10. Rate limit login (opcional)"

    $hit429 = $false
    for ($i = 1; $i -le 6; $i++) {
        try {
            $body = @{
                email = $AdminEmail
                password = $AdminPassword
            } | ConvertTo-Json

            Invoke-RestMethod -Uri "$ApiBase/auth/login" -Method Post -ContentType "application/json" -Body $body | Out-Null
            Write-Host "  intento ${i}: 200" -ForegroundColor Gray
        } catch {
            $raw = $_.ErrorDetails.Message
            $err = $null
            if ($raw) {
                $err = $raw | ConvertFrom-Json -ErrorAction SilentlyContinue
            }

            if ($err -and $err.code -eq "RATE_LIMIT_EXCEEDED") {
                $hit429 = $true
                Write-Ok "Rate limit activo. intento $i retorno RATE_LIMIT_EXCEEDED"
                break
            }

            throw
        }
    }

    Assert-True $hit429 "No se detecto RATE_LIMIT_EXCEEDED en login"
}

try {
    Login-Admin
    Test-AdminUserValidation
    Create-TempAdminUser
    Get-TempAdminUser
    List-And-FilterAdminUsers
    Update-TempAdminUser
    Deactivate-TempAdminUser
    Check-AuditLog
    Test-Logout

    if ($TestRateLimit) {
        Test-RateLimit
    }

    Write-Host "`n========================================" -ForegroundColor Cyan
    Write-Host "Validacion final completada correctamente." -ForegroundColor Green
    Write-Host "Usuario temporal probado: $script:TempUserId" -ForegroundColor Gray
} catch {
    Write-Host "`n========================================" -ForegroundColor Red
    Write-Err $_
    exit 1
}
