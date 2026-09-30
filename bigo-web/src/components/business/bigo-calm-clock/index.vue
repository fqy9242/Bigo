<template>
  <time class="calm-clock" :datetime="isoTime" :title="fullLabel" aria-label="当前时间">
    <span class="clock-time">{{ timeLabel }}</span>
    <span class="clock-date">{{ dateLabel }}</span>
  </time>
</template>

<script setup lang="ts">
  defineOptions({ name: 'BigoCalmClock' })

  const currentTime = ref(new Date())
  let minuteTimer: ReturnType<typeof setTimeout> | undefined

  const timeLabel = computed(() =>
    currentTime.value.toLocaleTimeString('zh-CN', {
      hour: '2-digit',
      minute: '2-digit',
      hour12: false
    })
  )
  const dateLabel = computed(() =>
    currentTime.value.toLocaleDateString('zh-CN', {
      month: 'numeric',
      day: 'numeric',
      weekday: 'short'
    })
  )
  const fullLabel = computed(() =>
    currentTime.value.toLocaleString('zh-CN', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
      weekday: 'long',
      hour: '2-digit',
      minute: '2-digit',
      hour12: false
    })
  )
  const isoTime = computed(() => currentTime.value.toISOString())

  function scheduleMinuteUpdate(): void {
    currentTime.value = new Date()
    const delay = 60_000 - (Date.now() % 60_000) + 50
    minuteTimer = setTimeout(scheduleMinuteUpdate, delay)
  }

  onMounted(scheduleMinuteUpdate)
  onBeforeUnmount(() => {
    if (minuteTimer) clearTimeout(minuteTimer)
  })
</script>

<style lang="scss" scoped>
  .calm-clock {
    position: absolute;
    top: 50%;
    left: 50%;
    z-index: 2;
    display: inline-flex;
    gap: 8px;
    align-items: baseline;
    padding: 5px 10px;
    color: var(--el-text-color-regular);
    font-variant-numeric: tabular-nums;
    line-height: 1;
    white-space: nowrap;
    pointer-events: none;
    background: color-mix(in srgb, var(--el-bg-color) 88%, transparent);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 999px;
    opacity: 0.86;
    transform: translate(-50%, -50%);
  }

  .clock-time {
    font-size: 13px;
    font-weight: 650;
    letter-spacing: 0.04em;
  }

  .clock-date {
    color: var(--el-text-color-secondary);
    font-size: 10px;
  }

  @media (max-width: 1280px) {
    .clock-date {
      display: none;
    }
  }

  @media (max-width: 640px) {
    .calm-clock {
      position: fixed;
      top: auto;
      bottom: max(12px, env(safe-area-inset-bottom));
      z-index: 1900;
      padding: 4px 8px;
      background: color-mix(in srgb, var(--el-bg-color) 90%, transparent);
      border-color: var(--el-border-color-lighter);
      box-shadow: 0 4px 16px rgb(15 23 42 / 8%);
    }

    .clock-time {
      font-size: 12px;
    }
  }
</style>
