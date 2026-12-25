<template>
  <section class="daily-study-review">
    <header class="review-tools">
      <div class="review-date"
        ><ElDatePicker
          :model-value="document.startDate"
          type="date"
          value-format="YYYY-MM-DD"
          :clearable="false"
          aria-label="复盘日期"
          @update:model-value="(date) => date && emit('date', date)"
        /><ElSelect
          placeholder="历史复盘"
          :model-value="''"
          @change="(id) => emit('history', Number(id))"
          ><ElOption
            v-for="item in history"
            :key="item.id"
            :value="item.id"
            :label="item.title" /></ElSelect
        ><ElButton v-if="hasMore" text size="small" @click="emit('more')">更多记录</ElButton></div
      >
      <ElSegmented
        v-model="mode"
        :options="[
          { label: '大纲笔记', value: 'outline' },
          { label: '思维导图', value: 'mindmap' }
        ]"
      />
    </header>
    <p class="review-help"
      >只记值得留下的内容。可以是“数学 →
      函数与极限”，也可以直接写一段复盘；不必每天把所有科目填一遍。</p
    >
    <form v-if="mode !== 'mindmap'" class="review-quick-add" @submit.prevent="recordTopic"
      ><ElSelect
        v-model="subject"
        filterable
        allow-create
        default-first-option
        clearable
        placeholder="科目（可选）"
        ><ElOption v-for="name in subjects" :key="name" :label="name" :value="name" /></ElSelect
      ><ElInput
        v-model="topic"
        maxlength="140"
        placeholder="今天学了什么？例如：函数与极限"
        aria-label="今天学习的内容"
      /><ElButton native-type="submit" type="primary" :disabled="!topic.trim()"
        >记下来</ElButton
      ></form
    >
    <div class="review-workspace" :class="{ 'is-map': mode === 'mindmap' }">
      <div class="review-outline">
        <StudyMindmap
          v-if="mode === 'mindmap'"
          :document="document"
          :selected-id="selectedId"
          :document-key="documentKey"
          :upload-image="uploadImage"
          @select="(id) => emit('select', id)"
          @patch="(id, patch) => emit('patch', id, patch)"
          @reparent="(id, parent) => emit('reparent', id, parent)"
          @create-topic="(payload) => emit('create-topic', payload)"
          @clean-empty="emit('clean-empty')"
          @remove="emit('remove')"
          @edit="emit('edit', selectedId)"
          @save="emit('save')"
          @undo="emit('undo')"
          @redo="emit('redo')"
          @reset-layout="emit('reset-layout')"
        />
        <template v-else
          ><div class="review-outline-actions"
            ><ElButton text size="small" @click="emit('add', false)">添加子项</ElButton
            ><ElButton text size="small" @click="emit('add', true)">添加同级</ElButton></div
          ><ElTree
            :key="document.rootId"
            :data="tree"
            node-key="id"
            :props="{ label: 'title', children: 'children' }"
            :current-node-key="selectedId"
            :expand-on-click-node="false"
            highlight-current
            default-expand-all
            @node-click="(node) => emit('select', node.id)"
          /><p v-if="document.nodes.length === 1" class="review-outline-empty"
            >上方记下一项内容后，这里会形成知识层次。</p
          ></template
        >
      </div>
      <div v-if="current && mode !== 'mindmap'" class="review-note">
        <div class="review-note-header"
          ><ElInput
            :key="current.id"
            :model-value="current.title"
            :maxlength="current.id === document.rootId ? 120 : 140"
            aria-label="知识点名称"
            @change="rename"
          /><ElButton
            text
            type="danger"
            :disabled="current.id === document.rootId"
            @click="emit('remove')"
            >删除</ElButton
          ></div
        >
        <p>{{
          current.id === document.rootId
            ? '这里可以写今天的整体总结、遇到的问题和明天的打算。'
            : '给这个知识点补充笔记、例题或疑问。'
        }}</p>
        <ElImage
          v-if="current.image"
          class="review-topic-image"
          :src="current.image.url"
          :preview-src-list="[current.image.url]"
          preview-teleported
          fit="contain"
          :draggable="false"
        />
        <BigoMarkdownEditor
          v-model="notes"
          :min-height="320"
          :upload-image="uploadImage"
          placeholder="学会了什么？哪里还不熟？下次从哪里继续？支持 Markdown、公式、图片和多级列表。"
        />
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
  import { ElMessage } from 'element-plus'
  import StudyMindmap from './StudyMindmap.vue'
  import BigoMarkdownEditor from '@/components/business/bigo-markdown-editor/index.vue'
  import { appendReviewTopic } from '@/utils/bigo/study-review'
  import type { MindTopicCreate } from '@/utils/bigo/mindmap-interactions'
  import type { StudyDoc, StudyNode } from '@/utils/bigo/study-plan'
  const props = defineProps<{
    document: StudyDoc
    selectedId: string
    history: Api.Bigo.StudyPlan[]
    hasMore: boolean
    uploadImage: (file: File) => Promise<string>
    documentKey?: string
  }>()
  const emit = defineEmits<{
    (e: 'replace', doc: StudyDoc): void
    (e: 'patch', id: string, patch: Partial<StudyNode>): void
    (e: 'select', id: string): void
    (e: 'reparent', id: string, parent: string): void
    (e: 'add', sibling: boolean): void
    (e: 'remove'): void
    (e: 'edit', id: string): void
    (e: 'date', date: string): void
    (e: 'history', id: number): void
    (e: 'more'): void
    (e: 'save'): void
    (e: 'undo'): void
    (e: 'redo'): void
    (e: 'reset-layout'): void
    (e: 'create-topic', payload: MindTopicCreate): void
    (e: 'clean-empty'): void
  }>()
  const mode = ref('outline'),
    subject = ref(''),
    topic = ref('')
  const current = computed(
    () =>
      props.document.nodes.find((n) => n.id === props.selectedId) ||
      props.document.nodes.find((n) => n.id === props.document.rootId)
  )
  const subjects = computed(() => [
    ...new Set([
      ...props.document.nodes
        .filter((n) => n.parentId === props.document.rootId)
        .map((n) => n.title),
      '数学',
      '408',
      '英语',
      '政治'
    ])
  ])
  type OutlineNode = { id: string; title: string; children: OutlineNode[] }
  const tree = computed(() => {
    const nodes = new Map(
      props.document.nodes.map((n) => [
        n.id,
        { id: n.id, title: n.title, children: [] as OutlineNode[] }
      ])
    )
    for (const node of props.document.nodes)
      if (node.parentId) nodes.get(node.parentId)?.children.push(nodes.get(node.id)!)
    const root = nodes.get(props.document.rootId)
    return root ? [root] : []
  })
  const notes = computed({
    get: () => current.value?.notes || '',
    set: (value) => {
      if (current.value) emit('patch', current.value.id, { notes: value })
    }
  })
  const rename = (value: string) => {
    if (value.trim() && current.value) emit('patch', current.value.id, { title: value.trim() })
  }
  const recordTopic = () => {
    try {
      const result = appendReviewTopic(props.document, subject.value, topic.value)
      emit('replace', result.document)
      emit('select', result.id)
      topic.value = ''
    } catch (error) {
      ElMessage.warning(error instanceof Error ? error.message : '请检查输入内容')
    }
  }
</script>

<style scoped>
  /* stylelint-disable media-feature-range-notation -- Keep older Safari compatible. */
  .daily-study-review {
    padding: 0 18px 18px;
  }

  .review-tools,
  .review-date,
  .review-quick-add,
  .review-note-header {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    align-items: center;
  }

  .review-tools {
    justify-content: space-between;
  }

  .review-date > :deep(.el-date-editor) {
    width: 155px;
  }

  .review-date > :deep(.el-select) {
    width: 180px;
  }

  .review-help,
  .review-note > p,
  .review-outline-empty {
    font-size: 12px;
    line-height: 1.8;
    color: var(--el-text-color-secondary);
  }

  .review-quick-add {
    flex-wrap: nowrap;
    margin: 16px 0;
  }

  .review-quick-add > :deep(.el-select) {
    width: 150px;
  }

  .review-quick-add > :deep(.el-input) {
    flex: 1;
  }

  .review-workspace {
    display: grid;
    grid-template-columns: minmax(180px, 240px) minmax(0, 1fr);
    gap: 18px;
    align-items: start;
  }

  .review-workspace.is-map {
    grid-template-columns: minmax(0, 1fr);
  }

  .review-outline {
    min-width: 0;
    overflow: auto;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 6px;
  }

  .review-outline :deep(.el-tree) {
    min-height: 200px;
    padding: 8px 6px;
    background: transparent;
  }

  .review-outline :deep(.el-tree-node__label) {
    font-size: 13px;
  }

  .review-outline-actions {
    padding: 6px;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }

  .review-outline-empty {
    padding: 12px;
  }

  .review-note {
    min-width: 0;
  }

  .review-topic-image {
    display: block;
    max-width: 100%;
    height: 220px;
    margin-bottom: 16px;
  }

  .review-note-header {
    flex-wrap: nowrap;
  }

  .review-note-header > :deep(.el-input) {
    flex: 1;
  }

  @media (max-width: 900px) {
    .review-workspace,
    .review-workspace.is-map {
      grid-template-columns: minmax(0, 1fr);
    }

    .review-outline {
      max-height: 250px;
    }

    .is-map .review-outline {
      max-height: none;
    }

    .review-quick-add {
      flex-wrap: wrap;
    }

    .review-quick-add > :deep(.el-input) {
      flex-basis: calc(100% - 100px);
    }
  }
</style>
