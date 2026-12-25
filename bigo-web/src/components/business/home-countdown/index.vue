<template>
  <div class="home-countdown">
    <section v-if="loading && !config" class="countdown-placeholder" aria-busy="true"
      >正在加载学习目标…</section
    >
    <section v-else-if="!config && loadError" class="countdown-placeholder">
      <span>{{ loadError }}</span
      ><ElButton text type="primary" @click="loadConfig">重试</ElButton>
    </section>
    <section
      v-else-if="config?.enabled && state.status !== 'unset'"
      class="countdown-card"
      aria-label="学习目标倒计时"
    >
      <div class="countdown-goal">
        <span class="countdown-title">{{ config.title }}</span>
        <div class="countdown-number" aria-live="polite" aria-atomic="true">
          <template v-if="state.status === 'today'"
            ><strong>0</strong><span>天 · 就是今天</span></template
          >
          <template v-else
            ><span>{{ state.status === 'past' ? '已过' : '还有' }}</span
            ><strong :key="state.days">{{ state.days }}</strong
            ><span>天</span></template
          >
        </div>
        <time :datetime="config.targetDate"
          ><ElIcon aria-hidden="true"><Calendar /></ElIcon><span>{{ state.dateLabel }}</span></time
        >
      </div>
      <p class="countdown-quote">{{ quote }}</p>
      <ElButton
        class="countdown-settings-button"
        text
        circle
        aria-label="设置倒计时和激励语"
        @click="openSettings"
        ><ElIcon><Setting /></ElIcon
      ></ElButton>
    </section>
    <section v-else-if="config && !config.configured" class="countdown-placeholder">
      <div><strong>设定一个学习目标</strong><p>选一个目标日期，留一句鼓励自己的话。</p></div>
      <ElButton plain @click="openSettings">设置倒计时</ElButton>
    </section>
    <div v-else-if="config" class="countdown-hidden"
      ><ElButton text @click="openSettings">倒计时设置</ElButton></div
    >
    <div v-if="config && loadError" class="countdown-load-error"
      >{{ loadError }} <ElButton text size="small" @click="loadConfig">重试</ElButton></div
    >

    <ElDialog
      v-model="settingsVisible"
      title="倒计时设置"
      width="min(560px, calc(100vw - 24px))"
      append-to-body
      align-center
      :close-on-click-modal="!saving"
      :close-on-press-escape="!saving"
      :show-close="!saving"
    >
      <div class="countdown-settings-body">
        <ElAlert
          v-if="formError"
          :title="formError"
          type="error"
          :closable="false"
          class="countdown-form-error"
        />
        <ElForm label-position="top" @submit.prevent="saveConfig">
          <ElFormItem label="目标名称"
            ><ElInput
              v-model="draft.title"
              maxlength="60"
              placeholder="如：2027考研、第一轮复习"
              :disabled="saving"
          /></ElFormItem>
          <ElFormItem label="目标日期"
            ><ElDatePicker
              v-model="draft.targetDate"
              type="date"
              value-format="YYYY-MM-DD"
              format="YYYY年MM月DD日"
              placeholder="请选择日期"
              class="countdown-date-picker"
              :disabled="saving"
          /></ElFormItem>
          <ElFormItem label="激励语（每行一句，可选）"
            ><ElInput
              v-model="draft.quotesText"
              type="textarea"
              :autosize="{ minRows: 3, maxRows: 6 }"
              maxlength="4000"
              placeholder="留空使用默认文案；多条文案按天轮换。最多12条，每条160字。"
              :disabled="saving"
          /></ElFormItem>
          <ElFormItem
            ><ElSwitch v-model="draft.enabled" active-text="在首页显示倒计时" :disabled="saving"
          /></ElFormItem>
        </ElForm>
        <div class="countdown-preview" aria-label="倒计时预览">
          <strong>{{ draft.title.trim() || '我的学习目标' }}</strong>
          <span>{{
            preview.status === 'unset'
              ? '请选择目标日期'
              : preview.status === 'today'
                ? '0天 · 就是今天'
                : `${preview.status === 'past' ? '已过' : '还有'} ${preview.days} 天`
          }}</span>
          <p>{{ previewQuote }}</p>
        </div>
        <p class="countdown-caption">按北京时间的日期计算，目标当天为0天。多条激励语每天轮换。</p>
      </div>
      <template #footer>
        <div class="countdown-dialog-footer">
          <ElButton
            v-if="config?.configured"
            text
            type="danger"
            :disabled="saving"
            @click="resetConfig"
            >清除目标</ElButton
          >
          <div class="countdown-footer-actions"
            ><ElButton :disabled="saving" @click="settingsVisible = false">取消</ElButton
            ><ElButton type="primary" :loading="saving" :disabled="loading" @click="saveConfig"
              >保存</ElButton
            ></div
          >
        </div>
      </template>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
  import { Calendar, Setting } from '@element-plus/icons-vue'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import { fetchHomeCountdown, fetchSaveHomeCountdown, fetchResetHomeCountdown } from '@/api/bigo'
  import { useUserStore } from '@/store/modules/user'
  import {
    countdownQuote,
    countdownState,
    countdownRefreshDelay,
    validateCountdownDraft
  } from '@/utils/bigo/home-countdown'

  const props = withDefaults(defineProps<{ refreshToken?: number }>(), { refreshToken: 0 })
  const userStore = useUserStore()
  const userId = computed(() => Number(userStore.info?.userId || 0))
  const config = ref<Api.Bigo.HomeCountdown>()
  const loading = ref(false),
    saving = ref(false),
    settingsVisible = ref(false)
  const loadError = ref(''),
    formError = ref('')
  const now = ref(new Date())
  const draft = reactive({ enabled: true, title: '考研', targetDate: '', quotesText: '' })
  const state = computed(() => countdownState(config.value?.targetDate || '', now.value))
  const quote = computed(() => countdownQuote(config.value?.quotes || [], now.value))
  const draftQuotes = computed(() => [
    ...new Set(
      draft.quotesText
        .split(/\r?\n/)
        .map((item) => item.trim())
        .filter(Boolean)
    )
  ])
  const preview = computed(() => countdownState(draft.targetDate || '', now.value))
  const previewQuote = computed(() => countdownQuote(draftQuotes.value, now.value))
  let disposed = false,
    active = true,
    loadVersion = 0,
    mutationVersion = 0
  let timer: ReturnType<typeof setTimeout> | undefined
  let pending: Promise<void> | undefined
  let pendingUser = 0

  const loadConfig = (): Promise<void> => {
    const owner = userId.value
    if (!owner || disposed) return Promise.resolve()
    if (pending && pendingUser === owner) return pending
    const version = ++loadVersion
    loading.value = true
    const task = (async () => {
      try {
        const result = await fetchHomeCountdown()
        if (disposed || owner !== userId.value || version !== loadVersion) return
        config.value = result
        loadError.value = ''
      } catch (error) {
        if (!disposed && owner === userId.value && version === loadVersion)
          loadError.value = error instanceof Error ? error.message : '倒计时暂未加载，请重试'
      } finally {
        if (!disposed && owner === userId.value && version === loadVersion) loading.value = false
      }
    })()
    pendingUser = owner
    pending = task
    void task.finally(() => {
      if (pending === task) pending = undefined
    })
    return task
  }
  const openSettings = () => {
    if (!config.value || loading.value || saving.value) return
    Object.assign(draft, {
      enabled: config.value.configured ? config.value.enabled : true,
      title: config.value.title || '考研',
      targetDate: config.value.targetDate || '',
      quotesText: config.value.quotes.join('\n')
    })
    formError.value = ''
    settingsVisible.value = true
  }
  const saveConfig = async () => {
    if (saving.value || loading.value || !userId.value) return
    const payload = {
      enabled: draft.enabled,
      title: draft.title.trim(),
      targetDate: String(draft.targetDate || ''),
      quotes: draftQuotes.value
    }
    formError.value = validateCountdownDraft(payload)
    if (formError.value) return
    const owner = userId.value,
      version = ++mutationVersion
    saving.value = true
    try {
      const result = await fetchSaveHomeCountdown(payload)
      if (disposed || owner !== userId.value || version !== mutationVersion) return
      ++loadVersion
      loading.value = false
      config.value = result
      loadError.value = ''
      settingsVisible.value = false
      ElMessage.success('倒计时已保存')
    } catch (error) {
      if (!disposed && owner === userId.value && version === mutationVersion)
        formError.value = error instanceof Error ? error.message : '保存失败，请重试'
    } finally {
      if (!disposed && owner === userId.value && version === mutationVersion) saving.value = false
    }
  }
  const resetConfig = async () => {
    if (saving.value || !config.value?.configured) return
    const owner = userId.value
    try {
      await ElMessageBox.confirm(
        '清除当前目标和自定义激励语？其他学习数据不会更改。',
        '清除学习目标',
        { confirmButtonText: '清除', cancelButtonText: '保留' }
      )
    } catch {
      return
    }
    if (disposed || owner !== userId.value) return
    const version = ++mutationVersion
    saving.value = true
    try {
      const result = await fetchResetHomeCountdown()
      if (disposed || owner !== userId.value || version !== mutationVersion) return
      ++loadVersion
      config.value = result
      settingsVisible.value = false
      loadError.value = ''
      loading.value = false
    } catch (error) {
      if (!disposed && owner === userId.value && version === mutationVersion)
        formError.value = error instanceof Error ? error.message : '清除失败，请重试'
    } finally {
      if (!disposed && owner === userId.value && version === mutationVersion) saving.value = false
    }
  }
  const stopClock = () => {
    if (timer) clearTimeout(timer)
    timer = undefined
  }
  const tick = () => {
    stopClock()
    if (disposed || !active || document.hidden) return
    now.value = new Date()
    timer = setTimeout(tick, countdownRefreshDelay(now.value))
  }
  const onVisibility = () => {
    if (document.hidden) stopClock()
    else tick()
  }
  watch(
    () => props.refreshToken,
    () => {
      void loadConfig()
    }
  )
  watch(userId, () => {
    ++loadVersion
    ++mutationVersion
    config.value = undefined
    settingsVisible.value = false
    saving.value = false
    loading.value = false
    loadError.value = ''
    void loadConfig()
  })
  onMounted(() => {
    document.addEventListener('visibilitychange', onVisibility)
    tick()
    void loadConfig()
  })
  onActivated(() => {
    active = true
    tick()
    void loadConfig()
  })
  onDeactivated(() => {
    active = false
    stopClock()
  })
  onBeforeUnmount(() => {
    disposed = true
    ++loadVersion
    ++mutationVersion
    stopClock()
    document.removeEventListener('visibilitychange', onVisibility)
  })
</script>

<style scoped>
  .home-countdown {
    min-width: 0;
  }

  .countdown-card {
    position: relative;
    box-sizing: border-box;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 14px;
    place-items: center center;
    width: 100%;
    min-height: 220px;
    padding: 24px 56px 22px;
    text-align: center;
    background:
      radial-gradient(ellipse at 50% -40%, var(--el-color-primary-light-9), transparent 70%),
      var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 14px;
    box-shadow: 0 5px 22px #182b4905;
  }

  .countdown-goal {
    display: grid;
    gap: 8px;
    justify-items: center;
    min-width: 0;
    max-width: 100%;
  }

  .countdown-title {
    max-width: 100%;
    padding: 4px 12px;
    font-size: 13px;
    font-weight: 600;
    line-height: 1.5;
    color: var(--el-color-primary);
    overflow-wrap: anywhere;
    background: var(--el-color-primary-light-9);
    border-radius: 20px;
  }

  .countdown-number {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: baseline;
    justify-content: center;
    margin: 0;
    font-size: 14px;
    font-variant-numeric: tabular-nums;
    color: var(--el-text-color-secondary);
  }

  .countdown-number strong {
    max-width: 100%;
    font-size: clamp(48px, 6vw, 76px);
    font-weight: 700;
    line-height: 1.05;
    color: var(--el-text-color-primary);
    letter-spacing: -0.045em;
    overflow-wrap: anywhere;
  }

  .countdown-goal time {
    display: inline-flex;
    gap: 6px;
    align-items: center;
    justify-content: center;
    max-width: 100%;
  }

  .countdown-goal time,
  .countdown-caption {
    font-size: 12px;
    line-height: 1.7;
    color: var(--el-text-color-secondary);
  }

  .countdown-quote {
    max-width: min(620px, 100%);
    margin: 0;
    font-size: 15px;
    line-height: 1.8;
    color: var(--el-text-color-regular);
    overflow-wrap: anywhere;
  }

  .countdown-quote::before {
    display: block;
    width: 28px;
    height: 2px;
    margin: 0 auto 10px;
    content: '';
    background: var(--el-color-primary-light-7);
    border-radius: 2px;
  }

  .countdown-settings-button {
    position: absolute;
    top: 12px;
    right: 12px;
    width: 32px;
    height: 32px;
    color: var(--el-text-color-secondary);
  }

  .countdown-placeholder {
    display: grid;
    gap: 12px;
    place-items: center center;
    min-height: 120px;
    padding: 22px 36px;
    text-align: center;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 14px;
  }

  .countdown-placeholder strong {
    font-size: 14px;
    font-weight: 600;
  }

  .countdown-placeholder p {
    margin: 4px 0 0;
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }

  .countdown-hidden {
    display: flex;
    justify-content: flex-end;
  }

  .countdown-load-error {
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }

  .countdown-settings-body {
    max-height: calc(100vh - 220px);
    max-height: calc(100dvh - 220px);
    overflow-y: auto;
  }

  .countdown-date-picker {
    width: 100%;
  }

  .countdown-form-error {
    margin-bottom: 14px;
  }

  .countdown-preview {
    display: grid;
    gap: 7px;
    justify-items: center;
    padding: 14px;
    text-align: center;
    border: 1px solid var(--el-border-color-light);
    border-radius: 6px;
  }

  .countdown-preview strong {
    overflow-wrap: anywhere;
  }

  .countdown-preview p {
    margin: 0;
    color: var(--el-text-color-secondary);
    overflow-wrap: anywhere;
  }

  .countdown-caption {
    margin: 12px 0 0;
  }

  .countdown-dialog-footer,
  .countdown-footer-actions {
    display: flex;
    gap: 8px;
    align-items: center;
    justify-content: space-between;
  }

  .countdown-footer-actions {
    margin-left: auto;
  }
  /* stylelint-disable-next-line media-feature-range-notation -- Keep older Safari layouts. */
  @media (max-width: 640px) {
    .countdown-card {
      grid-template-columns: minmax(0, 1fr);
      gap: 12px;
      min-height: 200px;
      padding: 24px 44px 20px;
    }

    .countdown-number strong {
      font-size: clamp(44px, 12vw, 60px);
    }

    .countdown-quote {
      font-size: 14px;
      line-height: 1.7;
    }

    .countdown-placeholder {
      padding: 20px 24px;
    }
  }
</style>
