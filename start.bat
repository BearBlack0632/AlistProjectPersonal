@echo off
chcp 65001 >nul 2>&1
setlocal enabledelayedexpansion

set "ROOT=%~dp0"
set "WEB_DIR=%ROOT%web"
set "SERVER_DIR=%ROOT%server"
set "ALIST_DIR=%ROOT%alist"
set "MINIAPP_DIR=%ROOT%miniapp"
set "ALIST_PORT=5244"
set "FRONTEND_PORT=3200"
set "BACKEND_PORT=8080"

:: ---- Setup Go environment ----
if exist "C:\Program Files\Go\bin\go.exe" (
    set "PATH=C:\Program Files\Go\bin;%PATH%"
)
if exist "%USERPROFILE%\go\bin" (
    set "PATH=%USERPROFILE%\go\bin;%PATH%"
)
set "GO111MODULE=on"
set "GOPROXY=https://goproxy.cn,direct"
set "CGO_ENABLED=0"

:: ---- Load .env file ----
if exist "%ROOT%.env" (
    for /f "usebackq tokens=1,* delims==" %%a in ("%ROOT%.env") do (
        set "line=%%a"
        if not "!line:~0,1!"=="#" (
            if not "%%b"=="" (
                set "%%a=%%b"
            )
        )
    )
    echo   Loaded environment from .env
)

echo ========================================
echo   Alist Gateway - Build ^& Run Script
echo ========================================
echo.

:: ---- Step 1: Stop ALL existing services on relevant ports ----
echo [1/7] Stopping any running services on ports %BACKEND_PORT%, %ALIST_PORT%...

:: Kill process on backend port
for /f "tokens=5" %%a in ('netstat -aon 2^>nul ^| findstr ":%BACKEND_PORT%" ^| findstr "LISTENING"') do (
    echo   Stopping backend on port %BACKEND_PORT% ^(PID: %%a^)
    taskkill /F /PID %%a >nul 2>&1
)

:: Kill process on Alist port
for /f "tokens=5" %%a in ('netstat -aon 2^>nul ^| findstr ":%ALIST_PORT%" ^| findstr "LISTENING"') do (
    echo   Stopping Alist on port %ALIST_PORT% ^(PID: %%a^)
    taskkill /F /PID %%a >nul 2>&1
)

:: Brief wait for ports to be released
timeout /t 1 /nobreak >nul
echo   All ports cleared.
echo.

:: ---- Step 2: Start Alist ----
echo [2/7] Starting Alist service...
if exist "%ALIST_DIR%\alist.exe" (
    pushd "%ALIST_DIR%"
    start "Alist-Server" /B "%ALIST_DIR%\alist.exe" server
    popd
    echo   Waiting for Alist to be ready...
    set "ALIST_READY=0"
    for /L %%i in (1,1,10) do (
        if "!ALIST_READY!"=="0" (
            timeout /t 1 /nobreak >nul
            for /f "tokens=5" %%a in ('netstat -aon 2^>nul ^| findstr ":%ALIST_PORT%" ^| findstr "LISTENING"') do (
                set "ALIST_READY=1"
            )
        )
    )
    if "!ALIST_READY!"=="1" (
        echo   Alist started on port %ALIST_PORT%.
    ) else (
        echo   [WARN] Alist may not have started correctly.
    )
    echo   Alist admin: http://localhost:%ALIST_PORT%
) else (
    echo   [WARN] Alist not found at %ALIST_DIR%\alist.exe
    echo   [INFO] Storage management features will be unavailable.
)
echo.

:: ---- Step 3: Install dependencies if needed ----
echo [3/7] Checking dependencies...

if not exist "%WEB_DIR%\node_modules" (
    echo   Installing frontend dependencies...
    cd /d "%WEB_DIR%"
    call npm install
    if errorlevel 1 (
        echo   [ERROR] npm install failed!
        pause
        exit /b 1
    )
)

if not exist "%MINIAPP_DIR%\node_modules" (
    echo   Installing miniapp dependencies...
    cd /d "%MINIAPP_DIR%"
    call npm install
    if errorlevel 1 (
        echo   [ERROR] Miniapp npm install failed!
    ) else (
        echo   Miniapp dependencies OK.
    )
)
echo   Dependencies OK.
echo.

:: ---- Step 4: Build frontend ----
echo [4/7] Building frontend...
cd /d "%WEB_DIR%"
if exist "node_modules" (
    echo   Building production frontend...
    call npx vite build
    if errorlevel 1 (
        echo   [ERROR] Frontend build failed!
        pause
        exit /b 1
    )
    echo   Frontend built successfully.
) else (
    echo   [WARN] node_modules not found, skipping frontend build.
    echo   Run 'npm install' in web/ directory first.
)
echo.

:: ---- Step 5: Build miniapp ----
echo [5/7] Building miniapp (WeChat)...
if exist "%MINIAPP_DIR%\node_modules" (
    echo   Starting miniapp watch compiler...
    cd /d "%MINIAPP_DIR%"
    start "Miniapp-Compiler" /B cmd /c call npm run dev:mp-weixin
    echo   Miniapp compiler started - output: dist/dev/mp-weixin
    echo   [INFO] Point WeChat DevTools to: %MINIAPP_DIR%dist\dev\mp-weixin
) else (
    echo   [WARN] Miniapp node_modules not found, skipping.
    echo   Run 'npm install' in miniapp/ directory first.
)
echo.

:: ---- Step 6: Build & Start backend ----
echo [6/7] Building and starting backend...

:: Ensure data directory exists for CSV storage
if not exist "%SERVER_DIR%\data" (
    mkdir "%SERVER_DIR%\data"
    echo   Created data directory: %SERVER_DIR%\data
)

:: Always recompile backend
where go >nul 2>&1
if %errorlevel%==0 (
    echo   Compiling Go backend...
    cd /d "%SERVER_DIR%"
    go build -o gateway.exe .
    if errorlevel 1 (
        echo   [ERROR] Go build failed!
        pause
        exit /b 1
    )
    echo   Build OK. Starting Go backend on port %BACKEND_PORT%...
    echo   Data stored in: %SERVER_DIR%\data\
    echo   Admin account:  admin / admin123
    echo   Frontend: served by Go backend - production build
    echo   Miniapp:  %MINIAPP_DIR%dist\dev\mp-weixin
    start "AlistGateway-Server" /B "%SERVER_DIR%\gateway.exe"
    echo   Backend started.
) else (
    echo   [WARN] Go not found, skipping backend.
    echo   [INFO] Please install Go or add it to system PATH.
)

:: ---- Step 7: Open browser ----
echo [7/7] Opening browser...
start "" "http://localhost:%BACKEND_PORT%"
echo.

echo ========================================
echo   Alist Gateway is running!
echo   Alist:    http://localhost:%ALIST_PORT%
echo   Frontend+Backend: http://localhost:%BACKEND_PORT%
echo.
echo   Cloudflare Tunnel target: port %BACKEND_PORT% (Go backend serves frontend)
echo   Miniapp output: %MINIAPP_DIR%dist\dev\mp-weixin
echo.
echo   Type Y and press Enter to stop all services...
echo ========================================
set /p "CONFIRM="
if /i "!CONFIRM!"=="Y" (
    :: Cleanup on exit
    echo.
    echo Stopping services...
    for /f "tokens=5" %%a in ('netstat -aon 2^>nul ^| findstr ":%BACKEND_PORT%" ^| findstr "LISTENING"') do (
        taskkill /F /PID %%a >nul 2>&1
    )
    for /f "tokens=5" %%a in ('netstat -aon 2^>nul ^| findstr ":%ALIST_PORT%" ^| findstr "LISTENING"') do (
        taskkill /F /PID %%a >nul 2>&1
    )
    echo All services stopped.
) else (
    echo.
    echo Shutdown cancelled. Services are still running.
    echo Close this window to keep them running.
)
pause
