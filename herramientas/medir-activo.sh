#!/usr/bin/env bash
# medir-activo.sh [aura|puntero|apagado] [segundos] [args de la app]: reproduce sin
# nadie delante el modo táctil con la L encendida (cotejo-x0vidr). La app completa
# lee el clip en bucle (LAZUL_CLIP), arranca ya activa (LAZUL_PRUEBA_ACTIVO) con la
# calibración del dueño copiada a una carpeta de estado temporal, y nunca toca:
#   aura     el aura sigue a la mano del clip; sin puntero, imán ni toques
#   puntero  además mueve el puntero y pide al imán; sin toques
#   apagado  la misma app con la L apagada (la referencia)
# Al final da la media y el pico de CPU de las muestras de 5 s de la app, ms de
# mano y de Pose, fps, y la CPU de Hyprland y la frecuencia de la iGPU en el mismo
# rato. Sin NVIDIA (LAZUL_GPU=intel) salvo que se pase LAZUL_GPU=nvidia.
# Variables: LAZUL_CLIP (por defecto prototipos/nativo/clips/mano-siempre.mkv),
# LAZUL_PANEL (por defecto ~/.local/state/lazul/panel.json).
set -uo pipefail
cd "$(dirname "$0")/.."
modo=${1:-aura}; seg=${2:-45}
shift $(($# < 2 ? $# : 2))
case $modo in aura | puntero | apagado) ;; *) echo "modo: aura | puntero | apagado"; exit 2 ;; esac
clip=$(realpath "${LAZUL_CLIP:-prototipos/nativo/clips/mano-siempre.mkv}")
panel=${LAZUL_PANEL:-$HOME/.local/state/lazul/panel.json}
[ -f "$clip" ] || { echo "falta el clip $clip (prototipos/nativo/grabar-clip.sh)"; exit 1; }
[ -f "$panel" ] || { echo "falta la calibración $panel (calibra una vez con ./dev app)"; exit 1; }
if pgrep -x lazul >/dev/null; then echo "ya hay una app de Lazul abierta: ciérrala antes de medir"; exit 1; fi

estado=$(mktemp -d /tmp/lazul-medir-XXXX)
cp "$panel" "$estado/panel.json"
mkdir -p .dev/medir-activo
log=.dev/medir-activo/$modo-$(date +%H%M%S).log
gpu=intel; [ "${LAZUL_GPU:-}" = nvidia ] && gpu=nvidia
activo=$modo; [ "$modo" = apagado ] && activo=
H=$(pgrep -x Hyprland | head -1)
igpu=$(ls /sys/class/drm/card*/gt_act_freq_mhz 2>/dev/null | head -1)

# Seguridad: nunca toca (SinToques) y -abrir=false; -mdns=false no se anuncia.
LAZUL_GPU=$gpu LAZUL_CLIP=$clip LAZUL_PRUEBA_ACTIVO=$activo \
	./dev app -estado "$estado" -mdns=false -abrir=false -escucha 127.0.0.1:0 -duracion $((seg + 12))s "$@" >"$log" 2>&1 &
lanzador=$!

# Hyprland e iGPU cada 2 s mientras corre (tras 10 s de arranque).
sleep 10
sis=$estado/sistema.txt
hk() { awk '{print $14+$15}' /proc/$H/stat; }
h0=$(hk)
for _ in $(seq $((seg / 2))); do
	sleep 2
	h1=$(hk)
	echo "$(((h1 - h0) / 2)) $(cat "$igpu" 2>/dev/null || echo 0)" >>"$sis"
	h0=$h1
done
wait $lanzador 2>/dev/null

python3 - "$log" "$sis" "$modo" "$gpu" <<'EOF'
import re, sys
log, sis, modo, gpu = sys.argv[1:5]
pat = re.compile(r"cámara: ([\d.]+) cuadros/s, mano en (\d+) de (\d+) \(([\d.]+) manos\), zona en (\d+); CPU ([\d.]+)% de un núcleo .*?inferencia mano ([\d.]+) ms \+ Pose ([\d.]+) ms")
m = [tuple(map(float, x.groups())) for x in map(pat.search, open(log, errors="replace")) if x]
m = m[2:]  # las dos primeras muestras son el arranque
if not m:
    print(f"FALLA  sin muestras de la app (registro: {log})"); sys.exit(1)
fps, cpu, mano, pose = [x[0] for x in m], [x[5] for x in m], [x[6] for x in m], [x[7] for x in m]
zona = sum(x[4] for x in m) / max(1, sum(x[2] for x in m))
hyp, ig = [], []
for l in open(sis):
    a, b = l.split(); hyp.append(float(a)); ig.append(float(b))
med = lambda xs: sum(xs) / len(xs) if xs else 0
print(f"{modo:8s} gpu={gpu} · {len(m)} muestras de 5 s · CPU media {med(cpu):.0f} % pico {max(cpu):.0f} % · "
      f"mano {med(mano):.1f} ms (máx {max(mano):.1f}) · Pose {med(pose):.1f} ms · {med(fps):.1f} fps · "
      f"mano en panel {zona*100:.0f} % · Hyprland {med(hyp):.0f} % · iGPU {med(ig):.0f} MHz (activa {sum(1 for g in ig if g>0)}/{len(ig)})")
print(f"       registro: {log}")
EOF
rm -rf "$estado"
