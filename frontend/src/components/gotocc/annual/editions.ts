// 每年一期的手绘视觉与配乐版本：资源放在 public/annual-report/<年份>/。
const EDITIONS = [2026]
export const FIRST_EDITION = EDITIONS[0]!

export type ArtName = 'dawn-studio' | 'amber-clouds' | 'sunset-viaduct' | 'twilight-observatory' | 'poster-horizon'

function resolveEdition(year: number): number {
  return EDITIONS.filter(item => item <= year).pop() ?? FIRST_EDITION
}

export function artUrl(year: number, name: ArtName): string {
  return `/annual-report/${resolveEdition(year)}/art/${name}.webp`
}

export function bgmUrl(year: number): string {
  return `/annual-report/${resolveEdition(year)}/bgm.m4a`
}
