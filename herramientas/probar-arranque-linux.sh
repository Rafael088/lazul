#!/usr/bin/env bash
# probar-arranque-linux.sh [segundos]: comprueba el arranque de Linux
# (cotejo-a7jcjk) sin cerrar la sesión ni abrir la cámara. Enciende el arranque
# con la app de verdad (`lazul -arranque on`: escribe y habilita
# ~/.config/systemd/user/lazul.service), le pone encima un drop-in de prueba
# que cambia la cámara por el clip (LAZUL_CLIP, L encendida sin toques), una
# carpeta de estado temporal, sin mDNS y escuchando solo en 127.0.0.1, la
# arranca con systemctl --user start como lo haría la sesión, mira que corra
# sin ventana (hyprctl) con cuadros, abre y esconde los ajustes por el socket
# de control, la para con systemctl --user stop y lo deja todo como estaba
# (`lazul -arranque off`, drop-in borrado, daemon-reload). Si el arranque ya
# estaba encendido antes, no hace nada.
set -uo pipefail
cd "$(dirname "$0")/.."
seg=${1:-25}
exe=$(realpath .dev/app/lazul)
clip=$(realpath "${LAZUL_CLIP:-prototipos/nativo/clips/mano-siempre.mkv}")
panel=${LAZUL_PANEL:-$HOME/.local/state/lazul/panel.json}
unidad=$HOME/.config/systemd/user/lazul.service
dropin=$HOME/.config/systemd/user/lazul.service.d
[ -x "$exe" ] || { echo "falta $exe (./dev app compilar)"; exit 1; }
[ -f "$clip" ] && [ -f "$panel" ] || { echo "falta el clip o la calibración"; exit 1; }
if [ -e "$unidad" ] || [ -e "$dropin" ]; then echo "ya hay una unidad lazul: no la toco"; exit 1; fi
if pgrep -x lazul >/dev/null; then echo "ya hay una app de Lazul abierta: ciérrala antes"; exit 1; fi

estado=$(mktemp -d /tmp/lazul-arranque-XXXX)
cp "$panel" "$estado/panel.json"
r=0
limpiar() {
	systemctl --user stop lazul.service 2>/dev/null
	"$exe" -arranque off
	rm -rf "$dropin"
	systemctl --user daemon-reload
	systemctl --user reset-failed lazul.service 2>/dev/null
	rm -rf "$estado"
}
trap limpiar EXIT

echo "== lazul -arranque on"
"$exe" -arranque on || exit 1
echo "--- $unidad"; cat "$unidad"
systemd-analyze --user verify "$unidad" 2>&1 | grep -v "^$" | sed 's/^/verify: /'
echo "habilitada para graphical-session.target: $(systemctl --user is-enabled lazul.service)"
systemctl --user list-dependencies graphical-session.target --plain | grep -q lazul.service && echo "graphical-session.target la arrastra al entrar"

mkdir -p "$dropin"
cat >"$dropin/prueba.conf" <<EOF
[Service]
Environment=LAZUL_CLIP=$clip LAZUL_PRUEBA_ACTIVO=aura
ExecStart=
ExecStart=$exe -segundo-plano -estado $estado -mdns=false -abrir=false -escucha 127.0.0.1:0 -salida $estado/salida.txt
EOF
systemctl --user daemon-reload
echo "== systemctl --user start lazul.service (como al iniciar sesión)"
systemctl --user start lazul.service
sleep "$seg"
echo "estado: $(systemctl --user is-active lazul.service)"
ventanas=$(hyprctl clients -j | python3 -c "import json,sys; print(sum(1 for c in json.load(sys.stdin) if c['class']=='lazul'))")
echo "ventanas de lazul a la vista: $ventanas"; [ "$ventanas" = 0 ] || r=1
hyprctl layers -j | grep -q '"lazul-aura"' && echo "aura: superficie layer-shell presente" || { echo "aura: no está"; r=1; }
grep -a "cámara:" "$estado/salida.txt" | tail -2
grep -aq "cámara:" "$estado/salida.txt" || { echo "FALLA sin cuadros"; r=1; }

echo "== lazul -ajustes (abre los ajustes de la que corre)"
"$exe" -estado "$estado" -ajustes
sleep 2
hyprctl clients -j | python3 -c "
import json,sys
c=[x for x in json.load(sys.stdin) if x['class']=='lazul']
print('ventana de ajustes:', [(x['size'], x['floating'], x['pinned']) for x in c] or 'NO')
sys.exit(0 if c else 1)" || r=1
echo "== lazul -esconder (como Esconder o Esc en los ajustes)"
"$exe" -estado "$estado" -esconder
sleep 1
ventanas=$(hyprctl clients -j | python3 -c "import json,sys; print(sum(1 for c in json.load(sys.stdin) if c['class']=='lazul'))")
echo "ventanas de lazul a la vista: $ventanas"; [ "$ventanas" = 0 ] || r=1
echo "== systemctl --user stop lazul.service"
systemctl --user stop lazul.service
sleep 1
grep -a -E "control:|ajustes abiertos|señal de cierre|fin ·" "$estado/salida.txt" | sed 's/^/  /'
grep -aq "fin ·" "$estado/salida.txt" && echo "cerró limpio (OnShutdown)" || { echo "no cerró limpio"; r=1; }
exit $r
