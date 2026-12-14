#!/usr/bin/env bash
# Mide todas las variantes nativas sobre el MISMO clip (reproducible) y deja una tabla.
# Uso: ./medir-clip.sh clips/mano.mkv [segundos]
set -uo pipefail
cd "$(dirname "$0")"
clip=$1 seg=${2:-45}
mkdir -p resultados
n=$(basename "$clip" .mkv)
corre() { # nombre comando...
	local nombre=$1; shift
	sleep 2
	"$@" >"resultados/$n-$nombre.json.tmp" 2>/dev/null && grep '^{' "resultados/$n-$nombre.json.tmp" | tail -1 >"resultados/$n-$nombre.json"
	rm -f "resultados/$n-$nombre.json.tmp"
	python3 -I -c "import json,sys;d=json.load(open(sys.argv[1]));m=d['mano_ms'];print(f\"{sys.argv[2]:<22} {d['cpu_pct_nucleo']:>6} %  {d['fps']:>5} fps  mano {m['media']:.1f} ms (p95 {m['p95']:.1f})  con mano {d['cuadros_con_mano']}/{d['cuadros']}\")" "resultados/$n-$nombre.json" "$nombre" 2>/dev/null || echo "$nombre: falló"
}
corre go-defecto     go/medir -archivo "$clip" -segundos "$seg"
corre go-xnnpack     go/medir -archivo "$clip" -segundos "$seg" -xnnpack
corre go-dos-manos   go/medir -archivo "$clip" -segundos "$seg" -manos 2
corre py-mano        .venv/bin/python medir.py --archivo "$clip" --segundos "$seg" --pose-cada 0
corre py-mano+pose3  .venv/bin/python medir.py --archivo "$clip" --segundos "$seg" --pose-cada 3
