@echo off
echo ========================================
echo  Trading Dashboard - Quick Setup
echo ========================================
echo.

REM Go to your directory
cd /d "D:\Assignment_House\Assignment_House_Tech\trading-dashboard"

echo [STEP 1] Installing backend dependencies...
cd backend
call go mod download
if %errorlevel% neq 0 (
    echo Error installing Go dependencies
    pause
    exit /b 1
)
cd ..

echo [STEP 2] Installing frontend dependencies...
cd frontend
call npm install
if %errorlevel% neq 0 (
    echo Error installing npm dependencies
    pause
    exit /b 1
)
cd ..

echo.
echo ========================================
echo  Installation Complete!
echo ========================================
echo.
echo To start the application, run:
echo   start-all.bat
echo.
pause