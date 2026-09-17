<template>
  <section v-if="active || errorMessage" class="paper-grade-progress" aria-live="polite">
    <template v-if="active">
      <div class="progress-header">
        <div>
          <strong>AI 正在批改 {{ imageCount }} 张答卷</strong>
          <span>已等待 {{ elapsedText }}</span>
        </div>
        <ElTag type="primary" effect="plain">处理中</ElTag>
      </div>
      <ElProgress :percentage="100" :show-text="false" :stroke-width="4" indeterminate />
      <p>{{ progressHint }}</p>
      <small
        >可以关闭弹窗后继续使用当前页面，完成后可在“阅卷记录”中查看；请勿重复提交同一份答卷。</small
      >
    </template>
    <ElAlert
      v-else
      type="error"
      show-icon
      :closable="false"
      title="本次阅卷未完成"
      :description="errorMessage"
    />
  </section>
</template>

<script setup lang="ts">
  const props = defineProps<{
    active: boolean
    imageCount: number
    errorMessage?: string
  }>()

  const elapsedSeconds = ref(0)
  let timer: ReturnType<typeof setInterval> | undefined

  const elapsedText = computed(() => {
    const minutes = Math.floor(elapsedSeconds.value / 60)
    const seconds = elapsedSeconds.value % 60
    return `${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`
  })

  const progressHint = computed(() => {
    if (elapsedSeconds.value < 20) return '正在上传并生成便于识别的扫描增强图…'
    if (elapsedSeconds.value < 90) return 'AI 正在识别手写内容并逐题评分…'
    if (elapsedSeconds.value < 180) return '多页手写答卷处理较慢，系统仍在等待 AI 返回结果…'
    return '处理时间较长；系统会自动重试一次，无需再次点击提交。'
  })

  function stopTimer(): void {
    if (timer) clearInterval(timer)
    timer = undefined
  }

  function syncTimer(active: boolean): void {
    stopTimer()
    if (!active) return
    elapsedSeconds.value = 0
    timer = setInterval(() => {
      elapsedSeconds.value += 1
    }, 1000)
  }

  watch(() => props.active, syncTimer, { immediate: true })
  onBeforeUnmount(stopTimer)
</script>

<style lang="scss" scoped>
  .paper-grade-progress {
    margin-top: 16px;
    padding: 14px 16px;
    color: #475569;
    background: #f8fafc;
    border: 1px solid #dbeafe;
    border-radius: 8px;
  }
  .progress-header {
    display: flex;
    gap: 12px;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 10px;
    div {
      display: flex;
      gap: 8px;
      align-items: baseline;
      min-width: 0;
    }
    strong {
      color: #1e293b;
    }
    span {
      color: #64748b;
      font-size: 12px;
    }
  }
  p {
    margin: 10px 0 4px;
    color: #334155;
    font-size: 13px;
  }
  small {
    color: #64748b;
    line-height: 1.6;
  }
  @media (max-width: 640px) {
    .paper-grade-progress {
      padding: 12px;
    }
    .progress-header div {
      flex-direction: column;
      gap: 2px;
    }
  }
</style>
