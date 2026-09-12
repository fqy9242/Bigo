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
        <div class="ai-header">
          <div>
            <span class="text-base font-medium">AI 助教</span>
            <div class="mt-1.5 flex-c gap-1 text-xs text-g-600">
              <div class="h-2 w-2 rounded-full" :class="isOnline ? 'bg-success/100' : 'bg-danger/100'"></div>
              <span>{{ isOnline ? '在线' : '离线' }}</span>
              <span class="memory-divider">·</span>
              <span>{{ memoryHint }}</span>
            </div>
          </div>
          <ElIcon class="c-p" :size="20" @click="closeChat">
            <Close />
          </ElIcon>
        </div>

        <div v-if="hasPracticeContext" class="practice-context">
          <div class="practice-context-meta">
            <ElTag size="small" type="primary" effect="plain">{{ practiceContext?.type || '题目' }}</ElTag>
            <span>{{ practiceContext?.bankName || '当前题库' }}</span>
          </div>
          <div class="practice-context-title">{{ practiceContext?.title }}</div>
        </div>

        <div v-loading="loadingHistory" class="ai-body">
          <div ref="messageContainer" class="message-list">
            <template v-for="message in messages" :key="message.id">
              <div :class="['message-row', message.isMe ? 'is-me' : 'is-ai']">
                <ElAvatar :size="32" :src="message.avatar" class="shrink-0" />
                <div :class="['message-main', message.isMe ? 'items-end' : 'items-start']">
                  <div :class="['message-meta', message.isMe ? 'flex-row-reverse' : 'flex-row']">
                    <span class="font-medium">{{ message.sender }}</span>
                    <span class="text-g-600">{{ message.time }}</span>
                  </div>
                  <div :class="['message-bubble', message.isMe ? 'message-right' : 'message-left']">
                    <div class="markdown-body ai-message-markdown" v-highlight v-html="renderQuestionMarkdown(message.content)" />
                  </div>
                </div>
              </div>
            </template>
          </div>

          <div class="message-input">
            <ElInput
              v-model="messageText"
              type="textarea"
              :rows="3"
              placeholder="输入问题"
              resize="none"
              :disabled="sending"
              @keydown.enter.exact.prevent="sendMessage"
            />
            <div class="message-actions">
              <div class="context-hint">
                <span>{{ hasPracticeContext ? '已关联当前题目，并按题库保留记忆' : '当天内持续保留会话记忆' }}</span>
              </div>
              <ElButton type="primary" :loading="sending" @click="sendMessage" v-ripple>发送</ElButton>
            </div>
          </div>
        </div>
      </div>
    </ElDrawer>
  </div>
</template>

<script setup lang="ts">
  import { Close } from '@element-plus/icons-vue'
  import { fetchAiChat, fetchAiCurrentSession } from '@/api/bigo'
  import '@/assets/styles/core/md.scss'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'
  import { mittBus } from '@/utils/sys'
  import type { AiPracticeContextPayload } from '@/utils/sys/mittBus'
  import meAvatar from '@/assets/images/avatar/avatar5.webp'
  import aiAvatar from '@/assets/images/avatar/avatar10.webp'

  defineOptions({ name: 'ArtChatWindow' })

  interface ChatMessage {
    id: number
    sender: string
    content: string
    time: string
    isMe: boolean
    avatar: string
  }

  const MOBILE_BREAKPOINT = 640
  const SCROLL_DELAY = 100
  const BOT_NAME = 'AI 助教'
  const USER_NAME = '我'

  const { width } = useWindowSize()
  const isMobile = computed(() => width.value < MOBILE_BREAKPOINT)

  const isDrawerVisible = ref(false)
  const isOnline = ref(true)
  const sending = ref(false)
  const loadingHistory = ref(false)
  const practiceContext = ref<AiPracticeContextPayload>()
  let historyLoadSequence = 0

  const messageText = ref('')
  const messageId = ref(1)
  const messageContainer = ref<HTMLElement | null>(null)

  const hasPracticeContext = computed(() => Boolean(practiceContext.value?.bankId && practiceContext.value?.questionId))
  const contextBankId = computed(() => (hasPracticeContext.value ? practiceContext.value?.bankId : undefined))
  const currentScopeIdentity = computed(() =>
    contextBankId.value ? `bank:${contextBankId.value}` : `daily:${formatCurrentDate()}`
  )
  const memoryHint = computed(() =>
    contextBankId.value
      ? `题库会话 · ${practiceContext.value?.bankName || '当前题库'}`
      : `今日会话 · ${formatCurrentDate()}`
  )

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
    if (!value) {
      return formatCurrentTime()
    }
    const parsed = new Date(value.replace(' ', 'T'))
    if (Number.isNaN(parsed.getTime())) {
      return value.slice(11, 16) || value
    }
    return parsed.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  }

  function createGreetingMessages(): ChatMessage[] {
    const content = contextBankId.value
      ? '你好，我会记住你在这个题库里的问题。切换题目后，也可以继续追问。'
      : '你好，我是 AI 助教。今天在站内的提问会保留在同一个会话中。'
    return [
      {
        id: messageId.value++,
        sender: BOT_NAME,
        content,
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
        time: formatMessageTime(item.createdAt),
        isMe,
        avatar: isMe ? meAvatar : aiAvatar
      }
    })
  }

  async function loadCurrentSession(): Promise<void> {
    const sequence = ++historyLoadSequence
    loadingHistory.value = true
    try {
      const session = await fetchAiCurrentSession(contextBankId.value)
      if (sequence !== historyLoadSequence) {
        return
      }
      applySessionMessages(session)
      scrollToBottom()
    } catch {
      if (sequence === historyLoadSequence) {
        messages.value = createGreetingMessages()
      }
    } finally {
      if (sequence === historyLoadSequence) {
        loadingHistory.value = false
      }
    }
  }

  function scrollToBottom(): void {
    nextTick(() => {
      setTimeout(() => {
        if (messageContainer.value) {
          messageContainer.value.scrollTop = messageContainer.value.scrollHeight
        }
      }, SCROLL_DELAY)
    })
  }

  function appendMessage(content: string, isMe: boolean): void {
    messages.value.push({
      id: messageId.value++,
      sender: isMe ? USER_NAME : BOT_NAME,
      content,
      time: formatCurrentTime(),
      isMe,
      avatar: isMe ? meAvatar : aiAvatar
    })
    scrollToBottom()
  }

  async function sendMessage(): Promise<void> {
    const text = messageText.value.trim()
    if (!text || sending.value) {
      return
    }

    appendMessage(text, true)
    messageText.value = ''
    sending.value = true
    const requestScope = currentScopeIdentity.value

    try {
      const result = await fetchAiChat({
        message: text,
        contextBankId: contextBankId.value,
        context: buildPracticeContext()
      })
      if (requestScope === currentScopeIdentity.value) {
        appendMessage(result.reply || result.content || '暂无返回内容', false)
      } else {
        await loadCurrentSession()
      }
    } catch (error: any) {
      if (requestScope === currentScopeIdentity.value) {
        appendMessage(error?.message || 'AI 请求失败，请稍后重试。', false)
      }
    } finally {
      sending.value = false
    }
  }

  function buildPracticeContext(): string | undefined {
    const context = practiceContext.value
    if (!hasPracticeContext.value || !context) {
      return undefined
    }

    const lines = [
      '请作为刷题 AI 助教回答用户问题。当前题目上下文如下，请优先结合该题目作答。',
      `题库：${context.bankName || '当前题库'}`,
      `题型：${context.type || '未知题型'}`,
      `章节：${context.chapter || '未分章'}`,
      `题目：${context.title || ''}`
    ]

    if (context.options?.length) {
      lines.push('选项：', ...context.options)
    }
    if (context.subQuestions?.length) {
      lines.push('小问：', ...context.subQuestions)
    }
    if (context.answer) {
      lines.push(`参考答案：${context.answer}`)
    }
    if (context.analysis) {
      lines.push(`已有解析：${context.analysis}`)
    }

    return lines.join('\n')
  }

  function openChat(): void {
    isDrawerVisible.value = true
    void loadCurrentSession()
  }

  function closeChat(): void {
    isDrawerVisible.value = false
  }

  function setPracticeContext(payload?: AiPracticeContextPayload): void {
    const previousBankId = contextBankId.value
    practiceContext.value = payload?.questionId ? payload : undefined
    if (previousBankId !== contextBankId.value && isDrawerVisible.value) {
      void loadCurrentSession()
    }
  }

  onMounted(() => {
    scrollToBottom()
    mittBus.on('openChat', openChat)
    mittBus.on('setAiPracticeContext', setPracticeContext)
  })

  onUnmounted(() => {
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
    width: 52px;
    height: 52px;
    color: #fff;
    cursor: pointer;
    background: var(--el-color-primary);
    border: 0;
    border-radius: 50%;
    box-shadow: 0 12px 28px rgb(37 99 235 / 28%);
    transition:
      transform 0.2s ease,
      box-shadow 0.2s ease;

    &:hover {
      box-shadow: 0 16px 34px rgb(37 99 235 / 34%);
      transform: translateY(-2px);
    }
  }

  .ai-floating-icon {
    font-size: 24px;
  }

  .ai-context-dot {
    position: absolute;
    top: 8px;
    right: 8px;
    width: 10px;
    height: 10px;
    background: #22c55e;
    border: 2px solid #fff;
    border-radius: 50%;
  }

  .ai-drawer {
    display: flex;
    flex-direction: column;
    height: 100%;
  }

  .ai-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 16px;
  }

  .practice-context {
    padding: 12px;
    margin-bottom: 12px;
    background: var(--el-fill-color-light);
    border: 1px solid var(--art-border-color);
    border-radius: 8px;
  }

  .practice-context-meta {
    display: flex;
    gap: 8px;
    align-items: center;
    margin-bottom: 8px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }

  .practice-context-title {
    display: -webkit-box;
    overflow: hidden;
    font-size: 13px;
    line-height: 1.5;
    color: var(--el-text-color-primary);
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
    padding: 24px 16px;
    overflow-y: auto;
    border-top: 1px solid var(--art-border-color);

    &::-webkit-scrollbar {
      width: 4px;
    }
  }

  .message-row {
    display: flex;
    gap: 8px;
    width: 100%;
    margin-bottom: 24px;

    &.is-me {
      flex-direction: row-reverse;
    }
  }

  .message-main {
    display: flex;
    flex-direction: column;
    max-width: min(78%, 390px);
  }

  .message-meta {
    display: flex;
    gap: 8px;
    margin-bottom: 4px;
    font-size: 12px;
  }

  .message-bubble {
    padding: 10px 14px;
    color: var(--art-gray-900);
    border-radius: 8px;
  }

  .message-right {
    background: var(--el-color-primary-light-9);
  }

  .message-left {
    background: var(--el-fill-color-light);
  }

  .ai-message-markdown {
    font-size: 14px;
    line-height: 1.6;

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

  .message-input {
    padding: 16px 16px 0;
  }

  .message-actions {
    display: flex;
    gap: 12px;
    align-items: center;
    justify-content: space-between;
    margin-top: 12px;
  }

  .context-hint {
    min-width: 0;
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }

  @media (max-width: 640px) {
    .ai-floating-button {
      right: 16px;
      bottom: 20px;
    }

    .message-main {
      max-width: 84%;
    }
  }
</style>
