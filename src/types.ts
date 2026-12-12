/** Shared domain, render, audio & storage contracts for Luma */

export type RGB = readonly [number, number, number];

export type Language = "zh" | "en";

export type TimerMode = "flow" | "countdown";

export type TimerStatus = "idle" | "running" | "paused" | "completed";

export type SceneId = "planet" | "sakura_lake" | "forest_campfire" | "silver_tide" | "rainy_night";

export type CatCoat = "calico" | "void" | "ginger" | "ghost" | "sakura";

export type CatAction =
  | "sit_idle"
  | "groom_paw"
  | "walk_left"
  | "walk_right"
  | "run_left"
  | "run_right"
  | "stretch"
  | "yawn"
  | "sleep_curl"
  | "sleep_loaf"
  | "happy_hop"
  | "crouch_stalk"
  | "pounce_bug"
  | "look_up";

export type ChimeId = "crystal" | "marimba" | "chime" | "pulse" | "mute";

export type EmblemId =
  | "lotus"
  | "diamond"
  | "pinwheel"
  | "rings"
  | "sunburst"
  | "clover"
  | "prism"
  | "crescent"
  | "ripple"
  | "bloom"
  | "star"
  | "orbit";

export type AccentKey =
  | "pink"
  | "peach"
  | "amber"
  | "mint"
  | "teal"
  | "sky"
  | "lavender"
  | "rose";

export interface TimerSlot {
  id: string;
  slotIndex: number; // 0..5
  name: string;
  starterName?: "study" | "development";
  emblem: EmblemId;
  accent: AccentKey;
  mode: TimerMode;
  targetSeconds: number;
  elapsedSeconds: number;
  totalFocusedSeconds: number;
  status: TimerStatus;
  activeSessionId: string | null;
  updatedAt: number;
  createdAt: number;
  wasInterrupted?: boolean;
}

export interface SessionRecord {
  id: string;
  slotIndex: number;
  timerId: string;
  timerName: string;
  emblem: EmblemId;
  accent: AccentKey;
  mode: TimerMode;
  startedAt: number;
  endedAt: number;
  durationSeconds: number;
  completed: boolean;
  dateStr: string; // YYYY-MM-DD local
  hour: number; // 0..23 local
}

export interface Preferences {
  language: Language;
  scene: SceneId;
  catCoat: CatCoat;
  chime: ChimeId;
  activeSlot: number; // 0..5
  drawerOpen: boolean;
  dailyGoalMinutes: number;
  seenHint: boolean;
}

export interface PersistedData {
  version: number;
  savedAt: number;
  preferences: Preferences;
  slots: Array<TimerSlot | null>; // fixed length 6
  sessions: SessionRecord[];
}

export interface DaySummary {
  dateStr: string;
  weekday: string;
  seconds: number;
  sessions: number;
}

export interface EmblemSummary {
  emblem: EmblemId;
  label: string;
  accent: AccentKey;
  seconds: number;
  ratio: number;
}

export interface AnalyticsSummary {
  todaySeconds: number;
  todaySessions: number;
  todayCompletedCount: number;
  weekSeconds: number;
  prevWeekSeconds: number;
  weekAvgSeconds: number;
  streakDays: number;
  hourlySeconds: number[];
  weeklyDays: DaySummary[];
  emblems: EmblemSummary[];
  recentSessions: SessionRecord[];
}

export interface SceneMeta {
  id: SceneId;
  icon: string;
  accentA: RGB;
  accentB: RGB;
  runningA: RGB;
  runningB: RGB;
  idleA: RGB;
  idleB: RGB;
}

export interface SceneContext {
  cols: number;
  rows: number;
  dt: number;
  time: number;
  isRunning: boolean;
  isPaused: boolean;
  progress: number;
}
