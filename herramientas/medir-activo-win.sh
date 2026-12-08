#!/usr/bin/env bash
# medir-activo-win.sh [aura|apagado] [segundos] [args de la app]: lo mismo que
# medir-activo.sh en el PC Windows (`ssh win`), para el segundo plano
# (cotejo-a7jcjk). La app de Windows corre MediaPipe en WebView2; con
# LAZUL_CLIP la página reproduce el clip en bucle (WebM, VP8) en vez de abrir la
# cámara, arranca ya activa (LAZUL_PRUEBA_ACTIVO=aura: el aura sigue a la mano,
# sin puntero ni toques) con la calibración de Windows copiada a una carpeta
# temporal, y nunca toca. Corre en el escritorio de la sesión abierta
# (win-escritorio.ps1). Ejemplos:
#   herramientas/medir-activo-win.sh aura 45                  # indicador a la vista
#   herramientas/medir-activo-win.sh aura 45 -segundo-plano   # ventana escondida
#   LAZUL_FRENADO=1 herramientas/medir-activo-win.sh aura 45 -segundo-plano
#                                       # escondida y con el frenado de WebView2
# Necesita .dev/app/lazul.exe (./dev app compilar) y el clip en WebM:
#   ffmpeg -i prototipos/nativo/clips/mano-siempre.mkv -an -c:v libvpx -b:v 3M mano-siempre.webm
# Variables: LAZUL_CLIP_WEBM (por defecto /tmp/lazul-clip/mano-siempre.webm).
set -uo pipefail
cd "$(dirname "$0")/.."
modo=${1:-aura}; seg=${2:-45}
shift $(($# < 2 ? $# : 2))
case $modo in aura | apagado) ;; *) echo "modo: aura | apagado (el puntero no se prueba en Windows: movería el del dueño)"; exit 2 ;; esac
clip=${LAZUL_CLIP_WEBM:-/tmp/lazul-clip/mano-siempre.webm}
[ -f "$clip" ] || { echo "falta el clip $clip (ver la cabecera)"; exit 1; }
[ -f .dev/app/lazul.exe ] || { echo "falta .dev/app/lazul.exe (./dev app compilar)"; exit 1; }
SSH="ssh -o LogLevel=ERROR win"
D='$HOME\Lazul\medir'
if $SSH "if (Get-Process lazul -ErrorAction SilentlyContinue) { exit 1 }; exit 0"; then :; else
	echo "ya hay una app de Lazul abierta en Windows: ciérrala antes de medir"; exit 1
fi
$SSH "New-Item -Force -ItemType Directory \"$D\" | Out-Null; Remove-Item -Recurse -Force \"$D\\estado\" -ErrorAction SilentlyContinue; New-Item -Force -ItemType Directory \"$D\\estado\" | Out-Null; Copy-Item \$env:LOCALAPPDATA\\lazul\\panel.json \"$D\\estado\\panel.json\"; exit 0" || exit 1
$SSH "if (Test-Path \"$D\\clip.webm\") { (Get-Item \"$D\\clip.webm\").Length } else { 0 }" | tr -d '\r' | grep -qx "$(stat -c %s "$clip")" ||
	scp -q -o LogLevel=ERROR "$clip" "win:Lazul/medir/clip.webm" || exit 1
scp -q -o LogLevel=ERROR .dev/app/lazul.exe herramientas/win-escritorio.ps1 win:Lazul/medir/ || exit 1

activo=$modo; [ "$modo" = apagado ] && activo=
entorno="LAZUL_CLIP=clip.webm"
[ -n "$activo" ] && entorno="$entorno;LAZUL_PRUEBA_ACTIVO=$activo"
for v in LAZUL_FRENADO LAZUL_ECOQOS LAZUL_SEGUNDO_PLANO_WIN; do [ -n "${!v:-}" ] && entorno="$entorno;$v=${!v}"; done
mkdir -p .dev/medir-activo
log=.dev/medir-activo/win-$modo-$(date +%H%M%S).log
# Seguridad: nunca toca (SinToques), -abrir=false, sin mDNS y escucha solo en 127.0.0.1.
$SSH "& \"$D\\win-escritorio.ps1\" -exe \"$D\\lazul.exe\" -argumentos '-estado estado -mdns=false -abrir=false -escucha 127.0.0.1:0 -duracion $((seg + 12))s -titulo \"Lazul prueba-agente\" -salida salida.txt $*' -entorno '$entorno' -segundos $((seg + 60))" >/dev/null 2>&1
$SSH "[Console]::OutputEncoding=[Text.Encoding]::UTF8; Get-Content -Encoding UTF8 \"$D\\salida.txt\"" | tr -d '\r' >"$log"
$SSH "Remove-Item -Recurse -Force \"$D\\estado\", \"$D\\salida.txt\", \"$D\\escritorio-salida.txt\", \"$D\\escritorio-codigo.txt\", \"$D\\escritorio.cmd\" -ErrorAction SilentlyContinue" >/dev/null 2>&1

python3 - "$log" "$modo" "$*" <<'EOF'
import re, sys
log, modo, args = sys.argv[1:4]
pat = re.compile(r"cámara: ([\d.]+) cuadros/s, mano en (\d+) de (\d+) \(([\d.]+) manos\), zona en (\d+); CPU ([\d.]+)% de un núcleo .*?inferencia mano ([\d.]+) ms \+ Pose ([\d.]+) ms")
m = [tuple(map(float, x.groups())) for x in map(pat.search, open(log, errors="replace")) if x]
m = m[2:]  # las dos primeras muestras son el arranque
if not m:
    print(f"FALLA  sin muestras de la app (registro: {log})"); sys.exit(1)
fps, cpu, mano, pose = [x[0] for x in m], [x[5] for x in m], [x[6] for x in m], [x[7] for x in m]
zona = sum(x[4] for x in m) / max(1, sum(x[2] for x in m))
med = lambda xs: sum(xs) / len(xs)
print(f"win {modo:8s} {args or '(indicador a la vista)'} · {len(m)} muestras de 5 s · CPU media {med(cpu):.0f} % pico {max(cpu):.0f} % · "
      f"mano {med(mano):.1f} ms · Pose {med(pose):.1f} ms · {med(fps):.1f} fps (mín {min(fps):.1f}) · mano en panel {zona*100:.0f} %")
print(f"       registro: {log}")
EOF
