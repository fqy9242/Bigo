<template>
  <section class="ai-recorder">
    <header class="recorder-header">
      <div>
        <h3>AI 录入错题</h3>
      </div>
      <ElSelect v-model="targetBookId" class="book-select" placeholder="选择错题本">
        <ElOption v-for="book in books" :key="book.id" :label="book.name" :value="book.id" />
      </ElSelect>
    </header>

    <div v-loading="historyLoading" class="conversation">
      <div v-if="!historyLoading && !messages.length" class="empty-chat">
        <ElIcon><ChatDotRound /></ElIcon>
        <strong>把错题发给我</strong>
        <span>支持选择、拖入或直接粘贴最多 6 张题目图片。</span>
      </div>
      <article v-for="entry in messages" :key="entry.id" :class="['message', entry.role]">
        <span class="role">{{ entry.role === 'user' ? '你' : 'AI' }}</span>
        <div class="message-body">
          <div
            v-if="entry.content"
            class="markdown-body"
            v-html="renderQuestionMarkdown(entry.content)"
          />
          <div v-if="entry.imageUrls.length" class="message-images">
            <ElImage
              v-for="url in entry.imageUrls"
              :key="url"
              :src="url"
              :preview-src-list="entry.imageUrls"
              fit="cover"
            />
          </div>
        </div>
      </article>
    </div>

    <div class="composer" @paste="handlePaste">
      <ElInput
        v-model="message"
        type="textarea"
        :rows="3"
        maxlength="2000"
        resize="none"
        placeholder="描述题目，或直接粘贴题目截图……"
        @keydown.ctrl.enter.prevent="submit"
        @keydown.meta.enter.prevent="submit"
      />
      <div class="composer-bottom">
        <ElUpload
          v-model:file-list="fileList"
          action="#"
          accept="image/*"
          multiple
          :auto-upload="false"
          :limit="6"
          :on-exceed="handleExceed"
        >
          <ElButton
            ><ElIcon><Picture /></ElIcon>添加图片</ElButton
          >
        </ElUpload>
        <div class="send-area">
          <span>Ctrl + Enter 发送</span>
          <ElButton type="primary" :loading="submitting" :disabled="!targetBookId" @click="submit">
            识别并收录
          </ElButton>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
  import { fetchWrongBookAIAdd, fetchWrongBookAIHistory } from '@/api/bigo'
  import { ChatDotRound, Picture } from '@element-plus/icons-vue'
  import { genFileId } from 'element-plus'
  import type { UploadRawFile, UploadUserFile } from 'element-plus'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'
  import '@/assets/styles/core/md.scss'

  const props = defineProps<{
    books: Api.Bigo.WrongBook[]
    initialBookId?: number
  }>()
  const emit = defineEmits<{
    recorded: [bookId: number]
  }>()

  const targetBookId = ref<number>()
  const messages = ref<Api.Bigo.WrongBookAIMessage[]>([])
  const message = ref('')
  const fileList = ref<UploadUserFile[]>([])
  const historyLoading = ref(false)
  const submitting = ref(false)

  async function loadHistory(): Promise<void> {
    if (!targetBookId.value) return void (messages.value = [])
    historyLoading.value = true
    try {
      messages.value = await fetchWrongBookAIHistory(targetBookId.value)
    } finally {
      historyLoading.value = false
    }
  }

  function handleExceed(): void {
    ElMessage.warning('每次最多上传 6 张图片')
  }

  function handlePaste(event: ClipboardEvent): void {
    const images = Array.from(event.clipboardData?.files || []).filter((file) =>
      file.type.startsWith('image/')
    )
    if (!images.length) return
    event.preventDefault()
    const remaining = 6 - fileList.value.length
    if (remaining <= 0) return handleExceed()
    const accepted = images.slice(0, remaining).map((file, index) => {
      const extension = file.type.split('/')[1] || 'png'
      const renamed = new File([file], `pasted-question-${Date.now()}-${index + 1}.${extension}`, {
        type: file.type || 'image/png'
      }) as UploadRawFile
      renamed.uid = genFileId()
      return {
        name: renamed.name,
        size: renamed.size,
        status: 'ready',
        uid: renamed.uid,
        raw: renamed
      } satisfies UploadUserFile
    })
    fileList.value = [...fileList.value, ...accepted]
    ElMessage.success(`已粘贴 ${accepted.length} 张图片`)
    if (images.length > accepted.length) handleExceed()
  }

  async function submit(): Promise<void> {
    if (!targetBookId.value) return void ElMessage.warning('请先选择错题本')
    const text = message.value.trim()
    const files = fileList.value.map((file) => file.raw).filter(Boolean) as File[]
    if (!text && !files.length) return void ElMessage.warning('请输入题目或添加图片')
    submitting.value = true
    try {
      const result = await fetchWrongBookAIAdd(targetBookId.value, text, files)
      message.value = ''
      fileList.value = []
      await loadHistory()
      emit('recorded', targetBookId.value)
      ElMessage.success(result.reply)
    } finally {
      submitting.value = false
    }
  }

  watch(targetBookId, () => void loadHistory())
  watch(
    () => props.initialBookId,
    (bookId) => {
      if (bookId && props.books.some((book) => book.id === bookId)) targetBookId.value = bookId
    },
    { immediate: true }
  )
  watch(
    () => props.books.map((book) => book.id).join(','),
    () => {
      if (!props.books.some((book) => book.id === targetBookId.value)) {
        targetBookId.value = props.books[0]?.id
      }
    },
    { immediate: true }
  )
</script>

<style lang="scss" scoped>
  .ai-recorder {
    padding: 22px;
    margin-top: 20px;
    background: #f8fafc;
    border: 1px solid #e5e7eb;
    border-radius: 12px;
  }
  .recorder-header {
    display: flex;
    gap: 24px;
    align-items: flex-start;
    justify-content: space-between;
    h3 {
      margin: 4px 0;
      font-size: 18px;
      color: #0f172a;
    }
    p {
      margin: 0;
      color: #64748b;
    }
    > div > span {
      font-size: 11px;
      font-weight: 700;
      color: #64748b;
      letter-spacing: 0.12em;
    }
  }
  .book-select {
    width: 220px;
  }
  .conversation {
    display: flex;
    flex-direction: column;
    gap: 12px;
    min-height: 150px;
    max-height: 440px;
    padding: 18px;
    margin-top: 18px;
    overflow-y: auto;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 10px;
  }
  .empty-chat {
    display: grid;
    flex: 1;
    min-height: 112px;
    color: #94a3b8;
    text-align: center;
    place-content: center;
    gap: 5px;
    .el-icon {
      margin: auto;
      font-size: 24px;
      color: #64748b;
    }
    strong {
      color: #475569;
    }
  }
  .message {
    display: grid;
    grid-template-columns: 30px minmax(0, 1fr);
    gap: 10px;
    max-width: 86%;
    .role {
      display: grid;
      width: 30px;
      height: 30px;
      font-size: 12px;
      font-weight: 700;
      color: #fff;
      background: #2563eb;
      border-radius: 8px;
      place-items: center;
    }
    &.user {
      align-self: flex-end;
      .role {
        background: #475569;
      }
      .message-body {
        background: #eff6ff;
      }
    }
  }
  .message-body {
    min-width: 0;
    padding: 10px 13px;
    color: #334155;
    background: #f8fafc;
    border-radius: 8px;
  }
  .message-images {
    display: flex;
    flex-wrap: wrap;
    gap: 7px;
    margin-top: 8px;
    :deep(.el-image) {
      width: 88px;
      height: 66px;
      border-radius: 6px;
    }
  }
  .composer {
    padding-top: 14px;
  }
  .composer-bottom,
  .send-area {
    display: flex;
    gap: 12px;
    align-items: center;
    justify-content: space-between;
    margin-top: 10px;
  }
  .send-area span {
    font-size: 12px;
    color: #94a3b8;
  }
  :deep(.el-upload-list) {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin: 6px 0 0;
    .el-upload-list__item {
      width: auto;
      max-width: 180px;
      margin: 0;
    }
  }
  @media (max-width: 640px) {
    .ai-recorder {
      padding: 16px;
    }
    .recorder-header,
    .composer-bottom {
      align-items: stretch;
      flex-direction: column;
    }
    .book-select {
      width: 100%;
    }
    .message {
      max-width: 100%;
    }
    .send-area {
      width: 100%;
    }
  }
</style>
