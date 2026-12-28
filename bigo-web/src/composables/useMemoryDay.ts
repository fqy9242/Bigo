import { onActivated, onBeforeUnmount, onDeactivated, onMounted, ref } from 'vue'
import { studyToday } from '../utils/bigo/study-plan'

// Recheck on wake and at Beijing midnight, not on an HTTP polling interval.
export function useMemoryDay() {
  const today = ref(studyToday())
  let timer: ReturnType<typeof setTimeout> | undefined
  let active = true
  function update() {
    clearTimeout(timer)
    if (!active || document.hidden) return
    today.value = studyToday()
    const midnight = Date.parse(today.value + 'T00:00:00+08:00') + 86400000
    timer = setTimeout(update, Math.max(1000, midnight - Date.now() + 100))
  }
  onMounted(() => {
    document.addEventListener('visibilitychange', update)
    update()
  })
  onActivated(() => {
    active = true
    update()
  })
  onDeactivated(() => {
    active = false
    clearTimeout(timer)
  })
  onBeforeUnmount(() => {
    document.removeEventListener('visibilitychange', update)
    clearTimeout(timer)
  })
  return today
}
