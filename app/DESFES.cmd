@echo off
chcp 65001 >nul
title 9xADN app - DESFES
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0intern\e21b.ps1" -Pas desfes
echo.
pause
