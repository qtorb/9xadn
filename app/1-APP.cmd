@echo off
chcp 65001 >nul
title 9xADN app - 1-APP
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0intern\e21b.ps1" -Pas tot
echo.
pause
