@echo off
chcp 65001 >nul
title 9xADN - Prova la beta 45 minuts
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0intern\beta.ps1" -Pas prova
echo.
pause
