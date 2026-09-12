<template>
  <div class="grading-rules-page">
    <section class="page-header">
      <div>
        <div class="eyebrow">AI GRADING POLICY</div>
        <h2>阅卷规则管理</h2>
        <p>集中维护自动阅卷标准，系统会按科目、题库、题型、题干关键词与满分自动匹配。</p>
      </div>
      <div class="header-actions">
        <ElButton :loading="loading" @click="loadRules">刷新</ElButton>
        <ElButton type="primary" @click="openCreate">新建规则</ElButton>
      </div>
    </section>

    <section class="summary-grid">
      <div v-for="item in summaries" :key="item.label" class="summary-item">
        <span>{{ item.label }}</span>
        <strong>{{ item.value }}</strong>
        <small>{{ item.hint }}</small>
      </div>
    </section>

    <section class="content-card">
      <div class="toolbar">
        <div class="toolbar-title">
          <h3>规则库</h3>
          <p>多个规则同时命中时，优先级更高、条件更具体的规则优先。</p>
        </div>
        <ElSpace wrap>
          <ElInput
            v-model.trim="keyword"
            clearable
            placeholder="搜索名称、条件或规则内容"
            style="width: 260px"
          />
          <ElSelect v-model="typeFilter" style="width: 140px">
            <ElOption label="全部题型" value="all" />
            <ElOption label="所有题型" value="any" />
            <ElOption label="单选题" value="single" />
            <ElOption label="多选题" value="multi" />
            <ElOption label="判断题" value="judge" />
            <ElOption label="填空题" value="blank" />
            <ElOption label="问答题" value="open" />
          </ElSelect>
          <ElSelect v-model="statusFilter" style="width: 130px">
            <ElOption label="全部状态" value="all" />
            <ElOption label="已启用" value="enabled" />
            <ElOption label="已停用" value="disabled" />
          </ElSelect>
        </ElSpace>
      </div>

      <ElAlert
        class="rule-guide"
        type="info"
        :closable="false"
        show-icon
        title="匹配条件之间是“同时满足”，单个关键词字段内可用 | 或逗号分隔多个候选词；条件留空表示不限制。"
      />

      <ElTable v-loading="loading" :data="filteredRules" row-key="id" class="rule-table">
        <ElTableColumn label="规则" min-width="230">
          <template #default="scope">
            <div class="rule-name-row">
              <strong>{{ scope.row.name }}</strong>
              <ElTag v-if="scope.row.builtIn" size="small" type="info" effect="plain">内置</ElTag>
              <ElTag v-else size="small" effect="plain">自定义</ElTag>
            </div>
            <p class="rule-description">{{ scope.row.description || '暂无说明' }}</p>
          </template>
        </ElTableColumn>
        <ElTableColumn label="匹配范围" min-width="280">
          <template #default="scope">
            <div class="scope-list">
              <span><b>科目</b>{{ scope.row.subjectPattern || '不限' }}</span>
              <span><b>题库</b>{{ scope.row.bankPattern || '不限' }}</span>
              <span><b>题型</b>{{ typeLabel(scope.row.questionType) }}</span>
              <span><b>题干</b>{{ scope.row.questionPattern || '不限' }}</span>
              <span><b>满分</b>{{ scoreRangeLabel(scope.row) }}</span>
            </div>
          </template>
        </ElTableColumn>
        <ElTableColumn prop="priority" label="优先级" width="88" align="center" />
        <ElTableColumn label="评分规则" min-width="320">
          <template #default="scope">
            <div class="instruction" :title="scope.row.instruction">
              {{ scope.row.instruction }}
            </div>
          </template>
        </ElTableColumn>
        <ElTableColumn label="状态" width="90" align="center">
          <template #default="scope">
            <ElTag :type="scope.row.enabled ? 'success' : 'info'" size="small">
              {{ scope.row.enabled ? '已启用' : '已停用' }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn label="操作" width="210" fixed="right">
          <template #default="scope">
            <ElSpace :size="6">
              <ElButton size="small" @click="copyRule(scope.row)">复制</ElButton>
              <template v-if="!scope.row.builtIn">
                <ElButton size="small" type="primary" plain @click="openEdit(scope.row)"
                  >编辑</ElButton
                >
                <ElDropdown trigger="click" @command="handleCommand($event, scope.row)">
                  <ElButton size="small">更多</ElButton>
                  <template #dropdown>
                    <ElDropdownMenu>
                      <ElDropdownItem command="toggle">
                        {{ scope.row.enabled ? '停用规则' : '启用规则' }}
                      </ElDropdownItem>
                      <ElDropdownItem command="delete" divided>删除规则</ElDropdownItem>
                    </ElDropdownMenu>
                  </template>
                </ElDropdown>
              </template>
            </ElSpace>
          </template>
        </ElTableColumn>
      </ElTable>
    </section>

    <ElDialog
      v-model="dialogVisible"
      :title="editingRule ? '编辑阅卷规则' : '新建阅卷规则'"
      width="760px"
      destroy-on-close
    >
      <ElForm ref="formRef" :model="form" :rules="formRules" label-width="102px">
        <ElFormItem label="规则名称" prop="name">
          <ElInput v-model.trim="form.name" maxlength="128" show-word-limit />
        </ElFormItem>
        <ElFormItem label="规则说明">
          <ElInput
            v-model.trim="form.description"
            maxlength="512"
            show-word-limit
            placeholder="说明这条规则解决什么评分场景"
          />
        </ElFormItem>

        <ElDivider content-position="left">自动匹配条件</ElDivider>
        <div class="form-grid">
          <ElFormItem label="科目关键词">
            <ElInput v-model.trim="form.subjectPattern" placeholder="如：数据结构" />
          </ElFormItem>
          <ElFormItem label="题库关键词">
            <ElInput v-model.trim="form.bankPattern" placeholder="如：408|真题" />
          </ElFormItem>
          <ElFormItem label="题型">
            <ElSelect v-model="form.questionType" style="width: 100%">
              <ElOption label="所有题型" value="any" />
              <ElOption label="单选题" value="single" />
              <ElOption label="多选题" value="multi" />
              <ElOption label="判断题" value="judge" />
              <ElOption label="填空题" value="blank" />
              <ElOption label="问答题" value="open" />
            </ElSelect>
          </ElFormItem>
          <ElFormItem label="题干关键词">
            <ElInput v-model.trim="form.questionPattern" placeholder="如：算法|设计|复杂度" />
          </ElFormItem>
          <ElFormItem label="最低满分">
            <ElInputNumber
              v-model="form.minFullScore"
              :min="0"
              :max="1000"
              :precision="2"
              :step="0.5"
              controls-position="right"
              style="width: 100%"
            />
          </ElFormItem>
          <ElFormItem label="最高满分">
            <ElInputNumber
              v-model="form.maxFullScore"
              :min="0"
              :max="1000"
              :precision="2"
              :step="0.5"
              controls-position="right"
              style="width: 100%"
            />
          </ElFormItem>
        </div>
        <p class="score-tip">满分填 0 表示不限制；若只匹配 15 分题，最低和最高都填 15。</p>

        <ElDivider content-position="left">判分指令</ElDivider>
        <ElFormItem label="评分规则" prop="instruction">
          <ElInput
            v-model="form.instruction"
            type="textarea"
            :rows="7"
            maxlength="8000"
            show-word-limit
            placeholder="清晰描述得分档位、扣分点、特殊解法和人工复核条件"
          />
        </ElFormItem>
        <div class="form-grid compact">
          <ElFormItem label="优先级">
            <ElInputNumber
              v-model="form.priority"
              :min="-1000"
              :max="1000"
              controls-position="right"
              style="width: 100%"
            />
          </ElFormItem>
          <ElFormItem label="启用状态">
            <ElSwitch
              v-model="form.enabled"
              inline-prompt
              active-text="启用"
              inactive-text="停用"
            />
          </ElFormItem>
        </div>
      </ElForm>
      <template #footer>
        <ElButton @click="dialogVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="saving" @click="saveRule">保存规则</ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
  import {
    fetchCreateGradingRule,
    fetchDeleteGradingRule,
    fetchGradingRules,
    fetchUpdateGradingRule
  } from '@/api/bigo'
  import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'

  defineOptions({ name: 'BigoAdminGradingRules' })

  type RuleCommand = 'toggle' | 'delete'

  const loading = ref(false)
  const saving = ref(false)
  const rules = ref<Api.Bigo.GradingRule[]>([])
  const keyword = ref('')
  const typeFilter = ref('all')
  const statusFilter = ref('all')
  const dialogVisible = ref(false)
  const editingRule = ref<Api.Bigo.GradingRule>()
  const formRef = ref<FormInstance>()

  const emptyForm = (): Api.Bigo.SaveGradingRulePayload => ({
    name: '',
    description: '',
    subjectPattern: '',
    bankPattern: '',
    questionType: 'any',
    questionPattern: '',
    minFullScore: 0,
    maxFullScore: 0,
    priority: 50,
    instruction: '',
    enabled: true
  })

  const form = reactive<Api.Bigo.SaveGradingRulePayload>(emptyForm())
  const formRules: FormRules = {
    name: [{ required: true, message: '请输入规则名称', trigger: 'blur' }],
    instruction: [{ required: true, message: '请输入评分规则', trigger: 'blur' }]
  }

  const summaries = computed(() => {
    const enabled = rules.value.filter((rule) => rule.enabled).length
    const builtIn = rules.value.filter((rule) => rule.builtIn).length
    return [
      { label: '规则总数', value: rules.value.length, hint: '内置与自定义规则' },
      { label: '已启用', value: enabled, hint: '参与自动匹配' },
      { label: '自定义规则', value: rules.value.length - builtIn, hint: '当前账号维护' },
      { label: '内置默认', value: builtIn, hint: '始终提供评分基线' }
    ]
  })

  const filteredRules = computed(() => {
    const normalized = keyword.value.trim().toLowerCase()
    return rules.value.filter((rule) => {
      if (typeFilter.value !== 'all' && rule.questionType !== typeFilter.value) return false
      if (statusFilter.value === 'enabled' && !rule.enabled) return false
      if (statusFilter.value === 'disabled' && rule.enabled) return false
      if (!normalized) return true
      return [
        rule.name,
        rule.description,
        rule.subjectPattern,
        rule.bankPattern,
        rule.questionPattern,
        rule.instruction
      ].some((value) =>
        String(value || '')
          .toLowerCase()
          .includes(normalized)
      )
    })
  })

  const typeLabel = (type: string): string => {
    return (
      {
        any: '所有题型',
        single: '单选题',
        multi: '多选题',
        judge: '判断题',
        blank: '填空题',
        open: '问答题'
      }[type] || type
    )
  }

  const scoreRangeLabel = (rule: Api.Bigo.GradingRule): string => {
    if (!rule.minFullScore && !rule.maxFullScore) return '不限'
    if (rule.minFullScore && rule.maxFullScore && rule.minFullScore === rule.maxFullScore) {
      return `${rule.minFullScore} 分题`
    }
    if (!rule.maxFullScore) return `≥ ${rule.minFullScore} 分`
    if (!rule.minFullScore) return `≤ ${rule.maxFullScore} 分`
    return `${rule.minFullScore}–${rule.maxFullScore} 分`
  }

  const loadRules = async (): Promise<void> => {
    loading.value = true
    try {
      rules.value = await fetchGradingRules()
    } finally {
      loading.value = false
    }
  }

  const applyForm = (rule?: Api.Bigo.GradingRule): void => {
    Object.assign(form, emptyForm())
    if (!rule) return
    Object.assign(form, {
      name: rule.name,
      description: rule.description || '',
      subjectPattern: rule.subjectPattern || '',
      bankPattern: rule.bankPattern || '',
      questionType: rule.questionType || 'any',
      questionPattern: rule.questionPattern || '',
      minFullScore: rule.minFullScore || 0,
      maxFullScore: rule.maxFullScore || 0,
      priority: rule.priority,
      instruction: rule.instruction,
      enabled: rule.enabled
    })
  }

  const openCreate = (): void => {
    editingRule.value = undefined
    applyForm()
    dialogVisible.value = true
  }

  const openEdit = (rule: Api.Bigo.GradingRule): void => {
    editingRule.value = rule
    applyForm(rule)
    dialogVisible.value = true
  }

  const copyRule = (rule: Api.Bigo.GradingRule): void => {
    editingRule.value = undefined
    applyForm(rule)
    form.name = `${rule.name}（副本）`
    form.enabled = false
    dialogVisible.value = true
  }

  const saveRule = async (): Promise<void> => {
    if (!(await formRef.value?.validate().catch(() => false))) return
    if (form.maxFullScore > 0 && form.minFullScore > form.maxFullScore) {
      ElMessage.warning('最低满分不能大于最高满分')
      return
    }
    saving.value = true
    try {
      if (editingRule.value) {
        await fetchUpdateGradingRule(editingRule.value.id, { ...form })
      } else {
        await fetchCreateGradingRule({ ...form })
      }
      dialogVisible.value = false
      await loadRules()
    } finally {
      saving.value = false
    }
  }

  const toggleRule = async (rule: Api.Bigo.GradingRule): Promise<void> => {
    await fetchUpdateGradingRule(rule.id, {
      name: rule.name,
      description: rule.description || '',
      subjectPattern: rule.subjectPattern || '',
      bankPattern: rule.bankPattern || '',
      questionType: rule.questionType,
      questionPattern: rule.questionPattern || '',
      minFullScore: rule.minFullScore,
      maxFullScore: rule.maxFullScore,
      priority: rule.priority,
      instruction: rule.instruction,
      enabled: !rule.enabled
    })
    await loadRules()
  }

  const deleteRule = async (rule: Api.Bigo.GradingRule): Promise<void> => {
    try {
      await ElMessageBox.confirm(`确认删除规则“${rule.name}”吗？`, '删除阅卷规则', {
        type: 'warning',
        confirmButtonText: '删除',
        cancelButtonText: '取消'
      })
    } catch {
      return
    }
    await fetchDeleteGradingRule(rule.id)
    await loadRules()
  }

  const handleCommand = async (command: RuleCommand, rule: Api.Bigo.GradingRule): Promise<void> => {
    if (command === 'toggle') await toggleRule(rule)
    if (command === 'delete') await deleteRule(rule)
  }

  onMounted(loadRules)
</script>

<style scoped lang="scss">
  .grading-rules-page {
    min-height: 100%;
    padding: 24px;
    background: #f5f7fa;
  }
  .page-header,
  .content-card {
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 12px;
    box-shadow: 0 2px 8px rgba(15, 23, 42, 0.035);
  }
  .page-header {
    display: flex;
    gap: 24px;
    align-items: center;
    justify-content: space-between;
    padding: 26px 28px;
  }
  .eyebrow {
    margin-bottom: 5px;
    font-size: 11px;
    font-weight: 800;
    letter-spacing: 0.12em;
    color: #2563eb;
  }
  .page-header h2,
  .toolbar-title h3 {
    margin: 0;
    color: #111827;
  }
  .page-header h2 {
    font-size: 26px;
  }
  .page-header p,
  .toolbar-title p {
    margin: 7px 0 0;
    font-size: 13px;
    color: #64748b;
  }
  .header-actions {
    display: flex;
    gap: 10px;
  }
  .summary-grid {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 14px;
    margin: 16px 0;
  }
  .summary-item {
    display: flex;
    flex-direction: column;
    min-height: 116px;
    padding: 20px;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 10px;
  }
  .summary-item span,
  .summary-item small {
    font-size: 12px;
    color: #64748b;
  }
  .summary-item strong {
    margin: 9px 0 7px;
    font-size: 28px;
    line-height: 1;
    color: #0f172a;
  }
  .content-card {
    padding: 22px;
  }
  .toolbar {
    display: flex;
    gap: 20px;
    align-items: center;
    justify-content: space-between;
  }
  .toolbar-title h3 {
    font-size: 18px;
  }
  .rule-guide {
    margin: 18px 0;
  }
  .rule-table {
    width: 100%;
  }
  .rule-name-row {
    display: flex;
    gap: 8px;
    align-items: center;
  }
  .rule-name-row strong {
    color: #111827;
  }
  .rule-description {
    margin: 6px 0 0;
    font-size: 12px;
    line-height: 1.6;
    color: #64748b;
  }
  .scope-list {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 6px 12px;
    font-size: 12px;
    color: #475569;
  }
  .scope-list span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .scope-list b {
    display: inline-block;
    min-width: 36px;
    margin-right: 5px;
    font-weight: 600;
    color: #94a3b8;
  }
  .instruction {
    display: -webkit-box;
    overflow: hidden;
    font-size: 13px;
    line-height: 1.65;
    color: #334155;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 3;
  }
  .form-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0 18px;
  }
  .form-grid.compact {
    align-items: center;
  }
  .score-tip {
    margin: -8px 0 16px 102px;
    font-size: 12px;
    color: #94a3b8;
  }
  @media (max-width: 960px) {
    .summary-grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
    .toolbar {
      align-items: flex-start;
      flex-direction: column;
    }
  }
  @media (max-width: 640px) {
    .grading-rules-page {
      padding: 14px;
    }
    .page-header {
      align-items: flex-start;
      flex-direction: column;
    }
    .summary-grid,
    .form-grid {
      grid-template-columns: 1fr;
    }
    .header-actions {
      width: 100%;
    }
    .score-tip {
      margin-left: 0;
    }
  }
</style>
