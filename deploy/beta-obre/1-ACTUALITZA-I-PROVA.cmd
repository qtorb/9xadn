@echo off
chcp 65001 >nul
title 9xADN - Actualitza la beta i prova-la
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0intern\beta.ps1" -Pas actualitza
echo.
pause
