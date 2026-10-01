<template>
  <ElDrawer
    v-model="visible"
    class="todo-center-drawer"
    :size="drawerSize"
    direction="rtl"
    destroy-on-close
  >
    <template #header>
      <div class="drawer-heading">
        <div>
          <span>TODAY</span>
          <h2>待办清单</h2>
        </div>
        <ElButton type="primary" @click="openCreate">
          <ElIcon><Plus /></ElIcon>
          新建待办
        </ElButton>
      </div>
    </template>

    <div v-loading="loading" class="todo-center">
      <section class="todo-overview">
        <div class="overview-ring" :style="{ '--todo-progress': `${completionProgress * 3.6}deg` }">
          <div
            ><strong>{{ pendingItems.length }}</strong
            ><span>待完成</span></div
          >
        </div>
        <div class="overview-copy">
          <strong>{{ overviewTitle }}</strong>
          <span>{{ overviewDescription }}</span>
        </div>
      </section>

      <nav class="todo-filters" aria-label="待办筛选">
        <button
          v-for="option in filterOptions"
          :key="option.value"
          type="button"
          :class="{ active: filter === option.value }"
          @click="filter = option.value"
        >
          {{ option.label }}
          <span>{{ option.count }}</span>
        </button>
      </nav>

      <div v-if="displayGroups.length" class="todo-groups">
        <section v-for="group in displayGroups" :key="group.key" class="todo-group">
          <div class="group-heading">
            <span>{{ group.label }}</span>
            <small>{{ group.items.length }}</small>
          </div>
          <TransitionGroup name="todo-list" tag="div" class="todo-list">
            <article
              v-for="item in group.items"
              :key="item.id"
              class="todo-card"
              :class="[
                `is-${item.priority}`,
                {
                  'is-completed': item.status === 'completed',
                  'is-completing': completingIds.has(item.id)
                }
              ]"
            >
              <button
                type="button"
                class="todo-check"
                :aria-label="item.status === 'pending' ? '完成待办' : '恢复待办'"
                @click="toggleCompleted(item)"
              >
                <ElIcon v-if="item.status === 'completed' || completingIds.has(item.id)"
                  ><Check
                /></ElIcon>
                <span v-else-if="item.status === 'cancelled'" class="cancelled-mark" />
              </button>
              <div class="todo-main">
                <strong>{{ item.title }}</strong>
                <p v-if="item.description">{{ item.description }}</p>
                <div class="todo-meta">
                  <span v-if="item.dueAt" :class="{ overdue: isOverdue(item) }">
                    <ElIcon><Clock /></ElIcon>{{ formatDueAt(item.dueAt) }}
                  </span>
                  <span v-if="item.reminderEnabled">
                    <ElIcon><Message /></ElIcon>邮件提醒
                  </span>
                  <span class="priority-label">{{ priorityLabel(item.priority) }}</span>
                </div>
              </div>
              <ElDropdown trigger="click" @command="handleTaskCommand($event, item)">
                <ElButton text circle aria-label="待办操作"
                  ><ElIcon><MoreFilled /></ElIcon
                ></ElButton>
                <template #dropdown>
                  <ElDropdownMenu>
                    <ElDropdownItem command="edit">编辑</ElDropdownItem>
                    <ElDropdownItem v-if="item.status === 'pending'" command="cancel"
                      >取消待办</ElDropdownItem
                    >
                    <ElDropdownItem v-if="item.status === 'cancelled'" command="restore"
                      >恢复待办</ElDropdownItem
                    >
                    <ElDropdownItem command="delete" divided>删除</ElDropdownItem>
                  </ElDropdownMenu>
                </template>
              </ElDropdown>
            </article>
          </TransitionGroup>
        </section>
      </div>
      <div v-else-if="!loading" class="todo-empty">
        <div class="empty-check"
          ><ElIcon><Check /></ElIcon
        ></div>
        <strong>{{ filter === 'pending' ? '今天没有未完成的待办' : '这里还没有记录' }}</strong>
        <span>{{
          filter === 'pending'
            ? '保持这个节奏，或者安排下一件要做的事。'
            : '完成的事项会安静地留在这里。'
        }}</span>
        <ElButton v-if="filter === 'pending'" plain type="primary" @click="openCreate"
          >添加待办</ElButton
        >
      </div>
    </div>

    <ElDialog
      v-model="editorVisible"
      :title="editingId ? '编辑待办' : '新建待办'"
      :width="isCompact ? 'calc(100% - 24px)' : '520px'"
      append-to-body
      destroy-on-close
    >
      <ElForm label-position="top" @submit.prevent="saveTodo">
        <ElFormItem label="要完成什么" required>
          <ElInput
            v-model="draft.title"
            maxlength="160"
            show-word-limit
            placeholder="例如：复习数据结构图论章节"
            @keyup.enter="saveTodo"
          />
        </ElFormItem>
        <ElFormItem label="补充说明">
          <ElInput
            v-model="draft.description"
            type="textarea"
            :rows="3"
            maxlength="2000"
            show-word-limit
            placeholder="记录资料、目标或完成标准"
          />
        </ElFormItem>
        <div class="form-row">
          <ElFormItem label="截止时间">
            <ElDatePicker
              v-model="draft.dueAt"
              type="datetime"
              value-format="YYYY-MM-DDTHH:mm"
              format="YYYY-MM-DD HH:mm"
              placeholder="可选"
              class="full-control"
            />
          </ElFormItem>
          <ElFormItem label="优先级">
            <ElSegmented v-model="draft.priority" :options="priorityOptions" />
          </ElFormItem>
        </div>
        <div class="reminder-box" :class="{ enabled: draft.reminderEnabled }">
          <div class="reminder-switch">
            <div><strong>邮件提醒</strong><span>到时间后发送一封简洁的提醒邮件</span></div>
            <ElSwitch v-model="draft.reminderEnabled" />
          </div>
          <Transition name="reminder-fields">
            <div v-if="draft.reminderEnabled" class="reminder-fields">
              <ElFormItem label="提醒时间" required>
                <ElDatePicker
                  v-model="draft.reminderAt"
                  type="datetime"
                  value-format="YYYY-MM-DDTHH:mm"
                  format="YYYY-MM-DD HH:mm"
                  placeholder="选择提醒时间"
                  class="full-control"
                />
              </ElFormItem>
              <ElFormItem label="接收邮箱" required>
                <ElInput v-model="draft.reminderEmail" placeholder="name@example.com" />
              </ElFormItem>
            </div>
          </Transition>
        </div>
      </ElForm>
      <template #footer>
        <ElButton @click="editorVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="saving" @click="saveTodo">{{
          editingId ? '保存修改' : '添加待办'
        }}</ElButton>
      </template>
    </ElDialog>
  </ElDrawer>
</template>

<script setup lang="ts">
  import { useMediaQuery } from '@vueuse/core'
  import { Check, Clock, Message, MoreFilled, Plus } from '@element-plus/icons-vue'
  import {
    fetchCreateTodo,
    fetchDeleteTodo,
    fetchTodos,
    fetchUpdateTodo,
    fetchUpdateTodoStatus
  } from '@/api/bigo'

  defineOptions({ name: 'BigoTodoCenter' })

  const props = defineProps<{ modelValue: boolean }>()
  const emit = defineEmits<{
    (event: 'update:modelValue', value: boolean): void
    (event: 'changed', items: Api.Bigo.TodoItem[]): void
  }>()

  type TodoFilter = 'pending' | 'completed' | 'all'

  const isCompact = useMediaQuery('(max-width: 720px)')
  const drawerSize = computed(() => (isCompact.value ? '100%' : '620px'))
  const visible = computed({
    get: () => props.modelValue,
    set: (value: boolean) => emit('update:modelValue', value)
  })
  const loading = ref(false)
  const saving = ref(false)
  const editorVisible = ref(false)
  const editingId = ref<number>()
  const filter = ref<TodoFilter>('pending')
  const items = ref<Api.Bigo.TodoItem[]>([])
  const completingIds = ref(new Set<number>())
  const rememberedEmailKey = 'bigo.todo.reminder-email'
  const draft = reactive<Api.Bigo.SaveTodoPayload>(emptyDraft())

  const pendingItems = computed(() => items.value.filter((item) => item.status === 'pending'))
  const completedItems = computed(() => items.value.filter((item) => item.status === 'completed'))
  const completionProgress = computed(() => {
    const total = pendingItems.value.length + completedItems.value.length
    return total ? Math.round((completedItems.value.length / total) * 100) : 100
  })
  const overviewTitle = computed(() => {
    if (!pendingItems.value.length) return '今天的安排已经清空'
    const todayCount = pendingItems.value.filter((item) => isToday(item.dueAt)).length
    return todayCount
      ? `今天还有 ${todayCount} 件事`
      : `还有 ${pendingItems.value.length} 件事在计划中`
  })
  const overviewDescription = computed(() => {
    const overdueCount = pendingItems.value.filter(isOverdue).length
    if (overdueCount) return `${overdueCount} 件已超过计划时间，先处理最重要的一件。`
    const next = pendingItems.value.find((item) => item.dueAt)
    return next?.dueAt
      ? `下一项截止于 ${formatDueAt(next.dueAt)}。`
      : '给重要事项设置时间，更容易按节奏完成。'
  })
  const filterOptions = computed(() => [
    { value: 'pending' as const, label: '待完成', count: pendingItems.value.length },
    { value: 'completed' as const, label: '已完成', count: completedItems.value.length },
    { value: 'all' as const, label: '全部', count: items.value.length }
  ])
  const displayGroups = computed(() => {
    const source = items.value.filter((item) => {
      if (filter.value === 'all') return true
      return item.status === filter.value
    })
    const groups = [
      {
        key: 'overdue',
        label: '已逾期',
        items: source.filter((item) => item.status === 'pending' && isOverdue(item))
      },
      {
        key: 'today',
        label: '今天',
        items: source.filter(
          (item) => item.status === 'pending' && !isOverdue(item) && isToday(item.dueAt)
        )
      },
      {
        key: 'later',
        label: '之后',
        items: source.filter(
          (item) =>
            item.status === 'pending' && item.dueAt && !isOverdue(item) && !isToday(item.dueAt)
        )
      },
      {
        key: 'undated',
        label: '未设日期',
        items: source.filter((item) => item.status === 'pending' && !item.dueAt)
      },
      {
        key: 'completed',
        label: '已完成',
        items: source.filter((item) => item.status === 'completed')
      },
      {
        key: 'cancelled',
        label: '已取消',
        items: source.filter((item) => item.status === 'cancelled')
      }
    ]
    return groups.filter((group) => group.items.length)
  })
  const priorityOptions = [
    { label: '低', value: 'low' },
    { label: '中', value: 'medium' },
    { label: '高', value: 'high' }
  ]

  watch(visible, (opened) => {
    if (opened) void loadTodos()
  })

  function emptyDraft(): Api.Bigo.SaveTodoPayload {
    return {
      title: '',
      description: '',
      dueAt: null,
      priority: 'medium',
      reminderEnabled: false,
      reminderAt: null,
      reminderEmail: localStorage.getItem(rememberedEmailKey) || ''
    }
  }

  async function loadTodos(): Promise<void> {
    loading.value = true
    try {
      items.value = await fetchTodos()
      emit('changed', items.value)
    } finally {
      loading.value = false
    }
  }

  function openCreate(): void {
    editingId.value = undefined
    Object.assign(draft, emptyDraft())
    editorVisible.value = true
  }

  function openEdit(item: Api.Bigo.TodoItem): void {
    editingId.value = item.id
    Object.assign(draft, {
      title: item.title,
      description: item.description || '',
      dueAt: toDateTimeLocal(item.dueAt),
      priority: item.priority,
      reminderEnabled: item.reminderEnabled,
      reminderAt: toDateTimeLocal(item.reminderAt),
      reminderEmail: item.reminderEmail || localStorage.getItem(rememberedEmailKey) || ''
    })
    editorVisible.value = true
  }

  async function saveTodo(): Promise<void> {
    draft.title = draft.title.trim()
    draft.description = draft.description.trim()
    draft.reminderEmail = draft.reminderEmail.trim()
    if (!draft.title) {
      ElMessage.warning('请填写待办标题')
      return
    }
    if (draft.reminderEnabled) {
      if (!draft.reminderAt) {
        ElMessage.warning('请选择邮件提醒时间')
        return
      }
      if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(draft.reminderEmail)) {
        ElMessage.warning('请输入有效的提醒邮箱')
        return
      }
      localStorage.setItem(rememberedEmailKey, draft.reminderEmail)
    } else {
      draft.reminderAt = null
      draft.reminderEmail = ''
    }
    saving.value = true
    try {
      const payload = { ...draft }
      if (editingId.value) await fetchUpdateTodo(editingId.value, payload)
      else await fetchCreateTodo(payload)
      editorVisible.value = false
      await loadTodos()
      ElMessage.success(editingId.value ? '待办已更新' : '待办已加入计划')
    } finally {
      saving.value = false
    }
  }

  async function toggleCompleted(item: Api.Bigo.TodoItem): Promise<void> {
    if (completingIds.value.has(item.id)) return
    const nextStatus: Api.Bigo.TodoStatus = item.status === 'pending' ? 'completed' : 'pending'
    completingIds.value = new Set(completingIds.value).add(item.id)
    try {
      if (nextStatus === 'completed') await new Promise((resolve) => setTimeout(resolve, 260))
      await fetchUpdateTodoStatus(item.id, nextStatus)
      await loadTodos()
    } finally {
      const next = new Set(completingIds.value)
      next.delete(item.id)
      completingIds.value = next
    }
  }

  async function handleTaskCommand(command: string, item: Api.Bigo.TodoItem): Promise<void> {
    if (command === 'edit') {
      openEdit(item)
      return
    }
    if (command === 'cancel') {
      await fetchUpdateTodoStatus(item.id, 'cancelled')
      await loadTodos()
      return
    }
    if (command === 'restore') {
      await fetchUpdateTodoStatus(item.id, 'pending')
      await loadTodos()
      return
    }
    if (command === 'delete') {
      await ElMessageBox.confirm('删除这条待办？此操作无法恢复。', '删除待办', {
        type: 'warning',
        confirmButtonText: '删除',
        cancelButtonText: '取消'
      })
      await fetchDeleteTodo(item.id)
      await loadTodos()
    }
  }

  function toDate(value: string | null): Date | undefined {
    if (!value) return undefined
    const date = new Date(value.replace(' ', 'T'))
    return Number.isNaN(date.getTime()) ? undefined : date
  }

  function toDateTimeLocal(value: string | null): string | null {
    const date = toDate(value)
    if (!date) return null
    const offset = date.getTimezoneOffset() * 60_000
    return new Date(date.getTime() - offset).toISOString().slice(0, 16)
  }

  function isToday(value: string | null): boolean {
    const date = toDate(value)
    if (!date) return false
    const now = new Date()
    return (
      date.getFullYear() === now.getFullYear() &&
      date.getMonth() === now.getMonth() &&
      date.getDate() === now.getDate()
    )
  }

  function isOverdue(item: Api.Bigo.TodoItem): boolean {
    const date = toDate(item.dueAt)
    return item.status === 'pending' && Boolean(date && date.getTime() < Date.now())
  }

  function formatDueAt(value: string): string {
    const date = toDate(value)
    if (!date) return ''
    if (isToday(value))
      return `今天 ${date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })}`
    return date.toLocaleString('zh-CN', {
      month: 'numeric',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    })
  }

  function priorityLabel(priority: Api.Bigo.TodoPriority): string {
    return priority === 'high' ? '高优先级' : priority === 'low' ? '低优先级' : '中优先级'
  }
</script>

<style scoped lang="scss">
  .drawer-heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    width: 100%;
    gap: 16px;
  }
  .drawer-heading div {
    display: grid;
    gap: 2px;
  }
  .drawer-heading span {
    color: var(--el-text-color-secondary);
    font-size: 10px;
    font-weight: 650;
    letter-spacing: 0.08em;
  }
  .drawer-heading h2 {
    margin: 0;
    font-size: 20px;
  }
  .todo-center {
    min-height: 100%;
    padding-bottom: 20px;
  }
  .todo-overview {
    display: flex;
    align-items: center;
    gap: 18px;
    padding: 18px;
    background: var(--el-fill-color-lighter);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 10px;
  }
  .overview-ring {
    display: grid;
    width: 72px;
    height: 72px;
    flex: 0 0 auto;
    place-items: center;
    border-radius: 50%;
    background: conic-gradient(
      var(--el-color-primary) var(--todo-progress),
      var(--el-border-color-lighter) 0
    );
    position: relative;
  }
  .overview-ring::after {
    position: absolute;
    inset: 5px;
    content: '';
    background: var(--el-bg-color);
    border-radius: inherit;
  }
  .overview-ring div {
    position: relative;
    z-index: 1;
    display: grid;
    justify-items: center;
  }
  .overview-ring strong {
    font-size: 20px;
    line-height: 1;
  }
  .overview-ring span {
    margin-top: 5px;
    color: var(--el-text-color-secondary);
    font-size: 10px;
  }
  .overview-copy {
    display: grid;
    gap: 5px;
    min-width: 0;
  }
  .overview-copy strong {
    font-size: 16px;
  }
  .overview-copy span {
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 1.6;
  }
  .todo-filters {
    display: flex;
    gap: 6px;
    margin: 18px 0 14px;
    padding-bottom: 12px;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }
  .todo-filters button {
    display: inline-flex;
    gap: 6px;
    align-items: center;
    padding: 7px 11px;
    color: var(--el-text-color-secondary);
    font-size: 13px;
    background: transparent;
    border: 0;
    border-radius: 7px;
    cursor: pointer;
    transition:
      color 0.16s ease,
      background-color 0.16s ease;
  }
  .todo-filters button span {
    min-width: 18px;
    padding: 1px 5px;
    font-size: 10px;
    text-align: center;
    background: var(--el-fill-color);
    border-radius: 999px;
  }
  .todo-filters button.active {
    color: var(--el-color-primary);
    background: var(--el-color-primary-light-9);
  }
  .todo-groups {
    display: grid;
    gap: 20px;
  }
  .group-heading {
    display: flex;
    align-items: center;
    gap: 7px;
    margin-bottom: 7px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }
  .group-heading small {
    padding: 1px 6px;
    background: var(--el-fill-color);
    border-radius: 999px;
  }
  .todo-list {
    display: grid;
    gap: 7px;
  }
  .todo-card {
    position: relative;
    display: flex;
    gap: 11px;
    align-items: flex-start;
    padding: 13px 10px 13px 13px;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 9px;
    transition:
      opacity 0.22s ease,
      transform 0.22s ease,
      border-color 0.16s ease;
  }
  .todo-card::before {
    position: absolute;
    top: 14px;
    bottom: 14px;
    left: 0;
    width: 2px;
    content: '';
    background: var(--el-color-info-light-5);
    border-radius: 0 2px 2px 0;
  }
  .todo-card.is-high::before {
    background: var(--el-color-danger-light-3);
  }
  .todo-card.is-low::before {
    background: var(--el-color-success-light-3);
  }
  .todo-card:hover {
    border-color: var(--el-border-color);
  }
  .todo-card.is-completing {
    opacity: 0.55;
    transform: translateX(7px);
  }
  .todo-card.is-completed .todo-main strong {
    color: var(--el-text-color-placeholder);
    text-decoration: line-through;
  }
  .todo-card.is-cancelled {
    opacity: 0.72;
  }
  .todo-card.is-cancelled .todo-main strong {
    color: var(--el-text-color-secondary);
    text-decoration: line-through;
  }
  .todo-check {
    display: grid;
    width: 22px;
    height: 22px;
    flex: 0 0 auto;
    place-items: center;
    margin-top: 1px;
    padding: 0;
    color: #fff;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color);
    border-radius: 50%;
    cursor: pointer;
    transition:
      background-color 0.16s ease,
      border-color 0.16s ease,
      transform 0.16s ease;
  }
  .todo-check:hover {
    border-color: var(--el-color-primary);
    transform: scale(1.06);
  }
  .is-completed .todo-check,
  .is-completing .todo-check {
    background: var(--el-color-success);
    border-color: var(--el-color-success);
    animation: todo-check 0.28s ease both;
  }
  .is-cancelled .todo-check {
    background: var(--el-fill-color);
  }
  .cancelled-mark {
    width: 8px;
    height: 1px;
    background: var(--el-text-color-placeholder);
  }
  .todo-main {
    display: grid;
    flex: 1;
    gap: 5px;
    min-width: 0;
  }
  .todo-main strong {
    overflow-wrap: anywhere;
    font-size: 14px;
    line-height: 1.5;
  }
  .todo-main p {
    display: -webkit-box;
    overflow: hidden;
    margin: 0;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 1.55;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
  }
  .todo-meta {
    display: flex;
    flex-wrap: wrap;
    gap: 8px 12px;
    align-items: center;
    color: var(--el-text-color-secondary);
    font-size: 10px;
  }
  .todo-meta span {
    display: inline-flex;
    gap: 3px;
    align-items: center;
  }
  .todo-meta .overdue {
    color: var(--el-color-danger);
  }
  .priority-label {
    opacity: 0.75;
  }
  .todo-empty {
    display: grid;
    justify-items: center;
    gap: 9px;
    min-height: 300px;
    align-content: center;
    padding: 30px;
    text-align: center;
  }
  .todo-empty span {
    max-width: 300px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 1.6;
  }
  .empty-check {
    display: grid;
    width: 46px;
    height: 46px;
    margin-bottom: 3px;
    color: var(--el-color-success);
    font-size: 22px;
    background: var(--el-color-success-light-9);
    border-radius: 50%;
    place-items: center;
  }
  .form-row {
    display: grid;
    grid-template-columns: minmax(0, 1.35fr) minmax(160px, 0.65fr);
    gap: 12px;
  }
  .full-control {
    width: 100%;
  }
  .reminder-box {
    padding: 14px;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 9px;
    transition:
      border-color 0.18s ease,
      background-color 0.18s ease;
  }
  .reminder-box.enabled {
    background: var(--el-color-primary-light-9);
    border-color: var(--el-color-primary-light-5);
  }
  .reminder-switch {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
  }
  .reminder-switch div {
    display: grid;
    gap: 3px;
  }
  .reminder-switch span {
    color: var(--el-text-color-secondary);
    font-size: 11px;
  }
  .reminder-fields {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 10px;
    margin-top: 15px;
    padding-top: 14px;
    border-top: 1px solid var(--el-border-color-lighter);
  }
  .reminder-fields :deep(.el-form-item) {
    margin-bottom: 0;
  }
  .reminder-fields-enter-active,
  .reminder-fields-leave-active {
    transition:
      opacity 0.18s ease,
      transform 0.18s ease;
  }
  .reminder-fields-enter-from,
  .reminder-fields-leave-to {
    opacity: 0;
    transform: translateY(-5px);
  }
  .todo-list-enter-active,
  .todo-list-leave-active {
    transition:
      opacity 0.2s ease,
      transform 0.2s ease;
  }
  .todo-list-enter-from,
  .todo-list-leave-to {
    opacity: 0;
    transform: translateX(8px);
  }
  @keyframes todo-check {
    0% {
      transform: scale(0.72);
    }
    70% {
      transform: scale(1.12);
    }
    100% {
      transform: scale(1);
    }
  }
  @media (max-width: 560px) {
    .form-row,
    .reminder-fields {
      grid-template-columns: 1fr;
    }
    .todo-overview {
      padding: 14px;
    }
    .drawer-heading h2 {
      font-size: 18px;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .todo-card,
    .todo-check,
    .reminder-box,
    .todo-list-enter-active,
    .todo-list-leave-active,
    .reminder-fields-enter-active,
    .reminder-fields-leave-active {
      transition: none;
      animation: none;
    }
  }
</style>
