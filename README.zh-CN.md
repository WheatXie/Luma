<div align="center">

<a name="readme-top"></a>

<img width="920" src="./assets/hero-banner.svg" alt="Luma — Let time glow." />

<h1>✦ L U M A ✦</h1>

<p><strong>Luma — A little universe for your time.</strong><br/>
一款把像素艺术动态场景、灵动小猫伴侣与多任务专注计时融进终端的桌面级 TUI 时钟。</p>

<p>
  <a href="./README.md">English</a> ·
  <strong>简体中文</strong> ·
  <a href="#-五套像素动态场景">动态场景</a> ·
  <a href="#-五只像素小猫与全部动作">小猫伴侣</a> ·
  <a href="#-快速开始">快速开始</a> ·
  <a href="#-快捷键一览">快捷键</a>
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

## ✨ 为什么做 Luma？

在终端里写代码、学习或阅读时，如果没有一个安静又顺手的时钟陪伴，很容易不知不觉走神，也不知道自己专注了多久。**Luma** 把你的终端变成一方温暖、有生命力的像素小宇宙：

- **🌌 5 套纯半块高清像素动态场景** — 全程采用 `▀` 半块像素 + Bayer 4×4 抖动 + 粒子特效，每套场景都拥有专属的「运行 / 暂停」双态时钟色调。
- **🐱 5 只像素小猫 × 11 套生态动作** — 在 Kitty 终端中以 `z=1` 真透明 32-bit RGBA 硬件合成绘制（无边框、不干涉背景动画），支持猫步漫游、全速奔跑、舔爪、伸懒腰、蜷睡呼吸与飞扑小虫。
- **⏱️ 6 框位可收起侧边抽屉** — 同时管理多个**专注模式（倒计时）**与**心流模式（正向计时）**任务，支持 `1–6` 秒切、`R` 一键续接，抽屉收起时化作磨砂玻璃耳标，后台倒计时完成自动亮起薄荷绿呼吸光晕。
- **🔔 4 套内置合成铃音** — 纯 TypeScript 程序化合成 WAV（*晶莹铃音*、*暖木马林巴*、*空灵风铃*、*极简脉冲* 及 *静音*），按 `A` 实时试听切换。
- **📊 日 / 周复盘与 10 秒防丢持久化** — 每 10 秒原子写入 `~/.luma/data.json`，支持意外中断续接、连续打卡天数、7 日柱状图与分类占比统计（`S`）。
- **🌐 中英双语即时切换（`L`）** — 一键切换简体中文 / English，并自动记住语言偏好。

---

## 🌌 五套像素动态场景

随时按 **`B`** 在 5 个风格截然不同的像素世界间漫游。按下 **`Space`** 启停计时时，当前场景还会绽放专属粒子特效。

### 1. 星海蓝球（Blue Planet）
*深邃星空中缓缓自转的 3D 晶体蓝球，配以 Bayer 像素抖动光影、四角星芒与像素对齐的划空流星。*

<div align="center">
  <img width="864" src="./assets/scene-planet.svg" alt="星海蓝球 — 3 秒动态预览" />
</div>

### 2. 樱月星湖（Sakura Lake）
*暮色微光下的珍珠满月与远山剪影，右岸轻曳的像素樱树随风落瓣，湖面泛起月光波纹与林间萤火。*

<div align="center">
  <img width="864" src="./assets/scene-sakura-lake.svg" alt="樱月星湖 — 3 秒动态预览" />
</div>

### 3. 松林篝火（Pine Campfire）
*层叠松林环抱静谧星空林间空地，石圈木柴燃起四层跃动像素火焰，暖橘火光在草地与树干上轻柔呼吸，火星与薄烟袅袅升腾，林间萤火虫微光浮动。*

<div align="center">
  <img width="864" src="./assets/scene-forest-campfire.svg" alt="松林篝火 — 3 秒动态预览" />
</div>

### 4. 银月荧湖（Silver Tide）
*忧郁清冷的午夜深蓝天幕，薄云轻掩银白明月，宽阔夜湖倒映出细长银白月光柱，岸边翻涌着发光的**荧光蓝**生物荧光海浪与银色微尘。*

<div align="center">
  <img width="864" src="./assets/scene-silver-tide.svg" alt="银月荧湖 — 3 秒动态预览" />
</div>

### 5. 雨夜微光（Rainy Night）
*绵绵阴雨笼罩静谧夜色，远处屋檐透出温暖书房窗灯与雾中路灯，前后景视差斜雨滑落，湿润地面映出晃动暖光倒影与轻柔扩散的雨滴涟漪。*

<div align="center">
  <img width="864" src="./assets/scene-rainy-night.svg" alt="雨夜微光 — 3 秒动态预览" />
</div>

---

## 🐱 五只像素小猫与全部动作

按 **`K`** 循环切换 **5 只像素小猫**——3 只经典花色（**三花**、**黑猫**、**橘猫**）与 2 只限定特效猫（**幽灵**：荧光青绿描边 + 半透明暗青躯体 + 飘动鬼火；**樱花**：耳畔 3×3 樱花 + 飘落樱瓣）。

下方单图完整拆解了 **全部 5 只小猫 × 11 套生态动作**（静坐、猫步、奔跑、舔爪、伸懒腰、打哈欠、蜷睡、欢跳、伏低潜行、飞扑小虫、仰望）：

<div align="center">
  <img width="100%" src="./assets/cats-showcase.svg" alt="全部 5 只小猫 × 11 套动作完整拆解" />
</div>

> **提示：** 在 **Kitty** 等支持 Kitty Graphics Protocol 的终端中，小猫与收起态磨砂玻璃耳标采用 `z=1` 硬件合成真透明 RGBA 渲染（零黑边、不遮挡动态背景）；在其余真彩终端中会自动回退为半块像素渲染。

---

## 🚀 快速开始

### 方式一：通过 pnpm / npm 全局安装（发布到 npm 后）

```bash
# 使用 pnpm 全局安装
pnpm add -g luma-tui

# 或使用 npm 全局安装
npm install -g luma-tui

# 安装完成后，在任意终端直接输入即可唤出
luma
```

### 方式二：从本地源码构建并安装 `luma` 命令

```bash
git clone <你的仓库地址> luma
cd luma
pnpm install
pnpm build

# 链接全局 `luma` 命令到 PATH
ln -sf "$(pwd)/bin/luma.mjs" ~/.local/bin/luma

# 在任意目录直接运行
luma
```

> **推荐终端环境：** [Kitty](https://sw.kovidgoyal.net/kitty/)（或任意 Truecolor 终端）搭配 **Maple Mono NF CN** 等 Nerd Font 字体，可获得最精致的线性轮廓图标与高清小猫体验。

---

## 🧭 核心功能说明

| 功能模块 | 说明 |
| --- | --- |
| **双专注模式（`M`）** | **专注模式**（自定义倒计时分钟数，到点响铃并提示）与 **心流模式**（无上限正向计时，选择心流模式时自动隐藏时长行）。 |
| **6 框位侧边抽屉（`Tab`）** | 收起时化作左侧抗锯齿磨砂玻璃耳标（`›`），显示 6 个框位状态圆点并在后台倒计时完成时亮起薄荷绿呼吸光晕；展开后以紧致圆角卡片呈现 6 框位、12 款分类图标与底部整齐的 `2×2` 操作说明。 |
| **逐行聚焦表单（`N` / `Enter`）** | 新建或编辑框位时，`↑↓ / Tab` 切换当前聚焦行，`←→` 仅调整当前行选项，避免误改其他字段。 |
| **防误触保护** | 完成（`C`）、重置（`X`）、删除（`D`）仅在展开侧边抽屉后生效，专注途中不怕误按。 |
| **内置提示音（`A`）** | 4 套零外部音频依赖的合成铃音（晶莹铃音 / 暖木马林巴 / 空灵风铃 / 极简脉冲）及静音，上下切换即时试听。 |
| **复盘与防丢（`S`）** | 每 10 秒自动持久化至 `~/.luma/data.json`，记录今日/本周专注时长、连续天数、分类占比与最近会话，中断后按 `R` 即可一键续接。 |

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

[MIT](./LICENSE) © 2026 Luma Contributors
