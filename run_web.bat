@echo off
setlocal

set "ROOT=%~dp0"
set "BACKEND_DIR=%ROOT%bigo-backend"
set "WEB_DIR=%ROOT%bigo-web"

if not exist "%BACKEND_DIR%\go.mod" (
  echo [ERROR] Backend directory not found: %BACKEND_DIR%
  pause
  exit /b 1
)

if not exist "%WEB_DIR%\package.json" (
  echo [ERROR] Web directory not found: %WEB_DIR%
  pause
  exit /b 1
)

where go >nul 2>nul
if errorlevel 1 (
  echo [ERROR] Go is not installed or not in PATH.
  pause
  exit /b 1
)

where npm >nul 2>nul
if errorlevel 1 (
  echo [ERROR] npm is not installed or not in PATH.
  pause
  exit /b 1
)

echo Stopping previous BIGO dev servers...
taskkill /FI "WINDOWTITLE eq BIGO Backend*" /T /F >nul 2>nul
taskkill /FI "WINDOWTITLE eq BIGO Web*" /T /F >nul 2>nul

echo Starting BIGO backend...
start "BIGO Backend" /D "%BACKEND_DIR%" cmd /k "go run .\cmd\server"

echo Starting BIGO web...
start "BIGO Web" /D "%WEB_DIR%" cmd /k "npm run dev"

echo.
echo Backend and web dev servers are starting in separate windows.
echo Close those windows to stop the services.

endlocal
