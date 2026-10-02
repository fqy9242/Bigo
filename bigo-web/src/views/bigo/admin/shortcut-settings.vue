<template>
  <div class="shortcut-settings-page">
    <header class="page-heading">
      <div>
        <span>KEYBOARD SHORTCUTS</span>
        <h1>快捷键配置</h1>
        <p>统一管理全站快捷操作。保存后，当前打开的页面会立即使用新组合键。</p>
      </div>
      <ElTag effect="plain">全局生效</ElTag>
    </header>

    <main v-loading="loading" class="settings-card">
      <section v-for="binding in bindings" :key="binding.action" class="shortcut-row">
        <div class="shortcut-copy">
          <strong>{{ binding.label }}</strong>
          <p>{{ binding.description }}</p>
        </div>

        <button
          type="button"
          class="shortcut-recorder"
          data-shortcut-recorder="true"
          :class="{ 'is-capturing': capturingAction === binding.action }"
          :aria-label="`配置${binding.label}`"
          @click="beginCapture(binding.action)"
          @focus="beginCapture(binding.action)"
        >
          <kbd>{{ formatShortcutForPlatform(binding.shortcut, isMac) }}</kbd>
          <span>{{
            capturingAction === binding.action ? '请按下新的组合键' : '点击后直接按组合键'
          }}</span>
        </button>

        <div class="shortcut-actions">
          <ElButton text type="primary" @click="testBinding(binding)">立即测试</ElButton>
          <ElButton text @click="restoreDefault(binding)">恢复默认</ElButton>
        </div>
      </section>

      <ElAlert type="info" :closable="false" show-icon>
        快捷键必须包含 Ctrl、Alt 或 Meta（可附加 Shift），并搭配一个字母、数字或
        F1-F12；浏览器常用组合键不可占用。<span v-if="isMac">
          Mac 上 ⌥ 代表 Option，⌘ 代表 Command。</span
        >
      </ElAlert>

      <footer class="form-actions">
        <span>当前首项用于快速打开或关闭顶部的单词翻译窗口。</span>
        <ElButton type="primary" :loading="saving" :disabled="!bindings.length" @click="save">
          保存并应用
        </ElButton>
      </footer>
    </main>
  </div>
</template>

<script setup lang="ts">
  import { fetchAdminShortcutSettings, fetchSaveShortcutSettings } from '@/api/bigo'
  import {
    SHORTCUTS_UPDATED_EVENT,
    TRANSLATOR_TOGGLE_ACTION,
    TRANSLATOR_TOGGLE_EVENT,
    formatShortcutForPlatform,
    isApplePlatform,
    shortcutFromKeyboardEvent
  } from '@/utils/bigo/shortcut'

  defineOptions({ name: 'AdminShortcutSettings' })

  const loading = ref(false)
  const saving = ref(false)
  const capturingAction = ref('')
  const bindings = ref<Api.Bigo.ShortcutBinding[]>([])
  const isMac = isApplePlatform()

  async function load(): Promise<void> {
    loading.value = true
    try {
      const result = await fetchAdminShortcutSettings()
      bindings.value = (result.bindings || []).map((binding) => ({ ...binding }))
    } finally {
      loading.value = false
    }
  }

  function beginCapture(action: string): void {
    capturingAction.value = action
  }

  function finishCapture(action?: string): void {
    if (action && capturingAction.value !== action) return
    capturingAction.value = ''
  }

  function blurActiveRecorder(): void {
    const active = document.activeElement
    if (active instanceof HTMLElement && active.dataset.shortcutRecorder === 'true') {
      active.blur()
    }
  }

  function captureShortcut(event: KeyboardEvent, binding: Api.Bigo.ShortcutBinding): void {
    if (event.key === 'Tab') {
      finishCapture()
      return
    }
    if (event.key === 'Escape') {
      event.preventDefault()
      event.stopPropagation()
      finishCapture()
      blurActiveRecorder()
      return
    }
    if (['Control', 'Alt', 'Shift', 'Meta'].includes(event.key)) {
      event.preventDefault()
      event.stopPropagation()
      return
    }

    event.preventDefault()
    event.stopPropagation()

    const shortcut = shortcutFromKeyboardEvent(event)
    if (!shortcut) {
      ElMessage.warning('该组合键无效或与浏览器常用快捷键冲突')
      return
    }
    binding.shortcut = shortcut
    finishCapture()
    blurActiveRecorder()
  }

  function handleRecorderKeydown(event: KeyboardEvent): void {
    if (!capturingAction.value) return
    const binding = bindings.value.find((item) => item.action === capturingAction.value)
    if (!binding) {
      finishCapture()
      return
    }
    captureShortcut(event, binding)
  }

  function handleCapturePointerDown(event: PointerEvent): void {
    if (!capturingAction.value) return
    const target = event.target instanceof Element ? event.target : undefined
    if (!target?.closest('[data-shortcut-recorder="true"]')) finishCapture()
  }

  function restoreDefault(binding: Api.Bigo.ShortcutBinding): void {
    binding.shortcut = binding.defaultShortcut
  }

  function testBinding(binding: Api.Bigo.ShortcutBinding): void {
    window.dispatchEvent(
      new CustomEvent(SHORTCUTS_UPDATED_EVENT, { detail: { bindings: bindings.value } })
    )
    if (binding.action === TRANSLATOR_TOGGLE_ACTION) {
      window.dispatchEvent(new Event(TRANSLATOR_TOGGLE_EVENT))
      return
    }
    ElMessage.info('该功能暂无可视化测试动作')
  }

  async function save(): Promise<void> {
    saving.value = true
    try {
      const result = await fetchSaveShortcutSettings({
        bindings: bindings.value.map(({ action, shortcut }) => ({ action, shortcut }))
      })
      bindings.value = (result.bindings || []).map((binding) => ({ ...binding }))
      window.dispatchEvent(
        new CustomEvent(SHORTCUTS_UPDATED_EVENT, { detail: { bindings: result.bindings } })
      )
      ElMessage.success('快捷键配置已保存并生效')
    } finally {
      saving.value = false
    }
  }

  onMounted(() => {
    window.addEventListener('keydown', handleRecorderKeydown, true)
    window.addEventListener('pointerdown', handleCapturePointerDown, true)
    void load()
  })
  onBeforeUnmount(() => {
    window.removeEventListener('keydown', handleRecorderKeydown, true)
    window.removeEventListener('pointerdown', handleCapturePointerDown, true)
  })
</script>

<style lang="scss" scoped>
  .shortcut-settings-page {
    min-height: 100%;
    padding: 24px;
    background: #f5f7fa;
  }

  .page-heading,
  .settings-card {
    max-width: 900px;
    margin-inline: auto;
  }

  .page-heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    margin-bottom: 18px;

    > div > span {
      color: #64748b;
      font-size: 11px;
      font-weight: 700;
      letter-spacing: 0.12em;
    }

    h1 {
      margin: 5px 0;
      color: #0f172a;
      font-size: 28px;
    }

    p {
      margin: 0;
      color: #64748b;
    }
  }

  .settings-card {
    padding: 24px;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 14px;
    box-shadow: 0 10px 28px rgb(15 23 42 / 5%);
  }

  .shortcut-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 240px auto;
    gap: 18px;
    align-items: center;
    padding: 18px 0 22px;

    & + & {
      border-top: 1px solid var(--el-border-color-lighter);
    }
  }

  .shortcut-actions {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
  }

  .shortcut-copy {
    strong {
      color: var(--el-text-color-primary);
      font-size: 15px;
    }

    p {
      margin: 7px 0 0;
      color: var(--el-text-color-secondary);
      font-size: 13px;
      line-height: 1.6;
    }
  }

  .shortcut-recorder {
    display: flex;
    flex-direction: column;
    gap: 6px;
    align-items: center;
    padding: 12px 16px;
    color: var(--el-text-color-regular);
    cursor: pointer;
    background: var(--el-fill-color-light);
    border: 1px solid var(--el-border-color);
    border-radius: 10px;
    outline: none;
    transition: 0.18s ease;

    kbd {
      color: var(--el-text-color-primary);
      font:
        650 14px ui-monospace,
        SFMono-Regular,
        Consolas,
        monospace;
    }

    span {
      color: var(--el-text-color-secondary);
      font-size: 11px;
    }

    &:hover,
    &:focus-visible,
    &.is-capturing {
      border-color: var(--el-color-primary-light-5);
      box-shadow: 0 0 0 3px var(--el-color-primary-light-9);
    }
  }

  .form-actions {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 18px;
    padding-top: 22px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }

  @media (max-width: 720px) {
    .shortcut-settings-page {
      padding: 14px;
    }

    .page-heading,
    .form-actions {
      align-items: flex-start;
      flex-direction: column;
    }

    .settings-card {
      padding: 18px;
    }

    .shortcut-row {
      grid-template-columns: 1fr;
    }

    .shortcut-recorder,
    .shortcut-actions,
    .form-actions .el-button {
      width: 100%;
    }

    .shortcut-actions {
      flex-direction: row;
      justify-content: flex-end;
    }
  }
</style>
