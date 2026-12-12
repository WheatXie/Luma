<div align="center">

<a name="readme-top"></a>

<img width="920" src="https://raw.githubusercontent.com/WheatXie/Luma/main/assets/hero-banner.svg" alt="Luma — Let time glow." />

<h1>✦ L U M A ✦</h1>

<p><strong>Luma — A little universe for your time.</strong><br/>
一款基于原生 Go 与 Charm Ultraviolet 构建、内置零分配 TrueColor 差分写入器，把像素艺术动态场景、灵动小猫伴侣与多任务专注计时融进终端的桌面级 TUI 时钟。</p>

<p>
  <a href="https://github.com/WheatXie/Luma/blob/main/README.md">English</a> ·
  <strong>简体中文</strong> ·
  <a href="#-五套像素动态场景">动态场景</a> ·
  <a href="#-五只像素小猫与全部动作">小猫伴侣</a> ·
  <a href="#-快速开始">快速开始</a> ·
  <a href="#-快捷键一览">快捷键</a>
</p>

<p>
  <a href="https://github.com/WheatXie/Luma/releases"><img src="https://img.shields.io/github/v/release/WheatXie/Luma?style=flat-square&logo=github&logoColor=8ad6ff&color=8ad6ff&labelColor=181826" alt="最新版本" /></a>
  <img src="https://img.shields.io/badge/runtime-Go%20%2B%20Ultraviolet-ff9ec8?style=flat-square&labelColor=181826" alt="Go + Ultraviolet" />
  <img src="https://img.shields.io/badge/theme-Catppuccin%20Mocha-d6b6ff?style=flat-square&labelColor=181826" alt="Catppuccin Mocha" />
  <img src="https://img.shields.io/badge/CLI-luma-a6f6c8?style=flat-square&labelColor=181826" alt="CLI luma" />
  <a href="https://github.com/WheatXie/Luma/blob/main/LICENSE"><img src="https://img.shields.io/badge/license-MIT-ffe696?style=flat-square&labelColor=181826" alt="MIT License" /></a>
</p>

</div>

---

## ✨ 功能特性

面向编码、学习、阅读与深度工作场景，Luma 直接在终端内提供完整的个人专注计时体验：

- **专注与心流双模式（`M`）** — 支持自定义分钟数的**专注模式**（倒计时到点响铃提醒），以及无时长上限的**心流模式**（正向累计计时，切换为心流时自动隐藏时长设置行）。
- **原生 Go + Ultraviolet 渲染** — 由 [Charm Ultraviolet](https://github.com/charmbracelet/ultraviolet) 负责终端 I/O，24-bit TrueColor 差分写入器只重绘发生变化的单元格，稳态零堆分配，让动态场景与小猫保持顺滑且输出量极小。
- **6 框位可收起侧边抽屉（`Tab` / `1–6`）** — 最多同时维护 6 个独立计时任务，配备 12 款线性轮廓分类图标；收起后化作左侧磨砂玻璃耳标（`›`），后台倒计时完成时亮起薄荷绿呼吸光晕；完成/重置/删除（`C` / `X` / `D`）仅在展开抽屉后生效，避免误触。
- **逐行聚焦表单（`N` / `Enter`）** — 新建与编辑框位时通过 `↑↓` / `Tab` 逐行聚焦，`←→` 仅修改当前聚焦项，交互清晰顺手。
- **5 套纯半块高清像素场景（`B`）** — 全程 `▀` 半块像素 + Bayer 4×4 抖动与粒子特效，每套场景配备专属启停双态时钟色调，按 `Space` 启停时触发场景粒子爆发。
- **5 只动态像素小猫（`K`）** — 3 只经典毛色（三花、黑猫、橘猫）与 2 只特效毛色（荧光青绿描边+鬼火的幽灵猫、耳畔樱花+落瓣的樱花猫），涵盖 11 套连贯动作；在 Kitty 中采用 `z=1` 真透明 RGBA 硬件合成渲染，无黑边不遮挡背景。
- **4 套内置合成铃音（`A`）** — 纯 Go 实时合成 PCM WAV（晶莹铃音、暖木马林巴、空灵风铃、极简脉冲及静音），无需外部音频依赖，上下切换即时试听。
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

### 从 GitHub Releases 安装（推荐）

Luma **v2.0.0** 以原生 Go 二进制发布。下载对应平台的压缩包，解压后将 `luma` 放入 `PATH`：

```bash
# macOS Apple 芯片（darwin/arm64）
curl -LO https://github.com/WheatXie/Luma/releases/download/v2.0.0/luma_2.0.0_darwin_arm64.tar.gz
tar -xzf luma_2.0.0_darwin_arm64.tar.gz luma
mkdir -p "$HOME/.local/bin"
mv luma "$HOME/.local/bin/"
export PATH="$HOME/.local/bin:$PATH"
luma
```

发布包覆盖 macOS、Linux 与 Windows 的 `amd64` 和 `arm64`：

- `luma_2.0.0_{darwin,linux}_{amd64,arm64}.tar.gz`
- `luma_2.0.0_windows_{amd64,arm64}.zip`（内含 `luma.exe`）

每个压缩包根目录均包含 `luma` 二进制、`README.md`、`README.zh-CN.md` 与 `LICENSE`。上面的命令只解压二进制文件，因此不会覆盖你已有的 README 或 LICENSE；Windows 下只需从 zip 中解压 `luma.exe`。请用同一 Release 中的 `SHA256SUMS` 校验下载文件的哈希。将 `PATH` 导出语句写入 shell 配置文件后，即可在任意目录直接运行 `luma`。运行 `luma -h`（`--help`）查看命令行用法，运行 `luma -v`（`--version`）显示版本号。

### 从源码本地安装

需要 **Go 1.26 或更高版本**。直接将二进制构建到 `$HOME/.local/bin`，让 `luma` 命令在任意目录可用：

```bash
git clone https://github.com/WheatXie/Luma.git
cd Luma
mkdir -p "$HOME/.local/bin"
go build -trimpath -o "$HOME/.local/bin/luma" .
export PATH="$HOME/.local/bin:$PATH"
luma
```

将上述 `export PATH=...` 写入 shell 配置文件即可永久生效。Windows 下请使用 `go build -trimpath -o luma.exe .` 构建，并运行 `.\luma.exe`。若只想临时运行、不安装二进制，可使用 `go run .`。

> **推荐终端环境：** [Kitty](https://sw.kovidgoyal.net/kitty/)（或任意 Truecolor 终端）搭配 **Maple Mono NF CN** 等 Nerd Font 字体。

---

## 💾 本地数据与安全

Luma 的专注记录只保存在本机，不需要账号、同步或网络连接。

- **数据文件：** `~/.luma/data.json`。进度每 10 秒、编辑后以及退出时原子保存。
- **旧路径兼容：** 当 `~/.luma/data.json` 不存在时，Luma 会读取 `~/.tempo/data.json`；之后的新存档统一写入 `~/.luma/data.json`。
- **路径覆盖：** 可用 `LUMA_DATA_PATH` 指定数据文件，用 `LUMA_SOUND_DIR` 指定合成 WAV 缓存目录（默认 `~/.luma/sounds`）；旧变量 `TEMPO_DATA_PATH` 与 `TEMPO_SOUND_DIR` 同样兼容。
- **不可读文件保护：** 若已有数据文件无法读取或解析，Luma 会以安全默认值启动，并在本次会话中停用自动保存（显示 `Load error · storage read-only`），确保原文件不会被覆盖。
- **原子写入：** 每次保存先写入同目录的 `*.tmp.<pid>` 临时文件，完成写入并刷新后再重命名到目标路径。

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

Luma 现已基于原生 Go，并由 [Charm Ultraviolet](https://github.com/charmbracelet/ultraviolet) 负责终端 I/O、屏幕缓冲与 Kitty 能力事件；零分配的 24-bit TrueColor 差分写入器只输出发生变化的单元格。计时、场景、小猫与界面代码均在本仓库中实现。需要 Go 1.26+；Node.js 20+ 与 pnpm 属于可选的维护者工具，仅用于打包与保留的 TypeScript 参考实现，并非 v2.0.0 的安装方式。

```bash
go run .             # 从源码运行
go build -o luma .   # 构建原生二进制
go test ./...        # 单元测试
go vet ./...         # 静态检查

pnpm start           # 等价于 `go run .`
pnpm dev             # 等价于 `go run .`
pnpm build           # 打包当前平台二进制到 dist/
pnpm build:all       # 打包全部六个平台的二进制
pnpm test            # 等价于 `go test ./...`
pnpm vet             # 等价于 `go vet ./...`
pnpm check           # vet + 测试
```

以上脚本也可通过 npm 运行，例如 `npm run build` 或 `npm test`。

### 发布压缩包

`scripts/release.sh` 会构建六个原生二进制，并将 v2.0.0 发布包与 `SHA256SUMS` 生成到 `dist/release/`：

```bash
./scripts/release.sh
```

`pnpm build:all` 会从零重建 `dist/`，因此重新运行前请先将 `dist/release/` 中的发布包复制到其他位置。

### 项目结构

Go module 为 `github.com/WheatXie/Luma`。

- **根包（`main.go`、`app.go`、`terminal.go`）** — 命令行参数、交互主循环、键盘路由、帧节奏、终端初始化、Kitty 能力探测与退出时的终端状态恢复。
- **`internal/core`** — 领域类型、6 框位计时引擎、多语言文案、图标元数据、Go 合成铃音、原子 JSON 存储与 CJK 字符宽度计算。
- **`internal/art`** — RGB/RGBA 类型、Catppuccin Mocha 调色板、Bayer 抖动、半块混合画布、粒子工具与基于 Ultraviolet 的单元格帧缓冲。
- **`internal/pet`** — 5 种毛色 × 11 套动作、半块像素回退渲染与 Kitty `z=1` RGBA 叠加层。
- **`internal/scenes`** — 星海蓝球、樱月星湖、松林篝火、银月荧湖与雨夜微光。
- **`internal/ui`** — 无缝时钟、6 框位抽屉与全部弹层。

### TypeScript 参考实现（仅用于 QA）

原始 TypeScript + OpenTUI 实现保留在 `src/` 下，仅作为 Go 移植的行为与视觉参考；它不参与 Go 运行时，也不会打包进发布二进制，只用于对照渲染、时序与交互。相关脚本保留作参考：

```bash
pnpm ts:start          # 使用 Bun 运行 TypeScript 参考实现
pnpm ts:dev            # Bun 监听模式
pnpm ts:typecheck      # TypeScript 类型检查
pnpm ts:test           # 参考实现测试
pnpm ts:readme-assets  # 重新生成 README 动画 SVG 素材
```

在具备 Bun 的情况下，`tests/parity` 可对比 TypeScript 与 Go 的场景输出（`LUMA_PARITY=1 go test ./tests/parity`）；该测试默认跳过。

---

## 📄 开源协议

[MIT](https://github.com/WheatXie/Luma/blob/main/LICENSE) © 2026 WheatXie
