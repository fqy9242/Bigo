<template>
  <div
    class="daily-note-workspace"
    :class="{
      'navigator-open': navigatorOpen,
      'navigator-resizing': navigatorDragging,
      'paper-resizing': paperDragging
    }"
  >
    <header class="workspace-bar">
      <div class="workspace-identity">
        <ElButton text circle aria-label="返回学习概览" @click="goHome">
          <ElIcon><ArrowLeft /></ElIcon>
        </ElButton>
        <ElButton
          class="navigator-toggle"
          text
          circle
          :aria-label="navigatorOpen ? '收起笔记列表' : '打开笔记列表'"
          @click="navigatorOpen = !navigatorOpen"
        >
          <ElIcon><Menu /></ElIcon>
        </ElButton>
        <div>
          <strong>每日笔记</strong>
          <span>记下今天真正学会的事</span>
        </div>
      </div>

      <div class="workspace-actions">
        <span v-if="!isCompact" class="layout-tip">拖动分隔线可调整布局</span>
        <button
          v-if="saveState === 'error'"
          type="button"
          class="save-status is-error"
          title="重试保存"
          @click="saveNote()"
        >
          <span class="status-dot" />
          {{ saveStatusText }}
        </button>
        <div v-else class="save-status" :class="`is-${saveState}`">
          <span class="status-dot" />
          {{ saveStatusText }}
        </div>
        <ElDropdown trigger="click" :disabled="exporting || saving" @command="handleExportCommand">
          <ElButton class="export-note-button" plain :loading="exporting">
            <ElIcon v-if="!exporting"><Download /></ElIcon>
            <span>导出</span>
          </ElButton>
          <template #dropdown>
            <ElDropdownMenu>
              <ElDropdownItem command="image">
                <ElIcon><Picture /></ElIcon>
                导出长图
              </ElDropdownItem>
              <ElDropdownItem command="pdf">
                <ElIcon><Message /></ElIcon>
                导出 PDF 并发到邮箱
              </ElDropdownItem>
            </ElDropdownMenu>
          </template>
        </ElDropdown>
        <ElButton class="new-note-button" type="primary" plain @click="startCreate">
          <ElIcon><Plus /></ElIcon>
          <span>新建</span>
        </ElButton>
      </div>
    </header>

    <div
      v-if="navigatorOpen && isCompact"
      class="navigator-backdrop"
      aria-hidden="true"
      @click="navigatorOpen = false"
    />

    <div ref="workspaceBodyRef" class="workspace-body" :style="workspaceBodyStyle">
      <aside class="notes-navigator" :aria-hidden="!navigatorOpen">
        <div class="navigator-header">
          <div>
            <strong>笔记</strong>
            <span>{{ notes.length }} 篇</span>
          </div>
          <ElButton text circle aria-label="收起笔记列表" @click="navigatorOpen = false">
            <ElIcon><Close /></ElIcon>
          </ElButton>
        </div>

        <div class="navigator-filter">
          <ElDatePicker
            v-model="filterDate"
            type="date"
            value-format="YYYY-MM-DD"
            placeholder="按日期查找"
            clearable
            :teleported="false"
            @change="loadNotes"
          />
          <ElButton text circle :loading="loading" aria-label="刷新笔记" @click="loadNotes">
            <ElIcon><Refresh /></ElIcon>
          </ElButton>
        </div>

        <div v-if="draftRecovered" class="recovered-hint">
          <ElIcon><DocumentChecked /></ElIcon>
          <span>已恢复上次未同步的本地草稿</span>
          <button type="button" aria-label="关闭提示" @click="draftRecovered = false">×</button>
        </div>

        <div v-loading="loading" class="navigator-scroll">
          <template v-for="group in noteGroups" :key="group.date">
            <div class="date-group-label">
              <span>{{ group.label }}</span>
              <small>{{ group.items.length }}</small>
            </div>
            <button
              v-for="note in group.items"
              :key="note.id"
              type="button"
              class="note-list-item"
              :class="{ active: editingId === note.id }"
              @click="switchNote(note)"
            >
              <strong>{{ note.title || '无标题笔记' }}</strong>
              <p>{{ noteSummary(note.content) }}</p>
              <time>{{ formatNoteTime(note.updatedAt) }}</time>
            </button>
          </template>

          <div v-if="!loading && notes.length === 0" class="notes-empty">
            <ElIcon><Notebook /></ElIcon>
            <strong>{{ filterDate ? '这一天还没有笔记' : '还没有笔记' }}</strong>
            <span>先记下一个刚弄懂的知识点吧</span>
            <ElButton size="small" type="primary" plain @click="startCreate">开始写</ElButton>
          </div>
        </div>
      </aside>

      <button
        v-if="navigatorOpen && !isCompact"
        type="button"
        class="navigator-resizer"
        role="separator"
        aria-label="调整笔记列表宽度"
        aria-orientation="vertical"
        :aria-valuemin="navigatorWidthMinimum"
        :aria-valuemax="navigatorWidthMaximum"
        :aria-valuenow="Math.round(navigatorWidth)"
        title="拖动调整笔记列表宽度，双击恢复默认"
        @pointerdown="startNavigatorResize"
        @keydown="handleNavigatorResizeKeydown"
        @dblclick="resetNavigatorWidth"
      >
        <span aria-hidden="true" />
      </button>

      <main ref="noteCanvasRef" class="note-canvas">
        <div class="note-paper-stage">
          <article class="note-paper">
            <div class="note-meta-row">
              <ElDatePicker
                v-model="draft.noteDate"
                class="note-date-picker"
                type="date"
                value-format="YYYY-MM-DD"
                format="YYYY 年 MM 月 DD 日"
                :clearable="false"
                :teleported="false"
                aria-label="笔记日期"
              />
              <div class="note-meta-actions">
                <span v-if="activeNote" class="last-edit-time">
                  {{ formatUpdatedLabel(activeNote.updatedAt) }}
                </span>
                <ElTooltip v-if="editingId" content="删除这篇笔记" placement="bottom">
                  <ElButton text circle type="danger" :disabled="saving" @click="deleteNote">
                    <ElIcon><Delete /></ElIcon>
                  </ElButton>
                </ElTooltip>
              </div>
            </div>

            <input
              v-model="draft.title"
              class="note-title-input"
              maxlength="128"
              placeholder="无标题笔记"
              aria-label="笔记标题"
            />

            <BigoMarkdownEditor
              v-model="draft.content"
              experience="immersive"
              :min-height="560"
              :upload-image="uploadImage"
              placeholder="从今天最想记住的一件事开始……"
            />
          </article>

          <button
            v-if="!isCompact"
            type="button"
            class="paper-resizer"
            role="separator"
            aria-label="调整笔记纸张宽度"
            aria-orientation="vertical"
            :aria-valuemin="Math.min(notePaperWidthMinimum, paperAvailableWidth)"
            :aria-valuemax="Math.min(notePaperWidthMaximum, paperAvailableWidth)"
            :aria-valuenow="Math.round(effectivePaperWidth)"
            title="拖动调整纸张宽度，双击恢复默认"
            @pointerdown="startPaperResize"
            @keydown="handlePaperResizeKeydown"
            @dblclick="resetPaperWidth"
          >
            <span aria-hidden="true" />
          </button>
        </div>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
  import { useMediaQuery } from '@vueuse/core'
  import {
    ArrowLeft,
    Close,
    Delete,
    DocumentChecked,
    Download,
    Message,
    Menu,
    Notebook,
    Picture,
    Plus,
    Refresh
  } from '@element-plus/icons-vue'
  import { onBeforeRouteLeave } from 'vue-router'
  import { useUserStore } from '@/store/modules/user'
  import {
    NOTE_PAPER_WIDTH_DEFAULT,
    NOTE_PAPER_WIDTH_MAXIMUM,
    NOTE_PAPER_WIDTH_MINIMUM,
    clampNotePaperWidth,
    notePaperWidthFromPointer,
    parseStoredLayoutDimension,
    type HorizontalContentBounds
  } from '@/utils/bigo/note-layout'
  import {
    fetchCreateDailyNote,
    fetchDailyNotes,
    fetchDeleteDailyNote,
    fetchExportDailyNoteImage,
    fetchExportDailyNotePdf,
    fetchUpdateDailyNote,
    fetchUploadImage
  } from '@/api/bigo'
  import BigoMarkdownEditor from '@/components/business/bigo-markdown-editor/index.vue'

  defineOptions({ name: 'UserDailyNotes' })

  type SaveState = 'idle' | 'dirty' | 'saving' | 'saved' | 'error'

  const route = useRoute()
  const router = useRouter()
  const userStore = useUserStore()
  const isCompact = useMediaQuery('(max-width: 900px)')
  const navigatorOpen = ref(!isCompact.value)
  const workspaceBodyRef = ref<HTMLElement>()
  const noteCanvasRef = ref<HTMLElement>()
  const navigatorWidth = ref(288)
  const navigatorDragging = ref(false)
  const navigatorWidthMinimum = 180
  const navigatorWidthMaximum = 560
  const navigatorWidthStorageKey = 'bigo.daily-note.navigator-width'
  const paperWidth = ref(NOTE_PAPER_WIDTH_DEFAULT)
  const paperAvailableWidth = ref(NOTE_PAPER_WIDTH_DEFAULT)
  const paperDragging = ref(false)
  const notePaperWidthMinimum = NOTE_PAPER_WIDTH_MINIMUM
  const notePaperWidthMaximum = NOTE_PAPER_WIDTH_MAXIMUM
  const paperWidthStorageKey = computed(
    () => `bigo.daily-note.paper-width.${userStore.info?.userId || 'current'}`
  )
  let paperResizeObserver: ResizeObserver | undefined
  let previousBodyCursor = ''
  let previousBodyUserSelect = ''
  const loading = ref(false)
  const saving = ref(false)
  const exporting = ref(false)
  const saveState = ref<SaveState>('idle')
  const notes = ref<Api.Bigo.DailyNote[]>([])
  const filterDate = ref('')
  const editingId = ref<number>()
  const draftRecovered = ref(false)
  const draft = reactive<Api.Bigo.SaveDailyNotePayload>({
    noteDate: today(),
    title: '',
    content: ''
  })
  const draftStorageKey = 'bigo.daily-note.pending-draft'
  const exportEmailStorageKey = computed(
    () => `bigo.daily-note.export-email.${userStore.info?.userId || 'current'}`
  )
  const autosaveDelay = 60_000
  let saveTimer: ReturnType<typeof setTimeout> | undefined
  let activeSavePromise: Promise<boolean> | undefined
  let suspendAutosave = false
  let saveQueued = false
  let lastSavedSnapshot = ''

  const activeNote = computed(() => notes.value.find((note) => note.id === editingId.value))
  const effectivePaperWidth = computed(() =>
    clampNotePaperWidth(paperWidth.value, paperAvailableWidth.value)
  )
  const workspaceBodyStyle = computed<Record<string, string>>(() => ({
    '--note-navigator-width': `min(${navigatorWidth.value}px, 46%)`,
    '--note-paper-width': `${effectivePaperWidth.value}px`
  }))
  const saveStatusText = computed(() => {
    const labels: Record<SaveState, string> = {
      idle: '本地草稿',
      dirty: '等待保存',
      saving: '保存中',
      saved: '已保存',
      error: '保存失败，点击重试'
    }
    return labels[saveState.value]
  })
  const noteGroups = computed(() => {
    const groups = new Map<string, Api.Bigo.DailyNote[]>()
    notes.value.forEach((note) => {
      const items = groups.get(note.noteDate) || []
      items.push(note)
      groups.set(note.noteDate, items)
    })
    return Array.from(groups.entries()).map(([date, items]) => ({
      date,
      label: dateLabel(date),
      items
    }))
  })

  function draftSnapshot(): string {
    return JSON.stringify({ noteDate: draft.noteDate, title: draft.title, content: draft.content })
  }

  function persistLocalDraft(): void {
    if (!draft.title.trim() && !draft.content.trim()) {
      localStorage.removeItem(draftStorageKey)
      return
    }
    localStorage.setItem(
      draftStorageKey,
      JSON.stringify({ editingId: editingId.value, ...draft, savedAt: Date.now() })
    )
  }

  function restoreLocalDraft(): boolean {
    try {
      const stored = JSON.parse(localStorage.getItem(draftStorageKey) || 'null') as
        (Api.Bigo.SaveDailyNotePayload & { editingId?: number }) | null
      if (!stored || (!String(stored.title || '').trim() && !String(stored.content || '').trim())) {
        return false
      }
      suspendAutosave = true
      editingId.value = Number(stored.editingId) || undefined
      draft.noteDate = stored.noteDate || today()
      draft.title = String(stored.title || '')
      draft.content = String(stored.content || '')
      saveState.value = 'dirty'
      draftRecovered.value = true
      nextTick(() => {
        suspendAutosave = false
      })
      return true
    } catch {
      localStorage.removeItem(draftStorageKey)
      return false
    }
  }

  async function loadNotes(): Promise<void> {
    loading.value = true
    try {
      const result = await fetchDailyNotes(filterDate.value || undefined)
      notes.value = [...result].sort(compareNotes)
    } finally {
      loading.value = false
    }
  }

  async function startCreate(): Promise<void> {
    if (!(await flushPendingSave())) {
      ElMessage.warning('当前笔记尚未保存，请重试后再新建')
      return
    }
    clearSaveTimer()
    suspendAutosave = true
    editingId.value = undefined
    draft.noteDate = filterDate.value || today()
    draft.title = ''
    draft.content = ''
    lastSavedSnapshot = ''
    saveState.value = 'idle'
    draftRecovered.value = false
    localStorage.removeItem(draftStorageKey)
    nextTick(() => {
      suspendAutosave = false
      if (isCompact.value) navigatorOpen.value = false
    })
  }

  function selectNote(note: Api.Bigo.DailyNote): void {
    clearSaveTimer()
    suspendAutosave = true
    editingId.value = note.id
    draft.noteDate = note.noteDate
    draft.title = note.title
    draft.content = note.content
    lastSavedSnapshot = draftSnapshot()
    saveState.value = 'saved'
    draftRecovered.value = false
    localStorage.removeItem(draftStorageKey)
    nextTick(() => {
      suspendAutosave = false
      if (isCompact.value) navigatorOpen.value = false
    })
  }

  async function switchNote(note: Api.Bigo.DailyNote): Promise<void> {
    if (note.id === editingId.value) {
      if (isCompact.value) navigatorOpen.value = false
      return
    }
    if (!(await flushPendingSave())) {
      ElMessage.warning('当前笔记尚未保存，请重试后再切换')
      return
    }
    selectNote(note)
  }

  async function saveNote(): Promise<boolean> {
    clearSaveTimer()
    if (!draft.content.trim()) {
      persistLocalDraft()
      saveState.value = draft.title.trim() ? 'dirty' : 'idle'
      return false
    }
    if (saving.value) {
      saveQueued = true
      return activeSavePromise || false
    }
    if (!draft.title.trim()) draft.title = inferredTitle(draft.content, draft.noteDate)
    const snapshot = draftSnapshot()
    if (editingId.value && snapshot === lastSavedSnapshot) {
      saveState.value = 'saved'
      return true
    }
    saving.value = true
    saveState.value = 'saving'
    const operation = (async () => {
      const savedSnapshot = snapshot
      try {
        const payload = { ...draft }
        const saved = editingId.value
          ? await fetchUpdateDailyNote(editingId.value, payload)
          : await fetchCreateDailyNote(payload)
        editingId.value = saved.id
        const index = notes.value.findIndex((note) => note.id === saved.id)
        if (index >= 0) notes.value.splice(index, 1, saved)
        else notes.value.push(saved)
        notes.value.sort(compareNotes)
        lastSavedSnapshot = savedSnapshot
        if (draftSnapshot() === savedSnapshot) {
          saveState.value = 'saved'
          localStorage.removeItem(draftStorageKey)
        } else {
          saveState.value = 'dirty'
          persistLocalDraft()
        }
        return true
      } catch {
        saveState.value = 'error'
        persistLocalDraft()
        return false
      }
    })()
    activeSavePromise = operation
    try {
      return await operation
    } finally {
      if (activeSavePromise === operation) activeSavePromise = undefined
      saving.value = false
      if (saveQueued) {
        saveQueued = false
        queueMicrotask(() => void saveNote())
      }
    }
  }

  async function flushPendingSave(): Promise<boolean> {
    clearSaveTimer()
    if (activeSavePromise) await activeSavePromise
    if (draft.content.trim() && draftSnapshot() !== lastSavedSnapshot) {
      const saved = await saveNote()
      if (!saved) return false
      if (activeSavePromise) await activeSavePromise
    }
    return saveState.value !== 'error'
  }

  async function deleteNote(): Promise<void> {
    if (!editingId.value) return
    if (!(await flushPendingSave())) {
      ElMessage.warning('当前笔记尚未保存，请重试后再删除')
      return
    }
    await ElMessageBox.confirm('删除这篇笔记？删除后无法恢复。', '删除笔记', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消'
    })
    await fetchDeleteDailyNote(editingId.value)
    localStorage.removeItem(draftStorageKey)
    await loadNotes()
    const next = notes.value[0]
    if (next) selectNote(next)
    else await startCreate()
  }

  async function uploadImage(file: File): Promise<string> {
    const result = await fetchUploadImage(file)
    return result.url
  }

  async function handleExportCommand(command: 'image' | 'pdf'): Promise<void> {
    if (exporting.value) return
    if (!(await flushPendingSave()) || !editingId.value) {
      ElMessage.warning('请先写入笔记内容并保存')
      return
    }

    if (command === 'pdf') {
      await exportNotePdf()
      return
    }
    await exportNoteImage()
  }

  async function exportNotePdf(): Promise<void> {
    let recipient = ''
    try {
      const result = await ElMessageBox.prompt(
        'PDF 下载后也会自动作为附件发送到这个邮箱。',
        '导出每日笔记',
        {
          confirmButtonText: '导出并发送',
          cancelButtonText: '取消',
          inputValue: localStorage.getItem(exportEmailStorageKey.value) || '',
          inputPlaceholder: '请输入接收邮箱',
          inputPattern: /^[^\s@]+@[^\s@]+\.[^\s@]+$/,
          inputErrorMessage: '请输入有效的邮箱地址'
        }
      )
      recipient = String(result.value || '').trim()
    } catch (error) {
      if (error === 'cancel' || error === 'close') return
      throw error
    }

    exporting.value = true
    try {
      localStorage.setItem(exportEmailStorageKey.value, recipient)
      const result = await fetchExportDailyNotePdf(editingId.value!, recipient)
      downloadBlob(result.blob, result.filename || fallbackExportFilename('pdf'))
      ElMessage.success(`PDF 已导出并发送至 ${recipient}`)
    } catch (error: any) {
      ElMessage.error(error?.message || '导出并发送 PDF 失败')
    } finally {
      exporting.value = false
    }
  }

  async function exportNoteImage(): Promise<void> {
    exporting.value = true
    try {
      const result = await fetchExportDailyNoteImage(editingId.value!)
      downloadBlob(result.blob, result.filename || fallbackExportFilename('png'))
      ElMessage.success('笔记长图已导出')
    } catch (error: any) {
      ElMessage.error(error?.message || '导出图片失败')
    } finally {
      exporting.value = false
    }
  }

  function fallbackExportFilename(extension: 'pdf' | 'png'): string {
    return `daily-note-${draft.noteDate}-${Date.now()}.${extension}`
  }

  function downloadBlob(blob: Blob, filename: string): void {
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = filename
    link.click()
    URL.revokeObjectURL(url)
  }

  async function goHome(): Promise<void> {
    if (!(await flushPendingSave())) {
      ElMessage.warning('当前笔记尚未保存，请重试后再离开')
      return
    }
    await router.push({ name: 'UserHome' })
  }

  function clearSaveTimer(): void {
    if (saveTimer) clearTimeout(saveTimer)
    saveTimer = undefined
  }

  function compareNotes(left: Api.Bigo.DailyNote, right: Api.Bigo.DailyNote): number {
    return (
      right.noteDate.localeCompare(left.noteDate) ||
      right.updatedAt.localeCompare(left.updatedAt) ||
      right.id - left.id
    )
  }

  function noteSummary(content: string): string {
    return (
      String(content || '')
        .replace(/!\[[^\]]*\]\([^)]+\)/g, '[图片]')
        .replace(/```[\s\S]*?```/g, '[代码]')
        .replace(/[#>*_`|~-]/g, ' ')
        .replace(/\s+/g, ' ')
        .trim()
        .slice(0, 72) || '空白笔记'
    )
  }

  function inferredTitle(content: string, date: string): string {
    const firstLine = content
      .split(/\r?\n/)
      .map((line) =>
        line
          .replace(/^\s*#{1,6}\s*/, '')
          .replace(/[*_`]/g, '')
          .trim()
      )
      .find(Boolean)
    return (firstLine || `${date} 学习笔记`).slice(0, 128)
  }

  function parseLocalDateTime(value: string): Date {
    return new Date(String(value || '').replace(' ', 'T'))
  }

  function formatNoteTime(value: string): string {
    const date = parseLocalDateTime(value)
    if (Number.isNaN(date.getTime())) return ''
    return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  }

  function formatUpdatedLabel(value: string): string {
    const time = formatNoteTime(value)
    return time ? `${time} 已保存` : '已保存'
  }

  function dateLabel(value: string): string {
    if (value === today()) return '今天'
    const yesterday = new Date()
    yesterday.setDate(yesterday.getDate() - 1)
    if (value === formatDate(yesterday)) return '昨天'
    return value
  }

  function formatDate(value: Date): string {
    const month = String(value.getMonth() + 1).padStart(2, '0')
    const day = String(value.getDate()).padStart(2, '0')
    return `${value.getFullYear()}-${month}-${day}`
  }

  function today(): string {
    return formatDate(new Date())
  }

  function clampNavigatorWidth(value: number): number {
    const availableWidth =
      workspaceBodyRef.value?.getBoundingClientRect().width || window.innerWidth
    const responsiveMaximum = Math.max(
      navigatorWidthMinimum,
      Math.min(navigatorWidthMaximum, availableWidth * 0.46)
    )
    return Math.min(responsiveMaximum, Math.max(navigatorWidthMinimum, value))
  }

  function updateNavigatorWidth(clientX: number): void {
    const bounds = workspaceBodyRef.value?.getBoundingClientRect()
    if (!bounds) return
    navigatorWidth.value = clampNavigatorWidth(clientX - bounds.left)
  }

  function startNavigatorResize(event: PointerEvent): void {
    if (event.button !== 0) return
    event.preventDefault()
    navigatorDragging.value = true
    updateNavigatorWidth(event.clientX)
    previousBodyCursor = document.body.style.cursor
    previousBodyUserSelect = document.body.style.userSelect
    document.body.style.cursor = 'col-resize'
    document.body.style.userSelect = 'none'
    window.addEventListener('pointermove', handleNavigatorResizeMove)
    window.addEventListener('pointerup', stopNavigatorResize, { once: true })
    window.addEventListener('pointercancel', stopNavigatorResize, { once: true })
  }

  function handleNavigatorResizeMove(event: PointerEvent): void {
    if (navigatorDragging.value) updateNavigatorWidth(event.clientX)
  }

  function stopNavigatorResize(): void {
    if (!navigatorDragging.value) return
    navigatorDragging.value = false
    document.body.style.cursor = previousBodyCursor
    document.body.style.userSelect = previousBodyUserSelect
    window.removeEventListener('pointermove', handleNavigatorResizeMove)
    window.removeEventListener('pointerup', stopNavigatorResize)
    window.removeEventListener('pointercancel', stopNavigatorResize)
    persistNavigatorWidth()
  }

  function handleNavigatorResizeKeydown(event: KeyboardEvent): void {
    const step = event.shiftKey ? 32 : 8
    if (event.key === 'ArrowLeft') {
      navigatorWidth.value = clampNavigatorWidth(navigatorWidth.value - step)
    } else if (event.key === 'ArrowRight') {
      navigatorWidth.value = clampNavigatorWidth(navigatorWidth.value + step)
    } else if (event.key === 'Home') {
      navigatorWidth.value = navigatorWidthMinimum
    } else if (event.key === 'End') {
      navigatorWidth.value = clampNavigatorWidth(navigatorWidthMaximum)
    } else {
      return
    }
    event.preventDefault()
    persistNavigatorWidth()
  }

  function resetNavigatorWidth(): void {
    navigatorWidth.value = clampNavigatorWidth(288)
    persistNavigatorWidth()
  }

  function persistNavigatorWidth(): void {
    try {
      localStorage.setItem(navigatorWidthStorageKey, String(Math.round(navigatorWidth.value)))
    } catch {
      // Keep the in-memory width when browser storage is unavailable.
    }
  }

  function restoreNavigatorWidth(): void {
    try {
      const stored = parseStoredLayoutDimension(
        localStorage.getItem(navigatorWidthStorageKey),
        navigatorWidth.value
      )
      navigatorWidth.value = clampNavigatorWidth(stored)
    } catch {
      // The default width remains usable without browser storage.
    }
  }

  function canvasContentBounds(): HorizontalContentBounds | undefined {
    const canvas = noteCanvasRef.value
    if (!canvas) return undefined
    const bounds = canvas.getBoundingClientRect()
    const styles = window.getComputedStyle(canvas)
    const paddingLeft = Number.parseFloat(styles.paddingLeft) || 0
    const paddingRight = Number.parseFloat(styles.paddingRight) || 0
    return {
      left: bounds.left + paddingLeft,
      width: Math.max(0, bounds.width - paddingLeft - paddingRight)
    }
  }

  function updatePaperAvailableWidth(): void {
    const bounds = canvasContentBounds()
    if (bounds) paperAvailableWidth.value = bounds.width
  }

  function updatePaperWidth(clientX: number): void {
    const bounds = canvasContentBounds()
    if (!bounds) return
    paperAvailableWidth.value = bounds.width
    paperWidth.value = notePaperWidthFromPointer(clientX, bounds)
  }

  function startPaperResize(event: PointerEvent): void {
    if (event.button !== 0) return
    event.preventDefault()
    paperDragging.value = true
    updatePaperWidth(event.clientX)
    previousBodyCursor = document.body.style.cursor
    previousBodyUserSelect = document.body.style.userSelect
    document.body.style.cursor = 'col-resize'
    document.body.style.userSelect = 'none'
    window.addEventListener('pointermove', handlePaperResizeMove)
    window.addEventListener('pointerup', stopPaperResize, { once: true })
    window.addEventListener('pointercancel', stopPaperResize, { once: true })
  }

  function handlePaperResizeMove(event: PointerEvent): void {
    if (paperDragging.value) updatePaperWidth(event.clientX)
  }

  function stopPaperResize(): void {
    if (!paperDragging.value) return
    paperDragging.value = false
    document.body.style.cursor = previousBodyCursor
    document.body.style.userSelect = previousBodyUserSelect
    window.removeEventListener('pointermove', handlePaperResizeMove)
    window.removeEventListener('pointerup', stopPaperResize)
    window.removeEventListener('pointercancel', stopPaperResize)
    persistPaperWidth()
  }

  function handlePaperResizeKeydown(event: KeyboardEvent): void {
    const step = event.shiftKey ? 64 : 16
    if (event.key === 'ArrowLeft') {
      paperWidth.value = clampNotePaperWidth(
        effectivePaperWidth.value - step,
        paperAvailableWidth.value
      )
    } else if (event.key === 'ArrowRight') {
      paperWidth.value = clampNotePaperWidth(
        effectivePaperWidth.value + step,
        paperAvailableWidth.value
      )
    } else if (event.key === 'Home') {
      paperWidth.value = clampNotePaperWidth(notePaperWidthMinimum, paperAvailableWidth.value)
    } else if (event.key === 'End') {
      paperWidth.value = clampNotePaperWidth(notePaperWidthMaximum, paperAvailableWidth.value)
    } else {
      return
    }
    event.preventDefault()
    persistPaperWidth()
  }

  function resetPaperWidth(): void {
    paperWidth.value = NOTE_PAPER_WIDTH_DEFAULT
    persistPaperWidth()
  }

  function persistPaperWidth(): void {
    try {
      localStorage.setItem(paperWidthStorageKey.value, String(Math.round(paperWidth.value)))
    } catch {
      // Keep the current width when browser storage is unavailable.
    }
  }

  function restorePaperWidth(): void {
    try {
      const stored = parseStoredLayoutDimension(
        localStorage.getItem(paperWidthStorageKey.value),
        paperWidth.value
      )
      paperWidth.value = Math.min(notePaperWidthMaximum, Math.max(notePaperWidthMinimum, stored))
    } catch {
      // The default paper width remains usable without browser storage.
    }
  }

  watch(
    () => [draft.noteDate, draft.title, draft.content],
    () => {
      if (suspendAutosave) return
      persistLocalDraft()
      saveState.value = draft.content.trim() || draft.title.trim() ? 'dirty' : 'idle'
      clearSaveTimer()
      if (draft.content.trim()) saveTimer = setTimeout(() => void saveNote(), autosaveDelay)
    }
  )

  watch(isCompact, (compact) => {
    if (compact) {
      stopNavigatorResize()
      stopPaperResize()
    }
    navigatorOpen.value = !compact
  })

  onMounted(async () => {
    restoreNavigatorWidth()
    restorePaperWidth()
    await nextTick()
    updatePaperAvailableWidth()
    if (noteCanvasRef.value) {
      paperResizeObserver = new ResizeObserver(updatePaperAvailableWidth)
      paperResizeObserver.observe(noteCanvasRef.value)
    }
    const recovered = restoreLocalDraft()
    await loadNotes()
    if (recovered) return
    if (String(route.query.new || '') === '1') {
      await startCreate()
      return
    }
    const initial = notes.value.find((note) => note.noteDate === today()) || notes.value[0]
    if (initial) selectNote(initial)
    else await startCreate()
  })

  onActivated(() => void loadNotes())
  onDeactivated(() => void flushPendingSave())
  onBeforeUnmount(() => {
    stopNavigatorResize()
    stopPaperResize()
    paperResizeObserver?.disconnect()
    clearSaveTimer()
    if (saveState.value !== 'saved') persistLocalDraft()
  })
  onBeforeRouteLeave(async () => {
    return flushPendingSave()
  })
</script>

<style lang="scss" scoped>
  .daily-note-workspace {
    --note-border: var(--el-border-color-lighter);
    display: grid;
    grid-template-rows: 56px minmax(0, 1fr);
    width: 100%;
    min-height: calc(100dvh - 112px);
    overflow: hidden;
    background: var(--el-bg-color);
  }

  .workspace-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 0 18px;
    border-bottom: 1px solid var(--note-border);
  }

  .workspace-identity,
  .workspace-actions,
  .note-meta-row,
  .note-meta-actions,
  .navigator-header,
  .navigator-filter,
  .save-status {
    display: flex;
    align-items: center;
  }

  .workspace-identity {
    min-width: 0;
    gap: 6px;

    strong,
    span {
      display: block;
    }

    strong {
      color: var(--el-text-color-primary);
      font-size: 15px;
      font-weight: 650;
    }

    span {
      margin-top: 2px;
      color: var(--el-text-color-secondary);
      font-size: 11px;
    }
  }

  .workspace-actions {
    gap: 12px;
  }

  .layout-tip {
    margin-right: 4px;
    color: var(--el-text-color-secondary);
    font-size: 11px;
    white-space: nowrap;
  }

  .save-status {
    gap: 6px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    white-space: nowrap;

    &.is-saving {
      color: var(--el-color-primary);
    }

    &.is-error {
      color: var(--el-color-danger);
      cursor: pointer;
    }
  }

  .status-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: currentcolor;
  }

  .workspace-body {
    display: grid;
    grid-template-columns: 0 0 minmax(0, 1fr);
    min-height: 0;
    transition: grid-template-columns 0.2s ease;
  }

  .navigator-open .workspace-body {
    grid-template-columns: var(--note-navigator-width) 12px minmax(0, 1fr);
  }

  .navigator-resizing .workspace-body {
    transition: none;
  }

  .notes-navigator {
    grid-column: 1;
    min-width: 0;
    overflow: hidden;
    background: var(--el-bg-color);
    border-right: 0 solid var(--note-border);
    opacity: 0;
    transition:
      opacity 0.18s ease,
      border-width 0.2s ease;
  }

  .navigator-open .notes-navigator {
    opacity: 1;
  }

  .navigator-resizer {
    position: relative;
    z-index: 2;
    grid-column: 2;
    width: 12px;
    min-width: 12px;
    padding: 0;
    cursor: col-resize;
    touch-action: none;
    background: var(--el-bg-color);
    border: 0;
    outline: none;

    &::before {
      position: absolute;
      top: 0;
      bottom: 0;
      left: 50%;
      width: 1px;
      content: '';
      background: var(--note-border);
      transform: translateX(-50%);
      transition:
        width 0.15s ease,
        background-color 0.15s ease;
    }

    span {
      position: absolute;
      top: 50%;
      left: 50%;
      width: 3px;
      height: 36px;
      background: var(--el-border-color);
      border-radius: 999px;
      opacity: 0.38;
      transform: translate(-50%, -50%);
      transition: opacity 0.15s ease;
    }

    &:hover::before,
    &:focus-visible::before,
    .navigator-resizing &::before {
      width: 3px;
      background: var(--el-color-primary-light-5);
    }

    &:hover span,
    &:focus-visible span,
    .navigator-resizing & span {
      opacity: 1;
    }

    &:focus-visible {
      box-shadow: inset 0 0 0 2px var(--el-color-primary-light-7);
    }
  }

  .navigator-header {
    justify-content: space-between;
    height: 56px;
    padding: 0 12px 0 18px;
    border-bottom: 1px solid var(--note-border);

    strong,
    span {
      display: inline-block;
    }

    strong {
      color: var(--el-text-color-primary);
      font-size: 14px;
    }

    span {
      margin-left: 7px;
      color: var(--el-text-color-secondary);
      font-size: 12px;
    }
  }

  .navigator-filter {
    gap: 4px;
    padding: 10px 12px;
    border-bottom: 1px solid var(--note-border);

    :deep(.el-date-editor) {
      flex: 1;
      width: auto;
    }
  }

  .recovered-hint {
    display: flex;
    gap: 6px;
    align-items: center;
    padding: 8px 14px;
    color: var(--el-color-primary);
    font-size: 12px;
    background: var(--el-color-primary-light-9);

    span {
      flex: 1;
    }

    button {
      color: inherit;
      background: transparent;
      border: 0;
      cursor: pointer;
    }
  }

  .navigator-scroll {
    height: calc(100% - 113px);
    overflow: auto;
    padding: 8px;
  }

  .date-group-label {
    display: flex;
    justify-content: space-between;
    padding: 10px 8px 5px;
    color: var(--el-text-color-secondary);
    font-size: 11px;
    font-weight: 600;

    small {
      font-weight: 400;
    }
  }

  .note-list-item {
    display: block;
    width: 100%;
    padding: 10px;
    text-align: left;
    background: transparent;
    border: 1px solid transparent;
    border-radius: 6px;
    cursor: pointer;
    transition:
      background-color 0.16s ease,
      border-color 0.16s ease;

    &:hover,
    &.active {
      background: var(--el-fill-color-light);
      border-color: var(--el-border-color);
    }

    strong,
    p,
    time {
      display: block;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    strong {
      color: var(--el-text-color-primary);
      font-size: 13px;
    }

    p {
      margin: 5px 0;
      color: var(--el-text-color-secondary);
      font-size: 12px;
    }

    time {
      color: var(--el-text-color-placeholder);
      font-size: 11px;
    }
  }

  .notes-empty {
    display: grid;
    gap: 8px;
    justify-items: center;
    padding: 48px 14px;
    color: var(--el-text-color-secondary);
    text-align: center;

    .el-icon {
      font-size: 28px;
      color: var(--el-text-color-placeholder);
    }

    strong {
      color: var(--el-text-color-regular);
      font-size: 13px;
    }

    span {
      font-size: 12px;
    }
  }

  .note-canvas {
    grid-column: 3;
    min-width: 0;
    overflow: auto;
    padding: clamp(18px, 3vw, 42px);
    background: var(--el-fill-color-lighter);
  }

  .note-paper-stage {
    position: relative;
    width: min(var(--note-paper-width), 100%);
    min-height: 100%;
    margin: 0 auto;
  }

  .note-paper {
    width: 100%;
    min-height: 100%;
    padding: clamp(22px, 4vw, 54px) clamp(18px, 6vw, 76px);
    background: var(--el-bg-color);
    border: 1px solid var(--note-border);
    border-radius: 8px;
  }

  .paper-resizer {
    position: absolute;
    z-index: 3;
    top: 0;
    right: -6px;
    bottom: 0;
    width: 12px;
    padding: 0;
    cursor: col-resize;
    touch-action: none;
    background: transparent;
    border: 0;
    outline: none;

    &::before {
      position: absolute;
      top: 12px;
      right: 5px;
      bottom: 12px;
      width: 1px;
      content: '';
      background: var(--note-border);
      transition:
        width 0.15s ease,
        background-color 0.15s ease;
    }

    span {
      position: absolute;
      top: 50%;
      left: 50%;
      width: 3px;
      height: 42px;
      background: var(--el-border-color);
      border-radius: 999px;
      opacity: 0.35;
      transform: translate(-50%, -50%);
      transition: opacity 0.15s ease;
    }

    &:hover::before,
    &:focus-visible::before,
    .paper-resizing &::before {
      width: 3px;
      background: var(--el-color-primary-light-5);
    }

    &:hover span,
    &:focus-visible span,
    .paper-resizing & span {
      opacity: 1;
    }

    &:focus-visible {
      box-shadow: inset 0 0 0 2px var(--el-color-primary-light-7);
    }
  }

  .note-meta-row {
    justify-content: space-between;
    gap: 12px;

    :deep(.note-date-picker) {
      width: 150px;
    }
  }

  .last-edit-time {
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }

  .note-title-input {
    display: block;
    width: 100%;
    margin: 18px 0 20px;
    padding: 0;
    color: var(--el-text-color-primary);
    font-size: clamp(25px, 3vw, 36px);
    font-weight: 700;
    line-height: 1.25;
    background: transparent;
    border: 0;
    outline: 0;

    &::placeholder {
      color: var(--el-text-color-placeholder);
    }
  }

  .navigator-backdrop {
    position: fixed;
    z-index: 1990;
    inset: 0;
    background: rgb(15 23 42 / 26%);
  }

  @media (max-width: 900px) {
    .daily-note-workspace {
      min-height: calc(100dvh - 70px);
    }

    .workspace-bar {
      padding: 0 10px;
    }

    .workspace-identity > div span {
      display: none;
    }

    .notes-navigator {
      position: fixed;
      z-index: 2000;
      top: 0;
      bottom: 0;
      left: 0;
      width: min(86vw, 320px);
      border-right: 1px solid var(--note-border);
      box-shadow: 12px 0 30px rgb(15 23 42 / 12%);
      transform: translateX(-102%);
      transition: transform 0.2s ease;
    }

    .navigator-open .notes-navigator {
      border-right-width: 1px;
      transform: translateX(0);
    }

    .workspace-body,
    .navigator-open .workspace-body {
      grid-template-columns: minmax(0, 1fr);
    }

    .navigator-resizer {
      display: none;
    }

    .note-canvas {
      grid-column: 1;
    }

    .navigator-open .notes-navigator {
      opacity: 1;
    }

    .note-canvas {
      padding: 10px;
    }

    .note-paper {
      min-height: calc(100% - 20px);
      padding: 22px 14px;
    }

    .note-paper-stage {
      width: 100%;
    }

    .paper-resizer {
      display: none;
    }

    .workspace-actions {
      gap: 5px;
    }

    .export-note-button span,
    .new-note-button span {
      display: none;
    }

    .save-status {
      display: none;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .workspace-body,
    .notes-navigator,
    .note-list-item,
    .paper-resizer {
      transition: none;
    }
  }
</style>
