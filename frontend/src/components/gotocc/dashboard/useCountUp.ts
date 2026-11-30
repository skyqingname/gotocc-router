import { onBeforeUnmount, ref, toValue, watch, type MaybeRefOrGetter } from 'vue'
import { usePreferredReducedMotion } from '@vueuse/core'

// 共享单个 rAF 驱动器：同帧内所有数字滚动合批更新，只触发一次 Vue 微任务刷新，避免逐卡重排。
type CountUpJob = (now: number) => boolean

const activeJobs = new Set<CountUpJob>()
let sharedFrame = 0

function driveSharedLoop(now: number) {
  sharedFrame = 0
  for (const job of Array.from(activeJobs)) {
    if (!job(now)) {
      activeJobs.delete(job)
    }
  }
  if (activeJobs.size > 0) {
    sharedFrame = requestAnimationFrame(driveSharedLoop)
  }
}

function enqueueJob(job: CountUpJob) {
  activeJobs.add(job)
  if (!sharedFrame) {
    sharedFrame = requestAnimationFrame(driveSharedLoop)
  }
}

function dequeueJob(job: CountUpJob | null) {
  if (!job) return
  activeJobs.delete(job)
  if (activeJobs.size === 0 && sharedFrame) {
    cancelAnimationFrame(sharedFrame)
    sharedFrame = 0
  }
}

// useCountUp 返回一个跟随 source 变化、从当前显示值滚动到新值的数字，四次缓出。
// 系统开启减少动态效果时直接显示新值。移植自 TokenRouter（LGPL-3.0）。
export function useCountUp(source: MaybeRefOrGetter<number>, duration: number) {
  const reducedMotion = usePreferredReducedMotion()
  const display = ref(toValue(source))
  let currentJob: CountUpJob | null = null

  const cancel = () => {
    dequeueJob(currentJob)
    currentJob = null
  }

  watch(() => toValue(source), (target) => {
    cancel()
    const from = display.value
    if (from === target || reducedMotion.value === 'reduce') {
      display.value = target
      return
    }
    let startedAt = 0
    const job: CountUpJob = (now: number) => {
      // 跨场景 View Transition 正在播放时等待其收尾后再启动计数，避免与转场抢占主线程。
      if (typeof document !== 'undefined' && document.documentElement.hasAttribute('data-gc-vt')) {
        return true
      }
      if (!startedAt) startedAt = now
      const progress = Math.min((now - startedAt) / duration, 1)
      display.value = from + (target - from) * (1 - Math.pow(1 - progress, 4))
      if (progress < 1) return true
      currentJob = null
      return false
    }
    currentJob = job
    enqueueJob(job)
  })

  onBeforeUnmount(cancel)

  return display
}
