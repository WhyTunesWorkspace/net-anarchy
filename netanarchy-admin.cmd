@echo off
setlocal
cd /d "%~dp0"

net session >nul 2>&1
if %errorlevel%==0 (
  "%~dp0netanarchy.exe" -config "%~dp0config.json"
  exit /b %errorlevel%
)

powershell -NoProfile -ExecutionPolicy Bypass -Command "Start-Process -FilePath '%~dp0netanarchy.exe' -ArgumentList '-config','%~dp0config.json' -WorkingDirectory '%~dp0' -Verb RunAs"
