@echo off
setlocal

cd /d "%~dp0"

echo Starting DoS Demo...
echo Vulnerable server: http://localhost:18080
echo Protected server:  http://localhost:18081
echo Dashboard:         http://localhost:18090
go run .\cmd\server\main.go
