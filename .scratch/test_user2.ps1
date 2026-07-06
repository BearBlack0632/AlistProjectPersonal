$ErrorActionPreference = "Continue"

# Login as user 2 (wx_otZ1e7Cl) - try common passwords
# First let's check what users exist
Write-Host "=== Testing API for different users ==="

# Try login as admin first
$loginBody = '{"username":"admin","password":"admin123"}'
$loginResp = Invoke-WebRequest -Uri 'http://localhost:8080/api/auth/login' -Method POST -ContentType 'application/json' -Body $loginBody -UseBasicParsing
$loginData = $loginResp.Content | ConvertFrom-Json
$adminToken = $loginData.data.token
Write-Host "Admin login OK"

# Get access codes as admin
$headers = @{ Authorization = "Bearer $adminToken" }
$codesResp = Invoke-WebRequest -Uri 'http://localhost:8080/api/user/access-codes' -Method GET -Headers $headers -UseBasicParsing
Write-Host "`n=== Admin access codes ==="
Write-Host $codesResp.Content

# Now try to check user 2's data via admin API
Write-Host "`n=== All users ==="
$usersResp = Invoke-WebRequest -Uri 'http://localhost:8080/api/admin/users' -Method GET -Headers $headers -UseBasicParsing
Write-Host $usersResp.Content

# Check user 2's folder access
Write-Host "`n=== User 2 folder access ==="
try {
    $accessResp = Invoke-WebRequest -Uri 'http://localhost:8080/api/admin/users/2/folder-access' -Method GET -Headers $headers -UseBasicParsing
    Write-Host $accessResp.Content
} catch {
    Write-Host "FAILED: $($_.Exception.Message)"
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        Write-Host $reader.ReadToEnd()
    }
}

# Also test files/list as admin for folder 2
Write-Host "`n=== Files list as admin (folder_id=2) ==="
try {
    $filesResp = Invoke-WebRequest -Uri 'http://localhost:8080/api/files/list?folder_id=2&path=/' -Method GET -Headers $headers -UseBasicParsing
    $filesData = $filesResp.Content | ConvertFrom-Json
    Write-Host "code: $($filesData.code), files count: $($filesData.data.content.Count)"
    foreach ($f in $filesData.data.content) {
        Write-Host "  $($f.name) (dir=$($f.is_dir))"
    }
} catch {
    Write-Host "FAILED: $($_.Exception.Message)"
}
