<template>
  <div class="word-translator">
    <ElTooltip :content="`查单词 / 翻译（${displayShortcut}）`" placement="bottom">
      <button type="button" class="translator-trigger" aria-label="打开单词翻译" @click="open">
        <ArtSvgIcon icon="ri:book-2-line" />
        <span>翻译</span>
      </button>
    </ElTooltip>

    <ElDialog
      v-model="visible"
      title=""
      width="min(480px, calc(100vw - 28px))"
      class="translator-dialog"
      modal-class="translator-overlay"
      append-to-body
      align-center
      :z-index="dialogZIndex"
      destroy-on-close
      @closed="resetTransientState"
    >
      <div class="translator-heading">
        <span class="translator-mark"><ArtSvgIcon icon="ri:translate-2" /></span>
        <div>
          <h2>随手查词</h2>
          <p>输入单词或短语，回车即可查询</p>
        </div>
      </div>

      <div class="translator-compose">
        <ElInput
          ref="inputRef"
          v-model="query"
          type="textarea"
          :rows="2"
          :maxlength="500"
          resize="none"
          placeholder="例如：ubiquitous"
          @keydown.enter.exact.prevent="translate"
        />
        <div class="compose-footer">
          <ElSelect
            v-model="targetLanguage"
            class="target-select"
            aria-label="目标语言"
            :teleported="false"
          >
            <ElOption label="自动中英互译" value="auto" />
            <ElOption label="译为中文" value="zh-CHS" />
            <ElOption label="译为英文" value="en" />
            <ElOption label="译为日文" value="ja" />
            <ElOption label="译为韩文" value="ko" />
          </ElSelect>
          <ElButton type="primary" :loading="loading" :disabled="!query.trim()" @click="translate">
            查询
          </ElButton>
        </div>
      </div>

      <div v-if="errorMessage" class="translator-error">
        <ArtSvgIcon icon="ri:information-line" />
        <span>{{ errorMessage }}</span>
      </div>

      <section v-if="result" class="translation-result" aria-live="polite">
        <div class="result-main">
          <div>
            <span class="source-word">{{ result.sourceText }}</span>
            <div v-if="result.usPhonetic || result.ukPhonetic || result.phonetic" class="phonetics">
              <span v-if="result.ukPhonetic">英 /{{ result.ukPhonetic }}/</span>
              <span v-if="result.usPhonetic">美 /{{ result.usPhonetic }}/</span>
              <span v-else-if="result.phonetic">/{{ result.phonetic }}/</span>
            </div>
          </div>
          <ElButton text circle aria-label="复制译文" @click="copyTranslation">
            <ArtSvgIcon icon="ri:file-copy-line" />
          </ElButton>
        </div>
        <div v-if="primaryTranslations.length" class="translation-lines">
          <strong v-for="line in primaryTranslations" :key="line">{{ line }}</strong>
        </div>
        <div v-if="dictionaryEntries.length" class="dictionary-section">
          <p class="dictionary-label">词典释义</p>
          <div
            v-for="entry in dictionaryEntries"
            :key="entry.raw"
            class="dictionary-entry"
            :class="{ 'without-pos': !entry.partOfSpeech }"
          >
            <span v-if="entry.partOfSpeech" class="part-of-speech">{{ entry.partOfSpeech }}</span>
            <span class="meaning-text">{{ entry.meaning }}</span>
          </div>
        </div>
        <p class="provider-note">{{ result.providerAttribution }}</p>
      </section>

      <div v-else-if="!errorMessage" class="translator-placeholder">
        <span>EN</span>
        <i></i>
        <span>中</span>
        <p>适合学习过程中快速查单词、短语和简短句子</p>
      </div>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
  import { useZIndex, type InputInstance } from 'element-plus'
  import { fetchShortcutSettings, fetchTranslateText } from '@/api/bigo'
  import { parseDictionaryExplains, selectPrimaryTranslations } from '@/utils/bigo/translation'
  import {
    DEFAULT_TRANSLATOR_SHORTCUT,
    SHORTCUTS_UPDATED_EVENT,
    TRANSLATOR_TOGGLE_ACTION,
    TRANSLATOR_TOGGLE_EVENT,
    eventMatchesShortcut,
    formatShortcutForPlatform,
    isApplePlatform,
    normalizeShortcut
  } from '@/utils/bigo/shortcut'

  defineOptions({ name: 'BigoWordTranslator' })

  const visible = ref(false)
  const loading = ref(false)
  const query = ref('')
  const targetLanguage = ref('auto')
  const result = ref<Api.Bigo.TranslationResult | null>(null)
  const errorMessage = ref('')
  const inputRef = ref<InputInstance>()
  const shortcut = ref(DEFAULT_TRANSLATOR_SHORTCUT)
  const dialogZIndex = ref<number>()
  const { nextZIndex } = useZIndex()
  const displayShortcut = computed(() =>
    formatShortcutForPlatform(shortcut.value, isApplePlatform())
  )
  const dictionaryEntries = computed(() => parseDictionaryExplains(result.value?.explains || []))
  const primaryTranslations = computed(() =>
    selectPrimaryTranslations(result.value?.translations || [], result.value?.explains || [])
  )

  function open(): void {
    dialogZIndex.value = nextZIndex()
    const selectedText = window.getSelection()?.toString().trim() || ''
    if (selectedText && selectedText.length <= 500) query.value = selectedText
    visible.value = true
    nextTick(() => inputRef.value?.focus())
  }

  function toggle(): void {
    if (visible.value) {
      visible.value = false
      return
    }
    open()
  }

  function applyShortcutSettings(settings?: Api.Bigo.ShortcutSettings): void {
    const configured = settings?.bindings?.find(
      (binding) => binding.action === TRANSLATOR_TOGGLE_ACTION
    )?.shortcut
    shortcut.value = normalizeShortcut(configured) || DEFAULT_TRANSLATOR_SHORTCUT
  }

  async function loadShortcut(): Promise<void> {
    try {
      applyShortcutSettings(await fetchShortcutSettings())
    } catch {
      shortcut.value = DEFAULT_TRANSLATOR_SHORTCUT
    }
  }

  function handleGlobalShortcut(event: KeyboardEvent): void {
    if (
      event.target instanceof Element &&
      event.target.closest('[data-shortcut-recorder="true"]')
    ) {
      return
    }
    if (event.repeat || !eventMatchesShortcut(event, shortcut.value)) return
    event.preventDefault()
    event.stopPropagation()
    toggle()
  }

  function handleShortcutUpdate(event: Event): void {
    const detail = (event as CustomEvent<Api.Bigo.ShortcutSettings>).detail
    applyShortcutSettings(detail)
  }

  function handleToggleRequest(): void {
    toggle()
  }

  async function translate(): Promise<void> {
    const text = query.value.trim()
    if (!text || loading.value) return
    loading.value = true
    errorMessage.value = ''
    try {
      const translated = await fetchTranslateText(text, targetLanguage.value)
      if (!translated.translations.length && !translated.explains.length) {
        result.value = null
        errorMessage.value = '翻译服务未返回可用结果，请换一个词或稍后重试'
        return
      }
      result.value = translated
    } catch (error) {
      result.value = null
      errorMessage.value = error instanceof Error ? error.message : '查询失败，请稍后重试'
    } finally {
      loading.value = false
    }
  }

  async function copyTranslation(): Promise<void> {
    if (!result.value) return
    const text = [...result.value.translations, ...result.value.explains].join('\n')
    await navigator.clipboard.writeText(text)
    ElMessage.success('译文已复制')
  }

  function resetTransientState(): void {
    loading.value = false
    errorMessage.value = ''
  }

  onMounted(() => {
    void loadShortcut()
    window.addEventListener('keydown', handleGlobalShortcut, true)
    window.addEventListener(SHORTCUTS_UPDATED_EVENT, handleShortcutUpdate)
    window.addEventListener(TRANSLATOR_TOGGLE_EVENT, handleToggleRequest)
  })

  onBeforeUnmount(() => {
    window.removeEventListener('keydown', handleGlobalShortcut, true)
    window.removeEventListener(SHORTCUTS_UPDATED_EVENT, handleShortcutUpdate)
    window.removeEventListener(TRANSLATOR_TOGGLE_EVENT, handleToggleRequest)
  })
</script>

<style lang="scss">
  .translator-dialog {
    display: flex;
    flex-direction: column;
    max-height: calc(100dvh - 32px);
    margin: auto !important;
    overflow: hidden;
    border-radius: 18px;

    .el-dialog__header {
      display: none;
    }

    .el-dialog__body {
      min-height: 0;
      padding: 24px !important;
      overflow-y: auto;
    }
  }

  .translator-overlay {
    .el-overlay-dialog {
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 16px;
      overflow: auto;
    }
  }
</style>

<style lang="scss" scoped>
  .word-translator {
    flex: 0 0 auto;
  }

  .translator-trigger {
    display: inline-flex;
    gap: 5px;
    align-items: center;
    justify-content: center;
    min-width: 58px;
    height: 34px;
    padding: 0 10px;
    color: var(--art-text-gray-700);
    font-size: 12px;
    cursor: pointer;
    background: transparent;
    border: 1px solid var(--art-card-border);
    border-radius: 9px;
    transition: 0.18s ease;

    &:hover,
    &:focus-visible {
      color: var(--el-color-primary);
      background: var(--el-color-primary-light-9);
      border-color: var(--el-color-primary-light-7);
      outline: none;
    }
  }

  .translator-heading {
    display: flex;
    gap: 12px;
    align-items: center;
    margin-bottom: 20px;

    h2 {
      margin: 0;
      font-size: 20px;
      color: var(--art-text-gray-900);
    }

    p {
      margin: 4px 0 0;
      font-size: 12px;
      color: var(--art-text-gray-500);
    }
  }

  .translator-mark {
    display: grid;
    width: 42px;
    height: 42px;
    font-size: 20px;
    color: #315fba;
    background: #edf3ff;
    border-radius: 12px;
    place-items: center;
  }

  .translator-compose {
    padding: 12px;
    background: var(--art-bg-color);
    border: 1px solid var(--art-card-border);
    border-radius: 14px;

    :deep(.el-textarea__inner) {
      padding: 4px;
      background: transparent;
      box-shadow: none;
    }
  }

  .compose-footer {
    display: flex;
    gap: 10px;
    justify-content: space-between;
    padding-top: 10px;
    margin-top: 8px;
    border-top: 1px solid var(--art-card-border);
  }

  .target-select {
    width: 150px;
  }

  .translator-error {
    display: flex;
    gap: 8px;
    align-items: flex-start;
    padding: 12px 14px;
    margin-top: 14px;
    font-size: 13px;
    line-height: 1.6;
    color: #b45309;
    background: #fffbeb;
    border: 1px solid #fde68a;
    border-radius: 10px;
  }

  .translation-result {
    padding: 18px;
    margin-top: 16px;
    background: color-mix(in srgb, var(--art-main-bg-color) 60%, transparent);
    border: 1px solid var(--art-card-border);
    border-radius: 14px;
  }

  .result-main {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
  }

  .source-word {
    font-family: ui-serif, Georgia, serif;
    font-size: 22px;
    font-weight: 650;
    color: var(--art-text-gray-900);
  }

  .phonetics {
    display: flex;
    flex-wrap: wrap;
    gap: 12px;
    margin-top: 5px;
    font-size: 12px;
    color: var(--art-text-gray-500);
  }

  .translation-lines {
    display: grid;
    gap: 5px;
    margin-top: 17px;

    strong {
      font-size: 16px;
      font-weight: 600;
      line-height: 1.55;
      color: #315fba;
    }
  }

  .dictionary-section {
    display: grid;
    gap: 10px;
    padding-top: 14px;
    margin: 14px 0 0;
    border-top: 1px solid var(--art-card-border);
  }

  .dictionary-label {
    margin: 0;
    color: var(--art-text-gray-400);
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.08em;
  }

  .dictionary-entry {
    display: grid;
    grid-template-columns: 40px minmax(0, 1fr);
    gap: 8px;
    align-items: baseline;
    font-size: 14px;
    line-height: 1.7;
  }

  .dictionary-entry.without-pos {
    grid-template-columns: minmax(0, 1fr);
  }

  .part-of-speech {
    color: var(--art-text-gray-400);
    font-family: ui-serif, Georgia, serif;
    font-size: 13px;
    font-style: italic;
  }

  .meaning-text {
    color: var(--art-text-gray-800);
  }

  .provider-note {
    margin: 14px 0 0;
    font-size: 11px;
    color: var(--art-text-gray-400);
    text-align: right;
  }

  .translator-placeholder {
    display: grid;
    grid-template-columns: auto 42px auto;
    gap: 10px;
    align-items: center;
    justify-content: center;
    min-height: 138px;
    color: var(--art-text-gray-400);

    span {
      font:
        600 18px ui-serif,
        Georgia,
        serif;
    }

    i {
      height: 1px;
      background: var(--art-card-border);
    }

    p {
      grid-column: 1 / -1;
      margin: 0;
      font-size: 12px;
      text-align: center;
    }
  }

  @media (max-width: 640px) {
    .translator-trigger {
      width: 34px;
      min-width: 34px;
      padding: 0;

      span {
        display: none;
      }
    }

    .translator-dialog .el-dialog__body {
      padding: 19px;
    }

    .compose-footer {
      align-items: stretch;
      flex-direction: column;
    }

    .target-select,
    .compose-footer .el-button {
      width: 100%;
    }
  }
</style>
