<template>
  <div class="paper-center-page">
    <section class="page-heading">
      <div>
        <span class="eyebrow">PAPERS</span>
        <h1>考试中心</h1>
        <p>统一管理题库试卷和错题复习卷，提交答卷并查看阅卷结果。</p>
      </div>
      <div class="heading-actions">
        <ElButton
          type="danger"
          plain
          :loading="deletingAll"
          :disabled="loading || !allCount"
          @click="deleteAllPapers"
        >
          <ElIcon><Delete /></ElIcon>全部删除
        </ElButton>
        <ElButton @click="historyVisible = true">
          <ElIcon><Clock /></ElIcon>
          阅卷记录
        </ElButton>
        <ElButton :loading="loading" @click="loadPapers">
          <ElIcon><Refresh /></ElIcon>
          刷新
        </ElButton>
      </div>
    </section>

    <section class="stats-grid" aria-label="试卷统计">
      <button type="button" :class="{ active: status === 'all' }" @click="setStatus('all')">
        <span>全部试卷</span>
        <strong>{{ allCount }}</strong>
      </button>
      <button type="button" :class="{ active: status === 'pending' }" @click="setStatus('pending')">
        <span>待提交</span>
        <strong>{{ pendingCount }}</strong>
      </button>
      <button type="button" :class="{ active: status === 'graded' }" @click="setStatus('graded')">
        <span>已阅卷</span>
        <strong>{{ gradedCount }}</strong>
      </button>
    </section>

    <PaperGradeTasks @completed="loadPapers" />

    <section class="paper-panel">
      <div class="toolbar">
        <ElInput
          v-model="keywordInput"
          clearable
          class="search-input"
          placeholder="搜索试卷名称或编号"
          @keyup.enter="applySearch"
          @clear="applySearch"
        >
          <template #prefix
            ><ElIcon><Search /></ElIcon
          ></template>
        </ElInput>
        <ElSelect v-model="sourceType" class="source-select" @change="resetAndLoad">
          <ElOption label="全部来源" value="all" />
          <ElOption label="题库试卷" value="bank" />
          <ElOption label="错题复习卷" value="wrong_book" />
        </ElSelect>
        <ElButton type="primary" @click="applySearch">查询</ElButton>
      </div>

      <div v-loading="loading" class="paper-list">
        <article v-for="paper in papers" :key="paper.id" class="paper-card">
          <div class="paper-icon">
            <ElIcon><Document /></ElIcon>
          </div>
          <div class="paper-main">
            <div class="paper-title-row">
              <h2>{{ paper.title }}</h2>
              <ElTag :type="paper.latestGrade ? 'success' : 'info'" effect="plain">
                {{ paper.latestGrade ? '已阅卷' : '待提交' }}
              </ElTag>
              <ElTag effect="plain">{{ sourceLabel(paper.sourceType) }}</ElTag>
            </div>
            <div class="paper-meta">
              <span>{{ paper.paperCode }}</span>
              <span>{{ paper.questionCount }} 题</span>
              <span>{{ scoreModeLabel(paper) }}</span>
              <span>{{ paper.createdAt }}</span>
              <span v-if="paper.gradeCount">已提交 {{ paper.gradeCount }} 次</span>
            </div>
            <div v-if="paper.latestGrade" class="latest-score">
              <strong>{{ formatScore(paper.latestGrade.earnedScore) }}</strong>
              <span>/ {{ formatScore(paper.latestGrade.totalScore) }} 分</span>
              <small>得分率 {{ formatScore(paper.latestGrade.percentage) }}%</small>
              <small>{{ paper.latestGrade.gradedAt }}</small>
            </div>
          </div>
          <div class="paper-actions">
            <ElButton type="primary" @click="openPaper(paper)">
              <ElIcon><View /></ElIcon>
              {{ paper.latestGrade ? '查看详情' : '提交阅卷' }}
            </ElButton>
            <ElButton :loading="downloadingId === paper.id" @click="downloadPaper(paper)">
              <ElIcon><Download /></ElIcon>
              下载
            </ElButton>
            <ElButton type="danger" plain @click="deletePaper(paper)">
              <ElIcon><Delete /></ElIcon>
              删除
            </ElButton>
          </div>
        </article>

        <ElEmpty
          v-if="!loading && papers.length === 0"
          :image-size="88"
          description="没有符合条件的试卷"
        >
          <p class="empty-hint">从题库或错题本导出 PDF 后，试卷会自动出现在这里。</p>
        </ElEmpty>
      </div>

      <div v-if="total > pageSize" class="pagination-row">
        <ElPagination
          v-model:current-page="page"
          background
          layout="prev, pager, next"
          :page-size="pageSize"
          :total="total"
          @current-change="loadPapers"
        />
      </div>
    </section>

    <PaperGradeHistory v-model="historyVisible" @deleted="loadPapers" @regraded="loadPapers" />
  </div>
</template>

<script setup lang="ts">
  import { Clock, Delete, Document, Download, Refresh, Search, View } from '@element-plus/icons-vue'
  import { fetchDeleteAllPapers, fetchDeletePaper, fetchPaperPdf, fetchPapers } from '@/api/bigo'
  import PaperGradeHistory from '@/components/business/paper-grade-history/index.vue'
  import PaperGradeTasks from '@/components/business/paper-grade-tasks/index.vue'
  import { buildPaperDownloadFilename } from '@/utils/bigo/wrong-book'

  defineOptions({ name: 'UserPapers' })

  const router = useRouter()
  const papers = ref<Api.Bigo.PaperExam[]>([])
  const loading = ref(false)
  const downloadingId = ref<number>()
  const historyVisible = ref(false)
  const deletingAll = ref(false)
  const keywordInput = ref('')
  const keyword = ref('')
  const sourceType = ref<'all' | 'bank' | 'wrong_book'>('all')
  const status = ref<'all' | 'pending' | 'graded'>('all')
  const page = ref(1)
  const pageSize = 15
  const total = ref(0)
  const pendingCount = ref(0)
  const gradedCount = ref(0)
  let loadRevision = 0

  const allCount = computed(() => pendingCount.value + gradedCount.value)

  function formatScore(value: number): string {
    const normalized = Number(value || 0)
    return Number.isInteger(normalized)
      ? String(normalized)
      : normalized.toFixed(2).replace(/0+$/, '').replace(/\.$/, '')
  }

  function sourceLabel(source: Api.Bigo.PaperExam['sourceType']): string {
    return source === 'wrong_book' ? '错题复习卷' : '题库试卷'
  }

  function scoreModeLabel(paper: Api.Bigo.PaperExam): string {
    return paper.hasConfiguredScores ? `满分 ${formatScore(paper.totalScore)} 分` : '100 分等权'
  }

  async function loadPapers(): Promise<void> {
    const revision = ++loadRevision
    loading.value = true
    try {
      const result = await fetchPapers({
        keyword: keyword.value || undefined,
        sourceType: sourceType.value,
        status: status.value,
        page: page.value,
        pageSize
      })
      if (revision !== loadRevision) return
      papers.value = result.list
      total.value = result.total
      pendingCount.value = result.pendingCount
      gradedCount.value = result.gradedCount
    } finally {
      if (revision === loadRevision) loading.value = false
    }
  }

  function resetAndLoad(): void {
    page.value = 1
    void loadPapers()
  }

  function applySearch(): void {
    keyword.value = keywordInput.value.trim()
    resetAndLoad()
  }

  function setStatus(next: typeof status.value): void {
    if (status.value === next) return
    status.value = next
    resetAndLoad()
  }

  function openPaper(paper: Api.Bigo.PaperExam): void {
    router.push({
      name: 'UserPaperDetail',
      params: { paperId: paper.id },
      query: paper.latestGrade ? undefined : { upload: '1' }
    })
  }

  async function downloadPaper(paper: Api.Bigo.PaperExam): Promise<void> {
    downloadingId.value = paper.id
    try {
      const blob = await fetchPaperPdf(paper.id)
      const url = URL.createObjectURL(blob)
      const anchor = document.createElement('a')
      anchor.href = url
      anchor.download = buildPaperDownloadFilename(paper.title, paper.paperCode)
      document.body.appendChild(anchor)
      anchor.click()
      anchor.remove()
      URL.revokeObjectURL(url)
    } finally {
      downloadingId.value = undefined
    }
  }

  async function deletePaper(paper: Api.Bigo.PaperExam): Promise<void> {
    try {
      await ElMessageBox.confirm(
        `删除试卷“${paper.title}”？该试卷的阅卷记录和已上传答卷也会一并删除。`,
        '删除试卷',
        { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' }
      )
    } catch {
      return
    }
    await fetchDeletePaper(paper.id)
    if (papers.value.length === 1 && page.value > 1) page.value--
    await loadPapers()
    ElMessage.success('试卷已删除')
  }

  async function deleteAllPapers(): Promise<void> {
    if (deletingAll.value || !allCount.value) return
    deletingAll.value = true
    try {
      try {
        await ElMessageBox.confirm(
          `将删除全部 ${allCount.value} 份试卷及阅卷记录，包括其他分页和筛选条件下的试卷。是否继续？`,
          '删除全部试卷',
          { type: 'warning', confirmButtonText: '确认全部删除', cancelButtonText: '取消' }
        )
      } catch {
        return
      }
      const result = await fetchDeleteAllPapers()
      loadRevision++
      historyVisible.value = false
      page.value = 1
      status.value = 'all'
      sourceType.value = 'all'
      keyword.value = ''
      keywordInput.value = ''
      papers.value = []
      await loadPapers()
      ElMessage.success(`已删除 ${result.deletedCount} 份试卷`)
    } finally {
      deletingAll.value = false
    }
  }

  onActivated(loadPapers)
  onBeforeUnmount(() => loadRevision++)
</script>

<style lang="scss" scoped>
  .paper-center-page {
    display: grid;
    gap: 14px;
    width: min(1180px, 100%);
    margin: 0 auto;
  }

  .page-heading,
  .paper-panel,
  .stats-grid button {
    background: var(--el-bg-color);
    border: 1px solid var(--art-border-color);
    border-radius: 10px;
  }

  .page-heading {
    display: flex;
    gap: 20px;
    align-items: center;
    justify-content: space-between;
    padding: 20px 24px;

    h1 {
      margin: 3px 0 4px;
      color: var(--art-gray-900);
      font-size: 24px;
    }

    p {
      margin: 0;
      color: var(--el-text-color-secondary);
    }
  }

  .eyebrow {
    color: var(--el-color-primary);
    font-size: 12px;
    font-weight: 600;
    letter-spacing: 0.08em;
  }

  .heading-actions,
  .paper-actions,
  .paper-meta,
  .latest-score {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
  }

  .stats-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 12px;

    button {
      display: flex;
      align-items: center;
      justify-content: space-between;
      min-height: 76px;
      padding: 16px 18px;
      color: var(--el-text-color-regular);
      text-align: left;
      cursor: pointer;
      transition:
        border-color 0.15s ease,
        background-color 0.15s ease;

      strong {
        color: var(--art-gray-900);
        font-size: 24px;
      }

      &:hover,
      &.active {
        background: var(--el-color-primary-light-9);
        border-color: var(--el-color-primary-light-5);
      }
    }
  }

  .paper-panel {
    min-height: 360px;
    padding: 18px;
  }

  .toolbar {
    display: flex;
    gap: 10px;
    padding-bottom: 16px;
    border-bottom: 1px solid var(--art-border-color);
  }

  .search-input {
    width: min(360px, 100%);
  }

  .source-select {
    width: 160px;
  }

  .paper-list {
    display: grid;
    gap: 10px;
    min-height: 260px;
    padding-top: 14px;
  }

  .paper-card {
    display: grid;
    grid-template-columns: 42px minmax(0, 1fr) auto;
    gap: 14px;
    align-items: center;
    padding: 16px;
    border: 1px solid var(--art-border-color);
    border-radius: 9px;
  }

  .paper-icon {
    display: grid;
    width: 42px;
    height: 42px;
    color: var(--el-color-primary);
    background: var(--el-color-primary-light-9);
    border-radius: 8px;
    place-items: center;

    .el-icon {
      font-size: 21px;
    }
  }

  .paper-main {
    min-width: 0;
  }

  .paper-title-row {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;

    h2 {
      max-width: 100%;
      margin: 0;
      overflow: hidden;
      color: var(--art-gray-900);
      font-size: 16px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }

  .paper-meta {
    margin-top: 7px;
    color: var(--el-text-color-secondary);
    font-size: 12px;

    span + span::before {
      margin-right: 8px;
      color: var(--el-border-color);
      content: '·';
    }
  }

  .latest-score {
    margin-top: 10px;
    color: var(--el-text-color-secondary);

    strong {
      color: var(--el-color-success);
      font-size: 20px;
    }

    small {
      margin-left: 8px;
    }
  }

  .paper-actions {
    justify-content: flex-end;
  }

  .empty-hint {
    margin: 0;
    color: var(--el-text-color-secondary);
    font-size: 13px;
  }

  .pagination-row {
    display: flex;
    justify-content: flex-end;
    padding-top: 16px;
  }

  @media (max-width: 760px) {
    .page-heading {
      align-items: flex-start;
      padding: 16px;
    }

    .heading-actions {
      justify-content: flex-end;
    }

    .stats-grid {
      gap: 8px;

      button {
        display: grid;
        min-height: 68px;
        padding: 12px;
      }
    }

    .paper-panel {
      padding: 12px;
    }

    .toolbar {
      flex-wrap: wrap;
    }

    .search-input {
      width: 100%;
    }

    .source-select {
      flex: 1;
      width: auto;
    }

    .paper-card {
      grid-template-columns: 36px minmax(0, 1fr);
      padding: 13px;
    }

    .paper-icon {
      width: 36px;
      height: 36px;
    }

    .paper-actions {
      grid-column: 1 / -1;
      justify-content: flex-start;
      padding-top: 4px;

      .el-button {
        flex: 1;
        margin-left: 0;
      }
    }
  }

  @media (max-width: 480px) {
    .page-heading {
      display: grid;
    }

    .heading-actions {
      justify-content: flex-start;
    }

    .paper-meta span {
      width: 100%;

      & + span::before {
        display: none;
      }
    }

    .paper-actions .el-button {
      min-width: calc(50% - 4px);
    }
  }
</style>
