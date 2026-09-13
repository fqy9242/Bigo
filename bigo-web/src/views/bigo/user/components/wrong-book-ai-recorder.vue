<template>
  <section class="ai-recorder">
    <header class="recorder-header">
      <div>
        <strong>发送题目</strong>
        <span>AI 会识别内容并直接记录到所选错题本</span>
      </div>
      <ElSelect
        v-model="targetBookId"
        class="book-select"
        placeholder="选择错题本"
        :disabled="!books.length || submitting"
      >
        <ElOption v-for="book in books" :key="book.id" :label="book.name" :value="book.id" />
      </ElSelect>
    </header>

    <div ref="conversationRef" v-loading="historyLoading" class="conversation">
      <div v-if="!historyLoading && !messages.length" class="empty-chat">
        <span class="empty-icon"
          ><ElIcon><ChatDotRound /></ElIcon
        ></span>
        <strong>像发消息一样记录错题</strong>
        <span>输入题目，或直接粘贴、选择题目截图。</span>
      </div>

      <article v-for="entry in messages" :key="entry.id" :class="['message', entry.role]">
        <span class="avatar">{{ entry.role === 'user' ? '我' : 'AI' }}</span>
        <div class="message-wrap">
          <span class="message-time">{{ formatMessageTime(entry.createdAt) }}</span>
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
        </div>
      </article>

      <article v-if="submitting" class="message assistant pending-message">
        <span class="avatar">AI</span>
        <div class="message-wrap">
          <div class="message-body">
            <span class="typing-dot"></span>
            <span class="typing-dot"></span>
            <span class="typing-dot"></span>
            <span class="thinking-text">正在识别并整理错题</span>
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
        placeholder="输入题目内容，或直接粘贴截图……"
        :disabled="submitting"
        @keydown.enter.exact.prevent="submit"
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
          :disabled="submitting"
          :on-exceed="handleExceed"
        >
          <ElButton :disabled="submitting">
            <ElIcon><Picture /></ElIcon>
            图片
          </ElButton>
        </ElUpload>

        <div class="send-area">
          <span>Enter 发送 · Shift + Enter 换行</span>
          <ElButton type="primary" :loading="submitting" :disabled="!canSubmit" @click="submit">
            <ElIcon><Promotion /></ElIcon>
            发送并记录
          </ElButton>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
  import { fetchWrongBookAIAdd, fetchWrongBookAIHistory } from '@/api/bigo'
  import { ChatDotRound, Picture, Promotion } from '@element-plus/icons-vue'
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
  const conversationRef = ref<HTMLElement>()
  const canSubmit = computed(
    () =>
      Boolean(targetBookId.value) &&
      !submitting.value &&
      Boolean(message.value.trim() || fileList.value.length)
  )

  function formatMessageTime(value: string): string {
    const parsed = new Date(value.replace(' ', 'T'))
    if (Number.isNaN(parsed.getTime())) return value
    return parsed.toLocaleString([], {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    })
  }

  async function scrollToBottom(): Promise<void> {
    await nextTick()
    if (conversationRef.value) {
      conversationRef.value.scrollTop = conversationRef.value.scrollHeight
    }
  }

  async function loadHistory(): Promise<void> {
    if (!targetBookId.value) return void (messages.value = [])
    historyLoading.value = true
    try {
      messages.value = await fetchWrongBookAIHistory(targetBookId.value)
      await scrollToBottom()
    } finally {
      historyLoading.value = false
    }
  }

  function handleExceed(): void {
    ElMessage.warning('每次最多上传 6 张图片')
  }

  function handlePaste(event: ClipboardEvent): void {
    if (submitting.value) return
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
    const bookId = targetBookId.value
    if (!bookId) return void ElMessage.warning('请先选择错题本')
    const text = message.value.trim()
    const files = fileList.value.map((file) => file.raw).filter(Boolean) as File[]
    if (!text && !files.length) return void ElMessage.warning('请输入题目或添加图片')

    const previewURLs = files.map((file) => URL.createObjectURL(file))
    const optimisticId = -Date.now()
    messages.value.push({
      id: optimisticId,
      role: 'user',
      content: text || `发送了 ${files.length} 张题目图片`,
      imageUrls: previewURLs,
      createdAt: new Date().toISOString()
    })
    message.value = ''
    fileList.value = []
    submitting.value = true
    await scrollToBottom()

    try {
      const result = await fetchWrongBookAIAdd(bookId, text, files)
      messages.value.push({
        id: optimisticId - 1,
        role: 'assistant',
        content: result.reply,
        imageUrls: [],
        createdAt: new Date().toISOString()
      })
      await loadHistory()
      emit('recorded', bookId)
    } catch {
      messages.value = messages.value.filter((entry) => entry.id !== optimisticId)
    } finally {
      previewURLs.forEach((url) => URL.revokeObjectURL(url))
      submitting.value = false
      await scrollToBottom()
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
    display: flex;
    height: 100%;
    min-height: 0;
    flex-direction: column;
  }

  .recorder-header {
    display: flex;
    gap: 16px;
    align-items: center;
    justify-content: space-between;
    padding-bottom: 14px;
    border-bottom: 1px solid #e5e7eb;

    > div {
      display: flex;
      min-width: 0;
      flex-direction: column;

      strong {
        color: #111827;
      }

      span {
        margin-top: 4px;
        font-size: 12px;
        color: #64748b;
      }
    }
  }

  .book-select {
    flex: 0 0 auto;
    width: 210px;
  }

  .conversation {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 14px;
    min-height: 360px;
    margin: 14px 0;
    padding: 14px 6px 14px 2px;
    overflow-y: auto;
  }

  .empty-chat {
    display: flex;
    flex: 1;
    min-height: 260px;
    align-items: center;
    justify-content: center;
    color: #94a3b8;
    text-align: center;
    flex-direction: column;

    strong {
      margin-top: 12px;
      color: #334155;
    }

    > span:last-child {
      margin-top: 5px;
      font-size: 12px;
    }
  }

  .empty-icon {
    display: grid;
    width: 44px;
    height: 44px;
    font-size: 22px;
    color: #2563eb;
    background: #eff6ff;
    border-radius: 50%;
    place-items: center;
  }

  .message {
    display: flex;
    gap: 9px;
    align-items: flex-start;
    max-width: 88%;

    &.user {
      align-self: flex-end;
      flex-direction: row-reverse;

      .message-time {
        text-align: right;
      }

      .message-body {
        background: #2563eb;
        color: #fff;
      }
    }

    &.assistant {
      align-self: flex-start;
    }
  }

  .avatar {
    display: grid;
    flex: 0 0 auto;
    width: 32px;
    height: 32px;
    font-size: 11px;
    font-weight: 700;
    color: #fff;
    background: #475569;
    border-radius: 50%;
    place-items: center;

    .assistant & {
      background: #2563eb;
    }
  }

  .message-wrap {
    display: flex;
    min-width: 0;
    flex-direction: column;
  }

  .message-time {
    margin-bottom: 4px;
    font-size: 10px;
    color: #94a3b8;
  }

  .message-body {
    min-width: 0;
    padding: 10px 13px;
    line-height: 1.65;
    color: #334155;
    background: #f1f5f9;
    border-radius: 10px;

    :deep(:last-child) {
      margin-bottom: 0;
    }
  }

  .message-images {
    display: flex;
    flex-wrap: wrap;
    gap: 7px;
    margin-top: 8px;

    :deep(.el-image) {
      width: 96px;
      height: 72px;
      overflow: hidden;
      background: #fff;
      border-radius: 7px;
    }
  }

  .pending-message .message-body {
    display: flex;
    gap: 4px;
    align-items: center;
  }

  .typing-dot {
    width: 5px;
    height: 5px;
    background: #64748b;
    border-radius: 50%;
    animation: typing 1.2s ease-in-out infinite;

    &:nth-child(2) {
      animation-delay: 0.15s;
    }

    &:nth-child(3) {
      animation-delay: 0.3s;
    }
  }

  .thinking-text {
    margin-left: 5px;
    font-size: 12px;
    color: #64748b;
  }

  .composer {
    padding-top: 14px;
    border-top: 1px solid #e5e7eb;
  }

  .composer-bottom,
  .send-area {
    display: flex;
    gap: 10px;
    align-items: center;
    justify-content: space-between;
    margin-top: 10px;
  }

  .send-area {
    margin-top: 0;

    span {
      font-size: 11px;
      color: #94a3b8;
    }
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

  @keyframes typing {
    0%,
    60%,
    100% {
      opacity: 0.35;
      transform: translateY(0);
    }

    30% {
      opacity: 1;
      transform: translateY(-2px);
    }
  }

  @media (max-width: 640px) {
    .recorder-header,
    .composer-bottom {
      align-items: stretch;
      flex-direction: column;
    }

    .book-select,
    .send-area {
      width: 100%;
    }

    .send-area {
      justify-content: flex-end;

      span {
        display: none;
      }
    }

    .message {
      max-width: 96%;
    }
  }
</style>
