<div align="center">

<a name="readme-top"></a>

<img width="920" src="https://raw.githubusercontent.com/WheatXie/Luma/main/assets/hero-banner.svg" alt="Luma — Let time glow." />

<h1>✦ L U M A ✦</h1>

<p><strong>Luma — A little universe for your time.</strong><br/>
A beautiful, pixel-art terminal timer with living scenes, cozy companions, and multiple focus sessions.</p>

<p>
  <strong>English</strong> ·
  <a href="https://github.com/WheatXie/Luma/blob/main/README.zh-CN.md">简体中文</a> ·
  <a href="#-living-scenes">Living Scenes</a> ·
  <a href="#-cozy-companions">Cat Companions</a> ·
  <a href="#-quick-start">Quick Start</a> ·
  <a href="#-keyboard-shortcuts">Shortcuts</a>
</p>

<p>
  <a href="https://www.npmjs.com/package/luma-tui"><img src="https://img.shields.io/npm/v/luma-tui?style=flat-square&logo=npm&logoColor=8ad6ff&color=8ad6ff&labelColor=181826" alt="npm version" /></a>
  <img src="https://img.shields.io/badge/runtime-Bun%20%2B%20OpenTUI-ff9ec8?style=flat-square&labelColor=181826" alt="OpenTUI" />
  <img src="https://img.shields.io/badge/theme-Catppuccin%20Mocha-d6b6ff?style=flat-square&labelColor=181826" alt="Catppuccin Mocha" />
  <img src="https://img.shields.io/badge/CLI-luma-a6f6c8?style=flat-square&labelColor=181826" alt="CLI luma" />
  <a href="https://github.com/WheatXie/Luma/blob/main/LICENSE"><img src="https://img.shields.io/badge/license-MIT-ffe696?style=flat-square&labelColor=181826" alt="MIT License" /></a>
</p>

</div>

---

## ✨ Features

Luma runs directly inside your terminal for coding, studying, reading, and deep work sessions:

- **Focus & Flow Modes (`M`)** — Run custom countdowns (**Focus**) with completion chimes, or open-ended count-up timers (**Flow**) with no duration limit.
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

### Install Globally (Recommended)

```bash
# pnpm
pnpm add -g luma-tui

# or npm
npm install -g luma-tui

# Launch from anywhere
luma
```

### Build from Source

```bash
git clone https://github.com/WheatXie/Luma.git
cd Luma
pnpm install
pnpm build

# Link the `luma` command into your PATH
ln -sf "$(pwd)/bin/luma.mjs" ~/.local/bin/luma

luma
```

> **Recommended setup:** [Kitty](https://sw.kovidgoyal.net/kitty/) (or any truecolor terminal) with a Nerd Font such as **Maple Mono NF CN** for crisp outline icons.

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

```bash
pnpm start       # Run directly from TypeScript source via Bun
pnpm dev         # Watch mode
pnpm build       # Bundle CLI into dist/luma.js
pnpm typecheck   # TypeScript type check
pnpm test        # Run core engine, audio, scene & pet tests
```

---

## 📄 License

[MIT](https://github.com/WheatXie/Luma/blob/main/LICENSE) © 2026 WheatXie
