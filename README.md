<img src="resources/icon.png" width="72" height="72" alt="Swell icon">

# Swell — MyGo Native Liquid-Glass Music Player

A cross-platform desktop music player built in **pure Go** with [MyGo](https://mygo.run) (`mode: native`, zero WebView, zero CGO), inspired by Scrolltide's **Swell** card: a thick liquid-glass player floating over a golden-hour *karesansui* Zen rock garden.

## Architecture (Four Visual Layers)

| Layer | Implementation | Details |
| :--- | :--- | :--- |
| **L0 Background** | `glass.kage` + `assets/garden.jpg` | Full-bleed silky *karesansui* Zen sand garden with damped pointer parallax (`±1.1%`), warm oblique upper-left sunlight grading, highlight roll-off, and smooth recenter on pointer leave. |
| **L1 Drop Shadow** | `glass.kage` | Flush ambient + contact rounded-rect SDF shadow (`+24 DIP` offset) decaying monotonically beneath the locked-center card (`56.3% × 81.7%`, aspect `1.10`, `32 DIP` radius at `1280×800`). |
| **L2 Liquid Glass** | `wave.go` + `glass.kage` | Fixed `1/60s` float32 2D isotropic wave solver (`160×146`, Neumann reflective boundary, velocity-scaled capsule strokes, damping `0.981`) packed to 16-bit in a double-buffered `RGBA8` `ui.Bitmap`. The GPU Kage shader (Metal / D3D11 / OpenGL / WebGL 2) evaluates exact C¹-continuous `4×4` cubic B-spline analytic gradients, combines them with the static rounded-rect SDF bevel, applies clamped mirrored-edge refraction + restrained `1–2 DIP` RGB dispersion, feathers the left `33.5%–44.5%` toward `#070707` **before** unified glossy specular + Fresnel + directional outer rim shading, and sleeps at 0% GPU when calm and paused. |
| **L3 Native UI** | `view.go` + `icons.go` | Undistorted `mygo/ui` overlay locked to `cardEl.Bounds()` (specular ribbons glide underneath `Volume 58%` and the play button): asymmetric `~39% / 61%` split, 9-band amber FFT indicator dots, `#fdbc75` `tnum` timer, scrubbable thumb-less progress rail, transport trio, volume slider + mute toggle, `NOW LISTENING` header, dynamic quality metadata, and clickable `Up next` queue. |

## Audio & Desktop Features

- **Ready to play immediately**: Four built-in deterministic, seekable generative Zen ambient pieces (`Raked Light`, `Stone, Then Water`, `Moss Hours`, `Late Koi`) implemented as a custom `audio.Decoder` (`audio_engine.go`).
- **Official Apple iTunes catalog & 30-second AAC previews** (`itunes.go`):
  - Queries Apple's public `itunes.apple.com` Lookup API at runtime for Jay Chou's (周杰倫) studio discography (16 studio albums from *同名專輯* to *太陽之子*), official album artwork, and 30-second AAC previews—zero copyrighted audio bundled in the repository.
  - **Beyond** (artist `79668659`): a curated allowlist combining 22 canonical studio albums (`beyondStudioAlbums`, *亞拉伯跳舞女郎* 1986 to *Good Time* 1999) plus 9 verified live concert recordings and 3 compilations (`beyondLiveAndCompAlbums`, tagged `Live` / `精選` on the shelf), resolved in one batched collection lookup. Clean titles and original release years override iTunes' reissue/remaster naming and dates. *樂與怒*, *命運派對* and *真的見証* are preloaded.
  - More artists: append an `artistCatalog` to `artistCatalogs` in `itunes.go`. The Albums shelf groups albums by artist and shows `All · 周杰倫 · Beyond` filter chips once more than one catalog is loaded.
  - Preloads featured albums (*范特西*, *葉惠美*, *七里香*) on startup, lazy-loads other albums on click, caches metadata/covers/previews under `~/Library/Caches/Swell/itunes/`, and prefetches the next track's preview for instant gapless skips.
- **Local album library & tag/cover parsing** (`tags.go`, `library.go`):
  - Import individual tracks (`⌘O`) or **entire nested artist/album folder trees** (`⌘⇧O`, hover `Folder` button, or drag-and-drop folders directly onto the glass).
  - Pure-Go metadata & embedded artwork parser for **ID3v2.2/2.3/2.4** (UTF-8, UTF-16, and GB18030 Chinese tags + `APIC`), **ID3v1**, **FLAC** (`STREAMINFO` bit depth + `VORBIS_COMMENT` + `PICTURE`), **MP4/M4A** (`ilst` atoms + `covr`), **WAV** (`LIST/INFO` + `id3 `), and **Ogg Vorbis**, with smart folder/filename fallback (`周杰伦/2001 - 范特西/01. 爱在西元前.flac`) and `cover.jpg`/`folder.jpg` discovery.
  - Persistent local library (`~/Library/Application Support/Swell/library.json`), automatic startup folder rescan, album grouping & track-number ordering, and a sleek right-pane **Albums** switcher (`⌘L`).
- **Latency-aligned beat raindrops**: `meteringDecoder` runs a 256-point radix-2 FFT per `~21 ms` hop into a frame-indexed ring buffer queried at `player.Position()`, driving both the 9 indicator bars and spectral-flux raindrop ripples (wide drops on low-end hits, delicate droplets on upper chimes).
- **System media integration**: `mygo.NowPlaying` syncs metadata, artwork, play/pause, seek, and hardware media keys (`Prev`/`Next`).
- **Shortcuts**: `Space` play/pause · `←`/`→` seek ±10s · `⌘←`/`⌘→` previous/next track · `↑`/`↓` volume ±5% · `M` mute · `⌘O` add files · `⌘⇧O` import album folder · `⌘L` toggle Albums view. Respects system `ReduceMotion`.

## Run, Test & Build

Requires **Go 1.27+** (MyGo CLI is pinned as a Go tool in `go.mod`).

```bash
# Run unit & ui.Tester interaction tests
go test -v ./...

# Static checks
go vet ./... && go tool mygo vet

# Run in development mode (hot-rebuilds on .go edits)
go tool mygo dev

# Build standalone macOS / Windows / Linux package into build/
go tool mygo build

# (Optional) Render headless GPU verification frames into artifacts/shots/
go run -tags snap . -snap-dir ./artifacts/shots
```
