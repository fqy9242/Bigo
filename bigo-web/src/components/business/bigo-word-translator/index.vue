<template>
  <div class="word-translator">
    <ElTooltip content="查单词 / 翻译" placement="bottom">
      <ArtIconButton icon="ri:book-2-line" class="translator-trigger" @click="open" />
    </ElTooltip>

    <ElDialog
      v-model="visible"
      title=""
      width="min(480px, calc(100vw - 28px))"
      class="translator-dialog"
      append-to-body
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
          <ElSelect v-model="targetLanguage" class="target-select" aria-label="目标语言">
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
        <div class="translation-lines">
          <strong v-for="line in result.translations" :key="line">{{ line }}</strong>
        </div>
        <ul v-if="result.explains.length" class="explain-list">
          <li v-for="explain in result.explains" :key="explain">{{ explain }}</li>
        </ul>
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
  import type { InputInstance } from 'element-plus'
  import { fetchTranslateText } from '@/api/bigo'

  defineOptions({ name: 'BigoWordTranslator' })

  const visible = ref(false)
  const loading = ref(false)
  const query = ref('')
  const targetLanguage = ref('auto')
  const result = ref<Api.Bigo.TranslationResult | null>(null)
  const errorMessage = ref('')
  const inputRef = ref<InputInstance>()

  function open(): void {
    const selectedText = window.getSelection()?.toString().trim() || ''
    if (selectedText && selectedText.length <= 500) query.value = selectedText
    visible.value = true
    nextTick(() => inputRef.value?.focus())
  }

  async function translate(): Promise<void> {
    const text = query.value.trim()
    if (!text || loading.value) return
    loading.value = true
    errorMessage.value = ''
    try {
      result.value = await fetchTranslateText(text, targetLanguage.value)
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
</script>

<style lang="scss">
  .translator-dialog {
    overflow: hidden;
    border-radius: 18px;

    .el-dialog__header {
      display: none;
    }

    .el-dialog__body {
      padding: 24px;
    }
  }
</style>

<style lang="scss" scoped>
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

  .explain-list {
    display: grid;
    gap: 7px;
    padding: 14px 0 0 20px;
    margin: 14px 0 0;
    font-size: 13px;
    line-height: 1.55;
    color: var(--art-text-gray-700);
    border-top: 1px solid var(--art-card-border);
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
