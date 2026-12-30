<template>
  <section class="book-manager">
    <header class="manager-header">
      <div><h2>自定义错题本</h2></div>
      <div class="manager-actions">
        <label class="default-import-setting">
          <span>AI/图片录入默认</span>
          <ElSelect
            :model-value="defaultImportBookId"
            :loading="defaultImportSaving"
            :disabled="!books.length || defaultImportSaving"
            placeholder="选择错题本"
            @change="changeDefaultImportBook"
          >
            <ElOption v-for="book in books" :key="book.id" :label="book.name" :value="book.id" />
          </ElSelect>
        </label>
        <ElButton type="primary" @click="openCreateDialog"
          ><ElIcon><Plus /></ElIcon>新建错题本</ElButton
        >
        <ElDropdown
          :disabled="clearingItems || booksLoading || !books.length"
          @command="clearItems"
        >
          <ElButton type="danger" plain :loading="clearingItems">全部删除</ElButton>
          <template #dropdown>
            <ElDropdownMenu>
              <ElDropdownItem command="current" :disabled="!selectedBook"
                >当前错题本全部题目</ElDropdownItem
              >
              <ElDropdownItem command="all">所有错题本全部题目</ElDropdownItem>
            </ElDropdownMenu>
          </template>
        </ElDropdown>
      </div>
    </header>

    <div v-loading="booksLoading" class="manager-grid">
      <aside class="book-list">
        <button
          v-for="book in books"
          :key="book.id"
          type="button"
          :class="['book-card', { active: selectedBookId === book.id }]"
          @click="selectedBookId = book.id"
        >
          <span class="book-icon"
            ><ElIcon><Notebook /></ElIcon
          ></span>
          <span class="book-copy">
            <strong>
              {{ book.name }}
              <ElTag v-if="book.isDefault" size="small" effect="plain">系统</ElTag>
              <ElTag v-if="book.isImportDefault" size="small" type="success" effect="plain">
                录入默认
              </ElTag>
            </strong>
            <small>{{ book.itemCount }} 道待巩固 · {{ book.dueCount }} 道到期</small>
          </span>
          <ElBadge v-if="book.dueCount" :value="book.dueCount" />
        </button>
      </aside>

      <main v-if="selectedBook" class="book-detail">
        <div class="detail-heading">
          <div>
            <div class="title-row"
              ><h3>{{ selectedBook.name }}</h3
              ><ElTag v-if="selectedBook.isImportDefault" type="success" effect="plain"
                >录入默认</ElTag
              ><ElTag :type="selectedBook.reminderEnabled ? 'success' : 'info'" effect="plain">{{
                selectedBook.reminderEnabled ? '定期复习已开启' : '未开启提醒'
              }}</ElTag></div
            >
            <p>{{ selectedBook.description || '用于集中整理和重复巩固薄弱题目。' }}</p>
            <div v-if="selectedBook.reminderEnabled" class="schedule-line">
              复习节奏：第 {{ selectedBook.reminderDays.join('、') }} 天
              <template v-if="selectedBook.emailEnabled">
                · 邮件提醒 {{ selectedBook.reminderEmail }}</template
              >
            </div>
          </div>
          <div class="action-row">
            <ElButton @click="openExportDialog">导出打印试卷</ElButton>
            <ElButton type="primary" plain @click="router.push({ name: 'UserPapers' })">
              考试中心
            </ElButton>
            <ElButton @click="openEditDialog(selectedBook)">设置</ElButton>
            <ElButton
              v-if="!selectedBook.isDefault"
              type="danger"
              plain
              @click="removeBook(selectedBook)"
              >删除错题本</ElButton
            >
          </div>
        </div>

        <div class="stats-row">
          <div
            ><span>待巩固</span><strong>{{ selectedBook.itemCount }}</strong></div
          >
          <div class="due"
            ><span>今日到期</span><strong>{{ selectedBook.dueCount }}</strong></div
          >
          <div
            ><span>已掌握</span><strong>{{ selectedBook.masteredCount }}</strong></div
          >
          <label class="review-filter">
            <span>复习范围</span>
            <ElSelect v-model="reviewScope" size="small">
              <ElOption label="全部待巩固" value="all" />
              <ElOption label="今天到期" value="today" />
              <ElOption label="明天复习" value="tomorrow" />
            </ElSelect>
          </label>
          <label class="question-type-filter">
            <span>题型</span>
            <ElSelect v-model="questionTypeFilter" size="small">
              <ElOption label="全部题型" value="all" />
              <ElOption label="单选题" value="single" />
              <ElOption label="多选题" value="multi" />
              <ElOption label="判断题" value="judge" />
              <ElOption label="填空题" value="blank" />
              <ElOption label="简答题" value="open" />
            </ElSelect>
          </label>
          <label
            ><ElSwitch v-model="includeMastered" :disabled="reviewScope !== 'all'" /><span
              >显示已掌握</span
            ></label
          >
        </div>

        <div v-loading="itemsLoading" class="item-list">
          <article
            v-for="item in items"
            :key="item.id"
            :class="['review-item', { mastered: item.mastered }]"
          >
            <div class="item-topline">
              <div class="tag-row">
                <ElTag size="small" effect="plain">{{ sourceLabel(item.sourceType) }}</ElTag>
                <ElTag size="small" type="info" effect="plain">{{
                  questionTypeLabel(item.type)
                }}</ElTag>
                <ElTag v-if="item.bankName" size="small" type="info" effect="plain">{{
                  item.bankName
                }}</ElTag>
                <ElTag v-if="item.reminderDue" size="small" type="danger">该复习了</ElTag>
                <ElTag v-else-if="item.mastered" size="small" type="success">已掌握</ElTag>
              </div>
              <div class="item-top-actions">
                <ElButton
                  v-if="item.sourceType === 'ai' && !item.bankId && !item.questionId"
                  link
                  type="primary"
                  @click="openItemEditDialog(item)"
                >
                  编辑
                </ElButton>
                <ElButton link :disabled="books.length < 2" @click="openMoveDialog(item)">
                  移动
                </ElButton>
                <ElButton link type="danger" @click="removeItem(item)">移除</ElButton>
              </div>
            </div>
            <div
              v-if="!item.useOriginalImage"
              class="item-title markdown-body"
              v-html="renderQuestionMarkdown(item.title)"
            />
            <div v-if="item.imageUrls.length" class="item-images">
              <ElImage
                v-for="url in item.imageUrls"
                :key="url"
                :src="url"
                :preview-src-list="item.imageUrls"
                fit="cover"
              />
            </div>
            <ol v-if="!item.useOriginalImage && item.options.length" class="item-options">
              <li v-for="option in item.options" :key="option">
                <div class="markdown-body" v-html="renderQuestionMarkdown(option)" />
              </li>
            </ol>
            <ElCollapse class="answer-collapse">
              <ElCollapseItem title="查看答案与解析" :name="item.id">
                <div class="answer-block"
                  ><strong>参考答案</strong
                  ><div
                    class="markdown-body"
                    v-html="renderQuestionMarkdown(item.answer || '暂无答案')"
                /></div>
                <div class="answer-block"
                  ><strong>解析</strong
                  ><div
                    class="markdown-body"
                    v-html="renderQuestionMarkdown(item.analysis || '暂无解析')"
                /></div>
              </ElCollapseItem>
            </ElCollapse>
            <footer class="item-footer">
              <span>{{ reviewStatus(item) }}</span>
              <div class="action-row">
                <ElButton v-if="item.bankId" @click="goToQuestion(item)">进入题库重做</ElButton>
                <ElButton type="danger" plain @click="recordReview(item, false)"
                  >这次答错了</ElButton
                >
                <ElButton type="success" @click="recordReview(item, true)">这次答对了</ElButton>
              </div>
            </footer>
          </article>
          <ElEmpty v-if="!itemsLoading && !items.length" :description="emptyItemsDescription" />
        </div>
      </main>
    </div>

    <ElTooltip v-if="!aiRecorderVisible" content="AI 录入错题" placement="left" :show-after="300">
      <button
        class="ai-recorder-fab"
        type="button"
        aria-label="AI 录入错题"
        @click="openAIRecorder"
      >
        <ElIcon><EditPen /></ElIcon>
        <span class="ai-fab-mark">AI</span>
      </button>
    </ElTooltip>

    <ElDrawer
      v-model="aiRecorderVisible"
      title="AI 录入错题"
      size="min(560px, 100%)"
      append-to-body
      destroy-on-close
    >
      <WrongBookAiRecorder
        :books="books"
        :initial-book-id="defaultImportBookId"
        @recorded="handleAIRecorded"
      />
    </ElDrawer>

    <ElDialog v-model="moveDialogVisible" title="移动到其他错题本" width="460px">
      <ElForm label-position="top">
        <ElFormItem label="目标错题本" required>
          <ElSelect v-model="moveTargetBookId" placeholder="请选择目标错题本" style="width: 100%">
            <ElOption
              v-for="book in moveTargetBooks"
              :key="book.id"
              :label="book.name"
              :value="book.id"
            >
              <div class="move-book-option">
                <span>{{ book.name }}</span>
                <small>{{ book.reminderEnabled ? '已开启定期复习' : '未开启提醒' }}</small>
              </div>
            </ElOption>
          </ElSelect>
        </ElFormItem>
        <ElAlert
          v-if="moveTargetBook"
          :title="moveScheduleDescription"
          type="info"
          :closable="false"
          show-icon
        />
      </ElForm>
      <template #footer>
        <ElButton @click="moveDialogVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="movingItem" @click="moveItem">确认移动</ElButton>
      </template>
    </ElDialog>

    <ElDialog
      v-model="itemEditDialogVisible"
      title="编辑自录错题"
      width="760px"
      append-to-body
      destroy-on-close
      class="wrong-book-item-editor-dialog"
    >
      <ElAlert
        title="修改后会用于错题预览、后续复习和新导出的试卷；已经导出的试卷及阅卷记录保持不变。"
        type="info"
        :closable="false"
        show-icon
      />
      <ElForm class="item-edit-form" label-position="top">
        <div class="item-edit-meta">
          <ElFormItem label="题型" required>
            <ElSelect
              v-model="itemEditForm.type"
              style="width: 100%"
              @change="handleItemEditTypeChange"
            >
              <ElOption label="单选题" value="single" />
              <ElOption label="多选题" value="multi" />
              <ElOption label="判断题" value="judge" />
              <ElOption label="填空题" value="blank" />
              <ElOption label="问答题" value="open" />
            </ElSelect>
          </ElFormItem>
          <ElFormItem label="章节">
            <ElInput v-model="itemEditForm.chapter" maxlength="128" placeholder="可选" />
          </ElFormItem>
        </div>

        <ElFormItem label="题干（支持 Markdown / LaTeX）" required>
          <BigoMarkdownEditor
            v-model="itemEditForm.title"
            placeholder="修正识别后的题干，可切换到预览检查公式和排版"
            :min-height="220"
            :upload-image="uploadQuestionImage"
          />
        </ElFormItem>

        <ElFormItem v-if="itemEditNeedsOptions" label="选项">
          <div class="item-edit-options">
            <div
              v-for="(_option, index) in itemEditForm.options"
              :key="index"
              class="item-edit-option"
            >
              <span>{{ String.fromCharCode(65 + index) }}</span>
              <ElInput
                v-model="itemEditForm.options[index]"
                :disabled="itemEditForm.type === 'judge'"
                placeholder="支持 Markdown / LaTeX"
              />
              <ElButton
                v-if="itemEditForm.type !== 'judge'"
                link
                type="danger"
                :disabled="itemEditForm.options.length <= 2"
                @click="removeItemEditOption(index)"
              >
                删除
              </ElButton>
            </div>
            <ElButton
              v-if="itemEditForm.type !== 'judge' && itemEditForm.options.length < 20"
              plain
              @click="addItemEditOption"
            >
              添加选项
            </ElButton>
          </div>
        </ElFormItem>

        <ElFormItem label="参考答案（支持 Markdown / LaTeX）">
          <BigoMarkdownEditor
            v-model="itemEditForm.answer"
            placeholder="可留空"
            :min-height="150"
            :upload-image="uploadQuestionImage"
          />
        </ElFormItem>
        <ElFormItem label="解析（支持 Markdown / LaTeX）">
          <BigoMarkdownEditor
            v-model="itemEditForm.analysis"
            placeholder="可留空"
            :min-height="170"
            :upload-image="uploadQuestionImage"
          />
        </ElFormItem>

        <div v-if="editingItem?.hasOriginalImages" class="setting-row original-image-setting">
          <div>
            <strong>题目显示方式</strong>
            <small>原题图和识别文本只会显示一种，避免导出试卷重复。</small>
          </div>
          <ElRadioGroup v-model="itemEditForm.useOriginalImage" size="small">
            <ElRadioButton :value="false">识别文本</ElRadioButton>
            <ElRadioButton :value="true">原题图</ElRadioButton>
          </ElRadioGroup>
        </div>
      </ElForm>
      <template #footer>
        <ElButton @click="itemEditDialogVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="savingItemEdit" @click="saveItemEdit">
          保存修改
        </ElButton>
      </template>
    </ElDialog>

    <ElDialog v-model="exportDialogVisible" title="导出错题练习 PDF" width="460px">
      <ElForm label-position="top">
        <ElFormItem label="导出范围">
          <ElRadioGroup v-model="exportDueOnly">
            <ElRadioButton :value="false">全部待巩固</ElRadioButton>
            <ElRadioButton :value="true" :disabled="!selectedBook?.dueCount">
              今日到期
            </ElRadioButton>
          </ElRadioGroup>
        </ElFormItem>
        <div class="setting-row">
          <div>
            <strong>附答案与解析</strong>
            <small>关闭后可直接打印成空白练习卷</small>
          </div>
          <ElSwitch v-model="exportIncludeAnswers" />
        </div>
      </ElForm>
      <template #footer>
        <ElButton @click="exportDialogVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="exporting" @click="exportWrongBookPDF">
          导出 PDF
        </ElButton>
      </template>
    </ElDialog>

    <ElDialog
      v-model="dialogVisible"
      :title="editingBook ? '错题本设置' : '新建错题本'"
      width="520px"
    >
      <ElForm label-position="top">
        <ElFormItem label="名称" required
          ><ElInput v-model="bookForm.name" maxlength="64" show-word-limit
        /></ElFormItem>
        <ElFormItem label="说明"
          ><ElInput
            v-model="bookForm.description"
            type="textarea"
            :rows="2"
            maxlength="255"
            show-word-limit
        /></ElFormItem>
        <div class="setting-row"
          ><div><strong>定期提醒复习</strong><small>按设定间隔自动生成到期任务</small></div
          ><ElSwitch v-model="bookForm.reminderEnabled"
        /></div>
        <ElFormItem v-if="bookForm.reminderEnabled" label="复习间隔（天）">
          <ElInput v-model="reminderDaysText" placeholder="例如：1, 7, 14, 30" />
          <div class="form-hint">答对进入下一个间隔；答错后从第 1 天重新开始。</div>
        </ElFormItem>
        <div v-if="bookForm.reminderEnabled" class="setting-row"
          ><div><strong>邮件提醒</strong><small>题目到期时发送复习清单</small></div
          ><ElSwitch v-model="bookForm.emailEnabled"
        /></div>
        <ElFormItem
          v-if="bookForm.reminderEnabled && bookForm.emailEnabled"
          label="提醒邮箱"
          required
          ><ElInput v-model="bookForm.reminderEmail" placeholder="name@example.com"
        /></ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton v-if="editingBook?.emailEnabled" :loading="testingEmail" @click="testEmail"
          >发送测试邮件</ElButton
        >
        <ElButton @click="dialogVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="savingBook" @click="saveBook">保存</ElButton>
      </template>
    </ElDialog>
  </section>
</template>

<script setup lang="ts">
  import {
    fetchClearWrongBookItems,
    fetchCreateWrongBook,
    fetchDeleteWrongBook,
    fetchDeleteWrongBookItem,
    fetchExportCustomWrongBookPdf,
    fetchMoveWrongBookItem,
    fetchReviewWrongBookItem,
    fetchSetDefaultImportWrongBook,
    fetchTestWrongBookReminder,
    fetchUpdateWrongBook,
    fetchUpdateWrongBookItem,
    fetchUploadImage,
    fetchWrongBookItems,
    fetchWrongBooks
  } from '@/api/bigo'
  import { EditPen, Notebook, Plus } from '@element-plus/icons-vue'
  import { createLatestRequestGuard } from '@/utils/bigo/latest-request'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'
  import { buildPaperDownloadFilename, normalizeWrongBookItem } from '@/utils/bigo/wrong-book'
  import BigoMarkdownEditor from '@/components/business/bigo-markdown-editor/index.vue'
  import WrongBookAiRecorder from './wrong-book-ai-recorder.vue'
  import '@/assets/styles/core/md.scss'

  const router = useRouter()
  const emit = defineEmits<{ (event: 'cleared'): void }>()
  const books = ref<Api.Bigo.WrongBook[]>([])
  const selectedBookId = ref<number>()
  const items = ref<Api.Bigo.WrongBookItem[]>([])
  const booksLoading = ref(false)
  const clearingItems = ref(false)
  const itemsLoading = ref(false)
  const includeMastered = ref(false)
  const reviewScope = ref<'all' | 'today' | 'tomorrow'>('all')
  const questionTypeFilter = ref<'all' | Api.Bigo.WrongBookQuestionType>('all')
  const aiRecorderVisible = ref(false)
  const moveDialogVisible = ref(false)
  const itemEditDialogVisible = ref(false)
  const exportDialogVisible = ref(false)
  const dialogVisible = ref(false)
  const savingBook = ref(false)
  const defaultImportSaving = ref(false)
  const testingEmail = ref(false)
  const movingItem = ref(false)
  const savingItemEdit = ref(false)
  const exporting = ref(false)
  const exportDueOnly = ref(false)
  const exportIncludeAnswers = ref(false)
  const itemToMove = ref<Api.Bigo.WrongBookItem>()
  const editingItem = ref<Api.Bigo.WrongBookItem>()
  const moveTargetBookId = ref<number>()
  const editingBook = ref<Api.Bigo.WrongBook>()
  const reminderDaysText = ref('1, 7, 14, 30')
  const itemsRequestGuard = createLatestRequestGuard()
  const bookForm = reactive<Api.Bigo.SaveWrongBookRequest>({
    name: '',
    description: '',
    reminderEnabled: false,
    reminderDays: [1, 7, 14, 30],
    emailEnabled: false,
    reminderEmail: ''
  })
  const itemEditForm = reactive<Api.Bigo.UpdateWrongBookItemRequest>({
    title: '',
    type: 'open',
    chapter: '',
    options: [],
    answer: '',
    analysis: '',
    useOriginalImage: false
  })
  const selectedBook = computed(() => books.value.find((book) => book.id === selectedBookId.value))
  const defaultImportBookId = computed(
    () => books.value.find((book) => book.isImportDefault)?.id || books.value[0]?.id
  )
  const moveTargetBooks = computed(() =>
    books.value.filter((book) => book.id !== selectedBookId.value)
  )
  const moveTargetBook = computed(() =>
    moveTargetBooks.value.find((book) => book.id === moveTargetBookId.value)
  )
  const moveScheduleDescription = computed(() => {
    const target = moveTargetBook.value
    if (!target) return ''
    return target.reminderEnabled
      ? `移动后将按第 ${target.reminderDays.join('、')} 天的规则，从第一阶段重新复习。`
      : '目标错题本未开启定期复习，移动后不会生成到期提醒。'
  })
  const itemEditNeedsOptions = computed(() =>
    ['single', 'multi', 'judge'].includes(itemEditForm.type)
  )
  const emptyItemsDescription = computed(() => {
    const typeLabel =
      questionTypeFilter.value === 'all' ? '错题' : questionTypeLabel(questionTypeFilter.value)
    if (reviewScope.value === 'tomorrow') return `明天没有需要复习的${typeLabel}`
    if (reviewScope.value === 'today') return `今天没有到期的${typeLabel}`
    return questionTypeFilter.value === 'all'
      ? '这个错题本暂时没有题目'
      : `这个错题本暂时没有${typeLabel}`
  })

  async function loadBooks(preserveSelection = true): Promise<void> {
    booksLoading.value = true
    try {
      const previous = preserveSelection ? selectedBookId.value : undefined
      books.value = await fetchWrongBooks()
      selectedBookId.value = books.value.some((book) => book.id === previous)
        ? previous
        : books.value[0]?.id
    } finally {
      booksLoading.value = false
    }
  }

  async function loadItems(): Promise<void> {
    const requestId = itemsRequestGuard.begin()
    const bookId = selectedBookId.value
    if (!bookId) {
      items.value = []
      itemsLoading.value = false
      return
    }
    itemsLoading.value = true
    try {
      const nextItems = await fetchWrongBookItems(
        bookId,
        includeMastered.value,
        reviewScope.value,
        questionTypeFilter.value === 'all' ? undefined : questionTypeFilter.value
      )
      if (itemsRequestGuard.isLatest(requestId) && selectedBookId.value === bookId) {
        items.value = nextItems.map(normalizeWrongBookItem)
      }
    } finally {
      if (itemsRequestGuard.isLatest(requestId)) itemsLoading.value = false
    }
  }

  function resetForm(): void {
    Object.assign(bookForm, {
      name: '',
      description: '',
      reminderEnabled: false,
      reminderDays: [1, 7, 14, 30],
      emailEnabled: false,
      reminderEmail: ''
    })
    reminderDaysText.value = '1, 7, 14, 30'
  }

  function openCreateDialog(): void {
    editingBook.value = undefined
    resetForm()
    dialogVisible.value = true
  }
  function openAIRecorder(): void {
    aiRecorderVisible.value = true
  }
  function openExportDialog(): void {
    exportDueOnly.value = reviewScope.value === 'today' && Boolean(selectedBook.value?.dueCount)
    exportDialogVisible.value = true
  }
  function openEditDialog(book: Api.Bigo.WrongBook): void {
    editingBook.value = book
    Object.assign(bookForm, {
      name: book.name,
      description: book.description,
      reminderEnabled: book.reminderEnabled,
      reminderDays: [...book.reminderDays],
      emailEnabled: book.emailEnabled,
      reminderEmail: book.reminderEmail
    })
    reminderDaysText.value = book.reminderDays.join(', ')
    dialogVisible.value = true
  }

  function parseReminderDays(): number[] | undefined {
    const rawValues = reminderDaysText.value.split(/[,，\s]+/).filter(Boolean)
    const values = rawValues.map(Number)
    if (
      !values.length ||
      values.some((value) => !Number.isInteger(value) || value <= 0 || value > 3650)
    ) {
      ElMessage.warning('请输入 1 到 3650 之间的整数天数')
      return undefined
    }
    return [...new Set(values)].sort((left, right) => left - right)
  }

  async function saveBook(): Promise<void> {
    if (!bookForm.name.trim()) return void ElMessage.warning('请输入错题本名称')
    const days = parseReminderDays()
    if (!days) return
    const payload = { ...bookForm, name: bookForm.name.trim(), reminderDays: days }
    savingBook.value = true
    try {
      const saved = editingBook.value
        ? await fetchUpdateWrongBook(editingBook.value.id, payload)
        : await fetchCreateWrongBook(payload)
      dialogVisible.value = false
      await loadBooks()
      selectedBookId.value = saved.id
      ElMessage.success(editingBook.value ? '错题本设置已保存' : '错题本已创建')
    } finally {
      savingBook.value = false
    }
  }

  async function changeDefaultImportBook(bookId: number): Promise<void> {
    if (!bookId || bookId === defaultImportBookId.value) return
    defaultImportSaving.value = true
    try {
      const book = await fetchSetDefaultImportWrongBook(bookId)
      await loadBooks()
      ElMessage.success(`新增错题将默认进入“${book.name}”`)
    } finally {
      defaultImportSaving.value = false
    }
  }

  async function removeBook(book: Api.Bigo.WrongBook): Promise<void> {
    await ElMessageBox.confirm(`删除“${book.name}”及其中的收录记录？`, '删除错题本', {
      type: 'warning'
    })
    await fetchDeleteWrongBook(book.id)
    await loadBooks(false)
    ElMessage.success('错题本已删除')
  }
  async function clearItems(scope: 'current' | 'all'): Promise<void> {
    if (
      booksLoading.value ||
      clearingItems.value ||
      (scope !== 'current' && scope !== 'all') ||
      (scope === 'current' && !selectedBook.value)
    )
      return
    const targetBookId = scope === 'current' ? selectedBookId.value : undefined
    const target = scope === 'current' ? `“${selectedBook.value!.name}”` : '所有错题本'
    const count = (scope === 'current' ? [selectedBook.value!] : books.value).reduce(
      (sum, book) => sum + book.itemCount + book.masteredCount,
      0
    )
    clearingItems.value = true
    try {
      try {
        await ElMessageBox.confirm(
          `删除${target}中的全部 ${count} 道题目（包括已掌握和未显示的题目）？错题本及提醒设置保留。`,
          '删除全部错题',
          { type: 'warning', confirmButtonText: '确认全部删除', cancelButtonText: '取消' }
        )
      } catch {
        return
      }
      const result = await fetchClearWrongBookItems(targetBookId)
      itemsRequestGuard.begin()
      items.value = []
      await loadBooks()
      await loadItems()
      emit('cleared')
      ElMessage.success(`已删除 ${result.deletedCount} 道错题`)
    } finally {
      clearingItems.value = false
    }
  }
  async function refresh() {
    if (booksLoading.value) return
    const previous = selectedBookId.value
    await loadBooks()
    if (previous === selectedBookId.value) await loadItems()
  }
  defineExpose({ clearAll: () => clearItems('all'), clearingItems, booksLoading, refresh })
  async function removeItem(item: Api.Bigo.WrongBookItem): Promise<void> {
    if (!selectedBookId.value) return
    await ElMessageBox.confirm('确定从当前错题本移除这道题吗？', '移除题目', { type: 'warning' })
    await fetchDeleteWrongBookItem(selectedBookId.value, item.id)
    await Promise.all([loadItems(), loadBooks()])
  }
  function openItemEditDialog(item: Api.Bigo.WrongBookItem): void {
    editingItem.value = item
    const type = normalizeEditableQuestionType(item.type)
    Object.assign(itemEditForm, {
      title: item.title || '',
      type,
      chapter: item.chapter || '',
      options:
        type === 'judge'
          ? item.options.length >= 2
            ? [...item.options]
            : ['正确', '错误']
          : ['single', 'multi'].includes(type)
            ? ensureMinimumOptions(item.options)
            : [],
      answer: item.answer || '',
      analysis: item.analysis || '',
      useOriginalImage: Boolean(item.useOriginalImage)
    })
    itemEditDialogVisible.value = true
  }
  function normalizeEditableQuestionType(
    value: string
  ): Api.Bigo.UpdateWrongBookItemRequest['type'] {
    return ['single', 'multi', 'judge', 'blank', 'open'].includes(value)
      ? (value as Api.Bigo.UpdateWrongBookItemRequest['type'])
      : 'open'
  }
  function ensureMinimumOptions(options: string[]): string[] {
    const result = [...options]
    while (result.length < 2) result.push('')
    return result
  }
  function handleItemEditTypeChange(type: Api.Bigo.UpdateWrongBookItemRequest['type']): void {
    if (type === 'judge') {
      itemEditForm.options = ['正确', '错误']
    } else if (type === 'single' || type === 'multi') {
      itemEditForm.options = ensureMinimumOptions(itemEditForm.options)
    } else {
      itemEditForm.options = []
    }
  }
  function addItemEditOption(): void {
    if (itemEditForm.options.length < 20) itemEditForm.options.push('')
  }
  function removeItemEditOption(index: number): void {
    if (itemEditForm.options.length > 2) itemEditForm.options.splice(index, 1)
  }
  const uploadQuestionImage = async (file: File): Promise<string> => {
    const result = await fetchUploadImage(file)
    return result.url
  }
  async function saveItemEdit(): Promise<void> {
    const bookId = selectedBookId.value
    const item = editingItem.value
    if (!bookId || !item) return
    const title = itemEditForm.title.trim()
    if (!title) {
      ElMessage.warning('请输入题干')
      return
    }
    const options = itemEditForm.options.map((option) => option.trim()).filter(Boolean)
    if (itemEditNeedsOptions.value && options.length < 2) {
      ElMessage.warning('选择题或判断题至少需要 2 个选项')
      return
    }
    savingItemEdit.value = true
    try {
      const updated = normalizeWrongBookItem(
        await fetchUpdateWrongBookItem(bookId, item.id, {
          ...itemEditForm,
          title,
          chapter: itemEditForm.chapter.trim(),
          options,
          answer: itemEditForm.answer.trim(),
          analysis: itemEditForm.analysis.trim()
        })
      )
      items.value = items.value.map((current) => (current.id === updated.id ? updated : current))
      itemEditDialogVisible.value = false
      editingItem.value = undefined
      ElMessage.success('错题内容已更新，后续复习和新导出的试卷将使用修正内容')
    } finally {
      savingItemEdit.value = false
    }
  }
  function openMoveDialog(item: Api.Bigo.WrongBookItem): void {
    if (!moveTargetBooks.value.length) {
      ElMessage.warning('请先创建另一个错题本')
      return
    }
    itemToMove.value = item
    moveTargetBookId.value = moveTargetBooks.value[0]?.id
    moveDialogVisible.value = true
  }
  async function moveItem(): Promise<void> {
    const sourceBookId = selectedBookId.value
    const item = itemToMove.value
    const targetBookId = moveTargetBookId.value
    if (!sourceBookId || !item || !targetBookId) {
      ElMessage.warning('请选择目标错题本')
      return
    }
    const targetName = moveTargetBook.value?.name || '目标错题本'
    movingItem.value = true
    try {
      await fetchMoveWrongBookItem(sourceBookId, item.id, targetBookId)
      moveDialogVisible.value = false
      await Promise.all([loadItems(), loadBooks()])
      ElMessage.success(`已移动到“${targetName}”`)
    } finally {
      movingItem.value = false
    }
  }
  async function exportWrongBookPDF(): Promise<void> {
    const bookId = selectedBookId.value
    if (!bookId) return
    exporting.value = true
    try {
      const result = await fetchExportCustomWrongBookPdf(bookId, {
        dueOnly: exportDueOnly.value,
        includeAnswerSheet: exportIncludeAnswers.value
      })
      const objectURL = URL.createObjectURL(result.blob)
      const anchor = document.createElement('a')
      anchor.href = objectURL
      anchor.download = buildPaperDownloadFilename(
        `${selectedBook.value?.name || '错题本'}-错题复习`,
        result.paperCode
      )
      document.body.appendChild(anchor)
      anchor.click()
      anchor.remove()
      URL.revokeObjectURL(objectURL)
      exportDialogVisible.value = false
      ElMessage.success(
        `已导出 ${result.questionCount} 道错题，试卷编号 ${result.paperCode || '已生成'}；打印作答后可到“考试中心”提交阅卷`
      )
    } catch (error) {
      ElMessage.error(error instanceof Error ? error.message : '导出错题本失败')
    } finally {
      exporting.value = false
    }
  }
  async function recordReview(item: Api.Bigo.WrongBookItem, correct: boolean): Promise<void> {
    if (!selectedBookId.value) return
    const updated = await fetchReviewWrongBookItem(selectedBookId.value, item.id, correct)
    items.value =
      !includeMastered.value && updated.mastered
        ? items.value.filter((current) => current.id !== item.id)
        : items.value.map((current) => (current.id === item.id ? updated : current))
    await loadBooks()
    ElMessage.success(
      correct
        ? updated.mastered
          ? '已完成全部复习阶段'
          : '已进入下一复习阶段'
        : '已重置，将从第一阶段重新复习'
    )
  }
  async function testEmail(): Promise<void> {
    if (!editingBook.value) return
    testingEmail.value = true
    try {
      await fetchTestWrongBookReminder(editingBook.value.id)
      ElMessage.success('测试邮件已发送')
    } finally {
      testingEmail.value = false
    }
  }
  function goToQuestion(item: Api.Bigo.WrongBookItem): void {
    if (!item.bankId) return
    router.push({
      name: 'UserPractice',
      params: { bankId: String(item.bankId) },
      query: { mode: 'wrong', questionId: item.questionId ? String(item.questionId) : undefined }
    })
  }
  function sourceLabel(source: Api.Bigo.WrongBookItem['sourceType']): string {
    return { automatic: '答错收录', manual: '手动收录', ai: 'AI 录入' }[source]
  }
  function questionTypeLabel(type: string): string {
    return (
      {
        all: '全部题型',
        single: '单选题',
        multi: '多选题',
        judge: '判断题',
        blank: '填空题',
        open: '简答题'
      }[type] || '其他题型'
    )
  }
  function reviewStatus(item: Api.Bigo.WrongBookItem): string {
    if (item.mastered) return '已完成全部复习阶段'
    if (item.reminderDue) return `第 ${item.reviewStage + 1} 阶段已到期`
    if (item.nextReviewAt) return `第 ${item.reviewStage + 1} 阶段 · ${item.nextReviewAt} 复习`
    return '未启用定期复习'
  }
  async function handleAIRecorded(bookId: number): Promise<void> {
    await loadBooks()
    if (selectedBookId.value === bookId) await loadItems()
  }
  watch([selectedBookId, includeMastered, reviewScope, questionTypeFilter], () => void loadItems())
  onMounted(() => void loadBooks())
  let activatedOnce = false
  onActivated(() => {
    if (activatedOnce) void refresh()
    activatedOnce = true
  })
</script>

<style lang="scss" scoped>
  .book-manager {
    padding: 24px;
    margin-bottom: 18px;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 14px;
  }
  .ai-recorder-fab {
    position: fixed;
    right: 24px;
    bottom: 100px;
    z-index: 1000;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 48px;
    height: 48px;
    padding: 0;
    font-size: 21px;
    color: #2563eb;
    cursor: pointer;
    background: #fff;
    border: 1px solid #bfdbfe;
    border-radius: 50%;
    box-shadow: 0 8px 22px rgb(15 23 42 / 14%);
    transition:
      color 0.18s ease,
      background-color 0.18s ease,
      border-color 0.18s ease,
      transform 0.18s ease;

    &:hover {
      color: #1d4ed8;
      background: #eff6ff;
      border-color: #93c5fd;
      transform: translateY(-1px);
    }

    &:focus-visible {
      outline: 3px solid rgb(59 130 246 / 28%);
      outline-offset: 2px;
    }
  }
  .ai-fab-mark {
    position: absolute;
    top: -4px;
    right: -4px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 22px;
    height: 18px;
    padding: 0 4px;
    font-size: 9px;
    font-weight: 700;
    line-height: 1;
    color: #fff;
    letter-spacing: 0.02em;
    background: #2563eb;
    border: 2px solid #fff;
    border-radius: 9px;
  }
  .manager-header,
  .detail-heading,
  .item-topline,
  .item-footer,
  .setting-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }
  .manager-header {
    margin-bottom: 20px;
    h2 {
      margin: 5px 0;
      font-size: 22px;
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
  .manager-actions,
  .default-import-setting {
    display: flex;
    gap: 10px;
    align-items: center;
  }
  .default-import-setting {
    font-size: 12px;
    color: #64748b;
    :deep(.el-select) {
      width: 180px;
    }
  }
  .manager-grid {
    display: grid;
    grid-template-columns: 280px minmax(0, 1fr);
    gap: 20px;
    min-height: 320px;
  }
  .book-list,
  .item-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .book-card {
    display: flex;
    gap: 10px;
    align-items: center;
    width: 100%;
    padding: 13px;
    text-align: left;
    cursor: pointer;
    background: #f8fafc;
    border: 1px solid transparent;
    border-radius: 10px;
    &.active {
      background: #eff6ff;
      border-color: #93c5fd;
    }
  }
  .book-icon {
    display: grid;
    flex: none;
    width: 34px;
    height: 34px;
    color: #2563eb;
    background: #dbeafe;
    border-radius: 8px;
    place-items: center;
  }
  .book-copy {
    min-width: 0;
    strong {
      display: flex;
      gap: 6px;
      align-items: center;
      color: #1e293b;
    }
    small {
      display: block;
      margin-top: 4px;
      color: #64748b;
    }
  }
  .book-card :deep(.el-badge) {
    margin-left: auto;
  }
  .book-detail {
    min-width: 0;
    padding-left: 20px;
    border-left: 1px solid #e5e7eb;
  }
  .detail-heading {
    align-items: flex-start;
    margin-bottom: 16px;
    h3 {
      margin: 0;
      font-size: 20px;
      color: #0f172a;
    }
    p {
      margin: 7px 0 0;
      color: #64748b;
    }
  }
  .title-row,
  .tag-row,
  .action-row,
  .item-top-actions {
    display: flex;
    gap: 8px;
    align-items: center;
  }
  .move-book-option {
    display: flex;
    align-items: center;
    justify-content: space-between;
    small {
      margin-left: 16px;
      color: #94a3b8;
    }
  }
  .schedule-line {
    margin-top: 8px;
    font-size: 12px;
    color: #2563eb;
  }
  .stats-row {
    display: grid;
    grid-template-columns: repeat(3, minmax(90px, 1fr)) repeat(3, auto);
    gap: 10px;
    padding: 12px;
    margin-bottom: 16px;
    background: #f8fafc;
    border-radius: 10px;
    > div {
      display: flex;
      flex-direction: column;
      span {
        font-size: 12px;
        color: #64748b;
      }
      strong {
        margin-top: 3px;
        font-size: 20px;
        color: #0f172a;
      }
    }
    .due strong {
      color: #dc2626;
    }
    label {
      display: flex;
      gap: 7px;
      align-items: center;
      font-size: 12px;
      color: #64748b;
    }
    .review-filter :deep(.el-select),
    .question-type-filter :deep(.el-select) {
      width: 126px;
    }
  }
  .item-list {
    gap: 12px;
    min-height: 180px;
  }
  .item-edit-form {
    margin-top: 18px;
  }
  .item-edit-meta {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 14px;
  }
  .item-edit-options {
    display: flex;
    flex-direction: column;
    gap: 10px;
    width: 100%;
  }
  .item-edit-option {
    display: grid;
    grid-template-columns: 24px minmax(0, 1fr) 42px;
    gap: 8px;
    align-items: center;
    > span {
      font-weight: 600;
      color: #475569;
      text-align: center;
    }
  }
  .original-image-setting {
    padding: 14px;
    background: #f8fafc;
    border: 1px solid #e5e7eb;
    border-radius: 10px;
  }
  .review-item {
    padding: 16px;
    border: 1px solid #e5e7eb;
    border-radius: 10px;
    &.mastered {
      opacity: 0.72;
    }
  }
  .item-title {
    margin-top: 12px;
    font-size: 15px;
    line-height: 1.7;
    color: #1e293b;
  }
  .item-options {
    padding-left: 24px;
    color: #475569;
  }
  .item-images {
    display: flex;
    gap: 8px;
    margin-top: 10px;
    :deep(.el-image) {
      width: 96px;
      height: 72px;
      border-radius: 6px;
    }
  }
  .answer-collapse {
    margin-top: 10px;
    border-top: 0;
  }
  .answer-block {
    padding: 8px 12px;
    margin-bottom: 8px;
    background: #f8fafc;
    border-radius: 8px;
  }
  .item-footer {
    gap: 12px;
    padding-top: 12px;
    margin-top: 8px;
    border-top: 1px solid #f1f5f9;
    > span {
      font-size: 12px;
      color: #64748b;
    }
  }
  .setting-row {
    padding: 12px 0;
    margin-bottom: 14px;
    border-bottom: 1px solid #eef2f7;
    strong,
    small {
      display: block;
    }
    small {
      margin-top: 4px;
      color: #94a3b8;
    }
  }
  .form-hint {
    margin-top: 6px;
    font-size: 12px;
    color: #94a3b8;
  }
  @media (max-width: 900px) {
    .manager-grid {
      grid-template-columns: 1fr;
    }
    .book-detail {
      padding: 18px 0 0;
      border-top: 1px solid #e5e7eb;
      border-left: 0;
    }
    .stats-row {
      grid-template-columns: repeat(3, 1fr);
      label {
        grid-column: 1 / -1;
      }
      .review-filter,
      .question-type-filter {
        width: 100%;
        min-width: 0;
      }
      .review-filter :deep(.el-select),
      .question-type-filter :deep(.el-select) {
        flex: 1;
        width: auto;
      }
    }
  }
  @media (max-width: 640px) {
    .book-manager {
      padding: 16px;
    }
    .manager-header,
    .detail-heading,
    .item-footer {
      gap: 12px;
      align-items: stretch;
      flex-direction: column;
    }
    .manager-actions,
    .default-import-setting {
      width: 100%;
    }
    .manager-actions {
      align-items: stretch;
      flex-direction: column;
    }
    .default-import-setting :deep(.el-select) {
      flex: 1;
      width: auto;
    }
    .item-footer .action-row {
      flex-wrap: wrap;
    }
    .item-edit-meta {
      grid-template-columns: 1fr;
      gap: 0;
    }
    .item-edit-option {
      grid-template-columns: 20px minmax(0, 1fr) 38px;
      gap: 6px;
    }
    :global(.wrong-book-item-editor-dialog) {
      width: calc(100vw - 24px) !important;
      margin-top: 12px !important;
      margin-bottom: 12px !important;
    }
    .ai-recorder-fab {
      right: 16px;
      bottom: 88px;
    }
  }
</style>
