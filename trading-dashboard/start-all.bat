@echo off
echo Starting Trading Dashboard...
echo.

start "Backend - Trading Dashboard" cmd /k "cd backend && go run cmd/server/main.go"

timeout /t 3 /nobreak > nul

start "Frontend - Trading Dashboard" cmd /k "cd frontend && npm start"

echo.
echo ========================================
echo  Servers Starting!
echo ========================================
echo.
echo Backend:  http://localhost:8080
echo Frontend: http://localhost:3000
echo.
echo Login: demo / demo123
echo.
echo Close this window to keep servers running
echo Or press Ctrl+C in server windows to stop them
echo.
pause