@echo off
chcp 65001 >nul
title 9xADN - Desfes la beta
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0intern\beta.ps1" -Pas desfes
echo.
pause
