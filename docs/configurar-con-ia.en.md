# Set up Lazul with AI

Lazul is free if you install and tune it yourself. You don't need to know Go:
a coding agent (Claude Code, Codex, OpenCode, Gemini CLI, Cursor…) can read
this repo and do the work for you. This guide gives you what to paste into it
and the little you have to do yourself: calibrate with your hand and say what
you want.

[Español](configurar-con-ia.md)

> If you'd rather not build or configure anything, a ready-to-use version is
> coming (installer, guided calibration, automatic updates). Leave your email
> at [lazul.app](https://lazul.app) and we'll let you know.

## Before you start

- A PC with **Windows 11** or **Linux with Hyprland**, and a webcam. See the
  requirements in the [README](../README.en.md).
- **Building needs Linux**, the Windows version too (it's built on Linux and
  you copy the `.exe`). If you only have Windows, use WSL or wait for the
  ready-to-use version.
- A coding agent allowed to run commands in the repo folder.

The agent finds the code map in [`CLAUDE.md`](../CLAUDE.md) (and
[`AGENTS.md`](../AGENTS.md) points there). Everything goes through `./dev`.
The code and its docs are in Spanish; agents handle that fine.

## 1. Install and open

Open the agent in an empty folder and paste this:

```text
I want to use Lazul (https://github.com/Rafael088/lazul) on this PC.
1. Clone the repo and read CLAUDE.md and desktop/README.md before touching
   anything.
2. Install what's missing to build on this system: Go 1.27, curl, ffmpeg and
   WebKitGTK 4.1 (webkit2gtk-4.1) with cgo. Tell me what you'll install
   before doing it.
3. Run ./dev check and tell me if it passes.
4. Open the app with ./dev app. The first time it downloads MediaPipe and its
   models; wait for it to finish.
5. If I use Hyprland, add the rules from the «Hyprland» sections of
   desktop/README.md to my config (floating pinned window, aura without
   animation). Show me the change before saving it.
Don't upload anything or change anything outside this folder and my Hyprland
config without asking me.
```

For **Windows**, the agent builds on your Linux with `./dev app compilar`,
which leaves `.dev/app/lazul.exe`. Copy that file to the Windows PC and
double-click it. (If the agent has `ssh` to the Windows PC, `./dev app win`
copies and opens it.)

## 2. Calibrate (this part is yours)

No agent can do this: it's your hand in front of your camera.

1. In Lazul's pill, open the camera (`Ctrl+Shift+C`) and press **Calibrar
   panel**.
2. Picture a comfortable rectangle in front of you. Hold your palm still at
   its top-left corner and save it; then the bottom-right one.
3. Touch the tips of your index finger and thumb, hold still, and save the
   pinch.
4. Make **the L** (index up, thumb out) to turn touch mode on.

The calibration lives in `panel.json` (`~/.local/state/lazul` on Linux,
`%LOCALAPPDATA%\lazul` on Windows). The gestures are in the
[README](../README.en.md).

## 3. Start on login

```text
Set Lazul to start on login with no visible window, using the executable
built in .dev/app. Use lazul -arranque on and check with lazul -arranque
estado. Explain how to open the settings and how to quit it.
```

Under the hood: `lazul -segundo-plano` runs with no window (only the hand halo
shows), `lazul -ajustes` opens the settings of the running one and
`lazul -salir` quits it. Starting on login is off until you turn it on.

## 4. Tune it

Ask the agent in your own words. These are the usual changes and where each
lives, so the agent goes straight there:

| You want | What to ask | Where it is |
| --- | --- | --- |
| A new app to scroll more or less, or change slides with other keys (Linux) | "In app X scrolling falls short; add a profile" | `platform/linux/perfiles_tactiles.go` (`clasesTactiles`) |
| Faster or slower scrolling | "Scrolling is too fast" | `VelocidadRueda` in `desktop/tactil.go` |
| Less pointer jitter with a still hand | "The pointer shakes" | `AjustesOneEuroPorDefecto` in `gestures/panel.go` (higher `ZonaQuieta` = steadier, more lag) |
| More or less sensitive pinch | "It taps without my fingers touching" | `gestures/pellizco.go` (recalibrate the pinch first) |
| Another camera (Linux) | "Use camera /dev/video2" | `-dispositivo` flag |
| Less CPU on Linux | "Lazul uses too much CPU" | `-presupuesto` flag (cores; 0 = no cap) |
| Turn off the button magnet | "The pointer sticks to buttons" | `-iman=false` flag |
| Grab on one PC and drop on another | "Pair my two PCs" | «Emparejar los dos PCs» in `desktop/README.md` (you read the 6-digit code on screen) |

Always ask it to run `./dev check` after the change and, if it touches
gestures, `./dev replay -toques`: they measure against real hand recordings
and tell you if the change made anything worse. To try it with your hand:
`./dev pista` opens a 14-target track that counts hits and false touches.

A complete request looks like this:

```text
In Lazul, when I'm in Okular hand scrolling falls short. Read CLAUDE.md,
change Okular's profile to scroll twice as much, run ./dev check and
./dev replay -toques, and tell me what changed. Then rebuild with
./dev app compilar.
```

## 5. If something fails

Paste the error to the agent along with this:

```text
Read the «Si algo no va» section of desktop/README.md and the log at
~/.local/state/lazul/factibilidad.jsonl (on Windows,
%LOCALAPPDATA%\lazul\factibilidad.jsonl). Tell me what's wrong before
changing code.
```

The log only stores which gesture was recognized and when: never images, hand
positions, text or web addresses. You can share it in an
[issue](https://github.com/Rafael088/lazul/issues) safely.

## What the agent must not do

- Send the video or hand points off the computer. It's Lazul's number one
  rule.
- Publish or sell built executables: the [FSL license](../LICENSE.md) lets
  you use and modify it for yourself, not offer it as a competing product.
