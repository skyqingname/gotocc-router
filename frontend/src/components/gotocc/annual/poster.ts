import type { AnnualData, AnnualReport } from '@/api/annualReport'
import { artUrl } from './editions'

export const POSTER_WIDTH = 1080
export const POSTER_HEIGHT = 1920

export type PosterStyle = 'gallery' | 'ticket' | 'exlibris'
export type PosterStat = 'tokens' | 'requests' | 'days' | 'saved' | 'model' | 'night'

export interface PosterContent {
  report: AnnualReport
  data: AnnualData
  style: PosterStyle
  showName: boolean
  stats: Array<{ key: PosterStat; label: string; value: string }>
  personaTitle: string
  personaLine: string
  rankLine: string
  achievementLine: string
  yearTitle: string
  ticketSubtitle: string
  journeyLabel: string
  rhythmLabel: string
  qrCaption: string
  qrFooter: string
  qr: HTMLCanvasElement
}

const SERIF = '"Songti SC", "STSong", "Noto Serif SC", Georgia, serif'
const SANS = 'system-ui, -apple-system, "PingFang SC", "Noto Sans SC", sans-serif'
const imageCache = new Map<string, Promise<HTMLImageElement>>()

function loadArt(src: string): Promise<HTMLImageElement> {
  let cached = imageCache.get(src)
  if (!cached) {
    cached = new Promise((resolve, reject) => {
      const img = new Image()
      img.onload = () => resolve(img)
      img.onerror = () => reject(new Error(src))
      img.src = src
    })
    imageCache.set(src, cached)
  }
  return cached
}

function drawCover(ctx: CanvasRenderingContext2D, img: HTMLImageElement, x: number, y: number, w: number, h: number) {
  const ir = img.naturalWidth / img.naturalHeight
  const br = w / h
  let sx = 0, sy = 0, sw = img.naturalWidth, sh = img.naturalHeight
  if (ir > br) { sw = sh * br; sx = (img.naturalWidth - sw) / 2 }
  else { sh = sw / br; sy = (img.naturalHeight - sh) / 2 }
  ctx.drawImage(img, sx, sy, sw, sh, x, y, w, h)
}

function roundRect(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, r: number) {
  ctx.beginPath()
  ctx.roundRect(x, y, w, h, r)
}

function fitText(ctx: CanvasRenderingContext2D, value: string, x: number, y: number, opts: {
  size: number; weight?: number; family?: string; color: string; align?: CanvasTextAlign; maxWidth?: number
}) {
  const family = opts.family ?? SANS
  const weight = opts.weight ?? 600
  let size = opts.size
  ctx.font = `${weight} ${size}px ${family}`
  if (opts.maxWidth) {
    const measured = ctx.measureText(value).width
    if (measured > opts.maxWidth) {
      size = Math.max(18, Math.floor((size * opts.maxWidth) / measured))
      ctx.font = `${weight} ${size}px ${family}`
    }
  }
  ctx.fillStyle = opts.color
  ctx.textAlign = opts.align ?? 'left'
  ctx.textBaseline = 'alphabetic'
  ctx.fillText(value, x, y)
}

// 模板 1：手绘风景（全新清新淡紫青绿竖版水彩画全出血 + 柔和磨砂玻璃底部排版）
async function drawGallery(ctx: CanvasRenderingContext2D, c: PosterContent) {
  const W = POSTER_WIDTH, H = POSTER_HEIGHT
  const img = await loadArt(artUrl(c.report.year, 'poster-horizon'))
  drawCover(ctx, img, 0, 0, W, H)

  // 顶部淡紫清透霞雾 + 底部纯白青雾渐变（保证文字清晰且画作通透）
  const topVeil = ctx.createLinearGradient(0, 0, 0, 560)
  topVeil.addColorStop(0, 'rgba(62, 54, 134, 0.42)')
  topVeil.addColorStop(0.55, 'rgba(98, 90, 176, 0.14)')
  topVeil.addColorStop(1, 'rgba(255, 255, 255, 0)')
  ctx.fillStyle = topVeil
  ctx.fillRect(0, 0, W, 560)

  const bottomVeil = ctx.createLinearGradient(0, 920, 0, H)
  bottomVeil.addColorStop(0, 'rgba(246, 252, 252, 0)')
  bottomVeil.addColorStop(0.32, 'rgba(246, 252, 252, 0.78)')
  bottomVeil.addColorStop(0.62, 'rgba(248, 252, 255, 0.94)')
  bottomVeil.addColorStop(1, 'rgba(238, 248, 250, 0.98)')
  ctx.fillStyle = bottomVeil
  ctx.fillRect(0, 920, W, H - 920)

  // 细框线
  ctx.strokeStyle = 'rgba(255, 255, 255, 0.56)'
  ctx.lineWidth = 2
  roundRect(ctx, 36, 36, W - 72, H - 72, 28)
  ctx.stroke()

  // 顶部品牌与年份
  ctx.save()
  ctx.shadowColor = 'rgba(42, 36, 98, 0.28)'
  ctx.shadowBlur = 16
  fitText(ctx, c.report.site_name, 84, 118, { size: 34, weight: 700, color: '#ffffff' })
  if (c.showName) fitText(ctx, c.report.user.display_name, W - 84, 118, { size: 30, weight: 600, color: '#eef7ff', align: 'right', maxWidth: 420 })
  fitText(ctx, String(c.report.year), 80, 290, { size: 162, weight: 700, family: SERIF, color: '#ffffff' })
  fitText(ctx, c.yearTitle, 88, 354, { size: 34, weight: 600, family: SERIF, color: '#eef9f7' })
  ctx.restore()

  // 成就主标题与描述
  const base = 1136
  // 小徽章胶囊（磨砂白底保证在草地背景上清晰锐利）
  ctx.fillStyle = 'rgba(255, 255, 255, 0.88)'
  ctx.strokeStyle = 'rgba(124, 106, 230, 0.28)'
  ctx.lineWidth = 2
  roundRect(ctx, 84, base - 64, 348, 48, 24)
  ctx.fill()
  ctx.stroke()
  fitText(ctx, c.achievementLine, 112, base - 31, { size: 24, weight: 600, color: '#5344b8', maxWidth: 290 })

  fitText(ctx, c.personaTitle, 84, base + 74, { size: 92, weight: 700, family: SERIF, color: '#1f2b46', maxWidth: 912 })
  fitText(ctx, c.personaLine, 84, base + 132, { size: 31, weight: 500, family: SERIF, color: '#475878', maxWidth: 912 })
  fitText(ctx, c.rankLine, 84, base + 182, { size: 28, weight: 600, color: '#1f988a', maxWidth: 912 })

  // 细分隔线
  const lineGrad = ctx.createLinearGradient(84, 0, W - 84, 0)
  lineGrad.addColorStop(0, 'rgba(124, 106, 230, 0.35)')
  lineGrad.addColorStop(0.6, 'rgba(38, 168, 150, 0.32)')
  lineGrad.addColorStop(1, 'rgba(38, 168, 150, 0)')
  ctx.fillStyle = lineGrad
  ctx.fillRect(84, base + 218, W - 168, 2)

  // 数据网格
  c.stats.slice(0, 6).forEach((item, idx) => {
    const col = idx % 3
    const row = Math.floor(idx / 3)
    const x = 84 + col * 314
    const y = base + 286 + row * 124
    fitText(ctx, item.label, x, y, { size: 23, weight: 500, color: '#617190', maxWidth: 286 })
    fitText(ctx, item.value, x, y + 50, { size: 39, weight: 700, family: SERIF, color: '#243050', maxWidth: 292 })
  })

  // 底部二维码
  ctx.fillStyle = '#ffffff'
  roundRect(ctx, 84, 1676, 158, 158, 18)
  ctx.fill()
  ctx.strokeStyle = 'rgba(124, 106, 230, 0.2)'
  ctx.lineWidth = 2
  ctx.stroke()
  ctx.drawImage(c.qr, 95, 1687, 136, 136)

  fitText(ctx, c.qrCaption, 274, 1744, { size: 30, weight: 700, family: SERIF, color: '#1f2b46', maxWidth: 700 })
  fitText(ctx, c.qrFooter, 274, 1794, { size: 23, weight: 500, color: '#5c6c8a', maxWidth: 700 })
}

// 模板 2：时光票根（清爽淡紫薄荷边框 + 手绘海湾视窗 + 24 小时青绿淡紫节奏条）
async function drawTicket(ctx: CanvasRenderingContext2D, c: PosterContent) {
  const W = POSTER_WIDTH, H = POSTER_HEIGHT
  const bg = ctx.createLinearGradient(0, 0, W, H)
  bg.addColorStop(0, '#cfc2fa')
  bg.addColorStop(0.5, '#bcebe5')
  bg.addColorStop(1, '#c8d8fc')
  ctx.fillStyle = bg
  ctx.fillRect(0, 0, W, H)

  // 白色票根主体
  const mx = 68, my = 76, pw = W - mx * 2, ph = H - my * 2
  ctx.save()
  ctx.shadowColor = 'rgba(66, 76, 144, 0.22)'
  ctx.shadowBlur = 44
  ctx.shadowOffsetY = 20
  ctx.fillStyle = '#fcfdff'
  roundRect(ctx, mx, my, pw, ph, 34)
  ctx.fill()
  ctx.restore()

  // 顶部淡紫到青绿票头
  ctx.save()
  roundRect(ctx, mx, my, pw, 128, 34)
  ctx.clip()
  const headGrad = ctx.createLinearGradient(mx, my, mx + pw, my + 128)
  headGrad.addColorStop(0, '#7c6ae6')
  headGrad.addColorStop(1, '#2db5a2')
  ctx.fillStyle = headGrad
  ctx.fillRect(mx, my, pw, 128)
  ctx.restore()
  ctx.fillStyle = '#fcfdff'
  ctx.fillRect(mx, my + 100, pw, 30)
  const headGrad2 = ctx.createLinearGradient(mx, my, mx + pw, my)
  headGrad2.addColorStop(0, '#7c6ae6')
  headGrad2.addColorStop(1, '#2db5a2')
  ctx.fillStyle = headGrad2
  ctx.fillRect(mx, my + 78, pw, 42)

  fitText(ctx, c.report.site_name, mx + 48, my + 76, { size: 36, weight: 700, color: '#ffffff' })
  fitText(ctx, c.ticketSubtitle, mx + pw - 48, my + 76, { size: 26, weight: 600, color: '#e9fbf7', align: 'right' })

  // 启程日期 -> 截至日期
  const startStr = c.report.user.joined_at.slice(5).replace('-', '.')
  const endStr = c.report.period_end.slice(5).replace('-', '.')
  fitText(ctx, startStr, mx + 48, my + 244, { size: 78, weight: 700, family: SERIF, color: '#1f2b46' })
  fitText(ctx, endStr, mx + pw - 48, my + 244, { size: 78, weight: 700, family: SERIF, color: '#1f2b46', align: 'right' })
  fitText(ctx, c.journeyLabel, W / 2, my + 224, { size: 22, weight: 600, color: '#6b7b9a', align: 'center' })

  ctx.strokeStyle = 'rgba(124, 106, 230, 0.34)'
  ctx.lineWidth = 3
  ctx.setLineDash([7, 9])
  ctx.beginPath()
  ctx.moveTo(mx + 300, my + 236)
  ctx.lineTo(mx + pw - 300, my + 236)
  ctx.stroke()
  ctx.setLineDash([])

  if (c.showName) fitText(ctx, c.report.user.display_name, mx + 48, my + 292, { size: 26, weight: 600, color: '#586888' })
  fitText(ctx, c.achievementLine, mx + pw - 48, my + 292, { size: 24, weight: 600, color: '#1f988a', align: 'right' })

  // 手绘插画视窗（使用清新海湾晨景，告别丑潜水钟！）
  const artImg = await loadArt(artUrl(c.report.year, 'dawn-studio'))
  ctx.save()
  roundRect(ctx, mx + 48, my + 332, pw - 96, 360, 22)
  ctx.clip()
  drawCover(ctx, artImg, mx + 48, my + 332, pw - 96, 360)
  const artWash = ctx.createLinearGradient(0, my + 500, 0, my + 692)
  artWash.addColorStop(0, 'rgba(30, 36, 74, 0)')
  artWash.addColorStop(1, 'rgba(30, 36, 74, 0.68)')
  ctx.fillStyle = artWash
  ctx.fillRect(mx + 48, my + 500, pw - 96, 192)
  fitText(ctx, c.personaTitle, mx + 82, my + 646, { size: 62, weight: 700, family: SERIF, color: '#ffffff', maxWidth: pw - 220 })
  ctx.restore()

  fitText(ctx, c.personaLine, mx + 48, my + 748, { size: 27, weight: 500, family: SERIF, color: '#4c5d7a', maxWidth: pw - 96 })
  fitText(ctx, c.rankLine, mx + 48, my + 794, { size: 25, weight: 600, color: '#5e4ec6', maxWidth: pw - 96 })

  // 数据格子
  c.stats.slice(0, 6).forEach((item, idx) => {
    const col = idx % 3
    const row = Math.floor(idx / 3)
    const x = mx + 48 + col * 290
    const y = my + 876 + row * 124
    fitText(ctx, item.label, x, y, { size: 22, weight: 500, color: '#6b7b9a', maxWidth: 266 })
    fitText(ctx, item.value, x, y + 48, { size: 37, weight: 700, family: SERIF, color: '#1f2b46', maxWidth: 272 })
  })

  // 24 小时清新节奏条
  fitText(ctx, c.rhythmLabel, mx + 48, my + 1152, { size: 22, weight: 600, color: '#5c6c8a' })
  const byHour = new Map(c.data.hourly.map(h => [h.hour, h.requests]))
  const hMax = Math.max(...c.data.hourly.map(h => h.requests), 1)
  const barW = (pw - 96) / 24
  for (let h = 0; h < 24; h++) {
    const v = byHour.get(h) ?? 0
    const bh = 12 + Math.sqrt(v / hMax) * 96
    const bx = mx + 48 + h * barW + 4
    const by = my + 1280 - bh
    const g = ctx.createLinearGradient(0, by, 0, my + 1280)
    g.addColorStop(0, h >= 18 || h < 6 ? '#7c6ae6' : '#32b5a4')
    g.addColorStop(1, '#a9c7f8')
    ctx.fillStyle = g
    roundRect(ctx, bx, by, barW - 8, bh, 5)
    ctx.fill()
  }

  // 撕裂虚线与左右半圆缺口
  const tearY = my + 1356
  ctx.strokeStyle = 'rgba(124, 106, 230, 0.28)'
  ctx.lineWidth = 3
  ctx.setLineDash([10, 10])
  ctx.beginPath()
  ctx.moveTo(mx + 36, tearY)
  ctx.lineTo(mx + pw - 36, tearY)
  ctx.stroke()
  ctx.setLineDash([])
  for (const nx of [mx, mx + pw]) {
    ctx.fillStyle = '#c4dff0'
    ctx.beginPath()
    ctx.arc(nx, tearY, 26, 0, Math.PI * 2)
    ctx.fill()
  }

  // 票尾二维码与寄语
  fitText(ctx, c.qrCaption, mx + 48, tearY + 118, { size: 32, weight: 700, family: SERIF, color: '#1f2b46', maxWidth: 590 })
  fitText(ctx, c.qrFooter, mx + 48, tearY + 172, { size: 23, weight: 500, color: '#5c6c8a', maxWidth: 590 })

  // 极简条形码装饰
  let bx = mx + 48
  const code = `${c.report.year}${c.data.totals.active_days}${c.data.totals.requests}`
  for (let i = 0; i < 42; i++) {
    const w = ((code.charCodeAt(i % code.length) + i * 7) % 3) * 3 + 3
    ctx.fillStyle = i % 2 === 0 ? '#323f64' : '#7b89aa'
    ctx.fillRect(bx, tearY + 230, w, 64)
    bx += w + 5
    if (bx > mx + 580) break
  }

  ctx.fillStyle = '#ffffff'
  roundRect(ctx, mx + pw - 236, tearY + 64, 188, 188, 20)
  ctx.fill()
  ctx.strokeStyle = 'rgba(124, 106, 230, 0.22)'
  ctx.lineWidth = 2
  ctx.stroke()
  ctx.drawImage(c.qr, mx + pw - 224, tearY + 76, 164, 164)
}

// 模板 3：星月藏书票（清透靛紫星夜渐变 + 圆形天文台水彩窗 + 银青星座）
async function drawExLibris(ctx: CanvasRenderingContext2D, c: PosterContent) {
  const W = POSTER_WIDTH, H = POSTER_HEIGHT
  const bg = ctx.createLinearGradient(0, 0, 0, H)
  bg.addColorStop(0, '#222152')
  bg.addColorStop(0.36, '#393479')
  bg.addColorStop(0.72, '#356a8c')
  bg.addColorStop(1, '#3aa49b')
  ctx.fillStyle = bg
  ctx.fillRect(0, 0, W, H)

  // 细银青双边框
  ctx.strokeStyle = 'rgba(210, 246, 244, 0.48)'
  ctx.lineWidth = 2.5
  roundRect(ctx, 42, 42, W - 84, H - 84, 30)
  ctx.stroke()
  ctx.strokeStyle = 'rgba(210, 246, 244, 0.22)'
  ctx.lineWidth = 1.5
  roundRect(ctx, 58, 58, W - 116, H - 116, 22)
  ctx.stroke()

  fitText(ctx, 'EX LIBRIS · ' + c.report.year, W / 2, 146, { size: 30, weight: 600, family: SERIF, color: '#ccf6ef', align: 'center' })

  // 五星星座装饰
  const spots = [[540, 274], [748, 220], [332, 228], [860, 326], [220, 330]] as const
  const models = c.data.top_models.slice(0, 5).map(m => Number(m.requests))
  const order = [4, 2, 0, 1, 3].filter(i => i < Math.max(models.length, 3))
  ctx.strokeStyle = 'rgba(186, 246, 240, 0.5)'
  ctx.lineWidth = 2
  ctx.setLineDash([5, 8])
  ctx.beginPath()
  order.forEach((index, i) => {
    const pt = spots[index]!
    if (i) ctx.lineTo(pt[0], pt[1])
    else ctx.moveTo(pt[0], pt[1])
  })
  ctx.stroke()
  ctx.setLineDash([])
  order.forEach((index, idx) => {
    const pt = spots[index]!
    const size = idx === 2 ? 26 : 16
    ctx.save()
    ctx.translate(pt[0], pt[1])
    ctx.shadowColor = '#8ceee0'
    ctx.shadowBlur = 24
    ctx.fillStyle = '#f2fffd'
    ctx.beginPath()
    ctx.moveTo(0, -size)
    ctx.quadraticCurveTo(size * .14, -size * .14, size, 0)
    ctx.quadraticCurveTo(size * .14, size * .14, 0, size)
    ctx.quadraticCurveTo(-size * .14, size * .14, -size, 0)
    ctx.quadraticCurveTo(-size * .14, -size * .14, 0, -size)
    ctx.fill()
    ctx.restore()
  })

  // 圆形手绘天文台星夜视窗
  const nightImg = await loadArt(artUrl(c.report.year, 'twilight-observatory'))
  const cx = W / 2, cy = 626, r = 246
  ctx.save()
  ctx.beginPath()
  ctx.arc(cx, cy, r, 0, Math.PI * 2)
  ctx.clip()
  drawCover(ctx, nightImg, cx - r, cy - r, r * 2, r * 2)
  ctx.restore()
  ctx.strokeStyle = 'rgba(212, 248, 244, 0.72)'
  ctx.lineWidth = 4
  ctx.beginPath()
  ctx.arc(cx, cy, r + 4, 0, Math.PI * 2)
  ctx.stroke()

  fitText(ctx, c.personaTitle, W / 2, 1000, { size: 86, weight: 700, family: SERIF, color: '#ffffff', align: 'center', maxWidth: 880 })
  fitText(ctx, c.personaLine, W / 2, 1064, { size: 30, weight: 500, family: SERIF, color: '#def4f8', align: 'center', maxWidth: 880 })
  const metaText = c.showName ? `${c.report.user.display_name} · ${c.achievementLine}` : c.achievementLine
  fitText(ctx, metaText, W / 2, 1118, { size: 25, weight: 600, color: '#b4f4ea', align: 'center', maxWidth: 860 })

  // 精致目录式数据列表
  c.stats.slice(0, 5).forEach((item, idx) => {
    const y = 1220 + idx * 78
    fitText(ctx, item.label, 124, y, { size: 26, weight: 500, color: '#d4eef4' })
    fitText(ctx, item.value, W - 124, y, { size: 32, weight: 700, family: SERIF, color: '#ffffff', align: 'right', maxWidth: 500 })
    ctx.strokeStyle = 'rgba(212, 246, 244, 0.22)'
    ctx.lineWidth = 1.5
    ctx.setLineDash([4, 8])
    ctx.beginPath()
    ctx.moveTo(124, y + 22)
    ctx.lineTo(W - 124, y + 22)
    ctx.stroke()
    ctx.setLineDash([])
  })

  // 底部居中二维码
  ctx.fillStyle = '#ffffff'
  roundRect(ctx, W / 2 - 76, 1656, 152, 152, 18)
  ctx.fill()
  ctx.drawImage(c.qr, W / 2 - 66, 1666, 132, 132)
  fitText(ctx, c.qrCaption, W / 2 - 104, 1742, { size: 25, weight: 600, family: SERIF, color: '#eefcff', align: 'right', maxWidth: 340 })
  fitText(ctx, c.report.site_name, W / 2 + 104, 1742, { size: 27, weight: 700, color: '#eefcff', align: 'left', maxWidth: 340 })
}

export async function renderPoster(canvas: HTMLCanvasElement, content: PosterContent): Promise<void> {
  const ctx = canvas.getContext('2d')!
  canvas.width = POSTER_WIDTH
  canvas.height = POSTER_HEIGHT
  ctx.clearRect(0, 0, POSTER_WIDTH, POSTER_HEIGHT)
  if (content.style === 'gallery') await drawGallery(ctx, content)
  else if (content.style === 'ticket') await drawTicket(ctx, content)
  else await drawExLibris(ctx, content)
}
