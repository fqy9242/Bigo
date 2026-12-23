<template>
  <div class="study-plans-page" @keydown="workspaceKey">
    <header class="planning-heading"
      ><div><h1>学习规划</h1><p>把目标拆成行动，也把知识连成体系。</p></div
      ><ElSpace wrap
        ><ElButton @click="openCreate('mindmap')">新建导图</ElButton
        ><ElButton @click="openCreate('plan')">新建规划</ElButton
        ><ElButton type="primary" @click="openCreate('template')">考研规划模板</ElButton
        ><ElButton @click="fileInput?.click()">导入</ElButton></ElSpace
      ></header
    >
    <div class="planning-workspace">
      <aside class="planning-projects">
        <div class="project-list-heading"
          ><strong>我的规划与导图</strong
          ><ElButton text size="small" :loading="listLoading" @click="loadPlans"
            >刷新</ElButton
          ></div
        >
        <ElInput v-model="projectSearch" placeholder="搜索名称" clearable />
        <div class="project-list">
          <button
            v-for="item in visiblePlans"
            :key="item.id"
            type="button"
            class="project-item"
            :class="{ active: item.id === currentId }"
            :disabled="loading || saving"
            @click="openPlan(item.id)"
            ><span>{{ item.kind === 'mindmap' ? '导图' : '规划' }}</span
            ><strong>{{ item.title }}</strong
            ><small>{{
              item.taskCount
                ? `${item.doneCount}/${item.taskCount} 任务 · ${item.progress}%`
                : '知识框架'
            }}</small></button
          >
          <ElEmpty v-if="!listLoading && !plans.length" description="还没有规划" :image-size="48" />
          <ElButton v-if="plans.length < totalPlans" text @click="loadMore">加载更多</ElButton>
        </div>
      </aside>
      <main class="planning-main" v-loading="loading">
        <ElAlert v-if="loadError" :title="loadError" type="error" :closable="false" show-icon />
        <template v-if="document && currentId">
          <header class="project-heading"
            ><div
              ><h2>{{ document.title }}</h2
              ><span
                >{{ document.kind === 'mindmap' ? '思维导图' : '学习计划' }} ·
                {{
                  saving
                    ? '正在保存…'
                    : saveError
                      ? '保存未完成'
                      : dirty
                        ? '有未保存更改'
                        : '已保存'
                }}
                · v{{ revision }}</span
              ></div
            ><ElSpace wrap
              ><ElButton :disabled="!history.past.length || saving" @click="undo">撤销</ElButton
              ><ElButton :disabled="!history.future.length || saving" @click="redo">重做</ElButton
              ><ElButton
                type="primary"
                :loading="saving"
                :disabled="!dirty || !!saveError"
                @click="saveDocument"
                >保存</ElButton
              ><ElDropdown @command="projectCommand"
                ><ElButton>更多</ElButton
                ><template #dropdown
                  ><ElDropdownMenu
                    ><ElDropdownItem command="settings">规划设置</ElDropdownItem
                    ><ElDropdownItem command="copy">另存副本</ElDropdownItem
                    ><ElDropdownItem command="json" divided>JSON完整备份</ElDropdownItem
                    ><ElDropdownItem command="markdown">Markdown大纲</ElDropdownItem
                    ><ElDropdownItem command="freemind">FreeMind结构文件</ElDropdownItem
                    ><ElDropdownItem command="svg">SVG完整导图</ElDropdownItem
                    ><ElDropdownItem command="png">PNG完整导图</ElDropdownItem
                    ><ElDropdownItem command="delete" divided
                      >删除这份规划</ElDropdownItem
                    ></ElDropdownMenu
                  ></template
                ></ElDropdown
              ></ElSpace
            ></header
          >
          <div v-if="saveError" class="planning-banner is-error"
            ><span>{{ saveError }}</span
            ><ElButton text @click="retrySave">重试</ElButton
            ><ElButton text @click="reloadPlan">重新载入</ElButton
            ><ElButton text @click="copyPlan">另存副本</ElButton></div
          >
          <div v-if="draftCandidate" class="planning-banner"
            ><span>{{
              draftCandidate.baseRevision === revision
                ? '发现尚未保存的本地草稿。'
                : '发现基于旧版本的草稿，建议另存副本。'
            }}</span
            ><ElButton v-if="draftCandidate.baseRevision === revision" text @click="restoreDraft"
              >恢复</ElButton
            ><ElButton v-else text @click="restoreDraftCopy">另存草稿</ElButton
            ><ElButton text @click="discardDraft">舍弃草稿</ElButton></div
          >
          <section class="planning-summary" aria-label="规划进度"
            ><div
              ><small>规划完成度</small><strong>{{ summary.percent }}<span>%</span></strong></div
            ><div
              ><small>任务完成</small
              ><strong
                >{{ summary.done }}<span>/ {{ summary.tasks }}</span></strong
              ></div
            ><button @click="showTasks('today')"
              ><small>今日安排</small><strong>{{ todayTasks.length }}</strong></button
            ><button @click="showTasks('overdue')"
              ><small>逾期未完成</small><strong>{{ overdueTasks.length }}</strong></button
            ></section
          >
          <div v-if="warnings.length" class="planning-warnings"
            ><ElIcon><Warning /></ElIcon><span>{{ warnings.join('；') }}</span
            ><ElButton
              v-if="warnings.some((item) => item.includes('前置'))"
              text
              size="small"
              @click="fixDependencies"
              >顺延后续</ElButton
            ></div
          >
          <div class="planning-view-tools"
            ><ElSegmented v-model="view" :options="views" /><ElSpace wrap
              ><ElButton size="small" @click="addNode(false)">添加子主题</ElButton
              ><ElButton size="small" @click="editNode(selectedId)">编辑所选</ElButton></ElSpace
            ></div
          >
          <StudyMindmap
            v-if="view === 'mindmap'"
            :key="currentId"
            :document="document"
            :selected-id="selectedId"
            @select="selectedId = $event"
            @patch="patchNode"
            @reparent="reparent"
            @add="addNode"
            @remove="removeBranch"
            @save="saveDocument"
            @undo="undo"
            @redo="redo"
            @edit="editNode(selectedId)"
          />
          <StudyTimeline
            v-else-if="view === 'timeline'"
            :document="document"
            :selected-id="selectedId"
            @select="selectedId = $event"
            @edit="editNode"
            @patch="patchNode"
            @shift="shiftBranch"
            @resize="resizeTask"
          />
          <div v-else class="planning-task-list">
            <div class="planning-list-filter"
              ><ElInput v-model="taskSearch" placeholder="搜索主题或备注" clearable /><ElSelect
                v-model="taskFilter"
                ><ElOption label="全部主题" value="all" /><ElOption
                  label="未完成任务"
                  value="pending" /><ElOption label="今天" value="today" /><ElOption
                  label="逾期"
                  value="overdue" /><ElOption label="已完成" value="done" /></ElSelect
            ></div>
            <ElTable
              :data="filteredRows"
              row-key="id"
              highlight-current-row
              @row-click="(row) => (selectedId = row.node.id)"
            >
              <ElTableColumn label="主题 / 任务" min-width="260"
                ><template #default="{ row }"
                  ><div
                    class="outline-title"
                    :style="{ paddingLeft: `${Math.min(row.depth, 10) * 14}px` }"
                    ><button
                      v-if="childIds.has(row.node.id)"
                      class="outline-fold"
                      @click.stop="patchNode(row.node.id, { collapsed: !row.node.collapsed })"
                      >{{ row.node.collapsed ? '▸' : '▾' }}</button
                    ><ElCheckbox
                      v-if="row.node.kind !== 'topic'"
                      :model-value="row.node.status === 'done'"
                      :aria-label="`完成${row.node.title}`"
                      @change="
                        (done) => patchNode(row.node.id, { status: done ? 'done' : 'pending' })
                      "
                      @click.stop
                    /><button
                      class="outline-name"
                      :title="row.node.title"
                      @dblclick="editNode(row.node.id)"
                      @click="selectedId = row.node.id"
                      >{{ row.node.title }}</button
                    ></div
                  ></template
                ></ElTableColumn
              >
              <ElTableColumn label="状态" width="100"
                ><template #default="{ row }"
                  ><span v-if="row.node.kind === 'topic'">分组</span
                  ><ElTag
                    v-else
                    size="small"
                    :type="
                      row.node.status === 'done'
                        ? 'success'
                        : row.node.status === 'paused'
                          ? 'info'
                          : 'primary'
                    "
                    effect="plain"
                    >{{ statusLabel(row.node.status) }}</ElTag
                  ></template
                ></ElTableColumn
              >
              <ElTableColumn label="安排" min-width="180"
                ><template #default="{ row }"
                  ><span>{{
                    row.range ? `${row.range.start.slice(5)} → ${row.range.end.slice(5)}` : '未排期'
                  }}</span></template
                ></ElTableColumn
              >
              <ElTableColumn label="预估" width="90"
                ><template #default="{ row }">{{
                  row.node.estimateMinutes
                    ? `${Math.round(row.node.estimateMinutes / 6) / 10}h`
                    : '—'
                }}</template></ElTableColumn
              >
              <ElTableColumn label="" width="70"
                ><template #default="{ row }"
                  ><ElButton text type="primary" @click.stop="editNode(row.node.id)"
                    >编辑</ElButton
                  ></template
                ></ElTableColumn
              >
            </ElTable>
          </div>
          <footer class="planning-footnote"
            >规划进度来自任务自评，不改动刷题成绩。编辑后10秒空闲自动保存；Ctrl/⌘ +
            S立即保存。JSON保存完整数据，其他格式用于结构或图片分享。</footer
          >
        </template>
        <div v-else-if="!loading" class="planning-empty"
          ><ElIcon><Guide /></ElIcon><h2>先看全局，再走好今天这一步</h2
          ><p>用甘特图安排时间，用思维导图梳理方向；两种视图共享同一份内容。</p
          ><ElSpace wrap
            ><ElButton type="primary" @click="openCreate('template')">从考研模板开始</ElButton
            ><ElButton @click="openCreate('mindmap')">画一张知识导图</ElButton></ElSpace
          ></div
        >
      </main>
    </div>

    <ElDrawer
      v-model="nodeVisible"
      title="主题与任务"
      :size="compact ? '100%' : '430px'"
      :close-on-click-modal="false"
    >
      <ElForm label-position="top" class="node-form"
        ><ElFormItem label="名称"
          ><ElInput
            v-model="nodeDraft.title"
            type="textarea"
            :autosize="{ minRows: 1, maxRows: 4 }"
            maxlength="140" /></ElFormItem
        ><ElFormItem label="类型"
          ><ElSelect v-model="nodeDraft.kind" :disabled="selectedId === document?.rootId"
            ><ElOption label="分组 / 知识点" value="topic" /><ElOption
              label="学习任务"
              value="task" /><ElOption label="里程碑" value="milestone" /></ElSelect
        ></ElFormItem>
        <template v-if="nodeDraft.kind !== 'topic'"
          ><ElFormItem label="状态"
            ><ElSelect v-model="nodeDraft.status"
              ><ElOption
                v-for="item in statuses"
                :key="item.value"
                :label="item.label"
                :value="item.value" /></ElSelect></ElFormItem
          ><ElFormItem label="进度"
            ><ElSlider v-model="nodeDraft.progress" :max="100" show-input /></ElFormItem
          ><ElFormItem label="预估用时（小时）"
            ><ElInputNumber v-model="nodeHours" :min="0" :max="1000" :step="0.5" /></ElFormItem
          ><ElFormItem label="优先级"
            ><ElRadioGroup v-model="nodeDraft.priority"
              ><ElRadioButton value="low">低</ElRadioButton
              ><ElRadioButton value="medium">中</ElRadioButton
              ><ElRadioButton value="high">高</ElRadioButton></ElRadioGroup
            ></ElFormItem
          ></template
        >
        <ElFormItem :label="nodeDraft.kind === 'milestone' ? '里程碑日期' : '计划起止日期（可选）'"
          ><ElDatePicker
            v-if="nodeDraft.kind === 'milestone'"
            v-model="nodeDraft.startDate"
            type="date"
            value-format="YYYY-MM-DD" /><ElDatePicker
            v-else
            v-model="nodeDates"
            type="daterange"
            value-format="YYYY-MM-DD"
            start-placeholder="开始"
            end-placeholder="结束"
        /></ElFormItem>
        <ElFormItem
          v-if="nodeDraft.kind !== 'topic' && !childIds.has(selectedId)"
          label="前置任务（按日期顺延）"
          ><ElSelect
            v-model="nodeDraft.dependsOn"
            multiple
            filterable
            clearable
            :multiple-limit="20"
            placeholder="可选"
            ><ElOption
              v-for="task in dependencyOptions"
              :key="task.id"
              :value="task.id"
              :label="task.title" /></ElSelect
        ></ElFormItem>
        <ElFormItem label="导图分支方向"
          ><ElRadioGroup v-model="nodeDraft.side"
            ><ElRadioButton value="auto">自动</ElRadioButton
            ><ElRadioButton value="left">左侧</ElRadioButton
            ><ElRadioButton value="right">右侧</ElRadioButton></ElRadioGroup
          ></ElFormItem
        ><ElFormItem label="主题边框颜色"
          ><ElColorPicker
            v-model="nodeDraft.color"
            :predefine="['#7899c0', '#80a58b', '#af956d', '#9d91b2', '#87939f']" /></ElFormItem
        ><ElFormItem label="关联资料链接（可选）"
          ><ElInput v-model="nodeDraft.link" placeholder="题库、笔记、云盘或外部网页链接" /><a
            v-if="safeLink(nodeDraft.link)"
            :href="nodeDraft.link"
            target="_blank"
            rel="noopener noreferrer"
            class="node-resource-link"
            >打开关联资料</a
          ></ElFormItem
        >
        <ElFormItem label="备注 / 复盘"
          ><BigoMarkdownEditor
            v-model="nodeDraft.notes"
            :min-height="180"
            :upload-image="uploadImage"
            placeholder="记录学习范围、知识点、资料或复盘，支持Markdown与图片"
        /></ElFormItem> </ElForm
      ><template #footer
        ><div class="node-footer"
          ><ElButton
            type="danger"
            text
            :disabled="selectedId === document?.rootId"
            @click="removeBranch"
            >删除分支</ElButton
          ><div
            ><ElButton @click="nodeVisible = false">取消</ElButton
            ><ElButton type="primary" @click="applyNode">应用</ElButton></div
          ></div
        ></template
      >
    </ElDrawer>

    <ElDialog
      v-model="createVisible"
      :title="
        createKind === 'settings'
          ? '规划设置'
          : createKind === 'template'
            ? '考研规划向导'
            : createKind === 'mindmap'
              ? '新建思维导图'
              : '新建学习规划'
      "
      width="min(600px, calc(100vw - 24px))"
      append-to-body
      :close-on-click-modal="!creating"
      :show-close="!creating"
    >
      <div class="planning-dialog-body"
        ><ElAlert v-if="createError" :title="createError" type="error" :closable="false" /><ElForm
          label-position="top"
          ><ElFormItem label="名称"
            ><ElInput v-model="createDraft.title" maxlength="120" /></ElFormItem
          ><ElFormItem v-if="createKind !== 'mindmap'" label="规划起止日期"
            ><ElDatePicker
              v-model="createDates"
              type="daterange"
              value-format="YYYY-MM-DD"
              start-placeholder="从哪一天开始"
              end-placeholder="目标日期" /></ElFormItem
          ><ElFormItem v-if="createKind === 'settings'" label="文档类型"
            ><ElRadioGroup v-model="createDraft.kind"
              ><ElRadioButton value="plan">学习计划</ElRadioButton
              ><ElRadioButton value="mindmap">知识导图</ElRadioButton></ElRadioGroup
            ></ElFormItem
          ><ElFormItem v-if="createKind === 'template'" label="科目（可自行添加）"
            ><ElSelect
              v-model="createDraft.subjects"
              multiple
              filterable
              allow-create
              default-first-option
              ><ElOption
                v-for="name in ['408', '数学二', '英语二', '政治']"
                :key="name"
                :label="name"
                :value="name" /></ElSelect></ElFormItem
          ><ElFormItem label="每日可用时间（小时）"
            ><ElInputNumber
              v-model="createHours"
              :min="0"
              :max="24"
              :step="0.5" /></ElFormItem></ElForm
        ><p class="planning-footnote"
          >模板按所选日期拆解阶段和科目，保留约15%机动时间。它只是可调整的起点，不会替你设置考试日期或改变首页倒计时。</p
        ></div
      >
      <template #footer
        ><ElButton :disabled="creating" @click="createVisible = false">取消</ElButton
        ><ElButton type="primary" :loading="creating" @click="submitCreate">{{
          createKind === 'settings' ? '应用设置' : '创建'
        }}</ElButton></template
      >
    </ElDialog>
    <ElDialog
      v-model="importVisible"
      title="导入预览"
      width="min(560px, calc(100vw - 24px))"
      append-to-body
      ><template v-if="imported"
        ><h3>{{ imported.document.title }}</h3
        ><p>{{ imported.document.nodes.length }} 个主题，将创建为独立副本。</p
        ><ElAlert
          v-for="warning in imported.warnings"
          :key="warning"
          :title="warning"
          type="info"
          :closable="false"
          class="import-warning" /></template
      ><template #footer
        ><ElButton @click="importVisible = false">取消</ElButton
        ><ElButton type="primary" :loading="creating" @click="confirmImport"
          >创建导入副本</ElButton
        ></template
      ></ElDialog
    >
    <input
      ref="fileInput"
      type="file"
      class="planning-file-input"
      accept=".xmind,.mm,.json,.md,.markdown"
      @change="importFile"
    />
  </div>
</template>

<script setup lang="ts">
  import { Guide, Warning } from '@element-plus/icons-vue'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import { useMediaQuery } from '@vueuse/core'
  import { onBeforeRouteLeave } from 'vue-router'
  import { useUserStore } from '@/store/modules/user'
  import {
    fetchStudyPlans,
    fetchStudyPlan,
    fetchCreateStudyPlan,
    fetchSaveStudyPlan,
    fetchDeleteStudyPlan,
    fetchImportStudyPlan,
    fetchHomeCountdown,
    fetchUploadImage
  } from '@/api/bigo'
  import BigoMarkdownEditor from '@/components/business/bigo-markdown-editor/index.vue'
  import StudyMindmap from './components/StudyMindmap.vue'
  import StudyTimeline from './components/StudyTimeline.vue'
  import {
    addStudyNode,
    cloneStudyDoc,
    createExamTemplate,
    deleteStudyBranch,
    exportStudyFreeMind,
    exportStudyMarkdown,
    makeStudyNode,
    newStudyDocument,
    patchStudyNode,
    renderMindmapSVG,
    reparentStudyNode,
    repairStudyDependencies,
    safeStudyLink,
    resizeStudyTask,
    shiftStudyBranch,
    studyBranch,
    studyProgress,
    studyRange,
    studyRows,
    studyToday,
    studyWarnings,
    StudyHistory,
    validateStudyDocument,
    type StudyDoc,
    type StudyNode
  } from '@/utils/bigo/study-plan'
  defineOptions({ name: 'BigoStudyPlans' })
  const route = useRoute(),
    router = useRouter(),
    userStore = useUserStore()
  const compact = useMediaQuery('(max-width: 900px)')
  const owner = computed(() => Number(userStore.info?.userId || 0))
  const plans = ref<Api.Bigo.StudyPlan[]>([]),
    totalPlans = ref(0),
    listLoading = ref(false),
    projectSearch = ref('')
  const visiblePlans = computed(() =>
    plans.value.filter((p) => p.title.toLowerCase().includes(projectSearch.value.toLowerCase()))
  )
  const document = ref<StudyDoc>(),
    currentId = ref(0),
    revision = ref(0),
    selectedId = ref('')
  const loading = ref(false),
    saving = ref(false),
    dirty = ref(false),
    loadError = ref(''),
    saveError = ref('')
  const history = reactive(new StudyHistory())
  const view = ref('timeline'),
    views = [
      { label: '任务清单', value: 'list' },
      { label: '甘特图', value: 'timeline' },
      { label: '思维导图', value: 'mindmap' }
    ]
  const taskSearch = ref(''),
    taskFilter = ref('all')
  const showTasks = (filter: string) => {
    view.value = 'list'
    taskFilter.value = filter
  }
  const statuses = [
    { label: '未开始', value: 'pending' },
    { label: '进行中', value: 'doing' },
    { label: '已完成', value: 'done' },
    { label: '暂停', value: 'paused' }
  ]
  const statusLabel = (s: string) => statuses.find((i) => i.value === s)?.label || s
  const summary = computed(() =>
    document.value ? studyProgress(document.value) : { percent: 0, tasks: 0, done: 0 }
  )
  const todayTasks = computed(
    () =>
      document.value?.nodes.filter(
        (n) =>
          n.kind !== 'topic' &&
          !['done', 'paused'].includes(n.status) &&
          n.startDate &&
          n.startDate <= studyToday() &&
          n.endDate >= studyToday()
      ) || []
  )
  const overdueTasks = computed(
    () =>
      document.value?.nodes.filter(
        (n) =>
          n.kind !== 'topic' &&
          !['done', 'paused'].includes(n.status) &&
          n.endDate &&
          n.endDate < studyToday()
      ) || []
  )
  const warnings = computed(() => (document.value ? studyWarnings(document.value) : []))
  const childIds = computed(() => new Set(document.value?.nodes.map((n) => n.parentId)))
  const filteredRows = computed(() =>
    document.value
      ? studyRows(document.value, !!taskSearch.value || taskFilter.value !== 'all')
          .map((r) => ({ ...r, id: r.node.id, range: studyRange(document.value!, r.node.id) }))
          .filter((r) => {
            if (
              taskSearch.value &&
              !`${r.node.title} ${r.node.notes}`
                .toLowerCase()
                .includes(taskSearch.value.toLowerCase())
            )
              return false
            if (taskFilter.value === 'today')
              return todayTasks.value.some((n) => n.id === r.node.id)
            if (taskFilter.value === 'overdue')
              return overdueTasks.value.some((n) => n.id === r.node.id)
            if (taskFilter.value === 'done')
              return r.node.kind !== 'topic' && r.node.status === 'done'
            if (taskFilter.value === 'pending')
              return r.node.kind !== 'topic' && r.node.status !== 'done'
            return true
          })
      : []
  )
  let disposed = false,
    requestVersion = 0,
    editVersion = 0
  let saveTimer: ReturnType<typeof setTimeout> | undefined
  const draftCandidate = ref<{ baseRevision: number; document: StudyDoc }>()
  const draftKey = (id = currentId.value) => `bigo.studyPlan.draft:user=${owner.value}:id=${id}`
  const removeDraft = (id = currentId.value) => {
    try {
      window.localStorage.removeItem(draftKey(id))
    } catch {
      /* Storage may be unavailable. */
    }
  }
  const persistDraft = () => {
    if (!document.value || !currentId.value) return
    try {
      window.localStorage.setItem(
        draftKey(),
        JSON.stringify({ baseRevision: revision.value, document: document.value })
      )
    } catch {
      /* Before-unload protection remains available. */
    }
  }
  const scheduleSave = () => {
    if (saveTimer) clearTimeout(saveTimer)
    saveTimer = undefined
    if (dirty.value && !saveError.value)
      saveTimer = setTimeout(() => {
        void saveDocument()
      }, 10000)
  }
  const commit = (next: StudyDoc) => {
    if (!document.value || loading.value) return
    const error = validateStudyDocument(next)
    if (error) return void ElMessage.warning(error)
    if (JSON.stringify(next) === JSON.stringify(document.value)) return
    history.push(document.value)
    document.value = next
    editVersion++
    dirty.value = true
    persistDraft()
    scheduleSave()
  }
  const adopt = (plan: Api.Bigo.StudyPlan) => {
    if (!plan.document) throw new Error('规划内容缺失')
    const error = validateStudyDocument(plan.document)
    if (error) throw new Error(error)
    document.value = cloneStudyDoc(plan.document)
    currentId.value = plan.id
    revision.value = plan.revision
    selectedId.value = plan.document.rootId
    editVersion++
    dirty.value = false
    saving.value = false
    saveError.value = ''
    draftCandidate.value = undefined
    history.past = []
    history.future = []
    view.value = plan.kind === 'mindmap' ? 'mindmap' : 'timeline'
    nodeVisible.value = false
    void router.replace({ query: { project: String(plan.id) } })
  }
  const loadPlans = async () => {
    listLoading.value = true
    const user = owner.value
    try {
      const result = await fetchStudyPlans()
      if (!disposed && owner.value === user) {
        plans.value = result.items
        totalPlans.value = result.total
      }
    } catch (error) {
      if (!disposed && owner.value === user)
        loadError.value = error instanceof Error ? error.message : '规划列表加载失败'
    } finally {
      if (!disposed && owner.value === user) listLoading.value = false
    }
  }
  const loadMore = async () => {
    const user = owner.value
    if (listLoading.value) return
    listLoading.value = true
    try {
      const result = await fetchStudyPlans(Math.floor(plans.value.length / 100) + 1)
      if (disposed || owner.value !== user) return
      plans.value = [
        ...plans.value,
        ...result.items.filter((n) => !plans.value.some((old) => old.id === n.id))
      ]
      totalPlans.value = result.total
    } catch (error) {
      if (!disposed && owner.value === user)
        loadError.value = error instanceof Error ? error.message : '规划列表加载失败'
    } finally {
      if (!disposed && owner.value === user) listLoading.value = false
    }
  }
  const saveDocument = async (): Promise<boolean> => {
    if (!document.value || !currentId.value || saving.value) return !dirty.value
    if (!dirty.value) return true
    const id = currentId.value,
      user = owner.value,
      version = editVersion,
      snapshot = cloneStudyDoc(document.value)
    saving.value = true
    try {
      const result = await fetchSaveStudyPlan(id, revision.value, snapshot)
      if (disposed || currentId.value !== id || owner.value !== user) return false
      revision.value = result.revision
      saveError.value = ''
      if (version === editVersion) {
        document.value = result.document || snapshot
        dirty.value = false
        removeDraft()
      } else persistDraft()
      plans.value = plans.value.map((p) => (p.id === id ? { ...result, document: undefined } : p))
      if (dirty.value) scheduleSave()
      return !dirty.value
    } catch (error) {
      if (!disposed && currentId.value === id && owner.value === user) {
        saveError.value = error instanceof Error ? error.message : '保存失败，草稿已保留'
        if (saveTimer) clearTimeout(saveTimer)
        saveTimer = undefined
        persistDraft()
      }
      return false
    } finally {
      if (!disposed && currentId.value === id && owner.value === user) saving.value = false
    }
  }
  const retrySave = async () => {
    saveError.value = ''
    await saveDocument()
  }
  const openPlan = async (id: number, discard = false) => {
    if (loading.value || saving.value) return
    if (!discard && dirty.value && !(await saveDocument()))
      return void ElMessage.warning('当前更改尚未保存，请重试、另存或重新载入后切换')
    const version = ++requestVersion,
      user = owner.value
    loading.value = true
    loadError.value = ''
    try {
      const plan = await fetchStudyPlan(id)
      if (disposed || version !== requestVersion || owner.value !== user) return
      adopt(plan)
      try {
        const draft = JSON.parse(window.localStorage.getItem(draftKey(id)) || 'null')
        if (
          draft?.document &&
          !validateStudyDocument(draft.document) &&
          JSON.stringify(draft.document) !== JSON.stringify(plan.document)
        )
          draftCandidate.value = draft
      } catch {
        /* Invalid local drafts are ignored. */
      }
    } catch (error) {
      if (!disposed && version === requestVersion)
        loadError.value = error instanceof Error ? error.message : '规划加载失败'
    } finally {
      if (!disposed && version === requestVersion) loading.value = false
    }
  }
  const reloadPlan = async () => {
    try {
      await ElMessageBox.confirm('重新载入服务器版本？当前草稿已保存在本机。', '重新载入', {
        confirmButtonText: '载入',
        cancelButtonText: '取消'
      })
      await openPlan(currentId.value, true)
    } catch {
      /* Cancelled. */
    }
  }
  const restoreDraft = () => {
    if (!draftCandidate.value) return
    const value = draftCandidate.value.document
    draftCandidate.value = undefined
    commit(cloneStudyDoc(value))
  }
  const discardDraft = () => {
    removeDraft()
    draftCandidate.value = undefined
  }
  const createFromDocument = async (value: StudyDoc, ignoreDirty = false) => {
    const error = validateStudyDocument(value)
    if (error) throw new Error(error)
    if (!ignoreDirty && dirty.value && !(await saveDocument()))
      throw new Error('当前规划尚未保存，请先另存或重新载入')
    const user = owner.value,
      result = await fetchCreateStudyPlan(value)
    if (disposed || owner.value !== user) return
    adopt(result)
    await loadPlans()
  }
  const copyPlan = async () => {
    if (!document.value || creating.value) return
    creating.value = true
    const previous = currentId.value,
      user = owner.value
    try {
      const value = cloneStudyDoc(document.value)
      value.title = value.title.slice(0, 116) + ' 副本'
      value.nodes.find((n) => n.id === value.rootId)!.title = value.title
      await createFromDocument(value, true)
      if (!disposed && owner.value === user) removeDraft(previous)
    } catch (error) {
      if (!disposed && owner.value === user)
        ElMessage.error(error instanceof Error ? error.message : '另存失败')
    } finally {
      if (!disposed && owner.value === user) creating.value = false
    }
  }
  const restoreDraftCopy = async () => {
    if (!draftCandidate.value || creating.value) return
    const user = owner.value
    creating.value = true
    const value = cloneStudyDoc(draftCandidate.value.document)
    value.title = value.title.slice(0, 114) + ' 草稿副本'
    value.nodes.find((n) => n.id === value.rootId)!.title = value.title
    try {
      await createFromDocument(value, true)
    } catch (error) {
      if (!disposed && owner.value === user) ElMessage.error(String(error))
    } finally {
      if (!disposed && owner.value === user) creating.value = false
    }
  }
  const patchNode = (id: string, patch: Partial<StudyNode>) => {
    if (document.value) commit(patchStudyNode(document.value, id, patch))
  }
  const addNode = (sibling: boolean) => {
    if (!document.value) return
    try {
      const result = addStudyNode(
        document.value,
        selectedId.value || document.value.rootId,
        sibling
      )
      commit(result.document)
      selectedId.value = result.id
      editNode(result.id)
    } catch (error) {
      ElMessage.warning(String(error))
    }
  }
  const reparent = (id: string, parent: string) => {
    if (!document.value) return
    try {
      commit(reparentStudyNode(document.value, id, parent))
    } catch (error) {
      ElMessage.warning(error instanceof Error ? error.message : String(error))
    }
  }
  const shiftBranch = (id: string, days: number) => {
    if (!document.value) return
    try {
      commit(shiftStudyBranch(document.value, id, days))
    } catch (error) {
      ElMessage.warning(String(error))
    }
  }
  const resizeTask = (id: string, start: string, end: string) => {
    if (!document.value) return
    try {
      commit(resizeStudyTask(document.value, id, start, end))
    } catch (error) {
      ElMessage.warning(String(error))
    }
  }
  const fixDependencies = () => {
    if (!document.value) return
    try {
      commit(repairStudyDependencies(document.value))
    } catch (error) {
      ElMessage.warning(String(error))
    }
  }
  const removeBranch = async () => {
    if (!document.value || selectedId.value === document.value.rootId) return
    const count = studyBranch(document.value, selectedId.value).size
    try {
      await ElMessageBox.confirm(`删除所选分支的${count}个主题？可立即撤销。`, '删除分支', {
        confirmButtonText: '删除',
        cancelButtonText: '取消'
      })
      const next = deleteStudyBranch(document.value, selectedId.value)
      commit(next)
      selectedId.value = next.rootId
      nodeVisible.value = false
    } catch {
      /* Cancelled. */
    }
  }
  const undo = () => {
    if (!document.value || saving.value) return
    const value = history.undo(document.value)
    if (value) {
      document.value = value
      if (!value.nodes.some((n) => n.id === selectedId.value)) selectedId.value = value.rootId
      editVersion++
      dirty.value = true
      persistDraft()
      scheduleSave()
    }
  }
  const redo = () => {
    if (!document.value || saving.value) return
    const value = history.redo(document.value)
    if (value) {
      document.value = value
      editVersion++
      dirty.value = true
      persistDraft()
      scheduleSave()
    }
  }

  const nodeVisible = ref(false),
    nodeDraft = reactive<StudyNode>(makeStudyNode('')),
    nodeDates = ref<string[]>([]),
    nodeHours = ref(0)
  const dependencyOptions = computed(() => {
    if (!document.value) return []
    const branch = studyBranch(document.value, selectedId.value)
    return document.value.nodes.filter(
      (n) => n.kind !== 'topic' && !branch.has(n.id) && !childIds.value.has(n.id)
    )
  })
  const safeLink = safeStudyLink
  const editNode = (id: string) => {
    const node = document.value?.nodes.find((n) => n.id === id)
    if (!node) return
    selectedId.value = id
    Object.assign(nodeDraft, JSON.parse(JSON.stringify(node)))
    nodeDates.value = node.startDate ? [node.startDate, node.endDate] : []
    nodeHours.value = node.estimateMinutes / 60
    nodeVisible.value = true
  }
  const applyNode = () => {
    if (!document.value) return
    const value = JSON.parse(JSON.stringify(nodeDraft)) as StudyNode
    if (value.kind !== 'milestone') {
      value.startDate = nodeDates.value?.[0] || ''
      value.endDate = nodeDates.value?.[1] || ''
    } else {
      value.startDate ||= ''
      value.endDate = value.startDate
    }
    value.estimateMinutes = Math.round((nodeHours.value || 0) * 60)
    if (value.status === 'done') value.progress = 100
    if (value.status === 'pending' && value.progress > 0)
      value.status = value.progress === 100 ? 'done' : 'doing'
    value.link = value.link.trim()
    if (value.link && !safeLink(value.link))
      return void ElMessage.warning('请输入有效的站内路径或HTTP(S)链接')
    if (value.kind === 'topic' || childIds.value.has(selectedId.value)) value.dependsOn = []
    if (!value.color) value.color = ''
    const next = patchStudyNode(document.value, selectedId.value, value),
      error = validateStudyDocument(next)
    if (error) return void ElMessage.warning(error)
    commit(next)
    nodeVisible.value = false
  }
  const uploadImage = async (file: File) => (await fetchUploadImage(file)).url
  const createVisible = ref(false),
    creating = ref(false),
    createKind = ref<'plan' | 'mindmap' | 'template' | 'settings'>('plan'),
    createError = ref('')
  const createDraft = reactive({
      title: '我的备考规划',
      kind: 'plan' as StudyDoc['kind'],
      subjects: ['408', '数学二', '英语二', '政治']
    }),
    createDates = ref<string[]>([]),
    createHours = ref(4)
  const openCreate = async (kind: typeof createKind.value) => {
    const user = owner.value
    createKind.value = kind
    createError.value = ''
    createVisible.value = true
    if (kind === 'settings' && document.value) {
      createDraft.title = document.value.title
      createDraft.kind = document.value.kind
      createDates.value = document.value.startDate
        ? [document.value.startDate, document.value.endDate]
        : []
      createHours.value = document.value.dailyMinutes / 60
    } else {
      createDraft.title = kind === 'mindmap' ? '我的知识框架' : '我的备考规划'
      createDraft.kind = kind === 'mindmap' ? 'mindmap' : 'plan'
      createDates.value = []
      createHours.value = 4
      if (kind === 'template') {
        try {
          const goal = await fetchHomeCountdown()
          if (
            !disposed &&
            owner.value === user &&
            createVisible.value &&
            createKind.value === 'template' &&
            !createDates.value.length &&
            goal.targetDate >= studyToday()
          )
            createDates.value = [studyToday(), goal.targetDate]
        } catch {
          /* Date remains the user's choice. */
        }
      }
    }
  }
  const submitCreate = async () => {
    if (creating.value) return
    const user = owner.value
    createError.value = ''
    const title = createDraft.title.trim()
    if (!title || Array.from(title).length > 120)
      return void (createError.value = '请输入1—120字名称')
    creating.value = true
    try {
      if (createKind.value === 'settings' && document.value) {
        const next = cloneStudyDoc(document.value)
        Object.assign(next, {
          title,
          kind: createDraft.kind,
          startDate: createDates.value?.[0] || '',
          endDate: createDates.value?.[1] || '',
          dailyMinutes: Math.round((createHours.value || 0) * 60)
        })
        next.nodes.find((n) => n.id === next.rootId)!.title = title
        const error = validateStudyDocument(next)
        if (error) throw new Error(error)
        commit(next)
      } else {
        const value =
          createKind.value === 'template'
            ? createExamTemplate(
                title,
                createDates.value?.[0] || '',
                createDates.value?.[1] || '',
                createDraft.subjects,
                Math.round(createHours.value * 60)
              )
            : newStudyDocument(title, createDraft.kind)
        if (createKind.value !== 'template')
          Object.assign(value, {
            startDate: createDates.value?.[0] || '',
            endDate: createDates.value?.[1] || '',
            dailyMinutes: Math.round((createHours.value || 0) * 60)
          })
        await createFromDocument(value)
      }
      if (!disposed && owner.value === user) createVisible.value = false
    } catch (error) {
      if (!disposed && owner.value === user)
        createError.value = error instanceof Error ? error.message : '创建失败，请重试'
    } finally {
      if (!disposed && owner.value === user) creating.value = false
    }
  }
  const fileInput = ref<HTMLInputElement>(),
    imported = ref<{ document: StudyDoc; warnings: string[] }>(),
    importVisible = ref(false)
  const importFile = async (event: Event) => {
    const user = owner.value
    const input = event.target as HTMLInputElement,
      file = input.files?.[0]
    input.value = ''
    if (!file) return
    if (file.size > 8 * 1024 * 1024) return void ElMessage.warning('导入文件不能超过8MB')
    try {
      const result = await fetchImportStudyPlan(file)
      if (disposed || owner.value !== user) return
      imported.value = result
      importVisible.value = true
    } catch (error) {
      if (!disposed && owner.value === user)
        ElMessage.error(error instanceof Error ? error.message : '导入失败')
    }
  }
  const confirmImport = async () => {
    if (!imported.value || creating.value) return
    const user = owner.value
    creating.value = true
    try {
      await createFromDocument(imported.value.document)
      if (!disposed && owner.value === user) importVisible.value = false
    } catch (error) {
      if (!disposed && owner.value === user) ElMessage.error(String(error))
    } finally {
      if (!disposed && owner.value === user) creating.value = false
    }
  }
  const download = (value: string | Blob, filename: string, mime = 'text/plain;charset=utf-8') => {
    const url = URL.createObjectURL(
      value instanceof Blob ? value : new Blob([value], { type: mime })
    )
    const a = window.document.createElement('a')
    a.href = url
    a.download = filename
    a.click()
    setTimeout(() => URL.revokeObjectURL(url), 10000)
  }
  const exportPNG = async () => {
    if (!document.value) return
    const svg = renderMindmapSVG(document.value),
      match = /width="([\d.]+)" height="([\d.]+)"/.exec(svg)!
    const w = Number(match[1]),
      h = Number(match[2]),
      factor = Math.min(2, 8192 / w, 8192 / h, Math.sqrt(16000000 / (w * h)))
    if (factor < 1) ElMessage.info('导图较大，PNG会按尺寸缩小；需要无损放大请导出SVG')
    const canvas = window.document.createElement('canvas')
    canvas.width = Math.max(1, Math.round(w * factor))
    canvas.height = Math.max(1, Math.round(h * factor))
    const image = new Image(),
      url = URL.createObjectURL(new Blob([svg], { type: 'image/svg+xml' }))
    try {
      await new Promise<void>((resolve, reject) => {
        image.onload = () => resolve()
        image.onerror = reject
        image.src = url
      })
      const ctx = canvas.getContext('2d')!
      ctx.fillStyle = '#fff'
      ctx.fillRect(0, 0, canvas.width, canvas.height)
      ctx.drawImage(image, 0, 0, canvas.width, canvas.height)
      const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/png'))
      if (!blob) throw new Error('图片生成失败')
      download(blob, exportName('png'))
    } finally {
      URL.revokeObjectURL(url)
    }
  }
  const exportName = (ext: string) =>
    `${document.value!.title.replace(/[<>:"/\\|?*]/g, '_').slice(0, 80)}_${Date.now()}.${ext}`
  const projectCommand = async (command: string) => {
    if (!document.value) return
    try {
      if (command === 'settings') return void openCreate('settings')
      if (command === 'copy') return void copyPlan()
      if (command === 'json')
        return download(
          JSON.stringify(document.value, null, 2),
          exportName('json'),
          'application/json'
        )
      if (command === 'markdown')
        return download(exportStudyMarkdown(document.value), exportName('md'))
      if (command === 'freemind')
        return download(exportStudyFreeMind(document.value), exportName('mm'), 'application/xml')
      if (command === 'svg')
        return download(renderMindmapSVG(document.value), exportName('svg'), 'image/svg+xml')
      if (command === 'png') return await exportPNG()
      if (command === 'delete') {
        const id = currentId.value,
          user = owner.value,
          version = revision.value
        await ElMessageBox.confirm(
          `删除“${document.value.title}”？可先导出JSON备份。`,
          '删除规划',
          { confirmButtonText: '删除', cancelButtonText: '保留' }
        )
        if (disposed || owner.value !== user || currentId.value !== id) return
        await fetchDeleteStudyPlan(id, version)
        if (disposed || owner.value !== user) return
        if (currentId.value === id) {
          removeDraft(id)
          document.value = undefined
          currentId.value = 0
          revision.value = 0
          dirty.value = false
          void router.replace({ query: {} })
        }
        await loadPlans()
      }
    } catch (error) {
      if (error instanceof Error) ElMessage.error(error.message)
    }
  }
  const workspaceKey = (event: KeyboardEvent) => {
    if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 's') {
      event.preventDefault()
      void saveDocument()
    }
  }
  const beforeUnload = (event: BeforeUnloadEvent) => {
    if (dirty.value) {
      persistDraft()
      event.preventDefault()
      event.returnValue = ''
    }
  }
  onBeforeRouteLeave(async () => {
    if (!dirty.value || (await saveDocument())) return true
    try {
      await ElMessageBox.confirm('服务器尚未保存成功，草稿已留在本机。仍然离开？', '未保存更改', {
        confirmButtonText: '离开',
        cancelButtonText: '留在此页'
      })
      return true
    } catch {
      return false
    }
  })
  onMounted(async () => {
    window.addEventListener('beforeunload', beforeUnload)
    await loadPlans()
    const id = Number(route.query.project || 0) || plans.value[0]?.id
    if (id) await openPlan(id)
  })
  onBeforeUnmount(() => {
    disposed = true
    requestVersion++
    if (saveTimer) clearTimeout(saveTimer)
    window.removeEventListener('beforeunload', beforeUnload)
    if (dirty.value) persistDraft()
  })
  watch(owner, () => {
    requestVersion++
    if (saveTimer) clearTimeout(saveTimer)
    document.value = undefined
    currentId.value = 0
    revision.value = 0
    dirty.value = false
    saving.value = false
    loading.value = false
    creating.value = false
    listLoading.value = false
    saveError.value = ''
    plans.value = []
    nodeVisible.value = false
    createVisible.value = false
    importVisible.value = false
    imported.value = undefined
    draftCandidate.value = undefined
    void loadPlans()
  })
</script>

<style scoped>
  .study-plans-page {
    padding: 20px;
    color: var(--el-text-color-primary);
  }

  .planning-heading,
  .project-heading,
  .planning-view-tools,
  .node-footer {
    display: flex;
    flex-wrap: wrap;
    gap: 12px;
    align-items: center;
    justify-content: space-between;
  }

  .planning-heading {
    margin-bottom: 18px;
  }

  .planning-heading h1 {
    margin: 0;
    font-size: 24px;
  }

  .planning-heading p {
    margin: 5px 0 0;
    font-size: 13px;
    color: var(--el-text-color-secondary);
  }

  .planning-workspace {
    display: grid;
    grid-template-columns: minmax(180px, 230px) minmax(0, 1fr);
    gap: 16px;
  }

  .planning-projects {
    min-width: 0;
    padding: 14px;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;
  }

  .project-list-heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 8px;
    font-size: 13px;
  }

  .project-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
    max-height: 70vh;
    margin-top: 12px;
    overflow-y: auto;
  }

  .project-item {
    display: grid;
    gap: 5px;
    padding: 12px;
    color: var(--el-text-color-primary);
    text-align: left;
    cursor: pointer;
    background: transparent;
    border: 1px solid transparent;
    border-radius: 6px;
  }

  .project-item.active {
    background: var(--el-color-primary-light-9);
    border-color: var(--el-color-primary-light-5);
  }

  .project-item strong {
    font-size: 13px;
    overflow-wrap: anywhere;
  }

  .project-item span,
  .project-item small {
    font-size: 11px;
    color: var(--el-text-color-secondary);
  }

  .planning-main {
    min-width: 0;
    min-height: 500px;
    overflow: hidden;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;
  }

  .project-heading {
    padding: 18px;
  }

  .project-heading h2 {
    max-width: 650px;
    margin: 0 0 6px;
    font-size: 20px;
    overflow-wrap: anywhere;
  }

  .project-heading span {
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }

  .planning-summary {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    padding: 12px 0;
    margin: 0 18px 12px;
    border-top: 1px solid var(--el-border-color-lighter);
    border-bottom: 1px solid var(--el-border-color-lighter);
  }

  .planning-summary > * {
    display: grid;
    gap: 4px;
    padding: 0 12px;
    color: var(--el-text-color-primary);
    text-align: left;
    background: transparent;
    border: 0;
  }

  .planning-summary small {
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }

  .planning-summary strong {
    font-size: 23px;
    font-weight: 600;
  }

  .planning-summary strong span {
    margin-left: 4px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }

  .planning-summary button {
    cursor: pointer;
  }

  .planning-view-tools {
    padding: 10px 14px;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }

  .planning-list-filter {
    display: flex;
    gap: 10px;
    padding: 12px;
  }

  .planning-list-filter :deep(.el-input) {
    max-width: 320px;
  }

  .planning-list-filter :deep(.el-select) {
    width: 160px;
  }

  .planning-banner,
  .planning-warnings {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    align-items: center;
    padding: 9px 14px;
    margin: 0 14px 10px;
    font-size: 12px;
    background: var(--el-fill-color-light);
    border-radius: 6px;
  }

  .planning-banner.is-error {
    color: var(--el-color-danger);
  }

  .planning-warnings {
    color: var(--el-text-color-secondary);
  }

  .outline-title {
    display: flex;
    gap: 7px;
    align-items: center;
    min-width: 0;
  }

  .outline-fold,
  .outline-name {
    padding: 3px 0;
    color: inherit;
    text-align: left;
    cursor: pointer;
    background: transparent;
    border: 0;
  }

  .outline-name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .outline-fold {
    flex: 0 0 15px;
  }

  .planning-empty {
    display: flex;
    flex-direction: column;
    gap: 12px;
    align-items: center;
    justify-content: center;
    min-height: 480px;
    padding: 24px;
    text-align: center;
  }

  .planning-empty > :deep(.el-icon) {
    font-size: 44px;
    color: var(--el-color-primary);
  }

  .planning-empty h2 {
    margin: 0;
    font-size: 21px;
  }

  .planning-empty p {
    line-height: 1.7;
    color: var(--el-text-color-secondary);
  }

  .planning-footnote {
    padding: 12px 14px;
    margin: 0;
    font-size: 12px;
    line-height: 1.7;
    color: var(--el-text-color-secondary);
  }

  .node-form :deep(.el-select),
  .node-form :deep(.el-date-editor),
  .planning-dialog-body :deep(.el-select),
  .planning-dialog-body :deep(.el-date-editor) {
    width: 100%;
  }

  .node-resource-link {
    display: block;
    margin-top: 6px;
    font-size: 12px;
    color: var(--el-color-primary);
  }

  .planning-dialog-body {
    max-height: calc(100dvh - 240px);
    overflow-y: auto;
  }

  .import-warning {
    margin-top: 10px;
  }

  .planning-file-input {
    display: none;
  }

  /* stylelint-disable-next-line media-feature-range-notation */

  @media (max-width: 900px) {
    .study-plans-page {
      padding: 12px;
    }

    .planning-workspace {
      grid-template-columns: minmax(0, 1fr);
    }

    .planning-projects {
      padding: 10px;
    }

    .project-list {
      flex-direction: row;
      max-height: 120px;
    }

    .project-item {
      flex: 0 0 180px;
      padding: 8px;
    }

    .project-list-heading {
      margin-bottom: 4px;
    }

    .planning-projects > :deep(.el-input) {
      max-width: 320px;
    }

    .planning-summary {
      margin: 0 10px 10px;
    }

    .planning-summary > * {
      padding: 0 8px;
    }

    .planning-summary strong {
      font-size: 20px;
    }

    .project-heading {
      padding: 14px;
    }

    .planning-list-filter {
      flex-wrap: wrap;
    }
  }
</style>
