<template>
  <div class="mindmap-shell">
    <div class="mindmap-tools">
      <ElButton size="small" @click="emit('add', false)">子主题 · Tab</ElButton
      ><ElButton size="small" @click="emit('add', true)">同级主题 · Enter</ElButton>
      <ElButton size="small" @click="startRename(selectedId)">编辑文字</ElButton
      ><ElButton size="small" @click="emit('edit')">主题详情</ElButton>
      <span class="mindmap-spacer" /><ElButton size="small" @click="zoomAt(zoom / 1.2)">−</ElButton
      ><span class="mindmap-scale">{{ Math.round(zoom * 100) }}%</span
      ><ElButton size="small" @click="zoomAt(zoom * 1.2)">＋</ElButton
      ><ElButton size="small" @click="fit">适应画布</ElButton>
    </div>
    <div
      ref="host"
      class="mindmap-viewport"
      tabindex="0"
      aria-label="思维导图画布；Tab添加子主题，Enter添加同级主题，F2编辑，Delete删除，Ctrl或Command加Z撤销"
      @pointerdown="startPan"
      @pointermove="movePointer"
      @pointerup="endPointer"
      @pointercancel="cancelPointer"
      @wheel.prevent="wheel"
      @keydown="keyDown"
    >
      <div
        class="mindmap-world"
        :style="{
          width: `${layout.width}px`,
          height: `${layout.height}px`,
          transform: `translate(${pan.x}px,${pan.y}px) scale(${zoom})`
        }"
      >
        <svg class="mindmap-edges" :width="layout.width" :height="layout.height" aria-hidden="true">
          <path v-for="edge in layout.edges" :key="edge.to" :d="edge.path" />
        </svg>
        <div
          v-for="position in layout.positions"
          :key="position.node.id"
          class="mind-node"
          :data-node-id="position.node.id"
          :class="{
            'is-root': position.node.id === document.rootId,
            'is-selected': selectedId === position.node.id,
            'is-drop': dragging?.over === position.node.id,
            'is-dragging': dragging?.id === position.node.id && dragging.moved,
            'is-done': position.node.status === 'done'
          }"
          :style="{
            left: `${position.x}px`,
            top: `${position.y}px`,
            width: `${position.width}px`,
            height: `${position.height}px`,
            borderColor: position.node.color || undefined
          }"
          @pointerdown.stop="startNode($event, position.node.id)"
          @dblclick.stop="startRename(position.node.id)"
        >
          <textarea
            v-if="editingId === position.node.id"
            ref="editInputs"
            v-model="editText"
            class="mind-node-input"
            maxlength="140"
            aria-label="编辑主题文字"
            @pointerdown.stop
            @keydown.enter.exact.prevent="finishRename"
            @keydown.esc.prevent.stop="editingId = ''"
            @blur="finishRename"
          />
          <template v-else
            ><span class="mind-node-title"
              ><span
                v-for="(line, index) in mindTitleLines(
                  position.node.title,
                  position.node.id === document.rootId ? 14 : 12
                )"
                :key="index"
                class="mind-title-line"
                >{{ line }}</span
              ></span
            ><small v-if="position.node.kind !== 'topic'"
              >{{
                position.node.kind === 'milestone' ? '◇ 里程碑' : statusLabel(position.node.status)
              }}
              · {{ position.node.progress }}%</small
            ></template
          >
          <button
            v-if="childCounts.get(position.node.id)"
            class="mind-collapse"
            type="button"
            :aria-label="position.node.collapsed ? '展开子主题' : '折叠子主题'"
            @pointerdown.stop
            @click.stop="emit('patch', position.node.id, { collapsed: !position.node.collapsed })"
            >{{ position.node.collapsed ? `+${childCounts.get(position.node.id)}` : '−' }}</button
          >
        </div>
      </div>
      <div v-if="dragging?.moved" class="mindmap-drag-hint">{{
        dragging.over ? '松开移动到目标主题下' : '拖到其他主题上可调整层级；Esc取消'
      }}</div>
    </div>
    <footer class="mindmap-help"
      >双击编辑 · 拖动主题调整层级 · 空白处拖动画布 · Ctrl/⌘ + 滚轮缩放 · Ctrl/⌘ + Z 撤销</footer
    >
  </div>
</template>

<script setup lang="ts">
  import {
    layoutMindmap,
    mindTitleLines,
    studyBranch,
    type StudyDoc,
    type StudyNode
  } from '@/utils/bigo/study-plan'
  const props = defineProps<{ document: StudyDoc; selectedId: string }>()
  const emit = defineEmits<{
    (event: 'select', id: string): void
    (event: 'patch', id: string, patch: Partial<StudyNode>): void
    (event: 'reparent', id: string, parentId: string): void
    (event: 'add', sibling: boolean): void
    (event: 'remove'): void
    (event: 'save'): void
    (event: 'undo'): void
    (event: 'redo'): void
    (event: 'edit'): void
  }>()
  const host = ref<HTMLElement>()
  const editInputs = ref<HTMLTextAreaElement[]>()
  const layout = computed(() => layoutMindmap(props.document))
  const zoom = ref(1),
    pan = reactive({ x: 0, y: 0 })
  const editingId = ref(''),
    editText = ref('')
  const dragging = ref<{
    id: string
    x: number
    y: number
    moved: boolean
    over: string
    branch: Set<string>
  }>()
  let panning: { x: number; y: number; startX: number; startY: number } | undefined
  const childCounts = computed(() => {
    const map = new Map<string, number>()
    for (const n of props.document.nodes) map.set(n.parentId, (map.get(n.parentId) || 0) + 1)
    return map
  })
  const statusLabel = (status: string) =>
    ({ pending: '未开始', doing: '进行中', done: '已完成', paused: '暂停' })[status] || ''
  const fit = async () => {
    await nextTick()
    if (!host.value) return
    zoom.value = Math.max(
      0.12,
      Math.min(
        1,
        (host.value.clientWidth - 64) / layout.value.width,
        (host.value.clientHeight - 48) / layout.value.height
      )
    )
    pan.x = (host.value.clientWidth - layout.value.width * zoom.value) / 2
    pan.y = (host.value.clientHeight - layout.value.height * zoom.value) / 2
  }
  const zoomAt = (
    value: number,
    x = (host.value?.clientWidth || 800) / 2,
    y = (host.value?.clientHeight || 500) / 2
  ) => {
    const next = Math.max(0.1, Math.min(2.5, value)),
      ratio = next / zoom.value
    pan.x = x - (x - pan.x) * ratio
    pan.y = y - (y - pan.y) * ratio
    zoom.value = next
  }
  const startRename = async (id: string) => {
    const node = props.document.nodes.find((n) => n.id === id)
    if (!node) return
    emit('select', id)
    editingId.value = id
    editText.value = node.title
    await nextTick()
    editInputs.value?.[0]?.focus()
    editInputs.value?.[0]?.select()
  }
  const finishRename = () => {
    const id = editingId.value
    if (!id) return
    editingId.value = ''
    if (editText.value.trim()) emit('patch', id, { title: editText.value.trim() })
  }
  const startNode = (event: PointerEvent, id: string) => {
    if (event.button !== 0 || editingId.value) return
    emit('select', id)
    host.value?.focus({ preventScroll: true })
    if (id !== props.document.rootId) {
      dragging.value = {
        id,
        x: event.clientX,
        y: event.clientY,
        moved: false,
        over: '',
        branch: studyBranch(props.document, id)
      }
      ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
    }
  }
  const startPan = (event: PointerEvent) => {
    if (event.button !== 0 || (event.target as HTMLElement).closest('.mind-node')) return
    host.value?.focus({ preventScroll: true })
    panning = { x: pan.x, y: pan.y, startX: event.clientX, startY: event.clientY }
    host.value?.setPointerCapture(event.pointerId)
  }
  const movePointer = (event: PointerEvent) => {
    if (panning) {
      pan.x = panning.x + event.clientX - panning.startX
      pan.y = panning.y + event.clientY - panning.startY
    }
    const drag = dragging.value
    if (!drag) return
    if (Math.hypot(event.clientX - drag.x, event.clientY - drag.y) > 6) drag.moved = true
    if (!drag.moved) return
    const target =
      window.document
        .elementFromPoint(event.clientX, event.clientY)
        ?.closest<HTMLElement>('[data-node-id]')?.dataset.nodeId || ''
    drag.over = target && !drag.branch.has(target) ? target : ''
  }
  const endPointer = () => {
    panning = undefined
    const drag = dragging.value
    dragging.value = undefined
    if (drag?.moved && drag.over) emit('reparent', drag.id, drag.over)
  }
  const cancelPointer = () => {
    panning = undefined
    dragging.value = undefined
  }
  const wheel = (event: WheelEvent) => {
    if (event.ctrlKey || event.metaKey) {
      const rect = host.value!.getBoundingClientRect()
      zoomAt(
        zoom.value * Math.exp(-event.deltaY * 0.004),
        event.clientX - rect.left,
        event.clientY - rect.top
      )
    } else {
      pan.x -= event.deltaX
      pan.y -= event.deltaY
    }
  }
  const keyDown = (event: KeyboardEvent) => {
    if (event.key === 'Escape') {
      cancelPointer()
      return
    }
    if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 's') {
      event.preventDefault()
      finishRename()
      emit('save')
      return
    }
    if ((event.target as HTMLElement).matches('input,textarea,[contenteditable=true]')) return
    if (event.key === 'Tab') {
      event.preventDefault()
      emit('add', false)
    } else if (event.key === 'Enter') {
      event.preventDefault()
      emit('add', true)
    } else if (event.key === 'F2' || event.key === ' ') {
      event.preventDefault()
      void startRename(props.selectedId)
    } else if (event.key === 'Delete' || event.key === 'Backspace') {
      event.preventDefault()
      emit('remove')
    } else if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'z') {
      event.preventDefault()
      if (event.shiftKey) emit('redo')
      else emit('undo')
    } else if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'y') {
      event.preventDefault()
      emit('redo')
    }
  }
  let previousRoot: { id: string; x: number; y: number } | undefined
  watch(
    layout,
    (next) => {
      const root = next.positions.find((p) => p.node.id === props.document.rootId)!
      if (previousRoot?.id === root.node.id) {
        pan.x += (previousRoot.x - root.x) * zoom.value
        pan.y += (previousRoot.y - root.y) * zoom.value
      }
      previousRoot = { id: root.node.id, x: root.x, y: root.y }
    },
    { immediate: true }
  )
  watch(
    () => props.document.rootId,
    () => {
      editingId.value = ''
      void fit()
    }
  )
  watch(
    () => props.selectedId,
    async () => {
      await nextTick()
      const p = layout.value.positions.find((p) => p.node.id === props.selectedId)
      if (!p || !host.value) return
      const x = p.x * zoom.value + pan.x,
        y = p.y * zoom.value + pan.y
      if (
        x < 20 ||
        y < 20 ||
        x + p.width * zoom.value > host.value.clientWidth - 20 ||
        y + p.height * zoom.value > host.value.clientHeight - 20
      ) {
        pan.x = host.value.clientWidth / 2 - (p.x + p.width / 2) * zoom.value
        pan.y = host.value.clientHeight / 2 - (p.y + p.height / 2) * zoom.value
      }
    }
  )
  onMounted(() => {
    void fit()
  })
</script>

<style scoped>
  .mindmap-shell {
    min-width: 0;
  }

  .mindmap-tools {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    align-items: center;
    padding: 10px;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }

  .mindmap-tools :deep(.el-button) {
    margin-left: 0;
  }

  .mindmap-spacer {
    flex: 1;
  }

  .mindmap-scale {
    min-width: 42px;
    font-size: 12px;
    text-align: center;
  }

  .mindmap-viewport {
    position: relative;
    height: min(64vh, 680px);
    min-height: 350px;
    overflow: hidden;
    touch-action: none;
    background: radial-gradient(var(--el-border-color) 0.7px, transparent 0.7px) 0 0 / 20px 20px;
    outline: none;
  }

  .mindmap-world {
    position: absolute;
    top: 0;
    left: 0;
    transform-origin: 0 0;
  }

  .mindmap-edges {
    position: absolute;
    overflow: visible;
    pointer-events: none;
  }

  .mindmap-edges path {
    fill: none;
    stroke: #a4b3c5;
    stroke-width: 2;
  }

  .mind-node {
    position: absolute;
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    justify-content: center;
    padding: 10px 12px;
    color: var(--el-text-color-primary);
    cursor: grab;
    user-select: none;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color);
    border-radius: 8px;
  }

  .mind-node.is-root {
    font-weight: 600;
    background: var(--el-color-primary-light-9);
  }

  .mind-node.is-selected {
    outline: 2px solid var(--el-color-primary);
    outline-offset: 2px;
  }

  .mind-node.is-drop {
    background: var(--el-color-success-light-9);
    outline: 3px solid var(--el-color-success);
  }

  .mind-node.is-dragging {
    opacity: 0.45;
  }

  .mind-node.is-done small {
    color: var(--el-color-success);
  }

  .mind-node-title {
    font-size: 13px;
    line-height: 18px;
    overflow-wrap: anywhere;
    white-space: pre-wrap;
  }

  .mind-node small {
    margin-top: 3px;
    font-size: 10px;
    line-height: 12px;
    color: var(--el-text-color-secondary);
  }

  .mind-title-line {
    display: block;
    white-space: pre;
  }

  .mind-node-input {
    width: 100%;
    height: 100%;
    font-size: 13px;
    line-height: 18px;
    color: var(--el-text-color-primary);
    resize: none;
    background: var(--el-bg-color);
    border: 0;
    outline: none;
  }

  .mind-collapse {
    position: absolute;
    right: -15px;
    bottom: -10px;
    min-width: 25px;
    height: 22px;
    padding: 0 4px;
    font-size: 11px;
    color: var(--el-text-color-secondary);
    cursor: pointer;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color);
    border-radius: 11px;
  }

  .mindmap-help {
    padding: 9px 12px;
    font-size: 12px;
    line-height: 1.6;
    color: var(--el-text-color-secondary);
    border-top: 1px solid var(--el-border-color-lighter);
  }

  .mindmap-drag-hint {
    position: absolute;
    bottom: 16px;
    left: 50%;
    padding: 8px 14px;
    font-size: 12px;
    white-space: nowrap;
    pointer-events: none;
    background: var(--el-bg-color);
    border-radius: 6px;
    box-shadow: var(--el-box-shadow-light);
    transform: translateX(-50%);
  }
</style>
