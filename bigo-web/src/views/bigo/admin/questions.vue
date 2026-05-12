<template>
  <div class="admin-questions p-4">
    <ElCard shadow="never" class="hero-card">
      <div class="hero-head">
        <div>
          <h3>题目资产中心</h3>
          <p>集中管理题库题目，支持筛选检索、详情审阅、批量导入与快速新增。</p>
        </div>
        <ElSpace>
          <ElButton @click="refresh" :loading="loading">刷新</ElButton>
          <ElButton type="primary" :disabled="!currentBankId" @click="openImportDialog">导入题目</ElButton>
          <ElButton type="success" :disabled="!currentBankId" @click="openCreateQuestion">新增题目</ElButton>
        </ElSpace>
      </div>

      <ElForm :inline="true" class="mt-3">
        <ElFormItem label="题库">
          <ElSelect v-model="currentBankId" style="width: 280px" placeholder="请选择题库" @change="loadBankDetail">
            <ElOption v-for="item in banks" :key="item.id" :label="item.name" :value="item.id" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="关键字">
          <ElInput v-model.trim="filters.keyword" placeholder="题干/答案/解析" clearable style="width: 220px" />
        </ElFormItem>
        <ElFormItem label="题型">
          <ElSelect v-model="filters.type" style="width: 140px">
            <ElOption label="全部" value="all" />
            <ElOption label="单选题" value="single" />
            <ElOption label="多选题" value="multi" />
            <ElOption label="判断题" value="judge" />
            <ElOption label="填空题" value="blank" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="状态">
          <ElSelect v-model="filters.status" style="width: 140px">
            <ElOption label="全部" value="all" />
            <ElOption label="未作答" value="unanswered" />
            <ElOption label="已答对" value="correct" />
            <ElOption label="已答错" value="wrong" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="排序">
          <ElSelect v-model="filters.sort" style="width: 170px">
            <ElOption label="最新题目优先" value="id_desc" />
            <ElOption label="最早题目优先" value="id_asc" />
            <ElOption label="错题优先" value="wrong_first" />
            <ElOption label="未作答优先" value="unanswered_first" />
          </ElSelect>
        </ElFormItem>
      </ElForm>
    </ElCard>

    <ElRow :gutter="16" class="mt-4">
      <ElCol :xs="24" :sm="12" :md="8" :lg="4" v-for="item in summaryCards" :key="item.label">
        <ElCard shadow="hover" class="summary-card">
          <div class="sum-label">{{ item.label }}</div>
          <div class="sum-value">{{ item.value }}</div>
        </ElCard>
      </ElCol>
    </ElRow>

    <ElCard class="mt-4" shadow="never">
      <template #header>
        <div class="table-head">
          <span>{{ currentBankName || '题目列表' }}</span>
          <span class="sub">共 {{ filteredQuestions.length }} 题</span>
        </div>
      </template>

      <ElTable :data="filteredQuestions" border height="560" v-loading="tableLoading">
        <ElTableColumn prop="id" label="ID" width="90" />
        <ElTableColumn label="题目信息" min-width="360">
          <template #default="scope">
            <div class="question-main">
              <div class="title">{{ scope.row.title }}</div>
              <div class="meta">
                <ElTag size="small" type="info">{{ typeLabel(scope.row.type) }}</ElTag>
                <ElTag size="small" effect="plain">{{ questionChapter(scope.row) }}</ElTag>
              </div>
            </div>
          </template>
        </ElTableColumn>
        <ElTableColumn label="选项数" width="90" align="center">
          <template #default="scope">{{ normalizeOptions(scope.row).length }}</template>
        </ElTableColumn>
        <ElTableColumn label="作答状态" width="120" align="center">
          <template #default="scope">
            <ElTag v-if="scope.row.correct === true" type="success">已答对</ElTag>
            <ElTag v-else-if="scope.row.correct === false" type="danger">已答错</ElTag>
            <ElTag v-else type="info">未作答</ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn label="操作" width="320" fixed="right">
          <template #default="scope">
            <ElSpace wrap>
              <ElButton size="small" @click="openDetail(scope.row)">详情</ElButton>
              <ElButton size="small" type="primary" @click="openEditQuestion(scope.row)">编辑</ElButton>
              <ElButton size="small" type="primary" plain @click="cloneQuestion(scope.row)">复制新增</ElButton>
              <ElPopconfirm title="确认删除该题目吗？" @confirm="removeQuestion(scope.row)">
                <template #reference>
                  <ElButton size="small" type="danger" plain>删除</ElButton>
                </template>
              </ElPopconfirm>
            </ElSpace>
          </template>
        </ElTableColumn>
      </ElTable>
    </ElCard>

    <ElDrawer v-model="detailVisible" size="620px" :title="`题目详情 #${detailQuestion?.id || ''}`">
      <template v-if="detailQuestion">
        <ElDescriptions :column="1" border>
          <ElDescriptionsItem label="题型">{{ typeLabel(detailQuestion.type) }}</ElDescriptionsItem>
          <ElDescriptionsItem label="章节">{{ questionChapter(detailQuestion) }}</ElDescriptionsItem>
          <ElDescriptionsItem label="作答状态">
            <ElTag v-if="detailQuestion.correct === true" type="success">已答对</ElTag>
            <ElTag v-else-if="detailQuestion.correct === false" type="danger">已答错</ElTag>
            <ElTag v-else type="info">未作答</ElTag>
          </ElDescriptionsItem>
          <ElDescriptionsItem label="题干">{{ detailQuestion.title }}</ElDescriptionsItem>
          <ElDescriptionsItem label="答案">{{ detailQuestion.answer || '-' }}</ElDescriptionsItem>
        </ElDescriptions>

        <div class="section-block" v-if="normalizeOptions(detailQuestion).length > 0">
          <h4>选项列表</h4>
          <ElTimeline>
            <ElTimelineItem
              v-for="(item, index) in normalizeOptions(detailQuestion)"
              :key="`${detailQuestion.id}-${index}`"
              :timestamp="optionLabel(index)"
            >
              {{ item }}
            </ElTimelineItem>
          </ElTimeline>
        </div>

        <div class="section-block" v-if="detailQuestion.analysis">
          <h4>题目解析</h4>
          <ElAlert type="info" :closable="false">{{ detailQuestion.analysis }}</ElAlert>
        </div>
      </template>
    </ElDrawer>

    <ElDialog v-model="createVisible" :title="questionDialogTitle" width="760px" destroy-on-close>
      <ElForm ref="formRef" :model="createForm" :rules="rules" label-width="90px">
        <ElFormItem label="题干" prop="title">
          <ElInput v-model.trim="createForm.title" type="textarea" :rows="3" maxlength="1000" show-word-limit />
        </ElFormItem>
        <ElFormItem label="题型" prop="type">
          <ElSelect v-model="createForm.type" style="width: 200px" @change="handleTypeChange">
            <ElOption label="单选题" value="single" />
            <ElOption label="多选题" value="multi" />
            <ElOption label="判断题" value="judge" />
            <ElOption label="填空题" value="blank" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="选项" v-if="createForm.type !== 'blank'">
          <div class="option-editor">
            <div class="option-row" v-for="(item, index) in optionInputs" :key="index">
              <span class="index">{{ optionLabel(index) }}</span>
              <ElInput
                v-model.trim="optionInputs[index]"
                :disabled="createForm.type === 'judge'"
                :placeholder="createForm.type === 'judge' ? '' : '请输入选项内容'"
              />
              <ElButton
                v-if="createForm.type !== 'judge'"
                type="danger"
                plain
                @click="removeOption(index)"
                :disabled="optionInputs.length <= 2"
              >
                删除
              </ElButton>
            </div>

            <ElButton v-if="createForm.type !== 'judge'" plain @click="addOption">新增选项</ElButton>
            <p class="tips" v-else>判断题固定为 A: 正确，B: 错误。</p>
          </div>
        </ElFormItem>

        <ElFormItem label="答案" prop="answer">
          <ElInput v-model.trim="createForm.answer" :placeholder="answerPlaceholder" />
        </ElFormItem>

        <ElFormItem label="解析">
          <ElInput v-model.trim="createForm.analysis" type="textarea" :rows="3" maxlength="1000" show-word-limit />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="createVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="submitting" @click="submitQuestion">{{ questionSubmitText }}</ElButton>
      </template>
    </ElDialog>

    <ElDialog v-model="importVisible" title="批量导入题目" width="620px" destroy-on-close>
      <ElAlert
        type="info"
        show-icon
        :closable="false"
        title="支持导入 .doc/.docx/.pdf/.txt 文件，推荐按模板排版后导入。"
      />

      <ElUpload
        class="mt-4"
        drag
        :auto-upload="false"
        :limit="1"
        accept=".doc,.docx,.pdf,.txt,.md"
        :file-list="importFileList"
        @change="handleImportFileChange"
        @remove="handleImportFileRemove"
      >
        <div class="el-upload__text">拖拽文件到此处，或 <em>点击选择文件</em></div>
      </ElUpload>

      <ElAlert
        v-if="importResult"
        class="mt-4"
        type="success"
        :closable="false"
        :title="`识别 ${importResult.detectedCount} 题，成功导入 ${importResult.importedCount} 题，失败 ${importResult.failedCount} 题`"
      />

      <template #footer>
        <ElButton @click="importVisible = false">关闭</ElButton>
        <ElButton type="primary" :loading="importing" :disabled="!importRawFile" @click="submitImport">开始导入</ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
  import {
    fetchBankDetail,
    fetchBankList,
    fetchCreateQuestion,
    fetchDeleteQuestion,
    fetchImportQuestions,
    fetchUpdateQuestion
  } from '@/api/bigo'
  import { ElMessage, type FormInstance, type FormRules, type UploadFile, type UploadUserFile } from 'element-plus'

  defineOptions({ name: 'BigoAdminQuestions' })

  type QuestionTypeFilter = 'all' | 'single' | 'multi' | 'judge' | 'blank'
  type QuestionStatusFilter = 'all' | 'unanswered' | 'correct' | 'wrong'
  type QuestionSort = 'id_desc' | 'id_asc' | 'wrong_first' | 'unanswered_first'

  const route = useRoute()
  const loading = ref(false)
  const tableLoading = ref(false)

  const banks = ref<Api.Bigo.BankItem[]>([])
  const currentBankId = ref<number>()
  const currentBankName = ref('')
  const currentChapterName = ref('')
  const questions = ref<Api.Bigo.QuestionItem[]>([])

  const filters = reactive({
    keyword: '',
    type: 'all' as QuestionTypeFilter,
    status: 'all' as QuestionStatusFilter,
    sort: 'id_desc' as QuestionSort
  })

  const detailVisible = ref(false)
  const detailQuestion = ref<Api.Bigo.QuestionItem>()

  const createVisible = ref(false)
  const editingQuestion = ref<Api.Bigo.QuestionItem | null>(null)
  const formRef = ref<FormInstance>()
  const submitting = ref(false)
  const optionInputs = ref<string[]>(['', ''])
  const createForm = reactive({
    title: '',
    type: 'single',
    answer: '',
    analysis: ''
  })

  const importVisible = ref(false)
  const importing = ref(false)
  const importRawFile = ref<File>()
  const importFileList = ref<UploadUserFile[]>([])
  const importResult = ref<Api.Bigo.ImportResult>()

  const rules = reactive<FormRules>({
    title: [{ required: true, message: '请输入题干', trigger: 'blur' }],
    type: [{ required: true, message: '请选择题型', trigger: 'change' }],
    answer: [{ required: true, message: '请输入答案', trigger: 'blur' }]
  })

  const questionDialogTitle = computed(() => (editingQuestion.value ? '编辑题目' : '新增题目'))

  const questionSubmitText = computed(() => (editingQuestion.value ? '保存修改' : '保存'))

  const answerPlaceholder = computed(() => {
    const normalized = normalizeType(createForm.type)
    if (normalized === 'single') {
      return '示例：A'
    }
    if (normalized === 'multi') {
      return '示例：A,B'
    }
    if (normalized === 'judge') {
      return '示例：A（正确）或 B（错误）'
    }
    return '填空题请输入文本答案'
  })

  const stats = computed(() => {
    const total = questions.value.length
    const singleCount = questions.value.filter((item) => normalizeType(item.type) === 'single').length
    const multiCount = questions.value.filter((item) => normalizeType(item.type) === 'multi').length
    const judgeCount = questions.value.filter((item) => normalizeType(item.type) === 'judge').length
    const blankCount = questions.value.filter((item) => normalizeType(item.type) === 'blank').length

    const answered = questions.value.filter((item) => item.correct === true || item.correct === false).length
    const correct = questions.value.filter((item) => item.correct === true).length
    const wrong = questions.value.filter((item) => item.correct === false).length

    const accuracy = answered > 0 ? (correct / answered) * 100 : 0

    return {
      total,
      singleCount,
      multiCount,
      judgeCount,
      blankCount,
      answered,
      wrong,
      accuracy
    }
  })

  const summaryCards = computed(() => {
    return [
      { label: '题目总数', value: stats.value.total },
      { label: '单选题', value: stats.value.singleCount },
      { label: '多选题', value: stats.value.multiCount },
      { label: '判断题', value: stats.value.judgeCount },
      { label: '填空题', value: stats.value.blankCount },
      { label: '已作答', value: stats.value.answered },
      { label: '错题数', value: stats.value.wrong },
      { label: '正确率', value: `${stats.value.accuracy.toFixed(2)}%` }
    ]
  })

  const filteredQuestions = computed(() => {
    let list = [...questions.value]

    const keyword = filters.keyword.trim().toLowerCase()
    if (keyword) {
      list = list.filter((item) => {
        const title = String(item.title || '').toLowerCase()
        const answer = String(item.answer || '').toLowerCase()
        const analysis = String(item.analysis || '').toLowerCase()
        return title.includes(keyword) || answer.includes(keyword) || analysis.includes(keyword)
      })
    }

    if (filters.type !== 'all') {
      list = list.filter((item) => normalizeType(item.type) === filters.type)
    }

    if (filters.status === 'correct') {
      list = list.filter((item) => item.correct === true)
    } else if (filters.status === 'wrong') {
      list = list.filter((item) => item.correct === false)
    } else if (filters.status === 'unanswered') {
      list = list.filter((item) => item.correct !== true && item.correct !== false)
    }

    if (filters.sort === 'id_asc') {
      list.sort((a, b) => a.id - b.id)
    } else if (filters.sort === 'wrong_first') {
      list.sort((a, b) => {
        const scoreA = a.correct === false ? 0 : a.correct === true ? 1 : 2
        const scoreB = b.correct === false ? 0 : b.correct === true ? 1 : 2
        if (scoreA !== scoreB) {
          return scoreA - scoreB
        }
        return a.id - b.id
      })
    } else if (filters.sort === 'unanswered_first') {
      list.sort((a, b) => {
        const scoreA = a.correct === undefined || a.correct === null ? 0 : a.correct === false ? 1 : 2
        const scoreB = b.correct === undefined || b.correct === null ? 0 : b.correct === false ? 1 : 2
        if (scoreA !== scoreB) {
          return scoreA - scoreB
        }
        return a.id - b.id
      })
    } else {
      list.sort((a, b) => b.id - a.id)
    }

    return list
  })

  function normalizeType(type: string | undefined): QuestionTypeFilter {
    const value = String(type || '').trim().toLowerCase()
    if (['single', 'single_choice', 'single-choice', 'radio'].includes(value)) {
      return 'single'
    }
    if (['multi', 'multiple', 'multiple_choice', 'multiple-choice', 'checkbox'].includes(value)) {
      return 'multi'
    }
    if (['judge', 'boolean', 'true_false', 'judgement'].includes(value)) {
      return 'judge'
    }
    if (['blank', 'fill', 'fill_blank', 'fill-in-the-blank'].includes(value)) {
      return 'blank'
    }
    return 'single'
  }

  function typeLabel(type: string | undefined): string {
    const normalized = normalizeType(type)
    if (normalized === 'multi') {
      return '多选题'
    }
    if (normalized === 'judge') {
      return '判断题'
    }
    if (normalized === 'blank') {
      return '填空题'
    }
    return '单选题'
  }

  function optionLabel(index: number): string {
    return String.fromCharCode(65 + index)
  }

  function questionChapter(question: Api.Bigo.QuestionItem | undefined): string {
    return currentChapterName.value || String(question?.chapter || '').trim() || '未设置章节'
  }

  function normalizeOptions(question: Api.Bigo.QuestionItem): string[] {
    return (question.options || [])
      .map((item) => String(item || '').trim())
      .filter(Boolean)
      .map((item) => item.replace(/^[A-Ha-h][\.、\s]+/, '').trim())
  }

  function addOption(): void {
    if (optionInputs.value.length >= 8) {
      ElMessage.warning('最多支持 8 个选项')
      return
    }
    optionInputs.value.push('')
  }

  function removeOption(index: number): void {
    if (optionInputs.value.length <= 2) {
      return
    }
    optionInputs.value.splice(index, 1)
  }

  function resetCreateForm(): void {
    editingQuestion.value = null
    createForm.title = ''
    createForm.type = 'single'
    createForm.answer = ''
    createForm.analysis = ''
    optionInputs.value = ['', '']
  }

  function handleTypeChange(value: string): void {
    const normalized = normalizeType(value)

    if (normalized === 'blank') {
      optionInputs.value = []
      return
    }

    if (normalized === 'judge') {
      optionInputs.value = ['正确', '错误']
      if (!createForm.answer) {
        createForm.answer = 'A'
      }
      return
    }

    if (optionInputs.value.length === 0) {
      optionInputs.value = ['', '']
    }
  }

  function buildPayloadOptions(): string[] | undefined {
    if (normalizeType(createForm.type) === 'blank') {
      return undefined
    }

    return optionInputs.value
      .map((item) => String(item || '').trim())
      .filter(Boolean)
      .map((item) => item.replace(/^[A-Ha-h][\.、\s]+/, '').trim())
  }

  const loadBanks = async (): Promise<void> => {
    banks.value = await fetchBankList('all')
    if (!currentBankId.value && banks.value.length > 0) {
      currentBankId.value = banks.value[0].id
    }
  }

  const loadBankDetail = async (): Promise<void> => {
    if (!currentBankId.value) {
      currentBankName.value = ''
      currentChapterName.value = ''
      questions.value = []
      return
    }

    tableLoading.value = true
    try {
      const detail = await fetchBankDetail(currentBankId.value)
      currentBankName.value = detail.name
      currentChapterName.value = detail.categoryName || ''
      questions.value = detail.questions || []
    } finally {
      tableLoading.value = false
    }
  }

  const refresh = async (): Promise<void> => {
    loading.value = true
    try {
      await loadBanks()
      await loadBankDetail()
    } finally {
      loading.value = false
    }
  }

  const openDetail = (question: Api.Bigo.QuestionItem): void => {
    detailQuestion.value = question
    detailVisible.value = true
  }

  const openCreateQuestion = (): void => {
    resetCreateForm()
    createVisible.value = true
  }

  const cloneQuestion = (question: Api.Bigo.QuestionItem): void => {
    editingQuestion.value = null
    createForm.title = question.title
    createForm.type = normalizeType(question.type)
    createForm.answer = question.answer || ''
    createForm.analysis = question.analysis || ''

    if (createForm.type === 'blank') {
      optionInputs.value = []
    } else {
      const options = normalizeOptions(question)
      optionInputs.value = options.length > 0 ? options : ['', '']
      if (createForm.type === 'judge') {
        optionInputs.value = ['正确', '错误']
      }
    }

    createVisible.value = true
  }

  const openEditQuestion = (question: Api.Bigo.QuestionItem): void => {
    editingQuestion.value = question
    createForm.title = question.title
    createForm.type = normalizeType(question.type)
    createForm.answer = question.answer || ''
    createForm.analysis = question.analysis || ''

    if (createForm.type === 'blank') {
      optionInputs.value = []
    } else if (createForm.type === 'judge') {
      optionInputs.value = ['正确', '错误']
    } else {
      const options = normalizeOptions(question)
      optionInputs.value = options.length > 0 ? options : ['', '']
    }

    createVisible.value = true
  }

  const submitQuestion = async (): Promise<void> => {
    if (!formRef.value || !currentBankId.value) {
      return
    }

    await formRef.value.validate()

    const payloadOptions = buildPayloadOptions()
    if (normalizeType(createForm.type) !== 'blank' && (!payloadOptions || payloadOptions.length < 2)) {
      ElMessage.error('选择题或判断题至少需要 2 个选项')
      return
    }

    submitting.value = true
    try {
      const payload = {
        title: createForm.title,
        type: createForm.type,
        answer: createForm.answer,
        analysis: createForm.analysis || undefined,
        options: payloadOptions
      }

      if (editingQuestion.value) {
        await fetchUpdateQuestion(currentBankId.value, editingQuestion.value.id, payload)
      } else {
        await fetchCreateQuestion(currentBankId.value, payload)
      }
      createVisible.value = false
      editingQuestion.value = null
      await loadBankDetail()
    } finally {
      submitting.value = false
    }
  }

  const removeQuestion = async (question: Api.Bigo.QuestionItem): Promise<void> => {
    if (!currentBankId.value) {
      return
    }
    await fetchDeleteQuestion(currentBankId.value, question.id)
    if (detailQuestion.value?.id === question.id) {
      detailVisible.value = false
      detailQuestion.value = undefined
    }
    await loadBankDetail()
  }

  const openImportDialog = (): void => {
    if (!currentBankId.value) {
      ElMessage.warning('请先选择题库')
      return
    }

    importVisible.value = true
    importResult.value = undefined
    importRawFile.value = undefined
    importFileList.value = []
  }

  const handleImportFileChange = (file: UploadFile, fileList: UploadUserFile[]): void => {
    importRawFile.value = file.raw as File | undefined
    importFileList.value = fileList.slice(-1)
  }

  const handleImportFileRemove = (): void => {
    importRawFile.value = undefined
    importFileList.value = []
  }

  const submitImport = async (): Promise<void> => {
    if (!currentBankId.value || !importRawFile.value) {
      ElMessage.warning('请先选择导入文件')
      return
    }

    importing.value = true
    try {
      importResult.value = await fetchImportQuestions(currentBankId.value, importRawFile.value)
      await loadBankDetail()
    } finally {
      importing.value = false
    }
  }

  onMounted(async () => {
    await loadBanks()

    const bankId = Number(route.query.bankId || 0)
    if (bankId > 0) {
      currentBankId.value = bankId
    }

    await loadBankDetail()

    if (String(route.query.import || '') === '1' && currentBankId.value) {
      openImportDialog()
    }
  })
</script>

<style scoped>
  .admin-questions {
    background: linear-gradient(180deg, #f8faff 0%, #fbfdff 100%);
  }

  .hero-card {
    border-radius: 12px;
    border: 1px solid #dce6ff;
  }

  .hero-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .hero-head h3 {
    margin: 0;
    font-size: 22px;
    color: #0f172a;
  }

  .hero-head p {
    margin-top: 6px;
    color: #64748b;
  }

  .summary-card {
    border-radius: 12px;
  }

  .sum-label {
    color: #64748b;
    font-size: 12px;
  }

  .sum-value {
    margin-top: 8px;
    font-size: 26px;
    font-weight: 700;
    color: #0f172a;
  }

  .table-head {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 10px;
  }

  .table-head .sub {
    color: #94a3b8;
    font-size: 12px;
  }

  .question-main .title {
    font-weight: 600;
    color: #0f172a;
  }

  .question-main .meta {
    margin-top: 8px;
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
  }

  .section-block {
    margin-top: 16px;
  }

  .section-block h4 {
    margin-bottom: 10px;
    font-size: 15px;
    font-weight: 700;
    color: #1f2937;
  }

  .option-editor {
    width: 100%;
    display: grid;
    gap: 10px;
  }

  .option-row {
    display: grid;
    grid-template-columns: 28px 1fr auto;
    gap: 8px;
    align-items: center;
  }

  .option-row .index {
    color: #475569;
    font-weight: 700;
    text-align: center;
  }

  .option-editor .tips {
    margin: 0;
    color: #64748b;
    font-size: 12px;
  }

  @media (max-width: 992px) {
    .hero-head {
      flex-direction: column;
      align-items: flex-start;
    }
  }
</style>
