<template>
  <div class="settings-page">
    <header class="page-heading">
      <div>
        <span>SYSTEM AI</span>
        <h1>AI 服务设置</h1>
        <p>统一维护对话、题目解析和智能阅卷使用的模型配置。</p>
      </div>
      <ElTag effect="plain">{{ sourceLabel }}</ElTag>
    </header>

    <main v-loading="loading" class="settings-card">
      <section class="provider-section">
        <div class="section-heading">
          <div><h2>文本对话模型</h2><p>用于 AI 助教对话和纯文本解析。</p></div>
          <ElTag type="info" effect="plain">Chat</ElTag>
        </div>
        <div class="form-grid">
          <ElFormItem label="模型名称" required>
            <ElInput v-model.trim="form.chat.model" placeholder="例如 deepseek-chat" />
          </ElFormItem>
          <ElFormItem label="接口地址" required>
            <ElInput v-model.trim="form.chat.baseUrl" placeholder="https://api.example.com/v1" />
          </ElFormItem>
          <ElFormItem label="API Key">
            <ElInput
              v-model="form.chat.apiKey"
              type="password"
              show-password
              autocomplete="new-password"
              :disabled="form.chat.clearApiKey"
              :placeholder="keyPlaceholder(saved.chat)"
            />
            <ElCheckbox v-model="form.chat.clearApiKey" class="clear-key">
              恢复使用服务器环境变量中的密钥
            </ElCheckbox>
          </ElFormItem>
        </div>
      </section>

      <section class="provider-section">
        <div class="section-heading">
          <div><h2>视觉与阅卷模型</h2><p>用于题图识别、自动阅卷和批量补充答案。</p></div>
          <ElButton text type="primary" @click="copyChatConfig">复制文本模型配置</ElButton>
        </div>
        <div class="form-grid">
          <ElFormItem label="模型名称" required>
            <ElInput
              v-model.trim="form.multimodal.model"
              placeholder="例如 Qwen3-VL-32B-Instruct"
            />
          </ElFormItem>
          <ElFormItem label="接口地址" required>
            <ElInput
              v-model.trim="form.multimodal.baseUrl"
              placeholder="https://api.example.com/v1"
            />
          </ElFormItem>
          <ElFormItem label="API Key">
            <ElInput
              v-model="form.multimodal.apiKey"
              type="password"
              show-password
              autocomplete="new-password"
              :disabled="form.multimodal.clearApiKey"
              :placeholder="keyPlaceholder(saved.multimodal)"
            />
            <ElCheckbox v-model="form.multimodal.clearApiKey" class="clear-key">
              恢复使用服务器环境变量中的密钥
            </ElCheckbox>
          </ElFormItem>
        </div>
      </section>

      <footer class="form-footer">
        <div
          ><ElIcon><Lock /></ElIcon><span>API Key 加密保存且不会回显明文</span></div
        >
        <ElButton type="primary" :loading="saving" @click="saveSettings">保存并立即应用</ElButton>
      </footer>
    </main>
  </div>
</template>

<script setup lang="ts">
  import { fetchAISetting, fetchSaveAISetting } from '@/api/bigo'
  import { Lock } from '@element-plus/icons-vue'

  defineOptions({ name: 'BigoAdminAISettings' })

  const emptyProvider = (): Api.Bigo.SaveAIProviderSettingPayload => ({
    model: '',
    baseUrl: '',
    apiKey: '',
    clearApiKey: false
  })
  const loading = ref(false)
  const saving = ref(false)
  const saved = reactive<Api.Bigo.AISetting>({
    chat: { model: '', baseUrl: '', apiKeyConfigured: false, maskedApiKey: '<empty>' },
    multimodal: { model: '', baseUrl: '', apiKeyConfigured: false, maskedApiKey: '<empty>' },
    source: 'environment'
  })
  const form = reactive<Api.Bigo.SaveAISettingPayload>({
    chat: emptyProvider(),
    multimodal: emptyProvider()
  })
  const sourceLabel = computed(() =>
    saved.source === 'database' ? '管理后台配置已生效' : '当前使用服务器环境变量'
  )

  function keyPlaceholder(provider: Api.Bigo.AIProviderSetting): string {
    return provider.apiKeyConfigured
      ? `已配置 ${provider.maskedApiKey}，留空表示不修改`
      : '请输入 API Key'
  }

  function assignSetting(setting: Api.Bigo.AISetting): void {
    Object.assign(saved, setting)
    Object.assign(form.chat, {
      model: setting.chat.model,
      baseUrl: setting.chat.baseUrl,
      apiKey: '',
      clearApiKey: false
    })
    Object.assign(form.multimodal, {
      model: setting.multimodal.model,
      baseUrl: setting.multimodal.baseUrl,
      apiKey: '',
      clearApiKey: false
    })
  }

  async function loadSettings(): Promise<void> {
    loading.value = true
    try {
      assignSetting(await fetchAISetting())
    } finally {
      loading.value = false
    }
  }

  function copyChatConfig(): void {
    form.multimodal.model = form.chat.model
    form.multimodal.baseUrl = form.chat.baseUrl
    form.multimodal.apiKey = form.chat.apiKey
    form.multimodal.clearApiKey = form.chat.clearApiKey
  }

  async function saveSettings(): Promise<void> {
    if (
      !form.chat.model ||
      !form.chat.baseUrl ||
      !form.multimodal.model ||
      !form.multimodal.baseUrl
    ) {
      ElMessage.warning('请完整填写两套模型名称和接口地址')
      return
    }
    saving.value = true
    try {
      assignSetting(
        await fetchSaveAISetting({
          chat: { ...form.chat },
          multimodal: { ...form.multimodal }
        })
      )
      ElMessage.success('AI 设置已保存并立即生效')
    } finally {
      saving.value = false
    }
  }

  onMounted(() => void loadSettings())
</script>

<style lang="scss" scoped>
  .settings-page {
    min-height: 100%;
    padding: 24px;
    background: #f5f7fa;
  }
  .page-heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    max-width: 1080px;
    margin: 0 auto 18px;
    h1 {
      margin: 5px 0;
      font-size: 28px;
      color: #0f172a;
    }
    p {
      margin: 0;
      color: #64748b;
    }
    > div > span {
      font-size: 11px;
      font-weight: 700;
      letter-spacing: 0.12em;
      color: #64748b;
    }
  }
  .settings-card {
    max-width: 1080px;
    padding: 24px;
    margin: 0 auto;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 14px;
  }
  .provider-section + .provider-section {
    padding-top: 24px;
    margin-top: 24px;
    border-top: 1px solid #e5e7eb;
  }
  .section-heading {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    margin-bottom: 18px;
    h2 {
      margin: 0;
      font-size: 19px;
      color: #0f172a;
    }
    p {
      margin: 5px 0 0;
      font-size: 13px;
      color: #64748b;
    }
  }
  .form-grid {
    display: grid;
    grid-template-columns: 1fr 1.5fr;
    gap: 0 18px;
    .el-form-item:last-child {
      grid-column: 1 / -1;
    }
  }
  .clear-key {
    display: block;
    width: 100%;
    margin-top: 6px;
  }
  .form-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-top: 22px;
    margin-top: 24px;
    border-top: 1px solid #e5e7eb;
    > div {
      display: flex;
      gap: 7px;
      align-items: center;
      font-size: 12px;
      color: #64748b;
    }
  }
  @media (max-width: 640px) {
    .settings-page {
      padding: 16px;
    }
    .page-heading,
    .section-heading,
    .form-footer {
      gap: 12px;
      align-items: stretch;
      flex-direction: column;
    }
    .settings-card {
      padding: 17px;
    }
    .form-grid {
      grid-template-columns: 1fr;
      .el-form-item:last-child {
        grid-column: auto;
      }
    }
    .form-footer .el-button {
      width: 100%;
    }
  }
</style>
