<img src="resources/icon.png" width="72" height="72" alt="Swell icon">

# Swell — Native Liquid-Glass Focus Soundscape & Lossless Desktop Player

A cross-platform desktop focus soundscape and lossless local music player built in **pure Go** with [MyGo](https://mygo.run) (`mode: native`, zero WebView, zero CGO, **0% idle GPU**), floating a thick liquid-glass surface over a golden-hour *karesansui* Zen rock garden.

## Architecture (Four Visual Layers)

| Layer | Implementation | Details |
| :--- | :--- | :--- |
| **L0 Background** | `glass.kage` + `assets/garden.jpg` | Full-bleed *karesansui* Zen sand garden with damped pointer parallax (`±1.1%`), parameterized `ThemeSpec` grading (`Golden Karesansui`, `Kyoto Moss Rain`, `Nordic Frost`, `Obsidian Dusk`), highlight roll-off, and smooth recenter on pointer leave. |
| **L1 Drop Shadow** | `glass.kage` | Flush ambient + contact rounded-rect SDF shadow (`+24 DIP` offset) decaying monotonically beneath the locked-center card (`56.3% × 81.7%`, aspect `1.10`, `32 DIP` radius at `1280×800`). |
| **L2 Liquid Glass** | `wave.go` + `glass.kage` | Fixed `1/60s` float32 2D isotropic wave solver (`160×146`, Neumann reflective boundary, velocity-scaled capsule strokes, concentric `BreathePulse` generator, damping `0.981`) packed to 16-bit in a double-buffered `RGBA8` `ui.Bitmap`. The GPU Kage shader evaluates exact C¹-continuous `4×4` cubic B-spline analytic gradients, combines them with the static rounded-rect SDF bevel, applies clamped mirrored-edge refraction + restrained `1–2 DIP` RGB dispersion, feathers the left `33.5%–44.5%` obsidian pane **before** unified glossy specular + Fresnel + directional outer rim shading, and sleeps at **0% GPU** when calm and paused. |
| **L3 Native UI** | `view.go` + `icons.go` + `i18n.go` | Undistorted `mygo/ui` overlay locked to `cardEl.Bounds()`: asymmetric `~39.2% / 60.8%` split preserving the bottom `≥36%` open ripple stage, EN/ZH bilingual UI, dual-core `Soundscapes | Library` switcher, 9-band amber FFT pulse dots, `#fdbc75` `tnum` timer, inline 3D Sculpt & Ambient Bed studio, Reset/Breathe sanctuary, Zen Presentation Mode, pure-local 7-day focus stats, and transparent zero-dark-pattern licensing overlay. |

## Direction B Core Features

- **Audio Engine v2 — Endless Procedural Soundscapes (`audio_engine.go`)**:
  - Five 100% offline, deterministic pure-Go DSP soundscapes (**Focus**, **Deep Work**, **Light Flow**, **Calm Reading**, and **Reset · Breathe**) using dual-precision phase accumulators (`Len() == -1`) and three-layer anti-fatigue macro-evolution (Euclidean/Markov micro-phrasing, ~6-min meso tidal breath, ~58-min harmonic color arc).
  - Real-time 1-pole smoothed **3D Sculpt** controls (**Density**, **Warmth**, **Pulse**) + gentle singing-bowl completion chime.
  - **7 Procedural Ambient Beds + Dual-Layer Mixing** (`Off`, `Pink`, `Brown`, `Rain`, `Wind`, `Stream`, `Ember`) allowing two simultaneous environmental layers (e.g. `Rain 22% + Ember 14%`) with independent level & low-pass tone shaping, plus subtle raindrop micro-ripples on the glass.
  - **Custom Soundscape Recipes (`.swellpreset`)**: Save favorite sculpted mixes in 1 click, export/import shareable `.swellpreset` JSON files (or drag-and-drop directly onto the glass).
- **Dual-Core Mode 2 — Local Lossless × Continuous Ambient Bed (`library.go`, `tags.go`)**:
  - Pure-Go metadata, ReplayGain (`REPLAYGAIN_TRACK_GAIN` / `REPLAYGAIN_ALBUM_GAIN`), and embedded artwork parser for **FLAC**, **WAV**, **AIFF**, **MP3 (ID3v2 UTF-8/UTF-16/GB18030 & ID3v1)**, **MP4/M4A**, and **Ogg Vorbis**, with folder/filename fallback and `cover.jpg` discovery.
  - Unified three-track 48 kHz master mixer bus lets you layer **Rain / Wind / Pink noise** continuously underneath your local FLAC/WAV albums—bridging track gaps seamlessly—with per-album **Album Mix** memory.
- **Desktop Workflow & Focus Rituals (`tray.go`, `state_store.go`)**:
  - **Light Focus Timer** (`∞ Flow`, `25m`, `45m`, `60m`, `90m`), **3-minute Reset / Breathe** concentric ripple sanctuary (`4-4-6`, `4-7-8`, `4-4-4-4`), **Zen Desk Presentation Mode** (`⌘⇧Z`), **100% local 7-day focus summary** with one-click **1080×1350 (4:5) GPU Calm Recap Card PNG** export (`recap_card.go`), and graceful auto-pause on macOS sleep/screen lock (`automation.go`).
  - **Deep Link Automation (`swell://`)**: Control Swell from macOS Shortcuts, Focus modes, Raycast, or scripts (`open "swell://scene/deep_work?timer=45&bed=rain&level=25&bed2=ember&level2=14&play=1"`, `swell://reset?rhythm=4-7-8`, `swell://library`, `swell://zen`).
  - **Native System Menu Bar / Tray** (`mygo.NewTray`) with Retina monochrome ripple icon, live countdown title, quick soundscape/bed/timer switching, and **global shortcuts** (`Ctrl+Alt+Space` play/pause, `Ctrl+Alt+R` Reset breathe, `Ctrl+Alt+S` toggle window).
  - **Transparent Licensing & Keygen CLI (`cmd/swell-keygen`)**: 7-day no-card full Pro trial, non-blocking 3-minute contextual Pro preview ribbon, offline Ed25519 `SWELL-V1-...` verification, and standalone `cmd/swell-keygen` (`gen-keys`, `sign`, `verify`).
  - **Zero third-party streaming / zero iTunes preview caching**: 100% copyright-clean end-to-end.
- **Shortcuts**: `Space` play/pause · `⌘1–5` soundscapes & Reset · `⌘L` toggle Soundscapes/Library · `⌘T` 3D Sculpt & Bed · `⌘B` toggle Ambient Bed · `⌘⇧Z` Zen Mode · `⌘O` add files · `⌘⇧O` import album folder · `⌘←`/`⌘→` prev/next · `←`/`→` seek ±10s · `↑`/`↓` volume ±5% · `M` mute · `Esc` close overlay/sub-view. Respects system `ReduceMotion`.

## Run, Test & Build

Requires **Go 1.27+** (MyGo CLI is pinned as a Go tool in `go.mod`).

```bash
# Run unit & ui.Tester interaction tests (including reactive hygiene checks)
go test -v ./...

# Static checks
go vet ./... && go tool mygo vet

# Run in development mode (hot-rebuilds on .go edits)
go tool mygo dev

# Build standalone macOS / Windows / Linux package into build/
go tool mygo build

# Render headless Metal/GPU golden verification frames into artifacts/shots/
go run -tags snap . -snap-dir ./artifacts/shots
```
