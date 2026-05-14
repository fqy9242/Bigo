<template>
  <div class="bigo-markdown-editor">
    <div class="md-toolbar">
      <div class="tool-group">
        <ElTooltip content="标题" placement="top">
          <ElButton size="small" text :disabled="disabled" @click="prefixLine('### ')">
            <span class="tool-text">H</span>
          </ElButton>
        </ElTooltip>
        <ElTooltip content="加粗" placement="top">
          <ElButton size="small" text :disabled="disabled" @click="wrapSelection('**', '**', '加粗文本')">
            <strong class="tool-text">B</strong>
          </ElButton>
        </ElTooltip>
        <ElTooltip content="斜体" placement="top">
          <ElButton size="small" text :disabled="disabled" @click="wrapSelection('*', '*', '斜体文本')">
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
        <ElTooltip content="链接" placement="top">
          <ElButton size="small" text :disabled="disabled" @click="insertLink">
            <ElIcon><Link /></ElIcon>
          </ElButton>
        </ElTooltip>
        <ElTooltip content="图片" placement="top">
          <ElButton size="small" text :disabled="disabled" :loading="imageProcessing" @click="openImagePicker">
            <ElIcon><Picture /></ElIcon>
          </ElButton>
        </ElTooltip>
      </div>

      <ElSegmented v-model="mode" size="small" :options="modeOptions" />
    </div>

    <div class="md-editor-body" :style="{ minHeight: `${minHeight}px` }">
      <textarea
        v-show="mode === 'edit'"
        ref="textareaRef"
        class="md-input"
        :value="editorValue"
        :placeholder="placeholder"
        :disabled="disabled"
        :style="{ minHeight: `${minHeight}px` }"
        @input="onInput"
        @blur="emit('blur')"
        @paste="handlePaste"
        @drop.prevent="handleDrop"
        @dragover.prevent
      />
      <div
        v-show="mode === 'preview'"
        class="md-preview markdown-body"
        :style="{ minHeight: `${minHeight}px` }"
        v-highlight
        v-html="previewHtml"
      />
    </div>

    <div class="md-footer">
      <span>{{ imageProcessing ? '图片处理中' : `${editorValue.length} 字符` }}</span>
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
  import { getMarkdownEditorValue } from '@/utils/bigo/markdown-editor'
  import '@/assets/styles/core/md.scss'
  import { Link, List, Picture } from '@element-plus/icons-vue'
  import { ElMessage } from 'element-plus'

  defineOptions({ name: 'BigoMarkdownEditor' })

  const props = withDefaults(
    defineProps<{
      modelValue?: string
      placeholder?: string
      minHeight?: number
      uploadImage?: (file: File) => Promise<string>
      disabled?: boolean
    }>(),
    {
      modelValue: '',
      placeholder: '',
      minHeight: 260,
      disabled: false
    }
  )

  const emit = defineEmits<{
    (event: 'update:modelValue', value: string): void
    (event: 'blur'): void
  }>()

  const mode = ref<'edit' | 'preview'>('edit')
  const textareaRef = ref<HTMLTextAreaElement>()
  const fileInputRef = ref<HTMLInputElement>()
  const imageProcessing = ref(false)
  const lastImageName = ref('')
  const modeOptions = [
    { label: '编辑', value: 'edit' },
    { label: '预览', value: 'preview' }
  ]

  const editorValue = computed(() => getMarkdownEditorValue(props.modelValue))
  const previewHtml = computed(() => renderQuestionMarkdown(editorValue.value))

  const onInput = (event: Event) => {
    const target = event.target as HTMLTextAreaElement
    emit('update:modelValue', target.value)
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
    const files = Array.from(event.dataTransfer?.files || []).filter((file) => file.type.startsWith('image/'))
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
        const alt = file.name.replace(/\.[^.]+$/, '').replace(/[)\]]/g, '').trim() || 'image'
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
    replaceRange(start, end, `${before}${selected}${after}`, before.length, before.length + selected.length)
  }

  const prefixLine = (prefix: string) => {
    const textarea = ensureEditMode()
    const start = textarea.selectionStart
    const lineStart = textarea.value.lastIndexOf('\n', Math.max(0, start - 1)) + 1
    replaceRange(lineStart, lineStart, prefix, prefix.length, prefix.length)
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
    mode.value = 'edit'
    const textarea = textareaRef.value
    if (!textarea) {
      throw new Error('Markdown editor is not mounted')
    }
    textarea.focus()
    return textarea
  }

  const replaceRange = (start: number, end: number, value: string, selectionStartOffset: number, selectionEndOffset: number) => {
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

  .md-editor-body {
    display: grid;
  }

  .md-input,
  .md-preview {
    grid-area: 1 / 1;
    width: 100%;
    padding: 12px;
    border: 0;
    outline: none;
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
</style>
