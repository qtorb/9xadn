@echo off
chcp 65001 >nul
title 9xADN E21a - 1-INSTALLA
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0intern\e21a.ps1" -Pas tot
echo.
pause
