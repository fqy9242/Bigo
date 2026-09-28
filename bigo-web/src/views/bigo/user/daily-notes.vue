<template>
  <div class="daily-note-page">
    <section class="page-heading">
      <div>
        <span class="eyebrow">NOTES</span>
        <h1>每日笔记</h1>
        <p>用 Markdown 记录当日复习要点、公式和错题总结。</p>
      </div>
      <div class="heading-actions">
        <ElDatePicker
          v-model="filterDate"
          type="date"
          value-format="YYYY-MM-DD"
          placeholder="全部日期"
          clearable
          @change="loadNotes"
        />
        <ElButton :loading="loading" @click="loadNotes">
          <ElIcon><Refresh /></ElIcon>
          刷新
        </ElButton>
        <ElButton type="primary" @click="startCreate">
          <ElIcon><Plus /></ElIcon>
          写笔记
        </ElButton>
      </div>
    </section>

    <section class="note-layout">
      <aside class="note-list-panel">
        <div class="list-header">
          <strong>{{ filterDate || '最近笔记' }}</strong>
          <span>{{ notes.length }} 篇</span>
        </div>
        <div v-loading="loading" class="note-list">
          <button
            v-for="note in notes"
            :key="note.id"
            type="button"
            :class="{ active: editingId === note.id }"
            @click="selectNote(note)"
          >
            <strong>{{ note.title }}</strong>
            <span>{{ note.noteDate }}</span>
            <small>{{ note.updatedAt }}</small>
          </button>
          <ElEmpty
            v-if="!loading && notes.length === 0"
            :image-size="72"
            description="暂无笔记"
          />
        </div>
      </aside>

      <article class="editor-panel">
        <div class="editor-header">
          <ElDatePicker
            v-model="draft.noteDate"
            type="date"
            value-format="YYYY-MM-DD"
            :clearable="false"
            placeholder="选择日期"
          />
          <ElInput v-model="draft.title" maxlength="128" show-word-limit placeholder="笔记标题" />
          <div class="editor-actions">
            <ElButton
              v-if="editingId"
              type="danger"
              plain
              :loading="saving"
              @click="deleteNote"
            >
              <ElIcon><Delete /></ElIcon>
            </ElButton>
            <ElButton type="primary" :loading="saving" @click="saveNote">
              {{ editingId ? '保存修改' : '保存笔记' }}
            </ElButton>
          </div>
        </div>

        <BigoMarkdownEditor
          v-model="draft.content"
          :min-height="480"
          :upload-image="uploadImage"
          placeholder="支持标题、列表、表格、代码、图片和 LaTeX 公式"
        />
      </article>
    </section>
  </div>
</template>

<script setup lang="ts">
  import { Delete, Plus, Refresh } from '@element-plus/icons-vue'
  import {
    fetchCreateDailyNote,
    fetchDailyNotes,
    fetchDeleteDailyNote,
    fetchUpdateDailyNote,
    fetchUploadImage
  } from '@/api/bigo'
  import BigoMarkdownEditor from '@/components/business/bigo-markdown-editor/index.vue'

  defineOptions({ name: 'UserDailyNotes' })

  const loading = ref(false)
  const saving = ref(false)
  const notes = ref<Api.Bigo.DailyNote[]>([])
  const filterDate = ref('')
  const editingId = ref<number>()
  const draft = reactive<Api.Bigo.SaveDailyNotePayload>({
    noteDate: today(),
    title: '',
    content: ''
  })

  async function loadNotes(): Promise<void> {
    loading.value = true
    try {
      notes.value = await fetchDailyNotes(filterDate.value || undefined)
    } finally {
      loading.value = false
    }
  }

  function startCreate(): void {
    editingId.value = undefined
    draft.noteDate = filterDate.value || today()
    draft.title = ''
    draft.content = ''
  }

  function selectNote(note: Api.Bigo.DailyNote): void {
    editingId.value = note.id
    draft.noteDate = note.noteDate
    draft.title = note.title
    draft.content = note.content
  }

  async function saveNote(): Promise<void> {
    if (!draft.title.trim() || !draft.content.trim()) {
      ElMessage.warning('请填写笔记标题和内容')
      return
    }
    saving.value = true
    try {
      const saved = editingId.value
        ? await fetchUpdateDailyNote(editingId.value, { ...draft })
        : await fetchCreateDailyNote({ ...draft })
      await loadNotes()
      selectNote(saved)
    } finally {
      saving.value = false
    }
  }

  async function deleteNote(): Promise<void> {
    if (!editingId.value) return
    await ElMessageBox.confirm('删除这篇笔记？删除后无法恢复。', '删除笔记', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消'
    })
    await fetchDeleteDailyNote(editingId.value)
    await loadNotes()
    startCreate()
  }

  async function uploadImage(file: File): Promise<string> {
    const result = await fetchUploadImage(file)
    return result.url
  }

  function today(): string {
    const now = new Date()
    const month = String(now.getMonth() + 1).padStart(2, '0')
    const day = String(now.getDate()).padStart(2, '0')
    return `${now.getFullYear()}-${month}-${day}`
  }

  onMounted(loadNotes)
  onActivated(loadNotes)
</script>

<style lang="scss" scoped>
  .daily-note-page {
    display: grid;
    gap: 14px;
    width: min(1180px, 100%);
    margin: 0 auto;
  }

  .page-heading,
  .note-list-panel,
  .editor-panel {
    background: var(--el-bg-color);
    border: 1px solid var(--art-border-color);
    border-radius: 10px;
  }

  .page-heading {
    display: flex;
    gap: 18px;
    align-items: center;
    justify-content: space-between;
    padding: 20px 24px;

    h1 {
      margin: 3px 0 4px;
      color: var(--art-gray-900);
      font-size: 24px;
    }

    p {
      margin: 0;
      color: var(--el-text-color-secondary);
    }
  }

  .eyebrow {
    color: var(--el-color-primary);
    font-size: 12px;
    font-weight: 600;
    letter-spacing: 0.08em;
  }

  .heading-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
  }

  .note-layout {
    display: grid;
    grid-template-columns: 288px minmax(0, 1fr);
    gap: 14px;
    align-items: start;
  }

  .note-list-panel {
    overflow: hidden;
  }

  .list-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 14px 16px;
    border-bottom: 1px solid var(--art-border-color);

    strong {
      color: var(--art-gray-900);
    }

    span {
      color: var(--el-text-color-secondary);
      font-size: 12px;
    }
  }

  .note-list {
    display: grid;
    max-height: 620px;
    overflow: auto;
    padding: 8px;
  }

  .note-list button {
    display: grid;
    gap: 4px;
    width: 100%;
    padding: 11px 10px;
    color: var(--el-text-color-regular);
    text-align: left;
    background: transparent;
    border: 1px solid transparent;
    border-radius: 8px;
    cursor: pointer;
    transition:
      background-color 0.15s ease,
      border-color 0.15s ease;

    strong {
      overflow: hidden;
      color: var(--art-gray-900);
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    span,
    small {
      color: var(--el-text-color-secondary);
      font-size: 12px;
    }

    &:hover,
    &.active {
      background: var(--el-color-primary-light-9);
      border-color: var(--el-color-primary-light-5);
    }
  }

  .editor-panel {
    min-width: 0;
    padding: 16px;
  }

  .editor-header {
    display: grid;
    grid-template-columns: 160px minmax(0, 1fr) auto;
    gap: 10px;
    align-items: center;
    margin-bottom: 12px;
  }

  .editor-actions {
    display: flex;
    gap: 8px;
  }

  @media (max-width: 900px) {
    .note-layout {
      grid-template-columns: 1fr;
    }

    .note-list {
      max-height: 240px;
    }
  }

  @media (max-width: 640px) {
    .page-heading {
      display: grid;
      padding: 16px;
    }

    .heading-actions {
      justify-content: flex-start;
    }

    .heading-actions .el-button {
      width: 100%;
    }

    .editor-panel {
      padding: 12px;
    }

    .editor-header {
      grid-template-columns: 1fr;
    }

    .editor-actions {
      justify-content: stretch;

      .el-button {
        flex: 1;
        margin-left: 0;
      }
    }
  }
</style>
