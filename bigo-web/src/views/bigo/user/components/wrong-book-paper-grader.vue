<template>
  <ElDialog
    :model-value="modelValue"
    title="上传答卷 AI 阅卷"
    width="min(920px, 94vw)"
    destroy-on-close
    @update:model-value="emit('update:modelValue', $event)"
  >
    <ElAlert
      type="info"
      show-icon
      :closable="false"
      title="可选择任意错题本导出或邮件发送的试卷，按页码顺序上传作答照片。阅卷后会更新对应错题本的复习进度。"
    />

    <div v-loading="paperLoading" class="grade-form">
      <ElForm label-position="top">
        <ElFormItem label="对应试卷（上传后可自动识别）">
          <div class="paper-picker">
            <ElSelect
              v-model="selectedPaperId"
              filterable
              :disabled="grading"
              placeholder="请选择已导出的试卷"
            >
              <ElOption
                v-for="paper in papers"
                :key="paper.id"
                :label="paperLabel(paper)"
                :value="paper.id"
              />
            </ElSelect>
            <ElButton
              type="danger"
              plain
              :loading="deletingPaper"
              :disabled="!selectedPaperId || paperLoading || grading"
              @click="deleteSelectedPaper"
            >
              删除试卷
            </ElButton>
          </div>
          <p v-if="!paperLoading && !papers.length" class="form-hint">
            还没有可阅卷试卷，请先从错题本导出打印试卷。
          </p>
        </ElFormItem>

        <ElFormItem label="答卷照片">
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
            <div class="el-upload__text">点击或拖入答卷照片</div>
            <template #tip>
              <div class="el-upload__tip">
                按页码排序，最多 8 张，每张不超过 8MB；请包含印有条形码的试卷首页
              </div>
            </template>
          </ElUpload>
          <AnswerImagePreview :files="fileList" />
          <ElAlert
            v-if="barcodeFeedback"
            class="barcode-feedback"
            :type="barcodeFeedback.type"
            show-icon
            :closable="false"
            :title="barcodeFeedback.message"
          />
        </ElFormItem>

        <ElCheckbox v-model="consent" class="consent-box" :disabled="grading">
          我确认允许将试卷题目、参考答案和本次答卷照片发送到当前配置的外部 AI 服务进行阅卷
        </ElCheckbox>
      </ElForm>
      <PaperGradeProgress
        :active="grading"
        :image-count="fileList.length"
        :error-message="gradingError"
      />
    </div>

    <section v-if="result" class="grade-result">
      <div class="result-summary">
        <div class="score"
          ><strong>{{ formatScore(result.earnedScore) }}</strong
          ><span>/ {{ formatScore(result.totalScore) }} 分</span></div
        >
        <div>
          <div class="summary-tags">
            <ElTag type="success">得分率 {{ formatScore(result.percentage) }}%</ElTag>
            <ElTag effect="plain">试卷编号 {{ result.paperCode }}</ElTag>
          </div>
          <p>{{ result.summary }}</p>
        </div>
      </div>

      <div class="result-list">
        <article v-for="item in result.items" :key="item.questionId" class="result-item">
          <header>
            <strong>第 {{ item.index }} 题</strong>
            <div>
              <ElTag :type="item.correct ? 'success' : 'danger'" size="small">
                {{ item.correct ? '正确' : '需订正' }}
              </ElTag>
              <span
                >{{ formatScore(item.awardedScore) }} / {{ formatScore(item.maxScore) }} 分</span
              >
            </div>
          </header>
          <div class="question-title markdown-body" v-html="renderQuestionMarkdown(item.title)" />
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
              <dd class="markdown-body" v-html="renderQuestionMarkdown(item.feedback)" />
            </div>
          </dl>
          <footer>
            <span>识别置信度 {{ item.confidence }}%</span>
            <span v-if="item.confidence < 60">低置信度结果不会自动修改复习进度</span>
          </footer>
        </article>
      </div>
      <ElAlert
        type="warning"
        show-icon
        :closable="false"
        title="AI 阅卷可能受字迹、拍摄角度和图片清晰度影响，请人工核对低置信度结果。"
      />
    </section>

    <template #footer>
      <ElButton @click="emit('update:modelValue', false)">{{
        grading ? '收起弹窗' : '关闭'
      }}</ElButton>
      <ElButton
        type="primary"
        :loading="grading"
        :disabled="!selectedPaperId || !fileList.length || !consent"
        @click="submitGrade"
      >
        上传并开始阅卷
      </ElButton>
    </template>
  </ElDialog>
</template>

<script setup lang="ts">
  import {
    fetchDeleteWrongBookPaper,
    fetchGradeWrongBookPaperImages,
    fetchPaperByCode,
    fetchWrongBookPapers
  } from '@/api/bigo'
  import { UploadFilled } from '@element-plus/icons-vue'
  import type { UploadFile, UploadUserFile } from 'element-plus'
  import AnswerImagePreview from '@/components/business/answer-image-preview/index.vue'
  import PaperGradeProgress from '@/components/business/paper-grade-progress/index.vue'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'
  import { detectPaperCodeFromImages, findPaperByBarcode } from '@/utils/bigo/paper-barcode'
  import {
    loadWrongBookPaperOptions,
    selectInitialWrongBookPaperId,
    type WrongBookPaperOption
  } from '@/utils/bigo/wrong-book-paper'

  const props = defineProps<{
    modelValue: boolean
    books: Api.Bigo.WrongBook[]
    preferredPaperId?: number
  }>()
  const emit = defineEmits<{
    'update:modelValue': [value: boolean]
    graded: []
  }>()

  const papers = ref<WrongBookPaperOption[]>([])
  const selectedPaperId = ref<number>()
  const fileList = ref<UploadUserFile[]>([])
  const consent = ref(false)
  const paperLoading = ref(false)
  const deletingPaper = ref(false)
  const grading = ref(false)
  const gradingError = ref('')
  const result = ref<Api.Bigo.PaperGradeResult>()
  const barcodeFeedback = ref<{ type: 'success' | 'warning' | 'info'; message: string }>()
  let barcodeScanTimer: ReturnType<typeof setTimeout> | undefined
  let barcodeScanRevision = 0
  const selectedPaper = computed(() =>
    papers.value.find((paper) => paper.id === selectedPaperId.value)
  )

  function formatScore(value: number): string {
    const normalized = Number(value || 0)
    return Number.isInteger(normalized)
      ? String(normalized)
      : normalized.toFixed(2).replace(/0+$/, '').replace(/\.$/, '')
  }

  function paperLabel(paper: WrongBookPaperOption): string {
    const score = paper.hasConfiguredScores ? `${formatScore(paper.totalScore)} 分` : '100 分等权'
    const latest = paper.latestGrade ? ` · 最近 ${formatScore(paper.latestGrade.percentage)}%` : ''
    return `${paper.wrongBookName} · ${paper.paperCode} · ${paper.questionCount} 题 · ${score} · ${paper.createdAt}${latest}`
  }

  async function loadPapers(): Promise<void> {
    if (!props.books.length) return void (papers.value = [])
    paperLoading.value = true
    try {
      papers.value = await loadWrongBookPaperOptions(props.books, fetchWrongBookPapers)
      selectedPaperId.value = selectInitialWrongBookPaperId(papers.value, props.preferredPaperId)
    } finally {
      paperLoading.value = false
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
    result.value = undefined
    scheduleBarcodeScan(files)
  }

  function handleFileRemove(_file: UploadFile, files: UploadUserFile[]): void {
    fileList.value = files
    scheduleBarcodeScan(files)
  }

  function handleFileExceed(): void {
    ElMessage.warning('一次最多上传 8 张答卷图片')
  }

  function scheduleBarcodeScan(files: UploadUserFile[]): void {
    if (barcodeScanTimer) clearTimeout(barcodeScanTimer)
    const images = files.flatMap((file) => (file.raw ? [file.raw] : []))
    const revision = ++barcodeScanRevision
    if (!images.length) {
      barcodeFeedback.value = undefined
      return
    }
    barcodeFeedback.value = { type: 'info', message: '正在识别试卷条形码…' }
    barcodeScanTimer = setTimeout(async () => {
      const paperCode = await detectPaperCodeFromImages(images)
      if (revision !== barcodeScanRevision) return
      if (!paperCode) {
        barcodeFeedback.value = {
          type: 'info',
          message: '未识别到试卷条形码，请检查首页是否完整清晰，或手动选择对应试卷。'
        }
        return
      }
      let paper = findPaperByBarcode(papers.value, paperCode)
      if (!paper) {
        try {
          const located = await fetchPaperByCode(paperCode)
          const book = props.books.find((item) => item.id === located.sourceId)
          if (located.sourceType === 'wrong_book' && book) {
            paper = {
              ...located.paper,
              wrongBookId: book.id,
              wrongBookName: book.name
            }
            papers.value = [paper, ...papers.value]
          }
        } catch {
          // The status below provides a focused barcode lookup message.
        }
      }
      if (revision !== barcodeScanRevision) return
      if (!paper) {
        barcodeFeedback.value = {
          type: 'warning',
          message: `已识别试卷编号 ${paperCode}，但当前账号下未找到对应试卷，请手动确认。`
        }
        return
      }
      selectedPaperId.value = paper.id
      barcodeFeedback.value = {
        type: 'success',
        message: `已通过条形码自动定位：${paper.wrongBookName} · ${paper.paperCode}`
      }
    }, 160)
  }

  async function deleteSelectedPaper(): Promise<void> {
    const paper = selectedPaper.value
    if (!paper) return
    try {
      await ElMessageBox.confirm(
        `删除试卷“${paper?.paperCode || selectedPaperId.value}”及其历史阅卷结果？`,
        '删除试卷',
        { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' }
      )
    } catch {
      return
    }
    deletingPaper.value = true
    try {
      await fetchDeleteWrongBookPaper(paper.wrongBookId, paper.id)
      if (result.value?.paperId === paper.id) result.value = undefined
      ElMessage.success('试卷已删除')
      await loadPapers()
    } finally {
      deletingPaper.value = false
    }
  }

  async function submitGrade(): Promise<void> {
    const paper = selectedPaper.value
    if (!paper) return
    const images = fileList.value.flatMap((file) => (file.raw ? [file.raw] : []))
    if (!images.length) return void ElMessage.warning('请上传答卷照片')
    if (!consent.value) return void ElMessage.warning('请先确认外部 AI 阅卷授权')
    gradingError.value = ''
    result.value = undefined
    grading.value = true
    try {
      result.value = await fetchGradeWrongBookPaperImages(paper.wrongBookId, paper.id, images)
      ElMessage.success('AI 阅卷完成，复习进度已按可信结果更新')
      await loadPapers()
      emit('graded')
    } catch (error) {
      const message = error instanceof Error ? error.message : 'AI 阅卷失败，请稍后重试'
      gradingError.value = `${message}。请先检查“阅卷记录”是否已有结果；没有新增记录时再重试。`
    } finally {
      grading.value = false
    }
  }

  watch(
    [() => props.modelValue, () => props.books.map((book) => book.id).join(',')],
    ([visible]) => {
      if (!visible) return
      fileList.value = []
      if (barcodeScanTimer) clearTimeout(barcodeScanTimer)
      barcodeScanRevision++
      barcodeFeedback.value = undefined
      gradingError.value = ''
      consent.value = false
      result.value = undefined
      void loadPapers()
    }
  )
</script>

<style lang="scss" scoped>
  .grade-form {
    padding-top: 18px;
  }
  .form-hint,
  .el-upload__tip {
    margin: 6px 0 0;
    font-size: 12px;
    color: #64748b;
  }
  .paper-picker {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 10px;
    width: 100%;
    .el-select {
      width: 100%;
    }
  }
  .answer-upload,
  .answer-upload :deep(.el-upload),
  .answer-upload :deep(.el-upload-dragger) {
    width: 100%;
  }
  .barcode-feedback {
    width: 100%;
    margin-top: 10px;
  }
  .answer-upload :deep(.el-upload-dragger) {
    padding: 24px;
  }
  .upload-icon {
    margin-bottom: 8px;
    font-size: 28px;
    color: #2563eb;
  }
  .consent-box {
    height: auto;
    white-space: normal;
  }
  .grade-result {
    padding-top: 20px;
    margin-top: 20px;
    border-top: 1px solid #e5e7eb;
  }
  .result-summary {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: 18px;
    align-items: center;
    padding: 16px;
    margin-bottom: 14px;
    background: #f8fafc;
    border-radius: 12px;
    p {
      margin: 8px 0 0;
      color: #475569;
    }
  }
  .score {
    min-width: 130px;
    strong {
      font-size: 34px;
      color: #0f172a;
    }
    span {
      margin-left: 5px;
      color: #64748b;
    }
  }
  .summary-tags {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .result-list {
    display: grid;
    gap: 10px;
    max-height: 420px;
    padding-right: 4px;
    margin-bottom: 14px;
    overflow: auto;
  }
  .result-item {
    padding: 14px;
    border: 1px solid #e5e7eb;
    border-radius: 10px;
    header,
    header > div,
    footer {
      display: flex;
      gap: 10px;
      align-items: center;
      justify-content: space-between;
    }
    .question-title {
      margin: 9px 0;
      color: #334155;
    }
    dl {
      display: grid;
      gap: 6px;
      margin: 0;
    }
    dl > div {
      display: grid;
      grid-template-columns: 72px 1fr;
      gap: 8px;
    }
    dt {
      color: #64748b;
    }
    dd {
      margin: 0;
      white-space: pre-wrap;
    }
    footer {
      padding-top: 9px;
      margin-top: 9px;
      font-size: 12px;
      color: #94a3b8;
      border-top: 1px solid #f1f5f9;
    }
  }
  @media (max-width: 640px) {
    .paper-picker {
      grid-template-columns: 1fr;
    }
    .result-summary {
      grid-template-columns: 1fr;
    }
    .result-item header,
    .result-item footer {
      align-items: flex-start;
      flex-direction: column;
    }
  }
</style>
