$ErrorActionPreference = "Continue"

# Login
$loginBody = '{"username":"admin","password":"admin123"}'
try {
    $loginResp = Invoke-WebRequest -Uri 'http://localhost:8080/api/auth/login' -Method POST -ContentType 'application/json' -Body $loginBody -UseBasicParsing
    Write-Host "=== LOGIN RESPONSE ==="
    Write-Host $loginResp.Content
    
    $loginData = $loginResp.Content | ConvertFrom-Json
    $token = $loginData.data.token
    Write-Host "`n=== TOKEN: $token ==="
} catch {
    Write-Host "=== LOGIN FAILED ==="
    Write-Host $_.Exception.Message
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        Write-Host $reader.ReadToEnd()
    }
    exit 1
}

# Get user access codes
$headers = @{ Authorization = "Bearer $token" }
try {
    $codesResp = Invoke-WebRequest -Uri 'http://localhost:8080/api/user/access-codes' -Method GET -Headers $headers -UseBasicParsing
    Write-Host "`n=== ACCESS CODES RESPONSE ==="
    Write-Host $codesResp.Content
} catch {
    Write-Host "`n=== ACCESS CODES FAILED ==="
    Write-Host $_.Exception.Message
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        Write-Host $reader.ReadToEnd()
    }
}

# List folders (admin)
try {
    $foldersResp = Invoke-WebRequest -Uri 'http://localhost:8080/api/admin/folders' -Method GET -Headers $headers -UseBasicParsing
    Write-Host "`n=== FOLDERS RESPONSE ==="
    Write-Host $foldersResp.Content
} catch {
    Write-Host "`n=== FOLDERS FAILED ==="
    Write-Host $_.Exception.Message
}

# Test file listing for folder 1
try {
    $filesResp = Invoke-WebRequest -Uri 'http://localhost:8080/api/files/list?folder_id=1&path=/' -Method GET -Headers $headers -UseBasicParsing
    Write-Host "`n=== FILES LIST RESPONSE (folder_id=1) ==="
    Write-Host $filesResp.Content.Substring(0, [Math]::Min(2000, $filesResp.Content.Length))
} catch {
    Write-Host "`n=== FILES LIST FAILED ==="
    Write-Host $_.Exception.Message
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        Write-Host $reader.ReadToEnd()
    }
}
