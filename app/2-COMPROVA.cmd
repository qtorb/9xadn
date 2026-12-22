@echo off
chcp 65001 >nul
title 9xADN app - 2-COMPROVA
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0intern\e21b.ps1" -Pas comprova
echo.
pause
