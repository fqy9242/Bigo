<template>
  <ElDialog
    :model-value="modelValue"
    title="阅卷记录"
    width="min(1160px, 96vw)"
    destroy-on-close
    class="paper-grade-history-dialog"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div class="history-layout">
      <aside v-loading="listLoading" class="history-list-pane">
        <div class="list-heading">
          <span>共 {{ total }} 次阅卷</span>
          <ElButton link type="primary" @click="loadRecords">刷新</ElButton>
        </div>

        <div v-if="records.length" class="record-list">
          <button
            v-for="record in records"
            :key="record.gradeId"
            type="button"
            :class="['record-card', { active: selectedGradeId === record.gradeId }]"
            @click="selectRecord(record.gradeId)"
          >
            <span class="record-title">{{ record.paperTitle || '导出试卷' }}</span>
            <span class="record-code">{{ record.paperCode }}</span>
            <span class="record-score">
              <strong>{{ formatScore(record.earnedScore) }}</strong>
              / {{ formatScore(record.totalScore) }} 分
            </span>
            <span class="record-meta">
              {{ record.gradedAt }} ·
              {{ record.gradingMethod === 'manual' ? '手动判题' : `${record.imageCount} 页答卷` }}
            </span>
          </button>
        </div>
        <ElEmpty v-else-if="!listLoading" description="暂无阅卷记录" :image-size="72" />

        <ElPagination
          v-if="total > pageSize"
          v-model:current-page="page"
          class="history-pagination"
          small
          background
          layout="prev, pager, next"
          :page-size="pageSize"
          :total="total"
          @current-change="loadRecords"
        />
      </aside>

      <main
        v-loading="detailLoading"
        element-loading-text="正在读取已保存的评分，不会重新阅卷…"
        class="history-detail-pane"
      >
        <template v-if="detail">
          <header class="detail-header">
            <div>
              <h3>{{ detail.paperTitle || '阅卷详情' }}</h3>
              <p>{{ detail.paperCode }} · {{ detail.gradedAt }}</p>
            </div>
            <div class="detail-actions">
              <ElButton
                v-if="detail.images.length"
                type="primary"
                plain
                :loading="regrading"
                @click="regradeCurrentRecord"
              >
                使用此答卷重新阅卷
              </ElButton>
              <ElButton type="danger" plain :disabled="regrading" @click="deleteCurrentRecord">
                删除记录
              </ElButton>
            </div>
          </header>

          <section class="score-summary">
            <div class="score-value">
              <strong>{{ formatScore(detail.earnedScore) }}</strong>
              <span>/ {{ formatScore(detail.totalScore) }} 分</span>
            </div>
            <div>
              <ElTag :type="detail.percentage >= 60 ? 'success' : 'danger'">
                得分率 {{ formatScore(detail.percentage) }}%
              </ElTag>
              <p>{{ detail.summary }}</p>
            </div>
          </section>

          <section class="answer-images-section">
            <div class="section-heading">
              <h4>上传的答卷</h4>
              <span>{{ detail.images.length }} 页 · 图片单独加载</span>
              <ElButton v-if="Object.keys(imageErrors).length" text @click="reloadSavedImages"
                >重试图片</ElButton
              >
            </div>
            <div v-if="detail.images.length" class="answer-images">
              <article v-for="image in detail.images" :key="image.id" class="answer-image-card">
                <ElImage
                  v-if="imageUrls[image.id]"
                  :src="imageUrls[image.id]"
                  :preview-src-list="previewImageUrls"
                  :initial-index="previewIndex(image.id)"
                  fit="cover"
                  preview-teleported
                  hide-on-click-modal
                  :draggable="false"
                />
                <div v-else-if="imageErrors[image.id]" class="image-placeholder">
                  <span>{{ imageErrors[image.id] }}</span>
                  <ElButton text @click="reloadSavedImages">重试图片</ElButton>
                </div>
                <ElSkeleton v-else animated class="image-skeleton" />
                <div>
                  <strong>第 {{ image.pageIndex }} 页</strong>
                  <span>{{ image.originalName }} · {{ formatBytes(image.sizeBytes) }}</span>
                </div>
              </article>
            </div>
            <ElAlert
              v-else
              type="info"
              :closable="false"
              :title="
                detail.gradingMethod === 'manual'
                  ? '本次为手动判题，无需上传答卷。'
                  : '该记录没有保留上传的答卷图片。'
              "
            />
          </section>

          <section class="grade-items-section">
            <div class="section-heading">
              <h4>逐题结果</h4>
              <span>{{ detail.items.length }} 题</span>
            </div>
            <ElCollapse class="grade-items">
              <ElCollapseItem
                v-for="item in detail.items"
                :key="item.questionId"
                :name="item.questionId"
              >
                <template #title>
                  <div class="item-title-row">
                    <strong>第 {{ item.index }} 题</strong>
                    <ElTag :type="item.correct ? 'success' : 'danger'" size="small">
                      {{ item.correct ? '正确' : '需订正' }}
                    </ElTag>
                    <span>
                      {{ formatScore(item.awardedScore) }} / {{ formatScore(item.maxScore) }} 分
                    </span>
                    <small v-if="detail.gradingMethod !== 'manual'"
                      >置信度 {{ item.confidence }}%</small
                    >
                  </div>
                </template>
                <div class="item-content">
                  <div class="question markdown-body" v-html="renderQuestionMarkdown(item.title)" />
                  <dl>
                    <div>
                      <dt>{{ detail.gradingMethod === 'manual' ? '手动标记' : '识别作答' }}</dt>
                      <dd
                        class="markdown-body"
                        v-html="renderQuestionMarkdown(item.recognizedAnswer || '未识别/未作答')"
                      />
                    </div>
                    <div>
                      <dt>参考答案</dt>
                      <dd
                        class="markdown-body"
                        v-html="renderQuestionMarkdown(item.correctAnswer || '未设置')"
                      />
                    </div>
                    <div>
                      <dt>阅卷反馈</dt>
                      <dd
                        class="markdown-body"
                        v-html="renderQuestionMarkdown(item.feedback || '暂无反馈')"
                      />
                    </div>
                  </dl>
                </div>
              </ElCollapseItem>
            </ElCollapse>
          </section>
        </template>
        <ElEmpty v-else-if="!detailLoading" description="请选择一条阅卷记录" />
      </main>
    </div>
  </ElDialog>
</template>

<script setup lang="ts">
  import {
    fetchDeletePaperGrade,
    fetchPaperGradeDetail,
    fetchPaperGradeHistory,
    fetchPaperGradeImage,
    fetchRegradePaperGrade
  } from '@/api/bigo'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'
  import { usePaperGradeImages } from '@/hooks/business/usePaperGradeImages'
  import '@/assets/styles/core/md.scss'

  const props = defineProps<{
    modelValue: boolean
    sourceType?: 'bank' | 'wrong_book'
    sourceId?: number
    bankId?: number
    paperId?: number
  }>()
  const emit = defineEmits<{
    'update:modelValue': [value: boolean]
    deleted: []
    regraded: [result: Api.Bigo.PaperGradeResult]
  }>()

  const records = ref<Api.Bigo.PaperGradeRecord[]>([])
  const detail = ref<Api.Bigo.PaperGradeDetail>()
  const selectedGradeId = ref<number>()
  const page = ref(1)
  const pageSize = 12
  const total = ref(0)
  const listLoading = ref(false)
  const detailLoading = ref(false)
  const regrading = ref(false)
  const { imageUrls, imageErrors, loadGradeImages, clearGradeImages } =
    usePaperGradeImages(fetchPaperGradeImage)
  let listRevision = 0
  let detailRevision = 0

  const previewImageUrls = computed(
    () =>
      detail.value?.images.flatMap((image) => {
        const url = imageUrls.value[image.id]
        return url ? [url] : []
      }) || []
  )

  function formatScore(value: number): string {
    const normalized = Number(value || 0)
    return Number.isInteger(normalized)
      ? String(normalized)
      : normalized.toFixed(2).replace(/0+$/, '').replace(/\.$/, '')
  }

  function formatBytes(value: number): string {
    if (value < 1024) return `${value} B`
    if (value < 1024 * 1024) return `${(value / 1024).toFixed(1)} KB`
    return `${(value / 1024 / 1024).toFixed(1)} MB`
  }

  function previewIndex(imageId: number): number {
    if (!detail.value) return 0
    const index = detail.value.images
      .filter((image) => Boolean(imageUrls.value[image.id]))
      .findIndex((image) => image.id === imageId)
    return Math.max(0, index)
  }

  function revokeImageUrls(): void {
    clearGradeImages()
  }

  async function loadRecords(): Promise<void> {
    const revision = ++listRevision
    listLoading.value = true
    try {
      const result = await fetchPaperGradeHistory({
        sourceType: props.sourceType,
        sourceId: props.sourceId,
        bankId: props.bankId,
        paperId: props.paperId,
        page: page.value,
        pageSize
      })
      if (revision !== listRevision) return
      records.value = result.list
      total.value = result.total
      const nextGradeId = records.value.some((item) => item.gradeId === selectedGradeId.value)
        ? selectedGradeId.value
        : records.value[0]?.gradeId
      if (nextGradeId) {
        await selectRecord(nextGradeId)
      } else {
        selectedGradeId.value = undefined
        detail.value = undefined
        revokeImageUrls()
      }
    } finally {
      if (revision === listRevision) listLoading.value = false
    }
  }

  async function selectRecord(gradeId: number): Promise<void> {
    selectedGradeId.value = gradeId
    const revision = ++detailRevision
    detailLoading.value = true
    revokeImageUrls()
    try {
      const nextDetail = await fetchPaperGradeDetail(gradeId)
      if (revision !== detailRevision) return
      detail.value = nextDetail
      void loadGradeImages(gradeId, nextDetail.images)
    } finally {
      if (revision === detailRevision) detailLoading.value = false
    }
  }

  function reloadSavedImages(): void {
    if (detail.value) void loadGradeImages(detail.value.gradeId, detail.value.images)
  }

  async function deleteCurrentRecord(): Promise<void> {
    if (!detail.value) return
    try {
      await ElMessageBox.confirm(
        '删除本次阅卷结果及保存的答卷图片？原导出试卷不会被删除。',
        '删除阅卷记录',
        { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' }
      )
    } catch {
      return
    }
    await fetchDeletePaperGrade(detail.value.gradeId)
    selectedGradeId.value = undefined
    detail.value = undefined
    revokeImageUrls()
    if (records.value.length === 1 && page.value > 1) page.value--
    await loadRecords()
    emit('deleted')
    ElMessage.success('阅卷记录已删除')
  }

  async function regradeCurrentRecord(): Promise<void> {
    const current = detail.value
    if (!current?.images.length) {
      return void ElMessage.warning('该记录没有保存原答卷，请上传新答卷重新阅卷')
    }
    try {
      await ElMessageBox.confirm(
        '将再次把这次保存的原答卷和试卷内容发送给当前配置的外部 AI，并生成一条新记录。',
        '使用此答卷重新阅卷',
        { type: 'warning', confirmButtonText: '开始重新阅卷', cancelButtonText: '取消' }
      )
    } catch {
      return
    }
    regrading.value = true
    try {
      const result = await fetchRegradePaperGrade(current.gradeId)
      page.value = 1
      selectedGradeId.value = result.gradeId
      await loadRecords()
      emit('regraded', result)
      ElMessage.success('重新阅卷完成，旧记录已保留')
    } catch (error) {
      ElMessage.error(error instanceof Error ? error.message : '重新阅卷失败，请稍后重试')
    } finally {
      regrading.value = false
    }
  }

  const filterKey = computed(() =>
    [props.sourceType, props.sourceId, props.bankId, props.paperId].join(':')
  )

  watch(
    () => props.modelValue,
    (visible) => {
      if (visible) {
        page.value = 1
        void loadRecords()
      } else {
        listRevision++
        detailRevision++
        revokeImageUrls()
      }
    }
  )

  watch(filterKey, () => {
    if (!props.modelValue) return
    page.value = 1
    void loadRecords()
  })

  onBeforeUnmount(revokeImageUrls)
</script>

<style lang="scss" scoped>
  .history-layout {
    display: grid;
    grid-template-columns: 300px minmax(0, 1fr);
    min-height: 570px;
    overflow: hidden;
    border: 1px solid #e5e7eb;
    border-radius: 10px;
  }

  .history-list-pane {
    display: flex;
    flex-direction: column;
    min-width: 0;
    padding: 14px;
    background: #f8fafc;
    border-right: 1px solid #e5e7eb;
  }

  .list-heading,
  .section-heading,
  .detail-header,
  .item-title-row {
    display: flex;
    align-items: center;
  }

  .list-heading,
  .section-heading,
  .detail-header {
    justify-content: space-between;
  }

  .list-heading {
    margin-bottom: 10px;
    font-size: 13px;
    color: #64748b;
  }

  .record-list {
    display: grid;
    gap: 8px;
    overflow-y: auto;
  }

  .record-card {
    display: grid;
    gap: 3px;
    width: 100%;
    padding: 12px;
    color: #334155;
    text-align: left;
    cursor: pointer;
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
  }

  .record-card:hover,
  .record-card.active {
    border-color: #93c5fd;
  }

  .record-card.active {
    background: #eff6ff;
  }

  .record-title,
  .record-score strong {
    font-weight: 650;
    color: #0f172a;
  }

  .record-code,
  .record-meta {
    font-size: 12px;
    color: #64748b;
  }

  .record-score {
    margin-top: 3px;
    font-size: 13px;
  }

  .record-score strong {
    font-size: 20px;
  }

  .history-pagination {
    justify-content: center;
    margin-top: auto;
    padding-top: 14px;
  }

  .history-detail-pane {
    min-width: 0;
    max-height: 70vh;
    padding: 20px;
    overflow-y: auto;
  }

  .detail-header {
    gap: 16px;
  }

  .detail-actions {
    display: flex;
    gap: 8px;
    align-items: center;
  }

  .detail-header h3,
  .section-heading h4 {
    margin: 0;
    color: #0f172a;
  }

  .detail-header p,
  .section-heading span {
    margin: 4px 0 0;
    font-size: 13px;
    color: #64748b;
  }

  .score-summary {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    gap: 18px;
    align-items: center;
    padding: 16px;
    margin-top: 16px;
    background: #f8fafc;
    border-radius: 8px;
  }

  .score-value strong {
    font-size: 32px;
    color: #0f172a;
  }

  .score-value span,
  .score-summary p {
    color: #64748b;
  }

  .score-summary p {
    margin: 8px 0 0;
  }

  .answer-images-section,
  .grade-items-section {
    margin-top: 22px;
  }

  .section-heading {
    padding-bottom: 9px;
    border-bottom: 1px solid #e5e7eb;
  }

  .answer-images {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(145px, 1fr));
    gap: 10px;
    margin-top: 12px;
  }

  .answer-image-card {
    overflow: hidden;
    border: 1px solid #e5e7eb;
    border-radius: 8px;
  }

  .answer-image-card :deep(.el-image),
  .image-skeleton {
    width: 100%;
    height: 150px;
    background: #f1f5f9;
  }

  .image-placeholder {
    display: flex;
    height: 150px;
    align-items: center;
    justify-content: center;
    flex-direction: column;
    color: #64748b;
    background: #f8fafc;
    font-size: 12px;
  }

  .answer-image-card > div:last-child {
    display: grid;
    gap: 2px;
    padding: 9px;
  }

  .answer-image-card span {
    overflow: hidden;
    font-size: 11px;
    color: #64748b;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .grade-items {
    margin-top: 8px;
  }

  .item-title-row {
    flex: 1;
    gap: 10px;
    padding-right: 12px;
  }

  .item-title-row span {
    color: #334155;
  }

  .item-title-row small {
    margin-left: auto;
    color: #64748b;
  }

  .item-content .question {
    padding: 10px 0;
  }

  .item-content dl {
    display: grid;
    gap: 8px;
    margin: 0;
  }

  .item-content dl > div {
    padding: 10px 12px;
    background: #f8fafc;
    border-radius: 6px;
  }

  .item-content dt {
    margin-bottom: 5px;
    font-size: 12px;
    font-weight: 600;
    color: #64748b;
  }

  .item-content dd {
    margin: 0;
    color: #1e293b;
  }

  @media (max-width: 760px) {
    .history-layout {
      display: block;
      min-height: 0;
      border: 0;
    }

    .history-list-pane {
      max-height: 300px;
      border: 1px solid #e5e7eb;
      border-radius: 8px;
    }

    .history-detail-pane {
      max-height: none;
      padding: 18px 0 0;
      overflow: visible;
    }

    .score-summary {
      grid-template-columns: 1fr;
      gap: 8px;
    }

    .detail-header {
      align-items: flex-start;
    }

    .detail-actions {
      flex-direction: column;
      align-items: stretch;
    }

    .item-title-row {
      flex-wrap: wrap;
    }

    .item-title-row small {
      width: 100%;
      margin-left: 0;
    }
  }
</style>
