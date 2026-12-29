// 年度报告全局背景音乐与轻柔交互音效。
// 全局 BGM 使用真实音频循环播放，支持柔和淡入淡出、标签页切后台自动暂停，以及右上角一键暂停或继续播放。
import { ref, type Ref } from 'vue'

export interface AnnualAudio {
  playing: Ref<boolean>
  muted: Ref<boolean>
  ready: Ref<boolean>
  setBgmSrc: (src: string) => void
  tryAutoStart: () => void
  toggleSound: () => void
  playKeycapClick: () => void
  playPaperFlip: () => void
  playDialTick: () => void
  playStarChime: (rank: number) => void
  playSuccessFanfare: () => void
  dispose: () => void
}

const TARGET_VOLUME = 0.52
const FADE_IN_MS = 480
const FADE_OUT_MS = 220

const frequency = (midi: number) => 440 * 2 ** ((midi - 69) / 12)

export function createAnnualAudio(): AnnualAudio {
  const playing = ref(false)
  const muted = ref(false)
  const ready = ref(false)

  let bgm: HTMLAudioElement | null = null
  let currentSrc = ''
  let pausedByUser = false
  let resumedBeforeHide = false
  let fadeRaf = 0
  let gestureBound = false
  let disposed = false

  // 轻量交互音效引擎（按键、翻页、拨盘、星轨、揭晓和弦）
  let ctx: AudioContext | null = null
  let sfxBus: GainNode | null = null
  let noise: AudioBuffer | null = null

  function sfxEngine(): AudioContext {
    if (!ctx) {
      ctx = new AudioContext()
      sfxBus = ctx.createGain()
      sfxBus.gain.value = 0.55
      sfxBus.connect(ctx.destination)
      noise = ctx.createBuffer(1, ctx.sampleRate * 2, ctx.sampleRate)
      const data = noise.getChannelData(0)
      let b0 = 0, b1 = 0, b2 = 0
      for (let i = 0; i < data.length; i++) {
        const white = Math.random() * 2 - 1
        b0 = 0.997 * b0 + white * 0.029
        b1 = 0.985 * b1 + white * 0.032
        b2 = 0.95 * b2 + white * 0.048
        data[i] = (b0 + b1 + b2 + white * 0.18) * 0.4
      }
    }
    if (ctx.state === 'suspended') void ctx.resume()
    return ctx
  }

  function tone(type: OscillatorType, hz: number, at: number, peak: number, attack: number, decay: number) {
    const audio = sfxEngine()
    const osc = audio.createOscillator()
    const env = audio.createGain()
    osc.type = type
    osc.frequency.setValueAtTime(hz, at)
    env.gain.setValueAtTime(0.0001, at)
    env.gain.linearRampToValueAtTime(peak, at + attack)
    env.gain.exponentialRampToValueAtTime(0.0001, at + attack + decay)
    osc.connect(env)
    env.connect(sfxBus!)
    osc.start(at)
    osc.stop(at + attack + decay + 0.04)
    return osc
  }

  function hiss(at: number, duration: number, peak: number, filterType: BiquadFilterType, fromHz: number, toHz: number, q = 1) {
    const audio = sfxEngine()
    const source = audio.createBufferSource()
    source.buffer = noise
    const filter = audio.createBiquadFilter()
    filter.type = filterType
    filter.frequency.setValueAtTime(fromHz, at)
    filter.frequency.exponentialRampToValueAtTime(toHz, at + duration)
    filter.Q.value = q
    const env = audio.createGain()
    env.gain.setValueAtTime(0.0001, at)
    env.gain.linearRampToValueAtTime(peak, at + Math.min(0.015, duration * 0.3))
    env.gain.exponentialRampToValueAtTime(0.0001, at + duration)
    source.connect(filter)
    filter.connect(env)
    env.connect(sfxBus!)
    source.start(at, Math.random() * 0.5, duration + 0.04)
  }

  function ensureBgm(): HTMLAudioElement | null {
    if (typeof window === 'undefined' || !currentSrc) return null
    if (!bgm) {
      bgm = new Audio(currentSrc)
      bgm.loop = true
      bgm.preload = 'auto'
      bgm.volume = 0
      bgm.addEventListener('canplay', () => { ready.value = true })
      bgm.addEventListener('play', () => { playing.value = true })
      bgm.addEventListener('pause', () => { playing.value = false })
    } else if (bgm.getAttribute('src') !== currentSrc) {
      bgm.src = currentSrc
      bgm.load()
    }
    return bgm
  }

  function cancelFade() {
    if (fadeRaf) {
      cancelAnimationFrame(fadeRaf)
      fadeRaf = 0
    }
  }

  function rampVolume(target: number, durationMs: number, onDone?: () => void) {
    const el = bgm
    if (!el) return
    cancelFade()
    const startVol = el.volume
    const startTime = performance.now()
    const step = (now: number) => {
      if (disposed || !bgm) return
      const ratio = Math.min(1, (now - startTime) / durationMs)
      const eased = 1 - (1 - ratio) ** 2
      el.volume = Math.max(0, Math.min(1, startVol + (target - startVol) * eased))
      if (ratio < 1) {
        fadeRaf = requestAnimationFrame(step)
      } else {
        fadeRaf = 0
        onDone?.()
      }
    }
    fadeRaf = requestAnimationFrame(step)
  }

  function startBgm() {
    const el = ensureBgm()
    if (!el || disposed) return
    muted.value = false
    pausedByUser = false
    el.volume = Math.max(el.volume, 0.1)
    void el.play().then(() => {
      if (disposed) {
        el.pause()
        return
      }
      playing.value = true
      unbindGestureUnlock()
      rampVolume(TARGET_VOLUME, FADE_IN_MS)
    }).catch(() => {
      playing.value = false
      bindGestureUnlock()
    })
  }

  function pauseBgm(userInitiated: boolean) {
    if (userInitiated) {
      pausedByUser = true
      muted.value = true
      unbindGestureUnlock()
    }
    const el = bgm
    if (!el) {
      playing.value = false
      return
    }
    if (el.paused) {
      playing.value = false
      return
    }
    playing.value = false
    rampVolume(0, FADE_OUT_MS, () => {
      el.pause()
    })
  }

  function onFirstGesture(event: Event) {
    if (disposed || pausedByUser || playing.value) {
      unbindGestureUnlock()
      return
    }
    const target = event.target as HTMLElement | null
    if (target?.closest('[data-an-bgm]')) return
    unbindGestureUnlock()
    startBgm()
  }

  function bindGestureUnlock() {
    if (gestureBound || typeof window === 'undefined') return
    gestureBound = true
    window.addEventListener('pointerdown', onFirstGesture, { passive: true, capture: true })
    window.addEventListener('click', onFirstGesture, { passive: true, capture: true })
    window.addEventListener('touchstart', onFirstGesture, { passive: true, capture: true })
    window.addEventListener('keydown', onFirstGesture, { passive: true, capture: true })
  }

  function unbindGestureUnlock() {
    if (!gestureBound || typeof window === 'undefined') return
    gestureBound = false
    window.removeEventListener('pointerdown', onFirstGesture, true)
    window.removeEventListener('click', onFirstGesture, true)
    window.removeEventListener('touchstart', onFirstGesture, true)
    window.removeEventListener('keydown', onFirstGesture, true)
  }

  function onVisibility() {
    if (disposed) return
    if (document.visibilityState === 'hidden') {
      resumedBeforeHide = playing.value
      if (playing.value) pauseBgm(false)
      if (ctx) void ctx.suspend()
    } else {
      if (ctx) void ctx.resume()
      if (resumedBeforeHide && !pausedByUser) startBgm()
      resumedBeforeHide = false
    }
  }
  if (typeof document !== 'undefined') document.addEventListener('visibilitychange', onVisibility)

  const effect = (play: (at: number) => void) => () => {
    if (muted.value || disposed) return
    try {
      play(sfxEngine().currentTime + 0.004)
    } catch {
      // 浏览器未解锁音频上下文时静默跳过音效
    }
  }

  return {
    playing,
    muted,
    ready,
    setBgmSrc(src: string) {
      if (src === currentSrc) return
      currentSrc = src
      ensureBgm()
    },
    tryAutoStart() {
      if (pausedByUser || playing.value || !currentSrc) return
      startBgm()
    },
    toggleSound() {
      if (playing.value) {
        pauseBgm(true)
      } else {
        startBgm()
      }
    },
    playKeycapClick: effect(at => {
      const pitch = 1 + (Math.random() - 0.5) * 0.08
      const thock = tone('sine', 168 * pitch, at, 0.42, 0.002, 0.09)
      thock.frequency.exponentialRampToValueAtTime(82 * pitch, at + 0.07)
      hiss(at, 0.016, 0.24, 'highpass', 3600, 2600)
      hiss(at + 0.004, 0.05, 0.18, 'bandpass', 720 * pitch, 380, 2.4)
    }),
    playPaperFlip: effect(at => {
      hiss(at, 0.13, 0.14, 'bandpass', 1400, 4800, 0.9)
      hiss(at + 0.1, 0.09, 0.09, 'bandpass', 3600, 1100, 1.1)
    }),
    playDialTick: effect(at => {
      tone('triangle', 1450, at, 0.06, 0.001, 0.03)
      hiss(at, 0.012, 0.08, 'highpass', 3000, 2400)
    }),
    playStarChime(rank) {
      effect(at => {
        const hz = frequency(88 - rank * 3)
        tone('sine', hz, at, 0.11, 0.003, 1.4)
        tone('sine', hz * 2.76, at, 0.03, 0.002, 0.65)
      })()
    },
    playSuccessFanfare: effect(at => {
      ;[60, 64, 67, 71, 74, 79].forEach((midi, order) => {
        const time = at + order * 0.08
        tone('sine', frequency(midi + 12), time, 0.14, 0.004, 1.35)
        tone('triangle', frequency(midi), time, 0.08, 0.008, 1.0)
      })
    }),
    dispose() {
      disposed = true
      cancelFade()
      unbindGestureUnlock()
      if (typeof document !== 'undefined') document.removeEventListener('visibilitychange', onVisibility)
      if (bgm) {
        bgm.pause()
        bgm.src = ''
        bgm = null
      }
      playing.value = false
      void ctx?.close()
      ctx = null
    },
  }
}
