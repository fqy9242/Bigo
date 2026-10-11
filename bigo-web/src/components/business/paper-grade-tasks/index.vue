<template>
  <section v-if="tasks.length || loadError" class="grade-task-panel">
    <header>
      <div>
        <h3>后台阅卷</h3>
        <p>答卷已保存，可切换页面或应用；回来后查看结果。</p>
      </div>
      <ElButton text :loading="loading" @click="loadTasks">刷新进度</ElButton>
    </header>
    <ElAlert v-if="loadError" :title="loadError" type="warning" :closable="false" />
    <article v-for="task in tasks" :key="task.id" class="grade-task">
      <div class="task-main">
        <div class="task-title">
          <ElTag :type="statusType(task.status)" effect="plain">{{
            statusLabel(task.status)
          }}</ElTag>
          <strong>{{ task.paperTitle }}</strong>
        </div>
        <p>{{ task.createdAt }} · {{ task.imageCount }} 页答卷 · 任务 #{{ task.id }}</p>
        <p v-if="task.status === 'failed'" class="task-error">{{
          task.errorMessage || '阅卷未完成，原答卷已保留。'
        }}</p>
        <p v-else-if="isActivePaperGradeTask(task)" class="task-hint">{{
          task.status === 'queued'
            ? '已进入队列，无需重复提交。'
            : '服务器正在识别和评分，无需保持页面打开。'
        }}</p>
      </div>
      <div class="task-actions">
        <ElButton
          v-if="task.imageCount"
          text
          :loading="previewingId === task.id"
          @click="previewTask(task)"
          >查看答卷</ElButton
        >
        <ElButton
          v-if="task.status === 'succeeded' && task.gradeId"
          type="primary"
          plain
          @click="openResult(task)"
          >查看结果</ElButton
        >
        <ElButton
          v-if="task.status === 'failed'"
          type="primary"
          plain
          :loading="retryingId === task.id"
          @click="retryTask(task)"
          >原答卷重试</ElButton
        >
      </div>
    </article>
    <ElPagination
      v-if="total > pageSize"
      v-model:current-page="page"
      layout="prev, pager, next"
      :total="total"
      :page-size="pageSize"
      @current-change="loadTasks"
    />
    <ElDialog
      v-model="previewVisible"
      title="已保存的答卷"
      width="min(900px, 94vw)"
      append-to-body
      @closed="clearPreview"
    >
      <div class="task-image-list">
        <figure v-for="(url, index) in previewUrls" :key="url">
          <ElImage
            :src="url"
            :preview-src-list="previewUrls"
            :initial-index="index"
            fit="contain"
            preview-teleported
            :draggable="false"
          />
          <figcaption>第 {{ index + 1 }} 页</figcaption>
        </figure>
      </div>
    </ElDialog>
  </section>
</template>

<script setup lang="ts">
  import {
    fetchPaperGradeTasks,
    fetchPaperGradeTask,
    fetchPaperGradeTaskImage,
    fetchRetryPaperGradeTask
  } from '@/api/bigo'
  import { isActivePaperGradeTask } from '@/utils/bigo/paper-grade-task'

  const props = defineProps<{ paperId?: number; refreshKey?: number }>()
  const emit = defineEmits<{
    completed: [task: Api.Bigo.PaperGradeTask, userInitiated?: boolean]
    'active-change': [active: boolean]
  }>()
  const router = useRouter()
  const tasks = ref<Api.Bigo.PaperGradeTask[]>([])
  const loading = ref(false)
  const loadError = ref('')
  const total = ref(0)
  const page = ref(1)
  const pageSize = 8
  const retryingId = ref<number>()
  const previewingId = ref<number>()
  const previewVisible = ref(false)
  const previewUrls = ref<string[]>([])
  const notifiedGrades = new Set<number>()
  const previousStatuses = new Map<number, Api.Bigo.PaperGradeTask['status']>()
  let timer: ReturnType<typeof setTimeout> | undefined
  let revision = 0
  let previewRevision = 0
  let enabled = true

  function statusLabel(status: Api.Bigo.PaperGradeTask['status']): string {
    return { queued: '排队中', running: '阅卷中', succeeded: '已完成', failed: '未完成' }[status]
  }
  function statusType(
    status: Api.Bigo.PaperGradeTask['status']
  ): 'warning' | 'primary' | 'success' | 'danger' {
    return (
      { queued: 'warning', running: 'primary', succeeded: 'success', failed: 'danger' } as const
    )[status]
  }
  function stopPolling(): void {
    if (timer) clearTimeout(timer)
    timer = undefined
  }
  async function loadTasks(): Promise<void> {
    if (!enabled) return
    stopPolling()
    const current = ++revision
    loading.value = true
    try {
      const result = await fetchPaperGradeTasks({
        paperId: props.paperId,
        page: page.value,
        pageSize
      })
      if (current !== revision || !enabled) return
      tasks.value = result.list
      total.value = result.total
      loadError.value = ''
      const active = result.activeCount > 0 || result.list.some(isActivePaperGradeTask)
      emit('active-change', active)
      result.list.forEach((task, index) => {
        const previous = previousStatuses.get(task.id)
        if (
          task.status === 'succeeded' &&
          task.gradeId &&
          !notifiedGrades.has(task.gradeId) &&
          ((props.paperId && index === 0) || previous === 'queued' || previous === 'running')
        ) {
          notifiedGrades.add(task.gradeId)
          emit('completed', task)
        }
        previousStatuses.set(task.id, task.status)
      })
      if (active && document.visibilityState === 'visible') timer = setTimeout(loadTasks, 4000)
    } catch {
      if (current !== revision || !enabled) return
      loadError.value = '暂时无法刷新阅卷进度，后台任务不会因此取消。请稍后刷新。'
      if (document.visibilityState === 'visible') timer = setTimeout(loadTasks, 10000)
    } finally {
      if (current === revision) loading.value = false
    }
  }
  function openResult(task: Api.Bigo.PaperGradeTask): void {
    if (props.paperId === task.paperId) emit('completed', task, true)
    else
      void router.push({
        name: 'UserPaperDetail',
        params: { paperId: task.paperId },
        query: { gradeId: String(task.gradeId) }
      })
  }
  async function retryTask(task: Api.Bigo.PaperGradeTask): Promise<void> {
    if (retryingId.value) return
    try {
      await ElMessageBox.confirm(
        '将使用已保存的答卷重新请求当前外部 AI 服务，可能产生新的调用费用。',
        '重试阅卷',
        { confirmButtonText: '开始重试', cancelButtonText: '取消' }
      )
    } catch {
      return
    }
    retryingId.value = task.id
    try {
      await fetchRetryPaperGradeTask(task.id)
      page.value = 1
      await loadTasks()
      ElMessage.success('已重新排队，答卷无需再次上传')
    } catch (error) {
      ElMessage.error(error instanceof Error ? error.message : '重试提交失败')
    } finally {
      retryingId.value = undefined
    }
  }
  function clearPreview(): void {
    previewRevision++
    previewUrls.value.forEach((url) => URL.revokeObjectURL(url))
    previewUrls.value = []
  }
  async function previewTask(task: Api.Bigo.PaperGradeTask): Promise<void> {
    clearPreview()
    const current = previewRevision
    previewingId.value = task.id
    const urls: string[] = []
    try {
      const detail = await fetchPaperGradeTask(task.id)
      for (const image of detail.images || []) {
        const blob = await fetchPaperGradeTaskImage(task.id, image.id)
        urls.push(URL.createObjectURL(blob))
        if (current !== previewRevision) {
          urls.forEach((url) => URL.revokeObjectURL(url))
          return
        }
      }
      previewUrls.value = urls
      previewVisible.value = true
    } catch (error) {
      urls.forEach((url) => URL.revokeObjectURL(url))
      ElMessage.error(error instanceof Error ? error.message : '读取答卷失败')
    } finally {
      if (current === previewRevision) previewingId.value = undefined
    }
  }
  function onForeground(): void {
    if (enabled && document.visibilityState === 'visible') void loadTasks()
    else stopPolling()
  }
  watch(
    () => [props.paperId, props.refreshKey],
    () => {
      page.value = 1
      void loadTasks()
    }
  )
  onMounted(() => {
    document.addEventListener('visibilitychange', onForeground)
    window.addEventListener('focus', onForeground)
    void loadTasks()
  })
  onActivated(() => {
    if (enabled) return
    enabled = true
    void loadTasks()
  })
  onDeactivated(() => {
    enabled = false
    revision++
    stopPolling()
  })
  onBeforeUnmount(() => {
    enabled = false
    revision++
    stopPolling()
    clearPreview()
    document.removeEventListener('visibilitychange', onForeground)
    window.removeEventListener('focus', onForeground)
  })
</script>

<style scoped lang="scss">
  .grade-task-panel {
    padding: 18px;
    border: 1px solid #e5e7eb;
    border-radius: 12px;
    background: var(--el-bg-color);
  }
  header,
  .grade-task,
  .task-title,
  .task-actions {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  header,
  .grade-task {
    justify-content: space-between;
  }
  header {
    margin-bottom: 12px;
  }
  h3 {
    margin: 0;
    font-size: 15px;
  }
  p {
    margin: 6px 0 0;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 1.6;
  }
  .grade-task {
    padding: 14px 0;
    border-top: 1px solid var(--el-border-color-lighter);
  }
  .task-main {
    min-width: 0;
  }
  .task-title {
    flex-wrap: wrap;
  }
  .task-title strong {
    font-size: 14px;
    overflow-wrap: anywhere;
  }
  .task-actions {
    flex-shrink: 0;
    flex-wrap: wrap;
  }
  .task-error {
    color: var(--el-color-danger);
  }
  .task-hint {
    color: var(--el-text-color-regular);
  }
  .task-image-list {
    display: grid;
    gap: 16px;
  }
  figure {
    margin: 0;
    text-align: center;
  }
  figure .el-image {
    width: 100%;
    max-height: 600px;
  }
  figcaption {
    padding: 6px;
    color: var(--el-text-color-secondary);
  }
  @media (max-width: 640px) {
    .grade-task {
      align-items: flex-start;
      flex-direction: column;
    }
    .task-actions {
      gap: 8px;
    }
    .grade-task-panel {
      padding: 14px;
    }
  }
</style>
