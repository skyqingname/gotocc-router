import config from '../../../../../festive-theme.json'

// 节日主题：参数在根目录 festive-theme.json。按站点日期匹配，只有命中的当天返回主题名。
export type FestiveTheme = 'christmas'

export const christmasSnow = config.christmas.snow

export function festiveThemeOn(today: string | undefined): FestiveTheme | null {
  return today !== undefined && config.christmas.dates.includes(today) ? 'christmas' : null
}
