@echo off
rem make setup without Make on Windows: runs the PowerShell setup script.
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0setup.ps1"
exit /b %ERRORLEVEL%
