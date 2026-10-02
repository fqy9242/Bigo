<template>
  <div class="question-search-page">
    <main class="search-shell">
      <header class="search-hero">
        <div class="hero-copy">
          <span class="hero-kicker"
            ><ElIcon><Search /></ElIcon> 全库检索</span
          >
          <h1>搜索题目</h1>
          <p>在你的题库和公开题库中查找题干、选项、答案或解析，并直接定位练习。</p>
        </div>
        <div class="hero-stat" aria-label="搜索结果统计">
          <span>匹配题目</span>
          <strong>{{ searched ? total : '—' }}</strong>
          <small>{{
            searched ? `当前页来自 ${matchedBankCount} 个题库` : '输入关键词开始搜索'
          }}</small>
        </div>
      </header>

      <section class="search-panel">
        <div class="search-row">
          <ElInput
            v-model="keyword"
            size="large"
            clearable
            autofocus
            maxlength="100"
            placeholder="输入题干、知识点、答案或解析关键词"
            @keyup.enter="submitSearch"
            @clear="clearSearch"
          >
            <template #prefix
              ><ElIcon><Search /></ElIcon
            ></template>
          </ElInput>
          <ElButton type="primary" size="large" :loading="loading" @click="submitSearch">
            搜索
          </ElButton>
        </div>

        <div class="filter-row">
          <span class="filter-label"
            ><ElIcon><Filter /></ElIcon>筛选</span
          >
          <ElSelect v-model="typeFilter" placeholder="全部题型" clearable @change="filterChanged">
            <ElOption
              v-for="option in typeOptions"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </ElSelect>
          <ElSelect
            v-model="bankFilter"
            placeholder="全部题库"
            clearable
            filterable
            @change="filterChanged"
          >
            <ElOption
              v-for="bank in bankOptions"
              :key="bank.id"
              :label="bank.name"
              :value="bank.id"
            />
          </ElSelect>
          <span v-if="searched" class="result-summary">共找到 {{ total }} 道题</span>
        </div>
      </section>

      <section v-loading="loading" class="result-panel">
        <template v-if="results.length">
          <article v-for="item in results" :key="`${item.bankId}-${item.id}`" class="result-card">
            <div class="result-main">
              <div class="result-meta">
                <ElTag size="small" effect="plain">{{ typeLabel(item.type) }}</ElTag>
                <span>{{ item.subjectName || '未设置科目' }}</span>
                <i>/</i>
                <span>{{ item.categoryName || item.chapter || '未设置章节' }}</span>
              </div>
              <div
                class="question-preview markdown-body"
                v-highlight
                v-html="renderQuestionMarkdown(item.title)"
              />
              <div class="bank-line">
                <span class="bank-icon"
                  ><ElIcon><Collection /></ElIcon
                ></span>
                <div>
                  <strong>{{ item.bankName }}</strong>
                  <small>#{{ item.id }}</small>
                </div>
              </div>
            </div>
            <aside class="result-actions">
              <span :class="['question-state', stateClass(item)]">
                <ElIcon><component :is="stateIcon(item)" /></ElIcon>
                {{ stateLabel(item) }}
              </span>
              <ElButton type="primary" @click="openQuestion(item)">
                <ElIcon><Reading /></ElIcon>定位练习
              </ElButton>
            </aside>
          </article>
        </template>

        <div v-else-if="searched && !loading" class="empty-result">
          <span
            ><ElIcon><Search /></ElIcon
          ></span>
          <h2>没有找到相关题目</h2>
          <p>换一个更短的关键词，或清除题型、题库筛选后再试。</p>
          <ElButton @click="resetFilters">清除筛选</ElButton>
        </div>

        <div v-else-if="!loading" class="search-guide">
          <span
            ><ElIcon><Reading /></ElIcon
          ></span>
          <div>
            <h2>快速找到想练的题</h2>
            <p>可以搜索知识点名称、题干片段、选项内容，也可以按题型和题库缩小范围。</p>
          </div>
        </div>

        <div v-if="total > pageSize" class="pagination-row">
          <ElPagination
            v-model:current-page="currentPage"
            :page-size="pageSize"
            :total="total"
            layout="prev, pager, next"
            background
            @current-change="loadResults"
          />
        </div>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
  import { fetchBankList, fetchQuestionSearch } from '@/api/bigo'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'
  import {
    CircleCheck,
    CircleClose,
    Clock,
    Collection,
    Filter,
    Reading,
    Search
  } from '@element-plus/icons-vue'

  defineOptions({ name: 'BigoQuestionSearch' })

  const route = useRoute()
  const router = useRouter()
  const keyword = ref(String(route.query.q || ''))
  const submittedKeyword = ref('')
  const typeFilter = ref(String(route.query.type || ''))
  const bankFilter = ref<number | undefined>(
    Number(route.query.bankId || 0) > 0 ? Number(route.query.bankId) : undefined
  )
  const results = ref<Api.Bigo.QuestionSearchItem[]>([])
  const bankOptions = ref<Api.Bigo.BankItem[]>([])
  const total = ref(0)
  const currentPage = ref(1)
  const pageSize = 12
  const loading = ref(false)
  const searched = ref(false)

  const typeOptions = [
    { label: '单选题', value: 'single' },
    { label: '多选题', value: 'multi' },
    { label: '判断题', value: 'judge' },
    { label: '填空题', value: 'blank' },
    { label: '问答题', value: 'open' }
  ]

  const matchedBankCount = computed(() => new Set(results.value.map((item) => item.bankId)).size)

  function typeLabel(type: string): string {
    return (
      typeOptions.find((item) => item.value === String(type || '').toLowerCase())?.label ||
      '其他题型'
    )
  }

  function stateLabel(item: Api.Bigo.QuestionSearchItem): string {
    if (item.correct === true) return '已答对'
    if (item.correct === false) return '待复习'
    return item.completed ? '已作答' : '未作答'
  }

  function stateClass(item: Api.Bigo.QuestionSearchItem): string {
    if (item.correct === true) return 'is-correct'
    if (item.correct === false) return 'is-wrong'
    return 'is-pending'
  }

  function stateIcon(item: Api.Bigo.QuestionSearchItem) {
    if (item.correct === true) return CircleCheck
    if (item.correct === false) return CircleClose
    return Clock
  }

  async function loadBanks(): Promise<void> {
    const [owned, published] = await Promise.all([fetchBankList('all'), fetchBankList('public')])
    const unique = new Map<number, Api.Bigo.BankItem>()
    ;[...(owned || []), ...(published || [])].forEach((bank) => unique.set(bank.id, bank))
    bankOptions.value = Array.from(unique.values()).sort((left, right) =>
      left.name.localeCompare(right.name, 'zh-CN')
    )
  }

  async function loadResults(): Promise<void> {
    if (!submittedKeyword.value) return
    loading.value = true
    try {
      const response = await fetchQuestionSearch({
        current: currentPage.value,
        size: pageSize,
        keyword: submittedKeyword.value,
        type: typeFilter.value || undefined,
        bankId: bankFilter.value
      })
      results.value = response.records || []
      total.value = Number(response.total || 0)
      searched.value = true
      await router.replace({
        query: {
          q: submittedKeyword.value,
          ...(typeFilter.value ? { type: typeFilter.value } : {}),
          ...(bankFilter.value ? { bankId: String(bankFilter.value) } : {})
        }
      })
    } finally {
      loading.value = false
    }
  }

  function submitSearch(): void {
    const value = keyword.value.trim()
    if (!value) {
      ElMessage.warning('请输入要搜索的内容')
      return
    }
    submittedKeyword.value = value
    currentPage.value = 1
    loadResults()
  }

  function filterChanged(): void {
    if (!submittedKeyword.value) return
    currentPage.value = 1
    loadResults()
  }

  function clearSearch(): void {
    submittedKeyword.value = ''
    results.value = []
    total.value = 0
    searched.value = false
    currentPage.value = 1
    router.replace({ query: {} })
  }

  function resetFilters(): void {
    typeFilter.value = ''
    bankFilter.value = undefined
    if (submittedKeyword.value) {
      currentPage.value = 1
      loadResults()
    }
  }

  function openQuestion(item: Api.Bigo.QuestionSearchItem): void {
    router.push({
      name: 'UserPractice',
      params: { bankId: String(item.bankId) },
      query: { mode: 'sequential', questionId: String(item.id) }
    })
  }

  onMounted(async () => {
    await loadBanks()
    if (keyword.value.trim()) {
      submittedKeyword.value = keyword.value.trim()
      await loadResults()
    }
  })

  watch(
    () => route.query.q,
    async (value) => {
      const nextKeyword = String(Array.isArray(value) ? value[0] || '' : value || '').trim()
      if (!nextKeyword) {
        keyword.value = ''
        submittedKeyword.value = ''
        results.value = []
        total.value = 0
        searched.value = false
        currentPage.value = 1
        return
      }
      if (nextKeyword === submittedKeyword.value) return
      keyword.value = nextKeyword
      submittedKeyword.value = nextKeyword
      currentPage.value = 1
      await loadResults()
    }
  )
</script>

<style lang="scss" scoped>
  .question-search-page {
    min-height: calc(100vh - 120px);
    padding: 20px;
    color: #0f172a;
    background: #f6f8fb;
  }

  .search-shell {
    width: min(1120px, 100%);
    margin: 0 auto;
  }

  .search-hero {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 180px;
    gap: 24px;
    align-items: center;
    padding: 24px 26px;
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    box-shadow: 0 8px 24px rgb(15 23 42 / 4%);
  }

  .hero-kicker {
    display: inline-flex;
    gap: 6px;
    align-items: center;
    font-size: 12px;
    font-weight: 700;
    color: #2563eb;
    letter-spacing: 0.08em;
  }

  .hero-copy h1 {
    margin: 10px 0 6px;
    font-size: 28px;
    line-height: 1.2;
  }

  .hero-copy p {
    margin: 0;
    font-size: 14px;
    line-height: 1.7;
    color: #64748b;
  }

  .hero-stat {
    display: flex;
    min-height: 112px;
    padding: 16px;
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 10px;
    flex-direction: column;
    justify-content: center;
  }

  .hero-stat span,
  .hero-stat small {
    font-size: 12px;
    color: #64748b;
  }

  .hero-stat strong {
    margin: 5px 0;
    font-size: 28px;
    line-height: 1;
  }

  .search-panel,
  .result-panel {
    padding: 20px;
    margin-top: 14px;
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
  }

  .search-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 96px;
    gap: 10px;
  }

  .search-row :deep(.el-input__wrapper) {
    padding: 0 14px;
    box-shadow: 0 0 0 1px #cbd5e1 inset;
  }

  .filter-row {
    display: flex;
    gap: 10px;
    align-items: center;
    margin-top: 14px;
  }

  .filter-row :deep(.el-select) {
    width: 180px;
  }

  .filter-label {
    display: inline-flex;
    gap: 5px;
    align-items: center;
    font-size: 13px;
    color: #64748b;
  }

  .result-summary {
    margin-left: auto;
    font-size: 13px;
    color: #64748b;
  }

  .result-panel {
    min-height: 330px;
  }

  .result-card {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 132px;
    gap: 18px;
    padding: 18px 4px;
    border-bottom: 1px solid #eef2f7;
  }

  .result-card:first-child {
    padding-top: 2px;
  }

  .result-card:last-child {
    padding-bottom: 2px;
    border-bottom: 0;
  }

  .result-main {
    min-width: 0;
  }

  .result-meta {
    display: flex;
    gap: 7px;
    align-items: center;
    min-width: 0;
    font-size: 12px;
    color: #64748b;
  }

  .result-meta span:not(.el-tag) {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .result-meta i {
    color: #cbd5e1;
    font-style: normal;
  }

  .question-preview {
    margin: 12px 0;
    overflow: hidden;
    font-size: 15px;
    line-height: 1.75;
    color: #1e293b;
  }

  .question-preview :deep(p) {
    margin: 0 0 6px;
  }

  .question-preview :deep(img) {
    width: auto;
    max-width: min(100%, 420px);
    max-height: 140px;
    object-fit: contain;
    border: 1px solid #e2e8f0;
    border-radius: 6px;
  }

  .bank-line {
    display: flex;
    gap: 9px;
    align-items: center;
  }

  .bank-icon {
    display: grid;
    width: 30px;
    height: 30px;
    color: #2563eb;
    background: #eff6ff;
    border-radius: 7px;
    place-items: center;
  }

  .bank-line > div {
    display: flex;
    min-width: 0;
    flex-direction: column;
  }

  .bank-line strong {
    overflow: hidden;
    font-size: 13px;
    color: #334155;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .bank-line small {
    margin-top: 2px;
    color: #94a3b8;
  }

  .result-actions {
    display: flex;
    gap: 12px;
    align-items: flex-end;
    flex-direction: column;
    justify-content: center;
  }

  .question-state {
    display: inline-flex;
    gap: 5px;
    align-items: center;
    font-size: 12px;
    color: #64748b;
  }

  .question-state.is-correct {
    color: #15803d;
  }
  .question-state.is-wrong {
    color: #dc2626;
  }

  .empty-result,
  .search-guide {
    display: grid;
    min-height: 290px;
    text-align: center;
    place-content: center;
  }

  .empty-result > span,
  .search-guide > span {
    display: grid;
    width: 48px;
    height: 48px;
    margin: 0 auto 12px;
    font-size: 22px;
    color: #2563eb;
    background: #eff6ff;
    border-radius: 12px;
    place-items: center;
  }

  .empty-result h2,
  .search-guide h2 {
    margin: 0;
    font-size: 18px;
  }

  .empty-result p,
  .search-guide p {
    max-width: 520px;
    margin: 8px auto 16px;
    font-size: 13px;
    line-height: 1.7;
    color: #64748b;
  }

  .pagination-row {
    display: flex;
    justify-content: center;
    padding-top: 18px;
    margin-top: 16px;
    border-top: 1px solid #eef2f7;
  }

  @media (max-width: 768px) {
    .question-search-page {
      padding: 12px;
    }

    .search-hero {
      grid-template-columns: minmax(0, 1fr);
      gap: 14px;
      padding: 18px;
    }

    .hero-copy h1 {
      margin-top: 8px;
      font-size: 24px;
    }

    .hero-stat {
      display: grid;
      grid-template-columns: minmax(0, 1fr) auto;
      min-height: 74px;
      padding: 13px 14px;
    }

    .hero-stat strong {
      grid-row: 1 / 3;
      grid-column: 2;
      align-self: center;
      font-size: 24px;
    }

    .search-panel,
    .result-panel {
      padding: 14px;
      margin-top: 10px;
      border-radius: 10px;
    }

    .search-row {
      grid-template-columns: minmax(0, 1fr);
    }

    .search-row > .el-button {
      width: 100%;
    }

    .filter-row {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    .filter-label,
    .result-summary {
      grid-column: 1 / -1;
      margin-left: 0;
    }

    .filter-row :deep(.el-select) {
      width: 100%;
    }

    .result-card {
      grid-template-columns: minmax(0, 1fr);
      gap: 12px;
      padding: 16px 0;
    }

    .result-actions {
      align-items: center;
      flex-direction: row;
      justify-content: space-between;
    }

    .question-preview {
      font-size: 14px;
    }
  }

  @media (max-width: 420px) {
    .filter-row {
      grid-template-columns: minmax(0, 1fr);
    }

    .result-meta {
      align-items: flex-start;
      flex-wrap: wrap;
    }

    .result-actions .el-button {
      min-height: 40px;
    }
  }
</style>
