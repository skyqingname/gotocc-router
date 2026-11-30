import { onBeforeUnmount, onMounted, ref } from 'vue'
import { easterEggAPI } from '@/api/easterEgg'
import config from '../../../easter-egg.json'

// 彩蛋出现的节奏，参数在根目录 easter-egg.json 的 cadence。整个应用只有一个计时器：第一次挂上
// 用户端控制台后先等 first_delay_seconds，之后每 roll_interval_seconds 抽一次，抽中概率 appear_chance。
// 页面在后台、当前页面没挂彩蛋（管理端、管理员代看、未登录）或小家伙正在场上时不抽。抽中后问后端
// 这个人现在能不能领（站长客户、今天全站名额用完、自己今天领过都不能），能领才叫小家伙出来。
// 每个页面各自包一层 AppLayout，换页时计时器不重来。

export const easterEggCadence = config.cadence

const summons = ref(0)
let hosts = 0
let onStage = false
let scheduled = false

async function roll() {
  if (!hosts || onStage || document.visibilityState === 'hidden' || Math.random() >= easterEggCadence.appear_chance) return
  const { available } = await easterEggAPI.getStatus()
  if (available && hosts && !onStage) summons.value += 1
}

function schedule() {
  if (scheduled) return
  scheduled = true
  window.setTimeout(() => {
    void roll()
    window.setInterval(() => { void roll() }, easterEggCadence.roll_interval_seconds * 1000)
  }, easterEggCadence.first_delay_seconds * 1000)
}

export function useEasterEggSchedule() {
  onMounted(() => {
    hosts += 1
    schedule()
  })
  onBeforeUnmount(() => { hosts -= 1 })
  return {
    summons,
    setOnStage(value: boolean) { onStage = value },
  }
}
