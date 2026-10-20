<template>
  <div class="paper-scan-page">
    <section class="page-heading">
      <div>
        <span class="eyebrow">PAPER DETAIL</span>
        <h1>试卷详情</h1>
        <p>上传答卷 AI 阅卷，或手动标记对错、查看历次记录。</p>
      </div>
      <div class="heading-actions">
        <ElButton @click="goToPaperCenter">
          <ElIcon><ArrowLeft /></ElIcon>
          考试中心
        </ElButton>
        <ElButton v-if="locator" :loading="downloading" @click="downloadPaper">
          <ElIcon><Download /></ElIcon>
          下载试卷
        </ElButton>
        <ElButton v-if="locator" @click="historyVisible = true">
          <ElIcon><Clock /></ElIcon>
          阅卷记录
        </ElButton>
        <ElButton :loading="loading" @click="loadPaper">
          <ElIcon><RefreshRight /></ElIcon>
          重新载入
        </ElButton>
      </div>
    </section>

    <section class="content-card">
      <div v-if="loading && !locator" class="saved-result-loading" role="status">
        <p>正在读取试卷和已保存的评分，不会重新阅卷…</p>
        <ElSkeleton :rows="4" animated />
      </div>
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
          <div class="paper-actions">
            <ElButton
              type="primary"
              plain
              :disabled="activeTask || grading || regradingSaved"
              @click="openManualGrade"
            >
              手动判题
            </ElButton>
            <ElButton plain :disabled="activeTask || grading || regradingSaved" @click="openUpload">
              {{ detail || locator.paper.latestGrade ? '上传新答卷重新阅卷' : '上传答卷 AI 阅卷' }}
            </ElButton>
            <ElButton
              v-if="detail && detail.images.length"
              type="primary"
              :loading="regradingSaved"
              :disabled="activeTask || grading || showUpload"
              @click="regradeSavedAnswer"
            >
              使用原答卷重新阅卷
            </ElButton>
            <ElButton
              type="danger"
              plain
              :loading="deleting"
              :disabled="activeTask || grading || regradingSaved"
              @click="deletePaper"
            >
              删除试卷
            </ElButton>
          </div>
        </header>

        <PaperGradeTasks
          :paper-id="locator.paper.id"
          :refresh-key="taskRefresh"
          @completed="handleTaskCompleted"
          @active-change="activeTask = $event"
        />

        <p v-if="detailLoading" class="saved-result-loading" role="status">
          正在读取已保存的评分结果，不会重新阅卷…
        </p>
        <ElAlert v-if="detailError" :title="detailError" type="warning" :closable="false">
          <ElButton text @click="reloadSavedResult">重新读取评分</ElButton>
        </ElAlert>

        <section v-if="detail" class="result-panel">
          <div class="score-overview">
            <div class="score-value">
              <strong>{{ formatScore(detail.earnedScore) }}</strong>
              <span>/ {{ formatScore(detail.totalScore) }} 分</span>
            </div>
            <div class="score-copy">
              <div class="summary-tags">
                <ElTag v-if="detail.gradingMethod === 'manual'" effect="plain">手动判题</ElTag>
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
              <div class="image-preview-actions">
                <span>{{ detail.images.length }} 页 · 图片单独加载，不影响评分</span>
                <ElButton v-if="Object.keys(imageErrors).length" text @click="reloadSavedImages"
                  >重试图片</ElButton
                >
              </div>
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
                <div v-else-if="imageErrors[image.id]" class="image-placeholder">
                  <span>{{ imageErrors[image.id] }}</span>
                  <ElButton text @click="reloadSavedImages">重试图片</ElButton>
                </div>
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
                    <small v-if="detail.gradingMethod !== 'manual'"
                      >置信度 {{ item.confidence }}%</small
                    >
                  </div>
                </template>
                <div class="item-content">
                  <div
                    class="question markdown-body"
                    v-highlight
                    v-html="renderQuestionMarkdown(item.title)"
                  />
                  <dl>
                    <div>
                      <dt>{{ detail.gradingMethod === 'manual' ? '手动标记' : '识别作答' }}</dt>
                      <dd
                        class="markdown-body"
                        v-highlight
                        v-html="renderQuestionMarkdown(item.recognizedAnswer || '未识别/未作答')"
                      />
                    </div>
                    <div>
                      <dt>参考答案</dt>
                      <dd
                        class="markdown-body"
                        v-highlight
                        v-html="renderQuestionMarkdown(item.correctAnswer || '未设置')"
                      />
                    </div>
                    <div>
                      <dt>阅卷反馈</dt>
                      <dd
                        class="markdown-body"
                        v-highlight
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
      </template>
    </section>

    <ElDialog
      v-model="showUpload"
      :title="detail || locator?.paper.latestGrade ? '上传新答卷重新阅卷' : '上传答卷 AI 阅卷'"
      width="min(760px, 94vw)"
      append-to-body
      destroy-on-close
      :close-on-click-modal="false"
      :close-on-press-escape="!grading"
      :before-close="beforeUploadClose"
    >
      <section class="upload-panel">
        <div class="section-heading upload-heading">
          <div>
            <h3>选择新答卷照片</h3>
            <p>按页码上传照片。请等待“答卷已保存”提示后再离开，之后由服务器后台阅卷。</p>
          </div>
        </div>

        <ElAlert
          v-if="activeTask"
          type="info"
          :closable="false"
          title="这份试卷已有后台阅卷任务，请完成后再提交新答卷。"
        />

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

        <p v-if="grading" class="upload-status" role="status"
          >正在上传并保存答卷，尚未开始 AI 阅卷，请等待保存完成。</p
        >
        <ElAlert v-if="gradingError" type="error" :title="gradingError" :closable="false" />

        <div class="upload-actions">
          <ElButton :disabled="grading" @click="closeUpload">取消</ElButton>
          <ElButton
            type="primary"
            size="large"
            :loading="grading"
            :disabled="!fileList.length || !consent || activeTask"
            @click="submitGrade"
          >
            {{ grading ? '正在保存答卷…' : '上传并开始 AI 阅卷' }}
          </ElButton>
        </div>
      </section>
    </ElDialog>

    <PaperGradeHistory
      v-model="historyVisible"
      :paper-id="locator?.paper.id"
      @deleted="loadPaper"
      @regraded="handleHistoryRegraded"
    />
    <PaperManualGrader
      v-if="manualVisible && locator"
      :key="locator.paper.id"
      :paper-id="locator.paper.id"
      :source-type="locator.sourceType"
      @close="manualVisible = false"
      @saved="handleManualSaved"
    />
  </div>
</template>

<script setup lang="ts">
  import { ArrowLeft, Clock, Download, RefreshRight, UploadFilled } from '@element-plus/icons-vue'
  import type { UploadFile, UploadUserFile } from 'element-plus'
  import {
    fetchDeletePaper,
    fetchSubmitPaperGradeTask,
    fetchPaperByCode,
    fetchPaperById,
    fetchPaperGradeDetail,
    fetchPaperGradeImage,
    fetchPaperPdf,
    fetchSubmitPaperRegradeTask
  } from '@/api/bigo'
  import AnswerImagePreview from '@/components/business/answer-image-preview/index.vue'
  import PaperGradeHistory from '@/components/business/paper-grade-history/index.vue'
  import PaperGradeTasks from '@/components/business/paper-grade-tasks/index.vue'
  import PaperManualGrader from '@/components/business/paper-manual-grader/index.vue'
  import { usePaperGradeImages } from '@/hooks/business/usePaperGradeImages'
  import { normalizePaperBarcodeValue } from '@/utils/bigo/paper-barcode'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'
  import { buildPaperDownloadFilename } from '@/utils/bigo/wrong-book'
  import { createPaperGradeRequestKey } from '@/utils/bigo/paper-grade-task'
  import '@/assets/styles/core/md.scss'

  const route = useRoute()
  const router = useRouter()
  const locator = ref<Api.Bigo.PaperLocator>()
  const detail = ref<Api.Bigo.PaperGradeDetail>()
  const loading = ref(false)
  const detailLoading = ref(false)
  const detailError = ref('')
  const loadError = ref('')
  const showUpload = ref(false)
  const fileList = ref<UploadUserFile[]>([])
  const consent = ref(false)
  const grading = ref(false)
  const regradingSaved = ref(false)
  const gradingError = ref('')
  const activeTask = ref(false)
  const taskRefresh = ref(0)
  const uploadRequestKey = ref('')
  const historyVisible = ref(false)
  const downloading = ref(false)
  const deleting = ref(false)
  const manualVisible = ref(false)
  const { imageUrls, imageErrors, loadGradeImages, clearGradeImages } =
    usePaperGradeImages(fetchPaperGradeImage)
  let loadRevision = 0
  let detailRevision = 0
  let detailRequest: { gradeId: number; promise: Promise<void> } | undefined

  const paperId = computed(() => {
    const value = Array.isArray(route.params.paperId)
      ? route.params.paperId[0]
      : route.params.paperId
    const parsed = Number(value || 0)
    return Number.isInteger(parsed) && parsed > 0 ? parsed : undefined
  })
  const paperCode = computed(() => {
    const param = Array.isArray(route.params.paperCode)
      ? route.params.paperCode[0]
      : route.params.paperCode
    const query = Array.isArray(route.query.code) ? route.query.code[0] : route.query.code
    const value = param || query
    return normalizePaperBarcodeValue(String(value || ''))
  })
  const paperIdentity = computed(() => `${paperId.value || ''}:${paperCode.value || ''}`)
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
    clearGradeImages()
  }

  function loadGradeDetail(gradeId: number): Promise<void> {
    if (detail.value?.gradeId === gradeId && detail.value.paperId === locator.value?.paper.id)
      return Promise.resolve()
    if (detailRequest?.gradeId === gradeId) return detailRequest.promise
    const revision = ++detailRevision
    detailLoading.value = true
    detailError.value = ''
    revokeImageUrls()
    const request = (async () => {
      try {
        const nextDetail = await fetchPaperGradeDetail(gradeId)
        if (revision !== detailRevision) return
        if (nextDetail.paperId !== locator.value?.paper.id)
          throw new Error('该阅卷记录不属于当前试卷')
        detail.value = nextDetail
        void loadGradeImages(gradeId, nextDetail.images)
      } catch (error) {
        if (revision === detailRevision)
          detailError.value =
            error instanceof Error ? error.message : '读取已保存的评分失败，请重试'
        throw error
      } finally {
        if (revision === detailRevision) {
          detailLoading.value = false
          detailRequest = undefined
        }
      }
    })()
    detailRequest = { gradeId, promise: request }
    return request
  }

  function reloadSavedImages(): void {
    if (detail.value) void loadGradeImages(detail.value.gradeId, detail.value.images)
  }

  async function reloadSavedResult(): Promise<void> {
    const gradeId = Number(route.query.gradeId || locator.value?.paper.latestGrade?.gradeId || 0)
    if (!gradeId) return
    try {
      await loadGradeDetail(gradeId)
    } catch {
      /* Inline error offers an explicit read-only retry. */
    }
  }

  async function loadPaper(): Promise<void> {
    const revision = ++loadRevision
    loadError.value = ''
    locator.value = undefined
    detail.value = undefined
    detailError.value = ''
    detailRequest = undefined
    detailLoading.value = false
    activeTask.value = false
    showUpload.value = false
    manualVisible.value = false
    fileList.value = []
    uploadRequestKey.value = ''
    consent.value = false
    gradingError.value = ''
    detailRevision++
    revokeImageUrls()
    if (!paperId.value && !paperCode.value) {
      loadError.value = '试卷编号无效，请从考试中心重新打开，或重新扫描试卷首页。'
      return
    }
    loading.value = true
    try {
      const located = paperId.value
        ? await fetchPaperById(paperId.value)
        : await fetchPaperByCode(paperCode.value!)
      if (revision !== loadRevision) return
      locator.value = located
      const gradeId = Number(route.query.gradeId || located.paper.latestGrade?.gradeId || 0)
      showUpload.value = route.query.upload === '1'
      if (gradeId > 0) {
        try {
          await loadGradeDetail(gradeId)
        } catch {
          /* Keep paper actions usable even if saved scores cannot be read. */
        }
      }
      if (revision !== loadRevision) return
      if (!paperId.value) {
        void router.replace({ name: 'UserPaperDetail', params: { paperId: located.paper.id } })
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
    uploadRequestKey.value = ''
    gradingError.value = ''
  }

  function openManualGrade(): void {
    if (!locator.value || activeTask.value || grading.value || regradingSaved.value) return
    closeUpload()
    manualVisible.value = true
  }

  async function handleManualSaved(result: Api.Bigo.PaperGradeResult): Promise<void> {
    manualVisible.value = false
    const current = locator.value
    if (current?.paper.id !== result.paperId) return
    // The successful response already is the saved record. Do not make showing
    // a manual result depend on another network request or an old AI callback.
    detailRevision++
    detailRequest = undefined
    detailLoading.value = false
    detailError.value = ''
    revokeImageUrls()
    detail.value = {
      ...result,
      paperTitle: current.paper.title,
      bankId: current.bankId,
      sourceType: current.sourceType,
      sourceId: current.sourceId,
      images: []
    }
    await handleHistoryRegraded(result)
    ElMessage.success(
      '手动判题已保存' + (locator.value?.sourceType === 'wrong_book' ? '，复习计划已同步' : '')
    )
    const query = { ...route.query }
    query.gradeId = String(result.gradeId)
    delete query.upload
    await router.replace({ query })
  }

  function handleFileRemove(_file: UploadFile, files: UploadUserFile[]): void {
    fileList.value = files
    uploadRequestKey.value = ''
  }

  function handleFileExceed(): void {
    ElMessage.warning('一次最多上传 8 张答卷图片')
  }

  function openUpload(): void {
    if (!locator.value || grading.value || regradingSaved.value) return
    if (activeTask.value) return void ElMessage.info('这份试卷正在后台阅卷，请等待完成')
    if (showUpload.value) return
    fileList.value = []
    uploadRequestKey.value = ''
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

  function beforeUploadClose(done: () => void): void {
    if (grading.value) return
    closeUpload()
    done()
  }

  async function submitGrade(): Promise<void> {
    if (grading.value || activeTask.value) return
    const current = locator.value
    if (!current) return
    const submissionRevision = loadRevision
    const images = fileList.value.flatMap((file) => (file.raw ? [file.raw] : []))
    if (!images.length) return void ElMessage.warning('请上传答卷照片')
    if (!consent.value) return void ElMessage.warning('请先确认外部 AI 阅卷授权')
    gradingError.value = ''
    grading.value = true
    try {
      if (!uploadRequestKey.value) uploadRequestKey.value = createPaperGradeRequestKey()
      await fetchSubmitPaperGradeTask(current.paper.id, images, uploadRequestKey.value)
      ElMessage.success('答卷已保存，正在后台阅卷，可以切换页面或应用')
      if (submissionRevision !== loadRevision) return
      showUpload.value = false
      fileList.value = []
      consent.value = false
      activeTask.value = true
      taskRefresh.value++
      if (route.query.gradeId) {
        const query = { ...route.query }
        delete query.gradeId
        void router.replace({ query })
      }
    } catch (error) {
      if (submissionRevision !== loadRevision) return
      const message = error instanceof Error ? error.message : 'AI 阅卷失败，请稍后重试'
      taskRefresh.value++
      gradingError.value = `${message}。如果上传已完成，请先刷新后台阅卷任务，避免重复提交。`
    } finally {
      grading.value = false
    }
  }

  async function handleTaskCompleted(
    task: Api.Bigo.PaperGradeTask,
    userInitiated = false
  ): Promise<void> {
    if (!task.gradeId || locator.value?.paper.id !== task.paperId) return
    if (!userInitiated && task.gradeId < Number(locator.value?.paper.latestGrade?.gradeId || 0))
      return
    if (!userInitiated && route.query.gradeId && Number(route.query.gradeId) !== task.gradeId)
      return
    try {
      const revision = loadRevision
      await loadGradeDetail(task.gradeId)
      const current = locator.value
      if (
        revision !== loadRevision ||
        current?.paper.id !== task.paperId ||
        detail.value?.gradeId !== task.gradeId
      )
        return
      current.paper.latestGrade = {
        gradeId: detail.value.gradeId,
        earnedScore: detail.value.earnedScore,
        totalScore: detail.value.totalScore,
        percentage: detail.value.percentage,
        gradedAt: detail.value.gradedAt
      }
    } catch {
      ElMessage.warning('阅卷已完成，结果暂时加载失败，请重新载入查看')
    }
  }

  async function handleHistoryRegraded(result: Api.Bigo.PaperGradeResult): Promise<void> {
    const current = locator.value
    if (!current) return
    current.paper.latestGrade = {
      gradeId: result.gradeId,
      earnedScore: result.earnedScore,
      totalScore: result.totalScore,
      percentage: result.percentage,
      gradedAt: result.gradedAt
    }
    current.paper.gradeCount = Number(current.paper.gradeCount || 0) + 1
    await loadGradeDetail(result.gradeId)
  }

  async function regradeSavedAnswer(): Promise<void> {
    if (regradingSaved.value || activeTask.value) return
    const currentDetail = detail.value
    if (!currentDetail?.images.length) {
      return void ElMessage.warning('这次阅卷没有保存原答卷，请上传新答卷重新阅卷')
    }
    try {
      await ElMessageBox.confirm(
        '将再次把本次保存的原答卷和试卷内容发送给当前配置的外部 AI，并生成一条新的阅卷记录。旧记录不会被覆盖。',
        '使用原答卷重新阅卷',
        { type: 'warning', confirmButtonText: '开始重新阅卷', cancelButtonText: '取消' }
      )
    } catch {
      return
    }
    if (locator.value?.paper.id !== currentDetail.paperId || activeTask.value) return
    const submissionRevision = loadRevision
    regradingSaved.value = true
    try {
      await fetchSubmitPaperRegradeTask(currentDetail.gradeId)
      ElMessage.success('原答卷已进入后台阅卷，可稍后回来查看结果')
      if (submissionRevision !== loadRevision) return
      activeTask.value = true
      taskRefresh.value++
      if (route.query.gradeId) {
        const query = { ...route.query }
        delete query.gradeId
        void router.replace({ query })
      }
    } catch (error) {
      ElMessage.error(error instanceof Error ? error.message : '重新阅卷失败，请稍后重试')
    } finally {
      regradingSaved.value = false
    }
  }

  function goToPaperCenter(): void {
    void router.push({ name: 'UserPapers' })
  }

  async function downloadPaper(): Promise<void> {
    const paper = locator.value?.paper
    if (!paper) return
    downloading.value = true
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
      downloading.value = false
    }
  }

  async function deletePaper(): Promise<void> {
    const paper = locator.value?.paper
    if (!paper) return
    try {
      await ElMessageBox.confirm(
        `删除试卷“${paper.title}”？阅卷记录和已上传答卷也会一并删除。`,
        '删除试卷',
        { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' }
      )
    } catch {
      return
    }
    deleting.value = true
    try {
      await fetchDeletePaper(paper.id)
      ElMessage.success('试卷已删除')
      await router.replace({ name: 'UserPapers' })
    } finally {
      deleting.value = false
    }
  }

  watch(paperIdentity, loadPaper, { immediate: true })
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
  .heading-actions,
  .paper-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    justify-content: flex-end;

    .el-button {
      margin-left: 0;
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
    padding: 0;
  }
  .saved-result-loading,
  .upload-status {
    color: #64748b;
    font-size: 13px;
    line-height: 1.7;
  }
  .image-preview-actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
  }
  .image-placeholder {
    display: flex;
    min-height: 150px;
    align-items: center;
    justify-content: center;
    flex-direction: column;
    color: #64748b;
    background: #f8fafc;
    font-size: 12px;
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
      flex-direction: column;
      align-items: flex-start;
      padding: 16px;
      h1 {
        font-size: 20px;
      }
      p {
        font-size: 13px;
      }
    }
    .heading-actions,
    .paper-actions {
      width: 100%;
      justify-content: flex-start;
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
