<template><span v-show="false" aria-hidden="true" /></template>

<script setup lang="ts">
  import { fetchRecordStudyTime } from '@/api/bigo'
  import { useUserStore } from '@/store/modules/user'
  import { isStudyRouteName, STUDY_TIME_RECORDED_EVENT } from '@/utils/bigo/study-time'

  defineOptions({ name: 'BigoStudyTimeTracker' })

  const route = useRoute()
  const userStore = useUserStore()
  const TICK_INTERVAL_MS = 5_000
  const IDLE_TIMEOUT_MS = 5 * 60_000
  const REGULAR_FLUSH_SECONDS = 60
  const FORCED_FLUSH_SECONDS = 10
  const activityEvents = ['keydown', 'pointerdown', 'scroll', 'touchstart'] as const

  let timer: number | undefined
  let lastTickAt = Date.now()
  let lastActivityAt = Date.now()
  let pendingSeconds = 0
  let requestInFlight = false
  let disposed = false

  function canTrack(): boolean {
    return (
      Number(userStore.info?.userId || 0) > 0 &&
      isStudyRouteName(route.name) &&
      document.visibilityState === 'visible' &&
      document.hasFocus() &&
      Date.now() - lastActivityAt <= IDLE_TIMEOUT_MS
    )
  }

  function markActivity(): void {
    lastActivityAt = Date.now()
  }

  function collectElapsed(): void {
    const now = Date.now()
    const elapsedSeconds = Math.min(10, Math.max(0, (now - lastTickAt) / 1000))
    lastTickAt = now
    if (canTrack()) pendingSeconds += elapsedSeconds
  }

  async function flush(force = false): Promise<void> {
    if (requestInFlight || disposed) return
    const minimum = force ? FORCED_FLUSH_SECONDS : REGULAR_FLUSH_SECONDS
    const durationSeconds = Math.min(120, Math.floor(pendingSeconds))
    if (durationSeconds < minimum) return

    pendingSeconds -= durationSeconds
    requestInFlight = true
    try {
      const result = await fetchRecordStudyTime(durationSeconds)
      window.dispatchEvent(
        new CustomEvent<Api.Bigo.StudyTime>(STUDY_TIME_RECORDED_EVENT, { detail: result })
      )
    } catch {
      pendingSeconds = Math.min(300, pendingSeconds + durationSeconds)
    } finally {
      requestInFlight = false
      if (!disposed && pendingSeconds >= REGULAR_FLUSH_SECONDS) void flush()
    }
  }

  function tick(): void {
    collectElapsed()
    if (pendingSeconds >= REGULAR_FLUSH_SECONDS) void flush()
  }

  function handleVisibilityChange(): void {
    collectElapsed()
    if (document.visibilityState === 'hidden') void flush(true)
    else {
      lastTickAt = Date.now()
      markActivity()
    }
  }

  function handleWindowBlur(): void {
    collectElapsed()
    void flush(true)
  }

  onMounted(() => {
    activityEvents.forEach((eventName) =>
      window.addEventListener(eventName, markActivity, { passive: true })
    )
    document.addEventListener('visibilitychange', handleVisibilityChange)
    window.addEventListener('blur', handleWindowBlur)
    timer = window.setInterval(tick, TICK_INTERVAL_MS)
  })

  onBeforeUnmount(() => {
    collectElapsed()
    void flush(true)
    disposed = true
    if (timer !== undefined) window.clearInterval(timer)
    activityEvents.forEach((eventName) => window.removeEventListener(eventName, markActivity))
    document.removeEventListener('visibilitychange', handleVisibilityChange)
    window.removeEventListener('blur', handleWindowBlur)
  })
</script>
