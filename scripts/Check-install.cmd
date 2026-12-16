@echo off
setlocal
if not exist "%~dp0snapTrans.exe" (
    echo Extract the entire ZIP before running this check.
    pause
    exit /b 1
)
"%~dp0snapTrans.exe" --check-install
exit /b %errorlevel%
