import { computed, onBeforeUnmount, onMounted, ref, type Ref } from 'vue'

/**
 * 监听元素是否在视口内、标签页是否可见、以及系统是否开启减少动态效果。
 * 供首页 Canvas 地球与特性卡动画统一使用，滚出视野或切后台时彻底停帧省电。
 */
export function useViewportActive(target: Ref<HTMLElement | null>, threshold = 0.05) {
  const inView = ref(true)
  const pageVisible = ref(typeof document === 'undefined' ? true : document.visibilityState !== 'hidden')
  const reducedMotion = ref(
    typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches,
  )

  const active = computed(() => inView.value && pageVisible.value && !reducedMotion.value)

  let observer: IntersectionObserver | null = null
  let mediaQuery: MediaQueryList | null = null

  const onVisibilityChange = () => {
    pageVisible.value = document.visibilityState !== 'hidden'
  }

  const onMotionChange = (event: MediaQueryListEvent) => {
    reducedMotion.value = event.matches
  }

  onMounted(() => {
    if (typeof window !== 'undefined') {
      mediaQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
      reducedMotion.value = mediaQuery.matches
      mediaQuery.addEventListener('change', onMotionChange)
    }

    document.addEventListener('visibilitychange', onVisibilityChange)

    if (target.value && typeof IntersectionObserver !== 'undefined') {
      observer = new IntersectionObserver(
        (entries) => {
          const entry = entries[0]
          if (entry) inView.value = entry.isIntersecting
        },
        { threshold },
      )
      observer.observe(target.value)
    }
  })

  onBeforeUnmount(() => {
    observer?.disconnect()
    observer = null
    document.removeEventListener('visibilitychange', onVisibilityChange)
    mediaQuery?.removeEventListener('change', onMotionChange)
    mediaQuery = null
  })

  return { active, inView, pageVisible, reducedMotion }
}
