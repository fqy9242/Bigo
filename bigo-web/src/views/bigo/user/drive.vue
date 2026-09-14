<template>
  <div class="drive-page">
    <header class="page-header">
      <div>
        <span>LEARNING DRIVE</span>
        <h1>学习云盘</h1>
        <p>集中保存课件、笔记和复习资料，随时上传或下载。</p>
      </div>
      <ElButton type="primary" @click="openFilePicker">
        <ElIcon><Upload /></ElIcon>上传资料
      </ElButton>
    </header>

    <section v-loading="loading" class="storage-card">
      <div class="storage-summary">
        <span class="storage-icon"
          ><ElIcon><FolderOpened /></ElIcon
        ></span>
        <div>
          <div class="summary-title">
            <strong>存储空间</strong>
            <ElTag v-if="drive.unlimited" type="success" effect="plain">admin 无限容量</ElTag>
          </div>
          <p>
            已使用 {{ formatSize(drive.usedBytes) }}
            <template v-if="!drive.unlimited"> / {{ formatSize(drive.quotaBytes) }}</template>
            · {{ drive.files.length }} 个文件
          </p>
        </div>
        <strong v-if="!drive.unlimited" class="usage-number">{{ usagePercent }}%</strong>
      </div>
      <ElProgress
        v-if="!drive.unlimited"
        :percentage="usagePercent"
        :stroke-width="8"
        :show-text="false"
        :color="usagePercent >= 90 ? '#dc2626' : '#2563eb'"
      />
      <div v-else class="unlimited-line"><span></span></div>
    </section>

    <section class="upload-card">
      <ElUpload
        ref="uploadRef"
        v-model:file-list="fileList"
        class="drive-upload"
        drag
        action="#"
        multiple
        :auto-upload="false"
        :limit="10"
        :on-exceed="handleExceed"
        :on-change="validateSelectedFile"
      >
        <ElIcon class="upload-icon"><UploadFilled /></ElIcon>
        <div class="upload-copy">
          <strong>拖入学习资料，或点击选择文件</strong>
          <span>单个文件最大 {{ maxDriveFileSizeLabel }}，每次最多选择 10 个</span>
        </div>
      </ElUpload>
      <div v-if="fileList.length" class="upload-actions">
        <span>已选择 {{ fileList.length }} 个文件</span>
        <div>
          <ElButton :disabled="uploading" @click="clearFiles">清空</ElButton>
          <ElButton type="primary" :loading="uploading" @click="uploadFiles">开始上传</ElButton>
        </div>
      </div>
    </section>

    <section class="file-card">
      <div class="section-heading">
        <div>
          <h2>我的资料</h2>
          <p>文件仅当前账号可查看和下载。</p>
        </div>
        <ElButton :loading="loading" circle @click="loadDrive">
          <ElIcon><Refresh /></ElIcon>
        </ElButton>
      </div>
      <ElTable v-loading="loading" :data="drive.files" class="file-table">
        <ElTableColumn label="文件" min-width="320">
          <template #default="{ row }">
            <div class="file-name">
              <span
                ><ElIcon><Document /></ElIcon
              ></span>
              <div>
                <strong>{{ row.originalName }}</strong>
                <small>{{ fileTypeLabel(row) }}</small>
              </div>
            </div>
          </template>
        </ElTableColumn>
        <ElTableColumn label="大小" width="130">
          <template #default="{ row }">{{ formatSize(row.sizeBytes) }}</template>
        </ElTableColumn>
        <ElTableColumn prop="createdAt" label="上传时间" width="180" />
        <ElTableColumn label="操作" width="150" align="right">
          <template #default="{ row }">
            <ElButton
              link
              type="primary"
              :loading="downloadingId === row.id"
              @click="downloadFile(row)"
            >
              <ElIcon><Download /></ElIcon>下载
            </ElButton>
            <ElButton link type="danger" @click="deleteFile(row)">
              <ElIcon><Delete /></ElIcon>删除
            </ElButton>
          </template>
        </ElTableColumn>
        <template #empty>
          <ElEmpty description="还没有学习资料，上传一份开始整理吧" />
        </template>
      </ElTable>
    </section>
  </div>
</template>

<script setup lang="ts">
  import {
    fetchDeleteLearningDriveFile,
    fetchDownloadLearningDriveFile,
    fetchLearningDrive,
    fetchUploadLearningDriveFile
  } from '@/api/bigo'
  import {
    Delete,
    Document,
    Download,
    FolderOpened,
    Refresh,
    Upload,
    UploadFilled
  } from '@element-plus/icons-vue'
  import type { UploadFile, UploadInstance, UploadUserFile } from 'element-plus'

  defineOptions({ name: 'BigoUserDrive' })

  const uploadRef = ref<UploadInstance>()
  const fileList = ref<UploadUserFile[]>([])
  const loading = ref(false)
  const uploading = ref(false)
  const downloadingId = ref<number>()
  const drive = reactive<Api.Bigo.LearningDrive>({
    files: [],
    usedBytes: 0,
    quotaBytes: 1 << 30,
    maxFileBytes: 500 * 1024 * 1024,
    unlimited: false
  })
  const maxDriveFileBytes = computed(() => drive.maxFileBytes || 500 * 1024 * 1024)
  const maxDriveFileSizeLabel = computed(() => formatSize(maxDriveFileBytes.value))
  const usagePercent = computed(() =>
    Math.min(100, Math.round((drive.usedBytes / Math.max(1, drive.quotaBytes)) * 100))
  )

  async function loadDrive(): Promise<void> {
    loading.value = true
    try {
      Object.assign(drive, await fetchLearningDrive())
    } finally {
      loading.value = false
    }
  }

  function openFilePicker(): void {
    const input = uploadRef.value?.$el?.querySelector(
      'input[type="file"]'
    ) as HTMLInputElement | null
    input?.click()
  }

  function handleExceed(): void {
    ElMessage.warning('每次最多选择 10 个文件')
  }

  function validateSelectedFile(file: UploadFile): void {
    if ((file.size || 0) <= maxDriveFileBytes.value) return
    fileList.value = fileList.value.filter((item) => item.uid !== file.uid)
    ElMessage.warning(`${file.name} 超过 ${maxDriveFileSizeLabel.value}，已从队列移除`)
  }

  function clearFiles(): void {
    uploadRef.value?.clearFiles()
    fileList.value = []
  }

  async function uploadFiles(): Promise<void> {
    const files = fileList.value.map((file) => file.raw).filter(Boolean) as File[]
    if (!files.length) return void ElMessage.warning('请先选择文件')
    uploading.value = true
    let succeeded = 0
    try {
      for (const file of files) {
        await fetchUploadLearningDriveFile(file)
        succeeded += 1
      }
      clearFiles()
      await loadDrive()
      ElMessage.success(`已上传 ${succeeded} 个文件`)
    } catch {
      if (succeeded) await loadDrive()
    } finally {
      uploading.value = false
    }
  }

  async function downloadFile(file: Api.Bigo.LearningDriveFile): Promise<void> {
    downloadingId.value = file.id
    try {
      const blob = await fetchDownloadLearningDriveFile(file.id)
      const objectURL = URL.createObjectURL(blob)
      const anchor = document.createElement('a')
      anchor.href = objectURL
      anchor.download = file.originalName
      document.body.appendChild(anchor)
      anchor.click()
      anchor.remove()
      URL.revokeObjectURL(objectURL)
    } catch (error) {
      ElMessage.error(error instanceof Error ? error.message : '下载文件失败')
    } finally {
      downloadingId.value = undefined
    }
  }

  async function deleteFile(file: Api.Bigo.LearningDriveFile): Promise<void> {
    await ElMessageBox.confirm(`删除“${file.originalName}”？删除后无法恢复。`, '删除文件', {
      type: 'warning'
    })
    await fetchDeleteLearningDriveFile(file.id)
    await loadDrive()
    ElMessage.success('文件已删除')
  }

  function formatSize(bytes: number): string {
    if (bytes < 1024) return `${bytes} B`
    const units = ['KB', 'MB', 'GB', 'TB']
    let value = bytes / 1024
    let index = 0
    while (value >= 1024 && index < units.length - 1) {
      value /= 1024
      index += 1
    }
    return `${value >= 10 ? value.toFixed(1) : value.toFixed(2)} ${units[index]}`
  }

  function fileTypeLabel(file: Api.Bigo.LearningDriveFile): string {
    const extension = file.originalName.split('.').pop()
    return extension && extension !== file.originalName
      ? extension.toUpperCase()
      : file.contentType || '文件'
  }

  onMounted(() => void loadDrive())
</script>

<style lang="scss" scoped>
  .drive-page {
    min-height: 100%;
    padding: 24px;
    background: #f5f7fa;
  }
  .page-header {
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
  .storage-card,
  .upload-card,
  .file-card {
    max-width: 1180px;
    padding: 22px;
    margin: 0 auto 16px;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 14px;
  }
  .storage-summary {
    display: flex;
    gap: 14px;
    align-items: center;
    margin-bottom: 15px;
    > div {
      flex: 1;
    }
    p {
      margin: 6px 0 0;
      color: #64748b;
    }
  }
  .storage-icon {
    display: grid;
    width: 44px;
    height: 44px;
    font-size: 21px;
    color: #2563eb;
    background: #eff6ff;
    border-radius: 10px;
    place-items: center;
  }
  .summary-title {
    display: flex;
    gap: 10px;
    align-items: center;
    color: #0f172a;
  }
  .usage-number {
    color: #334155;
  }
  .unlimited-line {
    height: 8px;
    overflow: hidden;
    background: #e2e8f0;
    border-radius: 999px;
    span {
      display: block;
      width: 100%;
      height: 100%;
      background: #22c55e;
      opacity: 0.72;
    }
  }
  .drive-upload :deep(.el-upload-dragger) {
    display: flex;
    gap: 15px;
    align-items: center;
    justify-content: center;
    padding: 26px;
    background: #fafbfc;
    border-color: #cbd5e1;
  }
  .upload-icon {
    margin: 0;
    font-size: 30px;
    color: #2563eb;
  }
  .upload-copy {
    display: flex;
    text-align: left;
    flex-direction: column;
    strong {
      color: #1e293b;
    }
    span {
      margin-top: 5px;
      font-size: 12px;
      color: #94a3b8;
    }
  }
  .upload-actions {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-top: 14px;
    color: #64748b;
  }
  .section-heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-bottom: 16px;
    h2 {
      margin: 0;
      font-size: 20px;
      color: #0f172a;
    }
    p {
      margin: 5px 0 0;
      font-size: 13px;
      color: #64748b;
    }
  }
  .file-table {
    width: 100%;
  }
  .file-name {
    display: flex;
    gap: 11px;
    align-items: center;
    > span {
      display: grid;
      width: 36px;
      height: 36px;
      font-size: 18px;
      color: #475569;
      background: #f1f5f9;
      border-radius: 8px;
      place-items: center;
    }
    > div {
      display: flex;
      min-width: 0;
      flex-direction: column;
      strong {
        overflow: hidden;
        color: #1e293b;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
      small {
        margin-top: 3px;
        color: #94a3b8;
      }
    }
  }
  @media (max-width: 700px) {
    .drive-page {
      padding: 16px;
    }
    .page-header {
      gap: 15px;
      align-items: stretch;
      flex-direction: column;
    }
    .storage-card,
    .upload-card,
    .file-card {
      padding: 16px;
    }
    .upload-actions {
      gap: 10px;
      align-items: stretch;
      flex-direction: column;
    }
    .file-card {
      overflow-x: auto;
    }
  }
</style>
