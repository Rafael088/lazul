#!/usr/bin/env bash
# probar-arranque-win.sh [segundos]: comprueba el arranque de Windows
# (cotejo-a7jcjk) por `ssh win` sin cerrar la sesión de nadie ni abrir la
# cámara. `lazul.exe -arranque on` escribe el valor Lazul de
# HKCU\...\CurrentVersion\Run; se lee, se lanza esa misma línea en el
# escritorio de la sesión abierta (win-escritorio.ps1) como haría Windows al
# entrar, con el clip en vez de la cámara (LAZUL_CLIP) y una carpeta de estado
# aparte; se piden los ajustes, se esconden y se cierra por el socket de
# control, y `-arranque off` lo quita todo. Lo que NO prueba: que Windows lance
# el valor al iniciar sesión (eso es del sistema; necesita cerrar la sesión).
set -uo pipefail
cd "$(dirname "$0")/.."
seg=${1:-30}
clip=${LAZUL_CLIP_WEBM:-/tmp/lazul-clip/mano-siempre.webm}
[ -f .dev/app/lazul.exe ] && [ -f "$clip" ] || { echo "falta .dev/app/lazul.exe o el clip $clip"; exit 1; }
SSH="ssh -o LogLevel=ERROR win"
D='$HOME\Lazul\arranque'
$SSH "if (Get-Process lazul -ErrorAction SilentlyContinue) { exit 1 }; if (Get-ItemProperty HKCU:\\Software\\Microsoft\\Windows\\CurrentVersion\\Run -Name Lazul -ErrorAction SilentlyContinue) { exit 2 }; exit 0"
case $? in 0) ;; 1) echo "ya hay una app de Lazul abierta en Windows"; exit 1 ;; *) echo "el arranque ya estaba encendido en Windows: no lo toco"; exit 1 ;; esac
$SSH "New-Item -Force -ItemType Directory \"$D\\estado\" | Out-Null; Copy-Item \$env:LOCALAPPDATA\\lazul\\panel.json \"$D\\estado\\panel.json\"; exit 0" || exit 1
scp -q -o LogLevel=ERROR .dev/app/lazul.exe herramientas/win-escritorio.ps1 win:Lazul/arranque/ || exit 1
scp -q -o LogLevel=ERROR "$clip" win:Lazul/arranque/clip.webm || exit 1
r=0
leer() { $SSH "[Console]::OutputEncoding=[Text.Encoding]::UTF8; Get-Content -Encoding UTF8 \"$D\\$1\" -ErrorAction SilentlyContinue" | tr -d '\r'; }

echo "== lazul.exe -arranque on"
$SSH "Set-Location \"$D\"; .\\lazul.exe -arranque on -salida orden.txt | Out-Null; exit 0"
leer orden.txt
valor=$($SSH "(Get-ItemProperty HKCU:\\Software\\Microsoft\\Windows\\CurrentVersion\\Run -Name Lazul).Lazul" | tr -d '\r')
echo "Run\\Lazul = $valor"
exe=$($SSH "Join-Path \"$D\" lazul.exe" | tr -d '\r')
[ "$valor" = "\"$exe\" -segundo-plano" ] || { echo "FALLA el valor no es el esperado (\"$exe\" -segundo-plano)"; r=1; }

echo "== la misma línea en el escritorio de la sesión (como al entrar), con el clip"
$SSH "& \"$D\\win-escritorio.ps1\" -exe \"$exe\" -argumentos '-segundo-plano -estado estado -mdns=false -abrir=false -escucha 127.0.0.1:0 -duracion ${seg}s -salida salida.txt' -entorno 'LAZUL_CLIP=clip.webm;LAZUL_PRUEBA_ACTIVO=aura' -segundos $((seg + 40))" >/dev/null 2>&1 &
lanzador=$!
sleep $((seg / 2))
echo "== lazul.exe -ajustes y -esconder por el socket de control"
$SSH "Set-Location \"$D\"; .\\lazul.exe -estado estado -ajustes -salida c1.txt | Out-Null; Start-Sleep 2; .\\lazul.exe -estado estado -esconder -salida c2.txt | Out-Null; exit 0"
leer c1.txt; leer c2.txt
wait $lanzador
leer salida.txt >.dev/arranque-win.log
grep -a -E "segundo plano|cámara:|ventana |control:|ajustes abiertos|vista de cámara|fin ·" .dev/arranque-win.log | sed 's/^/  /' | tail -14
grep -aq "cámara:" .dev/arranque-win.log || { echo "FALLA sin cuadros"; r=1; }
grep -aq "ajustes abiertos" .dev/arranque-win.log || { echo "FALLA no abrió los ajustes"; r=1; }

echo "== lazul.exe -arranque off"
$SSH "Set-Location \"$D\"; .\\lazul.exe -arranque off -salida orden.txt | Out-Null; exit 0"
leer orden.txt
if $SSH "if (Get-ItemProperty HKCU:\\Software\\Microsoft\\Windows\\CurrentVersion\\Run -Name Lazul -ErrorAction SilentlyContinue) { exit 1 }; exit 0"; then
	echo "Run\\Lazul: ya no está"
else
	echo "FALLA Run\\Lazul sigue"; r=1
fi
$SSH "Get-Process lazul -ErrorAction SilentlyContinue | Stop-Process -Force; Remove-Item -Recurse -Force \"$D\" -ErrorAction SilentlyContinue; exit 0"
exit $r
