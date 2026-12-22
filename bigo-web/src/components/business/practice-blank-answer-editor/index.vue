<template>
  <section class="blank-editor" aria-label="填空作答">
    <header class="blank-editor-head">
      <div
        ><strong>作答</strong
        ><span class="blank-caption">共 {{ draft.answers.length }} 空，按题目顺序填写</span></div
      >
      <div class="blank-tools">
        <ElCheckbox v-model="draft.math" :disabled="disabled || readonly" @change="publish"
          >公式输入</ElCheckbox
        >
        <ElButton
          text
          :disabled="
            disabled || readonly || draft.answers.length <= 1 || !!draft.answers.at(-1)?.trim()
          "
          aria-label="减少一个空"
          @click="changeCount(-1)"
          >−</ElButton
        >
        <ElButton
          text
          :disabled="disabled || readonly || draft.answers.length >= 20"
          aria-label="增加一个空"
          @click="changeCount(1)"
          >＋</ElButton
        >
      </div>
    </header>

    <div class="blank-fields">
      <div v-for="(answer, index) in draft.answers" :key="index" class="blank-field">
        <label :for="`${editorId}-${index}`" class="blank-field-label">第 {{ index + 1 }} 空</label>
        <div v-if="draft.math" class="formula-tools" aria-label="公式快捷输入">
          <ElButton text size="small" :disabled="disabled || readonly" @click="openFraction(index)"
            >分式</ElButton
          >
          <ElButton
            text
            size="small"
            :disabled="disabled || readonly"
            @click="insertSymbol(index, 'square')"
            >x²</ElButton
          >
          <ElButton
            text
            size="small"
            :disabled="disabled || readonly"
            @click="insertSymbol(index, 'sqrt')"
            >√</ElButton
          >
          <ElButton
            text
            size="small"
            :disabled="disabled || readonly"
            @click="insertText(index, '\\pi')"
            >π</ElButton
          >
          <ElButton
            text
            size="small"
            :disabled="disabled || readonly"
            @click="insertText(index, '\\infty')"
            >∞</ElButton
          >
        </div>
        <textarea
          :id="`${editorId}-${index}`"
          :ref="(el) => setInputRef(el, index)"
          class="blank-input"
          :value="answer"
          :disabled="disabled || readonly"
          :placeholder="
            draft.math ? '直接输入公式，如 x^2、1/(x+1)，也可使用上方按钮' : '输入这一空的答案'
          "
          :aria-label="`第 ${index + 1} 空答案`"
          :rows="draft.math ? 2 : 1"
          autocomplete="off"
          autocapitalize="off"
          :spellcheck="false"
          @input="setAnswer(index, $event)"
          @keydown.ctrl.enter.prevent="requestSubmit"
          @keydown.meta.enter.prevent="requestSubmit"
        />
        <div v-if="draft.math && answer.trim()" class="formula-preview">
          <span class="blank-caption">公式预览</span>
          <div class="markdown-body" v-html="renderQuestionMarkdown(blankFormulaPreview(answer))" />
        </div>
      </div>
    </div>

    <div v-if="draft.images.length" class="blank-images">
      <div v-for="(url, index) in draft.images" :key="url" class="blank-image">
        <ElImage
          :src="url"
          :preview-src-list="draft.images"
          :initial-index="index"
          preview-teleported
          :z-index="5000"
          fit="contain"
          :draggable="false"
        />
        <ElButton
          text
          size="small"
          :disabled="disabled || uploading"
          :aria-label="`移除第 ${index + 1} 张手写图片`"
          @click="removeImage(index)"
          >移除</ElButton
        >
      </div>
    </div>

    <div class="blank-submit-actions">
      <ElButton
        type="primary"
        :loading="submitting && manualChoice === undefined"
        :disabled="disabled || uploading || readonly"
        @click="requestSubmit"
      >
        {{
          submitting && manualChoice === undefined
            ? '正在核对，请稍候'
            : needsAI
              ? '提交 AI 判分'
              : '提交答案'
        }}
      </ElButton>
      <ElButton
        :loading="uploading"
        :disabled="disabled || readonly || draft.images.length >= 8"
        @click="fileInput?.click()"
        >上传手写作答</ElButton
      >
      <span class="blank-caption">也可以在纸上完成</span>
      <ElButton
        type="success"
        plain
        :loading="submitting && manualChoice === true"
        :disabled="disabled || uploading"
        @click="emit('manual', true)"
        >标记答对</ElButton
      >
      <ElButton
        type="danger"
        plain
        :loading="submitting && manualChoice === false"
        :disabled="disabled || uploading"
        @click="emit('manual', false)"
        >标记答错</ElButton
      >
    </div>
    <p class="blank-caption blank-hint"
      >公式可用普通写法或 LaTeX；对照参考答案后可手动标记，不调用 AI。Ctrl / ⌘ + Enter 提交。</p
    >
    <input
      ref="fileInput"
      class="blank-file-input"
      type="file"
      accept="image/png,image/jpeg,image/webp,image/gif"
      multiple
      :disabled="disabled || uploading"
      @change="uploadFiles"
    />

    <ElDialog
      v-model="fractionVisible"
      title="插入分式"
      width="min(460px, calc(100vw - 24px))"
      append-to-body
      align-center
    >
      <ElForm label-position="top" @submit.prevent="insertFraction">
        <ElFormItem label="分子"><ElInput v-model="numerator" placeholder="如 x+1" /></ElFormItem>
        <ElFormItem label="分母"
          ><ElInput v-model="denominator" placeholder="如 x^2" @keyup.enter="insertFraction"
        /></ElFormItem>
        <div
          v-if="numerator || denominator"
          class="fraction-preview markdown-body"
          v-html="renderQuestionMarkdown(blankFormulaPreview(fractionText))"
        />
      </ElForm>
      <template #footer
        ><ElButton @click="fractionVisible = false">取消</ElButton
        ><ElButton type="primary" @click="insertFraction">插入</ElButton></template
      >
    </ElDialog>
  </section>
</template>

<script setup lang="ts">
  import { ElMessage } from 'element-plus'
  import {
    blankAnswerNeedsAI,
    blankQuestionUsesMath,
    blankFormulaPreview,
    readBlankAnswer,
    safeBlankImage,
    writeBlankDraft
  } from '@/utils/bigo/blank-answer'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'

  const props = withDefaults(
    defineProps<{
      modelValue?: string
      questionTitle: string
      disabled?: boolean
      readonly?: boolean
      submitting?: boolean
      manualChoice?: boolean
      uploadImage: (file: File) => Promise<string>
    }>(),
    { modelValue: '', disabled: false, readonly: false, submitting: false }
  )
  const emit = defineEmits<{
    (event: 'update:modelValue', value: string): void
    (event: 'submit'): void
    (event: 'manual', correct: boolean): void
  }>()
  const draft = ref(readBlankAnswer(props.modelValue, props.questionTitle))
  const editorId = `blank-${Math.random().toString(36).slice(2, 10)}`
  const inputs: Array<HTMLTextAreaElement | undefined> = []
  const fileInput = ref<HTMLInputElement>()
  const uploading = ref(false)
  const fractionVisible = ref(false)
  const fractionIndex = ref(0)
  const numerator = ref('')
  const denominator = ref('')
  const needsAI = computed(
    () => blankAnswerNeedsAI(draft.value) || blankQuestionUsesMath(props.questionTitle)
  )
  const fractionText = computed(
    () => `\\frac{${numerator.value || '\\square'}}{${denominator.value || '\\square'}}`
  )
  let disposed = false
  let lastEmitted = props.modelValue
  onBeforeUnmount(() => {
    disposed = true
  })
  watch(
    () => props.modelValue,
    (value) => {
      if (value !== lastEmitted) draft.value = readBlankAnswer(value, props.questionTitle)
    }
  )
  const publish = () => {
    lastEmitted = writeBlankDraft(draft.value)
    emit('update:modelValue', lastEmitted)
  }
  const setInputRef = (el: unknown, index: number) => {
    inputs[index] = el instanceof HTMLTextAreaElement ? el : undefined
  }
  const setAnswer = (index: number, event: Event) => {
    draft.value.answers[index] = (event.target as HTMLTextAreaElement).value
    publish()
  }
  const changeCount = (delta: number) => {
    if (props.disabled || props.readonly) return
    if (delta > 0 && draft.value.answers.length < 20) draft.value.answers.push('')
    if (delta < 0 && draft.value.answers.length > 1 && !draft.value.answers.at(-1)?.trim())
      draft.value.answers.pop()
    publish()
  }
  const insertText = async (index: number, text: string) => {
    if (props.disabled || props.readonly) return
    const input = inputs[index]
    const value = draft.value.answers[index] || ''
    const start = input?.selectionStart ?? value.length
    const end = input?.selectionEnd ?? start
    draft.value.answers[index] = value.slice(0, start) + text + value.slice(end)
    publish()
    await nextTick()
    input?.focus()
    input?.setSelectionRange(start + text.length, start + text.length)
  }
  const insertSymbol = (index: number, kind: 'square' | 'sqrt') => {
    const input = inputs[index]
    const selected =
      draft.value.answers[index].slice(input?.selectionStart ?? 0, input?.selectionEnd ?? 0) || 'x'
    void insertText(index, kind === 'sqrt' ? `\\sqrt{${selected}}` : `{${selected}}^{2}`)
  }
  const openFraction = (index: number) => {
    fractionIndex.value = index
    const input = inputs[index]
    numerator.value = draft.value.answers[index].slice(
      input?.selectionStart ?? 0,
      input?.selectionEnd ?? 0
    )
    denominator.value = ''
    fractionVisible.value = true
  }
  const insertFraction = () => {
    if (!fractionVisible.value) return
    if (!numerator.value.trim() || !denominator.value.trim()) {
      ElMessage.warning('请填写分子和分母')
      return
    }
    void insertText(
      fractionIndex.value,
      `\\frac{${numerator.value.trim()}}{${denominator.value.trim()}}`
    )
    fractionVisible.value = false
  }
  const requestSubmit = () => {
    if (!props.disabled && !props.readonly && !uploading.value) emit('submit')
  }
  const removeImage = (index: number) => {
    if (props.disabled || uploading.value) return
    draft.value.images.splice(index, 1)
    publish()
  }
  const uploadFiles = async (event: Event) => {
    const input = event.target as HTMLInputElement
    const files = Array.from(input.files || [])
    input.value = ''
    if (props.disabled || props.readonly || uploading.value || !files.length) return
    if (files.length + draft.value.images.length > 8) {
      ElMessage.warning('每题最多上传 8 张图片')
      return
    }
    uploading.value = true
    try {
      for (const file of files) {
        if (file.size > 10 * 1024 * 1024) throw new Error('单张图片不能超过 10MB')
        const url = safeBlankImage(await props.uploadImage(file))
        if (disposed) return
        if (!url) throw new Error('图片上传结果异常，请重试')
        draft.value.images.push(url)
        publish()
      }
    } catch (error) {
      if (!disposed)
        ElMessage.error(error instanceof Error ? error.message : '图片上传失败，请重试')
    } finally {
      uploading.value = false
    }
  }
</script>

<style scoped>
  .blank-editor {
    min-width: 0;
    margin-top: 20px;
  }

  .blank-editor-head,
  .blank-tools,
  .formula-tools,
  .blank-submit-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
  }

  .blank-editor-head {
    justify-content: space-between;
    margin-bottom: 12px;
  }

  .blank-editor-head strong {
    margin-right: 12px;
  }

  .blank-caption {
    font-size: 12px;
    line-height: 1.6;
    color: var(--el-text-color-secondary);
  }

  .blank-tools {
    gap: 2px;
  }

  .blank-tools :deep(.el-checkbox) {
    margin-right: 8px;
  }

  .blank-fields {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 14px;
  }

  .blank-field {
    min-width: 0;
    padding: 14px;
    border: 1px solid var(--el-border-color-light);
    border-radius: 8px;
  }

  .blank-field-label {
    display: block;
    margin-bottom: 6px;
    font-size: 13px;
    font-weight: 600;
    color: var(--el-text-color-regular);
  }

  .formula-tools {
    gap: 2px;
    margin-bottom: 6px;
  }

  .formula-tools :deep(.el-button) {
    min-width: 32px;
    margin-left: 0;
  }

  .blank-input {
    box-sizing: border-box;
    width: 100%;
    min-height: 46px;
    padding: 10px 12px;
    font-size: 15px;
    line-height: 1.6;
    color: var(--el-text-color-primary);
    resize: vertical;
    background: var(--el-fill-color-blank);
    border: 1px solid var(--el-border-color);
    border-radius: 6px;
  }

  .blank-input:focus {
    border-color: var(--el-color-primary);
    outline: none;
  }

  .blank-input:disabled {
    color: var(--el-text-color-secondary);
    background: var(--el-fill-color-light);
  }

  .formula-preview {
    padding-top: 8px;
    margin-top: 10px;
    overflow-x: auto;
    border-top: 1px solid var(--el-border-color-extra-light);
  }

  .formula-preview :deep(.katex) {
    font-size: 1.2em;
  }

  .blank-images {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    margin-top: 14px;
  }

  .blank-image {
    width: 130px;
    padding: 6px;
    text-align: center;
    border: 1px solid var(--el-border-color-light);
    border-radius: 8px;
  }

  .blank-image :deep(.el-image) {
    width: 100%;
    height: 110px;
    cursor: zoom-in;
  }

  .blank-submit-actions {
    margin-top: 14px;
  }

  .blank-submit-actions :deep(.el-button) {
    margin-left: 0;
  }

  .blank-hint {
    margin: 10px 0 0;
  }

  .blank-file-input {
    display: none;
  }

  .fraction-preview {
    min-height: 70px;
    padding: 12px;
    overflow-x: auto;
    text-align: center;
    background: var(--el-fill-color-extra-light);
  }

  @media (width <= 640px) {
    .blank-fields {
      grid-template-columns: minmax(0, 1fr);
    }

    .blank-editor-head {
      align-items: flex-start;
    }

    .blank-editor-head strong {
      display: block;
      margin-bottom: 2px;
    }

    .blank-submit-actions {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    .blank-submit-actions .blank-caption {
      grid-column: 1 / -1;
    }

    .blank-submit-actions :deep(.el-button) {
      width: 100%;
    }
  }
</style>
