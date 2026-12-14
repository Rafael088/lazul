#!/usr/bin/env bash
# Graba un clip de la webcam tal como lo recibe la app (MJPEG 640x480 a 30 fps, sin recomprimir).
# Uso: ./grabar-clip.sh clips/mano.mkv 60
set -euo pipefail
salida=${1:-clips/mano.mkv} seg=${2:-60}
mkdir -p "$(dirname "$salida")"
v4l2-ctl -d /dev/video0 -c exposure_dynamic_framerate=0 2>/dev/null || true
ffmpeg -hide_banner -loglevel error -y -f v4l2 -input_format mjpeg -video_size 640x480 -framerate 30 \
  -i /dev/video0 -t "$seg" -c:v copy "$salida"
echo "listo: $salida ($(ffprobe -v error -count_frames -select_streams v -show_entries stream=nb_read_frames -of csv=p=0 "$salida") cuadros)"
