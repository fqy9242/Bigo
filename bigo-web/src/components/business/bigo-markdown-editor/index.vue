<template>
  <div
    class="bigo-markdown-editor"
    :class="{
      'is-immersive': experience === 'immersive',
      'is-focus-mode': focusMode,
      'is-disabled': disabled
    }"
  >
    <div class="md-toolbar">
      <div class="tool-group">
        <ElTooltip content="标题" placement="top">
          <ElButton size="small" text :disabled="disabled" @click="prefixLine('### ')">
            <span class="tool-text">H</span>
          </ElButton>
        </ElTooltip>
        <ElTooltip content="加粗" placement="top">
          <ElButton
            size="small"
            text
            :disabled="disabled"
            @click="wrapSelection('**', '**', '加粗文本')"
          >
            <strong class="tool-text">B</strong>
          </ElButton>
        </ElTooltip>
        <ElTooltip content="斜体" placement="top">
          <ElButton
            size="small"
            text
            :disabled="disabled"
            @click="wrapSelection('*', '*', '斜体文本')"
          >
            <em class="tool-text">I</em>
          </ElButton>
        </ElTooltip>
        <ElTooltip content="行内代码" placement="top">
          <ElButton size="small" text :disabled="disabled" @click="wrapSelection('`', '`', 'code')">
            <span class="tool-text code">`</span>
          </ElButton>
        </ElTooltip>
        <ElTooltip content="引用" placement="top">
          <ElButton size="small" text :disabled="disabled" @click="prefixLine('> ')">
            <span class="tool-text">“</span>
          </ElButton>
        </ElTooltip>
        <ElTooltip content="无序列表" placement="top">
          <ElButton size="small" text :disabled="disabled" @click="prefixLine('- ')">
            <ElIcon><List /></ElIcon>
          </ElButton>
        </ElTooltip>
        <ElTooltip content="有序列表" placement="top">
          <ElButton size="small" text :disabled="disabled" @click="prefixLine('1. ')">
            <span class="tool-text ordered-list">1.</span>
          </ElButton>
        </ElTooltip>
        <ElTooltip content="链接" placement="top">
          <ElButton size="small" text :disabled="disabled" @click="insertLink">
            <ElIcon><Link /></ElIcon>
          </ElButton>
        </ElTooltip>
        <ElTooltip content="图片" placement="top">
          <ElButton
            size="small"
            text
            :disabled="disabled"
            :loading="imageProcessing"
            @click="openImagePicker"
          >
            <ElIcon><Picture /></ElIcon>
          </ElButton>
        </ElTooltip>
      </div>

      <div class="view-controls">
        <ElSegmented v-model="mode" size="small" :options="modeOptions" />
        <ElTooltip :content="focusMode ? '退出专注模式' : '专注模式'" placement="top">
          <ElButton
            v-if="experience === 'immersive'"
            class="focus-button"
            size="small"
            text
            :disabled="disabled"
            :aria-label="focusMode ? '退出专注模式' : '进入专注模式'"
            @click="focusMode = !focusMode"
          >
            <ElIcon><FullScreen /></ElIcon>
          </ElButton>
        </ElTooltip>
      </div>
    </div>

    <div
      ref="editorBodyRef"
      class="md-editor-body"
      :class="[`is-${mode}`, { 'is-resizing': splitDragging }]"
      :style="editorBodyStyle"
    >
      <textarea
        v-show="mode !== 'preview'"
        ref="textareaRef"
        class="md-input"
        :value="editorValue"
        :placeholder="placeholder"
        :disabled="disabled"
        :style="{ minHeight: `${minHeight}px` }"
        @input="onInput"
        @blur="emit('blur')"
        @keydown="handleKeydown"
        @paste="handlePaste"
        @drop.prevent="handleDrop"
        @dragover.prevent
      />
      <button
        v-if="mode === 'split'"
        type="button"
        class="md-split-resizer"
        role="separator"
        aria-label="调整编辑区与预览区宽度"
        aria-orientation="vertical"
        :aria-valuemin="splitRatioMinimum"
        :aria-valuemax="splitRatioMaximum"
        :aria-valuenow="Math.round(splitRatio)"
        title="拖动调整宽度，双击恢复均分"
        @pointerdown="startSplitResize"
        @keydown="handleSplitResizeKeydown"
        @dblclick="resetSplitRatio"
      >
        <span aria-hidden="true" />
      </button>
      <div
        v-show="mode !== 'edit'"
        class="md-preview markdown-body"
        :style="{ minHeight: `${minHeight}px` }"
        v-highlight
        v-html="previewHtml"
      />
    </div>

    <div class="md-footer">
      <span>
        {{ imageProcessing ? '图片处理中' : `${editorValue.length} 字符` }}
        <template v-if="experience === 'immersive'"> · Markdown 源文实时保存 </template>
      </span>
      <span v-if="lastImageName">{{ lastImageName }}</span>
    </div>

    <input
      ref="fileInputRef"
      class="hidden-file-input"
      type="file"
      accept="image/png,image/jpeg,image/webp,image/gif"
      multiple
      :disabled="disabled"
      @change="handleFileChange"
    />
  </div>
</template>

<script setup lang="ts">
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'
  import {
    adjustMarkdownLineIndent,
    continueMarkdownList,
    getMarkdownEditorValue,
    prefixMarkdownLines,
    type MarkdownTextEditResult
  } from '@/utils/bigo/markdown-editor'
  import '@/assets/styles/core/md.scss'
  import { FullScreen, Link, List, Picture } from '@element-plus/icons-vue'
  import { ElMessage } from 'element-plus'

  defineOptions({ name: 'BigoMarkdownEditor' })

  const props = withDefaults(
    defineProps<{
      modelValue?: string
      placeholder?: string
      minHeight?: number
      uploadImage?: (file: File) => Promise<string>
      disabled?: boolean
      experience?: 'classic' | 'immersive'
    }>(),
    {
      modelValue: '',
      placeholder: '',
      minHeight: 260,
      disabled: false,
      experience: 'classic'
    }
  )

  const emit = defineEmits<{
    (event: 'update:modelValue', value: string): void
    (event: 'blur'): void
  }>()

  type EditorMode = 'edit' | 'split' | 'preview'

  const mode = ref<EditorMode>(props.experience === 'immersive' ? 'split' : 'edit')
  const focusMode = ref(false)
  const editorBodyRef = ref<HTMLElement>()
  const textareaRef = ref<HTMLTextAreaElement>()
  const fileInputRef = ref<HTMLInputElement>()
  const imageProcessing = ref(false)
  const lastImageName = ref('')
  const splitRatio = ref(50)
  const splitDragging = ref(false)
  const splitRatioMinimum = 24
  const splitRatioMaximum = 76
  const splitRatioStorageKey = 'bigo.markdown-editor.split-ratio'
  let previousBodyCursor = ''
  let previousBodyUserSelect = ''
  const modeOptions = computed(() => {
    if (props.experience === 'immersive') {
      return [
        { label: '源文', value: 'edit' },
        { label: '双栏', value: 'split' },
        { label: '预览', value: 'preview' }
      ]
    }
    return [
      { label: '编辑', value: 'edit' },
      { label: '预览', value: 'preview' }
    ]
  })

  const editorValue = computed(() => getMarkdownEditorValue(props.modelValue))
  const previewHtml = computed(() => renderQuestionMarkdown(editorValue.value))
  const editorBodyStyle = computed<Record<string, string>>(() => ({
    minHeight: `${props.minHeight}px`,
    '--editor-split-ratio': `${splitRatio.value}%`
  }))

  const onInput = (event: Event) => {
    const target = event.target as HTMLTextAreaElement
    emit('update:modelValue', target.value)
  }

  const handleKeydown = (event: KeyboardEvent) => {
    if (event.key === 'Escape' && focusMode.value) {
      focusMode.value = false
      return
    }
    if (event.key === 'Tab') {
      event.preventDefault()
      const textarea = event.currentTarget as HTMLTextAreaElement
      const lineStart =
        textarea.value.lastIndexOf('\n', Math.max(0, textarea.selectionStart - 1)) + 1
      const currentLine = textarea.value.slice(lineStart, textarea.selectionStart)
      if (
        event.shiftKey ||
        textarea.selectionStart !== textarea.selectionEnd ||
        /^\s*(?:[-+*]|\d+[.)])\s+/.test(currentLine)
      ) {
        applyTextEdit(
          adjustMarkdownLineIndent(
            textarea.value,
            textarea.selectionStart,
            textarea.selectionEnd,
            event.shiftKey
          )
        )
      } else {
        replaceRange(textarea.selectionStart, textarea.selectionEnd, '  ', 2, 2)
      }
      return
    }
    if (event.key === 'Enter' && !event.shiftKey && !event.ctrlKey && !event.metaKey) {
      const textarea = event.currentTarget as HTMLTextAreaElement
      if (textarea.selectionStart === textarea.selectionEnd) {
        const edit = continueMarkdownList(textarea.value, textarea.selectionStart)
        if (edit) {
          event.preventDefault()
          applyTextEdit(edit)
          return
        }
      }
      return
    }
    if (!(event.ctrlKey || event.metaKey)) {
      return
    }
    if (event.key.toLowerCase() === 'b') {
      event.preventDefault()
      wrapSelection('**', '**', '加粗文本')
    } else if (event.key.toLowerCase() === 'i') {
      event.preventDefault()
      wrapSelection('*', '*', '斜体文本')
    }
  }

  const openImagePicker = () => {
    if (props.disabled) {
      return
    }
    fileInputRef.value?.click()
  }

  const handleFileChange = async (event: Event) => {
    const target = event.target as HTMLInputElement
    const files = Array.from(target.files || [])
    target.value = ''
    await insertImageFiles(files)
  }

  const handlePaste = async (event: ClipboardEvent) => {
    if (props.disabled) {
      return
    }
    const files = extractClipboardImages(event)
    if (files.length === 0) {
      return
    }

    event.preventDefault()
    await insertImageFiles(files)
  }

  const handleDrop = async (event: DragEvent) => {
    if (props.disabled) {
      return
    }
    const files = Array.from(event.dataTransfer?.files || []).filter((file) =>
      file.type.startsWith('image/')
    )
    if (files.length === 0) {
      return
    }
    await insertImageFiles(files)
  }

  const extractClipboardImages = (event: ClipboardEvent) => {
    const data = event.clipboardData
    if (!data) {
      return []
    }

    const itemFiles = Array.from(data.items || [])
      .filter((item) => item.kind === 'file' && item.type.startsWith('image/'))
      .map((item) => item.getAsFile())
      .filter(Boolean) as File[]

    if (itemFiles.length > 0) {
      return itemFiles
    }

    return Array.from(data.files || []).filter((file) => file.type.startsWith('image/'))
  }

  const insertImageFiles = async (files: File[]) => {
    const images = files.filter(isSupportedImage)
    if (images.length === 0) {
      ElMessage.warning('仅支持 png、jpg、webp、gif 图片')
      return
    }

    imageProcessing.value = true
    try {
      const snippets: string[] = []
      for (const file of images) {
        const imageURL = props.uploadImage
          ? await props.uploadImage(await prepareImageFile(file))
          : await imageToDataURL(file)
        const alt =
          file.name
            .replace(/\.[^.]+$/, '')
            .replace(/[)\]]/g, '')
            .trim() || 'image'
        snippets.push(`![${alt}](${imageURL})`)
        lastImageName.value = file.name
      }
      insertText(`\n${snippets.join('\n')}\n`)
    } finally {
      imageProcessing.value = false
    }
  }

  const isSupportedImage = (file: File) => {
    return ['image/png', 'image/jpeg', 'image/webp', 'image/gif'].includes(file.type)
  }

  const prepareImageFile = async (file: File) => {
    if (file.type === 'image/gif') {
      return file
    }
    return compressImage(file)
  }

  const imageToDataURL = async (file: File) => {
    const prepared = await prepareImageFile(file)
    return readFileAsDataURL(prepared)
  }

  const compressImage = async (file: File) => {
    const image = await loadImage(file)
    const maxSide = 1280
    const scale = Math.min(1, maxSide / image.width, maxSide / image.height)
    const width = Math.max(1, Math.round(image.width * scale))
    const height = Math.max(1, Math.round(image.height * scale))

    const canvas = document.createElement('canvas')
    canvas.width = width
    canvas.height = height
    const context = canvas.getContext('2d')
    if (!context) {
      return file
    }

    context.drawImage(image, 0, 0, width, height)
    const mime = file.type === 'image/png' ? 'image/png' : 'image/jpeg'
    const blob = await canvasToBlob(canvas, mime, mime === 'image/jpeg' ? 0.82 : undefined)
    return new File([blob], file.name, {
      type: blob.type || mime,
      lastModified: Date.now()
    })
  }

  const canvasToBlob = (canvas: HTMLCanvasElement, type: string, quality?: number) => {
    return new Promise<Blob>((resolve, reject) => {
      canvas.toBlob(
        (blob) => {
          if (blob) {
            resolve(blob)
            return
          }
          reject(new Error('图片压缩失败'))
        },
        type,
        quality
      )
    })
  }

  const loadImage = (file: File) => {
    return new Promise<HTMLImageElement>((resolve, reject) => {
      const url = URL.createObjectURL(file)
      const image = new Image()
      image.onload = () => {
        URL.revokeObjectURL(url)
        resolve(image)
      }
      image.onerror = () => {
        URL.revokeObjectURL(url)
        reject(new Error('图片读取失败'))
      }
      image.src = url
    })
  }

  const readFileAsDataURL = (file: File) => {
    return new Promise<string>((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = () => resolve(String(reader.result || ''))
      reader.onerror = () => reject(reader.error || new Error('图片读取失败'))
      reader.readAsDataURL(file)
    })
  }

  const wrapSelection = (before: string, after: string, fallback: string) => {
    const textarea = ensureEditMode()
    const start = textarea.selectionStart
    const end = textarea.selectionEnd
    const selected = textarea.value.slice(start, end) || fallback
    replaceRange(
      start,
      end,
      `${before}${selected}${after}`,
      before.length,
      before.length + selected.length
    )
  }

  const prefixLine = (prefix: string) => {
    const textarea = ensureEditMode()
    applyTextEdit(
      prefixMarkdownLines(textarea.value, textarea.selectionStart, textarea.selectionEnd, prefix)
    )
  }

  const insertLink = () => {
    const textarea = ensureEditMode()
    const start = textarea.selectionStart
    const end = textarea.selectionEnd
    const selected = textarea.value.slice(start, end) || '链接文字'
    replaceRange(start, end, `[${selected}](https://)`, 1, 1 + selected.length)
  }

  const insertText = (text: string) => {
    const textarea = ensureEditMode()
    replaceRange(textarea.selectionStart, textarea.selectionEnd, text, text.length, text.length)
  }

  const ensureEditMode = () => {
    if (props.disabled) {
      throw new Error('Markdown editor is disabled')
    }
    if (mode.value === 'preview') {
      mode.value = props.experience === 'immersive' ? 'split' : 'edit'
    }
    const textarea = textareaRef.value
    if (!textarea) {
      throw new Error('Markdown editor is not mounted')
    }
    textarea.focus()
    return textarea
  }

  const replaceRange = (
    start: number,
    end: number,
    value: string,
    selectionStartOffset: number,
    selectionEndOffset: number
  ) => {
    const textarea = textareaRef.value
    if (!textarea) {
      return
    }
    const nextValue = `${textarea.value.slice(0, start)}${value}${textarea.value.slice(end)}`
    emit('update:modelValue', nextValue)
    nextTick(() => {
      textarea.focus()
      textarea.setSelectionRange(start + selectionStartOffset, start + selectionEndOffset)
    })
  }

  const applyTextEdit = (edit: MarkdownTextEditResult) => {
    emit('update:modelValue', edit.value)
    nextTick(() => {
      const textarea = textareaRef.value
      if (!textarea) return
      textarea.focus()
      textarea.setSelectionRange(edit.selectionStart, edit.selectionEnd)
    })
  }

  const clampSplitRatio = (value: number) =>
    Math.min(splitRatioMaximum, Math.max(splitRatioMinimum, value))

  const updateSplitRatio = (clientX: number) => {
    const bounds = editorBodyRef.value?.getBoundingClientRect()
    if (!bounds?.width) return
    splitRatio.value = clampSplitRatio(((clientX - bounds.left) / bounds.width) * 100)
  }

  const startSplitResize = (event: PointerEvent) => {
    if (event.button !== 0) return
    event.preventDefault()
    splitDragging.value = true
    updateSplitRatio(event.clientX)
    previousBodyCursor = document.body.style.cursor
    previousBodyUserSelect = document.body.style.userSelect
    document.body.style.cursor = 'col-resize'
    document.body.style.userSelect = 'none'
    window.addEventListener('pointermove', handleSplitResizeMove)
    window.addEventListener('pointerup', stopSplitResize, { once: true })
    window.addEventListener('pointercancel', stopSplitResize, { once: true })
  }

  const handleSplitResizeMove = (event: PointerEvent) => {
    if (splitDragging.value) updateSplitRatio(event.clientX)
  }

  const stopSplitResize = () => {
    if (!splitDragging.value) return
    splitDragging.value = false
    document.body.style.cursor = previousBodyCursor
    document.body.style.userSelect = previousBodyUserSelect
    window.removeEventListener('pointermove', handleSplitResizeMove)
    window.removeEventListener('pointerup', stopSplitResize)
    window.removeEventListener('pointercancel', stopSplitResize)
    persistSplitRatio()
  }

  const handleSplitResizeKeydown = (event: KeyboardEvent) => {
    const step = event.shiftKey ? 8 : 2
    if (event.key === 'ArrowLeft') splitRatio.value = clampSplitRatio(splitRatio.value - step)
    else if (event.key === 'ArrowRight') splitRatio.value = clampSplitRatio(splitRatio.value + step)
    else if (event.key === 'Home') splitRatio.value = splitRatioMinimum
    else if (event.key === 'End') splitRatio.value = splitRatioMaximum
    else return
    event.preventDefault()
    persistSplitRatio()
  }

  const resetSplitRatio = () => {
    splitRatio.value = 50
    persistSplitRatio()
  }

  const persistSplitRatio = () => {
    try {
      localStorage.setItem(splitRatioStorageKey, String(Math.round(splitRatio.value * 10) / 10))
    } catch {
      // Storage can be unavailable in private or restricted browser contexts.
    }
  }

  onMounted(() => {
    try {
      const rawStored = localStorage.getItem(splitRatioStorageKey)
      if (rawStored !== null && rawStored.trim() !== '') {
        const stored = Number(rawStored)
        if (Number.isFinite(stored)) splitRatio.value = clampSplitRatio(stored)
      }
    } catch {
      // Keep the balanced default when browser storage is unavailable.
    }
  })

  onBeforeUnmount(stopSplitResize)
</script>

<style scoped lang="scss">
  .bigo-markdown-editor {
    overflow: hidden;
    width: 100%;
    border: 1px solid var(--el-border-color);
    border-radius: 8px;
    background: var(--el-bg-color);
  }

  .md-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 8px 10px;
    border-bottom: 1px solid var(--el-border-color-lighter);
    background: var(--el-fill-color-light);
  }

  .view-controls {
    display: flex;
    flex: 0 0 auto;
    gap: 4px;
    align-items: center;
  }

  .tool-group {
    display: flex;
    align-items: center;
    gap: 2px;
    min-width: 0;
    flex-wrap: wrap;
  }

  .tool-text {
    display: inline-flex;
    min-width: 16px;
    justify-content: center;
    font-size: 14px;
    line-height: 1;
  }

  .tool-text.code {
    font-family: ui-monospace, SFMono-Regular, Consolas, 'Liberation Mono', monospace;
  }

  .tool-text.ordered-list {
    font-size: 12px;
    font-weight: 650;
  }

  .md-editor-body {
    display: grid;
  }

  .md-editor-body.is-split {
    grid-template-columns: minmax(0, calc(var(--editor-split-ratio) - 6px)) 12px minmax(0, 1fr);
  }

  .md-input,
  .md-preview {
    grid-area: 1 / 1;
    width: 100%;
    padding: 12px;
    border: 0;
    outline: none;
  }

  .md-editor-body.is-split .md-input {
    grid-area: 1 / 1;
  }

  .md-editor-body.is-split .md-preview {
    grid-area: 1 / 3;
  }

  .md-split-resizer {
    position: relative;
    z-index: 2;
    grid-area: 1 / 2;
    width: 12px;
    min-width: 12px;
    padding: 0;
    cursor: col-resize;
    touch-action: none;
    background: var(--el-bg-color);
    border: 0;
    outline: none;

    &::before {
      position: absolute;
      top: 0;
      bottom: 0;
      left: 50%;
      width: 1px;
      content: '';
      background: var(--el-border-color-lighter);
      transform: translateX(-50%);
      transition:
        width 0.15s ease,
        background-color 0.15s ease;
    }

    span {
      position: absolute;
      top: 50%;
      left: 50%;
      width: 3px;
      height: 36px;
      background: var(--el-border-color);
      border-radius: 999px;
      opacity: 0.38;
      transform: translate(-50%, -50%);
      transition: opacity 0.15s ease;
    }

    &:hover::before,
    &:focus-visible::before,
    .is-resizing &::before {
      width: 3px;
      background: var(--el-color-primary-light-5);
    }

    &:hover span,
    &:focus-visible span,
    .is-resizing & span {
      opacity: 1;
    }

    &:focus-visible {
      box-shadow: inset 0 0 0 2px var(--el-color-primary-light-7);
    }
  }

  .md-input {
    resize: vertical;
    color: var(--el-text-color-primary);
    background: var(--el-bg-color);
    font-family: ui-monospace, SFMono-Regular, Consolas, 'Liberation Mono', monospace;
    font-size: 14px;
    line-height: 1.7;
  }

  .md-preview {
    overflow: auto;
    background: var(--el-bg-color);
  }

  .md-preview :deep(img) {
    max-width: 100%;
    border-radius: 6px;
  }

  .md-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    min-height: 32px;
    padding: 6px 10px;
    border-top: 1px solid var(--el-border-color-lighter);
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }

  .hidden-file-input {
    display: none;
  }

  .bigo-markdown-editor.is-immersive {
    border-color: var(--el-border-color-lighter);
    border-radius: 12px;
    box-shadow: 0 8px 30px rgb(15 23 42 / 3%);

    .md-toolbar {
      padding: 7px 12px;
      background: color-mix(in srgb, var(--el-bg-color) 96%, var(--el-fill-color));
    }

    .tool-group :deep(.el-button),
    .focus-button {
      color: var(--el-text-color-secondary);
    }

    .tool-group :deep(.el-button:hover),
    .focus-button:hover {
      color: var(--el-text-color-primary);
      background: var(--el-fill-color-light);
    }

    .md-input {
      padding: 28px clamp(18px, 4vw, 48px);
      font-family:
        Inter,
        ui-sans-serif,
        -apple-system,
        BlinkMacSystemFont,
        'Segoe UI',
        'Microsoft YaHei',
        sans-serif;
      font-size: 15.5px;
      line-height: 1.9;
    }

    .md-preview {
      padding: 28px clamp(18px, 4vw, 48px);
    }

    .md-footer {
      background: var(--el-bg-color);
    }
  }

  .bigo-markdown-editor.is-focus-mode {
    position: fixed;
    z-index: 3000;
    inset: 0;
    display: grid;
    grid-template-rows: auto minmax(0, 1fr) auto;
    border: 0;
    border-radius: 0;
    box-shadow: none;

    .md-editor-body {
      min-height: 0 !important;
      overflow: hidden;
    }

    .md-input,
    .md-preview {
      height: 100%;
      min-height: 0 !important;
      overflow: auto;
    }
  }

  @media (max-width: 720px) {
    .md-toolbar {
      align-items: flex-start;
      overflow-x: auto;
    }

    .tool-group {
      flex-wrap: nowrap;
    }

    .md-editor-body.is-split {
      grid-template-rows: auto auto;
      grid-template-columns: minmax(0, 1fr);
    }

    .md-split-resizer {
      display: none;
    }

    .md-editor-body.is-split .md-input {
      grid-area: 1 / 1;
      border-right: 0;
      border-bottom: 1px solid var(--el-border-color-lighter);
    }

    .md-editor-body.is-split .md-preview {
      grid-area: 2 / 1;
    }

    .bigo-markdown-editor.is-immersive {
      .md-input,
      .md-preview {
        padding: 20px 16px;
      }
    }

    .bigo-markdown-editor.is-focus-mode .md-editor-body.is-split {
      overflow: auto;
    }

    .bigo-markdown-editor.is-focus-mode .md-editor-body.is-split .md-input,
    .bigo-markdown-editor.is-focus-mode .md-editor-body.is-split .md-preview {
      min-height: 50dvh !important;
      overflow: visible;
    }
  }
</style>
