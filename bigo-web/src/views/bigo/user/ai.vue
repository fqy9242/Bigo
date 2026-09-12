<template>
  <div class="ai-page">
    <ElRow :gutter="16">
      <ElCol :xs="24" :md="8">
        <ElCard class="question-card" shadow="never">
          <template #header>
            <div>
              <div class="card-title">提问 AI 助教</div>
              <div class="card-subtitle">今天的提问会自动接续上下文</div>
            </div>
          </template>

          <ElForm label-position="top">
            <ElFormItem label="问题">
              <ElInput
                v-model="message"
                type="textarea"
                :rows="9"
                maxlength="4000"
                show-word-limit
                placeholder="请输入你的问题，例如：多选题如何快速排除干扰项？"
                :disabled="sending"
                @keydown.ctrl.enter.prevent="sendMessage"
              />
            </ElFormItem>
            <ElButton type="primary" :loading="sending" class="send-button" @click="sendMessage">发送问题</ElButton>
          </ElForm>

          <div class="memory-note">
            <ArtSvgIcon icon="ri:history-line" />
            <span>站内非刷题场景按自然日保存为一个会话，第二天自动开始新会话。</span>
          </div>
        </ElCard>
      </ElCol>

      <ElCol :xs="24" :md="16">
        <ElCard v-loading="loadingHistory" class="conversation-card" shadow="never">
          <template #header>
            <div class="conversation-header">
              <div>
                <div class="card-title">{{ sessionTitle }}</div>
                <div class="card-subtitle">今日会话 · AI 会结合下方历史继续回答</div>
              </div>
              <ElButton link @click="loadCurrentSession">刷新</ElButton>
            </div>
          </template>

          <div v-if="history.length" class="conversation-list">
            <div
              v-for="item in history"
              :key="item.id"
              :class="['conversation-item', item.role === 'user' ? 'is-user' : 'is-assistant']"
            >
              <div class="message-meta">
                <span>{{ item.role === 'user' ? '我' : 'AI 助教' }}</span>
                <span>{{ formatMessageTime(item.createdAt) }}</span>
              </div>
              <div class="message-content markdown-body" v-html="renderQuestionMarkdown(item.content)" />
            </div>
          </div>

          <ElEmpty v-else description="今天还没有提问，开始第一条对话吧" />
        </ElCard>
      </ElCol>
    </ElRow>
  </div>
</template>

<script setup lang="ts">
  import { fetchAiChat, fetchAiCurrentSession } from '@/api/bigo'
  import '@/assets/styles/core/md.scss'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'

  defineOptions({ name: 'BigoUserAi' })

  const message = ref('')
  const sending = ref(false)
  const loadingHistory = ref(false)
  const history = ref<Api.Bigo.AiChatMessage[]>([])
  const sessionTitle = ref(`AI 助教 · ${formatCurrentDate()}`)

  function formatCurrentDate(): string {
    const now = new Date()
    const year = now.getFullYear()
    const month = String(now.getMonth() + 1).padStart(2, '0')
    const day = String(now.getDate()).padStart(2, '0')
    return `${year}-${month}-${day}`
  }

  function formatMessageTime(value: string): string {
    const parsed = new Date(value.replace(' ', 'T'))
    if (Number.isNaN(parsed.getTime())) {
      return value
    }
    return parsed.toLocaleString([], {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    })
  }

  const loadCurrentSession = async () => {
    loadingHistory.value = true
    try {
      const session = await fetchAiCurrentSession()
      sessionTitle.value = session?.title || `AI 助教 · ${formatCurrentDate()}`
      history.value = (session?.messages || []).filter((item) => item.role !== 'system')
    } finally {
      loadingHistory.value = false
    }
  }

  const sendMessage = async () => {
    const normalizedMessage = message.value.trim()
    if (!normalizedMessage) {
      ElMessage.warning('请输入问题')
      return
    }

    sending.value = true
    try {
      const result = await fetchAiChat({ message: normalizedMessage })
      const timestamp = new Date().toISOString()
      const temporaryId = Date.now()
      history.value.push(
        {
          id: temporaryId,
          role: 'user',
          content: normalizedMessage,
          createdAt: timestamp
        },
        {
          id: temporaryId + 1,
          role: 'assistant',
          content: result.reply || result.content || '暂无返回内容',
          createdAt: timestamp
        }
      )
      sessionTitle.value = result.title
      message.value = ''
    } finally {
      sending.value = false
    }
  }

  onMounted(loadCurrentSession)
</script>

<style lang="scss" scoped>
  .ai-page {
    padding: 16px;
  }

  .question-card,
  .conversation-card {
    border-color: var(--art-border-color);
  }

  .card-title {
    font-size: 16px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }

  .card-subtitle {
    margin-top: 4px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }

  .send-button {
    width: 100%;
  }

  .memory-note {
    display: flex;
    gap: 8px;
    align-items: flex-start;
    padding: 12px;
    margin-top: 20px;
    font-size: 12px;
    line-height: 1.6;
    color: var(--el-text-color-secondary);
    background: var(--el-fill-color-light);
    border-radius: 8px;
  }

  .conversation-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .conversation-card {
    min-height: 520px;
  }

  .conversation-list {
    display: flex;
    flex-direction: column;
    gap: 20px;
    max-height: calc(100vh - 220px);
    padding-right: 6px;
    overflow-y: auto;
  }

  .conversation-item {
    max-width: 88%;

    &.is-user {
      align-self: flex-end;

      .message-meta {
        justify-content: flex-end;
      }

      .message-content {
        background: var(--el-color-primary-light-9);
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
    color: var(--el-text-color-secondary);

    span:first-child {
      font-weight: 600;
      color: var(--el-text-color-regular);
    }
  }

  .message-content {
    padding: 12px 14px;
    font-size: 14px;
    line-height: 1.7;
    color: var(--el-text-color-primary);
    background: var(--el-fill-color-light);
    border-radius: 8px;

    :deep(:last-child) {
      margin-bottom: 0;
    }
  }

  @media (max-width: 991px) {
    .conversation-card {
      min-height: auto;
      margin-top: 16px;
    }

    .conversation-list {
      max-height: none;
    }
  }
</style>
