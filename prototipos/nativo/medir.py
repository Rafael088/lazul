"""Banco nativo: MediaPipe fuera de WebKit, con la cámara real.

Mide si correr la inferencia en un proceso nativo (sin webview) baja la CPU en Linux
(criterio 5 de dec-uaex). Mismo flujo que la app: ffmpeg lee la webcam en MJPEG 640x480 a 30 fps;
aquí ffmpeg además decodifica a RGB y el cuadro va directo a MediaPipe, sin cruzar a un navegador.

Uso:
  .venv/bin/python medir.py --segundos 60 --delegado CPU --pose-cada 3 --salida resultados/x.json

CPU = (utime + stime) de este proceso y de ffmpeg, en % de un núcleo, igual que el banco web.
"""

import argparse
import json
import os
import subprocess
import sys
import time

import numpy as np
import mediapipe as mp
from mediapipe.tasks import python as mpt
from mediapipe.tasks.python import vision

AQUI = os.path.dirname(os.path.abspath(__file__))
VENDOR = os.path.join(AQUI, "..", "..", "desktop", "app", "frontend", "vendor")
ANCHO, ALTO = 640, 480
TICK = os.sysconf("SC_CLK_TCK")


def cpu_seg(pid):
    with open(f"/proc/{pid}/stat") as f:
        campos = f.read().rsplit(")", 1)[1].split()
    # campos[11] = utime, campos[12] = stime (contados desde el estado, tras el «)»)
    return (int(campos[11]) + int(campos[12])) / TICK


def percentil(xs, p):
    if not xs:
        return None
    xs = sorted(xs)
    return round(xs[min(len(xs) - 1, int(len(xs) * p))], 2)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--segundos", type=float, default=60)
    ap.add_argument("--calentar", type=float, default=5)
    ap.add_argument("--delegado", choices=["CPU", "GPU"], default="CPU")
    ap.add_argument("--manos", type=int, default=1)
    ap.add_argument("--pose-cada", type=int, default=3, help="0 = sin Pose")
    ap.add_argument("--dispositivo", default="/dev/video0")
    ap.add_argument("--archivo", default="", help="clip MJPEG grabado (a 30 fps en bucle) en vez de la cámara")
    ap.add_argument("--salida", default="")
    a = ap.parse_args()

    delegado = mpt.BaseOptions.Delegate.GPU if a.delegado == "GPU" else mpt.BaseOptions.Delegate.CPU
    mano = vision.HandLandmarker.create_from_options(vision.HandLandmarkerOptions(
        base_options=mpt.BaseOptions(model_asset_path=os.path.join(VENDOR, "hand_landmarker.task"), delegate=delegado),
        running_mode=vision.RunningMode.VIDEO, num_hands=a.manos))
    pose = None
    if a.pose_cada:
        pose = vision.PoseLandmarker.create_from_options(vision.PoseLandmarkerOptions(
            base_options=mpt.BaseOptions(model_asset_path=os.path.join(VENDOR, "pose_landmarker_lite.task"), delegate=delegado),
            running_mode=vision.RunningMode.VIDEO))

    subprocess.run(["v4l2-ctl", "-d", a.dispositivo, "-c", "exposure_dynamic_framerate=0"],
                   stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    entrada = (["-re", "-stream_loop", "-1", "-i", a.archivo] if a.archivo else
               ["-f", "v4l2", "-input_format", "mjpeg", "-video_size", f"{ANCHO}x{ALTO}", "-framerate", "30", "-i", a.dispositivo])
    ff = subprocess.Popen(
        ["ffmpeg", "-hide_banner", "-loglevel", "error", *entrada, "-pix_fmt", "rgb24", "-f", "rawvideo", "-"],
        stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    tam = ANCHO * ALTO * 3

    ini = time.monotonic()
    medir_desde = ini + a.calentar
    fin = medir_desde + a.segundos
    midiendo = False
    cpu0 = None
    cuadros = con_mano = 0
    ms_mano, ms_pose = [], []
    n = 0
    while True:
        datos = ff.stdout.read(tam)
        if len(datos) < tam:
            print("ffmpeg cortó:", ff.stderr.read().decode()[-400:], file=sys.stderr)
            break
        ahora = time.monotonic()
        if not midiendo and ahora >= medir_desde:
            midiendo = True
            cpu0 = (cpu_seg(os.getpid()) + cpu_seg(ff.pid), ahora)
        if ahora >= fin:
            break
        img = mp.Image(image_format=mp.ImageFormat.SRGB, data=np.frombuffer(datos, np.uint8).reshape(ALTO, ANCHO, 3))
        ts = int((ahora - ini) * 1000)
        t = time.perf_counter()
        r = mano.detect_for_video(img, ts)
        dt = (time.perf_counter() - t) * 1000
        if pose and n % a.pose_cada == 0:
            t = time.perf_counter()
            pose.detect_for_video(img, ts)
            if midiendo:
                ms_pose.append((time.perf_counter() - t) * 1000)
        n += 1
        if midiendo:
            cuadros += 1
            ms_mano.append(dt)
            con_mano += bool(r.hand_landmarks)

    cpu1 = (cpu_seg(os.getpid()) + cpu_seg(ff.pid), time.monotonic())
    ff.kill()
    pared = cpu1[1] - cpu0[1]
    res = {
        "config": vars(a),
        "fecha": time.strftime("%Y-%m-%dT%H:%M:%S%z"),
        "cpu_pct_nucleo": round((cpu1[0] - cpu0[0]) / pared * 100, 1),
        "fps": round(cuadros / pared, 2),
        "cuadros": cuadros,
        "cuadros_con_mano": con_mano,
        "mano_ms": {"media": round(sum(ms_mano) / len(ms_mano), 2) if ms_mano else None,
                    "p50": percentil(ms_mano, .5), "p95": percentil(ms_mano, .95)},
        "pose_ms": {"media": round(sum(ms_pose) / len(ms_pose), 2) if ms_pose else None,
                    "p95": percentil(ms_pose, .95)},
    }
    print(json.dumps(res, ensure_ascii=False))
    if a.salida:
        os.makedirs(os.path.dirname(os.path.abspath(a.salida)), exist_ok=True)
        with open(a.salida, "w") as f:
            json.dump(res, f, ensure_ascii=False, indent=2)


if __name__ == "__main__":
    main()
