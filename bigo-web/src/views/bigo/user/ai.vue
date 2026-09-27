<template>
  <div class="ai-page">
    <div class="ai-shell">
      <aside class="session-sidebar">
        <header class="sidebar-header">
          <div>
            <h2>最近会话</h2>
            <span>最近 7 天 · {{ totalSessions }} 个</span>
          </div>
          <ElButton
            text
            circle
            title="刷新会话"
            aria-label="刷新会话"
            :disabled="loadingSessions"
            @click="refreshSessions"
          >
            <ElIcon><Refresh /></ElIcon>
          </ElButton>
        </header>

        <div v-loading="loadingSessions" class="session-list">
          <button
            type="button"
            :class="['session-item', { active: viewingCurrent }]"
            @click="showCurrentSession"
          >
            <span class="session-icon is-current"><ArtSvgIcon icon="ri:chat-1-line" /></span>
            <span class="session-copy">
              <strong>当前会话</strong>
              <small>{{ currentSession?.updatedAt || formatCurrentDate() }}</small>
            </span>
          </button>

          <button
            v-for="session in recentSessions"
            :key="session.sessionId"
            type="button"
            :class="['session-item', { active: activeSessionId === session.sessionId }]"
            @click="selectHistoricalSession(session)"
          >
            <span :class="['session-icon', { 'is-bank': session.scopeType === 'bank' }]">
              <ArtSvgIcon
                :icon="session.scopeType === 'bank' ? 'ri:book-2-line' : 'ri:calendar-line'"
              />
            </span>
            <span class="session-copy">
              <strong>{{ session.title }}</strong>
              <small>{{ formatSessionTime(session.updatedAt) }}</small>
            </span>
          </button>

          <ElEmpty
            v-if="!loadingSessions && recentSessions.length === 0"
            :image-size="48"
            description="暂无更早会话"
          />
        </div>
      </aside>

      <section class="chat-panel">
        <header class="chat-header">
          <div class="chat-heading">
            <h2>{{ displayedTitle }}</h2>
            <span>{{ conversationSubtitle }}</span>
          </div>
          <ElButton
            text
            circle
            title="刷新对话"
            aria-label="刷新对话"
            :disabled="loadingConversation"
            @click="refreshConversation"
          >
            <ElIcon><Refresh /></ElIcon>
          </ElButton>
        </header>

        <div ref="conversationListRef" class="conversation-list">
          <div
            v-for="item in displayedMessages"
            :key="item.id"
            :class="[
              'conversation-item',
              item.role === 'user' ? 'is-user' : 'is-assistant',
              { 'is-error': item.isError }
            ]"
          >
            <div class="message-meta">
              <span>{{ item.role === 'user' ? '我' : 'AI 助教' }}</span>
              <span>{{ formatMessageTime(item.createdAt) }}</span>
            </div>
            <div class="message-content">
              <ElImage
                v-if="item.imageUrl"
                class="message-image"
                :src="item.imageUrl"
                :preview-src-list="[item.imageUrl]"
                fit="cover"
                draggable="false"
                preview-teleported
              />
              <div
                v-if="item.content"
                class="markdown-body"
                v-highlight
                v-html="renderQuestionMarkdown(item.content)"
              />
              <div v-else-if="item.isStreaming" class="typing-indicator" aria-label="正在回复">
                <span></span><span></span><span></span>
              </div>
            </div>
          </div>

          <ElEmpty
            v-if="!displayedMessages.length && !loadingConversation"
            :description="viewingCurrent ? '当前会话还没有消息' : '这个会话暂无消息'"
          />
        </div>

        <div class="composer-wrap">
          <AiChatComposer
            :streaming="sending"
            :disabled="loadingConversation"
            :rows="4"
            placeholder="输入问题，可粘贴图片"
            @send="sendMessage"
            @stop="stopStreaming"
          />
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
  import { Refresh } from '@element-plus/icons-vue'
  import { fetchAiCurrentSession, fetchAiHistory, streamAiChat } from '@/api/bigo'
  import AiChatComposer from '@/components/business/ai-chat-composer/index.vue'
  import '@/assets/styles/core/md.scss'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'

  defineOptions({ name: 'BigoUserAi' })

  interface ChatDisplayMessage {
    id: string | number
    role: 'user' | 'assistant'
    content: string
    imageUrl?: string
    createdAt: string
    isStreaming?: boolean
    isError?: boolean
  }

  const sending = ref(false)
  const loadingConversation = ref(false)
  const loadingSessions = ref(false)
  const currentSession = ref<Api.Bigo.AiChatSession | null>(null)
  const sessions = ref<Api.Bigo.AiChatSession[]>([])
  const totalSessions = ref(0)
  const sessionSelection = ref<'current' | number>('current')
  const displayedMessages = ref<ChatDisplayMessage[]>([])
  const conversationListRef = ref<HTMLElement>()
  const localMessageId = ref(1)
  let streamController: AbortController | null = null

  const viewingCurrent = computed(() => sessionSelection.value === 'current')
  const activeSessionId = computed(() =>
    typeof sessionSelection.value === 'number' ? sessionSelection.value : undefined
  )
  const recentSessions = computed(() =>
    sessions.value.filter((session) => session.sessionId !== currentSession.value?.sessionId)
  )
  const selectedHistoricalSession = computed(() =>
    typeof sessionSelection.value === 'number'
      ? sessions.value.find((session) => session.sessionId === sessionSelection.value)
      : undefined
  )
  const displayedTitle = computed(
    () => selectedHistoricalSession.value?.title || currentSession.value?.title || 'AI 助教'
  )
  const conversationSubtitle = computed(() => {
    if (selectedHistoricalSession.value) {
      return selectedHistoricalSession.value.scopeType === 'bank'
        ? '题库会话 · 最近 7 天'
        : '每日会话 · 最近 7 天'
    }
    return '当前会话'
  })

  function formatCurrentDate(): string {
    const now = new Date()
    const year = now.getFullYear()
    const month = String(now.getMonth() + 1).padStart(2, '0')
    const day = String(now.getDate()).padStart(2, '0')
    return `${year}-${month}-${day}`
  }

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

  function formatSessionTime(value: string): string {
    const parsed = new Date(value.replace(' ', 'T'))
    if (Number.isNaN(parsed.getTime())) return value
    return parsed.toLocaleString([], {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    })
  }

  function normalizeMessages(session: Api.Bigo.AiChatSession | null): ChatDisplayMessage[] {
    return (session?.messages || [])
      .filter((item) => item.role !== 'system')
      .map((item) => ({
        id: item.id,
        role: item.role === 'user' ? 'user' : 'assistant',
        content: item.content,
        imageUrl: item.imageUrl,
        createdAt: item.createdAt
      }))
  }

  async function scrollConversationToBottom(smooth = false): Promise<void> {
    await nextTick()
    requestAnimationFrame(() => {
      conversationListRef.value?.scrollTo({
        top: conversationListRef.value.scrollHeight,
        behavior: smooth ? 'smooth' : 'auto'
      })
    })
  }

  async function loadCurrentSession(): Promise<void> {
    loadingConversation.value = true
    try {
      const session = await fetchAiCurrentSession()
      currentSession.value = session
      if (viewingCurrent.value) {
        displayedMessages.value = normalizeMessages(session)
        await scrollConversationToBottom()
      }
    } finally {
      loadingConversation.value = false
    }
  }

  async function loadSessions(): Promise<void> {
    loadingSessions.value = true
    try {
      const result = await fetchAiHistory(1, 200)
      sessions.value = result.sessions
      totalSessions.value = result.total
    } finally {
      loadingSessions.value = false
    }
  }

  async function refreshSessions(): Promise<void> {
    await Promise.all([loadCurrentSession(), loadSessions()])
  }

  async function showCurrentSession(): Promise<void> {
    sessionSelection.value = 'current'
    await loadCurrentSession()
  }

  function selectHistoricalSession(session: Api.Bigo.AiChatSession): void {
    sessionSelection.value = session.sessionId
    displayedMessages.value = normalizeMessages(session)
    void scrollConversationToBottom(true)
  }

  async function refreshConversation(): Promise<void> {
    if (viewingCurrent.value) {
      await loadCurrentSession()
      return
    }
    await loadSessions()
    const session = sessions.value.find((item) => item.sessionId === activeSessionId.value)
    if (session) displayedMessages.value = normalizeMessages(session)
    await scrollConversationToBottom()
  }

  function appendMessage(payload: {
    role: 'user' | 'assistant'
    content: string
    imageUrl?: string
    isStreaming?: boolean
    isError?: boolean
  }): ChatDisplayMessage {
    const message: ChatDisplayMessage = {
      id: `local-${localMessageId.value++}`,
      role: payload.role,
      content: payload.content,
      imageUrl: payload.imageUrl,
      createdAt: new Date().toISOString(),
      isStreaming: payload.isStreaming,
      isError: payload.isError
    }
    displayedMessages.value.push(message)
    void scrollConversationToBottom()
    return message
  }

  async function sendMessage(payload: { message: string; imageUrl?: string }): Promise<void> {
    if (sending.value || (!payload.message && !payload.imageUrl)) return

    appendMessage({
      role: 'user',
      content: payload.message,
      imageUrl: payload.imageUrl
    })
    const assistantMessage = appendMessage({
      role: 'assistant',
      content: '',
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
          sessionId: typeof requestSelection === 'number' ? requestSelection : undefined
        },
        {
          signal: streamController.signal,
          onDelta: (delta) => {
            assistantMessage.content += delta
            void scrollConversationToBottom()
          }
        }
      )
      assistantMessage.isStreaming = false
      if (!assistantMessage.content) {
        assistantMessage.content = result.reply || result.content || '暂无返回内容'
      }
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
      await scrollConversationToBottom()
      void loadSessions()
    }
  }

  function stopStreaming(): void {
    streamController?.abort()
  }

  onMounted(() => void refreshSessions())
  onUnmounted(() => stopStreaming())
</script>

<style lang="scss" scoped>
  .ai-page {
    min-height: 100%;
    padding: 16px;
    background: #f5f6f8;
  }

  .ai-shell {
    display: grid;
    grid-template-columns: minmax(240px, 300px) minmax(0, 1fr);
    max-width: 1380px;
    min-height: calc(100vh - 96px);
    margin: 0 auto;
    overflow: hidden;
    background: #fff;
    border: 1px solid #e1e5eb;
    border-radius: 8px;
  }

  .session-sidebar {
    display: flex;
    min-width: 0;
    flex-direction: column;
    background: #fafbfc;
    border-right: 1px solid #e5e7eb;
  }

  .sidebar-header,
  .chat-header {
    display: flex;
    min-height: 72px;
    align-items: center;
    justify-content: space-between;
    padding: 14px 16px;
    border-bottom: 1px solid #e5e7eb;
  }

  .sidebar-header h2,
  .chat-header h2 {
    margin: 0;
    font-size: 16px;
    font-weight: 650;
    color: #111827;
  }

  .sidebar-header span,
  .chat-heading span {
    display: block;
    margin-top: 4px;
    font-size: 12px;
    color: #7b8493;
  }

  .session-list {
    flex: 1;
    min-height: 0;
    padding: 10px;
    overflow-y: auto;
  }

  .session-item {
    display: grid;
    grid-template-columns: 32px minmax(0, 1fr);
    gap: 10px;
    align-items: center;
    width: 100%;
    min-height: 56px;
    padding: 9px 10px;
    margin-bottom: 4px;
    text-align: left;
    cursor: pointer;
    background: transparent;
    border: 1px solid transparent;
    border-radius: 7px;
    transition:
      background-color 0.18s ease,
      border-color 0.18s ease;

    &:hover {
      background: #f1f3f5;
    }

    &.active {
      background: #eef4ff;
      border-color: #cbdcf8;
    }
  }

  .session-icon {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    color: #64748b;
    background: #e9edf2;
    border-radius: 6px;

    &.is-current {
      color: #2563eb;
      background: #dbeafe;
    }

    &.is-bank {
      color: #047857;
      background: #d1fae5;
    }
  }

  .session-copy {
    display: flex;
    min-width: 0;
    flex-direction: column;

    strong,
    small {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    strong {
      font-size: 13px;
      font-weight: 600;
      color: #273142;
    }

    small {
      margin-top: 4px;
      font-size: 11px;
      color: #929baa;
    }
  }

  .chat-panel {
    display: flex;
    min-width: 0;
    min-height: 0;
    flex-direction: column;
  }

  .chat-heading {
    min-width: 0;
  }

  .chat-heading h2,
  .chat-heading span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .conversation-list {
    display: flex;
    flex: 1;
    min-height: 420px;
    max-height: calc(100vh - 238px);
    flex-direction: column;
    gap: 22px;
    padding: 22px clamp(16px, 4vw, 48px);
    overflow-y: auto;
  }

  .conversation-item {
    width: fit-content;
    max-width: min(820px, 84%);
    animation: message-in 0.2s ease both;

    &.is-user {
      align-self: flex-end;

      .message-meta {
        justify-content: flex-end;
      }

      .message-content {
        background: #eef4ff;
      }
    }

    &.is-assistant {
      align-self: flex-start;
    }

    &.is-error .message-content {
      color: #b91c1c;
      background: #fef2f2;
    }
  }

  .message-meta {
    display: flex;
    gap: 8px;
    margin-bottom: 6px;
    font-size: 11px;
    color: #929baa;

    span:first-child {
      font-weight: 600;
      color: #556070;
    }
  }

  .message-content {
    min-width: 72px;
    padding: 12px 14px;
    overflow: hidden;
    font-size: 14px;
    line-height: 1.7;
    color: #202938;
    background: #f5f6f8;
    border-radius: 8px;
  }

  .message-image {
    display: block;
    width: min(320px, 100%);
    max-height: 380px;
    margin-bottom: 10px;
    overflow: hidden;
    border-radius: 6px;

    &:last-child {
      margin-bottom: 0;
    }
  }

  .markdown-body {
    overflow-wrap: anywhere;

    :deep(:last-child) {
      margin-bottom: 0;
    }
  }

  .typing-indicator {
    display: flex;
    gap: 5px;
    align-items: center;
    height: 23px;

    span {
      width: 5px;
      height: 5px;
      background: #8792a3;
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

  .composer-wrap {
    padding: 12px clamp(16px, 4vw, 48px) 18px;
    border-top: 1px solid #e5e7eb;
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

  @media (max-width: 820px) {
    .ai-shell {
      grid-template-columns: 1fr;
    }

    .session-sidebar {
      max-height: 220px;
      border-right: 0;
      border-bottom: 1px solid #e5e7eb;
    }

    .sidebar-header {
      min-height: 58px;
    }

    .session-list {
      display: flex;
      gap: 6px;
      padding: 8px 10px;
      overflow-x: auto;
    }

    .session-item {
      grid-template-columns: 28px minmax(120px, 180px);
      min-width: 190px;
      margin-bottom: 0;
    }

    .session-icon {
      width: 28px;
      height: 28px;
    }

    .conversation-list {
      min-height: 380px;
      max-height: none;
    }
  }

  @media (max-width: 640px) {
    .ai-page {
      padding: 0;
    }

    .ai-shell {
      min-height: calc(100vh - 64px);
      border: 0;
      border-radius: 0;
    }

    .chat-header {
      min-height: 62px;
    }

    .conversation-item {
      max-width: 94%;
    }

    .conversation-list {
      padding: 18px 12px;
    }

    .composer-wrap {
      padding: 10px 12px 14px;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .conversation-item,
    .typing-indicator span {
      animation: none;
    }
  }
</style>
