import type { ChapterId } from './context'
import type { ArtName } from './editions'

// 每一幕的画作与淡紫青绿天色渐变。所有转场统一使用轻柔淡入淡出与纵深光雾，拒绝生硬翻页。
export type Tone = 'ink' | 'cream'
export type Turn = 'dissolve' | 'keepsake'
export type Sky = readonly [string, string, string, string, string]

export interface Scene {
  art: ArtName
  focus: string
  sky: Sky
  tone: Tone
  light: readonly [number, number]
  haze: 'left' | 'center' | 'full'
  paint: number
  stars: boolean
  turn: Turn
}

const MORNING_MEADOW: Sky = ['#cbbdf8', '#c8dcfb', '#c9f0ec', '#e1f7f3', '#f7fcfa']
const LILAC_BREEZE: Sky = ['#d2c5fa', '#d3e4fc', '#d4f3ef', '#e8faf6', '#f9fdfc']
const CLOUD_MINT: Sky = ['#c1b7f7', '#bee2fa', '#b7efe7', '#dcf7f2', '#f5fcfa']
const VIADUCT_MIST: Sky = ['#b6a9f2', '#b9d1f8', '#b0e6e5', '#d2f2ee', '#eefaf8']
const STARRY_VIOLET: Sky = ['#272456', '#3d3677', '#534c91', '#457999', '#5aaea8']
const HORIZON_MIST: Sky = ['#c2b4f6', '#c6d8fb', '#c5f0eb', '#e2f7f3', '#f6fbfb']

export const SCENES: Record<ChapterId, Scene> = {
  cover: { art: 'dawn-studio', focus: '56% 52%', sky: MORNING_MEADOW, tone: 'ink', light: [24, 34], haze: 'left', paint: 1, stars: false, turn: 'dissolve' },
  welcome: { art: 'dawn-studio', focus: '48% 58%', sky: LILAC_BREEZE, tone: 'ink', light: [26, 36], haze: 'full', paint: 1, stars: false, turn: 'dissolve' },
  quiz: { art: 'dawn-studio', focus: '35% 55%', sky: LILAC_BREEZE, tone: 'ink', light: [50, 32], haze: 'center', paint: .9, stars: false, turn: 'dissolve' },
  compute: { art: 'amber-clouds', focus: '52% 48%', sky: CLOUD_MINT, tone: 'ink', light: [72, 24], haze: 'full', paint: 1, stars: false, turn: 'dissolve' },
  sundial: { art: 'amber-clouds', focus: '58% 60%', sky: CLOUD_MINT, tone: 'ink', light: [50, 44], haze: 'center', paint: .38, stars: false, turn: 'dissolve' },
  journey: { art: 'sunset-viaduct', focus: '52% 46%', sky: VIADUCT_MIST, tone: 'ink', light: [56, 36], haze: 'full', paint: 1, stars: false, turn: 'dissolve' },
  models: { art: 'twilight-observatory', focus: '64% 40%', sky: STARRY_VIOLET, tone: 'cream', light: [48, 34], haze: 'full', paint: 1, stars: true, turn: 'dissolve' },
  persona: { art: 'poster-horizon', focus: '50% 42%', sky: HORIZON_MIST, tone: 'ink', light: [62, 34], haze: 'full', paint: .96, stars: false, turn: 'dissolve' },
  poster: { art: 'poster-horizon', focus: '50% 56%', sky: HORIZON_MIST, tone: 'ink', light: [52, 36], haze: 'full', paint: .92, stars: false, turn: 'keepsake' },
}

export type Daypart = 'dawn' | 'morning' | 'noon' | 'sunset' | 'dusk' | 'midnight'

export const DAY_SKIES: Record<Daypart, { sky: Sky; tone: Tone }> = {
  dawn: { sky: ['#cfc2f8', '#d9d4fa', '#d8f0f2', '#eaf8f6', '#f7fcfa'], tone: 'ink' },
  morning: { sky: ['#b7dcfb', '#bceef0', '#c9f5ec', '#e4fbf6', '#f7fdfb'], tone: 'ink' },
  noon: { sky: ['#a8d6f9', '#afe9ea', '#c2f3e8', '#dffaf3', '#f5fcfb'], tone: 'ink' },
  sunset: { sky: ['#b5a5f2', '#c8b8f8', '#c8ddf7', '#d8f1ef', '#f1f9fa'], tone: 'ink' },
  dusk: { sky: ['#493d80', '#6353a3', '#6b79ba', '#5ca7b0', '#8bd4ce'], tone: 'cream' },
  midnight: { sky: ['#1f1f4a', '#2f2d68', '#3e4282', '#3a668a', '#489396'], tone: 'cream' },
}

export function daypart(hour: number): Daypart {
  if (hour >= 5 && hour < 8) return 'dawn'
  if (hour >= 8 && hour < 12) return 'morning'
  if (hour >= 12 && hour < 16) return 'noon'
  if (hour >= 16 && hour < 19) return 'sunset'
  if (hour >= 19 && hour < 22) return 'dusk'
  return 'midnight'
}
