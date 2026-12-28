<template>
  <div class="memory-page">
    <header class="memory-header">
      <div class="brand">
        <div class="brand-icon"
          ><ElIcon><Postcard /></ElIcon
        ></div>
        <h1>记忆卡片</h1>
      </div>
      <ElButton type="primary" :icon="Plus" :disabled="busy" @click="openEditor()"
        >新建卡片</ElButton
      >
    </header>

    <nav class="memory-tabs" aria-label="卡片视图">
      <button
        v-for="tab in tabs"
        :key="tab.id"
        type="button"
        :aria-pressed="scope === tab.id"
        :disabled="busy"
        @click="switchTab(tab.id)"
      >
        {{ tab.label }}<span v-if="summary">{{ tab.count }}</span>
      </button>
      <ElButton
        text
        circle
        :icon="Refresh"
        :loading="loading"
        :disabled="busy"
        aria-label="刷新卡片"
        @click="load()"
      />
    </nav>

    <section v-if="problem" role="alert" class="page-problem">
      <span>{{ problem }}</span>
      <ElButton text type="primary" :disabled="busy" @click="load()">重新载入</ElButton>
    </section>

    <main v-if="scope === 'due'" class="review-desk">
      <div v-if="summary && summary.total > 0" class="progress-zone">
        <div class="progress-copy">
          <strong>{{ summary.due ? '待复习 ' + summary.due + ' 张' : '今日复习完成' }}</strong>
          <span>今天已复习 {{ summary.reviewedToday }} 张</span>
        </div>
        <ElProgress :percentage="progress" :stroke-width="5" :show-text="false" />
      </div>
      <div v-if="loading && !current" class="load-space"><ElSkeleton :rows="4" animated /></div>
      <Transition v-else name="deal" mode="out-in" appear @after-enter="alignReview">
        <article v-if="current" :key="current.id" class="review-stack">
          <div class="card-sheet">
            <div class="card-meta">
              <span class="topic"
                ><ElIcon><CollectionTag /></ElIcon>{{ current.topic || '记忆卡片' }}</span
              >
              <span v-if="current.nextReviewDate < today" class="overdue"
                >原定 {{ current.nextReviewDate }}</span
              >
              <ElButton
                text
                circle
                :icon="EditPen"
                :disabled="busy"
                aria-label="编辑当前卡片"
                @click="openEditor(current)"
              />
            </div>
            <div class="card-body" :class="{ 'is-open': revealed }" aria-live="polite">
              <div class="prompt text-content" v-html="memoryMarkup(current.question)" />
              <Transition name="unfold" @after-enter="alignAnswer">
                <section v-if="revealed" class="solution">
                  <span class="answer-label">{{
                    current.aiAnswer ? 'AI 参考答案' : '参考答案'
                  }}</span>
                  <div class="text-content" v-html="memoryMarkup(current.answer)" />
                </section>
              </Transition>
            </div>
            <div class="card-bottom">
              <template v-if="!revealed">
                <p>先在心里想一遍，或在纸上写下答案。</p>
                <button type="button" class="reveal" :disabled="busy || !!problem" @click="reveal">
                  <ElIcon><View /></ElIcon>翻面看答案 <kbd>空格</kbd>
                </button>
              </template>
              <div v-else class="decisions" :aria-busy="busy">
                <button
                  type="button"
                  class="retry"
                  :disabled="busy || !!problem"
                  @click="grade(false)"
                >
                  <ElIcon><RefreshLeft /></ElIcon>
                  <span
                    ><strong>未掌握</strong
                    ><small>{{ reviewDateLabel(today, current.retryDays) }}</small></span
                  >
                </button>
                <button
                  type="button"
                  class="master"
                  :disabled="busy || !!problem"
                  @click="grade(true)"
                >
                  <ElIcon><Check /></ElIcon>
                  <span
                    ><strong>掌握</strong
                    ><small>{{ reviewDateLabel(today, current.masteredAfter) }}</small></span
                  >
                </button>
              </div>
            </div>
          </div>
        </article>

        <section
          v-else-if="!problem && summary && summary.total === 0"
          key="welcome"
          class="blank-sheet"
        >
          <div class="sample-stack" aria-label="示例卡片">
            <div
              ><span>示例 · 高等数学</span>
              <div class="text-content" v-html="memoryMarkup(sampleCard.question)" />
            </div>
          </div>
          <h2>给未来的自己留个问题</h2>
          <p>只写问题，AI 就能补上答案。复习时先回想，再翻面核对。</p>
          <div class="welcome-buttons">
            <ElButton type="primary" :icon="Plus" @click="openEditor()">新建第一张</ElButton>
            <ElButton text @click="openEditor(undefined, true)">使用示例</ElButton>
          </div>
        </section>

        <section v-else-if="!problem && summary" key="finished" class="blank-sheet">
          <div class="done-mark"
            ><ElIcon><Check /></ElIcon
          ></div>
          <h2>{{ summary.reviewedToday ? '今天的卡片都复习完了' : '今天没有到期卡片' }}</h2>
          <p v-if="summary.nextDate"
            >下一次复习 <time :datetime="summary.nextDate">{{ summary.nextDate }}</time></p
          >
          <div class="welcome-buttons">
            <ElButton :icon="Collection" @click="switchTab('all')">查看全部</ElButton>
            <ElButton type="primary" plain @click="router.push({ name: 'UserHome' })"
              >回到首页</ElButton
            >
          </div>
        </section>
      </Transition>
      <p v-if="lastFeedback" class="last-feedback" role="status">{{ lastFeedback }}</p>
    </main>

    <main v-else class="library">
      <div class="library-tools">
        <ElInput
          v-model="keyword"
          clearable
          :prefix-icon="Search"
          maxlength="80"
          placeholder="搜索问题或分类"
          aria-label="搜索问题或分类"
          :disabled="mutating"
          @input="scheduleSearch"
          @keydown.enter="submitSearch"
        />
      </div>
      <div v-if="loading" class="load-space"><ElSkeleton :rows="4" animated /></div>
      <template v-else-if="cards.length">
        <article v-for="card in cards" :key="card.id" class="library-row">
          <div class="row-heading">
            <span v-if="card.topic" class="topic">{{ card.topic }}</span>
            <span class="due-label" :class="{ 'due-now': card.nextReviewDate <= today }">{{
              card.nextReviewDate <= today ? '待复习' : '下次 ' + card.nextReviewDate
            }}</span>
            <span v-if="card.reviewCount" class="last-state"
              >{{ card.streak ? '掌握' : '未掌握' }} · 已复习 {{ card.reviewCount }} 次</span
            >
            <div class="row-tools">
              <ElButton text :icon="EditPen" :disabled="busy" @click="openEditor(card)"
                >编辑</ElButton
              >
              <ElButton
                text
                circle
                :icon="Delete"
                :disabled="busy"
                aria-label="删除卡片"
                @click="removeCard(card)"
              />
            </div>
          </div>
          <div class="library-question text-content" v-html="memoryMarkup(card.question)" />
          <button
            type="button"
            class="toggle-answer"
            :aria-expanded="expandedId === card.id"
            @click="expandedId = expandedId === card.id ? 0 : card.id"
          >
            {{ expandedId === card.id ? '收起答案' : '查看答案'
            }}<ElIcon :class="{ turned: expandedId === card.id }"><ArrowDown /></ElIcon>
          </button>
          <ElCollapseTransition>
            <div v-if="expandedId === card.id" class="library-answer">
              <small v-if="card.aiAnswer">AI 参考答案</small>
              <div class="text-content" v-html="memoryMarkup(card.answer)" />
            </div>
          </ElCollapseTransition>
        </article>
        <ElPagination
          v-if="matched > 12"
          :current-page="page"
          :page-size="12"
          :total="matched"
          :pager-count="5"
          :disabled="busy"
          layout="prev, pager, next"
          @current-change="changePage"
        />
      </template>
      <div v-else-if="!problem" class="blank-sheet"
        ><h2>{{ keyword.trim() ? '没有匹配的卡片' : '还没有卡片' }}</h2>
        <ElButton v-if="keyword.trim()" text type="primary" @click="clearSearch">清除搜索</ElButton>
        <ElButton v-else type="primary" @click="openEditor()">新建卡片</ElButton>
      </div>
    </main>

    <MemoryCardEditor
      v-if="editor"
      :card="editor.card"
      :example="editor.example"
      :today="today"
      @saved="onSaved"
      @close="editor = undefined"
    />
  </div>
</template>

<script setup lang="ts">
  import {
    ArrowDown,
    Check,
    Collection,
    CollectionTag,
    Delete,
    EditPen,
    Plus,
    Postcard,
    Refresh,
    RefreshLeft,
    Search,
    View
  } from '@element-plus/icons-vue'
  import { ElMessageBox } from 'element-plus'
  import { useUserStore } from '@/store/modules/user'
  import { useMemoryDay } from '@/composables/useMemoryDay'
  import {
    fetchMemoryCards,
    deleteMemoryCard,
    reviewMemoryCard,
    type MemoryCard,
    type MemorySummary
  } from '@/api/memory-cards'
  import { memoryMarkup, reviewDateLabel, sampleCard } from '@/utils/bigo/memory-cards'
  import MemoryCardEditor from './components/MemoryCardEditor.vue'

  defineOptions({ name: 'UserMemoryCards' })
  const router = useRouter()
  const user = useUserStore()
  const day = useMemoryDay()
  const summary = ref<MemorySummary>()
  const today = computed(() => summary.value?.today || day.value)
  const cards = ref<MemoryCard[]>([])
  const scope = ref<'due' | 'all'>('due')
  const page = ref(1)
  const matched = ref(0)
  const keyword = ref('')
  const current = computed(() => cards.value[0])
  const expandedId = ref(0)
  const revealed = ref(false)
  const editor = ref<{ card?: MemoryCard; example: boolean }>()
  const lastFeedback = ref('')
  const loading = ref(false)
  const mutating = ref(false)
  const busy = computed(() => loading.value || mutating.value)
  const problem = ref('')
  let version = 0
  let searchTimer: ReturnType<typeof setTimeout> | undefined

  const tabs = computed(
    () =>
      [
        { id: 'due', label: '今日复习', count: summary.value?.due },
        { id: 'all', label: '全部卡片', count: summary.value?.total }
      ] as const
  )
  const progress = computed(() => {
    const { due = 0, reviewedToday = 0 } = summary.value || {}
    return due ? Math.round((100 * reviewedToday) / (due + reviewedToday)) : 100
  })

  async function load() {
    clearTimeout(searchTimer)
    const turn = ++version
    loading.value = true
    problem.value = ''
    try {
      const result = await fetchMemoryCards(
        scope.value,
        page.value,
        scope.value === 'all' ? keyword.value.trim() : ''
      )
      if (turn !== version) return
      const lastPage = Math.max(1, Math.ceil(result.matched / 12))
      if (page.value > lastPage && !result.items.length) {
        page.value = lastPage
        await load()
        return
      }
      summary.value = result.summary
      revealed.value = false
      expandedId.value = 0
      cards.value = result.items
      matched.value = result.matched
    } catch (err) {
      if (turn === version) problem.value = err instanceof Error ? err.message : '加载失败，请重试'
    } finally {
      if (turn === version) loading.value = false
    }
  }

  function switchTab(tab: 'due' | 'all') {
    if (busy.value || scope.value === tab) return
    cards.value = []
    scope.value = tab
    keyword.value = ''
    lastFeedback.value = ''
    changePage(1)
  }
  function changePage(value: number) {
    page.value = value
    void load()
  }
  function scheduleSearch() {
    clearTimeout(searchTimer)
    searchTimer = setTimeout(submitSearch, 300)
  }
  function submitSearch() {
    if (!mutating.value) changePage(1)
  }
  function clearSearch() {
    keyword.value = ''
    submitSearch()
  }
  function openEditor(card?: MemoryCard, example = false) {
    if (busy.value) return
    editor.value = { card, example }
  }
  function onSaved(card: MemoryCard) {
    if (!editor.value?.card) {
      page.value = 1
      keyword.value = ''
    }
    lastFeedback.value =
      card.nextReviewDate <= today.value
        ? '已保存 · 今天复习'
        : '已保存 · ' + card.nextReviewDate + ' 复习'
    void load()
  }
  async function removeCard(card: MemoryCard) {
    if (busy.value) return
    try {
      await ElMessageBox.confirm('删除后，这张卡片将不再出现在复习计划中。', '删除卡片？', {
        confirmButtonText: '删除',
        cancelButtonText: '保留',
        type: 'warning'
      })
    } catch {
      return
    }
    if (busy.value || !cards.value.some((item) => item.id === card.id)) return
    const turn = version
    mutating.value = true
    try {
      await deleteMemoryCard(card)
      if (turn !== version) return
      cards.value = cards.value.filter((item) => item.id !== card.id)
      await load()
    } catch (err) {
      if (turn === version) problem.value = err instanceof Error ? err.message : '删除失败，请重试'
    } finally {
      mutating.value = false
    }
  }

  function reveal() {
    if (!busy.value && !problem.value && scope.value === 'due' && current.value && !editor.value)
      revealed.value = true
  }
  function alignAnswer(element: Element) {
    if (element.getBoundingClientRect().bottom > window.innerHeight - 96) {
      element.scrollIntoView({ block: 'nearest' })
    }
  }
  function alignReview(element: Element) {
    if (!editor.value && element.getBoundingClientRect().top < 72) {
      element.scrollIntoView({ block: 'start' })
    }
  }
  function onSpace(event: KeyboardEvent) {
    if (
      event.code !== 'Space' ||
      event.defaultPrevented ||
      event.repeat ||
      event.isComposing ||
      event.altKey ||
      event.metaKey ||
      event.shiftKey ||
      event.ctrlKey
    )
      return
    if (revealed.value || editor.value || scope.value !== 'due' || !current.value || busy.value)
      return
    if (
      (event.target instanceof Element &&
        event.target.closest(
          'input,textarea,select,button,a,[contenteditable="true"],[role="dialog"]'
        )) ||
      document.querySelector('.el-overlay:not([style*="display: none"]) [role="dialog"]')
    )
      return
    event.preventDefault()
    reveal()
  }
  async function grade(mastered: boolean) {
    const card = current.value
    if (
      !card ||
      scope.value !== 'due' ||
      !revealed.value ||
      busy.value ||
      problem.value ||
      editor.value
    )
      return
    const turn = version
    mutating.value = true
    try {
      const updated = await reviewMemoryCard(card, mastered)
      if (turn !== version) return
      revealed.value = false
      cards.value.shift()
      lastFeedback.value = `上一张 · ${mastered ? '掌握' : '未掌握'}，${updated.nextReviewDate} 再复习`
      if (summary.value) {
        summary.value.due = Math.max(0, summary.value.due - 1)
        if (card.lastReviewDate !== updated.lastReviewDate) summary.value.reviewedToday++
      }
      // Due reviews shrink the result set. Re-fetch the first page, never
      // advance an offset over the remaining cards.
      if (!cards.value.length || day.value !== today.value) await load()
    } catch (err) {
      if (turn === version)
        problem.value = err instanceof Error ? err.message : '自评保存失败，请重新载入'
    } finally {
      mutating.value = false
    }
  }
  watch(day, () => {
    if (!mutating.value) void load()
  })
  watch(
    () => user.info.userId,
    (id) => {
      ++version
      editor.value = undefined
      cards.value = []
      summary.value = undefined
      keyword.value = ''
      lastFeedback.value = ''
      scope.value = 'due'
      if (id) changePage(1)
    }
  )
  onMounted(() => {
    window.addEventListener('keydown', onSpace)
    void load()
  })
  onBeforeUnmount(() => {
    ++version
    clearTimeout(searchTimer)
    window.removeEventListener('keydown', onSpace)
  })
</script>

<style scoped lang="scss">
  .memory-page {
    --ink: var(--el-text-color-primary);
    --muted: var(--el-text-color-secondary);
    --line: var(--el-border-color-lighter);
    --paper: var(--el-bg-color);
    --accent: var(--el-color-primary);
    --soft: var(--el-color-primary-light-9);

    box-sizing: border-box;
    width: min(100%, 1020px);
    padding: 28px 32px 72px;
    margin: 0 auto;
    font-family:
      ui-sans-serif,
      -apple-system,
      BlinkMacSystemFont,
      'Segoe UI',
      'PingFang SC',
      'Microsoft YaHei',
      sans-serif;
    color: var(--ink);

    button:focus-visible {
      outline: 3px solid var(--el-color-primary-light-5);
      outline-offset: 4px;
    }

    button:disabled {
      cursor: default;
    }
  }

  .memory-header,
  .brand,
  .memory-tabs,
  .progress-copy,
  .card-meta,
  .row-heading,
  .row-tools,
  .toggle-answer,
  .page-problem,
  .reveal,
  .decisions button,
  .welcome-buttons,
  .topic {
    display: flex;
    gap: 10px;
    align-items: center;
  }

  .memory-header,
  .progress-copy,
  .page-problem {
    justify-content: space-between;
  }

  .brand-icon,
  .done-mark {
    display: grid;
    place-items: center;
    color: var(--accent);
    background: var(--soft);
  }

  .brand-icon {
    width: 39px;
    height: 39px;
    font-size: 22px;
    border-radius: 13px;
  }

  h1,
  h2,
  p {
    margin: 0;
  }

  h1 {
    font-size: 23px;
    font-weight: 650;
    letter-spacing: 0.01em;
  }

  h2 {
    font-size: clamp(18px, 2.4vw, 23px);
    font-weight: 600;
    line-height: 1.5;
  }

  .memory-header .el-button {
    height: 40px;
    border-radius: 11px;
  }

  .memory-tabs {
    gap: 24px;
    margin: 20px 0 0;
    border-bottom: 1px solid var(--line);

    .el-button {
      margin-left: auto;
    }

    button[aria-pressed] {
      position: relative;
      display: flex;
      gap: 7px;
      align-items: center;
      padding: 14px 0;
      font-size: 15px;
      font-weight: 500;
      color: var(--el-text-color-regular);
      cursor: pointer;
      background: none;
      border: 0;

      span {
        min-width: 20px;
        padding: 2px 6px;
        font-size: 12px;
        font-variant-numeric: tabular-nums;
        background: var(--el-fill-color);
        border-radius: 10px;
      }

      &::after {
        position: absolute;
        inset: auto 0 -1px;
        height: 3px;
        content: '';
        background: var(--accent);
        border-radius: 6px;
        transition: transform 0.2s ease;
        transform: scaleX(0);
      }

      &[aria-pressed='true'] {
        color: var(--accent);

        span {
          background: var(--soft);
        }

        &::after {
          transform: scaleX(1);
        }
      }
    }
  }

  .review-desk {
    max-width: 720px;
    margin: clamp(24px, 5vh, 52px) auto 0;
  }

  .progress-zone {
    margin-bottom: 24px;
  }

  .progress-copy {
    margin-bottom: 10px;
    font-size: 13px;
    font-variant-numeric: tabular-nums;
    line-height: 1.6;
    color: var(--muted);
  }

  .progress-copy strong {
    font-size: 15px;
    color: var(--ink);
  }

  .review-stack {
    position: relative;
    margin-bottom: 30px;
    isolation: isolate;
    scroll-margin-top: 110px;

    &::before,
    &::after {
      position: absolute;
      height: 55px;
      content: '';
      background: var(--paper);
      border: 1px solid var(--line);
      border-radius: 20px;
      box-shadow: 0 6px 14px rgb(39 49 86 / 4%);
    }

    &::before {
      inset: auto 32px -15px;
      z-index: -2;
    }

    &::after {
      inset: auto 15px -8px;
      z-index: -1;
    }
  }

  .card-sheet,
  .blank-sheet,
  .library-row,
  .load-space {
    background: var(--paper);
    border: 1px solid var(--line);
    border-radius: 22px;
    box-shadow: 0 8px 32px rgb(39 49 86 / 5%);
  }

  .card-sheet {
    padding: 20px 28px 26px;
  }

  .card-meta {
    font-size: 12px;
    line-height: 1.5;
  }

  .card-meta .el-button {
    margin-left: auto;
    color: var(--muted);
  }

  .topic {
    gap: 5px;
    max-width: 60%;
    padding: 5px 10px;
    font-size: 12px;
    font-weight: 500;
    color: var(--accent);
    overflow-wrap: anywhere;
    background: var(--soft);
    border-radius: 7px;
  }

  .overdue {
    color: var(--muted);
  }

  .card-body {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 22px;
    align-content: center;
    min-height: clamp(212px, 32vh, 340px);
    padding: 28px 8px;
    line-height: 1.75;
    text-align: center;
  }

  .text-content {
    padding: 4px 0;
    overflow-x: auto;
    line-height: 1.8;
    overflow-wrap: anywhere;
    white-space: normal;

    :deep(.katex-display) {
      padding-block: 6px;
      margin: 0.45em 0;
      overflow: auto hidden;
    }

    :deep(.katex) {
      font-size: 1.2em;
    }

    :deep(.katex-display > .katex) {
      min-width: max-content;
    }

    :deep(pre),
    :deep(ul),
    :deep(ol),
    :deep(blockquote),
    :deep(table) {
      text-align: left;
    }

    :deep(pre) {
      padding: 12px;
      overflow-x: auto;
      font-size: 0.88em;
      background: var(--el-fill-color-light);
      border-radius: 8px;
    }

    :deep(ul),
    :deep(ol) {
      padding-left: 1.4em;
      list-style: revert;
    }

    :deep(p + p) {
      margin-top: 10px;
    }

    :deep(th),
    :deep(td) {
      padding: 6px 10px;
      border: 1px solid var(--line);
    }

    :deep(a) {
      color: var(--accent);
    }
  }

  .prompt {
    font-size: clamp(21px, 2.2vw, 28px);
    font-weight: 550;
    letter-spacing: 0.01em;
    transition: font-size 0.24s ease;
  }

  .is-open .prompt {
    font-size: clamp(17px, 1.7vw, 21px);
  }

  .solution {
    position: relative;
    padding-top: 22px;
    font-size: clamp(16px, 1.55vw, 19px);
    border-top: 1px dashed var(--el-border-color);
    scroll-margin-block: 110px;
  }

  .answer-label {
    position: absolute;
    top: 0;
    left: 50%;
    padding: 0 14px;
    font-size: 12px;
    color: var(--muted);
    white-space: nowrap;
    background: var(--paper);
    transform: translate(-50%, -50%);
  }

  .card-bottom {
    display: grid;
    gap: 12px;
    align-content: end;
    min-height: 88px;
  }

  .card-bottom p,
  .blank-sheet p,
  .last-feedback {
    font-size: 13px;
    line-height: 1.8;
    color: var(--muted);
    text-align: center;
  }

  .reveal,
  .decisions button {
    justify-content: center;
    font-size: 16px;
    font-weight: 550;
    cursor: pointer;
    border: 1px solid transparent;
    border-radius: 13px;
    transition:
      transform 0.2s ease,
      box-shadow 0.2s ease,
      background-color 0.2s ease;

    &:active:not(:disabled) {
      transform: scale(0.98);
    }

    &:disabled {
      opacity: 0.6;
    }
  }

  .reveal {
    width: min(100%, 310px);
    min-height: 52px;
    margin: auto;
    color: #fff;
    background: var(--accent);
    box-shadow: 0 5px 12px color-mix(in srgb, var(--accent) 16%, transparent);

    kbd {
      padding: 2px 5px;
      font-family: inherit;
      font-size: 11px;
      border: 1px solid rgb(255 255 255 / 45%);
      border-radius: 5px;
    }

    &:hover {
      background: var(--el-color-primary-dark-2);
    }
  }

  .decisions {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 14px;

    button {
      min-height: 72px;
      padding: 10px;
    }

    .el-icon {
      font-size: 22px;
    }

    strong,
    small {
      display: block;
    }

    small {
      margin-top: 4px;
      font-size: 12px;
      font-weight: 400;
      font-variant-numeric: tabular-nums;
    }

    .retry {
      color: var(--el-text-color-regular);
      background: var(--el-fill-color-light);
      border-color: var(--el-border-color-light);
    }

    .master {
      color: #fff;
      background: #127c68;
    }
  }

  @media (hover: hover) {
    .decisions button:hover:not(:disabled),
    .reveal:hover:not(:disabled) {
      box-shadow: 0 7px 16px rgb(27 65 72 / 11%);
      transform: translateY(-2px);
    }
  }

  .last-feedback {
    margin-top: 18px;
  }

  .blank-sheet {
    display: flex;
    flex-direction: column;
    gap: 12px;
    align-items: center;
    padding: clamp(32px, 7vh, 70px) 20px;
    text-align: center;

    time {
      font-variant-numeric: tabular-nums;
      color: var(--ink);
    }
  }

  .sample-stack {
    position: relative;
    width: min(240px, 95%);
    margin: 12px 0 18px;
    isolation: isolate;

    &::before,
    &::after {
      position: absolute;
      inset: 0;
      z-index: -1;
      content: '';
      background: var(--soft);
      border-radius: 14px;
      transform: rotate(-8deg);
    }

    &::after {
      background: var(--el-color-primary-light-8);
      transform: rotate(6deg);
    }

    & > div {
      display: grid;
      gap: 9px;
      place-items: center;
      padding: 18px 10px;
      background: var(--paper);
      border: 1px solid var(--el-color-primary-light-8);
      border-radius: 14px;
      box-shadow: 0 6px 18px rgb(37 47 82 / 8%);
    }

    span {
      font-size: 12px;
      color: var(--accent);
    }

    .text-content {
      font-size: 17px;
    }
  }

  .welcome-buttons {
    flex-wrap: wrap;
    justify-content: center;
    margin-top: 10px;
  }

  .welcome-buttons .el-button + .el-button,
  .row-tools .el-button + .el-button {
    margin-left: 0;
  }

  .done-mark {
    width: 68px;
    height: 68px;
    margin-bottom: 8px;
    font-size: 34px;
    color: #18a486;
    background: color-mix(in srgb, #18a486 11%, var(--paper));
    border-radius: 50%;
    animation: settle 0.38s ease-out;
  }

  .library {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 14px;
    margin: 20px 0 0;
  }

  .library-tools .el-input {
    width: min(100%, 360px);
  }

  .library-row {
    padding: 16px 22px;
    border-radius: 14px;
    box-shadow: none;
  }

  .row-heading {
    flex-wrap: wrap;
    font-size: 12px;
    color: var(--muted);
  }

  .due-now {
    font-weight: 550;
    color: var(--accent);
  }

  .row-tools {
    gap: 0;
    margin-left: auto;
  }

  .library-question {
    margin: 6px 0 8px;
    font-size: 16px;
  }

  .toggle-answer {
    gap: 6px;
    padding: 6px 0;
    font-size: 13px;
    color: var(--accent);
    cursor: pointer;
    background: none;
    border: none;
  }

  .turned {
    transform: rotate(180deg);
  }

  .library-answer {
    padding: 12px 16px;
    margin-top: 8px;
    font-size: 15px;
    background: var(--el-fill-color-light);
    border-radius: 10px;
  }

  .library-answer small {
    color: var(--muted);
  }

  .el-pagination {
    justify-self: center;
    max-width: 100%;
    overflow: auto;
  }

  .page-problem {
    padding: 8px 16px;
    margin-top: 20px;
    font-size: 14px;
    color: var(--el-color-danger);
    background: var(--el-color-danger-light-9);
    border-radius: 10px;
  }

  .load-space {
    padding: 36px;
  }

  .deal-enter-active,
  .deal-leave-active {
    transition:
      transform 0.23s ease,
      opacity 0.2s ease;
  }

  .deal-leave-active {
    pointer-events: none;
  }

  .deal-enter-from {
    opacity: 0;
    transform: translateY(12px) scale(0.98);
  }

  .deal-leave-to {
    opacity: 0;
    transform: translateX(-14px) rotate(-1deg);
  }

  .unfold-enter-active {
    transition:
      transform 0.3s cubic-bezier(0.2, 0.7, 0.25, 1),
      opacity 0.24s ease;
    transform-origin: top;
  }

  .unfold-enter-from {
    opacity: 0;
    transform: perspective(720px) rotateX(-45deg);
  }

  @keyframes settle {
    0% {
      opacity: 0;
      transform: scale(0.75);
    }

    70% {
      transform: scale(1.08);
    }

    100% {
      opacity: 1;
      transform: scale(1);
    }
  }

  @media (width <= 660px) {
    .memory-page {
      padding: 16px 12px calc(88px + env(safe-area-inset-bottom));
    }

    h1 {
      font-size: 20px;
    }

    .brand {
      gap: 8px;
    }

    .brand-icon {
      width: 33px;
      height: 33px;
      font-size: 19px;
    }

    .memory-tabs {
      gap: 18px;
      margin-top: 12px;
    }

    .memory-tabs button[aria-pressed] {
      font-size: 14px;
    }

    .review-desk {
      margin-top: 20px;
    }

    .progress-zone {
      margin-bottom: 18px;
    }

    .card-sheet {
      padding: 14px 14px 18px;
    }

    .card-body {
      min-height: clamp(175px, 30dvh, 260px);
      padding: 22px 0;
    }

    .card-meta {
      flex-wrap: wrap;
      gap: 6px;
    }

    .card-meta .topic {
      max-width: 55%;
    }

    .decisions {
      gap: 10px;
    }

    .decisions button {
      gap: 5px;
      min-height: 68px;
      padding: 6px 3px;
      font-size: 15px;
    }

    .decisions .el-icon {
      font-size: 17px;
    }

    .decisions small {
      font-size: 11px;
    }

    .library-row {
      padding: 12px 14px;
    }

    .row-heading {
      gap: 7px;
    }

    .last-state {
      flex-basis: 100%;
      order: 3;
    }

    .welcome-buttons .el-button {
      height: 42px;
    }
  }

  @media (pointer: coarse), (width <= 660px) {
    .reveal kbd {
      display: none;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .memory-page *,
    .memory-page ::after {
      transition: none !important;
      animation: none !important;
    }
  }
</style>
