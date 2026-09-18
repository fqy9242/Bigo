<template>
  <div class="paper-scan-page">
    <section class="page-heading">
      <div>
        <span class="eyebrow">扫码试卷</span>
        <h1>试卷阅卷与查分</h1>
        <p>已按试卷编号自动定位，无需手动查找。</p>
      </div>
      <ElButton :loading="loading" @click="loadPaper">重新载入</ElButton>
    </section>

    <section v-loading="loading" class="content-card">
      <ElResult v-if="loadError" icon="error" title="无法打开这份试卷" :sub-title="loadError">
        <template #extra>
          <ElButton type="primary" @click="loadPaper">重试</ElButton>
        </template>
      </ElResult>

      <template v-else-if="locator">
        <header class="paper-summary">
          <div>
            <div class="summary-tags">
              <ElTag effect="plain">{{ sourceLabel }}</ElTag>
              <ElTag v-if="detail" type="success" effect="plain">已阅卷</ElTag>
              <ElTag v-else type="info" effect="plain">待阅卷</ElTag>
            </div>
            <h2>{{ locator.paper.title }}</h2>
            <p>
              试卷编号 {{ locator.paper.paperCode }} · {{ locator.paper.questionCount }} 题 ·
              {{ scoreModeLabel }}
            </p>
          </div>
          <ElButton v-if="detail && !showUpload" type="primary" plain @click="openUpload">
            重新提交答卷
          </ElButton>
        </header>

        <section v-if="detail" v-loading="detailLoading" class="result-panel">
          <div class="score-overview">
            <div class="score-value">
              <strong>{{ formatScore(detail.earnedScore) }}</strong>
              <span>/ {{ formatScore(detail.totalScore) }} 分</span>
            </div>
            <div class="score-copy">
              <div class="summary-tags">
                <ElTag :type="detail.percentage >= 60 ? 'success' : 'danger'">
                  得分率 {{ formatScore(detail.percentage) }}%
                </ElTag>
                <ElTag effect="plain">{{ detail.gradedAt }}</ElTag>
              </div>
              <p>{{ detail.summary || '本次阅卷已完成。' }}</p>
            </div>
          </div>

          <div v-if="detail.images.length" class="answer-section">
            <div class="section-heading">
              <h3>本次上传的答卷</h3>
              <span>{{ detail.images.length }} 页</span>
            </div>
            <div class="saved-images">
              <figure v-for="image in detail.images" :key="image.id">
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
                <ElSkeleton v-else animated class="image-skeleton" />
                <figcaption>第 {{ image.pageIndex }} 页</figcaption>
              </figure>
            </div>
          </div>

          <div class="answer-section">
            <div class="section-heading">
              <h3>逐题结果</h3>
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
                    <small>置信度 {{ item.confidence }}%</small>
                  </div>
                </template>
                <div class="item-content">
                  <div class="question markdown-body" v-html="renderQuestionMarkdown(item.title)" />
                  <dl>
                    <div>
                      <dt>识别作答</dt>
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
          </div>
        </section>

        <section v-else-if="locator.paper.latestGrade" class="score-fallback">
          <strong>{{ formatScore(locator.paper.latestGrade.earnedScore) }}</strong>
          <span>/ {{ formatScore(locator.paper.latestGrade.totalScore) }} 分</span>
          <p>最近阅卷：{{ locator.paper.latestGrade.gradedAt }}</p>
        </section>

        <section v-if="showUpload || !detail" class="upload-panel">
          <div class="section-heading upload-heading">
            <div>
              <h3>{{ detail ? '重新提交答卷' : '上传答卷 AI 阅卷' }}</h3>
              <p>按页码顺序上传打印作答后的照片，系统会直接关联当前试卷。</p>
            </div>
            <ElButton v-if="detail" text @click="closeUpload">取消</ElButton>
          </div>

          <ElUpload
            class="answer-upload"
            drag
            multiple
            accept="image/*"
            :auto-upload="false"
            :limit="8"
            :file-list="fileList"
            :disabled="grading"
            @change="handleFileChange"
            @remove="handleFileRemove"
            @exceed="handleFileExceed"
          >
            <ElIcon class="upload-icon"><UploadFilled /></ElIcon>
            <div class="el-upload__text">点击选择或拖入答卷照片</div>
            <template #tip>
              <div class="el-upload__tip">最多 8 张，每张不超过 8MB；手机端可直接拍照上传</div>
            </template>
          </ElUpload>
          <AnswerImagePreview :files="fileList" />

          <ElCheckbox v-model="consent" class="consent-box" :disabled="grading">
            我确认允许将试卷题目、参考答案和答卷照片发送到当前配置的外部 AI 服务进行阅卷
          </ElCheckbox>

          <PaperGradeProgress
            :active="grading"
            :image-count="fileList.length"
            :error-message="gradingError"
          />

          <div class="upload-actions">
            <ElButton
              type="primary"
              size="large"
              :loading="grading"
              :disabled="!fileList.length || !consent"
              @click="submitGrade"
            >
              上传并开始 AI 阅卷
            </ElButton>
          </div>
        </section>
      </template>
    </section>
  </div>
</template>

<script setup lang="ts">
  import { UploadFilled } from '@element-plus/icons-vue'
  import type { UploadFile, UploadUserFile } from 'element-plus'
  import {
    fetchGradePaperImages,
    fetchGradeWrongBookPaperImages,
    fetchPaperByCode,
    fetchPaperGradeDetail,
    fetchPaperGradeImage
  } from '@/api/bigo'
  import AnswerImagePreview from '@/components/business/answer-image-preview/index.vue'
  import PaperGradeProgress from '@/components/business/paper-grade-progress/index.vue'
  import { normalizePaperBarcodeValue } from '@/utils/bigo/paper-barcode'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'
  import '@/assets/styles/core/md.scss'

  const route = useRoute()
  const locator = ref<Api.Bigo.PaperLocator>()
  const detail = ref<Api.Bigo.PaperGradeDetail>()
  const loading = ref(false)
  const detailLoading = ref(false)
  const loadError = ref('')
  const showUpload = ref(false)
  const fileList = ref<UploadUserFile[]>([])
  const consent = ref(false)
  const grading = ref(false)
  const gradingError = ref('')
  const imageUrls = ref<Record<number, string>>({})
  let loadRevision = 0
  let detailRevision = 0

  const paperCode = computed(() => {
    const value = Array.isArray(route.query.code) ? route.query.code[0] : route.query.code
    return normalizePaperBarcodeValue(String(value || ''))
  })
  const sourceLabel = computed(() =>
    locator.value?.sourceType === 'wrong_book' ? '错题复习卷' : '题库试卷'
  )
  const scoreModeLabel = computed(() => {
    const paper = locator.value?.paper
    if (!paper) return ''
    return paper.hasConfiguredScores ? `满分 ${formatScore(paper.totalScore)} 分` : '100 分等权'
  })
  const previewImageUrls = computed(
    () =>
      detail.value?.images.flatMap((image) => {
        const value = imageUrls.value[image.id]
        return value ? [value] : []
      }) || []
  )

  function formatScore(value: number): string {
    const normalized = Number(value || 0)
    return Number.isInteger(normalized)
      ? String(normalized)
      : normalized.toFixed(2).replace(/0+$/, '').replace(/\.$/, '')
  }

  function previewIndex(imageId: number): number {
    if (!detail.value) return 0
    const index = detail.value.images
      .filter((image) => Boolean(imageUrls.value[image.id]))
      .findIndex((image) => image.id === imageId)
    return Math.max(0, index)
  }

  function revokeImageUrls(): void {
    Object.values(imageUrls.value).forEach((value) => URL.revokeObjectURL(value))
    imageUrls.value = {}
  }

  async function loadGradeDetail(gradeId: number): Promise<void> {
    const revision = ++detailRevision
    detailLoading.value = true
    revokeImageUrls()
    try {
      const nextDetail = await fetchPaperGradeDetail(gradeId)
      if (revision !== detailRevision) return
      detail.value = nextDetail
      const loaded: Array<readonly [number, string]> = []
      await Promise.all(
        nextDetail.images.map(async (image) => {
          try {
            const blob = await fetchPaperGradeImage(gradeId, image.id)
            loaded.push([image.id, URL.createObjectURL(blob)] as const)
          } catch {
            // A missing historical image should not prevent viewing the grading result.
          }
        })
      )
      if (revision !== detailRevision) {
        loaded.forEach(([, value]) => URL.revokeObjectURL(value))
        return
      }
      imageUrls.value = Object.fromEntries(loaded)
    } finally {
      if (revision === detailRevision) detailLoading.value = false
    }
  }

  async function loadPaper(): Promise<void> {
    const revision = ++loadRevision
    loadError.value = ''
    locator.value = undefined
    detail.value = undefined
    showUpload.value = false
    detailRevision++
    revokeImageUrls()
    if (!paperCode.value) {
      loadError.value = '二维码中的试卷编号无效，请重新扫描试卷首页。'
      return
    }
    loading.value = true
    try {
      const located = await fetchPaperByCode(paperCode.value)
      if (revision !== loadRevision) return
      locator.value = located
      const gradeId = Number(located.paper.latestGrade?.gradeId || 0)
      if (gradeId > 0) {
        await loadGradeDetail(gradeId)
      } else {
        showUpload.value = true
      }
    } catch (error) {
      if (revision !== loadRevision) return
      loadError.value =
        error instanceof Error
          ? error.message
          : '当前账号下未找到这份试卷，请确认登录的是导出试卷时使用的账号。'
    } finally {
      if (revision === loadRevision) loading.value = false
    }
  }

  function handleFileChange(file: UploadFile, files: UploadUserFile[]): void {
    const raw = file.raw
    if (raw && (!raw.type.startsWith('image/') || raw.size > 8 * 1024 * 1024)) {
      fileList.value = files.filter((item) => item.uid !== file.uid)
      ElMessage.warning(raw.size > 8 * 1024 * 1024 ? '单张图片不能超过 8MB' : '请选择图片文件')
      return
    }
    fileList.value = files
    gradingError.value = ''
  }

  function handleFileRemove(_file: UploadFile, files: UploadUserFile[]): void {
    fileList.value = files
  }

  function handleFileExceed(): void {
    ElMessage.warning('一次最多上传 8 张答卷图片')
  }

  function openUpload(): void {
    fileList.value = []
    consent.value = false
    gradingError.value = ''
    showUpload.value = true
  }

  function closeUpload(): void {
    if (grading.value) return
    showUpload.value = false
    fileList.value = []
    consent.value = false
    gradingError.value = ''
  }

  async function submitGrade(): Promise<void> {
    const current = locator.value
    if (!current) return
    const images = fileList.value.flatMap((file) => (file.raw ? [file.raw] : []))
    if (!images.length) return void ElMessage.warning('请上传答卷照片')
    if (!consent.value) return void ElMessage.warning('请先确认外部 AI 阅卷授权')
    gradingError.value = ''
    grading.value = true
    try {
      const result =
        current.sourceType === 'wrong_book'
          ? await fetchGradeWrongBookPaperImages(current.sourceId, current.paper.id, images)
          : await fetchGradePaperImages(current.bankId, current.paper.id, images)
      showUpload.value = false
      fileList.value = []
      consent.value = false
      current.paper.latestGrade = {
        gradeId: result.gradeId,
        earnedScore: result.earnedScore,
        totalScore: result.totalScore,
        percentage: result.percentage,
        gradedAt: result.gradedAt
      }
      detail.value = {
        ...result,
        paperTitle: current.paper.title,
        bankId: current.bankId,
        sourceType: current.sourceType,
        sourceId: current.sourceId,
        images: []
      }
      try {
        await loadGradeDetail(result.gradeId)
        ElMessage.success('AI 阅卷完成，已打开评分结果')
      } catch {
        ElMessage.warning('AI 阅卷已完成，详细记录暂时加载失败，可点击“重新载入”查看')
      }
    } catch (error) {
      const message = error instanceof Error ? error.message : 'AI 阅卷失败，请稍后重试'
      gradingError.value = `${message}。请勿重复提交；可重新载入页面检查是否已生成阅卷记录。`
    } finally {
      grading.value = false
    }
  }

  watch(paperCode, loadPaper, { immediate: true })
  onBeforeUnmount(() => {
    loadRevision++
    detailRevision++
    revokeImageUrls()
  })
</script>

<style lang="scss" scoped>
  .paper-scan-page {
    display: grid;
    gap: 14px;
    width: min(1120px, 100%);
    margin: 0 auto;
  }
  .page-heading,
  .content-card {
    background: #fff;
    border: 1px solid #e5e7eb;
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
      color: #111827;
      font-size: 24px;
    }
    p {
      margin: 0;
      color: #64748b;
    }
  }
  .eyebrow {
    color: #2563eb;
    font-size: 12px;
    font-weight: 600;
    letter-spacing: 0.08em;
  }
  .content-card {
    min-height: 320px;
    padding: 24px;
  }
  .paper-summary,
  .section-heading,
  .item-title-row {
    display: flex;
    align-items: center;
  }
  .paper-summary {
    gap: 18px;
    justify-content: space-between;
    padding-bottom: 20px;
    border-bottom: 1px solid #e5e7eb;
    h2 {
      margin: 10px 0 5px;
      color: #0f172a;
      font-size: 21px;
    }
    p {
      margin: 0;
      color: #64748b;
      font-size: 13px;
    }
  }
  .summary-tags {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .result-panel {
    padding-top: 20px;
  }
  .score-overview {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    gap: 22px;
    align-items: center;
    padding: 18px;
    background: #f8fafc;
    border-radius: 8px;
  }
  .score-value {
    min-width: 160px;
    strong {
      color: #0f172a;
      font-size: 38px;
    }
    span {
      margin-left: 5px;
      color: #64748b;
    }
  }
  .score-copy p {
    margin: 10px 0 0;
    color: #475569;
  }
  .answer-section {
    margin-top: 24px;
  }
  .section-heading {
    justify-content: space-between;
    padding-bottom: 10px;
    border-bottom: 1px solid #e5e7eb;
    h3 {
      margin: 0;
      color: #0f172a;
      font-size: 17px;
    }
    span,
    p {
      color: #64748b;
      font-size: 13px;
    }
  }
  .saved-images {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
    gap: 10px;
    margin-top: 12px;
    figure {
      margin: 0;
      overflow: hidden;
      border: 1px solid #e5e7eb;
      border-radius: 8px;
    }
    :deep(.el-image),
    .image-skeleton {
      width: 100%;
      height: 150px;
      background: #f1f5f9;
    }
    figcaption {
      padding: 8px 10px;
      color: #475569;
      font-size: 12px;
    }
  }
  .grade-items {
    margin-top: 8px;
  }
  .item-title-row {
    flex: 1;
    gap: 10px;
    padding-right: 12px;
    span {
      color: #334155;
    }
    small {
      margin-left: auto;
      color: #64748b;
    }
  }
  .item-content {
    .question {
      padding: 8px 0 12px;
    }
    dl {
      display: grid;
      gap: 8px;
      margin: 0;
    }
    dl > div {
      padding: 10px 12px;
      background: #f8fafc;
      border-radius: 6px;
    }
    dt {
      margin-bottom: 5px;
      color: #64748b;
      font-size: 12px;
      font-weight: 600;
    }
    dd {
      margin: 0;
      color: #1e293b;
    }
  }
  .score-fallback {
    padding: 18px;
    margin-top: 20px;
    background: #f8fafc;
    border-radius: 8px;
    strong {
      color: #0f172a;
      font-size: 32px;
    }
    span,
    p {
      color: #64748b;
    }
    p {
      margin: 6px 0 0;
    }
  }
  .upload-panel {
    padding-top: 24px;
    margin-top: 24px;
    border-top: 1px solid #e5e7eb;
  }
  .upload-heading {
    align-items: flex-start;
    margin-bottom: 16px;
    p {
      margin: 5px 0 0;
    }
  }
  .answer-upload,
  .answer-upload :deep(.el-upload),
  .answer-upload :deep(.el-upload-dragger) {
    width: 100%;
  }
  .answer-upload :deep(.el-upload-dragger) {
    padding: 24px;
  }
  .upload-icon {
    margin-bottom: 8px;
    color: #2563eb;
    font-size: 28px;
  }
  .consent-box {
    height: auto;
    margin-top: 18px;
    white-space: normal;
  }
  .upload-actions {
    display: flex;
    justify-content: flex-end;
    margin-top: 18px;
  }
  @media (max-width: 700px) {
    .paper-scan-page {
      gap: 10px;
    }
    .page-heading,
    .content-card {
      border-radius: 8px;
    }
    .page-heading {
      align-items: flex-start;
      padding: 16px;
      h1 {
        font-size: 20px;
      }
      p {
        font-size: 13px;
      }
    }
    .content-card {
      padding: 16px;
    }
    .paper-summary {
      align-items: flex-start;
      flex-direction: column;
      h2 {
        font-size: 18px;
      }
    }
    .score-overview {
      grid-template-columns: 1fr;
      gap: 8px;
      padding: 14px;
    }
    .score-value strong {
      font-size: 32px;
    }
    .item-title-row {
      flex-wrap: wrap;
      small {
        width: 100%;
        margin-left: 0;
      }
    }
    .saved-images {
      grid-template-columns: repeat(2, minmax(0, 1fr));
      :deep(.el-image),
      .image-skeleton {
        height: 120px;
      }
    }
    .upload-actions .el-button {
      width: 100%;
    }
  }
</style>
