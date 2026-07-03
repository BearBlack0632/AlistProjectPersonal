#Requires -Version 5.1
# ============================================================
#  BKsoftware 服务控制系统 - 系统托盘服务管理器 v3.0
#  System Tray Service Manager with Dashboard
#  Right-click tray icon for menu | Double-click for dashboard
# ============================================================

[CmdletBinding()]
param()

Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing

# ==================== Configuration ====================
$script:Services = @(
    @{ Name = 'Frontend';    Label = '前端服务';    Port = 3000; Dir = 'e:\BK_office_space\WorkSpace\PlaceOrderSoftware\AS_POS\trunk\debug-front\vue3-element-admin-master'; Cmd = 'npx vite --port 3000'; WinTitle = 'AS_POS-FE' }
    @{ Name = 'MainBackend'; Label = '主后端服务';  Port = 5064; Dir = 'e:\BK_office_space\WorkSpace\PlaceOrderSoftware\AS_POS\trunk\debug-backapi\AssessmentSystem\AssessmentSystem.Api'; Cmd = 'dotnet run'; WinTitle = 'AS_POS-BE' }
    @{ Name = 'FormAPI';     Label = '财务后端服务'; Port = 5263; Dir = 'e:\BK_office_space\WorkSpace\PlaceOrderSoftware\AS_POS\trunk\debug-finance\FormAPI\FormAPI'; Cmd = 'dotnet run'; WinTitle = 'AS_POS-FA' }
    @{ Name = 'OrderingAPI'; Label = '下单后端服务'; Port = 5065; Dir = 'e:\BK_office_space\WorkSpace\PlaceOrderSoftware\AS_POS\trunk\debug-backapi\OrderingApi'; Cmd = 'dotnet run'; WinTitle = 'AS_POS-OA' }
)

# ==================== State ====================
$script:StatusCache = @{}
$script:DashRows    = $null   # shared ref when dashboard is open

# ==================== Form & Timer ====================
$form = New-Object System.Windows.Forms.Form
$form.Text  = 'BKsoftware_ServiceCtrl'
$form.Width = 0; $form.Height = 0
$form.ShowInTaskbar = $false
$form.FormBorderStyle = 'None'
$form.Opacity = 0

$timer = New-Object System.Windows.Forms.Timer
$timer.Interval = 3000

# ==================== Tray Icon ====================
$tray = New-Object System.Windows.Forms.NotifyIcon
$tray.Visible = $true
$tray.Text    = 'BKsoftware 服务控制系统'

# ==================== Icon Factory ====================
function New-CircleIcon {
    param([string]$Color)
    $bmp = New-Object System.Drawing.Bitmap(16, 16)
    $g   = [System.Drawing.Graphics]::FromImage($bmp)
    $g.SmoothingMode = 'AntiAlias'
    $g.Clear([System.Drawing.Color]::Transparent)
    $brush = New-Object System.Drawing.SolidBrush($Color)
    $g.FillEllipse($brush, 1, 1, 13, 13)
    $pen = New-Object System.Drawing.Pen([System.Drawing.Color]::FromArgb(80, 0, 0, 0), 1)
    $g.DrawEllipse($pen, 1, 1, 13, 13)
    $g.Dispose()
    $icon = [System.Drawing.Icon]::FromHandle($bmp.GetHicon())
    $bmp.Dispose()
    return $icon
}

# ==================== Port Check ====================
function Test-Port {
    param([int]$Port)
    $result = netstat -ano 2>$null | Select-String ":$Port\s" | Select-String "LISTENING"
    return ($null -ne $result -and $result.Count -gt 0)
}

# ==================== Status Helpers ====================
function Get-StatusIcon { param([bool]$Up); if ($Up) { return "[运行]" } else { return "[停止]" } }

function Update-TrayIcon {
    $total   = $script:Services.Count
    $running = 0
    foreach ($svc in $script:Services) {
        $up = Test-Port $svc.Port
        $script:StatusCache[$svc.Name] = $up
        if ($up) { $running++ }
    }
    if    ($running -eq 0)     { $color = [System.Drawing.Color]::Red }
    elseif($running -eq $total){ $color = [System.Drawing.Color]::LimeGreen }
    else                       { $color = [System.Drawing.Color]::Orange }

    $old = $tray.Icon
    $tray.Icon = New-CircleIcon $color
    if ($old) { $old.Dispose() }

    $tray.Text = "BKsoftware  ($running / $total running)"

    # Update dashboard if open
    if ($script:DashRows) {
        for ($i = 0; $i -lt $script:Services.Count; $i++) {
            $svc = $script:Services[$i]
            $up  = $script:StatusCache[$svc.Name]
            $row = $script:DashRows[$i]
            $row.StatusLbl.Text = Get-StatusIcon $up
            $row.StatusLbl.ForeColor = if ($up) { [System.Drawing.Color]::FromArgb(39, 174, 96) } else { [System.Drawing.Color]::FromArgb(192, 57, 43) }
            $row.StatusLbl.Font = New-Object System.Drawing.Font('Consolas', 10, [System.Drawing.FontStyle]::Bold)
        }
        $script:DashFooter.Text = "上次刷新: $(Get-Date -Format 'HH:mm:ss')  |  自动刷新: 3秒"
    }
}

# ==================== Show Balloon ====================
function Show-Balloon {
    param([string]$Text, [string]$Title = 'AS_POS', $type = 'Info')
    $tray.BalloonTipTitle   = $Title
    $tray.BalloonTipText    = $Text
    $tray.BalloonTipIcon    = $type
    $tray.ShowBalloonTip(2000)
}

# ==================== Dashboard ====================
function Show-Dashboard {
    if ($script:DashForm -and -not $script:DashForm.IsDisposed) {
        $script:DashForm.Activate()
        return
    }

    $dash = New-Object System.Windows.Forms.Form
    $dash.Text = 'BKsoftware 服务控制台'
    $dash.Width = 480; $dash.Height = 400
    $dash.StartPosition = 'CenterScreen'
    $dash.FormBorderStyle = 'Sizable'
    $dash.MinimizeBox = $false
    $dash.MaximizeBox = $true
    $dash.BackColor = [System.Drawing.Color]::FromArgb(250, 250, 250)
    $dash.TopMost = $false

    $mainPanel = New-Object System.Windows.Forms.Panel
    $mainPanel.Dock = 'Fill'
    $mainPanel.Padding = 15

    # --- Title ---
    $titleLbl = New-Object System.Windows.Forms.Label
    $titleLbl.Text = 'BKsoftware 服务控制系统'
    $titleLbl.Font = New-Object System.Drawing.Font('Microsoft YaHei UI', 14, [System.Drawing.FontStyle]::Bold)
    $titleLbl.ForeColor = [System.Drawing.Color]::FromArgb(44, 62, 80)
    $titleLbl.AutoSize = $true
    $titleLbl.Location = '15, 10'
    $mainPanel.Controls.Add($titleLbl)

    # --- Separator ---
    $sep = New-Object System.Windows.Forms.Label
    $sep.BorderStyle = 'Fixed3D'
    $sep.Location = '15, 42'
    $sep.Size = '435, 2'
    $mainPanel.Controls.Add($sep)

    # --- Service rows ---
    $script:DashRows = @()
    $y = 55
    for ($i = 0; $i -lt $script:Services.Count; $i++) {
        $svc = $script:Services[$i]
        $up  = $script:StatusCache[$svc.Name]

        $rowPanel = New-Object System.Windows.Forms.Panel
        $rowPanel.Location = "15, $y"
        $rowPanel.Size = '435, 48'
        $rowPanel.BackColor = [System.Drawing.Color]::White
        $rowPanel.BorderStyle = 'None'

        # Service name
        $nameLbl = New-Object System.Windows.Forms.Label
        $nameLbl.Text = $svc.Label
        $nameLbl.Font = New-Object System.Drawing.Font('Microsoft YaHei UI', 11, [System.Drawing.FontStyle]::Bold)
        $nameLbl.ForeColor = [System.Drawing.Color]::FromArgb(44, 62, 80)
        $nameLbl.Location = '10, 5'
        $nameLbl.AutoSize = $true

        # Port
        $portLbl = New-Object System.Windows.Forms.Label
        $portLbl.Text = "端口: $($svc.Port)"
        $portLbl.Font = New-Object System.Drawing.Font('Microsoft YaHei UI', 9)
        $portLbl.ForeColor = [System.Drawing.Color]::Gray
        $portLbl.Location = '10, 27'
        $portLbl.AutoSize = $true

        # Status
        $statusLbl = New-Object System.Windows.Forms.Label
        $statusLbl.Text = Get-StatusIcon $up
        $statusLbl.Font = New-Object System.Drawing.Font('Consolas', 10, [System.Drawing.FontStyle]::Bold)
        $statusLbl.ForeColor = if ($up) { [System.Drawing.Color]::FromArgb(39, 174, 96) } else { [System.Drawing.Color]::FromArgb(192, 57, 43) }
        $statusLbl.Location = '200, 12'
        $statusLbl.Size = '60, 24'

        # Toggle button
        $btnText = if ($up) { '停止' } else { '启动' }
        $btnColor = if ($up) { [System.Drawing.Color]::FromArgb(231, 76, 60) } else { [System.Drawing.Color]::FromArgb(39, 174, 96) }
        $toggleBtn = New-Object System.Windows.Forms.Button
        $toggleBtn.Text = $btnText
        $toggleBtn.Size = '72, 30'
        $toggleBtn.Location = '280, 9'
        $toggleBtn.FlatStyle = 'Flat'
        $toggleBtn.BackColor = $btnColor
        $toggleBtn.ForeColor = [System.Drawing.Color]::White
        $toggleBtn.Font = New-Object System.Drawing.Font('Microsoft YaHei UI', 9, [System.Drawing.FontStyle]::Bold)
        $toggleBtn.Cursor = [System.Windows.Forms.Cursors]::Hand
        $svcName = $svc.Name  # capture for closure
        $toggleBtn.Add_Click({
            $s = $script:Services | Where-Object { $_.Name -eq $svcName }
            $up = Test-Port $s.Port
            if ($up) {
                Stop-Service $s
                Show-Balloon "$($s.Label) 已停止 (:$($s.Port))"
            } else {
                Start-Service $s
                Show-Balloon "$($s.Label) 已启动 (:$($s.Port))"
            }
            Update-TrayIcon
        })

        $rowPanel.Controls.AddRange(@($nameLbl, $portLbl, $statusLbl, $toggleBtn))
        $mainPanel.Controls.Add($rowPanel)
        $script:DashRows += @{ StatusLbl = $statusLbl; RowPanel = $rowPanel }

        $y += 55
    }

    # --- Footer ---
    $script:DashFooter = New-Object System.Windows.Forms.Label
    $script:DashFooter.Text = "上次刷新: $(Get-Date -Format 'HH:mm:ss')  |  自动刷新: 3秒"
    $script:DashFooter.Font = New-Object System.Drawing.Font('Microsoft YaHei UI', 8)
    $script:DashFooter.ForeColor = [System.Drawing.Color]::Gray
    $script:DashFooter.Location = "15, $y"
    $script:DashFooter.AutoSize = $true
    $mainPanel.Controls.Add($script:DashFooter)

    # --- Bottom buttons ---
    $btnY = $y + 30

    $startAllBtn = New-Object System.Windows.Forms.Button
    $startAllBtn.Text = '全部启动'
    $startAllBtn.Size = '100, 32'
    $startAllBtn.Location = "15, $btnY"
    $startAllBtn.FlatStyle = 'Flat'
    $startAllBtn.BackColor = [System.Drawing.Color]::FromArgb(39, 174, 96)
    $startAllBtn.ForeColor = [System.Drawing.Color]::White
    $startAllBtn.Font = New-Object System.Drawing.Font('Microsoft YaHei UI', 9, [System.Drawing.FontStyle]::Bold)
    $startAllBtn.Cursor = [System.Windows.Forms.Cursors]::Hand
    $startAllBtn.Add_Click({
        foreach ($svc in $script:Services) {
            if (-not (Test-Port $svc.Port)) { Start-Service $svc }
        }
        Update-TrayIcon
        Show-Balloon '所有服务启动指令已发送' '全部启动'
    })

    $stopAllBtn = New-Object System.Windows.Forms.Button
    $stopAllBtn.Text = '全部停止'
    $stopAllBtn.Size = '100, 32'
    $stopAllBtn.Location = "125, $btnY"
    $stopAllBtn.FlatStyle = 'Flat'
    $stopAllBtn.BackColor = [System.Drawing.Color]::FromArgb(231, 76, 60)
    $stopAllBtn.ForeColor = [System.Drawing.Color]::White
    $stopAllBtn.Font = New-Object System.Drawing.Font('Microsoft YaHei UI', 9, [System.Drawing.FontStyle]::Bold)
    $stopAllBtn.Cursor = [System.Windows.Forms.Cursors]::Hand
    $stopAllBtn.Add_Click({
        $result = [System.Windows.Forms.MessageBox]::Show(
            '确认停止所有服务？', 'BKsoftware',
            [System.Windows.Forms.MessageBoxButtons]::YesNo,
            [System.Windows.Forms.MessageBoxIcon]::Warning)
        if ($result -eq 'Yes') {
            foreach ($svc in $script:Services) { Stop-Service $svc }
            Update-TrayIcon
            Show-Balloon '所有服务已停止' '全部停止'
        }
    })

    $browserBtn = New-Object System.Windows.Forms.Button
    $browserBtn.Text = '打开浏览器'
    $browserBtn.Size = '100, 32'
    $browserBtn.Location = "235, $btnY"
    $browserBtn.FlatStyle = 'Flat'
    $browserBtn.BackColor = [System.Drawing.Color]::FromArgb(52, 152, 219)
    $browserBtn.ForeColor = [System.Drawing.Color]::White
    $browserBtn.Font = New-Object System.Drawing.Font('Microsoft YaHei UI', 9, [System.Drawing.FontStyle]::Bold)
    $browserBtn.Cursor = [System.Windows.Forms.Cursors]::Hand
    $browserBtn.Add_Click({
        $fe = $script:Services | Where-Object { $_.Name -eq 'Frontend' }
        if (Test-Port $fe.Port) {
            Start-Process "http://localhost:$($fe.Port)"
        } else {
            Show-Balloon '前端服务未运行' '提示' 'Warning'
        }
    })

    $refreshBtn = New-Object System.Windows.Forms.Button
    $refreshBtn.Text = '刷新'
    $refreshBtn.Size = '80, 32'
    $refreshBtn.Location = "345, $btnY"
    $refreshBtn.FlatStyle = 'Flat'
    $refreshBtn.BackColor = [System.Drawing.Color]::FromArgb(149, 165, 166)
    $refreshBtn.ForeColor = [System.Drawing.Color]::White
    $refreshBtn.Font = New-Object System.Drawing.Font('Microsoft YaHei UI', 9, [System.Drawing.FontStyle]::Bold)
    $refreshBtn.Cursor = [System.Windows.Forms.Cursors]::Hand
    $refreshBtn.Add_Click({ Update-TrayIcon })

    $mainPanel.Controls.AddRange(@($startAllBtn, $stopAllBtn, $browserBtn, $refreshBtn))

    $dash.Controls.Add($mainPanel)

    $dash.Add_FormClosing({
        $script:DashRows = $null
        $script:DashFooter = $null
    })

    $script:DashForm = $dash
    Update-TrayIcon
    $dash.Show()
}

# ==================== Service Control ====================
function Start-Service {
    param($svc)
    $startCmd = "title $($svc.WinTitle) && cd /d `"$($svc.Dir)`" && $($svc.Cmd)"
    Start-Process cmd -ArgumentList "/k", $startCmd -WindowStyle Minimized
}

function Stop-Service {
    param($svc)
    $lines = netstat -ano 2>$null | Select-String ":$($svc.Port)\s" | Select-String "LISTENING"
    foreach ($line in $lines) {
        if ($line -match '\s(\d+)\s*$') {
            taskkill /PID $Matches[1] /F /T 2>$null | Out-Null
        }
    }
}

# ==================== Context Menu ====================
$ctx = New-Object System.Windows.Forms.ContextMenuStrip

# -- Header --
$hdr = New-Object System.Windows.Forms.ToolStripLabel
$hdr.Text = '  BKsoftware 服务控制系统'
$hdr.Font = New-Object System.Drawing.Font('Microsoft YaHei UI', 10, [System.Drawing.FontStyle]::Bold)
$hdr.ForeColor = [System.Drawing.Color]::FromArgb(44, 62, 80)
$ctx.Items.Add($hdr) | Out-Null
$ctx.Items.Add((New-Object System.Windows.Forms.ToolStripSeparator)) | Out-Null

# -- Per-service items --
for ($i = 0; $i -lt $script:Services.Count; $i++) {
    $svc = $script:Services[$i]
    $item = New-Object System.Windows.Forms.ToolStripMenuItem
    $up = $script:StatusCache[$svc.Name]
    $mark = if ($up) { '[运行]' } else { '[停止]' }
    $item.Text = "$mark  $($svc.Label)  :$($svc.Port)"
    $item.Font = New-Object System.Drawing.Font('Consolas', 9.5)
    $svcIdx = $i
    $item.Add_Click({
        $s = $script:Services[$svcIdx]
        $up = Test-Port $s.Port
        if ($up) {
            Stop-Service $s
            Show-Balloon "$($s.Label) 已停止 (:$($s.Port))"
        } else {
            Start-Service $s
            Show-Balloon "$($s.Label) 已启动 (:$($s.Port))"
        }
        Update-TrayIcon
    })
    $ctx.Items.Add($item) | Out-Null
}

$ctx.Items.Add((New-Object System.Windows.Forms.ToolStripSeparator)) | Out-Null

# -- Dashboard --
$dashItem = New-Object System.Windows.Forms.ToolStripMenuItem
$dashItem.Text = '  [控制台]'
$dashItem.Font = New-Object System.Drawing.Font('Microsoft YaHei UI', 9.5, [System.Drawing.FontStyle]::Bold)
$dashItem.Add_Click({ Show-Dashboard })
$ctx.Items.Add($dashItem) | Out-Null

$ctx.Items.Add((New-Object System.Windows.Forms.ToolStripSeparator)) | Out-Null

# -- Start All --
$saItem = New-Object System.Windows.Forms.ToolStripMenuItem
$saItem.Text = '  >> 全部启动'
$saItem.ForeColor = [System.Drawing.Color]::FromArgb(39, 174, 96)
$saItem.Font = New-Object System.Drawing.Font('Microsoft YaHei UI', 9.5, [System.Drawing.FontStyle]::Bold)
$saItem.Add_Click({
    foreach ($svc in $script:Services) {
        if (-not (Test-Port $svc.Port)) { Start-Service $svc }
    }
    Update-TrayIcon
    Show-Balloon '所有服务启动指令已发送' '全部启动'
})
$ctx.Items.Add($saItem) | Out-Null

# -- Stop All --
$spItem = New-Object System.Windows.Forms.ToolStripMenuItem
$spItem.Text = '  << 全部停止'
$spItem.ForeColor = [System.Drawing.Color]::FromArgb(231, 76, 60)
$spItem.Font = New-Object System.Drawing.Font('Microsoft YaHei UI', 9.5, [System.Drawing.FontStyle]::Bold)
$spItem.Add_Click({
    $result = [System.Windows.Forms.MessageBox]::Show(
        '确认停止所有服务？', 'BKsoftware',
        [System.Windows.Forms.MessageBoxButtons]::YesNo,
        [System.Windows.Forms.MessageBoxIcon]::Warning)
    if ($result -eq 'Yes') {
        foreach ($svc in $script:Services) { Stop-Service $svc }
        Update-TrayIcon
        Show-Balloon '所有服务已停止' '全部停止'
    }
})
$ctx.Items.Add($spItem) | Out-Null

# -- Browser --
$brItem = New-Object System.Windows.Forms.ToolStripMenuItem
$brItem.Text = '  打开浏览器'
$brItem.Add_Click({
    $fe = $script:Services | Where-Object { $_.Name -eq 'Frontend' }
    if (Test-Port $fe.Port) {
        Start-Process "http://localhost:$($fe.Port)"
    } else {
        Show-Balloon '前端服务未运行' '提示' 'Warning'
    }
})
$ctx.Items.Add($brItem) | Out-Null

$ctx.Items.Add((New-Object System.Windows.Forms.ToolStripSeparator)) | Out-Null

# -- Refresh --
$rfItem = New-Object System.Windows.Forms.ToolStripMenuItem
$rfItem.Text = '  刷新状态'
$rfItem.Add_Click({ Update-TrayIcon })
$ctx.Items.Add($rfItem) | Out-Null

# -- Exit --
$exItem = New-Object System.Windows.Forms.ToolStripMenuItem
$exItem.Text = '  退出'
$exItem.Add_Click({
    $timer.Stop()
    $tray.Visible = $false
    if ($script:DashForm -and -not $script:DashForm.IsDisposed) { $script:DashForm.Close() }
    $form.Close()
})
$ctx.Items.Add($exItem) | Out-Null

$tray.ContextMenuStrip = $ctx

# ==================== Events ====================
$tray.Add_DoubleClick({ Show-Dashboard })

$timer.Add_Tick({ Update-TrayIcon })

$form.Add_Shown({
    $form.Hide()
    Update-TrayIcon
    $timer.Start()
    Show-Balloon '服务监控已在系统托盘运行' 'BKsoftware 已启动'
})

$form.Add_FormClosing({
    $timer.Stop()
    $timer.Dispose()
    $tray.Visible = $false
})

# ==================== Run ====================
Update-TrayIcon
[System.Windows.Forms.Application]::Run($form)
