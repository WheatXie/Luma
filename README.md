<div align="center">

<a name="readme-top"></a>

<img width="920" src="https://raw.githubusercontent.com/WheatXie/Luma/main/assets/hero-banner.svg" alt="Luma — Let time glow." />

<h1>✦ L U M A ✦</h1>

<p><strong>Luma — A little universe for your time.</strong><br/>
A beautiful, pixel-art terminal timer built natively in Go on Charm Ultraviolet, with a zero-allocation TrueColor diff writer, living scenes, cozy companions, and multiple focus sessions.</p>

<p>
  <strong>English</strong> ·
  <a href="https://github.com/WheatXie/Luma/blob/main/README.zh-CN.md">简体中文</a> ·
  <a href="#-living-scenes">Living Scenes</a> ·
  <a href="#-cozy-companions">Cat Companions</a> ·
  <a href="#-quick-start">Quick Start</a> ·
  <a href="#-keyboard-shortcuts">Shortcuts</a>
</p>

<p>
  <a href="https://github.com/WheatXie/Luma/releases"><img src="https://img.shields.io/github/v/release/WheatXie/Luma?style=flat-square&logo=github&logoColor=8ad6ff&color=8ad6ff&labelColor=181826" alt="latest release" /></a>
  <img src="https://img.shields.io/badge/runtime-Go%20%2B%20Ultraviolet-ff9ec8?style=flat-square&labelColor=181826" alt="Go + Ultraviolet" />
  <img src="https://img.shields.io/badge/theme-Catppuccin%20Mocha-d6b6ff?style=flat-square&labelColor=181826" alt="Catppuccin Mocha" />
  <img src="https://img.shields.io/badge/CLI-luma-a6f6c8?style=flat-square&labelColor=181826" alt="CLI luma" />
  <a href="https://github.com/WheatXie/Luma/blob/main/LICENSE"><img src="https://img.shields.io/badge/license-MIT-ffe696?style=flat-square&labelColor=181826" alt="MIT License" /></a>
</p>

</div>

---

## ✨ Features

Luma runs directly inside your terminal for coding, studying, reading, and deep work sessions:

- **Focus & Flow Modes (`M`)** — Run custom countdowns (**Focus**) with completion chimes, or open-ended count-up timers (**Flow**) with no duration limit.
- **Native Go + Ultraviolet Rendering** — [Charm Ultraviolet](https://github.com/charmbracelet/ultraviolet) drives terminal I/O, while a 24-bit TrueColor diff writer repaints only changed cells with zero steady-state allocations, keeping the scenes and cats smooth at minimal output volume.
- **6 Concurrent Timer Slots (`Tab` / `1–6`)** — Keep up to six separate tasks in a collapsible left drawer with 12 outline category icons. Collapse the drawer into a frosted-glass pull-tab (`›`) that glows mint when a background countdown finishes; destructive shortcuts (`C` / `X` / `D`) stay locked until the drawer is open.
- **Row-Focused Slot Editor (`N` / `Enter`)** — Step cleanly row by row (`↑↓` / `Tab`) to edit slot names, modes, countdown minutes, and icons without stray keypresses.
- **5 Living Pixel Scenes (`B`)** — Pure half-block (`▀`) pixel art with Bayer 4×4 dithering, particle effects, per-scene running/paused clock palettes, and `Space` burst animations.
- **5 Animated Pixel Cats (`K`)** — Three classic coats (*Calico*, *Void*, *Ginger*) plus two effect coats (*Ghost* with floating wisps, *Sakura* with ear blossom and drifting petals) across 11 actions, rendered as seamless `z=1` RGBA overlays in Kitty.
- **4 Synthesized Chimes (`A`)** — Procedural PCM WAV sounds (*Crystal*, *Marimba*, *Wind Chime*, *Pulse*, or *Mute*) with instant preview and zero external audio files required.
- **Daily & Weekly Stats + Auto-Save (`S` / `R`)** — Atomic checkpoints every 10 seconds to `~/.luma/data.json`, one-key resume (`R`) after interruptions, streak tracking, 7-day bar charts, and category totals.
- **Instant Bilingual Switch (`L`)** — Toggle between **English** and **简体中文** anytime; preference is persisted automatically.

---

## 🌌 Living Scenes

Press **`B`** to switch between five handcrafted worlds. Each scene pairs its own **running / paused** clock palette with interactive **`Space`** particle bursts.

### 1. Blue Planet (`星海蓝球`)
*Rotating 3D crystal-blue pixel planet with Bayer dithering, four-point star glints, and pixel-aligned shooting stars.*

<div align="center">
  <img width="864" src="https://raw.githubusercontent.com/WheatXie/Luma/main/assets/scene-planet.svg" alt="Blue Planet — 3s animated preview" />
</div>

### 2. Sakura Lake (`樱月星湖`)
*Pearl moon over twilight hills, swaying right-bank cherry blossoms, drifting petals, and lake fireflies.*

<div align="center">
  <img width="864" src="https://raw.githubusercontent.com/WheatXie/Luma/main/assets/scene-sakura-lake.svg" alt="Sakura Lake — 3s animated preview" />
</div>

### 3. Pine Campfire (`松林篝火`)
*Layered alpine pines around a starry clearing, stone-ringed pixel campfire with four-tier flames, flickering warm light, rising embers, smoke wisps, and forest fireflies.*

<div align="center">
  <img width="864" src="https://raw.githubusercontent.com/WheatXie/Luma/main/assets/scene-forest-campfire.svg" alt="Pine Campfire — 3s animated preview" />
</div>

### 4. Silver Tide (`银月荧湖`)
*Midnight sky with a cloud-veiled silver-white moon, shimmering moonlight reflection pillar, and rolling neon-blue bioluminescent waves.*

<div align="center">
  <img width="864" src="https://raw.githubusercontent.com/WheatXie/Luma/main/assets/scene-silver-tide.svg" alt="Silver Tide — 3s animated preview" />
</div>

### 5. Rainy Night (`雨夜微光`)
*Overcast late-night rooftops with warm amber study windows and glowing streetlamps, parallax slanted rain, wet reflections, and delicate puddle ripples.*

<div align="center">
  <img width="864" src="https://raw.githubusercontent.com/WheatXie/Luma/main/assets/scene-rainy-night.svg" alt="Rainy Night — 3s animated preview" />
</div>

---

## 🐱 Cozy Companions

Press **`K`** to cycle through all **5 coats** (*Calico*, *Void*, *Ginger*, *Ghost*, *Sakura*). Each cat switches naturally across **11 actions** — seated idle, diagonal catwalk, full gallop, paw grooming, stretch, yawn, curled breathing nap, celebration hop, hunter crouch, bug pounce, and looking up:

<div align="center">
  <img width="100%" src="https://raw.githubusercontent.com/WheatXie/Luma/main/assets/cats-showcase.svg" alt="All 5 Luma Cats × 11 Animated Actions" />
</div>

> **Terminal Rendering:** In [Kitty](https://sw.kovidgoyal.net/kitty/), cats and the collapsed frosted-glass pull-tab render via hardware-composited `z=1` 32-bit RGBA overlays with zero seams; other truecolor terminals fall back cleanly to half-block sprites.

---

## 🚀 Quick Start

### Install from GitHub Releases (Recommended)

Luma **v2.0.0** ships as a native Go binary. Download the archive for your platform, extract it, and put `luma` on your `PATH`:

```bash
# macOS Apple silicon (darwin/arm64)
curl -LO https://github.com/WheatXie/Luma/releases/download/v2.0.0/luma_2.0.0_darwin_arm64.tar.gz
tar -xzf luma_2.0.0_darwin_arm64.tar.gz luma
mkdir -p "$HOME/.local/bin"
mv luma "$HOME/.local/bin/"
export PATH="$HOME/.local/bin:$PATH"
luma
```

Release archives cover macOS, Linux, and Windows on `amd64` and `arm64`:

- `luma_2.0.0_{darwin,linux}_{amd64,arm64}.tar.gz`
- `luma_2.0.0_windows_{amd64,arm64}.zip` (contains `luma.exe`)

Every archive contains the `luma` binary, `README.md`, `README.zh-CN.md`, and `LICENSE` at its root. The command above extracts only the binary, so it cannot overwrite your own README or LICENSE files; on Windows, extract only `luma.exe` from the zip. Verify each download against the matching entry in `SHA256SUMS` from the same release. Add the `PATH` export to your shell profile to launch `luma` from anywhere. Run `luma -h` (`--help`) for CLI usage and `luma -v` (`--version`) for the version.

### Build from Source (Local Install)

Requires **Go 1.26 or newer**. Build directly into `$HOME/.local/bin` so the `luma` command works from any directory:

```bash
git clone https://github.com/WheatXie/Luma.git
cd Luma
mkdir -p "$HOME/.local/bin"
go build -trimpath -o "$HOME/.local/bin/luma" .
export PATH="$HOME/.local/bin:$PATH"
luma
```

Add that `export PATH=...` line to your shell profile to make the command permanent. On Windows, build with `go build -trimpath -o luma.exe .` and run `.\luma.exe`. To run without installing, use `go run .`.

> **Recommended setup:** [Kitty](https://sw.kovidgoyal.net/kitty/) (or any truecolor terminal) with a Nerd Font such as **Maple Mono NF CN** for crisp outline icons.

---

## 💾 Local Data & Safety

Luma keeps your focus history on your machine; there is no account, sync, or network dependency.

- **State file:** `~/.luma/data.json`. Progress is checkpointed atomically every 10 seconds, after edits, and on quit.
- **Legacy fallback:** if `~/.luma/data.json` does not exist, Luma reads `~/.tempo/data.json`; new saves are written to `~/.luma/data.json`.
- **Path overrides:** `LUMA_DATA_PATH` for the state file and `LUMA_SOUND_DIR` for the synthesized WAV cache (default `~/.luma/sounds`). Legacy `TEMPO_DATA_PATH` and `TEMPO_SOUND_DIR` are also honored.
- **Unreadable-file protection:** if an existing data file cannot be read or parsed, Luma starts with safe defaults and disables autosave for that session (`Load error · storage read-only`), so the original file is never overwritten.
- **Atomic writes:** each save goes to a sibling `*.tmp.<pid>` file, is flushed, then renamed into place.

---

## ⌨️ Keyboard Shortcuts

| Key | Action |
| --- | --- |
| `Space` | Start / Pause current timer (triggers scene particle burst) |
| `R` | Resume last unfinished or interrupted timer |
| `Tab` | Expand / Collapse the 6-slot left drawer |
| `1` – `6` | Select or create timer slot 1–6 |
| `↑` / `↓` | Move between timer slots |
| `N` / `Enter` | Create / Edit selected timer slot |
| `M` | Switch Focus / Flow mode & countdown duration |
| `B` | Switch between the 5 living pixel scenes |
| `K` | Cycle through the 5 cat coats |
| `A` | Preview & select completion chime |
| `L` | Switch interface language (`English` / `简体中文`) |
| `C` / `X` / `D` | Complete / Reset / Delete timer *(when drawer is open)* |
| `S` | Open daily & weekly stats overlay |
| `?` / `Q` | Toggle shortcuts help / Save & quit |

---

## 🛠️ Development

Luma is a native Go application. [Charm Ultraviolet](https://github.com/charmbracelet/ultraviolet) handles terminal I/O, screen buffering, and Kitty capability events, while the timer, scenes, cat, and UI code lives in this repository. Its allocation-free 24-bit TrueColor diff writer emits only changed cells. Go 1.26+ is required; Node.js 20+ and pnpm are optional maintainer tooling for packaging and the retained TypeScript reference, not an installation path for v2.0.0.

```bash
go run .             # Run from source
go build -o luma .   # Build a native binary
go test ./...        # Unit tests
go vet ./...         # Static checks

pnpm start           # Alias for `go run .`
pnpm dev             # Alias for `go run .`
pnpm build           # Package a native binary for the host into dist/
pnpm build:all       # Package binaries for all six platforms
pnpm test            # Alias for `go test ./...`
pnpm vet             # Alias for `go vet ./...`
pnpm check           # vet + tests
```

Each script can also be run through npm, for example `npm run build` or `npm test`.

### Release Archives

`scripts/release.sh` builds the six native binaries and packages the v2.0.0 archives into `dist/release/` with `SHA256SUMS`:

```bash
./scripts/release.sh
```

`pnpm build:all` recreates `dist/` from scratch, so copy archives out of `dist/release/` before rerunning it.

### Project Layout

The Go module is `github.com/WheatXie/Luma`.

- **Root package (`main.go`, `app.go`, `terminal.go`)** — CLI flags, interactive loop, keyboard routing, frame pacing, terminal setup, Kitty capability probes, and clean terminal restoration on exit.
- **`internal/core`** — domain types, the 6-slot clock engine, i18n, icon metadata, Go-synthesized chimes, atomic JSON storage, and CJK cell metrics.
- **`internal/art`** — RGB/RGBA types, Catppuccin Mocha palette, Bayer dithering, the hybrid half-block surface, particle helpers, and the Ultraviolet-backed cell framebuffer.
- **`internal/pet`** — 5 cat coats across 11 actions, the half-block sprite fallback, and Kitty `z=1` RGBA overlays.
- **`internal/scenes`** — Blue Planet, Sakura Lake, Pine Campfire, Silver Tide, and Rainy Night.
- **`internal/ui`** — the seamless clock, the 6-slot drawer, and all modal overlays.

### TypeScript Reference (QA Only)

The original TypeScript + OpenTUI implementation remains under `src/` as the behavioral and visual reference for the Go port. It is not part of the Go runtime or the shipped binary; use it only to compare rendering, timing, and interaction. Its scripts are kept for reference:

```bash
pnpm ts:start          # Run the TypeScript reference with Bun
pnpm ts:dev            # Bun watch mode
pnpm ts:typecheck      # TypeScript type check
pnpm ts:test           # Reference test suite
pnpm ts:readme-assets  # Regenerate the animated SVG README assets
```

`tests/parity` can compare TypeScript and Go scene output when Bun is available (`LUMA_PARITY=1 go test ./tests/parity`). The parity test is skipped by default.

---

## 📄 License

[MIT](https://github.com/WheatXie/Luma/blob/main/LICENSE) © 2026 WheatXie
