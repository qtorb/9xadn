@echo off
chcp 65001 >nul
title 9xADN E21a - DESFES
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0intern\e21a.ps1" -Pas desfes
echo.
pause
