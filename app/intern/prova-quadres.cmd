@echo off
chcp 65001 >nul
title 9xADN app - prova dels quadres
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0e21b.ps1" -Pas quadres
