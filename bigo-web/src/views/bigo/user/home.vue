<template>
  <div class="user-home-page" data-test="today-workspace">
    <header class="home-heading">
      <div class="home-heading-copy">
        <span class="home-date">{{ todayLabel }}</span>
        <h1>{{ greeting }}{{ profile?.name ? `，${profile.name}` : '' }}</h1>
        <p>今天先完成最重要的一件事。</p>
      </div>
      <ElButton class="home-refresh" text circle aria-label="刷新学习概览" title="刷新学习概览" :loading="loading" @click="refreshAll">
        <ElIcon><Refresh /></ElIcon>
      </ElButton>
    </header>

    <HomeCountdown :refresh-token="countdownRefreshToken" />

    <section class="today-desk" aria-label="今日学习">
      <article class="daily-panel">
        <div class="section-heading">
          <div class="heading-icon is-primary"><ElIcon><Timer /></ElIcon></div>
          <div>
            <span class="section-kicker">TODAY</span>
            <h2>每日一题</h2>
          </div>
          <div class="heading-actions">
            <ElButton v-if="dailyToday?.configured" text @click="openHistory">历史</ElButton>
            <ElButton text circle aria-label="设置每日一题" @click="openConfig">
              <ElIcon><Setting /></ElIcon>
            </ElButton>
          </div>
        </div>

        <div v-if="dailyError" class="desk-message is-error">
          <ElIcon><Warning /></ElIcon>
          <span>{{ dailyError }}</span>
          <ElButton text type="primary" @click="loadDailyToday">重试</ElButton>
        </div>
        <div v-else-if="!dailyToday?.configured" class="desk-empty">
          <div class="empty-mark"><ElIcon><Collection /></ElIcon></div>
          <strong>从题库里挑一道今天值得做的题</strong>
          <span>先设置来源和频率，之后每天打开首页就能直接开始。</span>
          <ElButton type="primary" @click="openConfig">设置每日一题</ElButton>
        </div>
        <div v-else-if="dailyToday?.config && !dailyToday.config.enabled" class="desk-empty is-quiet">
          <div class="empty-mark"><ElIcon><Timer /></ElIcon></div>
          <strong>每日一题已暂停</strong>
          <span>重新开启后，从下一次计划日期开始生成。</span>
          <ElButton plain type="primary" @click="openConfig">调整计划</ElButton>
        </div>
        <div v-else-if="!dailyToday?.scheduled" class="desk-empty is-quiet">
          <div class="empty-mark"><ElIcon><Calendar /></ElIcon></div>
          <strong>今天是计划休息日</strong>
          <span>可以去复习错题，或提前完成历史任务。</span>
          <ElButton plain @click="openHistory">查看历史</ElButton>
        </div>
        <div v-else-if="dailyToday?.assignment?.status === 'completed'" class="desk-complete">
          <div class="complete-icon"><ElIcon><Check /></ElIcon></div>
          <strong>今日练习已完成</strong>
          <span>{{ dailyToday.assignment.completedCount }} / {{ dailyToday.assignment.totalCount }} 题</span>
          <ElButton plain type="primary" @click="openHistory">查看记录</ElButton>
        </div>
        <div v-else-if="dailyToday?.assignment?.status === 'skipped'" class="desk-empty is-quiet">
          <div class="empty-mark"><ElIcon><Timer /></ElIcon></div>
          <strong>今日任务已跳过</strong>
          <span>明天会按当前计划生成新的题目。</span>
          <ElButton plain @click="openHistory">查看历史</ElButton>
        </div>
        <div v-else-if="dailyToday?.assignment" class="assignment-content">
          <div class="assignment-meta">
            <span>{{ dailyToday.assignment.bankName }}</span>
            <span>{{ dailyToday.assignment.completedCount }} / {{ dailyToday.assignment.totalCount }}</span>
          </div>
          <ElProgress :percentage="assignmentProgress" :show-text="false" :stroke-width="5" />
          <div v-if="currentDailyQuestion" class="question-preview markdown-body" v-highlight v-html="renderQuestionMarkdown(currentDailyQuestion.title)" />
          <div class="assignment-footer">
            <ElTag effect="plain">{{ questionTypeLabel(currentDailyQuestion?.type) }}</ElTag>
            <div class="assignment-actions">
              <ElButton text @click="skipDaily">今天跳过</ElButton>
              <ElButton type="primary" @click="startDaily">开始作答<ElIcon><ArrowRight /></ElIcon></ElButton>
            </div>
          </div>
        </div>
      </article>

      <article class="note-panel">
        <div class="section-heading">
          <div class="heading-icon is-note"><ElIcon><Notebook /></ElIcon></div>
          <div>
            <span class="section-kicker">NOTES</span>
            <h2>今日笔记</h2>
          </div>
          <div class="heading-actions">
            <ElButton text @click="goNotes()">全部笔记</ElButton>
          </div>
        </div>
        <div v-if="todayNote" class="note-preview">
          <strong>{{ todayNote.title || '无标题笔记' }}</strong>
          <p>{{ noteSummary(todayNote.content) }}</p>
          <time>{{ formatNoteTime(todayNote.updatedAt) }} 已保存</time>
          <div class="note-actions">
            <ElButton type="primary" plain @click="goNotes()">继续写</ElButton>
            <ElButton text @click="goNotes(true)">新建笔记</ElButton>
          </div>
        </div>
        <div v-else class="desk-empty is-note-empty">
          <div class="empty-mark"><ElIcon><EditPen /></ElIcon></div>
          <strong>把今天刚弄懂的事记下来</strong>
          <span>可以从一行结论、一道错题或一个公式开始。</span>
          <ElButton type="primary" plain @click="goNotes(true)">记一笔</ElButton>
        </div>
      </article>
    </section>

    <section class="quick-grid">
      <button type="button" class="quick-item memory-entry" @click="router.push({ name: 'UserMemoryCards' })">
        <span class="quick-icon is-memory"><ElIcon><Postcard /></ElIcon></span>
        <span class="quick-copy"><strong>记忆卡片</strong><small>{{ memoryHomeText(memorySummary) }}</small></span>
        <ElIcon class="quick-arrow"><ArrowRight /></ElIcon>
      </button>
      <button type="button" class="quick-item" @click="router.push({ name: 'UserPlans', query: { review: studyToday() } })">
        <span class="quick-icon is-todo"><ElIcon><Notebook /></ElIcon></span>
        <span class="quick-copy"><strong>每日复盘</strong><small>记下今日所学，整理知识导图</small></span>
        <ElIcon class="quick-arrow"><ArrowRight /></ElIcon>
      </button>
      <button type="button" class="quick-item" @click="router.push({ name: 'UserPlans' })">
        <span class="quick-icon is-bank"><ElIcon><Calendar /></ElIcon></span>
        <span class="quick-copy"><strong>学习规划</strong><small>任务、甘特图与思维导图</small></span>
        <ElIcon class="quick-arrow"><ArrowRight /></ElIcon>
      </button>
      <button type="button" class="quick-item" @click="todoVisible = true">
        <span class="quick-icon is-todo"><ElIcon><List /></ElIcon></span>
        <span class="quick-copy">
          <strong>待办事项</strong>
          <small>{{ todoSummary }}</small>
        </span>
        <span v-if="pendingTodoCount" class="quick-count">{{ pendingTodoCount > 99 ? '99+' : pendingTodoCount }}</span>
        <ElIcon class="quick-arrow"><ArrowRight /></ElIcon>
      </button>
      <button type="button" class="quick-item" @click="goWrongBook">
        <span class="quick-icon is-warning"><ElIcon><Warning /></ElIcon></span>
        <span class="quick-copy"><strong>到期错题</strong><small>{{ dueWrongCount }} 道需要复习</small></span>
        <ElIcon class="quick-arrow"><ArrowRight /></ElIcon>
      </button>
      <div class="quick-item recent-bank">
        <span class="quick-icon is-bank"><ElIcon><Collection /></ElIcon></span>
        <span class="quick-copy" v-if="homeStats?.recentBank"><strong>{{ homeStats.recentBank.name }}</strong><small>已完成 {{ homeStats.recentBank.progress || 0 }}%</small></span>
        <span class="quick-copy" v-else><strong>最近题库</strong><small>还没有开始练习</small></span>
        <ElButton v-if="homeStats?.recentBank" text type="primary" @click="goPractice(homeStats.recentBank.id)">继续</ElButton>
        <ElIcon v-else class="quick-arrow"><ArrowRight /></ElIcon>
      </div>
    </section>

    <section class="stats-strip" aria-label="学习数据">
      <div><span>今日刷题</span><strong>{{ homeStats?.questionsToday ?? 0 }}</strong></div>
      <div><span>学习时长</span><strong>{{ todayStudyDuration }}</strong></div>
      <div><span>正确率</span><strong>{{ formatNumber(profile?.accuracyRate ?? 0, 1) }}<small>%</small></strong></div>
      <div><span>学习天数</span><strong>{{ profile?.studyDays ?? 0 }}</strong></div>
    </section>

    <section v-if="statsAnalysis?.aiRecommendation?.content" class="recommendation-line">
      <ElIcon><DataAnalysis /></ElIcon>
      <span>{{ statsAnalysis.aiRecommendation.content }}</span>
    </section>

    <ElDrawer v-model="configVisible" title="每日一题" :size="drawerSize" destroy-on-close>
      <div class="config-drawer">
        <ElSteps :active="configStep" simple finish-status="success">
          <ElStep title="目标" />
          <ElStep title="来源" />
          <ElStep title="安排" />
        </ElSteps>

        <div class="config-step" :key="configStep">
          <template v-if="configStep === 0">
            <h3>选择今天的练习节奏</h3>
            <div class="preset-grid">
              <button v-for="preset in strategyPresets" :key="preset.value" type="button" class="preset-option" :class="{ active: configDraft.strategy === preset.value }" @click="applyStrategy(preset.value)">
                <strong>{{ preset.label }}</strong><span>{{ preset.description }}</span>
              </button>
            </div>
            <ElSwitch v-model="configDraft.enabled" active-text="启用每日一题" inactive-text="暂时暂停" />
          </template>

          <template v-else-if="configStep === 1">
            <h3>从哪些题库里选</h3>
            <ElForm label-position="top">
              <ElFormItem label="题库">
                <ElSelect v-model="configDraft.bankIds" multiple filterable collapse-tags placeholder="选择一个或多个题库" class="full-control">
                  <ElOption v-for="bank in banks" :key="bank.id" :label="bank.name" :value="bank.id" />
                </ElSelect>
              </ElFormItem>
              <ElFormItem label="题型">
                <ElCheckboxGroup v-model="configDraft.questionTypes" class="choice-grid">
                  <ElCheckbox v-for="item in questionTypeOptions" :key="item.value" :label="item.value">{{ item.label }}</ElCheckbox>
                </ElCheckboxGroup>
              </ElFormItem>
              <ElFormItem label="章节（可选）">
                <ElSelect v-model="configDraft.chapters" multiple filterable collapse-tags clearable placeholder="全部章节" class="full-control" :loading="chaptersLoading">
                  <ElOption v-for="chapter in availableChapters" :key="chapter" :label="chapter" :value="chapter" />
                </ElSelect>
              </ElFormItem>
            </ElForm>
          </template>

          <template v-else>
            <h3>安排每天怎么做</h3>
            <ElForm label-position="top">
              <ElFormItem label="每天题量">
                <ElInputNumber v-model="configDraft.questionCount" :min="1" :max="10" />
              </ElFormItem>
              <ElFormItem label="每周学习日">
                <div class="weekday-picker">
                  <ElCheckTag v-for="day in weekdays" :key="day.value" :checked="configDraft.weekdays.includes(day.value)" @change="toggleWeekday(day.value)">{{ day.label }}</ElCheckTag>
                </div>
              </ElFormItem>
              <ElFormItem label="最近多少天不重复">
                <ElInputNumber v-model="configDraft.avoidRepeatDays" :min="0" :max="3650" />
              </ElFormItem>
            </ElForm>
            <div class="config-summary"><ElIcon><Check /></ElIcon><span>{{ configSummary }}</span></div>
          </template>
        </div>

        <div class="config-footer">
          <ElButton v-if="configStep > 0" @click="configStep--">上一步</ElButton>
          <span />
          <ElButton v-if="configStep < 2" type="primary" @click="nextConfigStep">下一步</ElButton>
          <ElButton v-else type="primary" :loading="configSaving" @click="saveConfig">保存计划</ElButton>
        </div>
      </div>
    </ElDrawer>

    <ElDialog v-model="historyVisible" title="每日一题历史" width="620px" destroy-on-close>
      <div v-loading="historyLoading" class="history-list">
        <div v-for="item in historyItems" :key="item.id" class="history-item">
          <div><strong>{{ item.date }}</strong><span>{{ item.bankName }} · {{ item.totalCount }} 题</span></div>
          <ElTag :type="item.status === 'completed' ? 'success' : item.status === 'skipped' ? 'info' : 'warning'" effect="plain">{{ assignmentStatusLabel(item.status) }}</ElTag>
        </div>
        <ElEmpty v-if="!historyLoading && historyItems.length === 0" description="还没有历史任务" />
      </div>
    </ElDialog>

    <BigoTodoCenter v-model="todoVisible" @changed="todos = $event" />
  </div>
</template>

<script setup lang="ts">
  import { useMediaQuery } from '@vueuse/core'
  import { ArrowRight, Calendar, Check, Collection, DataAnalysis, EditPen, List, Notebook, Postcard, Refresh, Setting, Timer, Warning } from '@element-plus/icons-vue'
  import { fetchMemorySummary, type MemorySummary } from '@/api/memory-cards'
  import { useMemoryDay } from '@/composables/useMemoryDay'
  import { memoryHomeText } from '@/utils/bigo/memory-cards'
  import BigoTodoCenter from '@/components/business/bigo-todo-center/index.vue'
  import HomeCountdown from '@/components/business/home-countdown/index.vue'
  import { useUserStore } from '@/store/modules/user'
  import {
    fetchBankDetail,
    fetchBankList,
    fetchDailyNotes,
    fetchDailyQuestionConfig,
    fetchDailyQuestionHistory,
    fetchDailyQuestionToday,
    fetchHomeStats,
    fetchSaveDailyQuestionConfig,
    fetchSkipDailyQuestion,
    fetchStatsAnalysis,
    fetchProfile,
    fetchTodos,
    fetchWrongBooks
  } from '@/api/bigo'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'
  import { buildPracticeResumeQuery } from '@/utils/bigo/practice-session'
  import { studyToday } from '@/utils/bigo/study-plan'
  import { formatStudyDuration, STUDY_TIME_RECORDED_EVENT } from '@/utils/bigo/study-time'

  defineOptions({ name: 'BigoUserHome' })

  const router = useRouter()
  const userStore = useUserStore()
  const isCompact = useMediaQuery('(max-width: 720px)')
  const loading = ref(false)
  const countdownRefreshToken = ref(0)
  const homeStats = ref<Api.Bigo.HomeStats>()
  const profile = ref<Api.Bigo.Profile>()
  const statsAnalysis = ref<Api.Bigo.StatsAnalysis>()
  const banks = ref<Api.Bigo.BankItem[]>([])
  const wrongBooks = ref<Api.Bigo.WrongBook[]>([])
  const todayNote = ref<Api.Bigo.DailyNote>()
  const todos = ref<Api.Bigo.TodoItem[]>([])
  const todoVisible = ref(false)
  const memorySummary = ref<MemorySummary>()
  const memoryDay = useMemoryDay()
  let memoryRequest = 0
  async function refreshMemorySummary() {
    const version = ++memoryRequest
    const owner = userStore.info.userId
    const summary = await fetchMemorySummary().catch(() => undefined)
    if (version === memoryRequest && owner === userStore.info.userId) memorySummary.value = summary
  }
  watch(memoryDay, refreshMemorySummary)
  watch(() => userStore.info.userId, (owner) => {
    memorySummary.value = undefined
    if (owner) void refreshMemorySummary()
  })
  const dailyToday = ref<Api.Bigo.DailyQuestionToday>()
  const dailyError = ref('')
  const configVisible = ref(false)
  const configSaving = ref(false)
  const configStep = ref(0)
  const latestConfig = ref<Api.Bigo.DailyQuestionConfig>()
  const configDraft = reactive<Api.Bigo.SaveDailyQuestionConfigPayload>({
    enabled: true,
    bankIds: [],
    questionTypes: [],
    chapters: [],
    strategy: 'balanced',
    questionCount: 1,
    weekdays: [1, 2, 3, 4, 5, 6, 7],
    avoidRepeatDays: 30
  })
  const availableChapters = ref<string[]>([])
  const chaptersLoading = ref(false)
  const historyVisible = ref(false)
  const historyLoading = ref(false)
  const historyItems = ref<Api.Bigo.DailyQuestionAssignment[]>([])
  let homeActivated = false

  const drawerSize = computed(() => (isCompact.value ? '100%' : '720px'))
  const todayLabel = computed(() => new Date().toLocaleDateString('zh-CN', { year: 'numeric', month: 'long', day: 'numeric', weekday: 'long' }))
  const greeting = computed(() => {
    const hour = new Date().getHours()
    return hour < 6 ? '早上好' : hour < 12 ? '上午好' : hour < 18 ? '下午好' : '晚上好'
  })
  const dueWrongCount = computed(() => wrongBooks.value.reduce((sum, item) => sum + Number(item.dueCount || 0), 0))
  const pendingTodos = computed(() => todos.value.filter((item) => item.status === 'pending'))
  const pendingTodoCount = computed(() => pendingTodos.value.length)
  const todoSummary = computed(() => {
    if (!pendingTodoCount.value) return '今天没有未完成事项'
    const overdue = pendingTodos.value.filter((item) => isTodoBeforeToday(item.dueAt)).length
    const today = pendingTodos.value.filter((item) => isTodoToday(item.dueAt)).length
    if (overdue) return `${overdue} 项已逾期，先处理重要事项`
    if (today) return `今天还有 ${today} 项待完成`
    return `共有 ${pendingTodoCount.value} 项待完成`
  })
  const currentDailyQuestion = computed(() => {
    const questions = dailyToday.value?.assignment?.questions || []
    const completed = new Set(dailyToday.value?.assignment?.completedQuestionIds || [])
    return questions.find((question) => !completed.has(question.id)) || questions[0]
  })
  const assignmentProgress = computed(() => {
    const assignment = dailyToday.value?.assignment
    return assignment?.totalCount ? Math.round((assignment.completedCount / assignment.totalCount) * 100) : 0
  })
  const todayStudyDuration = computed(() => formatStudyDuration(
    Number(homeStats.value?.studySecondsToday || 0) ||
      Math.round(Number(homeStats.value?.studyHoursToday || 0) * 3600)
  ))
  const configSummary = computed(() => {
    const bankCount = configDraft.bankIds.length
    const dayCount = configDraft.weekdays.length
    const strategy = strategyPresets.find((item) => item.value === configDraft.strategy)?.label || '均衡练习'
    return `${strategy} · ${bankCount ? `已选 ${bankCount} 个题库` : '尚未选择题库'} · 每天 ${configDraft.questionCount} 题 · 每周 ${dayCount} 天`
  })

  const strategyPresets: Array<{ value: Api.Bigo.DailyQuestionStrategy; label: string; description: string }> = [
    { value: 'balanced', label: '均衡练习', description: '在新题、错题和薄弱题之间保持平衡' },
    { value: 'unanswered_first', label: '新题优先', description: '优先安排还没有完整作答过的题目' },
    { value: 'wrong_first', label: '错题强化', description: '优先回到曾经答错或正在复习的题目' },
    { value: 'random', label: '随机抽取', description: '从符合条件的题目中稳定随机选择' }
  ]
  const questionTypeOptions = [
    { value: 'single', label: '单选' },
    { value: 'multi', label: '多选' },
    { value: 'judge', label: '判断' },
    { value: 'blank', label: '填空' },
    { value: 'open', label: '大题' }
  ]
  const weekdays = [
    { value: 1, label: '一' }, { value: 2, label: '二' }, { value: 3, label: '三' },
    { value: 4, label: '四' }, { value: 5, label: '五' }, { value: 6, label: '六' }, { value: 7, label: '日' }
  ]

  async function loadDailyToday(): Promise<void> {
    dailyError.value = ''
    try {
      dailyToday.value = await fetchDailyQuestionToday()
    } catch (error) {
      dailyError.value = error instanceof Error ? error.message : '每日一题暂时无法加载'
    }
  }

  async function refreshAll(): Promise<void> {
    countdownRefreshToken.value++
    void refreshMemorySummary()
    loading.value = true
    const results = await Promise.allSettled([
      fetchHomeStats(), fetchProfile(), fetchStatsAnalysis(), fetchBankList('all'), fetchWrongBooks(), fetchDailyNotes(todayDate()), fetchTodos()
    ])
    const [home, userProfile, analysis, bankResult, wrongResult, noteResult, todoResult] = results
    if (home.status === 'fulfilled') homeStats.value = home.value
    if (userProfile.status === 'fulfilled') profile.value = userProfile.value
    if (analysis.status === 'fulfilled') statsAnalysis.value = analysis.value
    if (bankResult.status === 'fulfilled') banks.value = bankResult.value
    if (wrongResult.status === 'fulfilled') wrongBooks.value = wrongResult.value
    if (noteResult.status === 'fulfilled') todayNote.value = noteResult.value[0]
    if (todoResult.status === 'fulfilled') todos.value = todoResult.value
    await loadDailyToday()
    loading.value = false
  }

  async function openConfig(): Promise<void> {
    try {
      latestConfig.value = await fetchDailyQuestionConfig()
    } catch {
      latestConfig.value = undefined
    }
    const source = latestConfig.value
    Object.assign(configDraft, {
      enabled: source?.enabled ?? true,
      bankIds: [...(source?.bankIds?.length ? source.bankIds : homeStats.value?.recentBank ? [homeStats.value.recentBank.id] : banks.value.slice(0, 1).map((item) => item.id))],
      questionTypes: [...(source?.questionTypes || [])],
      chapters: [...(source?.chapters || [])],
      strategy: source?.strategy || 'balanced',
      questionCount: source?.questionCount || 1,
      weekdays: [...(source?.weekdays?.length ? source.weekdays : [1, 2, 3, 4, 5, 6, 7])],
      avoidRepeatDays: source?.avoidRepeatDays ?? 30
    })
    configStep.value = 0
    configVisible.value = true
    await loadChapters()
  }

  async function loadChapters(): Promise<void> {
    chaptersLoading.value = true
    try {
      const details = await Promise.all(configDraft.bankIds.map((id) => fetchBankDetail(id).catch(() => undefined)))
      availableChapters.value = Array.from(
        new Set(
          details.flatMap((detail) =>
            (detail?.questions || [])
              .map((question) => question.chapter)
              .filter((chapter): chapter is string => Boolean(chapter))
          )
        )
      ).sort()
      configDraft.chapters = configDraft.chapters.filter((chapter) => availableChapters.value.includes(chapter))
    } finally {
      chaptersLoading.value = false
    }
  }

  watch(() => configDraft.bankIds.join(','), () => {
    if (configVisible.value) void loadChapters()
  })

  function applyStrategy(strategy: Api.Bigo.DailyQuestionStrategy): void {
    configDraft.strategy = strategy
  }

  function toggleWeekday(day: number): void {
    const next = configDraft.weekdays.includes(day) ? configDraft.weekdays.filter((item) => item !== day) : [...configDraft.weekdays, day]
    if (next.length > 0) configDraft.weekdays = next.sort((a, b) => a - b)
  }

  function nextConfigStep(): void {
    if (configStep.value === 1 && configDraft.bankIds.length === 0) {
      ElMessage.warning('请至少选择一个题库')
      return
    }
    configStep.value = Math.min(2, configStep.value + 1)
  }

  async function saveConfig(): Promise<void> {
    if (configDraft.enabled && configDraft.bankIds.length === 0) {
      ElMessage.warning('启用每日一题时请至少选择一个题库')
      configStep.value = 1
      return
    }
    configSaving.value = true
    try {
      const saved = await fetchSaveDailyQuestionConfig({ ...configDraft })
      configVisible.value = false
      await loadDailyToday()
      ElMessage.success(saved.effectiveDate === todayDate() ? '每日一题已开启' : `设置将于 ${saved.effectiveDate} 生效`)
    } finally {
      configSaving.value = false
    }
  }

  async function skipDaily(): Promise<void> {
    await ElMessageBox.confirm('今天不做这组题吗？明天会生成新的任务。', '跳过今日任务', { type: 'warning', confirmButtonText: '跳过', cancelButtonText: '取消' })
    await fetchSkipDailyQuestion()
    await loadDailyToday()
  }

  function startDaily(): void {
    const assignment = dailyToday.value?.assignment
    if (!assignment) return
    const question = currentDailyQuestion.value
    router.push({ name: 'UserPractice', params: { bankId: String(assignment.bankId) }, query: { mode: 'daily', dailyAssignmentId: String(assignment.id), dailyQuestionIds: assignment.questionIds.join(','), questionId: question ? String(question.id) : undefined } })
  }

  function goPractice(bankId: number): void {
    let storage: Storage | undefined
    try {
      storage = typeof window === 'undefined' ? undefined : window.localStorage
    } catch {
      storage = undefined
    }
    router.push({
      name: 'UserPractice',
      params: { bankId: String(bankId) },
      query: buildPracticeResumeQuery(storage, Number(userStore.info?.userId || 0), bankId)
    })
  }

  function goWrongBook(): void { router.push({ name: 'UserWrongBook' }) }

  function goNotes(newNote = false): void {
    router.push({ name: 'UserDailyNotes', query: newNote ? { new: '1' } : undefined })
  }

  async function openHistory(): Promise<void> {
    historyVisible.value = true
    historyLoading.value = true
    try {
      historyItems.value = (await fetchDailyQuestionHistory(1, 30)).list
    } finally {
      historyLoading.value = false
    }
  }

  function questionTypeLabel(type?: string): string {
    return ({ single: '单选题', multi: '多选题', judge: '判断题', blank: '填空题', open: '大题' } as Record<string, string>)[String(type || '')] || '练习题'
  }

  function assignmentStatusLabel(status: Api.Bigo.DailyQuestionAssignmentStatus): string {
    return status === 'completed' ? '已完成' : status === 'skipped' ? '已跳过' : '未完成'
  }

  function noteSummary(content: string): string {
    return String(content || '').replace(/!\[[^\]]*\]\([^)]+\)/g, '[图片]').replace(/```[\s\S]*?```/g, '[代码]').replace(/[#>*_`|~-]/g, ' ').replace(/\s+/g, ' ').trim().slice(0, 100) || '空白笔记'
  }

  function formatNoteTime(value: string): string {
    const date = new Date(String(value || '').replace(' ', 'T'))
    return Number.isNaN(date.getTime()) ? '' : date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  }

  function todayDate(): string {
    const now = new Date()
    return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`
  }

  function isTodoToday(value?: string | null): boolean {
    if (!value) return false
    const date = new Date(value)
    return !Number.isNaN(date.getTime()) && date.toLocaleDateString('zh-CN') === new Date().toLocaleDateString('zh-CN')
  }

  function isTodoBeforeToday(value?: string | null): boolean {
    if (!value) return false
    const date = new Date(value)
    if (Number.isNaN(date.getTime())) return false
    const start = new Date()
    start.setHours(0, 0, 0, 0)
    return date.getTime() < start.getTime()
  }

  function formatNumber(value: number, digits: number): string { return Number(value || 0).toFixed(digits) }

  function handleStudyTimeRecorded(event: Event): void {
    const detail = (event as CustomEvent<Api.Bigo.StudyTime>).detail
    if (!detail || !homeStats.value) return
    homeStats.value.studySecondsToday = detail.studySecondsToday
    homeStats.value.studyHoursToday = detail.studyHoursToday
  }

  onMounted(() => {
    window.addEventListener(STUDY_TIME_RECORDED_EVENT, handleStudyTimeRecorded)
    void refreshAll()
  })
  onActivated(() => {
    if (homeActivated) void refreshAll()
    homeActivated = true
  })
  onUnmounted(() => {
    window.removeEventListener(STUDY_TIME_RECORDED_EVENT, handleStudyTimeRecorded)
  })
</script>

<style scoped lang="scss">
  .user-home-page { box-sizing: border-box; display: grid; gap: 22px; width: min(1180px, 100%); margin: 0 auto; padding: 26px 28px; color: var(--el-text-color-primary); font-family: ui-sans-serif, -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif; }
  .home-heading { position: relative; display: grid; justify-items: center; padding: 4px 48px 0; text-align: center; }
  .home-heading-copy { width: 100%; min-width: 0; max-width: 680px; }
  .home-heading .home-refresh { position: absolute; top: 4px; right: 0; width: 32px; height: 32px; color: var(--el-text-color-secondary); }
  .home-heading .home-refresh:hover { color: var(--el-color-primary); background: var(--el-color-primary-light-9); }
  .home-date, .section-kicker { color: var(--el-text-color-secondary); font-size: 12px; letter-spacing: .04em; }
  .home-heading h1 { margin: 8px 0 6px; font-size: clamp(22px, 2.6vw, 28px); font-weight: 600; line-height: 1.4; letter-spacing: -.02em; overflow-wrap: anywhere; }
  .home-heading p { margin: 0; color: var(--el-text-color-secondary); font-size: 13px; line-height: 1.7; }
  .today-desk { display: grid; grid-template-columns: minmax(0, 1.25fr) minmax(300px, .75fr); overflow: hidden; background: var(--el-bg-color); border: 1px solid var(--el-border-color-lighter); border-radius: 8px; }
  .daily-panel, .note-panel { min-width: 0; padding: 22px 24px; }
  .note-panel { border-left: 1px solid var(--el-border-color-lighter); }
  .section-heading { display: flex; align-items: center; gap: 10px; min-height: 34px; }
  .section-heading h2 { margin: 2px 0 0; font-size: 17px; }
  .heading-actions { display: flex; gap: 2px; align-items: center; margin-left: auto; }
  .heading-icon, .quick-icon, .empty-mark, .complete-icon { display: grid; place-items: center; flex: 0 0 auto; }
  .heading-icon { width: 32px; height: 32px; border-radius: 8px; color: var(--el-color-primary); background: var(--el-color-primary-light-9); }
  .heading-icon.is-note { color: #8b5cf6; background: #f1edff; }
  .section-kicker { font-size: 10px; font-weight: 650; }
  .assignment-content { padding-top: 24px; }
  .assignment-meta { display: flex; justify-content: space-between; margin-bottom: 8px; color: var(--el-text-color-secondary); font-size: 12px; }
  .question-preview { min-height: 96px; max-height: 190px; overflow: auto; margin: 20px 0; color: var(--el-text-color-primary); font-size: 15px; line-height: 1.8; }
  .assignment-footer { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
  .assignment-actions, .note-actions { display: flex; align-items: center; gap: 8px; }
  .desk-empty, .desk-complete { display: grid; justify-items: center; gap: 9px; min-height: 235px; padding: 32px 14px 8px; text-align: center; }
  .desk-empty strong, .desk-complete strong { font-size: 15px; }
  .desk-empty span, .desk-complete span { max-width: 330px; color: var(--el-text-color-secondary); font-size: 12px; line-height: 1.6; }
  .desk-empty.is-quiet { min-height: 210px; }
  .empty-mark, .complete-icon { width: 42px; height: 42px; margin-bottom: 2px; border-radius: 50%; color: var(--el-color-primary); background: var(--el-color-primary-light-9); font-size: 20px; }
  .complete-icon { color: var(--el-color-success); background: var(--el-color-success-light-9); }
  .desk-message { display: flex; align-items: center; gap: 8px; min-height: 180px; color: var(--el-color-danger); font-size: 13px; }
  .desk-message span { flex: 1; }
  .note-preview { display: grid; gap: 10px; padding-top: 30px; }
  .note-preview strong { overflow: hidden; font-size: 19px; text-overflow: ellipsis; white-space: nowrap; }
  .note-preview p { display: -webkit-box; overflow: hidden; min-height: 80px; margin: 0; color: var(--el-text-color-regular); font-size: 14px; line-height: 1.8; -webkit-box-orient: vertical; -webkit-line-clamp: 4; }
  .note-preview time { color: var(--el-text-color-secondary); font-size: 12px; }
  .is-note-empty { padding-top: 38px; }
  .quick-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; }
  .quick-item { display: flex; align-items: center; gap: 12px; min-width: 0; padding: 16px; text-align: left; background: var(--el-bg-color); border: 1px solid var(--el-border-color-lighter); border-radius: 8px; cursor: pointer; transition: border-color .16s ease, background-color .16s ease; }
  .quick-item:hover { background: var(--el-fill-color-light); border-color: var(--el-border-color); }
  .quick-icon { width: 34px; height: 34px; border-radius: 8px; font-size: 17px; }
  .quick-icon.is-warning { color: #b7791f; background: #fff7df; }
  .quick-icon.is-bank { color: var(--el-color-primary); background: var(--el-color-primary-light-9); }
  .quick-icon.is-todo { color: #0f766e; background: #e7f6f3; }
  .quick-icon.is-memory { color: #6554c0; background: #f0edff; }
  @media (prefers-reduced-motion: no-preference) {
    .is-memory .el-icon { transition: transform .22s ease; }
    .memory-entry:hover .el-icon:first-child { transform: rotate(-8deg) scale(1.1); }
  }
  .quick-copy { display: grid; gap: 4px; min-width: 0; flex: 1; }
  .quick-copy strong { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .quick-copy small { color: var(--el-text-color-secondary); font-size: 12px; }
  .quick-arrow { color: var(--el-text-color-placeholder); }
  .quick-count { display: grid; place-items: center; min-width: 22px; height: 22px; padding: 0 6px; color: #fff; font-size: 11px; font-weight: 700; background: #0f766e; border-radius: 999px; }
  .stats-strip { display: grid; grid-template-columns: repeat(4, 1fr); padding: 4px 0; border-top: 1px solid var(--el-border-color-lighter); border-bottom: 1px solid var(--el-border-color-lighter); }
  .stats-strip div { display: grid; gap: 4px; padding: 10px 18px; border-right: 1px solid var(--el-border-color-lighter); }
  .stats-strip div:last-child { border-right: 0; }
  .stats-strip span { color: var(--el-text-color-secondary); font-size: 12px; }
  .stats-strip strong { font-size: 21px; }
  .stats-strip small { color: var(--el-text-color-secondary); font-size: 12px; font-weight: 400; }
  .recommendation-line { display: flex; gap: 8px; align-items: flex-start; padding: 12px 14px; color: var(--el-text-color-secondary); font-size: 13px; line-height: 1.6; background: var(--el-fill-color-lighter); border-left: 3px solid var(--el-color-primary); }
  .config-drawer { display: grid; grid-template-rows: auto minmax(0, 1fr) auto; height: 100%; gap: 24px; }
  .config-step { min-height: 0; overflow: auto; padding: 4px 2px; animation: config-enter .18s ease both; }
  .config-step h3 { margin: 4px 0 20px; font-size: 19px; }
  .preset-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; margin-bottom: 28px; }
  .preset-option { display: grid; gap: 6px; padding: 15px; text-align: left; background: var(--el-bg-color); border: 1px solid var(--el-border-color); border-radius: 7px; cursor: pointer; transition: border-color .16s ease, background-color .16s ease, transform .16s ease; }
  .preset-option:hover { transform: translateY(-1px); border-color: var(--el-color-primary-light-3); }
  .preset-option.active { background: var(--el-color-primary-light-9); border-color: var(--el-color-primary); }
  .preset-option span { color: var(--el-text-color-secondary); font-size: 12px; line-height: 1.5; }
  .full-control { width: 100%; }
  .choice-grid { display: flex; flex-wrap: wrap; gap: 7px 18px; }
  .weekday-picker { display: flex; flex-wrap: wrap; gap: 8px; }
  .config-summary { display: flex; gap: 8px; align-items: flex-start; padding: 12px; color: var(--el-color-primary); font-size: 13px; line-height: 1.5; background: var(--el-color-primary-light-9); border-radius: 6px; }
  .config-footer { display: flex; justify-content: space-between; gap: 8px; padding-top: 14px; border-top: 1px solid var(--el-border-color-lighter); }
  .history-list { min-height: 160px; }
  .history-item { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 12px 0; border-bottom: 1px solid var(--el-border-color-lighter); }
  .history-item div { display: grid; gap: 4px; }
  .history-item span { color: var(--el-text-color-secondary); font-size: 12px; }
  @keyframes config-enter { from { opacity: 0; transform: translateX(10px); } to { opacity: 1; transform: translateX(0); } }
  @media (max-width: 800px) { .user-home-page { padding: 16px 12px; } .today-desk { grid-template-columns: 1fr; } .note-panel { border-top: 1px solid var(--el-border-color-lighter); border-left: 0; } }
  @media (max-width: 900px) { .quick-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
  @media (max-width: 560px) { .quick-grid, .preset-grid { grid-template-columns: 1fr; } .stats-strip { grid-template-columns: repeat(2, 1fr); } .stats-strip div:nth-child(2) { border-right: 0; } .stats-strip div:nth-child(-n + 2) { border-bottom: 1px solid var(--el-border-color-lighter); } .daily-panel, .note-panel { padding: 18px 14px; } .assignment-footer { align-items: flex-end; flex-direction: column; } .assignment-actions { width: 100%; justify-content: flex-end; } }
  @media (prefers-reduced-motion: reduce) { .preset-option, .quick-item, .config-step { transition: none; animation: none; } }
</style>
