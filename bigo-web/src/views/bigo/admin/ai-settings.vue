<template>
  <div class="settings-page">
    <header class="page-heading">
      <div>
        <h1>AI 配置</h1>
        <p>保存多套模型配置，并按用途快速切换。</p>
      </div>
      <ElButton type="primary" @click="openCreateDialog">
        <ElIcon><Plus /></ElIcon>
        新建配置
      </ElButton>
    </header>

    <main v-loading="loading" class="settings-content">
      <section class="settings-card usage-card">
        <div class="section-heading">
          <div>
            <h2>用途分配</h2>
            <p>选择配置后需点击“应用选择”，成功后立即生效。</p>
          </div>
        </div>
        <div class="usage-grid">
          <ElFormItem label="AI 助教与文本处理">
            <ElSelect v-model="usage.chatProfileId" placeholder="选择 AI 配置">
              <ElOption
                v-for="profile in saved.profiles"
                :key="profile.id"
                :label="profile.name"
                :value="profile.id"
              >
                <span>{{ profile.name }}</span>
                <small>{{ profile.model }}</small>
              </ElOption>
            </ElSelect>
          </ElFormItem>
          <ElFormItem label="识图、OCR 与 AI 阅卷">
            <ElSelect v-model="usage.multimodalProfileId" placeholder="选择 AI 配置">
              <ElOption
                v-for="profile in saved.profiles"
                :key="profile.id"
                :label="profile.name"
                :value="profile.id"
              >
                <span>{{ profile.name }}</span>
                <small>{{ profile.model }}</small>
              </ElOption>
            </ElSelect>
          </ElFormItem>
        </div>
        <div class="usage-actions">
          <span>批量补答案和图片录入也使用识图配置。</span>
          <ElButton type="primary" :loading="bindingSaving" @click="saveUsage"> 应用选择 </ElButton>
        </div>
      </section>

      <section class="settings-card profiles-card">
        <div class="section-heading">
          <div>
            <h2>配置方案</h2>
            <p>API Key 加密保存，页面只显示脱敏结果。</p>
          </div>
          <span class="profile-count">{{ saved.profiles.length }} 项</span>
        </div>

        <div class="profile-list">
          <article v-for="profile in saved.profiles" :key="profile.id" class="profile-item">
            <div class="profile-main">
              <div class="profile-title">
                <strong>{{ profile.name }}</strong>
                <ElTag
                  v-if="profile.id === saved.chatProfileId"
                  size="small"
                  type="success"
                  effect="plain"
                >
                  AI 助教
                </ElTag>
                <ElTag
                  v-if="profile.id === saved.multimodalProfileId"
                  size="small"
                  type="success"
                  effect="plain"
                >
                  识图与阅卷
                </ElTag>
                <ElTag v-if="!isActive(profile.id)" size="small" type="info" effect="plain">
                  未分配
                </ElTag>
                <ElTag v-if="!profile.editable" size="small" type="info" effect="plain">
                  环境变量
                </ElTag>
              </div>
              <div class="profile-meta">
                <span>{{ profile.model }}</span>
                <span class="profile-url">{{ profile.baseUrl }}</span>
                <span v-if="profile.proxyUrl" class="profile-url">
                  代理：{{ profile.proxyUrl }}
                </span>
                <span>{{
                  profile.apiKeyConfigured ? profile.maskedApiKey : '未配置 API Key'
                }}</span>
              </div>
            </div>
            <div v-if="profile.editable" class="profile-actions">
              <ElButton text type="primary" @click="openEditDialog(profile)">编辑</ElButton>
              <ElButton
                text
                type="danger"
                :disabled="isActive(profile.id)"
                @click="deleteProfile(profile)"
              >
                删除
              </ElButton>
            </div>
          </article>
        </div>
      </section>
    </main>

    <ElDialog
      v-model="dialogVisible"
      :title="editingProfile ? '编辑 AI 配置' : '新建 AI 配置'"
      width="520px"
      destroy-on-close
    >
      <ElForm label-position="top">
        <ElFormItem label="配置名称" required>
          <ElInput
            v-model.trim="profileForm.name"
            maxlength="64"
            placeholder="例如：硅基流动 Qwen"
          />
        </ElFormItem>
        <ElFormItem label="模型名称" required>
          <ElInput v-model.trim="profileForm.model" placeholder="例如 Qwen/Qwen3-VL-32B-Instruct" />
        </ElFormItem>
        <ElFormItem label="接口地址" required>
          <ElInput v-model.trim="profileForm.baseUrl" placeholder="https://api.example.com/v1" />
        </ElFormItem>
        <ElFormItem label="网络代理（可选）">
          <ElInput
            v-model.trim="profileForm.proxyUrl"
            placeholder="例如 socks5h://127.0.0.1:19090"
          />
          <div class="form-tip">仅此配置经代理访问，支持 HTTP、HTTPS、SOCKS5 与 SOCKS5H。</div>
        </ElFormItem>
        <ElFormItem label="API Key">
          <ElInput
            v-model="profileForm.apiKey"
            type="password"
            show-password
            autocomplete="new-password"
            :disabled="profileForm.clearApiKey"
            :placeholder="profileKeyPlaceholder"
          />
          <ElCheckbox
            v-if="editingProfile?.apiKeyConfigured"
            v-model="profileForm.clearApiKey"
            class="clear-key"
          >
            清除当前 API Key
          </ElCheckbox>
        </ElFormItem>
      </ElForm>
      <ElAlert
        v-if="profileTestResult"
        class="test-result"
        :type="profileTestResult.type"
        :title="profileTestResult.title"
        :description="profileTestResult.description"
        :closable="false"
        show-icon
      />
      <template #footer>
        <div class="dialog-actions">
          <ElButton :loading="profileTesting" :disabled="profileSaving" @click="testProfile">
            测试连接
          </ElButton>
          <div>
            <ElButton :disabled="profileTesting" @click="dialogVisible = false">取消</ElButton>
            <ElButton
              type="primary"
              :loading="profileSaving"
              :disabled="profileTesting"
              @click="saveProfile"
            >
              保存
            </ElButton>
          </div>
        </div>
      </template>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
  import {
    fetchAISetting,
    fetchCreateAIProfile,
    fetchDeleteAIProfile,
    fetchSaveAIUsage,
    fetchTestAIProfile,
    fetchUpdateAIProfile
  } from '@/api/bigo'
  import { Plus } from '@element-plus/icons-vue'

  defineOptions({ name: 'BigoAdminAISettings' })

  const emptyProfileForm = (): Api.Bigo.SaveAIProfilePayload => ({
    name: '',
    model: '',
    baseUrl: '',
    proxyUrl: '',
    apiKey: '',
    clearApiKey: false
  })
  const loading = ref(false)
  const bindingSaving = ref(false)
  const profileSaving = ref(false)
  const profileTesting = ref(false)
  const profileTestResult = ref<{
    type: 'success' | 'error'
    title: string
    description: string
  }>()
  const dialogVisible = ref(false)
  const editingProfile = ref<Api.Bigo.AIProfile>()
  const saved = reactive<Api.Bigo.AISetting>({
    chat: {
      model: '',
      baseUrl: '',
      proxyUrl: '',
      apiKeyConfigured: false,
      maskedApiKey: '<empty>'
    },
    multimodal: {
      model: '',
      baseUrl: '',
      proxyUrl: '',
      apiKeyConfigured: false,
      maskedApiKey: '<empty>'
    },
    source: 'environment',
    profiles: [],
    chatProfileId: -1,
    multimodalProfileId: -2
  })
  const usage = reactive<Api.Bigo.SaveAIUsageSettingPayload>({
    chatProfileId: -1,
    multimodalProfileId: -2
  })
  const profileForm = reactive<Api.Bigo.SaveAIProfilePayload>(emptyProfileForm())
  const profileKeyPlaceholder = computed(() =>
    editingProfile.value?.apiKeyConfigured
      ? `已配置 ${editingProfile.value.maskedApiKey}，留空表示不修改`
      : '请输入 API Key'
  )

  watch(
    () => [
      profileForm.model,
      profileForm.baseUrl,
      profileForm.proxyUrl,
      profileForm.apiKey,
      profileForm.clearApiKey
    ],
    () => {
      profileTestResult.value = undefined
    }
  )

  function assignSetting(setting: Api.Bigo.AISetting): void {
    Object.assign(saved, setting)
    usage.chatProfileId = setting.chatProfileId
    usage.multimodalProfileId = setting.multimodalProfileId
  }

  async function loadSettings(): Promise<void> {
    loading.value = true
    try {
      assignSetting(await fetchAISetting())
    } finally {
      loading.value = false
    }
  }

  function isActive(profileId: number): boolean {
    return profileId === saved.chatProfileId || profileId === saved.multimodalProfileId
  }

  function openCreateDialog(): void {
    editingProfile.value = undefined
    Object.assign(profileForm, emptyProfileForm())
    profileTestResult.value = undefined
    dialogVisible.value = true
  }

  function openEditDialog(profile: Api.Bigo.AIProfile): void {
    editingProfile.value = profile
    Object.assign(profileForm, {
      name: profile.name,
      model: profile.model,
      baseUrl: profile.baseUrl,
      proxyUrl: profile.proxyUrl,
      apiKey: '',
      clearApiKey: false
    })
    profileTestResult.value = undefined
    dialogVisible.value = true
  }

  async function testProfile(): Promise<void> {
    if (!profileForm.model || !profileForm.baseUrl) {
      ElMessage.warning('请先填写模型名称和接口地址')
      return
    }
    profileTesting.value = true
    profileTestResult.value = undefined
    try {
      const result = await fetchTestAIProfile({
        profileId: editingProfile.value?.id ?? 0,
        model: profileForm.model,
        baseUrl: profileForm.baseUrl,
        proxyUrl: profileForm.proxyUrl,
        apiKey: profileForm.apiKey,
        clearApiKey: profileForm.clearApiKey
      })
      profileTestResult.value = {
        type: 'success',
        title: `${result.message}（${result.latencyMs} ms）`,
        description: `模型返回：${result.responsePreview}`
      }
    } catch (error) {
      profileTestResult.value = {
        type: 'error',
        title: '测试失败',
        description: error instanceof Error ? error.message : 'AI 请求测试失败'
      }
    } finally {
      profileTesting.value = false
    }
  }

  async function saveProfile(): Promise<void> {
    if (!profileForm.name || !profileForm.model || !profileForm.baseUrl) {
      ElMessage.warning('请完整填写配置名称、模型名称和接口地址')
      return
    }
    profileSaving.value = true
    try {
      const payload = { ...profileForm }
      if (editingProfile.value) {
        await fetchUpdateAIProfile(editingProfile.value.id, payload)
      } else {
        await fetchCreateAIProfile(payload)
      }
      dialogVisible.value = false
      await loadSettings()
      ElMessage.success(
        editingProfile.value
          ? 'AI 配置已更新；请确认用途分配并应用选择'
          : 'AI 配置已创建；请在用途分配中选择并应用'
      )
    } finally {
      profileSaving.value = false
    }
  }

  async function deleteProfile(profile: Api.Bigo.AIProfile): Promise<void> {
    await ElMessageBox.confirm(`删除 AI 配置“${profile.name}”？`, '删除配置', {
      type: 'warning'
    })
    await fetchDeleteAIProfile(profile.id)
    await loadSettings()
    ElMessage.success('AI 配置已删除')
  }

  async function saveUsage(): Promise<void> {
    bindingSaving.value = true
    try {
      assignSetting(await fetchSaveAIUsage({ ...usage }))
      ElMessage.success('用途配置已切换并立即生效')
    } finally {
      bindingSaving.value = false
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
  .page-heading,
  .settings-content {
    max-width: 1080px;
    margin-right: auto;
    margin-left: auto;
  }
  .page-heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 18px;
    h1 {
      margin: 0 0 5px;
      font-size: 26px;
      color: #111827;
    }
    p {
      margin: 0;
      color: #64748b;
    }
  }
  .settings-content {
    display: grid;
    gap: 16px;
  }
  .settings-card {
    padding: 22px;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 12px;
  }
  .section-heading {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    margin-bottom: 18px;
    h2 {
      margin: 0;
      font-size: 18px;
      color: #111827;
    }
    p {
      margin: 4px 0 0;
      font-size: 13px;
      color: #64748b;
    }
  }
  .usage-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 18px;
    .el-select {
      width: 100%;
    }
    :deep(.el-select-dropdown__item) {
      display: flex;
      justify-content: space-between;
      gap: 18px;
      small {
        overflow: hidden;
        color: #94a3b8;
        text-overflow: ellipsis;
      }
    }
  }
  .usage-actions {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-top: 16px;
    border-top: 1px solid #eef0f3;
    span {
      font-size: 12px;
      color: #64748b;
    }
  }
  .profile-count {
    font-size: 13px;
    color: #64748b;
  }
  .profile-list {
    border-top: 1px solid #eef0f3;
  }
  .profile-item {
    display: flex;
    gap: 18px;
    align-items: center;
    justify-content: space-between;
    padding: 16px 0;
    border-bottom: 1px solid #eef0f3;
    &:last-child {
      padding-bottom: 0;
      border-bottom: 0;
    }
  }
  .profile-main {
    min-width: 0;
  }
  .profile-title {
    display: flex;
    gap: 8px;
    align-items: center;
    strong {
      color: #111827;
    }
  }
  .profile-meta {
    display: flex;
    flex-wrap: wrap;
    gap: 6px 16px;
    margin-top: 7px;
    font-size: 12px;
    color: #64748b;
  }
  .profile-url {
    overflow: hidden;
    max-width: 420px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .profile-actions {
    display: flex;
    flex: none;
  }
  .clear-key {
    width: 100%;
    margin-top: 6px;
  }
  .form-tip {
    margin-top: 6px;
    font-size: 12px;
    line-height: 1.5;
    color: #64748b;
  }
  .test-result {
    margin-top: 4px;
    :deep(.el-alert__description) {
      line-height: 1.6;
      white-space: pre-wrap;
      word-break: break-word;
    }
  }
  .dialog-actions {
    display: flex;
    gap: 12px;
    align-items: center;
    justify-content: space-between;
  }
  @media (max-width: 720px) {
    .settings-page {
      padding: 14px;
    }
    .page-heading {
      gap: 14px;
      align-items: flex-start;
      h1 {
        font-size: 22px;
      }
    }
    .settings-card {
      padding: 16px;
    }
    .usage-grid {
      grid-template-columns: 1fr;
      gap: 0;
    }
    .usage-actions,
    .profile-item {
      align-items: stretch;
      flex-direction: column;
    }
    .usage-actions {
      gap: 12px;
      .el-button {
        width: 100%;
      }
    }
    .profile-actions {
      justify-content: flex-end;
    }
    .profile-url {
      max-width: 100%;
    }
    .dialog-actions {
      align-items: stretch;
      flex-direction: column;
      > .el-button {
        width: 100%;
      }
      > div {
        display: flex;
        .el-button {
          flex: 1;
        }
      }
    }
  }
</style>
