<template>
  <div class="translation-settings-page">
    <header class="page-heading">
      <div>
        <span>DICTIONARY SERVICE</span>
        <h1>翻译服务设置</h1>
        <p>配置官方翻译接口，为全站顶栏的查词入口提供服务。</p>
      </div>
      <ElTag :type="form.enabled ? 'success' : 'info'" effect="plain">
        {{ form.enabled ? '服务已启用' : '服务未启用' }}
      </ElTag>
    </header>

    <main v-loading="loading" class="settings-card">
      <section class="provider-heading">
        <span class="provider-icon"><ArtSvgIcon icon="ri:translate-2" /></span>
        <div>
          <h2>有道智云 · 文本翻译</h2>
          <p>使用官方 HTTPS API，支持自动中英互译；接口返回音标或扩展释义时会一并展示。</p>
        </div>
        <ElSwitch v-model="form.enabled" inline-prompt active-text="启用" inactive-text="停用" />
      </section>

      <ElAlert type="info" :closable="false" show-icon>
        <template #title>
          请先在有道智云控制台创建应用并绑定“文本翻译”服务，再填写应用 ID 与应用密钥。
        </template>
      </ElAlert>

      <ElForm label-position="top" class="credential-form">
        <ElFormItem label="服务提供方">
          <ElInput model-value="有道智云（官方 API）" disabled />
        </ElFormItem>
        <ElFormItem label="应用 ID">
          <ElInput v-model.trim="form.appKey" placeholder="有道智云应用管理中的应用 ID" />
        </ElFormItem>
        <ElFormItem label="应用密钥">
          <ElInput
            v-model="form.apiSecret"
            type="password"
            show-password
            autocomplete="new-password"
            :placeholder="secretPlaceholder"
          />
          <div v-if="saved.apiSecretConfigured" class="secret-tools">
            <span>密钥已加密保存，留空表示不修改</span>
            <ElCheckbox v-model="form.clearApiSecret">清除已保存密钥</ElCheckbox>
          </div>
        </ElFormItem>
      </ElForm>

      <footer class="form-actions">
        <div>
          <strong>凭据仅保存在服务端</strong>
          <span>浏览器不会收到应用密钥；用户查词请求由 Bigo 后端代发。</span>
        </div>
        <div class="action-buttons">
          <ElButton :loading="testing" :disabled="!saved.enabled" @click="testSetting">
            测试连接
          </ElButton>
          <ElButton type="primary" :loading="saving" @click="saveSetting">保存并应用</ElButton>
        </div>
      </footer>

      <div v-if="testResult" class="test-result">
        <ArtSvgIcon icon="ri:checkbox-circle-line" />
        <span>连接正常：hello → {{ testResult.translations.join('；') }}</span>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
  import {
    fetchSaveTranslationSetting,
    fetchTestTranslationSetting,
    fetchTranslationSetting
  } from '@/api/bigo'

  defineOptions({ name: 'BigoAdminTranslationSettings' })

  const loading = ref(false)
  const saving = ref(false)
  const testing = ref(false)
  const testResult = ref<Api.Bigo.TranslationResult | null>(null)
  const saved = reactive<Api.Bigo.TranslationSetting>({
    enabled: false,
    provider: 'youdao',
    appKey: '',
    apiSecretConfigured: false,
    source: 'default'
  })
  const form = reactive<Api.Bigo.SaveTranslationSettingPayload>({
    enabled: false,
    provider: 'youdao',
    appKey: '',
    apiSecret: '',
    clearApiSecret: false
  })

  const secretPlaceholder = computed(() =>
    saved.apiSecretConfigured ? '密钥已保存，留空不修改' : '请输入应用密钥'
  )

  function assignSetting(value: Api.Bigo.TranslationSetting): void {
    Object.assign(saved, value)
    Object.assign(form, {
      enabled: value.enabled,
      provider: 'youdao',
      appKey: value.appKey,
      apiSecret: '',
      clearApiSecret: false
    })
  }

  async function loadSetting(): Promise<void> {
    loading.value = true
    try {
      assignSetting(await fetchTranslationSetting())
    } finally {
      loading.value = false
    }
  }

  async function saveSetting(): Promise<void> {
    if (form.enabled && !form.appKey.trim()) {
      ElMessage.warning('请填写有道智云应用 ID')
      return
    }
    saving.value = true
    testResult.value = null
    try {
      assignSetting(await fetchSaveTranslationSetting({ ...form }))
      ElMessage.success('翻译服务配置已保存')
    } finally {
      saving.value = false
    }
  }

  async function testSetting(): Promise<void> {
    testing.value = true
    testResult.value = null
    try {
      testResult.value = await fetchTestTranslationSetting()
      ElMessage.success('翻译服务连接正常')
    } catch (error) {
      ElMessage.error(error instanceof Error ? error.message : '测试失败，请检查配置')
    } finally {
      testing.value = false
    }
  }

  onMounted(() => void loadSetting())
</script>

<style lang="scss" scoped>
  .translation-settings-page {
    min-height: 100%;
    padding: 24px;
    background: #f5f7fa;
  }

  .page-heading,
  .settings-card {
    max-width: 900px;
    margin-inline: auto;
  }

  .page-heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 18px;

    > div > span {
      font-size: 11px;
      font-weight: 700;
      letter-spacing: 0.12em;
      color: #64748b;
    }

    h1 {
      margin: 5px 0;
      font-size: 28px;
      color: #0f172a;
    }

    p {
      margin: 0;
      color: #64748b;
    }
  }

  .settings-card {
    padding: 26px;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 14px;
  }

  .provider-heading {
    display: grid;
    grid-template-columns: auto 1fr auto;
    gap: 14px;
    align-items: center;
    margin-bottom: 20px;

    h2 {
      margin: 0;
      font-size: 18px;
      color: #0f172a;
    }

    p {
      margin: 5px 0 0;
      font-size: 13px;
      color: #64748b;
    }
  }

  .provider-icon {
    display: grid;
    width: 44px;
    height: 44px;
    font-size: 20px;
    color: #315fba;
    background: #edf3ff;
    border-radius: 12px;
    place-items: center;
  }

  .credential-form {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0 16px;
    margin-top: 22px;

    .el-form-item:first-child {
      grid-column: 1 / -1;
    }
  }

  .secret-tools {
    display: flex;
    justify-content: space-between;
    width: 100%;
    margin-top: 6px;
    font-size: 12px;
    color: #64748b;
  }

  .form-actions {
    display: flex;
    gap: 20px;
    align-items: center;
    justify-content: space-between;
    padding-top: 20px;
    margin-top: 4px;
    border-top: 1px solid #e5e7eb;

    > div:first-child {
      display: grid;
      gap: 4px;
    }

    strong {
      font-size: 13px;
      color: #334155;
    }

    span {
      font-size: 12px;
      color: #64748b;
    }
  }

  .action-buttons {
    display: flex;
    flex: 0 0 auto;
    gap: 10px;
  }

  .test-result {
    display: flex;
    gap: 8px;
    align-items: center;
    padding: 12px 14px;
    margin-top: 18px;
    font-size: 13px;
    color: #047857;
    background: #ecfdf5;
    border: 1px solid #a7f3d0;
    border-radius: 10px;
  }

  @media (max-width: 640px) {
    .translation-settings-page {
      padding: 16px;
    }

    .page-heading,
    .form-actions {
      gap: 12px;
      align-items: stretch;
      flex-direction: column;
    }

    .settings-card {
      padding: 18px;
    }

    .provider-heading {
      grid-template-columns: auto 1fr;

      .el-switch {
        grid-column: 1 / -1;
      }
    }

    .credential-form {
      grid-template-columns: 1fr;

      .el-form-item:first-child {
        grid-column: auto;
      }
    }

    .secret-tools,
    .action-buttons {
      align-items: stretch;
      flex-direction: column;
    }
  }
</style>
