<template>
  <div class="import-page">
    <section class="import-shell">
      <div class="import-header">
        <div>
          <span class="eyebrow">
            <ElIcon><Upload /></ElIcon>
            题库导入
          </span>
          <h2>导入题目</h2>
          <p>选择题库后，可使用普通文件导入，或通过 AI 从题目/答案材料中解析出结构化题目。</p>
        </div>
        <ElButton @click="loadBanks">
          <ElIcon><Refresh /></ElIcon>
          刷新题库
        </ElButton>
      </div>

      <ElForm label-width="84px" class="bank-selector">
        <ElFormItem label="题库">
          <ElSelect
            v-model="selectedBankId"
            class="bank-select"
            placeholder="请选择题库"
            filterable
          >
            <ElOption v-for="item in banks" :key="item.id" :label="item.name" :value="item.id" />
          </ElSelect>
        </ElFormItem>
      </ElForm>

      <ElTabs v-model="activeMode" class="import-tabs">
        <ElTabPane label="AI 导入" name="ai">
          <div class="ai-import-grid">
            <div
              class="upload-panel paste-upload-zone is-required"
              :class="{ 'is-paste-active': activePasteTarget === 'question' }"
              tabindex="0"
              @click="setPasteTarget('question')"
              @focus="setPasteTarget('question')"
              @paste="onPasteUpload($event, 'question')"
            >
              <div class="panel-title">
                <ElIcon class="panel-icon"><DocumentChecked /></ElIcon>
                <div>
                  <strong>题目上传</strong>
                  <p>可上传或粘贴多页图片/文本文件，系统会按顺序分批并带相邻页上下文解析。</p>
                </div>
                <ElTag size="small" effect="plain"
                  >{{ questionFileList.length }}/{{ aiUploadLimit }}</ElTag
                >
              </div>

              <ElUpload
                ref="questionUploadRef"
                drag
                multiple
                :auto-upload="false"
                :show-file-list="true"
                :file-list="questionFileList"
                :limit="aiUploadLimit"
                :on-change="onQuestionFilesChange"
                :on-remove="onQuestionFilesRemove"
                :on-exceed="onFileExceed"
                :accept="aiAccept"
              >
                <ElIcon class="el-icon--upload"><UploadFilled /></ElIcon>
                <div class="el-upload__text">拖拽题目文件/图片到此处，或 <em>点击选择</em></div>
                <template #tip>
                  <div class="el-upload__tip"
                    >推荐 png/jpg/webp 或 txt/md；请按页码顺序上传，跨页选项会结合相邻页识别</div
                  >
                </template>
              </ElUpload>
            </div>

            <div
              class="upload-panel paste-upload-zone"
              :class="{ 'is-paste-active': activePasteTarget === 'answer' }"
              tabindex="0"
              @click="setPasteTarget('answer')"
              @focus="setPasteTarget('answer')"
              @paste="onPasteUpload($event, 'answer')"
            >
              <div class="panel-title">
                <ElIcon class="panel-icon"><Key /></ElIcon>
                <div>
                  <strong>答案上传（可空）</strong>
                  <p>可上传或粘贴多页答案、解析或参考资料，AI 会按上传顺序尝试与题目材料对齐。</p>
                </div>
                <ElTag size="small" effect="plain"
                  >{{ answerFileList.length }}/{{ aiUploadLimit }}</ElTag
                >
              </div>

              <ElUpload
                ref="answerUploadRef"
                drag
                multiple
                :auto-upload="false"
                :show-file-list="true"
                :file-list="answerFileList"
                :limit="aiUploadLimit"
                :on-change="onAnswerFilesChange"
                :on-remove="onAnswerFilesRemove"
                :on-exceed="onFileExceed"
                :accept="aiAccept"
              >
                <ElIcon class="el-icon--upload"><UploadFilled /></ElIcon>
                <div class="el-upload__text">拖拽答案文件/图片到此处，或 <em>点击选择</em></div>
                <template #tip>
                  <div class="el-upload__tip">答案材料可不传；上传后可提高答案和解析补全率</div>
                </template>
              </ElUpload>
            </div>
          </div>

          <div class="action-row">
            <ElButton type="primary" size="large" :loading="aiParsing" @click="submitAiParse">
              <ElIcon><MagicStick /></ElIcon>
              AI 解析并核对
            </ElButton>
            <ElButton @click="clearAiFiles">清空上传</ElButton>
          </div>
        </ElTabPane>

        <ElTabPane label="普通导入" name="normal">
          <div class="upload-panel normal-panel">
            <div class="panel-title">
              <ElIcon class="panel-icon"><Files /></ElIcon>
              <div>
                <strong>从文档导入</strong>
                <p
                  >默认解析考试宝模板：编号题干、A/B/C/D 选项、答案：X。也兼容题目管理导出的
                  JSON/Markdown。</p
                >
              </div>
            </div>

            <ElUpload
              ref="uploadRef"
              drag
              multiple
              :auto-upload="false"
              :show-file-list="true"
              :file-list="normalFileList"
              :limit="normalUploadLimit"
              :on-change="onFileChange"
              :on-remove="onFileRemove"
              :on-exceed="onNormalFileExceed"
              accept=".docx,.pdf,.txt,.json,.md,.markdown"
            >
              <ElIcon class="el-icon--upload"><UploadFilled /></ElIcon>
              <div class="el-upload__text">拖拽文件到此处，或 <em>点击选择</em></div>
              <template #tip>
                <div class="el-upload__tip">
                  支持 docx/pdf/txt/json/md，可一次选择多个文件；扫描版 PDF 建议转图片后使用 AI 导入
                </div>
              </template>
            </ElUpload>

            <div class="action-row">
              <ElButton type="primary" :loading="uploading" @click="submitImport">
                <ElIcon><Upload /></ElIcon>
                开始导入
              </ElButton>
            </div>
          </div>
        </ElTabPane>
      </ElTabs>

      <ElAlert
        v-if="importResult"
        type="success"
        :closable="false"
        show-icon
        class="mt-4"
        :title="importResultTitle"
      />

      <ElCard v-if="importResult?.failureReasons?.length" class="mt-4" shadow="never">
        <template #header>失败明细</template>
        <ElTag
          v-for="(item, index) in importResult.failureReasons"
          :key="index"
          type="danger"
          class="mr-2 mb-2"
        >
          {{ item }}
        </ElTag>
      </ElCard>
    </section>

    <ElDialog
      v-model="reviewVisible"
      fullscreen
      destroy-on-close
      class="ai-review-dialog"
      title="AI 导入核对"
    >
      <div class="review-page">
        <div class="review-toolbar">
          <div class="review-summary">
            <strong>{{ reviewQuestions.length }}</strong>
            <span>待核对题目</span>
            <ElTag type="info" effect="plain">单选 {{ reviewStats.single }}</ElTag>
            <ElTag type="info" effect="plain">多选 {{ reviewStats.multi }}</ElTag>
            <ElTag type="info" effect="plain">判断 {{ reviewStats.judge }}</ElTag>
            <ElTag type="info" effect="plain">填空 {{ reviewStats.blank }}</ElTag>
            <ElTag type="info" effect="plain">问答 {{ reviewStats.open }}</ElTag>
          </div>

          <div class="review-actions">
            <ElInput
              v-model.trim="reviewKeyword"
              class="review-search"
              clearable
              placeholder="查询题干/答案/解析"
            />
            <ElSelect v-model="reviewTypeFilter" class="review-type-filter">
              <ElOption label="全部题型" value="all" />
              <ElOption label="单选题" value="single" />
              <ElOption label="多选题" value="multi" />
              <ElOption label="判断题" value="judge" />
              <ElOption label="填空题" value="blank" />
              <ElOption label="问答题" value="open" />
            </ElSelect>
            <ElButton @click="addReviewQuestion">
              <ElIcon><Plus /></ElIcon>
              新增题目
            </ElButton>
            <ElButton type="primary" :loading="aiSaving" @click="submitAiConfirm">
              <ElIcon><Checked /></ElIcon>
              插入题库
            </ElButton>
          </div>
        </div>

        <ElAlert
          v-if="aiWarnings.length"
          type="warning"
          :closable="false"
          show-icon
          class="mb-3"
          :title="aiWarnings.join('；')"
        />

        <ElTable
          :data="filteredReviewQuestions"
          border
          height="calc(100vh - 260px)"
          class="review-table"
        >
          <ElTableColumn type="index" width="54" label="#" />
          <ElTableColumn label="题干" min-width="320">
            <template #default="scope">
              <ElInput
                v-model.trim="scope.row.title"
                type="textarea"
                autosize
                placeholder="请输入题干"
              />
            </template>
          </ElTableColumn>
          <ElTableColumn label="题型" width="130">
            <template #default="scope">
              <ElSelect v-model="scope.row.type" @change="handleDraftTypeChange(scope.row)">
                <ElOption label="单选" value="single" />
                <ElOption label="多选" value="multi" />
                <ElOption label="判断" value="judge" />
                <ElOption label="填空" value="blank" />
                <ElOption label="问答" value="open" />
              </ElSelect>
            </template>
          </ElTableColumn>
          <ElTableColumn label="选项" min-width="260">
            <template #default="scope">
              <ElInput
                v-model="scope.row.optionsText"
                type="textarea"
                :autosize="{ minRows: 2, maxRows: 6 }"
                :disabled="isTextAnswerType(scope.row.type)"
                :placeholder="
                  isTextAnswerType(scope.row.type)
                    ? '该题型无需选项'
                    : '每行一个选项，不需要 A/B 前缀'
                "
              />
            </template>
          </ElTableColumn>
          <ElTableColumn label="答案" width="170">
            <template #default="scope">
              <ElInput
                v-model.trim="scope.row.answer"
                :placeholder="answerPlaceholder(scope.row.type)"
              />
            </template>
          </ElTableColumn>
          <ElTableColumn label="解析" min-width="260">
            <template #default="scope">
              <ElInput
                v-model.trim="scope.row.analysis"
                type="textarea"
                :autosize="{ minRows: 2, maxRows: 6 }"
                placeholder="可空"
              />
            </template>
          </ElTableColumn>
          <ElTableColumn label="操作" width="90" fixed="right">
            <template #default="scope">
              <ElButton link type="danger" @click="removeReviewQuestion(scope.row)">删除</ElButton>
            </template>
          </ElTableColumn>
        </ElTable>
      </div>

      <template #footer>
        <ElButton @click="reviewVisible = false">关闭</ElButton>
        <ElButton type="primary" :loading="aiSaving" @click="submitAiConfirm">
          <ElIcon><Checked /></ElIcon>
          插入题库
        </ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
  import {
    fetchAiParseQuestions,
    fetchBankList,
    fetchConfirmAiImportQuestions,
    fetchImportQuestions
  } from '@/api/bigo'
  import { genFileId } from 'element-plus'
  import type {
    UploadFile,
    UploadFiles,
    UploadInstance,
    UploadRawFile,
    UploadUserFile
  } from 'element-plus'
  import {
    Checked,
    DocumentChecked,
    Files,
    Key,
    MagicStick,
    Plus,
    Refresh,
    Upload,
    UploadFilled
  } from '@element-plus/icons-vue'

  defineOptions({ name: 'BigoUserImport' })

  type ImportMode = 'ai' | 'normal'
  type PasteUploadTarget = 'question' | 'answer'
  type ReviewTypeFilter = 'all' | 'single' | 'multi' | 'judge' | 'blank' | 'open'

  interface ReviewQuestion extends Api.Bigo.AIImportQuestionDraft {
    optionsText: string
  }

  interface NormalImportSummary {
    totalFiles: number
    failedFiles: number
  }

  const route = useRoute()
  const activeMode = ref<ImportMode>('ai')
  const banks = ref<Api.Bigo.BankItem[]>([])
  const selectedBankId = ref<number | undefined>()
  const uploading = ref(false)
  const importResult = ref<Api.Bigo.ImportResult>()
  const normalImportSummary = ref<NormalImportSummary | null>(null)
  const normalUploadLimit = 30
  const normalFileList = ref<UploadUserFile[]>([])
  const uploadRef = ref<UploadInstance>()

  const aiAccept = '.txt,.md,.png,.jpg,.jpeg,.webp,.pdf,.doc,.docx'
  const aiUploadLimit = 80
  const aiParsing = ref(false)
  const aiSaving = ref(false)
  const questionUploadRef = ref<UploadInstance>()
  const answerUploadRef = ref<UploadInstance>()
  const questionFileList = ref<UploadUserFile[]>([])
  const answerFileList = ref<UploadUserFile[]>([])
  const activePasteTarget = ref<PasteUploadTarget>('question')
  const reviewVisible = ref(false)
  const reviewQuestions = ref<ReviewQuestion[]>([])
  const reviewKeyword = ref('')
  const reviewTypeFilter = ref<ReviewTypeFilter>('all')
  const aiWarnings = ref<string[]>([])

  const reviewStats = computed(() => {
    return {
      single: reviewQuestions.value.filter((item) => normalizeType(item.type) === 'single').length,
      multi: reviewQuestions.value.filter((item) => normalizeType(item.type) === 'multi').length,
      judge: reviewQuestions.value.filter((item) => normalizeType(item.type) === 'judge').length,
      blank: reviewQuestions.value.filter((item) => normalizeType(item.type) === 'blank').length,
      open: reviewQuestions.value.filter((item) => normalizeType(item.type) === 'open').length
    }
  })

  const filteredReviewQuestions = computed(() => {
    let list = [...reviewQuestions.value]
    if (reviewTypeFilter.value !== 'all') {
      list = list.filter((item) => normalizeType(item.type) === reviewTypeFilter.value)
    }

    const keyword = reviewKeyword.value.trim().toLowerCase()
    if (keyword) {
      list = list.filter((item) => {
        return [item.title, item.answer, item.analysis].some((value) =>
          String(value || '')
            .toLowerCase()
            .includes(keyword)
        )
      })
    }
    return list
  })

  const importResultTitle = computed(() => {
    if (!importResult.value) return ''

    const base =
      `识别 ${importResult.value.detectedCount} 条，` +
      `成功 ${importResult.value.importedCount} 条，` +
      `失败 ${importResult.value.failedCount} 条`

    if (!normalImportSummary.value) {
      return base
    }

    const failedFileText =
      normalImportSummary.value.failedFiles > 0
        ? `，失败文件 ${normalImportSummary.value.failedFiles} 个`
        : ''
    return `处理 ${normalImportSummary.value.totalFiles} 个文件，${base}${failedFileText}`
  })

  const loadBanks = async () => {
    banks.value = await fetchBankList('all')
    if (!selectedBankId.value && banks.value.length > 0) {
      selectedBankId.value = banks.value[0].id
    }
  }

  const onFileChange = (_file: UploadFile, files: UploadFiles) => {
    normalFileList.value = files
  }

  const onFileRemove = (_file: UploadFile, files: UploadFiles) => {
    normalFileList.value = files
  }

  const onNormalFileExceed = () => {
    ElMessage.warning(`普通导入最多一次选择 ${normalUploadLimit} 个文件`)
  }

  const submitImport = async () => {
    if (!selectedBankId.value) {
      ElMessage.warning('请先选择题库')
      return
    }
    const files = getRawFiles(normalFileList.value)
    if (files.length === 0) {
      ElMessage.warning('请先选择文件')
      return
    }

    uploading.value = true
    try {
      let detectedCount = 0
      let importedCount = 0
      let failedCount = 0
      let failedFiles = 0
      const failureReasons: string[] = []

      importResult.value = undefined
      normalImportSummary.value = {
        totalFiles: files.length,
        failedFiles: 0
      }

      for (const file of files) {
        try {
          const result = await fetchImportQuestions(selectedBankId.value, file, false)
          detectedCount += result.detectedCount || 0
          importedCount += result.importedCount || 0
          failedCount += result.failedCount || 0
          const resultReasons = result.failureReasons || []
          resultReasons.forEach((reason) => {
            if (reason?.trim()) {
              failureReasons.push(`${file.name}: ${reason}`)
            }
          })
        } catch (error) {
          failedFiles += 1
          failureReasons.push(`${file.name}: ${getErrorMessage(error)}`)
        }
      }

      normalImportSummary.value = {
        totalFiles: files.length,
        failedFiles
      }
      importResult.value = {
        detectedCount,
        importedCount,
        failedCount,
        failureReasons
      }

      if (importedCount > 0) {
        uploadRef.value?.clearFiles()
        normalFileList.value = []
      }

      if (failedCount > 0 || failedFiles > 0) {
        ElMessage.warning('导入完成，但存在失败项，请查看失败明细')
      } else {
        ElMessage.success('导入完成')
      }
    } finally {
      uploading.value = false
    }
  }

  const onQuestionFilesChange = (_file: UploadFile, files: UploadFiles) => {
    questionFileList.value = files
  }

  const onQuestionFilesRemove = (_file: UploadFile, files: UploadFiles) => {
    questionFileList.value = files
  }

  const onAnswerFilesChange = (_file: UploadFile, files: UploadFiles) => {
    answerFileList.value = files
  }

  const onAnswerFilesRemove = (_file: UploadFile, files: UploadFiles) => {
    answerFileList.value = files
  }

  const onFileExceed = () => {
    ElMessage.warning(`最多一次上传 ${aiUploadLimit} 个文件，请按页码顺序保留连续页面`)
  }

  const setPasteTarget = (target: PasteUploadTarget) => {
    activePasteTarget.value = target
  }

  const onPasteUpload = (event: ClipboardEvent, target: PasteUploadTarget) => {
    const files = getClipboardImageFiles(event)
    if (files.length === 0) {
      return
    }

    event.preventDefault()
    appendPastedImages(target, files)
  }

  const onGlobalPasteUpload = (event: ClipboardEvent) => {
    if (event.defaultPrevented || activeMode.value !== 'ai' || reviewVisible.value) {
      return
    }
    if (isEditableTarget(event.target)) {
      return
    }

    const files = getClipboardImageFiles(event)
    if (files.length === 0) {
      return
    }

    event.preventDefault()
    appendPastedImages(activePasteTarget.value, files)
  }

  const getClipboardImageFiles = (event: ClipboardEvent) => {
    const clipboardData = event.clipboardData
    if (!clipboardData) {
      return []
    }

    const files: File[] = []
    Array.from(clipboardData.items || []).forEach((item, index) => {
      if (item.kind !== 'file' || !item.type.startsWith('image/')) {
        return
      }

      const file = item.getAsFile()
      if (file) {
        files.push(renamePastedImage(file, index))
      }
    })

    if (files.length > 0) {
      return files
    }

    return Array.from(clipboardData.files || [])
      .filter((file) => file.type.startsWith('image/'))
      .map((file, index) => renamePastedImage(file, index))
  }

  const appendPastedImages = (target: PasteUploadTarget, files: File[]) => {
    const fileList = target === 'question' ? questionFileList : answerFileList
    const remaining = aiUploadLimit - fileList.value.length
    if (remaining <= 0) {
      onFileExceed()
      return
    }

    const acceptedFiles = files.slice(0, remaining)
    const uploadFiles = acceptedFiles.map((file) => {
      const raw = file as UploadRawFile
      raw.uid = genFileId()
      return {
        name: raw.name,
        size: raw.size,
        status: 'ready',
        uid: raw.uid,
        raw
      } satisfies UploadUserFile
    })

    fileList.value = [...fileList.value, ...uploadFiles]
    ElMessage.success(
      `${target === 'question' ? '题目' : '答案'}已粘贴 ${acceptedFiles.length} 张图片`
    )

    if (files.length > acceptedFiles.length) {
      onFileExceed()
    }
  }

  const renamePastedImage = (file: File, index: number) => {
    const extension = getImageExtension(file.type)
    const targetName = `pasted-image-${Date.now()}-${index + 1}.${extension}`
    return new File([file], targetName, {
      type: file.type || 'image/png',
      lastModified: Date.now()
    })
  }

  const getImageExtension = (mimeType: string) => {
    if (mimeType === 'image/jpeg') {
      return 'jpg'
    }
    if (mimeType === 'image/webp') {
      return 'webp'
    }
    if (mimeType === 'image/gif') {
      return 'gif'
    }
    return 'png'
  }

  const isEditableTarget = (target: EventTarget | null) => {
    if (!(target instanceof HTMLElement)) {
      return false
    }
    return Boolean(
      target.closest('input, textarea, [contenteditable="true"], .el-input, .el-textarea')
    )
  }

  const clearAiFiles = () => {
    questionUploadRef.value?.clearFiles()
    answerUploadRef.value?.clearFiles()
    questionFileList.value = []
    answerFileList.value = []
  }

  const submitAiParse = async () => {
    if (!selectedBankId.value) {
      ElMessage.warning('请先选择题库')
      return
    }

    const questionFiles = getRawFiles(questionFileList.value)
    const answerFiles = getRawFiles(answerFileList.value)
    if (questionFiles.length === 0) {
      ElMessage.warning('请先上传题目文件或图片')
      return
    }

    aiParsing.value = true
    try {
      const result = await fetchAiParseQuestions(selectedBankId.value, questionFiles, answerFiles)
      aiWarnings.value = result.warnings || []
      reviewQuestions.value = (result.questions || []).map((item, index) =>
        toReviewQuestion(item, index)
      )

      if (reviewQuestions.value.length === 0) {
        ElMessage.warning('AI 未识别到可核对题目')
        return
      }

      reviewVisible.value = true
      importResult.value = undefined
    } finally {
      aiParsing.value = false
    }
  }

  const submitAiConfirm = async () => {
    if (!selectedBankId.value) {
      ElMessage.warning('请先选择题库')
      return
    }

    const questions = buildConfirmQuestions()
    if (questions.length === 0) {
      ElMessage.warning('没有可导入题目')
      return
    }

    const invalidMessage = validateQuestions(questions)
    if (invalidMessage) {
      ElMessage.error(invalidMessage)
      return
    }

    aiSaving.value = true
    try {
      importResult.value = await fetchConfirmAiImportQuestions(selectedBankId.value, questions)
      normalImportSummary.value = null
      reviewVisible.value = false
      clearAiFiles()
      await loadBanks()
    } finally {
      aiSaving.value = false
    }
  }

  const getRawFiles = (files: UploadUserFile[]): File[] => {
    return files
      .map((file) => file.raw)
      .filter(Boolean)
      .map((file) => file as File)
  }

  const getErrorMessage = (error: unknown) => {
    if (error instanceof Error) {
      return error.message
    }
    return String(error || '导入失败')
  }

  const toReviewQuestion = (
    item: Api.Bigo.AIImportQuestionDraft,
    index: number
  ): ReviewQuestion => {
    const type = normalizeType(item.type)
    const options = isTextAnswerType(type) ? [] : item.options || []
    return {
      tempId: item.tempId || `local-${Date.now()}-${index}`,
      title: item.title || '',
      type,
      options,
      answer: item.answer || '',
      analysis: item.analysis || '',
      subQuestions: item.subQuestions || [],
      optionsText: options.join('\n')
    }
  }

  const addReviewQuestion = () => {
    reviewQuestions.value.push({
      tempId: `manual-${Date.now()}`,
      title: '',
      type: 'single',
      options: [],
      optionsText: '',
      answer: '',
      analysis: ''
    })
  }

  const removeReviewQuestion = (question: ReviewQuestion) => {
    const index = reviewQuestions.value.indexOf(question)
    if (index >= 0) {
      reviewQuestions.value.splice(index, 1)
    }
  }

  const handleDraftTypeChange = (question: ReviewQuestion) => {
    const type = normalizeType(question.type)
    question.type = type
    if (isTextAnswerType(type)) {
      question.optionsText = ''
      return
    }
    if (type === 'judge') {
      question.optionsText = '正确\n错误'
      if (!question.answer) {
        question.answer = 'A'
      }
    }
  }

  const buildConfirmQuestions = (): Api.Bigo.AIImportQuestionDraft[] => {
    return reviewQuestions.value.map((item) => {
      const type = normalizeType(item.type)
      return {
        tempId: item.tempId,
        title: item.title.trim(),
        type,
        options: isTextAnswerType(type) ? [] : splitOptions(item.optionsText),
        answer: item.answer?.trim() || '',
        analysis: item.analysis?.trim() || '',
        subQuestions: type === 'open' ? item.subQuestions || [] : []
      }
    })
  }

  const validateQuestions = (questions: Api.Bigo.AIImportQuestionDraft[]) => {
    for (const [index, question] of questions.entries()) {
      if (!question.title) {
        return `第 ${index + 1} 题缺少题干`
      }
      const type = normalizeType(question.type)
      if (!isTextAnswerType(type) && (question.options || []).length < 2) {
        return `第 ${index + 1} 题至少需要 2 个选项`
      }
    }
    return ''
  }

  const normalizeType = (type: string | undefined): ReviewTypeFilter => {
    const value = String(type || '')
      .trim()
      .toLowerCase()
    if (
      ['multi', 'multiple', 'multiple_choice', 'multiple-choice', '多选', '多选题'].includes(value)
    ) {
      return 'multi'
    }
    if (['judge', 'boolean', 'true_false', 'judgement', '判断', '判断题'].includes(value)) {
      return 'judge'
    }
    if (['blank', 'fill', 'fill_blank', 'fill-in-the-blank', '填空', '填空题'].includes(value)) {
      return 'blank'
    }
    if (
      [
        'open',
        'qa',
        'essay',
        'short_answer',
        'short-answer',
        '问答',
        '问答题',
        '开放题',
        '简答',
        '简答题'
      ].includes(value)
    ) {
      return 'open'
    }
    return 'single'
  }

  const isTextAnswerType = (type: string | undefined) => {
    const normalized = normalizeType(type)
    return normalized === 'blank' || normalized === 'open'
  }

  const splitOptions = (value: string) => {
    return value
      .split(/\r?\n/)
      .map((item) =>
        item
          .trim()
          .replace(/^[A-Ha-h][\.、:：\s]+/, '')
          .trim()
      )
      .filter(Boolean)
  }

  const answerPlaceholder = (type: string | undefined) => {
    const normalized = normalizeType(type)
    if (normalized === 'multi') {
      return '如：A,B'
    }
    if (normalized === 'judge') {
      return 'A 或 B'
    }
    if (normalized === 'blank') {
      return '填空答案'
    }
    if (normalized === 'open') {
      return '参考答案，供 AI 判分参考'
    }
    return '如：A'
  }

  onMounted(async () => {
    window.addEventListener('paste', onGlobalPasteUpload)
    await loadBanks()
    const queryBankId = Number(route.query.bankId || 0)
    if (queryBankId > 0) {
      selectedBankId.value = queryBankId
    }
  })

  onBeforeUnmount(() => {
    window.removeEventListener('paste', onGlobalPasteUpload)
  })
</script>

<style scoped>
  .import-page {
    min-height: calc(100vh - 120px);
    padding: 18px;
    background:
      linear-gradient(180deg, rgba(239, 246, 255, 0.8) 0%, rgba(255, 255, 255, 0) 260px),
      var(--art-main-bg-color);
  }

  .import-shell {
    padding: 20px;
    background: var(--el-bg-color);
    border: 1px solid rgba(148, 163, 184, 0.2);
    border-radius: 8px;
  }

  .import-header {
    display: flex;
    gap: 16px;
    align-items: flex-start;
    justify-content: space-between;
    margin-bottom: 18px;
  }

  .eyebrow {
    display: inline-flex;
    gap: 8px;
    align-items: center;
    padding: 5px 9px;
    font-size: 12px;
    font-weight: 700;
    color: #2563eb;
    background: #eff6ff;
    border-radius: 999px;
  }

  .import-header h2 {
    margin: 12px 0 6px;
    font-size: 26px;
    font-weight: 800;
    color: #0f172a;
  }

  .import-header p {
    max-width: 720px;
    margin: 0;
    font-size: 14px;
    line-height: 1.7;
    color: #64748b;
  }

  .bank-selector {
    max-width: 560px;
    margin-bottom: 8px;
  }

  .bank-select {
    width: min(420px, 100%);
  }

  .import-tabs {
    margin-top: 8px;
  }

  .ai-import-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 16px;
  }

  .upload-panel {
    padding: 16px;
    background: #f8fafc;
    border: 1px solid rgba(148, 163, 184, 0.2);
    border-radius: 8px;
  }

  .upload-panel.is-required {
    background: #f8fbff;
    border-color: rgba(37, 99, 235, 0.22);
  }

  .paste-upload-zone {
    outline: none;
    transition:
      border-color 0.2s ease,
      box-shadow 0.2s ease,
      background-color 0.2s ease;
  }

  .paste-upload-zone.is-paste-active {
    border-color: rgba(37, 99, 235, 0.58);
    box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.08);
  }

  .normal-panel {
    max-width: 720px;
  }

  .panel-title {
    display: flex;
    gap: 12px;
    align-items: flex-start;
    margin-bottom: 14px;
  }

  .panel-title :deep(.el-tag) {
    flex: 0 0 auto;
    margin-left: auto;
    border-color: rgba(37, 99, 235, 0.18);
  }

  .panel-title > div {
    min-width: 0;
  }

  .panel-title > span {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 38px;
    height: 38px;
    font-size: 20px;
    color: #2563eb;
    background: #dbeafe;
    border-radius: 8px;
  }

  .panel-title strong {
    display: block;
    font-size: 15px;
    color: #0f172a;
  }

  .panel-title p {
    margin: 4px 0 0;
    font-size: 13px;
    line-height: 1.6;
    color: #64748b;
  }

  .action-row {
    display: flex;
    gap: 10px;
    align-items: center;
    justify-content: flex-end;
    margin-top: 16px;
  }

  .action-row span {
    margin-right: 4px;
  }

  .review-page {
    display: flex;
    flex-direction: column;
    height: calc(100vh - 118px);
  }

  .review-toolbar {
    display: flex;
    gap: 12px;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 12px;
  }

  .review-summary,
  .review-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
  }

  .review-summary strong {
    font-size: 24px;
    color: #0f172a;
  }

  .review-summary span {
    margin-right: 6px;
    color: #64748b;
  }

  .review-search {
    width: 240px;
  }

  .review-type-filter {
    width: 132px;
  }

  .review-table {
    flex: 1;
  }

  .review-table :deep(.el-textarea__inner),
  .review-table :deep(.el-input__wrapper) {
    box-shadow: 0 0 0 1px #e2e8f0 inset;
  }

  @media (max-width: 992px) {
    .ai-import-grid {
      grid-template-columns: 1fr;
    }

    .import-header,
    .review-toolbar {
      align-items: stretch;
      flex-direction: column;
    }

    .review-search,
    .review-type-filter {
      width: 100%;
    }
  }

  @media (max-width: 640px) {
    .import-page {
      padding: 12px;
    }

    .import-shell,
    .upload-panel {
      padding: 14px;
    }

    .import-header h2 {
      font-size: 23px;
    }

    .bank-selector :deep(.el-form-item) {
      display: block;
    }

    .bank-selector :deep(.el-form-item__label) {
      width: 100% !important;
      justify-content: flex-start;
    }

    .bank-selector :deep(.el-form-item__content) {
      margin-left: 0 !important;
    }

    .panel-title {
      flex-wrap: wrap;
    }

    .panel-title :deep(.el-tag) {
      margin-left: 0;
    }

    .action-row {
      align-items: stretch;
      flex-direction: column;
    }

    .action-row :deep(.el-button) {
      width: 100%;
      margin-left: 0;
    }

    :deep(.el-upload-dragger) {
      padding: 20px 10px;
    }

    .review-page {
      height: calc(100dvh - 112px);
    }
  }
</style>
