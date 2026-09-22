<template>
  <div class="email-settings-page">
    <section class="page-heading">
      <div>
        <span>SYSTEM EMAIL</span>
        <h1>邮件服务设置</h1>
        <p>统一配置系统通知与每日数据备份，保存后无需重启即可生效。</p>
      </div>
      <ElTag :type="form.enabled ? 'success' : 'info'" effect="plain">
        {{ form.enabled ? '服务已启用' : '服务未启用' }}
      </ElTag>
    </section>

    <div class="settings-layout">
      <main v-loading="loading" class="settings-card">
        <div class="card-heading">
          <div>
            <h2>SMTP 配置</h2>
            <p>密码将加密保存，页面不会回显明文。</p>
          </div>
          <ElSwitch v-model="form.enabled" inline-prompt active-text="启用" inactive-text="停用" />
        </div>

        <ElForm ref="formRef" :model="form" :rules="formRules" label-position="top">
          <div class="form-grid">
            <ElFormItem label="SMTP 服务器" prop="smtpHost">
              <ElInput v-model.trim="form.smtpHost" placeholder="例如 smtp.qq.com" />
            </ElFormItem>
            <ElFormItem label="端口" prop="smtpPort">
              <ElInputNumber v-model="form.smtpPort" :min="1" :max="65535" style="width: 100%" />
            </ElFormItem>
            <ElFormItem label="登录账号">
              <ElInput v-model.trim="form.username" placeholder="通常为完整邮箱地址" />
            </ElFormItem>
            <ElFormItem label="授权码 / 密码">
              <ElInput
                v-model="form.password"
                type="password"
                show-password
                autocomplete="new-password"
                :placeholder="passwordPlaceholder"
              />
              <div class="password-tools">
                <span v-if="saved.passwordConfigured">已安全保存密码，留空表示不修改</span>
                <ElCheckbox v-if="saved.passwordConfigured" v-model="form.clearPassword"
                  >清除已保存密码</ElCheckbox
                >
              </div>
            </ElFormItem>
            <ElFormItem label="发件人名称">
              <ElInput v-model.trim="form.fromName" placeholder="Bigo 学习提醒" />
            </ElFormItem>
            <ElFormItem label="发件邮箱" prop="fromAddress">
              <ElInput v-model.trim="form.fromAddress" placeholder="noreply@example.com" />
            </ElFormItem>
          </div>

          <div class="tls-row">
            <div>
              <strong>安全连接（TLS）</strong>
              <span>465 端口使用直接 TLS，587 端口使用 STARTTLS。</span>
            </div>
            <ElSwitch v-model="form.useTls" />
          </div>

          <div class="backup-settings">
            <div class="backup-heading">
              <div>
                <strong>每日数据备份</strong>
                <span>每天 12:00（北京时间）生成数据库备份并作为邮件附件发送。</span>
              </div>
              <ElSwitch
                v-model="form.backupEnabled"
                inline-prompt
                active-text="启用"
                inactive-text="停用"
              />
            </div>
            <ElFormItem label="备份接收邮箱" prop="backupRecipient">
              <ElInput v-model.trim="form.backupRecipient" placeholder="例如 admin@example.com" />
            </ElFormItem>
            <p class="backup-note">
              邮件会直接附带 .sql.gz 数据库备份；系统私有存储同时保留一份，可在下方下载。
            </p>
          </div>

          <div class="form-actions">
            <span
              >当前来源：{{ saved.source === 'database' ? '管理后台配置' : '服务器环境变量' }}</span
            >
            <ElButton type="primary" :loading="saving" @click="saveSettings"> 保存并应用 </ElButton>
          </div>
        </ElForm>
      </main>

      <aside class="side-stack">
        <section class="info-card">
          <span class="info-icon"
            ><ElIcon><Lock /></ElIcon
          ></span>
          <h3>凭据安全</h3>
          <p>SMTP 密码使用服务器密钥进行 AES-GCM 加密，接口只返回“是否已配置”。</p>
        </section>

        <section class="test-card">
          <div>
            <h3>发送测试邮件</h3>
            <p>请先保存配置，再验证连接和发件权限。</p>
          </div>
          <ElInput v-model.trim="testRecipient" placeholder="测试收件邮箱" />
          <ElButton
            class="test-button"
            :loading="testing"
            :disabled="!saved.enabled"
            @click="sendTest"
          >
            <ElIcon><Promotion /></ElIcon>发送测试邮件
          </ElButton>
        </section>

        <section class="provider-card">
          <h3>常见服务</h3>
          <button type="button" @click="applyPreset('smtp.qq.com', 465)">
            <span>QQ 邮箱</span><small>smtp.qq.com · 465</small>
          </button>
          <button type="button" @click="applyPreset('smtp.163.com', 465)">
            <span>网易邮箱</span><small>smtp.163.com · 465</small>
          </button>
          <button type="button" @click="applyPreset('smtp.gmail.com', 587)">
            <span>Gmail</span><small>smtp.gmail.com · 587</small>
          </button>
        </section>
      </aside>
    </div>

    <section class="backup-history-card">
      <div class="backup-history-heading">
        <div>
          <h2>数据库备份</h2>
          <p>查看最近 50 次任务，或立即创建一次手动备份。</p>
        </div>
        <div class="backup-history-actions">
          <ElButton :loading="backupLoading" @click="loadBackups">刷新</ElButton>
          <ElButton
            type="primary"
            :loading="backupStarting"
            :disabled="!saved.backupEnabled"
            @click="startBackup"
          >
            立即备份
          </ElButton>
        </div>
      </div>

      <div v-loading="backupLoading" class="backup-history-content">
        <ElEmpty v-if="!backupRuns.length && !backupLoading" description="暂无备份记录" />
        <div v-else class="backup-list">
          <div v-for="item in backupRuns" :key="item.id" class="backup-item">
            <div class="backup-summary">
              <div>
                <strong>{{ item.filename || `备份任务 #${item.id}` }}</strong>
                <span>{{ item.createdAt }} · {{ item.manual ? '手动' : '自动' }}</span>
              </div>
              <ElTag :type="backupStatusType(item.status)" effect="plain">
                {{ backupStatusLabel(item.status) }}
              </ElTag>
            </div>
            <div class="backup-meta">
              <span>{{ item.fileSize ? formatFileSize(item.fileSize) : '等待生成' }}</span>
              <span>收件邮箱：{{ item.recipient }}</span>
              <span v-if="item.errorMessage" class="backup-error">{{ item.errorMessage }}</span>
              <ElButton
                v-if="item.downloadable"
                type="primary"
                text
                :loading="downloadingBackupId === item.id"
                @click="downloadBackup(item)"
              >
                下载
              </ElButton>
            </div>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
  import {
    fetchDatabaseBackupNow,
    fetchDataBackups,
    fetchDownloadDataBackup,
    fetchEmailSetting,
    fetchSaveEmailSetting,
    fetchTestEmailSetting
  } from '@/api/bigo'
  import { Lock, Promotion } from '@element-plus/icons-vue'
  import type { FormInstance, FormRules } from 'element-plus'
  import FileSaver from 'file-saver'

  defineOptions({ name: 'BigoAdminEmailSettings' })

  const formRef = ref<FormInstance>()
  const loading = ref(false)
  const saving = ref(false)
  const testing = ref(false)
  const backupLoading = ref(false)
  const backupStarting = ref(false)
  const downloadingBackupId = ref<number>()
  const backupRuns = ref<Api.Bigo.DataBackupRun[]>([])
  const testRecipient = ref('')
  const saved = reactive<Api.Bigo.EmailSetting>({
    enabled: false,
    smtpHost: '',
    smtpPort: 587,
    username: '',
    fromName: 'Bigo 学习提醒',
    fromAddress: '',
    useTls: true,
    passwordConfigured: false,
    source: 'environment',
    backupEnabled: false,
    backupRecipient: ''
  })
  const form = reactive<Api.Bigo.SaveEmailSettingPayload>({
    enabled: false,
    smtpHost: '',
    smtpPort: 587,
    username: '',
    password: '',
    clearPassword: false,
    fromName: 'Bigo 学习提醒',
    fromAddress: '',
    useTls: true,
    backupEnabled: false,
    backupRecipient: ''
  })
  const passwordPlaceholder = computed(() =>
    saved.passwordConfigured ? '留空则继续使用已保存密码' : '请输入邮箱授权码或 SMTP 密码'
  )
  const formRules: FormRules = {
    smtpHost: [{ validator: validateHost, trigger: 'blur' }],
    smtpPort: [{ required: true, message: '请输入 SMTP 端口', trigger: 'change' }],
    fromAddress: [{ validator: validateSender, trigger: 'blur' }],
    backupRecipient: [{ validator: validateBackupRecipient, trigger: 'blur' }]
  }

  function validateHost(_rule: unknown, value: string, callback: (error?: Error) => void): void {
    callback(
      form.enabled && !value.trim() ? new Error('启用邮件服务前请填写 SMTP 服务器') : undefined
    )
  }

  function validateSender(_rule: unknown, value: string, callback: (error?: Error) => void): void {
    const valid = /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim())
    callback(form.enabled && !valid ? new Error('启用邮件服务前请填写有效的发件邮箱') : undefined)
  }

  function validateBackupRecipient(
    _rule: unknown,
    value: string,
    callback: (error?: Error) => void
  ): void {
    const valid = /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim())
    callback(
      form.backupEnabled && !valid ? new Error('启用自动备份前请填写有效的通知邮箱') : undefined
    )
  }

  function assignSetting(setting: Api.Bigo.EmailSetting): void {
    Object.assign(saved, setting)
    Object.assign(form, {
      enabled: setting.enabled,
      smtpHost: setting.smtpHost,
      smtpPort: setting.smtpPort || 587,
      username: setting.username,
      password: '',
      clearPassword: false,
      fromName: setting.fromName || 'Bigo 学习提醒',
      fromAddress: setting.fromAddress,
      useTls: setting.useTls,
      backupEnabled: setting.backupEnabled ?? false,
      backupRecipient: setting.backupRecipient || ''
    })
    if (!testRecipient.value) testRecipient.value = setting.fromAddress
  }

  async function loadSettings(): Promise<void> {
    loading.value = true
    try {
      assignSetting(await fetchEmailSetting())
    } finally {
      loading.value = false
    }
  }

  async function saveSettings(): Promise<void> {
    if (!(await formRef.value?.validate())) return
    saving.value = true
    try {
      assignSetting(await fetchSaveEmailSetting({ ...form }))
      ElMessage.success('邮件设置已保存并生效')
    } finally {
      saving.value = false
    }
  }

  async function sendTest(): Promise<void> {
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(testRecipient.value)) {
      return void ElMessage.warning('请输入有效的测试收件邮箱')
    }
    testing.value = true
    try {
      await fetchTestEmailSetting(testRecipient.value)
      ElMessage.success('测试邮件已发送，请检查收件箱')
    } finally {
      testing.value = false
    }
  }

  async function loadBackups(): Promise<void> {
    backupLoading.value = true
    try {
      backupRuns.value = await fetchDataBackups()
    } finally {
      backupLoading.value = false
    }
  }

  async function startBackup(): Promise<void> {
    backupStarting.value = true
    try {
      await fetchDatabaseBackupNow()
      ElMessage.success('备份任务已启动，完成后将通过邮件附件发送')
      window.setTimeout(() => void loadBackups(), 1000)
    } finally {
      backupStarting.value = false
    }
  }

  async function downloadBackup(item: Api.Bigo.DataBackupRun): Promise<void> {
    downloadingBackupId.value = item.id
    try {
      const blob = await fetchDownloadDataBackup(item.id)
      FileSaver.saveAs(blob, item.filename || `bigo-database-${item.id}.sql.gz`)
    } catch (error) {
      ElMessage.error(error instanceof Error ? error.message : '下载备份失败')
    } finally {
      downloadingBackupId.value = undefined
    }
  }

  function formatFileSize(size: number): string {
    if (size < 1024) return `${size} B`
    if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`
    return `${(size / 1024 / 1024).toFixed(2)} MB`
  }

  function backupStatusLabel(status: Api.Bigo.DataBackupRun['status']): string {
    return { running: '执行中', success: '成功', warning: '已备份，附件发送失败', failed: '失败' }[
      status
    ]
  }

  function backupStatusType(
    status: Api.Bigo.DataBackupRun['status']
  ): 'success' | 'warning' | 'danger' | 'info' {
    return { running: 'info', success: 'success', warning: 'warning', failed: 'danger' }[status] as
      | 'success'
      | 'warning'
      | 'danger'
      | 'info'
  }

  function applyPreset(host: string, port: number): void {
    form.smtpHost = host
    form.smtpPort = port
    form.useTls = true
  }

  onMounted(() => {
    void loadSettings()
    void loadBackups()
  })
</script>

<style lang="scss" scoped>
  .email-settings-page {
    min-height: 100%;
    padding: 24px;
    background: #f5f7fa;
  }
  .page-heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    max-width: 1180px;
    margin: 0 auto 20px;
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
      color: #64748b;
      letter-spacing: 0.12em;
    }
  }
  .settings-layout {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 300px;
    gap: 16px;
    max-width: 1180px;
    margin: 0 auto;
  }
  .settings-card,
  .info-card,
  .test-card,
  .provider-card {
    padding: 24px;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 14px;
  }
  .card-heading {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    padding-bottom: 20px;
    margin-bottom: 22px;
    border-bottom: 1px solid #eef2f7;
    h2 {
      margin: 0;
      font-size: 20px;
      color: #0f172a;
    }
    p {
      margin: 6px 0 0;
      font-size: 13px;
      color: #64748b;
    }
  }
  .form-grid {
    display: grid;
    grid-template-columns: minmax(0, 1.5fr) minmax(150px, 0.5fr);
    gap: 0 18px;
  }
  .password-tools {
    display: flex;
    gap: 12px;
    align-items: center;
    justify-content: space-between;
    width: 100%;
    margin-top: 6px;
    font-size: 12px;
    color: #64748b;
  }
  .tls-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 15px;
    background: #f8fafc;
    border-radius: 10px;
    strong,
    span {
      display: block;
    }
    span {
      margin-top: 4px;
      font-size: 12px;
      color: #64748b;
    }
  }
  .backup-settings {
    padding: 18px;
    margin-top: 14px;
    background: #f8fafc;
    border: 1px solid #eef2f7;
    border-radius: 10px;
    :deep(.el-form-item) {
      margin: 16px 0 0;
    }
  }
  .backup-heading {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    strong,
    span {
      display: block;
    }
    span {
      margin-top: 4px;
      font-size: 12px;
      color: #64748b;
    }
  }
  .backup-note {
    margin: 8px 0 0;
    font-size: 12px;
    line-height: 1.6;
    color: #64748b;
  }
  .form-actions {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-top: 22px;
    margin-top: 22px;
    border-top: 1px solid #eef2f7;
    > span {
      font-size: 12px;
      color: #94a3b8;
    }
  }
  .side-stack {
    display: flex;
    gap: 16px;
    flex-direction: column;
  }
  .side-stack h3 {
    margin: 0;
    color: #1e293b;
  }
  .side-stack p {
    margin: 7px 0 0;
    font-size: 13px;
    line-height: 1.65;
    color: #64748b;
  }
  .info-icon {
    display: grid;
    width: 38px;
    height: 38px;
    margin-bottom: 16px;
    font-size: 18px;
    color: #2563eb;
    background: #eff6ff;
    border-radius: 9px;
    place-items: center;
  }
  .test-card {
    display: flex;
    gap: 13px;
    flex-direction: column;
  }
  .test-button {
    width: 100%;
  }
  .provider-card {
    display: flex;
    gap: 8px;
    flex-direction: column;
    button {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: 10px 0;
      color: #334155;
      cursor: pointer;
      background: transparent;
      border: 0;
      border-bottom: 1px solid #f1f5f9;
      small {
        color: #94a3b8;
      }
    }
  }
  .backup-history-card {
    max-width: 1180px;
    padding: 24px;
    margin: 16px auto 0;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 14px;
  }
  .backup-history-heading {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    padding-bottom: 18px;
    border-bottom: 1px solid #eef2f7;
    h2 {
      margin: 0;
      font-size: 20px;
      color: #0f172a;
    }
    p {
      margin: 6px 0 0;
      font-size: 13px;
      color: #64748b;
    }
  }
  .backup-history-actions {
    display: flex;
    gap: 10px;
  }
  .backup-history-content {
    min-height: 90px;
  }
  .backup-list {
    display: flex;
    flex-direction: column;
  }
  .backup-item {
    padding: 16px 0;
    border-bottom: 1px solid #eef2f7;
    &:last-child {
      padding-bottom: 0;
      border-bottom: 0;
    }
  }
  .backup-summary,
  .backup-meta {
    display: flex;
    gap: 12px;
    align-items: center;
    justify-content: space-between;
  }
  .backup-summary strong,
  .backup-summary span {
    display: block;
  }
  .backup-summary span,
  .backup-meta {
    margin-top: 5px;
    font-size: 12px;
    color: #64748b;
  }
  .backup-meta {
    justify-content: flex-start;
    flex-wrap: wrap;
  }
  .backup-meta .el-button {
    margin-left: auto;
  }
  .backup-error {
    color: #b45309;
  }
  @media (max-width: 960px) {
    .settings-layout {
      grid-template-columns: 1fr;
    }
    .side-stack {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
    .provider-card {
      grid-column: 1 / -1;
    }
  }
  @media (max-width: 640px) {
    .email-settings-page {
      padding: 16px;
    }
    .page-heading,
    .card-heading,
    .form-actions,
    .tls-row,
    .backup-heading,
    .backup-history-heading,
    .backup-summary {
      gap: 14px;
      align-items: stretch;
      flex-direction: column;
    }
    .settings-card,
    .info-card,
    .test-card,
    .provider-card,
    .backup-history-card {
      padding: 17px;
    }
    .form-grid,
    .side-stack {
      grid-template-columns: 1fr;
    }
    .provider-card {
      grid-column: auto;
    }
    .password-tools {
      align-items: flex-start;
      flex-direction: column;
    }
    .form-actions .el-button,
    .backup-history-actions .el-button {
      width: 100%;
    }
    .backup-history-actions {
      flex-direction: column;
    }
    .backup-meta .el-button {
      width: 100%;
      margin-left: 0;
    }
  }
</style>
