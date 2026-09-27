<!-- 全局 AI 助教 -->
<template>
  <div class="art-ai-assistant">
    <ElTooltip content="AI 助教" placement="left">
      <button class="ai-floating-button" type="button" aria-label="AI 助教" @click="openChat">
        <ArtSvgIcon icon="ri:robot-2-line" class="ai-floating-icon" />
        <span v-if="hasPracticeContext" class="ai-context-dot"></span>
      </button>
    </ElTooltip>

    <ElDrawer v-model="isDrawerVisible" :size="isMobile ? '100%' : '520px'" :with-header="false">
      <div class="ai-drawer">
        <header class="ai-header">
          <div class="ai-heading">
            <span class="ai-title">AI 助教</span>
            <div class="ai-status">
              <span :class="['status-dot', isOnline ? 'is-online' : 'is-offline']"></span>
              <span>{{ isOnline ? '在线' : '离线' }}</span>
              <span class="status-divider">·</span>
              <span>{{ memoryHint }}</span>
            </div>
          </div>
          <ElButton text circle title="关闭" aria-label="关闭" @click="closeChat">
            <ElIcon :size="20"><Close /></ElIcon>
          </ElButton>
        </header>

        <div class="session-switcher">
          <ElSelect
            v-model="sessionSelection"
            :disabled="loadingHistory"
            size="small"
            @change="handleSessionChange"
          >
            <ElOption label="当前会话" value="current" />
            <ElOption
              v-for="session in recentSessions"
              :key="session.sessionId"
              :label="session.title"
              :value="session.sessionId"
            />
          </ElSelect>
          <ElButton
            text
            circle
            title="刷新会话"
            aria-label="刷新会话"
            :disabled="loadingHistory"
            @click="refreshRecentSessions"
          >
            <ElIcon><Refresh /></ElIcon>
          </ElButton>
        </div>

        <div v-if="hasPracticeContext && viewingCurrent" class="practice-context">
          <div class="practice-context-meta">
            <ElTag size="small" type="primary" effect="plain">{{ practiceContext?.type || '题目' }}</ElTag>
            <span>{{ practiceContext?.bankName || '当前题库' }}</span>
          </div>
          <div class="practice-context-title">{{ practiceContext?.title }}</div>
        </div>

        <div v-loading="loadingHistory" class="ai-body">
          <div ref="messageContainer" class="message-list">
            <div
              v-for="message in messages"
              :key="message.id"
              :class="[
                'message-row',
                message.isMe ? 'is-me' : 'is-ai',
                { 'is-error': message.isError }
              ]"
            >
              <ElAvatar :size="32" :src="message.avatar" class="shrink-0" />
              <div :class="['message-main', message.isMe ? 'items-end' : 'items-start']">
                <div :class="['message-meta', message.isMe ? 'flex-row-reverse' : 'flex-row']">
                  <span class="message-sender">{{ message.sender }}</span>
                  <span class="message-time">{{ message.time }}</span>
                </div>
                <div :class="['message-bubble', message.isMe ? 'message-right' : 'message-left']">
                  <ElImage
                    v-if="message.imageUrl"
                    class="message-image"
                    :src="message.imageUrl"
                    :preview-src-list="[message.imageUrl]"
                    fit="cover"
                    draggable="false"
                    preview-teleported
                  />
                  <div
                    v-if="message.content"
                    class="markdown-body ai-message-markdown"
                    v-highlight
                    v-html="renderQuestionMarkdown(message.content)"
                  />
                  <div v-else-if="message.isStreaming" class="typing-indicator" aria-label="正在回复">
                    <span></span><span></span><span></span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div class="message-input">
            <AiChatComposer
              :streaming="sending"
              :disabled="loadingHistory"
              :rows="3"
              placeholder="输入问题，可粘贴图片"
              @send="sendMessage"
              @stop="stopStreaming"
            />
          </div>
        </div>
      </div>
    </ElDrawer>
  </div>
</template>

<script setup lang="ts">
  import { Close, Refresh } from '@element-plus/icons-vue'
  import { fetchAiCurrentSession, fetchAiHistory, streamAiChat } from '@/api/bigo'
  import AiChatComposer from '@/components/business/ai-chat-composer/index.vue'
  import '@/assets/styles/core/md.scss'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'
  import { mittBus } from '@/utils/sys'
  import type { AiPracticeContextPayload } from '@/utils/sys/mittBus'
  import meAvatar from '@/assets/images/avatar/avatar5.webp'
  import aiAvatar from '@/assets/images/avatar/avatar10.webp'

  defineOptions({ name: 'ArtChatWindow' })

  interface ChatMessage {
    id: string | number
    sender: string
    content: string
    imageUrl?: string
    time: string
    isMe: boolean
    avatar: string
    isStreaming?: boolean
    isError?: boolean
  }

  const MOBILE_BREAKPOINT = 640
  const BOT_NAME = 'AI 助教'
  const USER_NAME = '我'

  const { width } = useWindowSize()
  const isMobile = computed(() => width.value < MOBILE_BREAKPOINT)

  const isDrawerVisible = ref(false)
  const isOnline = ref(true)
  const sending = ref(false)
  const loadingHistory = ref(false)
  const practiceContext = ref<AiPracticeContextPayload>()
  const currentSession = ref<Api.Bigo.AiChatSession | null>(null)
  const sessions = ref<Api.Bigo.AiChatSession[]>([])
  const sessionSelection = ref<'current' | number>('current')
  const localMessageId = ref(1)
  const messageContainer = ref<HTMLElement | null>(null)
  let streamController: AbortController | null = null

  const hasPracticeContext = computed(() => Boolean(practiceContext.value?.bankId && practiceContext.value?.questionId))
  const contextBankId = computed(() => (hasPracticeContext.value ? practiceContext.value?.bankId : undefined))
  const viewingCurrent = computed(() => sessionSelection.value === 'current')
  const selectedHistoricalSession = computed(() =>
    typeof sessionSelection.value === 'number'
      ? sessions.value.find((session) => session.sessionId === sessionSelection.value)
      : undefined
  )
  const recentSessions = computed(() =>
    sessions.value.filter((session) => session.sessionId !== currentSession.value?.sessionId)
  )
  const memoryHint = computed(() => {
    if (selectedHistoricalSession.value) return '最近 7 天会话'
    if (contextBankId.value) return `题库会话 · ${practiceContext.value?.bankName || '当前题库'}`
    return `今日会话 · ${formatCurrentDate()}`
  })

  const messages = ref<ChatMessage[]>(createGreetingMessages())

  function formatCurrentDate(): string {
    const now = new Date()
    const year = now.getFullYear()
    const month = String(now.getMonth() + 1).padStart(2, '0')
    const day = String(now.getDate()).padStart(2, '0')
    return `${year}-${month}-${day}`
  }

  function formatCurrentTime(): string {
    return new Date().toLocaleTimeString([], {
      hour: '2-digit',
      minute: '2-digit'
    })
  }

  function formatMessageTime(value?: string): string {
    if (!value) return formatCurrentTime()
    const parsed = new Date(value.replace(' ', 'T'))
    if (Number.isNaN(parsed.getTime())) return value.slice(11, 16) || value
    return parsed.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  }

  function createGreetingMessages(): ChatMessage[] {
    return [
      {
        id: `greeting-${localMessageId.value++}`,
        sender: BOT_NAME,
        content: contextBankId.value
          ? '你好，我会结合当前题目和这个题库里的历史对话回答。'
          : '你好，我是 AI 助教。可以继续最近 7 天的会话。',
        time: formatCurrentTime(),
        isMe: false,
        avatar: aiAvatar
      }
    ]
  }

  function applySessionMessages(session: Api.Bigo.AiChatSession | null): void {
    const sessionMessages = (session?.messages || []).filter((item) => item.role !== 'system')
    if (!sessionMessages.length) {
      messages.value = createGreetingMessages()
      return
    }
    messages.value = sessionMessages.map((item) => {
      const isMe = item.role === 'user'
      return {
        id: item.id,
        sender: isMe ? USER_NAME : BOT_NAME,
        content: item.content,
        imageUrl: item.imageUrl,
        time: formatMessageTime(item.createdAt),
        isMe,
        avatar: isMe ? meAvatar : aiAvatar
      }
    })
  }

  async function loadCurrentSession(): Promise<void> {
    loadingHistory.value = true
    try {
      const session = await fetchAiCurrentSession(contextBankId.value)
      currentSession.value = session
      if (viewingCurrent.value) {
        applySessionMessages(session)
        scrollToBottom()
      }
    } catch {
      if (viewingCurrent.value) messages.value = createGreetingMessages()
    } finally {
      loadingHistory.value = false
    }
  }

  async function refreshRecentSessions(): Promise<void> {
    loadingHistory.value = true
    try {
      const result = await fetchAiHistory(1, 50, contextBankId.value)
      sessions.value = result.sessions
    } finally {
      loadingHistory.value = false
    }
  }

  function handleSessionChange(value: 'current' | number): void {
    if (value === 'current') {
      void loadCurrentSession()
      return
    }
    const session = sessions.value.find((item) => item.sessionId === value)
    if (session) {
      applySessionMessages(session)
      scrollToBottom()
    }
  }

  function scrollToBottom(smooth = false): void {
    void nextTick(() => {
      requestAnimationFrame(() => {
        messageContainer.value?.scrollTo({
          top: messageContainer.value.scrollHeight,
          behavior: smooth ? 'smooth' : 'auto'
        })
      })
    })
  }

  function appendMessage(payload: {
    content: string
    imageUrl?: string
    isMe: boolean
    isStreaming?: boolean
    isError?: boolean
  }): ChatMessage {
    const message: ChatMessage = {
      id: `local-${localMessageId.value++}`,
      sender: payload.isMe ? USER_NAME : BOT_NAME,
      content: payload.content,
      imageUrl: payload.imageUrl,
      time: formatCurrentTime(),
      isMe: payload.isMe,
      avatar: payload.isMe ? meAvatar : aiAvatar,
      isStreaming: payload.isStreaming,
      isError: payload.isError
    }
    messages.value.push(message)
    scrollToBottom()
    return message
  }

  async function sendMessage(payload: { message: string; imageUrl?: string }): Promise<void> {
    if (sending.value) return
    if (!payload.message && !payload.imageUrl) return

    appendMessage({
      content: payload.message,
      imageUrl: payload.imageUrl,
      isMe: true
    })
    const assistantMessage = appendMessage({
      content: '',
      isMe: false,
      isStreaming: true
    })
    sending.value = true
    streamController = new AbortController()
    const requestSelection = sessionSelection.value

    try {
      const result = await streamAiChat(
        {
          message: payload.message,
          imageUrl: payload.imageUrl,
          sessionId: typeof requestSelection === 'number' ? requestSelection : undefined,
          contextBankId: contextBankId.value,
          context: viewingCurrent.value ? buildPracticeContext() : undefined
        },
        {
          signal: streamController.signal,
          onDelta: (delta) => {
            assistantMessage.content += delta
            scrollToBottom()
          }
        }
      )
      assistantMessage.isStreaming = false
      if (!assistantMessage.content) assistantMessage.content = result.reply || result.content || '暂无返回内容'
    } catch (error: any) {
      assistantMessage.isStreaming = false
      assistantMessage.isError = true
      if (error?.name === 'AbortError') {
        assistantMessage.content = assistantMessage.content || '已停止生成。'
      } else {
        assistantMessage.content = error?.message || 'AI 请求失败，请稍后重试。'
      }
    } finally {
      streamController = null
      sending.value = false
      scrollToBottom()
      void refreshRecentSessions()
    }
  }

  function stopStreaming(): void {
    streamController?.abort()
  }

  function buildPracticeContext(): string | undefined {
    const context = practiceContext.value
    if (!hasPracticeContext.value || !context) return undefined

    const lines = [
      '请作为刷题 AI 助教回答用户问题。当前题目上下文如下，请优先结合该题目作答。',
      `题库：${context.bankName || '当前题库'}`,
      `题型：${context.type || '未知题型'}`,
      `章节：${context.chapter || '未分章'}`,
      `题目：${context.title || ''}`
    ]
    if (context.options?.length) lines.push('选项：', ...context.options)
    if (context.subQuestions?.length) lines.push('小问：', ...context.subQuestions)
    if (context.answer) lines.push(`参考答案：${context.answer}`)
    if (context.analysis) lines.push(`已有解析：${context.analysis}`)
    return lines.join('\n')
  }

  async function openChat(): Promise<void> {
    isDrawerVisible.value = true
    sessionSelection.value = 'current'
    await Promise.all([loadCurrentSession(), refreshRecentSessions()])
  }

  function closeChat(): void {
    stopStreaming()
    isDrawerVisible.value = false
  }

  function setPracticeContext(payload?: AiPracticeContextPayload): void {
    const previousBankId = contextBankId.value
    practiceContext.value = payload?.questionId ? payload : undefined
    if (previousBankId !== contextBankId.value) {
      sessionSelection.value = 'current'
      if (isDrawerVisible.value) {
        void Promise.all([loadCurrentSession(), refreshRecentSessions()])
      }
    }
  }

  onMounted(() => {
    mittBus.on('openChat', openChat)
    mittBus.on('setAiPracticeContext', setPracticeContext)
  })

  onUnmounted(() => {
    stopStreaming()
    mittBus.off('openChat', openChat)
    mittBus.off('setAiPracticeContext', setPracticeContext)
  })
</script>

<style lang="scss" scoped>
  .ai-floating-button {
    position: fixed;
    right: 24px;
    bottom: 32px;
    z-index: 1000;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 50px;
    height: 50px;
    color: #fff;
    cursor: pointer;
    background: var(--el-color-primary);
    border: 0;
    border-radius: 50%;
    box-shadow: 0 8px 22px rgb(37 99 235 / 22%);
    transition:
      transform 0.2s ease,
      background-color 0.2s ease;

    &:hover {
      background: var(--el-color-primary-light-3);
      transform: translateY(-2px);
    }
  }

  .ai-floating-icon {
    font-size: 23px;
  }

  .ai-context-dot {
    position: absolute;
    top: 7px;
    right: 7px;
    width: 9px;
    height: 9px;
    background: #22c55e;
    border: 2px solid #fff;
    border-radius: 50%;
  }

  .ai-drawer {
    display: flex;
    height: 100%;
    flex-direction: column;
  }

  .ai-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .ai-heading {
    min-width: 0;
  }

  .ai-title {
    font-size: 17px;
    font-weight: 650;
    color: #111827;
  }

  .ai-status {
    display: flex;
    gap: 6px;
    align-items: center;
    margin-top: 5px;
    overflow: hidden;
    font-size: 12px;
    color: #64748b;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .status-dot {
    width: 7px;
    height: 7px;
    border-radius: 50%;

    &.is-online {
      background: #16a34a;
    }

    &.is-offline {
      background: #dc2626;
    }
  }

  .status-divider {
    color: #cbd5e1;
  }

  .session-switcher {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 8px;
    align-items: center;
    margin: 14px 0 12px;
  }

  .practice-context {
    padding: 10px 12px;
    margin-bottom: 12px;
    background: #f8fafc;
    border: 1px solid #e5e7eb;
    border-radius: 7px;
  }

  .practice-context-meta {
    display: flex;
    gap: 8px;
    align-items: center;
    margin-bottom: 7px;
    font-size: 12px;
    color: #64748b;
  }

  .practice-context-title {
    display: -webkit-box;
    overflow: hidden;
    font-size: 13px;
    line-height: 1.55;
    color: #374151;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
  }

  .ai-body {
    display: flex;
    flex: 1;
    min-height: 0;
    flex-direction: column;
  }

  .message-list {
    flex: 1;
    min-height: 0;
    padding: 20px 4px;
    overflow-y: auto;
    border-top: 1px solid #e5e7eb;

    &::-webkit-scrollbar {
      width: 4px;
    }
  }

  .message-row {
    display: flex;
    gap: 9px;
    width: 100%;
    margin-bottom: 20px;
    animation: message-in 0.2s ease both;

    &.is-me {
      flex-direction: row-reverse;
    }

    &.is-error .message-bubble {
      color: #b91c1c;
      background: #fef2f2;
    }
  }

  .message-main {
    display: flex;
    flex-direction: column;
    max-width: min(80%, 400px);
  }

  .message-meta {
    display: flex;
    gap: 8px;
    align-items: center;
    margin-bottom: 5px;
    font-size: 11px;
  }

  .message-sender {
    font-weight: 600;
    color: #475569;
  }

  .message-time {
    color: #94a3b8;
  }

  .message-bubble {
    padding: 10px 13px;
    color: #1f2937;
    border-radius: 8px;
  }

  .message-right {
    background: #eff6ff;
  }

  .message-left {
    background: #f4f5f7;
  }

  .message-image {
    display: block;
    width: min(240px, 100%);
    max-height: 280px;
    margin-bottom: 8px;
    overflow: hidden;
    border-radius: 6px;

    &:last-child {
      margin-bottom: 0;
    }
  }

  .ai-message-markdown {
    overflow-wrap: anywhere;
    font-size: 14px;
    line-height: 1.65;

    :deep(p),
    :deep(ol),
    :deep(ul),
    :deep(blockquote),
    :deep(pre),
    :deep(table) {
      margin-bottom: 8px;
    }

    :deep(:last-child) {
      margin-bottom: 0;
    }
  }

  .typing-indicator {
    display: flex;
    gap: 4px;
    align-items: center;
    min-width: 34px;
    height: 22px;

    span {
      width: 5px;
      height: 5px;
      background: #94a3b8;
      border-radius: 50%;
      animation: typing 1.2s ease-in-out infinite;

      &:nth-child(2) {
        animation-delay: 0.15s;
      }

      &:nth-child(3) {
        animation-delay: 0.3s;
      }
    }
  }

  .message-input {
    padding: 12px 4px 4px;
  }

  @keyframes message-in {
    from {
      opacity: 0;
      transform: translateY(5px);
    }

    to {
      opacity: 1;
      transform: translateY(0);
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
    .ai-floating-button {
      right: 16px;
      bottom: 20px;
    }

    .message-main {
      max-width: 84%;
    }

    .message-list {
      padding-right: 0;
      padding-left: 0;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .message-row,
    .typing-indicator span {
      animation: none;
    }
  }
</style>
