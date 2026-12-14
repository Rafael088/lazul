# Lazul

**Your screen, touch in the air.** Lazul turns the screen of a Windows 11 or
Linux (Hyprland) PC into a touchscreen you control with your hand, using the
webcam you already have and no extra hardware.

It's for when the mouse isn't at hand: teaching or presenting on your feet, or
when the PC is out of reach. It doesn't try to replace the mouse.

[Español](README.md)

> **Status:** version 0.2.0 is in real-use validation (until December 7,
> 2026). It works, but it still changes. There are no published binaries: you
> build it from source.

## Privacy

The video and the hand landmarks **never leave your computer**. Lazul has no
account, no cloud and no analytics. The local log records which gesture was
recognized and when, never images, positions, text or URLs.

## How to use it

1. **Calibrate the panel**: picture a comfortable rectangle in front of you
   and mark its two corners with your palm. Then pinch your index finger and
   thumb so Lazul learns your pinch.
2. **The L** (index up, thumb to the side, held still for a moment) turns
   touch mode on or off.
3. Inside the panel, **your palm moves the pointer**. **Pinching** puts a
   finger on the screen: tap, hold or drag.

| Gesture | What it does |
| --- | --- |
| The L | Turns touch mode on or off |
| Palm inside the panel | Moves the pointer |
| Thumb-index pinch | Taps, holds or drags |
| Thumb, index and middle together, then move the hand away | Scrolls (like middle-click) |
| Two fingers to one side | Next or previous slide |
| Three fingers to one side | Another monitor; with only one, another workspace (Hyprland) or another app (Windows) |

Also:

- **Magnet**: small buttons attract the touch, using the system's
  accessibility (UI Automation on Windows, AT-SPI on Linux).
- **Only a hand in front of your torso counts.** Scratching your head or
  lowering your arm does nothing, and if the camera loses you for 3 seconds
  touch mode turns itself off.
- A small indicator in a corner and a halo that follows your hand: it doesn't
  cover what you're showing.

## Requirements

| | Minimum | Recommended |
| --- | --- | --- |
| System | Windows 11, or Linux with Hyprland (Wayland) | Same |
| CPU | 4 cores / 8 threads (Intel Core i5 11th gen, Ryzen 5 7520U) | 6+ cores, 2022 or newer |
| RAM | 8 GB | 16 GB |
| Graphics on Windows | Integrated (Radeon 610M, Iris Xe or better) | Recent integrated |
| Graphics on Linux | Dedicated NVIDIA (GTX 1650 or better) | Same |
| Camera | Built-in 720p webcam, normal light | USB 1080p at 30 fps, good light |

GNOME and KDE are experimental. Windows 10 is not supported.

## Build and run

It builds on Linux, for Windows too. You need Go 1.27, `curl` and, for the
Linux build, cgo with WebKitGTK 4.1 (`webkit2gtk-4.1`) plus `ffmpeg` for the
camera.

```sh
git clone https://github.com/Rafael088/lazul.git
cd lazul
./dev app            # builds and opens the app on this Linux
./dev app compilar   # leaves .dev/app/lazul and .dev/app/lazul.exe
```

The first build downloads MediaPipe and its hand and pose models, which end
up inside the program. On Windows, just copy `lazul.exe` and double-click it.

The full app guide (calibration, every gesture, Hyprland, magnet,
troubleshooting) is in [`desktop/README.md`](desktop/README.md), in Spanish.

## Free or ready to use

The code is public and you can use, modify and extend it as you like, with AI
too: all of touch mode is here, nothing cut out. What is configured by hand
(gestures, per-app profiles, several computers) you configure yourself.

For people who don't want to build or configure anything there will be a
**ready-to-use** version: signed installer, guided calibration, ready gestures
and profiles, grab and drop between computers, and automatic updates. It ships
in February 2027: leave your email at [lazul.app](https://lazul.app) and we'll
let you know.

Want to set it up yourself with an AI agent? Follow
[`docs/configurar-con-ia.en.md`](docs/configurar-con-ia.en.md): what to paste
into the agent to install, calibrate and tune it.

## For developers

Everything goes through `./dev`:

| Command | What it does |
| --- | --- |
| `./dev check` | format, vet, build, tests, proto up to date and TS types |
| `./dev test [packages]` | Go tests |
| `./dev replay` | measures the classifiers against real recordings |
| `./dev grabar` | local page to record gestures with the camera |
| `./dev pista` | precision track: targets and false touches |

Go core, Wails desktop app with MediaPipe in the webview and a virtual
touchscreen (uinput on Linux, `InjectTouchInput` on Windows). The code map is
in [`CLAUDE.md`](CLAUDE.md) (Spanish).

Bugs and ideas go in the [issues](https://github.com/Rafael088/lazul/issues).

## License

[FSL-1.1-ALv2](LICENSE.md): use and modify it for anything except selling it
or offering it as a product that competes with Lazul. Each version becomes
Apache 2.0 after two years.
