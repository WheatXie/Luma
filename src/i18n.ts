import type { Language, TimerSlot } from "./types.ts";

const zh = {
  languageName: "简体中文",
  languageKey: "English",
  empty: "空位",
  unnamed: "未命名",
  timer: "计时器",
  today: "今日",
  reset: "⟲ 已重置",
  deleted: "已删除计时器",
  keepOneTimer: "至少保留 1 个计时器",
  done: (name: string) => `${name} 完成!`,
  resumeHint: "按 R 续接",
  startHint: "Space 开始 · Tab 抽屉 · M 模式",
  resize: "请放大终端 · Esc 关闭",
  starter: { study: "学习", development: "开发" },
  scenes: { planet: "星海蓝球", sakura_lake: "樱月星湖" },
  coats: { calico: "三花", void: "黑猫", ginger: "橘猫", ghost: "幽灵", sakura: "樱花" },
  modes: { countdown: "专注模式", flow: "心流模式" },
  modeTags: { countdown: "专注", flow: "心流" },
  chimes: { crystal: "晶莹铃音", marimba: "暖木马林巴", chime: "空灵风铃", pulse: "极简脉冲", mute: "静音" },
  emblems: {
    lotus: "阅读", diamond: "代码", pinwheel: "思考", rings: "创作",
    sunburst: "冲刺", clover: "成长", prism: "攻坚", crescent: "夜读",
    ripple: "灵感", bloom: "项目", star: "复盘", orbit: "伴学",
  },
  weekdays: ["周日", "周一", "周二", "周三", "周四", "周五", "周六"],
  dock: {
    start: "开始", pause: "暂停", resume: "续接", drawer: "抽屉", slots: "框位",
    mode: "模式", scene: "场景", cat: "猫色", sound: "音效", stats: "复盘", help: "帮助", quit: "退出",
  },
  drawer: { title: "计时器", close: "Tab 收起", actions: "C 完成 X 重置 D 删除", actionsShort: "C完成 X重置 D删除", edit: "Enter 编辑" },
  forms: {
    slotTitle: (number: number) => `框位 ${number}`,
    modeTitle: "模式设置",
    name: "名称",
    mode: "模式",
    length: "时长",
    icon: "图标",
    flowHint: "正向计时",
    flowDescription: "正向自由计时，无时长上限",
    saveKeys: "↑↓ / Tab 切换行 · ←→ 选择 · Enter 保存 · Esc 取消",
    applyKeys: "↑↓ / Tab 切换行 · ←→ 选择 · Enter 应用 · Esc 取消",
    flowKeys: "←→ 切换模式 · Enter 应用 · Esc 取消",
    compactKeys: "↑↓ Tab · ←→ · Enter · Esc",
  },
  stats: {
    title: "数据复盘", week: "本周", streak: "连续", byIcon: "分布", recent: "最近",
    completed: (count: number) => `${count} 次完成`,
    average: (duration: string) => `日均 ${duration}`,
    days: (count: number) => `${count} 天`,
    goal: (pct: number) => `目标 ${pct}%`,
    noEntries: "暂无记录", firstSession: "Space 开始第一段", close: "S / Esc 关闭",
  },
  sound: { title: "提示音效", selected: "已选", keys: "↑↓ 切换试听 · Enter / Esc 确定", compactKeys: "↑↓ 试听 · Esc 关闭" },
  help: {
    title: "快捷键", run: "开始 / 暂停", resume: "续接上次", drawer: "展开 / 收起抽屉",
    slots: "切换框位", edit: "编辑 / 新建框位", mode: "模式与时长", scene: "切换像素场景",
    cat: "切换小猫毛色", sound: "设置提示音效", language: "Switch to English", statsQuit: "复盘 / 保存退出",
    actions: "完成 / 重置 / 删除", close: "? / Esc 关闭",
  },
};

export type Messages = typeof zh;

const en: Messages = {
  languageName: "English",
  languageKey: "Chinese",
  empty: "Empty",
  unnamed: "Untitled",
  timer: "Timer",
  today: "Today",
  reset: "Timer reset",
  deleted: "Timer deleted",
  keepOneTimer: "Keep at least one timer",
  done: (name) => `${name} completed`,
  resumeHint: "Press R to resume",
  startHint: "Space Start · Tab Timers · M Mode",
  resize: "Enlarge window · Esc to close",
  starter: { study: "Study", development: "Coding" },
  scenes: { planet: "Blue Planet", sakura_lake: "Sakura Lake" },
  coats: { calico: "Calico", void: "Black", ginger: "Ginger", ghost: "Ghost", sakura: "Sakura" },
  modes: { countdown: "Focus", flow: "Flow" },
  modeTags: { countdown: "Focus", flow: "Flow" },
  chimes: { crystal: "Crystal", marimba: "Marimba", chime: "Wind Chime", pulse: "Pulse", mute: "Mute" },
  emblems: {
    lotus: "Read", diamond: "Code", pinwheel: "Think", rings: "Create",
    sunburst: "Sprint", clover: "Grow", prism: "Deep", crescent: "Night",
    ripple: "Ideas", bloom: "Project", star: "Review", orbit: "Study",
  },
  weekdays: ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"],
  dock: {
    start: "Start", pause: "Pause", resume: "Resume", drawer: "Timers", slots: "Slots",
    mode: "Mode", scene: "Scene", cat: "Cat", sound: "Sound", stats: "Stats", help: "Help", quit: "Quit",
  },
  drawer: { title: "Timers", close: "Tab Close", actions: "C Done X Reset D Delete", actionsShort: "C Done X Reset D Del", edit: "Enter Edit" },
  forms: {
    slotTitle: (number) => `Timer ${number}`,
    modeTitle: "Timer Mode",
    name: "Name",
    mode: "Mode",
    length: "Time",
    icon: "Icon",
    flowHint: "Count up",
    flowDescription: "Count up with no time limit",
    saveKeys: "↑↓ / Tab Move · ←→ Change · Enter Save · Esc Cancel",
    applyKeys: "↑↓ / Tab Move · ←→ Change · Enter Apply · Esc Cancel",
    flowKeys: "←→ Change mode · Enter Apply · Esc Cancel",
    compactKeys: "↑↓ Tab · ←→ · Enter · Esc",
  },
  stats: {
    title: "Focus Stats", week: "Week", streak: "Streak", byIcon: "By icon", recent: "Recent",
    completed: (count) => `${count} done`,
    average: (duration) => `Avg ${duration}`,
    days: (count) => `${count} ${count === 1 ? "day" : "days"}`,
    goal: (pct) => `Goal ${pct}%`,
    noEntries: "No sessions", firstSession: "Space to start", close: "S / Esc Close",
  },
  sound: { title: "Timer Sound", selected: "Selected", keys: "↑↓ Preview · Enter / Esc Close", compactKeys: "↑↓ Preview · Esc Close" },
  help: {
    title: "Keyboard Shortcuts", run: "Start / pause", resume: "Resume last timer", drawer: "Open / close timers",
    slots: "Select a timer", edit: "Edit / add timer", mode: "Mode and duration", scene: "Change scene",
    cat: "Change cat coat", sound: "Choose timer sound", language: "Switch to Chinese", statsQuit: "Stats / quit",
    actions: "Done / reset / delete", close: "? / Esc Close",
  },
};

export function getMessages(language: Language): Messages {
  return language === "en" ? en : zh;
}

export function timerName(slot: TimerSlot, messages: Messages): string {
  return slot.starterName ? messages.starter[slot.starterName] : slot.name;
}
