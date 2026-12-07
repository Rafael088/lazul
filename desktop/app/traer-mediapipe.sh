#!/usr/bin/env bash
# Trae libmediapipe (la API en C de MediaPipe Tasks) para el motor nativo de
# Linux (dec-st4s). No se versiona: sale de la rueda oficial de PyPI
# mediapipe 1.3.0 (sha256 fijado aquí), se le quitan los símbolos de depuración
# (131 MB → 100 MB; 26–29 MB comprimida) y queda en desktop/app/lib/.
# La app la carga con dlopen al arrancar: sin ella, vuelve a la webview.
#
#   desktop/app/traer-mediapipe.sh        la trae si falta
#   desktop/app/traer-mediapipe.sh -f     la vuelve a traer
#   LAZUL_MEDIAPIPE_RUEDA=ruta.whl ...    usa una rueda ya bajada (se comprueba igual)
set -euo pipefail
cd "$(dirname "$0")"
VER=1.3.0
case $(uname -m) in
x86_64)
	RUEDA=mediapipe-$VER-py3-none-manylinux_2_28_x86_64.whl
	SHA=ebe8c22a8e682a44659a199b480bf133b8a852c17c851861373c9ed226583ed8
	URL=https://files.pythonhosted.org/packages/83/14/479fcd609575e84261d2eb62058cdd527b7964afa5a7bdfcca18196f9516/$RUEDA
	;;
aarch64)
	RUEDA=mediapipe-$VER-py3-none-manylinux_2_28_aarch64.whl
	SHA=037b611cf53f2b9eedcd39f40936875782e6c83133d29098ae66bcbbac172237
	URL=https://files.pythonhosted.org/packages/5c/1c/de3e52b66cdf8d2b78a37f40e2eb44c6003c79ed0ed822a7412b88421c22/$RUEDA
	;;
*)
	echo "no hay libmediapipe $VER para $(uname -m): la app usará la webview" >&2
	exit 1
	;;
esac
destino=lib/libmediapipe.so
if [ -f "$destino" ] && [ "${1:-}" != -f ]; then exit 0; fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
rueda=${LAZUL_MEDIAPIPE_RUEDA:-}
if [ -z "$rueda" ]; then
	echo "bajando $RUEDA (~45 MB) de PyPI…" >&2
	rueda=$tmp/$RUEDA
	curl -sSfL -o "$rueda" "$URL"
fi
echo "$SHA  $rueda" | sha256sum -c --quiet - || { echo "la rueda no coincide con el sha256 fijado" >&2; exit 1; }
unzip -p "$rueda" mediapipe/tasks/c/libmediapipe.so >"$tmp/libmediapipe.so"
strip --strip-unneeded "$tmp/libmediapipe.so"
mkdir -p lib
mv "$tmp/libmediapipe.so" "$destino"
echo "listo: desktop/app/$destino ($(du -m "$destino" | cut -f1) MB)" >&2
