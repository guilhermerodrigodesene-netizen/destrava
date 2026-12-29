#!/bin/sh
# Gera Destrava.exe no Linux. Uso: ./compilar.sh 1.0.0
# Precisa de Go e do pacote gcc-mingw-w64-x86-64.
set -e
cd "$(dirname "$0")"
v=${1:?informe a versão, por exemplo 1.0.0}
go run ./ferramentas/montar
x86_64-w64-mingw32-windres -I recursos -DVNUM="$(echo "$v" | tr . ,)" "-DVTXT=\\\"$v\\\"" -o recursos_windows_amd64.syso recursos/recursos.rc
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H=windowsgui -X main.Versao=$v -X main.Repositorio=${GITHUB_REPOSITORY:-guilhermerodrigodesene-netizen/destrava}" -o Destrava.exe .
ls -l Destrava.exe
