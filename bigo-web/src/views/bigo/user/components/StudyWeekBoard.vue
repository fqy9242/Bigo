<template>
  <section class="study-week-board">
    <header class="week-toolbar">
      <div class="week-navigation">
        <ElButton size="small" aria-label="上一周" @click="changeWeek(-7)">‹</ElButton>
        <ElDatePicker
          :model-value="week"
          type="week"
          value-format="YYYY-MM-DD"
          format="YYYY 年 第 ww 周"
          :clearable="false"
          @update:model-value="pickWeek"
        />
        <ElButton size="small" aria-label="下一周" @click="changeWeek(7)">›</ElButton>
        <ElButton text size="small" @click="week = studyWeekStart(studyToday())">回到本周</ElButton>
      </div>
      <ElButton size="small" :disabled="!unfinished.length" @click="emit('carry', week)"
        >未完成的顺延一周</ElButton
      >
    </header>
    <div class="week-intro"
      ><strong>{{ week.slice(5) }} — {{ addStudyDays(week, 6).slice(5) }}</strong
      ><span
        >{{ currentTasks.filter((n) => n.status === 'done').length }} /
        {{ currentTasks.length }} 件已完成 · 先安排最重要的几件事，不必拆得很细</span
      ></div
    >
    <form class="week-quick-add" @submit.prevent="quickAdd">
      <ElInput
        v-model="title"
        maxlength="140"
        placeholder="例如：数学学完函数与极限，回做这一章的错题"
        aria-label="新增学习目标"
      />
      <ElSelect v-model="destination" aria-label="安排到哪一周"
        ><ElOption label="这一周" value="current" /><ElOption
          label="下一周"
          value="next" /><ElOption label="先不排期" value="inbox"
      /></ElSelect>
      <ElButton
        native-type="submit"
        type="primary"
        :disabled="!title.trim() || document.nodes.length >= 1000"
        >添加</ElButton
      >
    </form>
    <div class="week-columns">
      <section
        v-for="column in columns"
        :key="column.id"
        class="week-column"
        :class="{ 'is-drop': dragging?.target === column.id }"
        :data-study-week="column.id"
      >
        <header
          ><strong>{{ column.label }}</strong
          ><span>{{ column.tasks.length }}</span></header
        >
        <article
          v-for="task in column.tasks.slice(0, limit)"
          :key="task.id"
          class="week-task"
          :class="{ 'is-dragging': dragging?.id === task.id }"
        >
          <div class="week-task-main">
            <ElCheckbox
              :model-value="task.status === 'done'"
              :aria-label="`完成${task.title}`"
              @change="(done) => emit('patch', task.id, { status: done ? 'done' : 'pending' })"
            />
            <button class="week-task-title" @click="emit('edit', task.id)">{{ task.title }}</button>
          </div>
          <div class="week-task-bottom">
            <button
              v-if="!parents.has(task.id)"
              class="week-drag-handle"
              aria-label="拖动到其他周"
              title="拖动到其他列，改排到这一周；可以撤销"
              @pointerdown.stop.prevent="startDrag($event, task.id)"
              @pointermove="moveDrag"
              @pointerup="finishDrag"
              @pointercancel="dragging = undefined"
              >⠿</button
            >
            <span>{{
              task.status === 'doing'
                ? '进行中'
                : task.status === 'paused'
                  ? '已暂停'
                  : task.endDate && task.endDate < today
                    ? '之前未完成'
                    : task.startDate
                      ? `${task.startDate.slice(5)} — ${task.endDate.slice(5)}`
                      : '暂未排期'
            }}</span>
            <ElDropdown trigger="click" @command="(command) => taskCommand(task.id, command)"
              ><ElButton text size="small" aria-label="调整任务">···</ElButton
              ><template #dropdown
                ><ElDropdownMenu>
                  <ElDropdownItem command="doing">标记进行中</ElDropdownItem>
                  <ElDropdownItem command="done">标记完成</ElDropdownItem>
                  <ElDropdownItem command="current" :disabled="parents.has(task.id)"
                    >安排到这一周</ElDropdownItem
                  >
                  <ElDropdownItem command="next" :disabled="parents.has(task.id)"
                    >安排到下一周</ElDropdownItem
                  >
                  <ElDropdownItem command="inbox" :disabled="parents.has(task.id)"
                    >暂不排期</ElDropdownItem
                  >
                  <ElDropdownItem command="edit" divided>编辑 / 写备注</ElDropdownItem>
                </ElDropdownMenu></template
              ></ElDropdown
            >
          </div>
        </article>
        <div v-if="!column.tasks.length" class="week-empty">{{
          column.id === 'inbox' ? '暂存还没决定哪周做的事' : '留一点余地，随时调整'
        }}</div>
      </section>
    </div>
    <footer class="week-footer">
      <ElButton v-if="columns.some((c) => c.tasks.length > limit)" text @click="limit += 50"
        >显示更多目标</ElButton
      >
      <ElButton text @click="showCompleted = !showCompleted"
        >{{ showCompleted ? '收起' : '查看' }}这一周已完成（{{ completed.length }}）</ElButton
      >
      <ElButton v-if="laterCount" text @click="emit('all')"
        >还有 {{ laterCount }} 件更远的安排，查看全部</ElButton
      >
    </footer>
    <div v-if="showCompleted" class="week-completed"
      ><div v-for="task in completed" :key="task.id"
        ><ElCheckbox
          :model-value="true"
          :aria-label="`撤销完成${task.title}`"
          @change="emit('patch', task.id, { status: 'pending' })"
        /><button @click="emit('edit', task.id)">{{ task.title }}</button></div
      ><span v-if="!completed.length">这一周还没有完成的目标。</span></div
    >
    <div v-if="dragging" class="week-drag-hint">{{
      dragging.target ? '松开后改排到目标周，可撤销' : '拖到这一周、下一周或待安排'
    }}</div>
  </section>
</template>

<script setup lang="ts">
  import { useIntervalFn } from '@vueuse/core'
  import { addStudyDays, studyToday, type StudyDoc, type StudyNode } from '@/utils/bigo/study-plan'
  import { studyWeekStart, studyWeekTasks } from '@/utils/bigo/study-week'
  const props = defineProps<{ document: StudyDoc }>()
  const emit = defineEmits<{
    (e: 'add', title: string, week: string): void
    (e: 'schedule', id: string, week: string): void
    (e: 'carry', week: string): void
    (e: 'patch', id: string, patch: Partial<StudyNode>): void
    (e: 'edit', id: string): void
    (e: 'all'): void
  }>()
  const today = ref(studyToday()),
    week = ref(studyWeekStart(today.value)),
    title = ref(''),
    destination = ref('current'),
    showCompleted = ref(false),
    limit = ref(50)
  useIntervalFn(() => {
    const now = studyToday()
    if (now !== today.value) {
      if (week.value === studyWeekStart(today.value)) week.value = studyWeekStart(now)
      today.value = now
    }
  }, 60000)
  const nextWeek = computed(() => addStudyDays(week.value, 7))
  const parents = computed(() => new Set(props.document.nodes.map((n) => n.parentId)))
  const currentTasks = computed(() => studyWeekTasks(props.document, week.value))
  const completed = computed(() => currentTasks.value.filter((n) => n.status === 'done'))
  const unfinished = computed(() =>
    currentTasks.value.filter(
      (n) => !['done', 'paused'].includes(n.status) && !parents.value.has(n.id)
    )
  )
  const columns = computed(() => {
    const active = props.document.nodes.filter((n) => n.kind !== 'topic' && n.status !== 'done')
    const current = currentTasks.value.filter((n) => n.status !== 'done'),
      ids = new Set(current.map((n) => n.id))
    return [
      { id: 'current', label: '这一周', tasks: current },
      {
        id: 'next',
        label: '下一周',
        tasks: studyWeekTasks(props.document, nextWeek.value).filter(
          (n) => n.status !== 'done' && !ids.has(n.id)
        )
      },
      {
        id: 'inbox',
        label: '待安排',
        tasks: active.filter((n) => !n.startDate || n.endDate < week.value)
      }
    ]
  })
  const laterCount = computed(
    () =>
      props.document.nodes.filter(
        (n) =>
          n.kind !== 'topic' && n.status !== 'done' && n.startDate > addStudyDays(nextWeek.value, 6)
      ).length
  )
  const changeWeek = (days: number) => {
    week.value = addStudyDays(week.value, days)
  }
  const pickWeek = (value: string) => {
    const next = studyWeekStart(value)
    if (next) week.value = next
  }
  const targetDate = (key: string) =>
    key === 'current' ? week.value : key === 'next' ? nextWeek.value : ''
  const quickAdd = () => {
    if (!title.value.trim()) return
    emit('add', title.value.trim(), targetDate(destination.value))
    title.value = ''
  }
  const taskCommand = (id: string, command: string) => {
    if (command === 'edit') emit('edit', id)
    else if (command === 'done' || command === 'doing') emit('patch', id, { status: command })
    else emit('schedule', id, targetDate(command))
  }
  const dragging = ref<{ id: string; x: number; y: number; moved: boolean; target: string }>()
  const startDrag = (event: PointerEvent, id: string) => {
    if (event.button !== 0) return
    dragging.value = { id, x: event.clientX, y: event.clientY, moved: false, target: '' }
    ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
  }
  const moveDrag = (event: PointerEvent) => {
    if (!dragging.value) return
    const d = dragging.value
    if (Math.hypot(event.clientX - d.x, event.clientY - d.y) > 6) d.moved = true
    if (d.moved)
      d.target =
        window.document
          .elementFromPoint(event.clientX, event.clientY)
          ?.closest<HTMLElement>('[data-study-week]')?.dataset.studyWeek || ''
  }
  const finishDrag = () => {
    const d = dragging.value
    dragging.value = undefined
    if (d?.moved && ['current', 'next', 'inbox'].includes(d.target))
      emit('schedule', d.id, targetDate(d.target))
  }
</script>

<style scoped>
  /* stylelint-disable media-feature-range-notation -- Keep older Safari compatible. */
  .study-week-board {
    padding: 0 18px 16px;
  }

  .week-toolbar,
  .week-navigation,
  .week-intro,
  .week-quick-add,
  .week-footer {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    align-items: center;
  }

  .week-toolbar {
    justify-content: space-between;
  }

  .week-navigation :deep(.el-date-editor) {
    width: 180px;
  }

  .week-intro {
    margin: 16px 0;
    font-size: 13px;
  }

  .week-intro span {
    color: var(--el-text-color-secondary);
  }

  .week-quick-add {
    flex-wrap: nowrap;
    margin-bottom: 20px;
  }

  .week-quick-add > :deep(.el-input) {
    flex: 1;
  }

  .week-quick-add > :deep(.el-select) {
    width: 115px;
  }

  .week-columns {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 14px;
  }

  .week-column {
    min-height: 260px;
    padding: 12px;
    background: var(--el-fill-color-lighter);
    border: 1px solid transparent;
    border-radius: 8px;
    transition: border-color 0.15s;
  }

  .week-column.is-drop {
    border-color: var(--el-color-primary);
  }

  .week-column > header {
    display: flex;
    justify-content: space-between;
    margin-bottom: 14px;
    font-size: 13px;
  }

  .week-column > header span {
    color: var(--el-text-color-secondary);
  }

  .week-task {
    padding: 10px 12px;
    margin-bottom: 10px;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 6px;
  }

  .week-task.is-dragging {
    opacity: 0.5;
  }

  .week-task-main {
    display: flex;
    gap: 8px;
    align-items: flex-start;
  }

  .week-task-title,
  .week-completed button {
    flex: 1;
    padding: 5px 0;
    font: inherit;
    line-height: 1.6;
    color: inherit;
    text-align: left;
    overflow-wrap: anywhere;
    cursor: pointer;
    background: none;
    border: 0;
  }

  .week-task-title {
    font-size: 14px;
  }

  .week-task-bottom {
    display: flex;
    gap: 8px;
    align-items: center;
    font-size: 11px;
    color: var(--el-text-color-secondary);
  }

  .week-task-bottom > span {
    flex: 1;
  }

  .week-drag-handle {
    padding: 4px 6px;
    font-size: 18px;
    color: inherit;
    touch-action: none;
    cursor: grab;
    background: none;
    border: 0;
  }

  .week-empty {
    padding: 36px 6px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
    text-align: center;
  }

  .week-footer {
    margin-top: 12px;
  }

  .week-completed {
    display: grid;
    gap: 8px;
    padding: 10px;
    font-size: 13px;
    color: var(--el-text-color-secondary);
  }

  .week-completed > div {
    display: flex;
    gap: 10px;
    align-items: center;
  }

  .week-drag-hint {
    position: fixed;
    bottom: 24px;
    left: 50%;
    z-index: 30;
    padding: 8px 16px;
    font-size: 12px;
    pointer-events: none;
    background: var(--el-bg-color);
    border-radius: 6px;
    box-shadow: var(--el-box-shadow-light);
    transform: translateX(-50%);
  }

  @media (max-width: 760px) {
    .week-columns {
      grid-template-columns: 1fr;
    }

    .week-column {
      min-height: 120px;
    }

    .week-quick-add {
      flex-wrap: wrap;
    }

    .week-quick-add > :deep(.el-input) {
      flex-basis: 100%;
    }

    .week-intro {
      flex-direction: column;
      align-items: flex-start;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .week-column {
      transition: none;
    }
  }
</style>
