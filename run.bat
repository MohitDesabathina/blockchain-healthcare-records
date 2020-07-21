@echo off
cd /d "%~dp0"
".runtime\relay.exe"
exit /b %ERRORLEVEL%
