<div align="center">

<a name="readme-top"></a>

<img width="920" src="./assets/hero-banner.svg" alt="Luma — Let time glow." />

<h1>✦ L U M A ✦</h1>

<p><strong>Luma — A little universe for your time.</strong><br/>
A beautiful, pixel-art terminal timer with living scenes, cozy companions, and multiple focus sessions.</p>

<p>
  <strong>English</strong> ·
  <a href="./README.zh-CN.md">简体中文</a> ·
  <a href="#-living-scenes">Living Scenes</a> ·
  <a href="#-cozy-companions">Cat Companions</a> ·
  <a href="#-quick-start">Quick Start</a> ·
  <a href="#-keyboard-shortcuts">Shortcuts</a>
</p>

<p>
  <img src="https://img.shields.io/badge/version-2.0.0-8ad6ff?style=flat-square&labelColor=181826" alt="Version" />
  <img src="https://img.shields.io/badge/runtime-Bun%20%2B%20OpenTUI-ff9ec8?style=flat-square&labelColor=181826" alt="OpenTUI" />
  <img src="https://img.shields.io/badge/theme-Catppuccin%20Mocha-d6b6ff?style=flat-square&labelColor=181826" alt="Catppuccin Mocha" />
  <img src="https://img.shields.io/badge/CLI-luma-a6f6c8?style=flat-square&labelColor=181826" alt="CLI luma" />
  <img src="https://img.shields.io/badge/license-MIT-ffe696?style=flat-square&labelColor=181826" alt="MIT License" />
</p>

</div>

---

## ✨ Why Luma?

Working in the terminal makes it easy to lose track of how long you've been deep in flow — or to drift without noticing. **Luma** turns your terminal into a calm, living pixel-art focus sanctuary:

- **🌌 5 Living Pixel-Art Scenes** — Pure half-block (`▀`) art with Bayer 4×4 dithering, particle physics, and scene-harmonized running/paused clock palettes.
- **🐱 5 Pixel Cat Companions & 11 Actions** — Hardware-composited true-RGBA Kitty overlays (zero background seams) with diagonal catwalks, full gallops, curled donut naps, and interactive bug-pounce mini-scenes.
- **⏱️ 6-Slot Collapsible Timer Drawer** — Run multiple **Focus** (countdown) and **Flow** (count-up) sessions side by side, with quick `1–6` switching, resume (`R`), and a frosted-glass pull-tab (`Tab`) that glows mint when a background timer finishes.
- **🔔 4 Built-in Synthesized Chimes** — Pure TypeScript PCM WAV chimes (*Crystal*, *Marimba*, *Wind Chime*, *Pulse*, or *Mute*) with instant preview (`A`).
- **📊 Daily & Weekly Insights + Crash-Safe Persistence** — Auto-saves atomically every 10 seconds to `~/.luma/data.json`, with streak tracking, 7-day bar charts, and category breakdowns (`S`).
- **🌐 Bilingual UI (`L`)** — Instant toggle between **English** and **简体中文**, persisted automatically.

---

## 🌌 Living Scenes

Press **`B`** anytime to drift between five handcrafted worlds. Each scene comes with its own **running / paused** clock palette and interactive **`Space`** particle burst.

### 1. Blue Planet (`星海蓝球`)
*A slowly rotating 3D crystal-blue pixel planet in deep space, ringed by Bayer-dithered starlight, four-point cross glints, and pixel-aligned shooting stars.*

<div align="center">
  <img width="864" src="./assets/scene-planet.svg" alt="Blue Planet — 3s animated preview" />
</div>

### 2. Sakura Lake (`樱月星湖`)
*A pearl moon over twilight hills, a right-bank cherry blossom canopy swaying in the breeze, drifting petals, and glowing fireflies over a shimmering lake.*

<div align="center">
  <img width="864" src="./assets/scene-sakura-lake.svg" alt="Sakura Lake — 3s animated preview" />
</div>

### 3. Pine Campfire (`松林篝火`)
*Layered alpine pines framing a quiet starry clearing, a stone-ringed pixel campfire with four-tier dancing flames, flickering warm hearthlight, rising embers, smoke wisps, and forest fireflies.*

<div align="center">
  <img width="864" src="./assets/scene-forest-campfire.svg" alt="Pine Campfire — 3s animated preview" />
</div>

### 4. Silver Tide (`银月荧湖`)
*A melancholic midnight sky with a cloud-veiled silver-white moon, a tall shimmering silver moonlight pillar, and rolling electric neon-blue bioluminescent waves washing over a dark shore.*

<div align="center">
  <img width="864" src="./assets/scene-silver-tide.svg" alt="Silver Tide — 3s animated preview" />
</div>

### 5. Rainy Night (`雨夜微光`)
*An overcast late-night skyline with warm amber study windows and glowing streetlamps, multi-layer slanted pixel rain, wet pavement reflections, and delicate expanding puddle ripples.*

<div align="center">
  <img width="864" src="./assets/scene-rainy-night.svg" alt="Rainy Night — 3s animated preview" />
</div>

---

## 🐱 Cozy Companions

Press **`K`** to cycle through **5 distinct pixel-art cats** — three classic coats (**Calico**, **Void**, **Ginger**) and two luminous special editions (**Ghost** with a pulsing neon-mint outline and floating wisps, and **Sakura** with an ear blossom and drifting petals).

Every cat reacts naturally to your session state: strolling, galloping, grooming, stretching, yawning, curling into a breathing donut nap when idle, hopping with hearts on completion, and stalking fluttering bugs across the bottom edge.

<div align="center">
  <img width="100%" src="./assets/cats-showcase.svg" alt="All 5 Luma Cats × 11 Animated Actions" />
</div>

> **Tip:** In **Kitty** (and Kitty Graphics Protocol terminals), Luma renders companions and the collapsed frosted-glass pull-tab as hardware-composited `z=1` 32-bit RGBA overlays with zero background seams, and gracefully falls back to half-block sprites in other truecolor terminals.

---

## 🚀 Quick Start

### Option 1: Install Globally via pnpm / npm (after publishing)

```bash
# Install globally with pnpm
pnpm add -g luma-tui

# Or with npm
npm install -g luma-tui

# Launch anywhere in your terminal
luma
```

### Option 2: Install Locally from Source

```bash
git clone <your-repo-url> luma
cd luma
pnpm install
pnpm build

# Link the `luma` command into your PATH
pnpm link --global   # or: ln -sf "$(pwd)/bin/luma.mjs" ~/.local/bin/luma

# Run from any directory
luma
```

> **Recommended Terminal Setup:** [Kitty](https://sw.kovidgoyal.net/kitty/) (or any truecolor terminal) with a Nerd Font such as **Maple Mono NF CN** for crisp outline icons and high-resolution RGBA cats.

---

## 🧭 Core Features

| Feature | Description |
| --- | --- |
| **Dual Modes (`M`)** | **Focus Mode** (custom countdown with completion chime & badge) and **Flow Mode** (count-up stopwatch with no time limit; duration picker automatically hides in Flow mode). |
| **6-Slot Drawer (`Tab`)** | Collapsed into a translucent frosted-glass pull-tab (`›`) showing 6 status pearls and a breathing mint orb when a background timer finishes; expands into a crisp rounded panel with 12 outline category icons. |
| **Row-Focused Forms (`N` / `Enter`)** | Clean step-by-step slot editor (`↑↓ / Tab` moves rows, `←→` adjusts only the active row) so editing names, modes, durations, and icons never collides. |
| **Safe Destructive Actions** | `C` (complete), `X` (reset), and `D` (delete) are active **only when the drawer is open**, preventing accidental resets mid-focus. |
| **Synthesized Sound (`A`)** | 4 zero-dependency procedural WAV chimes (`Crystal`, `Marimba`, `Wind Chime`, `Pulse`) plus `Mute`, previewed live as you browse. |
| **Stats & Auto-Save (`S`)** | 10-second atomic checkpointing to `~/.luma/data.json`, crash-interruption recovery (`R`), daily goal progress, streaks, and 7-day focus charts. |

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
pnpm typecheck   # TypeScript strict check
pnpm test        # Run engine, audio, scene, pet & overlay tests
```

---

## 📄 License

[MIT](./LICENSE) © 2026 Luma Contributors
