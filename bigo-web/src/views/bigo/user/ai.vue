<template>
  <div class="p-4">
    <ElRow :gutter="16">
      <ElCol :xs="24" :md="8">
        <ElCard>
          <template #header>
            <span>提问 AI 助教</span>
          </template>

          <ElForm label-width="80px">
            <ElFormItem label="题库上下文">
              <ElSelect v-model="contextBankId" clearable placeholder="可选" style="width: 220px">
                <ElOption v-for="bank in banks" :key="bank.id" :label="bank.name" :value="bank.id" />
              </ElSelect>
            </ElFormItem>
            <ElFormItem label="问题">
              <ElInput v-model="message" type="textarea" :rows="8" placeholder="请输入你的问题，例如：多选题如何快速排除干扰项？" />
            </ElFormItem>
            <ElFormItem>
              <ElButton type="primary" :loading="sending" @click="sendMessage">发送</ElButton>
            </ElFormItem>
          </ElForm>
        </ElCard>
      </ElCol>

      <ElCol :xs="24" :md="16">
        <ElCard>
          <template #header>
            <div class="flex items-center justify-between">
              <span>历史会话</span>
              <ElButton link @click="loadHistory">刷新</ElButton>
            </div>
          </template>

          <ElTimeline>
            <ElTimelineItem
              v-for="(item, index) in history"
              :key="index"
              :timestamp="item.createdAt"
              :type="item.role === 'assistant' ? 'primary' : 'success'"
            >
              <div class="text-sm"><strong>{{ item.role === 'assistant' ? 'AI' : '我' }}：</strong>{{ item.content }}</div>
            </ElTimelineItem>
          </ElTimeline>

          <ElEmpty v-if="history.length === 0" description="暂无会话记录" />
        </ElCard>
      </ElCol>
    </ElRow>
  </div>
</template>

<script setup lang="ts">
  import { fetchAiChat, fetchAiHistory, fetchBankList } from '@/api/bigo'

  defineOptions({ name: 'BigoUserAi' })

  const message = ref('')
  const sending = ref(false)
  const contextBankId = ref<number | undefined>()
  const banks = ref<Api.Bigo.BankItem[]>([])
  const history = ref<Api.Bigo.AiHistoryItem[]>([])

  const loadBanks = async () => {
    banks.value = await fetchBankList('all')
  }

  const loadHistory = async () => {
    const result = await fetchAiHistory(1, 50)
    history.value = result.list || []
  }

  const sendMessage = async () => {
    const normalizedMessage = message.value.trim()
    if (!normalizedMessage) {
      ElMessage.warning('请输入问题')
      return
    }

    sending.value = true
    try {
      const result = await fetchAiChat({
        message: normalizedMessage,
        contextBankId: contextBankId.value
      })
      ElMessage.success('AI 已返回解析')
      history.value = [
        {
          role: 'user',
          content: normalizedMessage,
          createdAt: new Date().toISOString()
        },
        {
          role: 'assistant',
          content: result.reply || result.content || '暂无返回内容',
          createdAt: new Date().toISOString()
        },
        ...history.value
      ]
      message.value = ''
    } finally {
      sending.value = false
    }
  }

  onMounted(async () => {
    await Promise.all([loadBanks(), loadHistory()])
  })
</script>
