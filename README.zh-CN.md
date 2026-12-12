<div align="center">

<a name="readme-top"></a>

<img width="920" src="https://raw.githubusercontent.com/WheatXie/Luma/main/assets/hero-banner.svg" alt="Luma — Let time glow." />

<h1>✦ L U M A ✦</h1>

<p><strong>Luma — A little universe for your time.</strong><br/>
一款把像素艺术动态场景、灵动小猫伴侣与多任务专注计时融进终端的桌面级 TUI 时钟。</p>

<p>
  <a href="https://github.com/WheatXie/Luma/blob/main/README.md">English</a> ·
  <strong>简体中文</strong> ·
  <a href="#-五套像素动态场景">动态场景</a> ·
  <a href="#-五只像素小猫与全部动作">小猫伴侣</a> ·
  <a href="#-快速开始">快速开始</a> ·
  <a href="#-快捷键一览">快捷键</a>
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

## ✨ 功能特性

面向编码、学习、阅读与深度工作场景，Luma 直接在终端内提供完整的个人专注计时体验：

- **专注与心流双模式（`M`）** — 支持自定义分钟数的**专注模式**（倒计时到点响铃提醒），以及无时长上限的**心流模式**（正向累计计时，切换为心流时自动隐藏时长设置行）。
- **6 框位可收起侧边抽屉（`Tab` / `1–6`）** — 最多同时维护 6 个独立计时任务，配备 12 款线性轮廓分类图标；收起后化作左侧磨砂玻璃耳标（`›`），后台倒计时完成时亮起薄荷绿呼吸光晕；完成/重置/删除（`C` / `X` / `D`）仅在展开抽屉后生效，避免误触。
- **逐行聚焦表单（`N` / `Enter`）** — 新建与编辑框位时通过 `↑↓` / `Tab` 逐行聚焦，`←→` 仅修改当前聚焦项，交互清晰顺手。
- **5 套纯半块高清像素场景（`B`）** — 全程 `▀` 半块像素 + Bayer 4×4 抖动与粒子特效，每套场景配备专属启停双态时钟色调，按 `Space` 启停时触发场景粒子爆发。
- **5 只动态像素小猫（`K`）** — 3 只经典毛色（三花、黑猫、橘猫）与 2 只特效毛色（荧光青绿描边+鬼火的幽灵猫、耳畔樱花+落瓣的樱花猫），涵盖 11 套连贯动作；在 Kitty 中采用 `z=1` 真透明 RGBA 硬件合成渲染，无黑边不遮挡背景。
- **4 套内置合成铃音（`A`）** — 纯 TypeScript 实时合成 WAV（晶莹铃音、暖木马林巴、空灵风铃、极简脉冲及静音），无需外部音频依赖，上下切换即时试听。
- **日 / 周数据复盘与 10 秒自动保存（`S` / `R`）** — 每 10 秒原子持久化至 `~/.luma/data.json`，意外中断后可按 `R` 一键续接，支持连续天数、今日目标进度、7 日柱状图与分类统计。
- **中英双语即时切换（`L`）** — 随时在简体中文与 English 之间切换并自动记忆偏好。

---

## 🌌 五套像素动态场景

按 **`B`** 随时在 5 套场景间切换，每套场景均配有独立的运行/暂停主时钟色调与 `Space` 粒子特效。

### 1. 星海蓝球（Blue Planet）
*深邃星空中缓缓自转的 3D 晶体蓝球，搭配 Bayer 像素抖动光影、四角星芒与像素对齐的划空流星。*

<div align="center">
  <img width="864" src="https://raw.githubusercontent.com/WheatXie/Luma/main/assets/scene-planet.svg" alt="星海蓝球 — 3 秒动态预览" />
</div>

### 2. 樱月星湖（Sakura Lake）
*暮色微光下的珍珠满月与远山剪影，右岸像素樱树轻曳落瓣，湖面泛起月光波纹与林间萤火。*

<div align="center">
  <img width="864" src="https://raw.githubusercontent.com/WheatXie/Luma/main/assets/scene-sakura-lake.svg" alt="樱月星湖 — 3 秒动态预览" />
</div>

### 3. 松林篝火（Pine Campfire）
*层叠松林环抱静谧星空空地，石圈木柴燃起四层跃动像素火焰，暖橘火光在草地与树干间轻柔呼吸，火星、烟缕与林间萤火虫随热流浮动。*

<div align="center">
  <img width="864" src="https://raw.githubusercontent.com/WheatXie/Luma/main/assets/scene-forest-campfire.svg" alt="松林篝火 — 3 秒动态预览" />
</div>

### 4. 银月荧湖（Silver Tide）
*清冷忧郁的午夜深蓝天幕，薄云轻掩银白明月，宽阔夜湖倒映银白月光波柱，岸边翻涌发光的**荧光蓝**生物荧光海浪与银色微尘。*

<div align="center">
  <img width="864" src="https://raw.githubusercontent.com/WheatXie/Luma/main/assets/scene-silver-tide.svg" alt="银月荧湖 — 3 秒动态预览" />
</div>

### 5. 雨夜微光（Rainy Night）
*绵绵阴雨笼罩静谧夜色，远处屋檐透出温暖书房窗灯与雾中路灯，视差斜雨滑落，湿润地面映出晃动暖光倒影与轻柔扩散的雨滴涟漪。*

<div align="center">
  <img width="864" src="https://raw.githubusercontent.com/WheatXie/Luma/main/assets/scene-rainy-night.svg" alt="雨夜微光 — 3 秒动态预览" />
</div>

---

## 🐱 五只像素小猫与全部动作

按 **`K`** 切换 **5 只像素小猫**（三花、黑猫、橘猫、幽灵、樱花）。下图完整拆解了全部 5 只小猫 × 11 套生态动作（静坐、猫步、奔跑、舔爪、伸懒腰、打哈欠、蜷睡、欢跳、伏低潜行、飞扑小虫、仰望）：

<div align="center">
  <img width="100%" src="https://raw.githubusercontent.com/WheatXie/Luma/main/assets/cats-showcase.svg" alt="全部 5 只小猫 × 11 套动作完整拆解" />
</div>

> **终端渲染说明：** 在 [Kitty](https://sw.kovidgoyal.net/kitty/) 终端中，小猫与收起态磨砂玻璃耳标采用 `z=1` 真透明 32-bit RGBA 硬件合成（零黑边、不干涉动态背景）；其余真彩终端自动回退为半块像素渲染。

---

## 🚀 快速开始

### 全局安装（推荐）

```bash
# 使用 pnpm 全局安装
pnpm add -g luma-tui

# 或使用 npm 全局安装
npm install -g luma-tui

# 安装完成后，在任意终端直接运行
luma
```

### 从源码本地构建安装

```bash
git clone https://github.com/WheatXie/Luma.git
cd Luma
pnpm install
pnpm build

# 将 `luma` 命令链接到 PATH
ln -sf "$(pwd)/bin/luma.mjs" ~/.local/bin/luma

luma
```

> **推荐终端环境：** [Kitty](https://sw.kovidgoyal.net/kitty/)（或任意 Truecolor 终端）搭配 **Maple Mono NF CN** 等 Nerd Font 字体。

---

## ⌨️ 快捷键一览

| 按键 | 功能 |
| --- | --- |
| `Space` | 开始 / 暂停当前计时（并触发场景粒子特效） |
| `R` | 一键续接上次未完成 / 中断的计时 |
| `Tab` | 展开 / 收起左侧 6 框位抽屉 |
| `1` – `6` | 快速切换或创建 1~6 号框位 |
| `↑` / `↓` | 上下切换框位 |
| `N` / `Enter` | 新建 / 编辑当前框位 |
| `M` | 切换专注模式 / 心流模式与时长 |
| `B` | 切换 5 套像素动态场景 |
| `K` | 切换 5 种小猫毛色 |
| `A` | 试听并选择提示音效 |
| `L` | 切换界面语言（简体中文 / English） |
| `C` / `X` / `D` | 完成 / 重置 / 删除框位（仅抽屉展开时生效） |
| `S` | 打开日 / 周数据复盘 |
| `?` / `Q` | 查看快捷键帮助 / 保存并退出 |

---

## 🛠️ 本地开发与构建

```bash
pnpm start       # 直接从 TypeScript 源码运行
pnpm dev         # 监听热重载开发模式
pnpm build       # 构建 CLI 产物到 dist/luma.js
pnpm typecheck   # TypeScript 类型检查
pnpm test        # 运行引擎、音效、场景与小猫自检测试
```

---

## 📄 开源协议

[MIT](https://github.com/WheatXie/Luma/blob/main/LICENSE) © 2026 WheatXie
