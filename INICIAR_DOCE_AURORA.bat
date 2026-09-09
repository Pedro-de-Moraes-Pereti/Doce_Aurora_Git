@echo off
chcp 65001 >nul
title Doce Aurora - Confeitaria Online
cd /d "%~dp0"
echo ==============================================
echo        DOCE AURORA - CONFEITARIA ONLINE
echo ==============================================
echo.
where go >nul 2>nul
if errorlevel 1 (
  echo ERRO: Go nao foi encontrado neste computador.
  echo Instale o Go em https://go.dev/dl/ e execute novamente.
  echo.
  pause
  exit /b 1
)
if not exist .env (
  copy .env.example .env >nul
)
echo Preparando dependencias (somente na primeira execucao)...
set CGO_ENABLED=0
go mod tidy
if errorlevel 1 (
  echo.
  echo ERRO ao baixar/preparar dependencias.
  echo Verifique sua conexao com a internet e tente novamente.
  pause
  exit /b 1
)
echo.
echo Iniciando a aplicacao em http://localhost:8080 ...
echo.
start "" http://localhost:8080
go run .
if errorlevel 1 (
  echo.
  echo A aplicacao foi encerrada com erro.
  pause
)
