<template>
  <div class="mindmap-shell">
    <div class="mindmap-tools">
      <ElButton size="small" type="primary" plain @click="beginTopic(false)"
        >＋ 子主题 <kbd>Tab</kbd></ElButton
      >
      <ElButton size="small" @click="beginTopic(true)">同级主题 <kbd>Enter</kbd></ElButton>
      <ElButton size="small" @click="openDetails">笔记</ElButton>
      <ElButton size="small" :loading="imageUploading" @click="chooseImages(false)">图片</ElButton>
      <ElDropdown @command="menuCommand"
        ><ElButton size="small">更多</ElButton
        ><template #dropdown
          ><ElDropdownMenu>
            <ElDropdownItem command="rename">编辑名称 · F2</ElDropdownItem>
            <ElDropdownItem command="layout">自动排版</ElDropdownItem>
            <ElDropdownItem command="mode">{{
              dragMode === 'move' ? '切换为调整层级' : '切换为自由移动'
            }}</ElDropdownItem>
            <ElDropdownItem v-if="selectedImage" command="image-preview" divided
              >预览图片</ElDropdownItem
            >
            <ElDropdownItem v-if="selectedImage" command="image-larger">放大图片</ElDropdownItem>
            <ElDropdownItem v-if="selectedImage" command="image-smaller">缩小图片</ElDropdownItem>
            <ElDropdownItem v-if="selectedImage" command="image-replace">替换图片</ElDropdownItem>
            <ElDropdownItem v-if="selectedImage" command="image-remove">移除图片</ElDropdownItem>
            <ElDropdownItem v-if="emptyCount" command="cleanup" divided
              >整理 {{ emptyCount }} 个空白主题</ElDropdownItem
            >
          </ElDropdownMenu></template
        ></ElDropdown
      >
      <ElTag v-if="dragMode === 'reparent'" size="small" closable @close="dragMode = 'move'"
        >调整层级中</ElTag
      >
      <span class="mindmap-spacer" />
      <span v-if="imageUploading" class="mindmap-upload-state">{{ imageUploadText }}</span>
      <ElButton v-if="emptyCount" size="small" text @click="emit('clean-empty')"
        >整理空白（{{ emptyCount }}）</ElButton
      >
    </div>
    <div
      ref="host"
      class="mindmap-viewport"
      tabindex="0"
      aria-label="思维导图画布；Tab子主题，Enter同级，直接输入编辑，方向键选择，Delete删除"
      @pointerdown="startPan"
      @pointermove="movePointer"
      @pointerup="endPointer"
      @pointercancel="cancelPointer"
      @lostpointercapture="cancelPointer"
      @click="focusCanvas"
      @dragstart.prevent
      @wheel.prevent="wheel"
      @keydown="keyDown"
      @paste="pasteImages"
      @contextmenu.prevent="contextMenu = undefined"
    >
      <div
        class="mindmap-world"
        :style="{
          width: `${renderedLayout.width}px`,
          height: `${renderedLayout.height}px`,
          transform: `translate(${pan.x}px,${pan.y}px) scale(${zoom})`
        }"
      >
        <svg
          class="mindmap-edges"
          :width="renderedLayout.width"
          :height="renderedLayout.height"
          aria-hidden="true"
        >
          <path v-for="edge in renderedLayout.edges" :key="edge.to" :d="edge.path" />
        </svg>
        <div
          v-for="position in renderedLayout.positions"
          :key="position.node.id"
          class="mind-node"
          :data-node-id="position.node.id"
          draggable="false"
          :class="{
            'is-root': position.node.id === document.rootId,
            'is-selected': activeId === position.node.id,
            'is-drop': dragging?.over === position.node.id,
            'is-dragging': dragging?.id === position.node.id && dragging.moved,
            'is-done': position.node.status === 'done',
            'is-editing': editingId === position.node.id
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
          @contextmenu.prevent.stop="openContext($event, position.node.id)"
        >
          <textarea
            v-if="activeId === position.node.id"
            :ref="(element) => setEditInput(element, position.node.id)"
            v-model="editText"
            class="mind-node-input"
            :class="{ 'is-proxy': editingId !== position.node.id }"
            :style="
              position.node.image
                ? {
                    height: `${mindTitleLines(position.node.title, position.node.id === document.rootId ? 14 : 12).length * 18 + 4}px`
                  }
                : {}
            "
            :maxlength="position.node.id === document.rootId ? 120 : 140"
            tabindex="-1"
            :aria-label="
              editingId === position.node.id
                ? '编辑主题名称'
                : `选中${position.node.title}，可直接输入编辑`
            "
            placeholder="输入主题名称"
            @pointerdown.stop
            @click.stop
            @dblclick.stop
            @contextmenu.stop
            @beforeinput="beginTyping($event, position.node.id)"
            @compositionstart="beginTyping($event, position.node.id)"
            @keydown.stop="editorKeyDown($event, position.node.id)"
            @blur="finishOnBlur(position.node.id)"
          />
          <div
            class="mind-node-caption"
            :style="{ visibility: editingId === position.node.id ? 'hidden' : undefined }"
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
            >
            <small v-if="position.node.kind !== 'topic'"
              >{{
                position.node.kind === 'milestone' ? '◇ 里程碑' : statusLabel(position.node.status)
              }}
              · {{ position.node.progress }}%</small
            ></div
          >
          <img
            v-if="position.node.image"
            class="mind-node-picture"
            :src="position.node.image.url"
            :style="{
              width: `${position.node.image.width}px`,
              height: `${position.node.image.height}px`
            }"
            alt="主题图片，点击预览"
            :draggable="false"
            @click.stop="openImage(position.node.image.url)"
            @dblclick.stop="openImage(position.node.image.url)"
          />
          <button
            v-if="activeId === position.node.id && !editingId"
            class="mind-add"
            type="button"
            aria-label="添加子主题"
            title="添加子主题 · Tab"
            :style="
              position.side < 0 && position.node.id !== document.rootId
                ? { left: '-11px', right: 'auto' }
                : {}
            "
            @pointerdown.stop
            @click.stop="beginTopic(false)"
            >＋</button
          >
          <button
            v-if="childCounts.get(position.node.id)"
            class="mind-collapse"
            type="button"
            :aria-label="position.node.collapsed ? '展开子主题' : '折叠子主题'"
            @pointerdown.stop
            @click.stop="toggleFold(position.node.id)"
            >{{ position.node.collapsed ? `▸ ${childCounts.get(position.node.id)}` : '▾' }}</button
          >
        </div>
      </div>
      <div class="mindmap-zoom" @pointerdown.stop @click.stop>
        <button aria-label="缩小" @click="zoomAt(zoom / 1.2)">−</button
        ><button title="恢复100%" @click="zoomAt(1)">{{ Math.round(zoom * 100) }}%</button
        ><button aria-label="放大" @click="zoomAt(zoom * 1.2)">＋</button
        ><button @click="centerRoot">中心</button><button @click="fit">全图</button>
      </div>
      <div v-if="dragging?.moved" class="mindmap-drag-hint">{{
        dragging.reparenting
          ? dragging.over
            ? '松开移入此主题'
            : '拖到其他主题上调整层级'
          : '松开保存位置 · Esc取消'
      }}</div>
    </div>
    <footer class="mindmap-help"
      >Tab 子主题 · Enter 同级 · Ctrl/⌘+V 粘贴截图 · 点击图片预览 · Alt/Option 拖动改层级</footer
    >
    <Teleport to="body"
      ><div
        v-if="contextMenu"
        class="mindmap-context-menu"
        role="menu"
        :style="{ left: `${contextMenu.x}px`, top: `${contextMenu.y}px` }"
        @pointerdown.stop
        @keydown.esc.stop.prevent="contextMenu = undefined"
      >
        <button role="menuitem" @click="menuCommand('child')">添加子主题 <kbd>Tab</kbd></button
        ><button role="menuitem" @click="menuCommand('sibling')">添加同级 <kbd>Enter</kbd></button>
        <button role="menuitem" @click="menuCommand('rename')">编辑名称 <kbd>F2</kbd></button
        ><button role="menuitem" @click="menuCommand('notes')">笔记 / 详情</button>
        <button role="menuitem" @click="menuCommand('image-add')">上传图片</button>
        <button v-if="selectedImage" role="menuitem" @click="menuCommand('image-preview')"
          >预览图片</button
        >
        <button v-if="selectedImage" role="menuitem" @click="menuCommand('image-remove')"
          >移除图片</button
        >
        <button
          role="menuitem"
          :disabled="contextMenu.id === document.rootId"
          class="is-danger"
          @click="menuCommand('remove')"
          >删除分支 <kbd>Del</kbd></button
        >
      </div></Teleport
    >
    <input
      ref="imageInput"
      type="file"
      accept="image/png,image/jpeg,image/webp,image/gif"
      :multiple="!imageReplacing"
      class="mindmap-file-input"
      @change="pickImages"
    />
    <ElImageViewer
      v-if="previewImages.length"
      :url-list="previewImages"
      teleported
      :hide-on-click-modal="true"
      @close="previewImages = []"
    />
  </div>
</template>

<script setup lang="ts">
  import { useEventListener } from '@vueuse/core'
  import { ElMessage } from 'element-plus'
  import {
    clipboardMindImages,
    mindImageFileError,
    readMindImageSize,
    resizeMindImage,
    mindImageTitle
  } from '@/utils/bigo/mindmap-images'
  import {
    draftMindTopic,
    previewMindTopic,
    emptyMindTopicIds,
    mindNeighbor,
    type MindTopicDraft,
    type MindTopicCreate
  } from '@/utils/bigo/mindmap-interactions'
  import {
    layoutMindmap,
    mindTitleLines,
    studyBranch,
    translateMindmapBranch,
    safeMindImage,
    type MindImage,
    type StudyDoc,
    type StudyNode
  } from '@/utils/bigo/study-plan'
  const props = defineProps<{
    document: StudyDoc
    selectedId: string
    documentKey?: string
    uploadImage?: (file: File) => Promise<string>
  }>()
  const emit = defineEmits<{
    (event: 'select', id: string): void
    (event: 'patch', id: string, patch: Partial<StudyNode>): void
    (event: 'reparent', id: string, parentId: string): void
    (event: 'remove'): void
    (event: 'save'): void
    (event: 'undo'): void
    (event: 'redo'): void
    (event: 'edit'): void
    (event: 'reset-layout'): void
    (event: 'create-topic', payload: MindTopicCreate): void
    (event: 'clean-empty'): void
  }>()
  const host = ref<HTMLElement>()
  const imageInput = ref<HTMLInputElement>(),
    imageUploading = ref(false),
    imageUploadText = ref(''),
    imageReplacing = ref(false),
    previewImages = ref<string[]>([])
  let disposed = false
  const editInput = ref<HTMLTextAreaElement>()
  const pendingTopic = ref<MindTopicDraft>()
  const editingId = ref(''),
    editText = ref('')
  const activeId = computed(
    () =>
      pendingTopic.value?.id ||
      (props.document.nodes.some((n) => n.id === props.selectedId)
        ? props.selectedId
        : props.document.rootId)
  )
  const canvasDocument = computed(() => {
    const doc = previewMindTopic(props.document, pendingTopic.value, editText.value)
    return editingId.value && !pendingTopic.value
      ? {
          ...doc,
          nodes: doc.nodes.map((node) =>
            node.id === editingId.value ? { ...node, title: editText.value.trim() || '主题' } : node
          )
        }
      : doc
  })
  const layout = computed(() => layoutMindmap(canvasDocument.value))
  const zoom = ref(1),
    pan = reactive({ x: 0, y: 0 })
  const dragMode = ref('move')
  const contextMenu = ref<{ id: string; x: number; y: number }>()
  const emptyCount = computed(() => emptyMindTopicIds(props.document).size)
  const selectedImage = computed(
    () => props.document.nodes.find((node) => node.id === activeId.value)?.image
  )
  const dragging = ref<{
    id: string
    x: number
    y: number
    moved: boolean
    over: string
    branch: Set<string>
    pointerId: number
    offsetX: number
    offsetY: number
    dx: number
    dy: number
    scale: number
    reparenting: boolean
  }>()
  let panning:
    | { x: number; y: number; startX: number; startY: number; pointerId: number; moved: boolean }
    | undefined
  const renderedLayout = computed(() => {
    const drag = dragging.value
    return drag?.moved
      ? translateMindmapBranch(layout.value, drag.branch, drag.dx, drag.dy)
      : layout.value
  })
  const childCounts = computed(() => {
    const map = new Map<string, number>()
    for (const n of canvasDocument.value.nodes) map.set(n.parentId, (map.get(n.parentId) || 0) + 1)
    return map
  })
  const statusLabel = (status: string) =>
    ({ pending: '未开始', doing: '进行中', done: '已完成', paused: '暂停' })[status] || ''
  const fit = async () => {
    finishRename()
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
  const centerRoot = async () => {
    await nextTick()
    if (!host.value) return
    const root = layout.value.positions.find((p) => p.node.id === props.document.rootId)
    if (!root) return
    zoom.value = 1
    pan.x = host.value.clientWidth / 2 - root.x - root.width / 2
    pan.y = host.value.clientHeight / 2 - root.y - root.height / 2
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
  const setEditInput = (element: unknown, id: string) => {
    if (editingId.value === id || activeId.value === id)
      editInput.value = (element || undefined) as HTMLTextAreaElement | undefined
  }
  const cancelRename = () => {
    editingId.value = ''
    editText.value = ''
    pendingTopic.value = undefined
  }
  const startRename = async (id: string) => {
    cancelPointer()
    if (editingId.value !== id) {
      finishRename()
      const node = canvasDocument.value.nodes.find((n) => n.id === id)
      if (!node) return
      emit('select', id)
      editingId.value = id
      editText.value = node.title
    }
    await nextTick()
    if (editingId.value !== id) return
    editInput.value?.focus({ preventScroll: true })
    editInput.value?.select()
  }
  const finishRename = () => {
    const id = editingId.value
    if (!id) return false
    const title = editText.value.trim(),
      draft = pendingTopic.value,
      node = props.document.nodes.find((n) => n.id === id)
    cancelRename()
    if (draft?.id === id) {
      if (!title) return false
      emit('create-topic', { ...draft, title })
      return true
    }
    if (!title || !node || title === node.title) return false
    emit('patch', id, { title })
    return true
  }
  const renameKeyDown = (event: KeyboardEvent) => {
    if (event.isComposing || event.keyCode === 229) return
    if (
      event.repeat &&
      !event.ctrlKey &&
      !event.metaKey &&
      !event.altKey &&
      (event.key === 'Enter' || event.key === 'Tab')
    ) {
      event.preventDefault()
      event.stopPropagation()
      return
    }
    if (event.key === 'Escape') {
      event.preventDefault()
      event.stopPropagation()
      cancelRename()
    } else if (
      event.key === 'Enter' &&
      !event.shiftKey &&
      !event.ctrlKey &&
      !event.metaKey &&
      !event.altKey
    ) {
      event.preventDefault()
      event.stopPropagation()
      if (finishRename()) emit('save')
      void nextTick().then(() => focusCanvas())
    } else if (
      event.key === 'Tab' &&
      !event.shiftKey &&
      !event.ctrlKey &&
      !event.metaKey &&
      !event.altKey
    ) {
      event.preventDefault()
      event.stopPropagation()
      if (pendingTopic.value && !editText.value.trim()) return
      finishRename()
      void nextTick().then(() => beginTopic(false))
    } else if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 's') {
      event.preventDefault()
      event.stopPropagation()
      finishRename()
      emit('save')
    }
  }
  const finishOnBlur = (id: string) => {
    if (editingId.value === id) finishRename()
  }
  const toggleFold = (id: string) => {
    const node = props.document.nodes.find((n) => n.id === id)
    if (node) {
      emit('select', id)
      emit('patch', id, { collapsed: !node.collapsed })
    }
  }
  const beginTyping = (event: InputEvent | CompositionEvent, id = activeId.value) => {
    if (id !== activeId.value) return
    if (editingId.value) return
    if (event.type === 'beforeinput' && !(event as InputEvent).inputType?.startsWith('insert'))
      return
    editingId.value = activeId.value
    editText.value = ''
  }
  const editorKeyDown = (event: KeyboardEvent, id = activeId.value) => {
    if (id !== activeId.value) return
    if (editingId.value) renameKeyDown(event)
    else keyDown(event, true)
  }
  const focusCanvas = (event?: Event) => {
    if (editingId.value) return
    const touch =
      (event && 'pointerType' in event && event.pointerType === 'touch') ||
      (event?.type === 'click' && window.matchMedia?.('(pointer: coarse)')?.matches)
    const input = !touch && !dragging.value?.moved && !panning?.moved ? editInput.value : undefined
    ;(input || host.value)?.focus({ preventScroll: true })
  }
  const beginTopic = async (sibling: boolean) => {
    contextMenu.value = undefined
    if (pendingTopic.value && !editText.value.trim()) {
      editInput.value?.focus()
      return
    }
    if (editingId.value) {
      finishRename()
      await nextTick()
    }
    try {
      const draft = draftMindTopic(props.document, activeId.value, sibling)
      cancelPointer()
      pendingTopic.value = draft
      editingId.value = draft.id
      editText.value = ''
      await startRename(draft.id)
    } catch (error) {
      ElMessage.warning(error instanceof Error ? error.message : '请检查主题层级')
    }
  }
  const openDetails = async () => {
    finishRename()
    await nextTick()
    emit('edit')
  }
  const openContext = (event: MouseEvent, id: string) => {
    finishRename()
    emit('select', id)
    contextMenu.value = {
      id,
      x: Math.max(8, Math.min(event.clientX, window.innerWidth - 196)),
      y: Math.max(8, Math.min(event.clientY, window.innerHeight - 300))
    }
  }
  const menuCommand = async (command: string) => {
    const id = contextMenu.value?.id || activeId.value
    contextMenu.value = undefined
    if (command === 'image-add') return void chooseImages(false)
    if (command === 'image-replace') return void chooseImages(true)
    if (command === 'image-preview' && selectedImage.value)
      return void openImage(selectedImage.value.url)
    if (command === 'image-remove') {
      emit('patch', id, { image: undefined })
      emit('save')
      return
    }
    if (command === 'image-larger' || command === 'image-smaller') {
      if (selectedImage.value) {
        emit('patch', id, {
          image: resizeMindImage(selectedImage.value, command === 'image-larger' ? 1.25 : 0.8)
        })
        emit('save')
      }
      return
    }
    if (command === 'child') return void beginTopic(false)
    if (command === 'sibling') return void beginTopic(true)
    if (command === 'rename') return void startRename(id)
    if (command === 'notes') return void openDetails()
    if (command === 'remove') return void emit('remove')
    if (command === 'mode') {
      dragMode.value = dragMode.value === 'move' ? 'reparent' : 'move'
      return
    }
    finishRename()
    await nextTick()
    if (command === 'layout') emit('reset-layout')
    if (command === 'cleanup') emit('clean-empty')
  }
  const openImage = (url: string) => {
    previewImages.value = [url]
  }
  const chooseImages = (replace: boolean) => {
    if (!imageUploading.value) {
      imageReplacing.value = replace
      if (imageInput.value) imageInput.value.multiple = !replace
      imageInput.value?.click()
    }
  }
  const pasteImages = (event: ClipboardEvent) => {
    const files = clipboardMindImages(event.clipboardData)
    if (!files.length) return
    event.preventDefault()
    event.stopPropagation()
    void insertImages(files, false)
  }
  const pickImages = (event: Event) => {
    const input = event.target as HTMLInputElement,
      files = Array.from(input.files || [])
    input.value = ''
    if (files.length) void insertImages(files, imageReplacing.value)
  }
  const insertImages = async (files: File[], replace = false) => {
    if (imageUploading.value) return void ElMessage.warning('图片正在上传，请稍等')
    if (!props.uploadImage) return void ElMessage.warning('图片上传尚未就绪')
    if (files.length > 8) return void ElMessage.warning('一次最多添加8张图片')
    const invalid = files.map(mindImageFileError).find(Boolean)
    if (invalid) return void ElMessage.warning(invalid)
    const key = props.documentKey,
      root = props.document.rootId,
      target = activeId.value
    const sameScope = () => !disposed && props.documentKey === key && props.document.rootId === root
    const targetExists = () =>
      pendingTopic.value?.id === target || props.document.nodes.some((node) => node.id === target)
    imageUploading.value = true
    let changed = false
    try {
      for (let index = 0; index < files.length; index++) {
        imageUploadText.value = `上传 ${index + 1}/${files.length}`
        const size = await readMindImageSize(files[index])
        if (!sameScope() || !targetExists()) return
        const url = await props.uploadImage(files[index])
        if (!sameScope() || !targetExists()) return
        const image: MindImage = { url, ...size }
        if (!safeMindImage(image)) throw new Error('上传返回的图片地址或尺寸不正确')
        if (pendingTopic.value?.id === target) {
          const draft = pendingTopic.value,
            title = editText.value.trim() || mindImageTitle(files[index])
          cancelRename()
          emit('create-topic', { ...draft, title, image })
        } else {
          if (editingId.value === target) {
            finishRename()
            await nextTick()
          }
          const node = props.document.nodes.find((item) => item.id === target)
          if (!node) return
          if ((!node.image || replace) && index === 0) emit('patch', target, { image })
          else {
            const draft = draftMindTopic(props.document, target, node.kind !== 'topic')
            emit('create-topic', {
              ...draft,
              title: mindImageTitle(files[index]),
              image,
              select: activeId.value === target
            })
          }
        }
        changed = true
        await nextTick()
      }
    } catch (error) {
      if (sameScope())
        ElMessage.warning(error instanceof Error ? error.message : '图片添加失败，请重试')
    } finally {
      if (changed && sameScope()) emit('save')
      imageUploading.value = false
      imageUploadText.value = ''
    }
  }
  const startNode = (event: PointerEvent, id: string) => {
    if (event.button !== 0 || event.isPrimary === false) return
    if (editingId.value) finishRename()
    const node = props.document.nodes.find((n) => n.id === id)
    if (!node) return
    emit('select', id)
    if (id === props.document.rootId) {
      panning = {
        x: pan.x,
        y: pan.y,
        startX: event.clientX,
        startY: event.clientY,
        pointerId: event.pointerId,
        moved: false
      }
    } else {
      dragging.value = {
        id,
        x: event.clientX,
        y: event.clientY,
        moved: false,
        over: '',
        branch: studyBranch(props.document, id),
        pointerId: event.pointerId,
        offsetX: node.offsetX || 0,
        offsetY: node.offsetY || 0,
        dx: 0,
        dy: 0,
        scale: zoom.value,
        reparenting: dragMode.value === 'reparent' || event.altKey
      }
    }
  }
  const capturePointer = (event: PointerEvent) => {
    try {
      host.value?.setPointerCapture(event.pointerId)
    } catch {
      /* Window listeners also complete the gesture. */
    }
  }
  const startPan = (event: PointerEvent) => {
    if (
      event.button !== 0 ||
      event.isPrimary === false ||
      (event.target as HTMLElement).closest('.mind-node')
    )
      return
    if (editingId.value) finishRename()
    panning = {
      x: pan.x,
      y: pan.y,
      startX: event.clientX,
      startY: event.clientY,
      pointerId: event.pointerId,
      moved: false
    }
  }
  const movePointer = (event: PointerEvent) => {
    if (panning && event.pointerId === panning.pointerId) {
      if (!panning.moved) {
        if (Math.hypot(event.clientX - panning.startX, event.clientY - panning.startY) <= 6) return
        panning.moved = true
        capturePointer(event)
        focusCanvas(event)
      }
      event.preventDefault()
      pan.x = panning.x + event.clientX - panning.startX
      pan.y = panning.y + event.clientY - panning.startY
    }
    const drag = dragging.value
    if (!drag || event.pointerId !== drag.pointerId) return
    if (!drag.moved && Math.hypot(event.clientX - drag.x, event.clientY - drag.y) > 6) {
      drag.moved = true
      capturePointer(event)
      focusCanvas(event)
    }
    if (!drag.moved) return
    event.preventDefault()
    drag.dx = Math.max(
      -20000 - drag.offsetX,
      Math.min(20000 - drag.offsetX, Math.round((event.clientX - drag.x) / drag.scale))
    )
    drag.dy = Math.max(
      -20000 - drag.offsetY,
      Math.min(20000 - drag.offsetY, Math.round((event.clientY - drag.y) / drag.scale))
    )
    drag.reparenting = dragMode.value === 'reparent' || event.altKey
    drag.over = ''
    if (!drag.reparenting || !host.value) return
    const rect = host.value.getBoundingClientRect(),
      x = (event.clientX - rect.left - pan.x) / zoom.value,
      y = (event.clientY - rect.top - pan.y) / zoom.value
    const target = [...layout.value.positions]
      .reverse()
      .find(
        (p) =>
          !drag.branch.has(p.node.id) &&
          x >= p.x &&
          x <= p.x + p.width &&
          y >= p.y &&
          y <= p.y + p.height
      )
    drag.over = target?.node.id || ''
  }
  const endPointer = (event?: PointerEvent) => {
    if (event && event.pointerId !== (dragging.value?.pointerId ?? panning?.pointerId)) return
    if (event) movePointer(event)
    panning = undefined
    const drag = dragging.value
    dragging.value = undefined
    if (!drag?.moved) return
    if (drag.reparenting) {
      if (drag.over) {
        emit('reparent', drag.id, drag.over)
        emit('save')
      }
    } else if (drag.dx || drag.dy) {
      emit('patch', drag.id, { offsetX: drag.offsetX + drag.dx, offsetY: drag.offsetY + drag.dy })
      emit('save')
    }
  }
  const cancelPointer = (event?: Event) => {
    if (
      event &&
      'pointerId' in event &&
      event.pointerId !== (dragging.value?.pointerId ?? panning?.pointerId)
    )
      return
    const pointerId = dragging.value?.pointerId ?? panning?.pointerId
    panning = undefined
    dragging.value = undefined
    try {
      if (pointerId !== undefined && host.value?.hasPointerCapture(pointerId))
        host.value.releasePointerCapture(pointerId)
    } catch {
      /* Capture may already be released. */
    }
  }
  const wheel = (event: WheelEvent) => {
    if (dragging.value || panning) return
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
  const keyDown = (event: KeyboardEvent, fromProxy = false) => {
    if (event.isComposing || event.keyCode === 229) return
    const structural = !event.ctrlKey && !event.metaKey && !event.altKey
    if (event.repeat && structural && ['Tab', 'Enter', 'Delete', 'Backspace'].includes(event.key)) {
      event.preventDefault()
      return
    }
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
    if (
      (event.target as HTMLElement).matches('input,textarea,[contenteditable=true]') &&
      !fromProxy
    )
      return
    if (event.key === 'Tab' && structural && !event.shiftKey) {
      event.preventDefault()
      void beginTopic(false)
    } else if (event.key === 'Enter' && structural && !event.shiftKey) {
      event.preventDefault()
      void beginTopic(true)
    } else if (event.key === 'F2' || event.key === ' ') {
      event.preventDefault()
      void startRename(activeId.value)
    } else if (['ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown'].includes(event.key)) {
      event.preventDefault()
      const id = mindNeighbor(layout.value, activeId.value, event.key)
      emit('select', id)
      void nextTick().then(() => focusCanvas())
    } else if ((event.key === 'Delete' || event.key === 'Backspace') && structural) {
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
      cancelRename()
      editInput.value = undefined
      cancelPointer()
      contextMenu.value = undefined
      void centerRoot()
    }
  )
  watch(activeId, async () => {
    await nextTick()
    if (dragging.value || panning) return
    const p = layout.value.positions.find((p) => p.node.id === activeId.value)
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
  })
  onMounted(() => {
    void centerRoot().then(() => {
      if (window.matchMedia('(pointer: fine)').matches) focusCanvas()
      else host.value?.focus({ preventScroll: true })
    })
  })
  useEventListener(window, 'pointermove', movePointer, { passive: false })
  useEventListener(window, 'pointerup', endPointer)
  useEventListener(window, 'pointercancel', cancelPointer)
  useEventListener(window, 'blur', cancelPointer)
  useEventListener(window, 'pointerdown', (event) => {
    if (contextMenu.value && !(event.target as HTMLElement)?.closest?.('.mindmap-context-menu'))
      contextMenu.value = undefined
  })
  onBeforeUnmount(() => {
    disposed = true
    cancelPointer()
  })
</script>

<style scoped>
  .mindmap-shell {
    min-width: 0;
  }

  .mindmap-tools {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
    padding: 12px;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }

  .mindmap-tools :deep(.el-button) {
    margin-left: 0;
  }

  .mindmap-tools kbd {
    margin-left: 8px;
    font-family: inherit;
    font-size: 10px;
    font-weight: 400;
    color: var(--el-text-color-secondary);
  }

  .mindmap-spacer {
    flex: 1;
  }

  .mindmap-viewport {
    position: relative;
    height: min(70vh, 760px);
    min-height: 420px;
    overflow: hidden;
    touch-action: none;
    cursor: grab;
    background: var(--el-bg-color);
    outline: none;
  }

  .mindmap-viewport:active {
    cursor: grabbing;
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
    stroke: #b4c2d4;
    stroke-width: 1.6px;
  }

  .mind-node {
    position: absolute;
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    justify-content: center;
    padding: 8px 12px;
    color: var(--el-text-color-primary);
    cursor: grab;
    user-select: none;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 6px;
  }

  .mind-node.is-root {
    padding: 10px 16px;
    font-weight: 600;
    background: var(--el-color-primary-light-9);
    border-color: var(--el-color-primary-light-7);
    border-radius: 8px;
  }

  .mind-node.is-selected {
    outline: 2px solid var(--el-color-primary);
    outline-offset: 1px;
  }

  .mind-node.is-drop {
    background: var(--el-color-success-light-9);
    outline: 3px solid var(--el-color-success);
  }

  .mind-node.is-dragging {
    cursor: grabbing;
    box-shadow: var(--el-box-shadow-light);
  }

  .mind-node.is-done small {
    color: var(--el-color-success);
  }

  .mind-node-title {
    font-size: 14px;
    line-height: 18px;
    overflow-wrap: anywhere;
    white-space: pre-wrap;
  }

  .mind-node-caption {
    flex: 0 0 auto;
  }

  .mind-node-picture {
    display: block;
    flex: 0 0 auto;
    align-self: center;
    margin-top: 8px;
    cursor: zoom-in;
    user-select: none;
    object-fit: contain;
    border-radius: 4px;
  }

  .mindmap-file-input {
    display: none;
  }

  .mindmap-upload-state {
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }

  .mind-title-line {
    display: block;
    white-space: pre;
  }

  .mind-node small {
    margin-top: 3px;
    font-size: 10px;
    line-height: 12px;
    color: var(--el-text-color-secondary);
  }

  .mind-node-input {
    position: absolute;
    inset: 6px 8px;
    box-sizing: border-box;
    width: calc(100% - 16px);
    height: calc(100% - 12px);
    padding: 2px 3px;
    font: inherit;
    font-size: 14px;
    line-height: 18px;
    color: var(--el-text-color-primary);
    cursor: text;
    resize: none;
    user-select: text;
    background: transparent;
    border: 0;
    outline: none;
  }

  .mind-node-input.is-proxy {
    top: 12px;
    left: 12px;
    width: 1px;
    height: 1px;
    padding: 0;
    pointer-events: none;
    opacity: 0;
  }

  .mind-node.is-root .mind-node-input {
    font-weight: 600;
  }

  .mind-add {
    position: absolute;
    top: 50%;
    right: -11px;
    width: 22px;
    height: 22px;
    padding: 0;
    font-size: 15px;
    line-height: 18px;
    color: white;
    cursor: pointer;
    background: var(--el-color-primary);
    border: 2px solid var(--el-bg-color);
    border-radius: 50%;
    transform: translateY(-50%);
  }

  .mind-collapse {
    position: absolute;
    right: -10px;
    bottom: -12px;
    min-width: 20px;
    height: 20px;
    padding: 0 4px;
    font-size: 10px;
    color: var(--el-text-color-secondary);
    cursor: pointer;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color);
    border-radius: 10px;
  }

  .mindmap-zoom {
    position: absolute;
    right: 14px;
    bottom: 14px;
    display: flex;
    gap: 2px;
    align-items: center;
    padding: 4px;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;
    box-shadow: 0 2px 10px #00000006;
  }

  .mindmap-zoom button {
    padding: 5px 8px;
    font-size: 12px;
    color: var(--el-text-color-regular);
    cursor: pointer;
    background: transparent;
    border: 0;
    border-radius: 4px;
  }

  .mindmap-zoom button:hover {
    background: var(--el-fill-color-light);
  }

  .mindmap-help {
    padding: 9px 12px;
    font-size: 11px;
    line-height: 1.6;
    color: var(--el-text-color-secondary);
    border-top: 1px solid var(--el-border-color-lighter);
  }

  .mindmap-drag-hint {
    position: absolute;
    bottom: 60px;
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

  .mindmap-context-menu {
    position: fixed;
    z-index: 3100;
    display: grid;
    width: 184px;
    padding: 5px;
    color: var(--el-text-color-primary);
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;
    box-shadow: var(--el-box-shadow-light);
  }

  .mindmap-context-menu button {
    display: flex;
    justify-content: space-between;
    padding: 9px 10px;
    font-size: 13px;
    color: inherit;
    text-align: left;
    cursor: pointer;
    background: transparent;
    border: 0;
    border-radius: 4px;
  }

  .mindmap-context-menu button:hover {
    background: var(--el-fill-color-light);
  }

  .mindmap-context-menu button:disabled {
    cursor: default;
    opacity: 0.4;
  }

  .mindmap-context-menu button.is-danger {
    color: var(--el-color-danger);
  }

  .mindmap-context-menu kbd {
    font-family: inherit;
    font-size: 11px;
    color: var(--el-text-color-secondary);
  }
</style>
