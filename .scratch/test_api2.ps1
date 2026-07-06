$ErrorActionPreference = "Continue"

# Login
$loginBody = '{"username":"admin","password":"admin123"}'
$loginResp = Invoke-WebRequest -Uri 'http://localhost:8080/api/auth/login' -Method POST -ContentType 'application/json' -Body $loginBody -UseBasicParsing
$loginData = $loginResp.Content | ConvertFrom-Json
$token = $loginData.data.token
$headers = @{ Authorization = "Bearer $token" }

# Test file listing for folder_id=2 (the actual folder)
Write-Host "=== FILES LIST (folder_id=2, path=/) ==="
try {
    $filesResp = Invoke-WebRequest -Uri 'http://localhost:8080/api/files/list?folder_id=2&path=/' -Method GET -Headers $headers -UseBasicParsing
    Write-Host $filesResp.Content.Substring(0, [Math]::Min(3000, $filesResp.Content.Length))
} catch {
    Write-Host "FAILED: $($_.Exception.Message)"
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        Write-Host $reader.ReadToEnd()
    }
}

# Also test with folder_id=2 and sub-path
Write-Host "`n=== FILES LIST (folder_id=2, path=/test/) ==="
try {
    $filesResp2 = Invoke-WebRequest -Uri 'http://localhost:8080/api/files/list?folder_id=2&path=/test/' -Method GET -Headers $headers -UseBasicParsing
    Write-Host $filesResp2.Content.Substring(0, [Math]::Min(3000, $filesResp2.Content.Length))
} catch {
    Write-Host "FAILED: $($_.Exception.Message)"
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        Write-Host $reader.ReadToEnd()
    }
}

# Check Alist directly
Write-Host "`n=== ALIST DIRECT: /api/fs/list /baidu ==="
try {
    $alistBody = '{"path":"/baidu","page":1,"per_page":20,"refresh":false}'
    $alistResp = Invoke-WebRequest -Uri 'http://localhost:5244/api/fs/list' -Method POST -ContentType 'application/json' -Body $alistBody -UseBasicParsing
    Write-Host $alistResp.Content.Substring(0, [Math]::Min(3000, $alistResp.Content.Length))
} catch {
    Write-Host "FAILED: $($_.Exception.Message)"
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        Write-Host $reader.ReadToEnd()
    }
}
