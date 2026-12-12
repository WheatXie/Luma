package core

import "fmt"

// StarterMessages holds localized names for the default starter timer slots.
type StarterMessages struct {
	Study       string
	Development string
}

// DockMessages holds localized labels for the bottom dock controls.
type DockMessages struct {
	Start  string
	Pause  string
	Resume string
	Drawer string
	Slots  string
	Mode   string
	Scene  string
	Cat    string
	Sound  string
	Stats  string
	Help   string
	Quit   string
}

// DrawerMessages holds localized labels for the timer drawer panel.
type DrawerMessages struct {
	Title       string
	Close       string
	EditKey     string
	EditLabel   string
	DoneKey     string
	DoneLabel   string
	ResetKey    string
	ResetLabel  string
	DeleteKey   string
	DeleteLabel string
}

// FormsMessages holds localized labels and hints for slot and mode editor forms.
type FormsMessages struct {
	SlotTitle       func(number int) string
	ModeTitle       string
	Name            string
	Mode            string
	Length          string
	Icon            string
	FlowHint        string
	FlowDescription string
	SaveKeys        string
	ApplyKeys       string
	FlowKeys        string
	CompactKeys     string
}

// StatsMessages holds localized labels and formatters for the analytics overlay.
type StatsMessages struct {
	Title        string
	Week         string
	Streak       string
	ByIcon       string
	Recent       string
	Completed    func(count int) string
	Average      func(duration string) string
	Days         func(count int) string
	Goal         func(pct int) string
	NoEntries    string
	FirstSession string
	Close        string
}

// SoundMessages holds localized labels for the chime picker overlay.
type SoundMessages struct {
	Title       string
	Selected    string
	Keys        string
	CompactKeys string
}

// HelpMessages holds localized labels for the keyboard shortcuts overlay.
type HelpMessages struct {
	Title     string
	Run       string
	Resume    string
	Drawer    string
	Slots     string
	Edit      string
	Mode      string
	Scene     string
	Cat       string
	Sound     string
	Language  string
	StatsQuit string
	Actions   string
	Close     string
}

// Messages holds all localized UI strings and formatters for a language.
type Messages struct {
	LanguageName string
	LanguageKey  string
	Empty        string
	Unnamed      string
	Timer        string
	Today        string
	Reset        string
	Deleted      string
	KeepOneTimer string
	Done         func(name string) string
	ResumeHint   string
	StartHint    string
	Resize       string
	Starter      StarterMessages
	Scenes       map[SceneID]string
	Coats        map[CatCoat]string
	Modes        map[TimerMode]string
	ModeTags     map[TimerMode]string
	Chimes       map[ChimeID]string
	Emblems      map[EmblemID]string
	Weekdays     [7]string
	Dock         DockMessages
	Drawer       DrawerMessages
	Forms        FormsMessages
	Stats        StatsMessages
	Sound        SoundMessages
	Help         HelpMessages
}

var zhMessages = Messages{
	LanguageName: "简体中文",
	LanguageKey:  "English",
	Empty:        "空位",
	Unnamed:      "未命名",
	Timer:        "计时器",
	Today:        "今日",
	Reset:        "⟲ 已重置",
	Deleted:      "已删除计时器",
	KeepOneTimer: "至少保留 1 个计时器",
	Done:         func(name string) string { return fmt.Sprintf("%s 完成!", name) },
	ResumeHint:   "按 R 续接",
	StartHint:    "Space 开始 · Tab 抽屉 · M 模式",
	Resize:       "请放大终端 · Esc 关闭",
	Starter: StarterMessages{
		Study:       "学习",
		Development: "开发",
	},
	Scenes: map[SceneID]string{
		ScenePlanet:         "星海蓝球",
		SceneSakuraLake:     "樱月星湖",
		SceneForestCampfire: "松林篝火",
		SceneSilverTide:     "银月荧湖",
		SceneRainyNight:     "雨夜微光",
	},
	Coats: map[CatCoat]string{
		CatCoatCalico: "三花",
		CatCoatVoid:   "黑猫",
		CatCoatGinger: "橘猫",
		CatCoatGhost:  "幽灵",
		CatCoatSakura: "樱花",
	},
	Modes: map[TimerMode]string{
		TimerModeCountdown: "专注模式",
		TimerModeFlow:      "心流模式",
	},
	ModeTags: map[TimerMode]string{
		TimerModeCountdown: "专注",
		TimerModeFlow:      "心流",
	},
	Chimes: map[ChimeID]string{
		ChimeCrystal: "晶莹铃音",
		ChimeMarimba: "暖木马林巴",
		ChimeChime:   "空灵风铃",
		ChimePulse:   "极简脉冲",
		ChimeMute:    "静音",
	},
	Emblems: map[EmblemID]string{
		EmblemLotus:    "阅读",
		EmblemDiamond:  "代码",
		EmblemPinwheel: "思考",
		EmblemRings:    "创作",
		EmblemSunburst: "冲刺",
		EmblemClover:   "成长",
		EmblemPrism:    "攻坚",
		EmblemCrescent: "夜读",
		EmblemRipple:   "灵感",
		EmblemBloom:    "项目",
		EmblemStar:     "复盘",
		EmblemOrbit:    "伴学",
	},
	Weekdays: [7]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"},
	Dock: DockMessages{
		Start:  "开始",
		Pause:  "暂停",
		Resume: "续接",
		Drawer: "抽屉",
		Slots:  "框位",
		Mode:   "模式",
		Scene:  "场景",
		Cat:    "猫色",
		Sound:  "音效",
		Stats:  "复盘",
		Help:   "帮助",
		Quit:   "退出",
	},
	Drawer: DrawerMessages{
		Title:       "计时器",
		Close:       "Tab 收起",
		EditKey:     "Enter",
		EditLabel:   "编辑",
		DoneKey:     "C",
		DoneLabel:   "完成",
		ResetKey:    "X",
		ResetLabel:  "重置",
		DeleteKey:   "D",
		DeleteLabel: "删除",
	},
	Forms: FormsMessages{
		SlotTitle:       func(number int) string { return fmt.Sprintf("框位 %d", number) },
		ModeTitle:       "模式设置",
		Name:            "名称",
		Mode:            "模式",
		Length:          "时长",
		Icon:            "图标",
		FlowHint:        "正向计时",
		FlowDescription: "正向自由计时，无时长上限",
		SaveKeys:        "↑↓ / Tab 切换行 · ←→ 选择 · Enter 保存 · Esc 取消",
		ApplyKeys:       "↑↓ / Tab 切换行 · ←→ 选择 · Enter 应用 · Esc 取消",
		FlowKeys:        "←→ 切换模式 · Enter 应用 · Esc 取消",
		CompactKeys:     "↑↓ Tab · ←→ · Enter · Esc",
	},
	Stats: StatsMessages{
		Title:        "数据复盘",
		Week:         "本周",
		Streak:       "连续",
		ByIcon:       "分布",
		Recent:       "最近",
		Completed:    func(count int) string { return fmt.Sprintf("%d 次完成", count) },
		Average:      func(duration string) string { return fmt.Sprintf("日均 %s", duration) },
		Days:         func(count int) string { return fmt.Sprintf("%d 天", count) },
		Goal:         func(pct int) string { return fmt.Sprintf("目标 %d%%", pct) },
		NoEntries:    "暂无记录",
		FirstSession: "Space 开始第一段",
		Close:        "S / Esc 关闭",
	},
	Sound: SoundMessages{
		Title:       "提示音效",
		Selected:    "已选",
		Keys:        "↑↓ 切换试听 · Enter / Esc 确定",
		CompactKeys: "↑↓ 试听 · Esc 关闭",
	},
	Help: HelpMessages{
		Title:     "快捷键",
		Run:       "开始 / 暂停",
		Resume:    "续接上次",
		Drawer:    "展开 / 收起抽屉",
		Slots:     "切换框位",
		Edit:      "编辑 / 新建框位",
		Mode:      "模式与时长",
		Scene:     "切换像素场景",
		Cat:       "切换小猫毛色",
		Sound:     "设置提示音效",
		Language:  "Switch to English",
		StatsQuit: "复盘 / 保存退出",
		Actions:   "完成 / 重置 / 删除",
		Close:     "? / Esc 关闭",
	},
}

var enMessages = Messages{
	LanguageName: "English",
	LanguageKey:  "Chinese",
	Empty:        "Empty",
	Unnamed:      "Untitled",
	Timer:        "Timer",
	Today:        "Today",
	Reset:        "Timer reset",
	Deleted:      "Timer deleted",
	KeepOneTimer: "Keep at least one timer",
	Done:         func(name string) string { return fmt.Sprintf("%s completed", name) },
	ResumeHint:   "Press R to resume",
	StartHint:    "Space Start · Tab Timers · M Mode",
	Resize:       "Enlarge window · Esc to close",
	Starter: StarterMessages{
		Study:       "Study",
		Development: "Coding",
	},
	Scenes: map[SceneID]string{
		ScenePlanet:         "Blue Planet",
		SceneSakuraLake:     "Sakura Lake",
		SceneForestCampfire: "Pine Campfire",
		SceneSilverTide:     "Silver Tide",
		SceneRainyNight:     "Rainy Night",
	},
	Coats: map[CatCoat]string{
		CatCoatCalico: "Calico",
		CatCoatVoid:   "Black",
		CatCoatGinger: "Ginger",
		CatCoatGhost:  "Ghost",
		CatCoatSakura: "Sakura",
	},
	Modes: map[TimerMode]string{
		TimerModeCountdown: "Focus",
		TimerModeFlow:      "Flow",
	},
	ModeTags: map[TimerMode]string{
		TimerModeCountdown: "Focus",
		TimerModeFlow:      "Flow",
	},
	Chimes: map[ChimeID]string{
		ChimeCrystal: "Crystal",
		ChimeMarimba: "Marimba",
		ChimeChime:   "Wind Chime",
		ChimePulse:   "Pulse",
		ChimeMute:    "Mute",
	},
	Emblems: map[EmblemID]string{
		EmblemLotus:    "Read",
		EmblemDiamond:  "Code",
		EmblemPinwheel: "Think",
		EmblemRings:    "Create",
		EmblemSunburst: "Sprint",
		EmblemClover:   "Grow",
		EmblemPrism:    "Deep",
		EmblemCrescent: "Night",
		EmblemRipple:   "Ideas",
		EmblemBloom:    "Project",
		EmblemStar:     "Review",
		EmblemOrbit:    "Study",
	},
	Weekdays: [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
	Dock: DockMessages{
		Start:  "Start",
		Pause:  "Pause",
		Resume: "Resume",
		Drawer: "Timers",
		Slots:  "Slots",
		Mode:   "Mode",
		Scene:  "Scene",
		Cat:    "Cat",
		Sound:  "Sound",
		Stats:  "Stats",
		Help:   "Help",
		Quit:   "Quit",
	},
	Drawer: DrawerMessages{
		Title:       "Timers",
		Close:       "Tab Close",
		EditKey:     "Enter",
		EditLabel:   "Edit",
		DoneKey:     "C",
		DoneLabel:   "Done",
		ResetKey:    "X",
		ResetLabel:  "Reset",
		DeleteKey:   "D",
		DeleteLabel: "Delete",
	},
	Forms: FormsMessages{
		SlotTitle:       func(number int) string { return fmt.Sprintf("Timer %d", number) },
		ModeTitle:       "Timer Mode",
		Name:            "Name",
		Mode:            "Mode",
		Length:          "Time",
		Icon:            "Icon",
		FlowHint:        "Count up",
		FlowDescription: "Count up with no time limit",
		SaveKeys:        "↑↓ / Tab Move · ←→ Change · Enter Save · Esc Cancel",
		ApplyKeys:       "↑↓ / Tab Move · ←→ Change · Enter Apply · Esc Cancel",
		FlowKeys:        "←→ Change mode · Enter Apply · Esc Cancel",
		CompactKeys:     "↑↓ Tab · ←→ · Enter · Esc",
	},
	Stats: StatsMessages{
		Title:     "Focus Stats",
		Week:      "Week",
		Streak:    "Streak",
		ByIcon:    "By icon",
		Recent:    "Recent",
		Completed: func(count int) string { return fmt.Sprintf("%d done", count) },
		Average:   func(duration string) string { return fmt.Sprintf("Avg %s", duration) },
		Days: func(count int) string {
			if count == 1 {
				return "1 day"
			}
			return fmt.Sprintf("%d days", count)
		},
		Goal:         func(pct int) string { return fmt.Sprintf("Goal %d%%", pct) },
		NoEntries:    "No sessions",
		FirstSession: "Space to start",
		Close:        "S / Esc Close",
	},
	Sound: SoundMessages{
		Title:       "Timer Sound",
		Selected:    "Selected",
		Keys:        "↑↓ Preview · Enter / Esc Close",
		CompactKeys: "↑↓ Preview · Esc Close",
	},
	Help: HelpMessages{
		Title:     "Keyboard Shortcuts",
		Run:       "Start / pause",
		Resume:    "Resume last timer",
		Drawer:    "Open / close timers",
		Slots:     "Select a timer",
		Edit:      "Edit / add timer",
		Mode:      "Mode and duration",
		Scene:     "Change scene",
		Cat:       "Change cat coat",
		Sound:     "Choose timer sound",
		Language:  "Switch to Chinese",
		StatsQuit: "Stats / quit",
		Actions:   "Done / reset / delete",
		Close:     "? / Esc Close",
	},
}

// GetMessages returns the read-only localized message table for language ("en" or "zh").
func GetMessages(language Language) *Messages {
	if language == LanguageEn {
		return &enMessages
	}
	return &zhMessages
}

// TimerName returns the localized display name of slot, resolving starter names dynamically.
func TimerName(slot *TimerSlot, messages *Messages) string {
	if slot == nil {
		return ""
	}
	if messages != nil {
		switch slot.StarterName {
		case StarterStudy:
			return messages.Starter.Study
		case StarterDevelopment:
			return messages.Starter.Development
		}
	}
	return slot.Name
}
