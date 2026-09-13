<template>
  <div class="ai-page">
    <div class="ai-layout">
      <aside class="ai-sidebar">
        <ElCard class="question-card" shadow="never">
          <template #header>
            <div>
              <div class="card-title">提问 AI 助教</div>
              <div class="card-subtitle">
                {{ viewingCurrent ? '今天的提问会自动接续上下文' : '正在查看历史会话' }}
              </div>
            </div>
          </template>

          <ElAlert
            v-if="!viewingCurrent"
            title="历史会话仅供查看，返回今日会话后可以继续提问。"
            type="info"
            :closable="false"
            show-icon
            class="history-alert"
          />

          <ElForm label-position="top">
            <ElFormItem label="问题">
              <ElInput
                v-model="message"
                type="textarea"
                :rows="6"
                maxlength="4000"
                show-word-limit
                resize="none"
                placeholder="请输入你的问题，例如：多选题如何快速排除干扰项？"
                :disabled="sending || !viewingCurrent"
                @keydown.ctrl.enter.prevent="sendMessage"
                @keydown.meta.enter.prevent="sendMessage"
              />
            </ElFormItem>
            <ElButton
              v-if="viewingCurrent"
              type="primary"
              :loading="sending"
              class="send-button"
              @click="sendMessage"
            >
              发送问题
            </ElButton>
            <ElButton v-else class="send-button" @click="showTodaySession">返回今日会话</ElButton>
          </ElForm>

          <div class="memory-note">
            <ArtSvgIcon icon="ri:history-line" />
            <span>站内对话按天保存；刷题对话按题库保存，历史记录可在下方切换查看。</span>
          </div>
        </ElCard>

        <ElCard v-loading="loadingSessions" class="session-card" shadow="never">
          <template #header>
            <div class="session-heading">
              <div>
                <div class="card-title">会话记录</div>
                <div class="card-subtitle">共 {{ totalSessions }} 个会话</div>
              </div>
              <ElButton link :disabled="loadingSessions" @click="refreshSessions">刷新</ElButton>
            </div>
          </template>

          <div class="session-list">
            <button
              type="button"
              :class="['session-item', { active: viewingCurrent }]"
              @click="showTodaySession"
            >
              <span class="session-mark is-today"></span>
              <span class="session-copy">
                <strong>今日会话</strong>
                <small>{{ currentSession?.updatedAt || formatCurrentDate() }}</small>
              </span>
              <ElTag size="small" effect="plain">今天</ElTag>
            </button>

            <button
              v-for="session in historicalSessions"
              :key="session.sessionId"
              type="button"
              :class="['session-item', { active: activeSessionId === session.sessionId }]"
              @click="selectSession(session)"
            >
              <span :class="['session-mark', { 'is-bank': session.scopeType === 'bank' }]"></span>
              <span class="session-copy">
                <strong>{{ session.title }}</strong>
                <small>{{ formatSessionTime(session.updatedAt) }}</small>
              </span>
              <ElTag
                size="small"
                effect="plain"
                :type="session.scopeType === 'bank' ? 'success' : 'info'"
              >
                {{ session.scopeType === 'bank' ? '题库' : '日期' }}
              </ElTag>
            </button>
          </div>

          <ElEmpty
            v-if="!loadingSessions && historicalSessions.length === 0"
            :image-size="54"
            description="暂无更早的会话"
          />
          <ElButton v-if="hasMoreSessions" text class="load-more" @click="loadMoreSessions">
            加载更多
          </ElButton>
        </ElCard>
      </aside>

      <ElCard v-loading="loadingConversation" class="conversation-card" shadow="never">
        <template #header>
          <div class="conversation-header">
            <div>
              <div class="card-title">{{ displayedTitle }}</div>
              <div class="card-subtitle">{{ conversationSubtitle }}</div>
            </div>
            <ElButton link @click="refreshConversation">刷新</ElButton>
          </div>
        </template>

        <div v-if="displayedMessages.length" ref="conversationListRef" class="conversation-list">
          <div
            v-for="item in displayedMessages"
            :key="item.id"
            :class="['conversation-item', item.role === 'user' ? 'is-user' : 'is-assistant']"
          >
            <div class="message-meta">
              <span>{{ item.role === 'user' ? '我' : 'AI 助教' }}</span>
              <span>{{ formatMessageTime(item.createdAt) }}</span>
            </div>
            <div
              class="message-content markdown-body"
              v-html="renderQuestionMarkdown(item.content)"
            />
          </div>
        </div>

        <ElEmpty
          v-else-if="!loadingConversation"
          :description="viewingCurrent ? '今天还没有提问，开始第一条对话吧' : '这个会话暂无消息'"
        />
      </ElCard>
    </div>
  </div>
</template>

<script setup lang="ts">
  import { fetchAiChat, fetchAiCurrentSession, fetchAiHistory } from '@/api/bigo'
  import '@/assets/styles/core/md.scss'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'

  defineOptions({ name: 'BigoUserAi' })

  const sessionPageSize = 10
  const message = ref('')
  const sending = ref(false)
  const loadingConversation = ref(false)
  const loadingSessions = ref(false)
  const currentSession = ref<Api.Bigo.AiChatSession | null>(null)
  const sessions = ref<Api.Bigo.AiChatSession[]>([])
  const selectedHistoricalSession = ref<Api.Bigo.AiChatSession>()
  const totalSessions = ref(0)
  const loadedSessionPage = ref(0)
  const conversationListRef = ref<HTMLElement>()

  const viewingCurrent = computed(() => selectedHistoricalSession.value === undefined)
  const activeSessionId = computed(() => selectedHistoricalSession.value?.sessionId)
  const historicalSessions = computed(() =>
    sessions.value.filter((session) => session.sessionId !== currentSession.value?.sessionId)
  )
  const displayedSession = computed(() =>
    viewingCurrent.value ? currentSession.value : selectedHistoricalSession.value || null
  )
  const displayedMessages = computed(() =>
    (displayedSession.value?.messages || []).filter((item) => item.role !== 'system')
  )
  const displayedTitle = computed(
    () => displayedSession.value?.title || `AI 助教 · ${formatCurrentDate()}`
  )
  const conversationSubtitle = computed(() => {
    if (viewingCurrent.value) return '今日会话 · AI 会结合已有消息继续回答'
    return displayedSession.value?.scopeType === 'bank'
      ? '题库会话 · 历史记录'
      : '历史会话 · 仅查看'
  })
  const hasMoreSessions = computed(() => sessions.value.length < totalSessions.value)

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
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    })
  }

  async function scrollConversationToBottom(): Promise<void> {
    await nextTick()
    if (conversationListRef.value) {
      conversationListRef.value.scrollTop = conversationListRef.value.scrollHeight
    }
  }

  async function loadCurrentSession(): Promise<void> {
    loadingConversation.value = true
    try {
      currentSession.value = await fetchAiCurrentSession()
    } finally {
      loadingConversation.value = false
    }
    if (viewingCurrent.value) await scrollConversationToBottom()
  }

  async function loadSessions(reset: boolean): Promise<void> {
    if (loadingSessions.value) return
    loadingSessions.value = true
    try {
      const page = reset ? 1 : loadedSessionPage.value + 1
      const result = await fetchAiHistory(page, sessionPageSize)
      if (reset) {
        sessions.value = result.sessions
      } else {
        const knownIds = new Set(sessions.value.map((session) => session.sessionId))
        sessions.value.push(
          ...result.sessions.filter((session) => !knownIds.has(session.sessionId))
        )
      }
      loadedSessionPage.value = page
      totalSessions.value = result.total
      if (selectedHistoricalSession.value) {
        const refreshedSelection = sessions.value.find(
          (session) => session.sessionId === selectedHistoricalSession.value?.sessionId
        )
        if (refreshedSelection) selectedHistoricalSession.value = refreshedSelection
      }
    } finally {
      loadingSessions.value = false
    }
  }

  async function refreshSessions(): Promise<void> {
    await Promise.all([loadCurrentSession(), loadSessions(true)])
  }

  function loadMoreSessions(): void {
    void loadSessions(false)
  }

  function showTodaySession(): void {
    selectedHistoricalSession.value = undefined
    void scrollConversationToBottom()
  }

  function selectSession(session: Api.Bigo.AiChatSession): void {
    selectedHistoricalSession.value = session
    void scrollConversationToBottom()
  }

  async function refreshConversation(): Promise<void> {
    if (viewingCurrent.value) {
      await loadCurrentSession()
      return
    }
    const selectedId = selectedHistoricalSession.value?.sessionId
    await loadSessions(true)
    if (selectedId && sessions.value.some((session) => session.sessionId === selectedId)) {
      selectedHistoricalSession.value = sessions.value.find(
        (session) => session.sessionId === selectedId
      )
      await scrollConversationToBottom()
    }
  }

  async function sendMessage(): Promise<void> {
    if (!viewingCurrent.value) {
      showTodaySession()
      return
    }
    const normalizedMessage = message.value.trim()
    if (!normalizedMessage) {
      ElMessage.warning('请输入问题')
      return
    }

    sending.value = true
    try {
      await fetchAiChat({ message: normalizedMessage })
      message.value = ''
      await Promise.all([loadCurrentSession(), loadSessions(true)])
      await scrollConversationToBottom()
    } finally {
      sending.value = false
    }
  }

  onMounted(() => void refreshSessions())
</script>

<style lang="scss" scoped>
  .ai-page {
    min-height: 100%;
    padding: 16px;
    background: #f5f7fa;
  }

  .ai-layout {
    display: grid;
    grid-template-columns: minmax(280px, 360px) minmax(0, 1fr);
    gap: 16px;
    max-width: 1380px;
    margin: 0 auto;
  }

  .ai-sidebar {
    display: flex;
    flex-direction: column;
    gap: 16px;
    min-width: 0;
  }

  .question-card,
  .session-card,
  .conversation-card {
    border-color: #e5e7eb;
  }

  .card-title {
    font-size: 16px;
    font-weight: 700;
    color: #111827;
  }

  .card-subtitle {
    margin-top: 4px;
    font-size: 12px;
    color: #64748b;
  }

  .history-alert {
    margin-bottom: 14px;
  }

  .send-button {
    width: 100%;
  }

  .memory-note {
    display: flex;
    gap: 8px;
    align-items: flex-start;
    padding: 11px 12px;
    margin-top: 18px;
    font-size: 12px;
    line-height: 1.6;
    color: #64748b;
    background: #f8fafc;
    border-radius: 8px;
  }

  .session-heading,
  .conversation-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .session-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
    max-height: 360px;
    overflow-y: auto;
  }

  .session-item {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    gap: 10px;
    align-items: center;
    width: 100%;
    padding: 11px;
    text-align: left;
    cursor: pointer;
    background: transparent;
    border: 1px solid transparent;
    border-radius: 8px;

    &:hover {
      background: #f8fafc;
    }

    &.active {
      background: #eff6ff;
      border-color: #bfdbfe;
    }
  }

  .session-mark {
    width: 9px;
    height: 9px;
    background: #94a3b8;
    border-radius: 50%;

    &.is-today {
      background: #2563eb;
    }

    &.is-bank {
      background: #059669;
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
      color: #1f2937;
    }

    small {
      margin-top: 4px;
      font-size: 11px;
      color: #94a3b8;
    }
  }

  .load-more {
    width: 100%;
    margin-top: 8px;
  }

  .conversation-card {
    min-height: calc(100vh - 104px);
  }

  .conversation-list {
    display: flex;
    flex-direction: column;
    gap: 20px;
    max-height: calc(100vh - 190px);
    padding-right: 6px;
    overflow-y: auto;
  }

  .conversation-item {
    max-width: 86%;

    &.is-user {
      align-self: flex-end;

      .message-meta {
        justify-content: flex-end;
      }

      .message-content {
        background: #eff6ff;
      }
    }

    &.is-assistant {
      align-self: flex-start;
    }
  }

  .message-meta {
    display: flex;
    gap: 8px;
    margin-bottom: 6px;
    font-size: 12px;
    color: #94a3b8;

    span:first-child {
      font-weight: 600;
      color: #475569;
    }
  }

  .message-content {
    padding: 12px 14px;
    font-size: 14px;
    line-height: 1.7;
    color: #1f2937;
    background: #f8fafc;
    border-radius: 9px;

    :deep(:last-child) {
      margin-bottom: 0;
    }
  }

  @media (max-width: 991px) {
    .ai-layout {
      grid-template-columns: 1fr;
    }

    .conversation-card {
      min-height: 480px;
    }

    .conversation-list {
      max-height: none;
    }
  }

  @media (max-width: 640px) {
    .ai-page {
      padding: 12px;
    }

    .conversation-item {
      max-width: 94%;
    }
  }
</style>
