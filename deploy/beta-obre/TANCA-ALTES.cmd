@echo off
chcp 65001 >nul
title 9xADN - Tanca les altes
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0intern\beta.ps1" -Pas tanca
echo.
pause
