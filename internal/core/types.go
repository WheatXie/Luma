// Package core provides shared domain models, i18n messages, icon metadata,
// PCM WAV chime synthesis/playback, atomic JSON persistence, CJK text metrics,
// and the concurrent 6-slot focus timer engine for Luma.
package core

// Language is a UI language identifier ("zh" or "en").
type Language = string

const (
	LanguageZh Language = "zh"
	LanguageEn Language = "en"
)

// TimerMode is the timer counting mode ("flow" or "countdown").
type TimerMode = string

const (
	TimerModeFlow      TimerMode = "flow"
	TimerModeCountdown TimerMode = "countdown"
)

// TimerStatus is the lifecycle state of a timer slot.
type TimerStatus = string

const (
	TimerStatusIdle      TimerStatus = "idle"
	TimerStatusRunning   TimerStatus = "running"
	TimerStatusPaused    TimerStatus = "paused"
	TimerStatusCompleted TimerStatus = "completed"
)

// SceneID identifies a background pixel-art scene.
type SceneID = string

const (
	ScenePlanet         SceneID = "planet"
	SceneSakuraLake     SceneID = "sakura_lake"
	SceneForestCampfire SceneID = "forest_campfire"
	SceneSilverTide     SceneID = "silver_tide"
	SceneRainyNight     SceneID = "rainy_night"
)

// CatCoat identifies a pixel cat coat palette.
type CatCoat = string

const (
	CatCoatCalico CatCoat = "calico"
	CatCoatVoid   CatCoat = "void"
	CatCoatGinger CatCoat = "ginger"
	CatCoatGhost  CatCoat = "ghost"
	CatCoatSakura CatCoat = "sakura"
)

// CatAction identifies an animation action for the pixel cat.
type CatAction = string

const (
	CatActionSitIdle     CatAction = "sit_idle"
	CatActionGroomPaw    CatAction = "groom_paw"
	CatActionWalkLeft    CatAction = "walk_left"
	CatActionWalkRight   CatAction = "walk_right"
	CatActionRunLeft     CatAction = "run_left"
	CatActionRunRight    CatAction = "run_right"
	CatActionStretch     CatAction = "stretch"
	CatActionYawn        CatAction = "yawn"
	CatActionSleepCurl   CatAction = "sleep_curl"
	CatActionSleepLoaf   CatAction = "sleep_loaf"
	CatActionHappyHop    CatAction = "happy_hop"
	CatActionCrouchStalk CatAction = "crouch_stalk"
	CatActionPounceBug   CatAction = "pounce_bug"
	CatActionLookUp      CatAction = "look_up"
)

// ChimeID identifies a completion chime preset.
type ChimeID = string

const (
	ChimeCrystal ChimeID = "crystal"
	ChimeMarimba ChimeID = "marimba"
	ChimeChime   ChimeID = "chime"
	ChimePulse   ChimeID = "pulse"
	ChimeMute    ChimeID = "mute"
)

// EmblemID identifies a timer category emblem icon.
type EmblemID = string

const (
	EmblemLotus    EmblemID = "lotus"
	EmblemDiamond  EmblemID = "diamond"
	EmblemPinwheel EmblemID = "pinwheel"
	EmblemRings    EmblemID = "rings"
	EmblemSunburst EmblemID = "sunburst"
	EmblemClover   EmblemID = "clover"
	EmblemPrism    EmblemID = "prism"
	EmblemCrescent EmblemID = "crescent"
	EmblemRipple   EmblemID = "ripple"
	EmblemBloom    EmblemID = "bloom"
	EmblemStar     EmblemID = "star"
	EmblemOrbit    EmblemID = "orbit"
)

// AccentKey identifies a semantic accent palette color.
type AccentKey = string

const (
	AccentPink     AccentKey = "pink"
	AccentPeach    AccentKey = "peach"
	AccentAmber    AccentKey = "amber"
	AccentMint     AccentKey = "mint"
	AccentTeal     AccentKey = "teal"
	AccentSky      AccentKey = "sky"
	AccentLavender AccentKey = "lavender"
	AccentRose     AccentKey = "rose"
)

// StarterName identifies a localized default starter timer name.
type StarterName = string

const (
	StarterStudy       StarterName = "study"
	StarterDevelopment StarterName = "development"
)

// TimerSlot holds the state and metadata of one of the 6 concurrent timer slots.
type TimerSlot struct {
	ID                  string      `json:"id"`
	SlotIndex           int         `json:"slotIndex"` // 0..5
	Name                string      `json:"name"`
	StarterName         StarterName `json:"starterName,omitempty"`
	Emblem              EmblemID    `json:"emblem"`
	Accent              AccentKey   `json:"accent"`
	Mode                TimerMode   `json:"mode"`
	TargetSeconds       float64     `json:"targetSeconds"`
	ElapsedSeconds      float64     `json:"elapsedSeconds"`
	TotalFocusedSeconds float64     `json:"totalFocusedSeconds"`
	Status              TimerStatus `json:"status"`
	ActiveSessionID     *string     `json:"activeSessionId"`
	UpdatedAt           int64       `json:"updatedAt"`
	CreatedAt           int64       `json:"createdAt"`
	WasInterrupted      bool        `json:"wasInterrupted,omitempty"`
}

// SessionRecord records a completed or live focus session.
type SessionRecord struct {
	ID              string    `json:"id"`
	SlotIndex       int       `json:"slotIndex"`
	TimerID         string    `json:"timerId"`
	TimerName       string    `json:"timerName"`
	Emblem          EmblemID  `json:"emblem"`
	Accent          AccentKey `json:"accent"`
	Mode            TimerMode `json:"mode"`
	StartedAt       int64     `json:"startedAt"`
	EndedAt         int64     `json:"endedAt"`
	DurationSeconds float64   `json:"durationSeconds"`
	Completed       bool      `json:"completed"`
	DateStr         string    `json:"dateStr"` // YYYY-MM-DD local
	Hour            int       `json:"hour"`    // 0..23 local
}

// Preferences holds persisted user preferences.
type Preferences struct {
	Language         Language `json:"language"`
	Scene            SceneID  `json:"scene"`
	CatCoat          CatCoat  `json:"catCoat"`
	Chime            ChimeID  `json:"chime"`
	ActiveSlot       int      `json:"activeSlot"` // 0..5
	DrawerOpen       bool     `json:"drawerOpen"`
	DailyGoalMinutes int      `json:"dailyGoalMinutes"`
	SeenHint         bool     `json:"seenHint"`
}

// PersistedData is the top-level JSON document saved to disk.
type PersistedData struct {
	Version     int             `json:"version"`
	SavedAt     int64           `json:"savedAt"`
	Preferences Preferences     `json:"preferences"`
	Slots       []*TimerSlot    `json:"slots"` // fixed length 6
	Sessions    []SessionRecord `json:"sessions"`
}

// DaySummary summarizes focus activity for a single calendar day.
type DaySummary struct {
	DateStr  string  `json:"dateStr"`
	Weekday  string  `json:"weekday"`
	Seconds  float64 `json:"seconds"`
	Sessions int     `json:"sessions"`
}

// EmblemSummary summarizes focus time attributed to a category emblem.
type EmblemSummary struct {
	Emblem  EmblemID  `json:"emblem"`
	Label   string    `json:"label"`
	Accent  AccentKey `json:"accent"`
	Seconds float64   `json:"seconds"`
	Ratio   float64   `json:"ratio"`
}

// AnalyticsSummary holds aggregated focus statistics across history and live sessions.
type AnalyticsSummary struct {
	TodaySeconds        float64         `json:"todaySeconds"`
	TodaySessions       int             `json:"todaySessions"`
	TodayCompletedCount int             `json:"todayCompletedCount"`
	WeekSeconds         float64         `json:"weekSeconds"`
	PrevWeekSeconds     float64         `json:"prevWeekSeconds"`
	WeekAvgSeconds      float64         `json:"weekAvgSeconds"`
	StreakDays          int             `json:"streakDays"`
	HourlySeconds       []float64       `json:"hourlySeconds"`
	WeeklyDays          []DaySummary    `json:"weeklyDays"`
	Emblems             []EmblemSummary `json:"emblems"`
	RecentSessions      []SessionRecord `json:"recentSessions"`
}
