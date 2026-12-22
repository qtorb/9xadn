@echo off
chcp 65001 >nul
title 9xADN E21a - CORREU
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0intern\e21a.ps1" -Pas correu
echo.
pause
