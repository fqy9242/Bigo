<template>
  <div class="settings-page">
    <header class="page-heading">
      <div>
        <span>LEARNING DRIVE</span>
        <h1>云盘设置</h1>
        <p>统一设置学习资料的上传大小和普通用户容量。</p>
      </div>
      <ElTag effect="plain">{{ setting.source === 'database' ? '后台配置' : '系统默认值' }}</ElTag>
    </header>

    <main v-loading="loading" class="settings-card">
      <div class="limit-grid">
        <section class="limit-item">
          <span class="limit-icon"
            ><ElIcon><UploadFilled /></ElIcon
          ></span>
          <div><h2>单文件上传上限</h2><p>对所有用户生效，包括 admin。</p></div>
          <ElInputNumber v-model="form.maxFileSizeMb" :min="1" :max="2048" :step="50" />
          <strong>{{ formatMB(form.maxFileSizeMb) }}</strong>
        </section>
        <section class="limit-item">
          <span class="limit-icon"
            ><ElIcon><FolderOpened /></ElIcon
          ></span>
          <div><h2>普通用户总容量</h2><p>admin 账号仍保持无限容量。</p></div>
          <ElInputNumber v-model="form.userQuotaMb" :min="1" :max="1048576" :step="1024" />
          <strong>{{ formatMB(form.userQuotaMb) }}</strong>
        </section>
      </div>
      <ElAlert
        title="保存后立即影响新上传请求，不会删除或改变已经上传的文件。"
        type="info"
        :closable="false"
        show-icon
      />
      <footer class="form-footer">
        <span>大小输入单位为 MB</span>
        <ElButton type="primary" :loading="saving" @click="saveSetting">保存并应用</ElButton>
      </footer>
    </main>
  </div>
</template>

<script setup lang="ts">
  import { fetchDriveSetting, fetchSaveDriveSetting } from '@/api/bigo'
  import { FolderOpened, UploadFilled } from '@element-plus/icons-vue'

  defineOptions({ name: 'BigoAdminDriveSettings' })

  const loading = ref(false)
  const saving = ref(false)
  const setting = reactive<Api.Bigo.DriveSetting>({
    maxFileSizeMb: 500,
    userQuotaMb: 1024,
    source: 'default'
  })
  const form = reactive<Api.Bigo.SaveDriveSettingPayload>({
    maxFileSizeMb: 500,
    userQuotaMb: 1024
  })

  function formatMB(value: number): string {
    return value >= 1024 ? `${Number((value / 1024).toFixed(2))} GB` : `${value} MB`
  }

  function assignSetting(value: Api.Bigo.DriveSetting): void {
    Object.assign(setting, value)
    Object.assign(form, {
      maxFileSizeMb: value.maxFileSizeMb,
      userQuotaMb: value.userQuotaMb
    })
  }

  async function loadSetting(): Promise<void> {
    loading.value = true
    try {
      assignSetting(await fetchDriveSetting())
    } finally {
      loading.value = false
    }
  }

  async function saveSetting(): Promise<void> {
    saving.value = true
    try {
      assignSetting(await fetchSaveDriveSetting({ ...form }))
      ElMessage.success('云盘限制已保存并立即生效')
    } finally {
      saving.value = false
    }
  }

  onMounted(() => void loadSetting())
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
    max-width: 980px;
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
    max-width: 980px;
    padding: 24px;
    margin: 0 auto;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 14px;
  }
  .limit-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 16px;
    margin-bottom: 18px;
  }
  .limit-item {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: 14px;
    padding: 20px;
    background: #f8fafc;
    border: 1px solid #e5e7eb;
    border-radius: 12px;
    .el-input-number {
      grid-column: 1 / -1;
      width: 100%;
    }
    > strong {
      grid-column: 1 / -1;
      font-size: 13px;
      color: #2563eb;
    }
    h2 {
      margin: 0;
      font-size: 17px;
      color: #0f172a;
    }
    p {
      margin: 5px 0 0;
      font-size: 13px;
      color: #64748b;
    }
  }
  .limit-icon {
    display: grid;
    width: 40px;
    height: 40px;
    font-size: 18px;
    color: #2563eb;
    background: #dbeafe;
    border-radius: 10px;
    place-items: center;
  }
  .form-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-top: 20px;
    margin-top: 20px;
    border-top: 1px solid #e5e7eb;
    span {
      font-size: 12px;
      color: #64748b;
    }
  }
  @media (max-width: 640px) {
    .settings-page {
      padding: 16px;
    }
    .page-heading,
    .form-footer {
      gap: 12px;
      align-items: stretch;
      flex-direction: column;
    }
    .settings-card {
      padding: 17px;
    }
    .limit-grid {
      grid-template-columns: 1fr;
    }
    .form-footer .el-button {
      width: 100%;
    }
  }
</style>
