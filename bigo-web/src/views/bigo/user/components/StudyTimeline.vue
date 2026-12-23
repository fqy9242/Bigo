<template>
  <div class="study-timeline">
    <div class="timeline-toolbar"
      ><ElSegmented v-model="scale" :options="scales" size="small" /><ElButton
        size="small"
        @click="scrollToday"
        >定位今天</ElButton
      ><span>拖动移动，拖动两端调整时长；阶段会连同子任务平移</span></div
    >
    <div ref="scroller" class="timeline-scroll">
      <div class="timeline-header" :style="{ width: `${labelWidth + width}px` }"
        ><div class="timeline-label">阶段与任务</div
        ><div class="timeline-calendar" :style="{ width: `${width}px` }"
          ><span v-for="tick in ticks" :key="tick.date" :style="{ left: `${tick.x}px` }">{{
            tick.label
          }}</span></div
        ></div
      >
      <div
        v-for="row in rows"
        :key="row.node.id"
        class="timeline-row"
        :class="{ selected: row.node.id === selectedId }"
        :style="{ width: `${labelWidth + width}px` }"
      >
        <div
          class="timeline-label"
          :style="{ paddingLeft: `${10 + row.depth * 14}px` }"
          @click="emit('select', row.node.id)"
          ><button
            v-if="hasChildren.has(row.node.id)"
            class="timeline-fold"
            @click.stop="emit('patch', row.node.id, { collapsed: !row.node.collapsed })"
            >{{ row.node.collapsed ? '▸' : '▾' }}</button
          ><span :title="row.node.title">{{ row.node.title }}</span></div
        >
        <div
          class="timeline-track"
          :style="{ width: `${width}px`, backgroundSize: `${dayWidth}px 100%` }"
          @dblclick="emit('edit', row.node.id)"
        >
          <span
            v-if="todayX >= 0 && todayX < width"
            class="timeline-today"
            :style="{ left: `${todayX}px` }"
          />
          <div
            v-if="row.range"
            class="timeline-bar"
            :class="{
              'is-group': hasChildren.has(row.node.id),
              'is-done': row.node.status === 'done',
              'is-milestone': row.node.kind === 'milestone'
            }"
            :style="barStyle(row)"
            :title="`${row.node.title}：${rangeFor(row).start} 至 ${rangeFor(row).end}`"
            @pointerdown.stop="begin($event, row, 'move')"
            @pointermove="move"
            @pointerup="finish"
            @pointercancel="drag = undefined"
            @dblclick.stop="emit('edit', row.node.id)"
          >
            <span
              v-if="!hasChildren.has(row.node.id) && row.node.kind !== 'milestone'"
              class="timeline-resize left"
              @pointerdown.stop="begin($event, row, 'start')"
            />
            <span
              v-if="row.node.kind !== 'milestone'"
              class="timeline-progress"
              :style="{ width: `${row.node.progress}%` }"
            />
            <span
              v-if="!hasChildren.has(row.node.id) && row.node.kind !== 'milestone'"
              class="timeline-resize right"
              @pointerdown.stop="begin($event, row, 'end')"
            />
          </div>
          <button v-else class="timeline-unscheduled" @click="emit('edit', row.node.id)"
            >+ 排期</button
          >
        </div>
      </div>
    </div>
    <p v-if="drag" class="timeline-drag-label"
      >{{ drag.delta >= 0 ? '+' : '' }}{{ drag.delta }} 天 · 松开应用，撤销可恢复</p
    >
  </div>
</template>

<script setup lang="ts">
  import {
    addStudyDays,
    studyDay,
    studyRows,
    studyRange,
    studyToday,
    STUDY_DAY,
    type StudyDoc,
    type StudyNode
  } from '@/utils/bigo/study-plan'
  const props = defineProps<{ document: StudyDoc; selectedId: string }>()
  const emit = defineEmits<{
    (event: 'select', id: string): void
    (event: 'edit', id: string): void
    (event: 'shift', id: string, days: number): void
    (event: 'resize', id: string, start: string, end: string): void
    (event: 'patch', id: string, patch: Partial<StudyNode>): void
  }>()
  const labelWidth = 250
  const scales = [
    { label: '日', value: 'day' },
    { label: '周', value: 'week' },
    { label: '月', value: 'month' }
  ]
  const scale = ref('week'),
    scroller = ref<HTMLElement>()
  const dayWidth = computed(() => (scale.value === 'day' ? 32 : scale.value === 'month' ? 4 : 12))
  const hasChildren = computed(() => new Set(props.document.nodes.map((n) => n.parentId)))
  const rows = computed(() =>
    studyRows(props.document).map((row) => ({
      ...row,
      range: studyRange(props.document, row.node.id)
    }))
  )
  const bounds = computed(() => {
    const range = studyRange(props.document, props.document.rootId)
    const dates = [props.document.startDate, props.document.endDate, range?.start, range?.end]
      .filter((v): v is string => !!v)
      .sort()
    return {
      start: addStudyDays(dates[0] || studyToday(), -3),
      end: addStudyDays(dates.at(-1) || addStudyDays(studyToday(), 30), 7)
    }
  })
  const width = computed(() =>
    Math.max(
      600,
      (Math.round((studyDay(bounds.value.end)! - studyDay(bounds.value.start)!) / STUDY_DAY) + 1) *
        dayWidth.value
    )
  )
  const todayX = computed(
    () => ((studyDay(studyToday())! - studyDay(bounds.value.start)!) / STUDY_DAY) * dayWidth.value
  )
  const ticks = computed(() => {
    const result = []
    const length = Math.ceil(width.value / dayWidth.value)
    for (let i = 0; i < length; i++) {
      const date = addStudyDays(bounds.value.start, i)
      if (scale.value === 'month' ? date.endsWith('-01') || i === 0 : i % 7 === 0)
        result.push({
          date,
          x: i * dayWidth.value,
          label: scale.value === 'month' ? date.slice(0, 7) : date.slice(5)
        })
    }
    return result
  })
  type Row = (typeof rows.value)[number]
  const drag = ref<{
    id: string
    mode: 'move' | 'start' | 'end'
    x: number
    delta: number
    range: { start: string; end: string }
  }>()
  const rangeFor = (row: Row) => {
    const base = row.range!
    if (drag.value?.id !== row.node.id) return base
    const d = drag.value
    return {
      start: d.mode === 'end' ? base.start : addStudyDays(base.start, d.delta),
      end: d.mode === 'start' ? base.end : addStudyDays(base.end, d.delta)
    }
  }
  const barStyle = (row: Row) => {
    const range = rangeFor(row),
      left = ((studyDay(range.start)! - studyDay(bounds.value.start)!) / STUDY_DAY) * dayWidth.value
    return {
      left: `${left}px`,
      width:
        row.node.kind === 'milestone'
          ? '14px'
          : `${Math.max(1, Math.round((studyDay(range.end)! - studyDay(range.start)!) / STUDY_DAY) + 1) * dayWidth.value}px`
    }
  }
  const begin = (event: PointerEvent, row: Row, mode: 'move' | 'start' | 'end') => {
    if (event.button !== 0 || !row.range) return
    emit('select', row.node.id)
    drag.value = { id: row.node.id, mode, x: event.clientX, delta: 0, range: row.range }
    ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
  }
  const move = (event: PointerEvent) => {
    if (!drag.value) return
    const d = drag.value
    let delta = Math.round((event.clientX - d.x) / dayWidth.value)
    if (d.mode === 'start')
      delta = Math.min(
        delta,
        Math.round((studyDay(d.range.end)! - studyDay(d.range.start)!) / STUDY_DAY)
      )
    if (d.mode === 'end')
      delta = Math.max(
        delta,
        -Math.round((studyDay(d.range.end)! - studyDay(d.range.start)!) / STUDY_DAY)
      )
    d.delta = delta
  }
  const finish = () => {
    const d = drag.value
    drag.value = undefined
    if (!d?.delta) return
    if (d.mode === 'move') emit('shift', d.id, d.delta)
    else
      emit(
        'resize',
        d.id,
        d.mode === 'end' ? d.range.start : addStudyDays(d.range.start, d.delta),
        d.mode === 'start' ? d.range.end : addStudyDays(d.range.end, d.delta)
      )
  }
  const scrollToday = () => {
    if (scroller.value) scroller.value.scrollLeft = Math.max(0, todayX.value - 100)
  }
</script>

<style scoped>
  .timeline-toolbar {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    align-items: center;
    padding: 12px;
  }

  .timeline-toolbar span,
  .timeline-drag-label {
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }

  .timeline-scroll {
    position: relative;
    min-height: 320px;
    max-height: 64vh;
    overflow: auto;
    border-top: 1px solid var(--el-border-color-lighter);
  }

  .timeline-header,
  .timeline-row {
    display: flex;
    height: 40px;
  }

  .timeline-header {
    position: sticky;
    top: 0;
    z-index: 4;
    background: var(--el-bg-color);
    border-bottom: 1px solid var(--el-border-color);
  }

  .timeline-label {
    position: sticky;
    left: 0;
    z-index: 2;
    box-sizing: border-box;
    display: flex;
    flex: 0 0 250px;
    gap: 5px;
    align-items: center;
    min-width: 0;
    padding: 0 10px;
    font-size: 12px;
    cursor: pointer;
    background: var(--el-bg-color);
    border-right: 1px solid var(--el-border-color);
  }

  .timeline-label span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .timeline-fold {
    padding: 3px;
    color: var(--el-text-color-secondary);
    cursor: pointer;
    background: transparent;
    border: 0;
  }

  .timeline-calendar,
  .timeline-track {
    position: relative;
    flex-shrink: 0;
  }

  .timeline-calendar span {
    position: absolute;
    top: 13px;
    padding-left: 4px;
    font-size: 11px;
    color: var(--el-text-color-secondary);
  }

  .timeline-track {
    background-image: linear-gradient(
      to right,
      var(--el-border-color-extra-light) 1px,
      transparent 1px
    );
    border-bottom: 1px solid var(--el-border-color-extra-light);
  }

  .timeline-row.selected .timeline-label {
    color: var(--el-color-primary);
  }

  .timeline-bar {
    position: absolute;
    top: 10px;
    box-sizing: border-box;
    min-width: 4px;
    height: 20px;
    overflow: hidden;
    touch-action: none;
    cursor: grab;
    background: #c9d8eb;
    border: 1px solid #7899c0;
    border-radius: 4px;
  }

  .timeline-bar.is-group {
    top: 13px;
    height: 14px;
    background: #869ab2;
  }

  .timeline-bar.is-done {
    background: #abd7bc;
    border-color: #70a783;
  }

  .timeline-bar.is-milestone {
    top: 13px;
    height: 14px;
    background: #b0a2d3;
    border-radius: 2px;
    transform: rotate(45deg);
  }

  .timeline-progress {
    position: absolute;
    top: 0;
    bottom: 0;
    left: 0;
    pointer-events: none;
    background: rgb(65 100 150 / 22%);
  }

  .timeline-resize {
    position: absolute;
    top: 0;
    bottom: 0;
    z-index: 2;
    width: 7px;
    touch-action: none;
    cursor: ew-resize;
  }

  .timeline-resize.left {
    left: 0;
  }

  .timeline-resize.right {
    right: 0;
  }

  .timeline-today {
    position: absolute;
    top: 0;
    bottom: 0;
    z-index: 1;
    width: 1px;
    pointer-events: none;
    background: var(--el-color-danger);
  }

  .timeline-unscheduled {
    margin: 9px 12px;
    font-size: 12px;
    color: var(--el-text-color-placeholder);
    cursor: pointer;
    background: transparent;
    border: 0;
  }

  .timeline-drag-label {
    margin: 8px 12px;
  }
</style>
