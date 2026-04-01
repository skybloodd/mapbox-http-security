@echo off
setlocal

cd /d "%~dp0"

echo Starting Brute Force Demo on http://localhost:8080
go run cmd\server\main.go

if errorlevel 1 (
    echo.
    echo Server exited with an error.
    pause
)
