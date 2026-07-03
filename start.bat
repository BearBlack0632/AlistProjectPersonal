@echo off
chcp 65001 >nul 2>&1
setlocal enabledelayedexpansion

set "ROOT=%~dp0"
set "WEB_DIR=%ROOT%web"
set "SERVER_DIR=%ROOT%server"
set "ALIST_DIR=%ROOT%alist"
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

:: ---- Step 1: Stop existing services ----
echo [1/6] Checking for running services...

:: Kill process on frontend port
for /f "tokens=5" %%a in ('netstat -aon 2^>nul ^| findstr ":%FRONTEND_PORT%" ^| findstr "LISTENING"') do (
    echo   Stopping frontend process on port %FRONTEND_PORT% (PID: %%a^)
    taskkill /F /PID %%a >nul 2>&1
)

:: Kill process on backend port
for /f "tokens=5" %%a in ('netstat -aon 2^>nul ^| findstr ":%BACKEND_PORT%" ^| findstr "LISTENING"') do (
    echo   Stopping backend process on port %BACKEND_PORT% (PID: %%a^)
    taskkill /F /PID %%a >nul 2>&1
)

:: Also kill any previous node dev server processes
for /f "tokens=5" %%a in ('netstat -aon 2^>nul ^| findstr ":5173" ^| findstr "LISTENING"') do (
    echo   Stopping old dev server on port 5173 (PID: %%a^)
    taskkill /F /PID %%a >nul 2>&1
)

echo   Done.
echo.

:: ---- Step 2: Start Alist if not running ----
echo [2/6] Checking Alist service...
set "ALIST_RUNNING=0"
for /f "tokens=5" %%a in ('netstat -aon 2^>nul ^| findstr ":%ALIST_PORT%" ^| findstr "LISTENING"') do (
    set "ALIST_RUNNING=1"
)
if "%ALIST_RUNNING%"=="1" (
    echo   Alist is already running on port %ALIST_PORT%.
) else (
    if exist "%ALIST_DIR%\alist.exe" (
        echo   Starting Alist on port %ALIST_PORT%...
        start "Alist-Server" /B "%ALIST_DIR%\alist.exe" server
        timeout /t 3 /nobreak >nul
        echo   Alist started.
        echo   Alist admin: http://localhost:%ALIST_PORT%
    ) else (
        echo   [WARN] Alist not found at %ALIST_DIR%\alist.exe
        echo   [INFO] Storage management features will be unavailable.
    )
)
echo.

:: ---- Step 3: Install dependencies if needed ----
echo [3/6] Checking dependencies...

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
echo   Dependencies OK.
echo.

:: ---- Step 4: Build frontend ----
echo [4/6] Building frontend...
cd /d "%WEB_DIR%"
call npx vue-tsc --noEmit
if errorlevel 1 (
    echo   [WARN] TypeScript check found issues, continuing build...
)
call npx vite build
if errorlevel 1 (
    echo   [ERROR] Frontend build failed!
    pause
    exit /b 1
)
echo   Frontend build successful.
echo.

:: ---- Step 5: Start services ----
echo [5/6] Starting services...

:: Ensure data directory exists for CSV storage
if not exist "%SERVER_DIR%\data" (
    mkdir "%SERVER_DIR%\data"
    echo   Created data directory: %SERVER_DIR%\data
)

:: Start backend if Go is available
where go >nul 2>&1
if %errorlevel%==0 (
    echo   Building Go backend...
    cd /d "%SERVER_DIR%"
    go build -o gateway.exe .
    if errorlevel 1 (
        echo   [ERROR] Go build failed!
        pause
        exit /b 1
    )
    echo   Starting Go backend on port %BACKEND_PORT%...
    echo   Data stored in: %SERVER_DIR%\data\
    echo   Admin account:  admin / admin123
    start "AlistGateway-Server" /B "%SERVER_DIR%\gateway.exe"
    echo   Backend started.
) else (
    echo   [WARN] Go not found, skipping backend.
    echo   [INFO] Please install Go or add it to system PATH.
)

:: Start frontend dev server
echo   Starting frontend dev server on port %FRONTEND_PORT%...
cd /d "%WEB_DIR%"
start "AlistGateway-Web" /B cmd /c "npx vite --host"

:: Wait for dev server to be ready
echo   Waiting for dev server...
timeout /t 3 /nobreak >nul

echo   Services started.
echo.

:: ---- Step 6: Open browser ----
echo [6/6] Opening browser...
start "" "http://localhost:%FRONTEND_PORT%"
echo.

echo ========================================
echo   Alist Gateway is running!
echo   Alist:    http://localhost:%ALIST_PORT%
echo   Frontend: http://localhost:%FRONTEND_PORT%
if %errorlevel%==0 (
    echo   Backend:  http://localhost:%BACKEND_PORT%
)
echo.
echo   Press any key to stop all services...
echo ========================================
pause >nul

:: Cleanup on exit
echo.
echo Stopping services...
for /f "tokens=5" %%a in ('netstat -aon 2^>nul ^| findstr ":%FRONTEND_PORT%" ^| findstr "LISTENING"') do (
    taskkill /F /PID %%a >nul 2>&1
)
for /f "tokens=5" %%a in ('netstat -aon 2^>nul ^| findstr ":%BACKEND_PORT%" ^| findstr "LISTENING"') do (
    taskkill /F /PID %%a >nul 2>&1
)
echo All services stopped.
pause
