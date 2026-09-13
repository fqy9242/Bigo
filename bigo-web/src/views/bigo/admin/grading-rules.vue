<template>
  <div class="grading-rules-page">
    <section class="page-header">
      <div>
        <h2>阅卷规则</h2>
        <p>管理 AI 阅卷时使用的评分标准。</p>
      </div>
      <div class="header-actions">
        <ElButton :loading="loading" @click="loadRules">刷新</ElButton>
        <ElButton type="primary" @click="openCreate">新建规则</ElButton>
      </div>
    </section>

    <section class="content-card">
      <div class="toolbar">
        <span class="result-count">共 {{ filteredRules.length }} 条</span>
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

      <ElTable
        v-loading="loading"
        :data="filteredRules"
        row-key="id"
        class="rule-table desktop-rule-table"
      >
        <ElTableColumn label="规则" min-width="230">
          <template #default="scope">
            <div class="rule-name-row">
              <strong>{{ scope.row.name }}</strong>
              <ElTag v-if="scope.row.builtIn" size="small" type="info" effect="plain">默认</ElTag>
              <ElTag v-else size="small" effect="plain">自定义</ElTag>
            </div>
            <p class="rule-description">{{ scope.row.description || '暂无说明' }}</p>
          </template>
        </ElTableColumn>
        <ElTableColumn label="匹配范围" min-width="250">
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
        <ElTableColumn label="评分规则" min-width="280">
          <template #default="scope">
            <div class="instruction" :title="scope.row.instruction">
              {{ scope.row.instruction }}
            </div>
          </template>
        </ElTableColumn>
        <ElTableColumn label="状态" width="82" align="center">
          <template #default="scope">
            <ElSwitch
              :model-value="scope.row.enabled"
              :loading="changingRuleId === scope.row.id"
              aria-label="启用状态"
              @change="toggleRule(scope.row)"
            />
          </template>
        </ElTableColumn>
        <ElTableColumn label="操作" width="188" fixed="right">
          <template #default="scope">
            <div class="row-actions">
              <ElButton link type="primary" @click="openEdit(scope.row)">编辑</ElButton>
              <ElButton link @click="copyRule(scope.row)">复制</ElButton>
              <ElButton link type="danger" @click="deleteRule(scope.row)">删除</ElButton>
            </div>
          </template>
        </ElTableColumn>
      </ElTable>

      <div v-loading="loading" class="mobile-rule-list">
        <ElEmpty v-if="filteredRules.length === 0" description="暂无规则" />
        <article v-for="rule in filteredRules" v-else :key="rule.id" class="mobile-rule-card">
          <header>
            <div>
              <strong>{{ rule.name }}</strong>
              <ElTag size="small" :type="rule.builtIn ? 'info' : 'primary'" effect="plain">
                {{ rule.builtIn ? '默认' : '自定义' }}
              </ElTag>
            </div>
            <ElSwitch
              :model-value="rule.enabled"
              :loading="changingRuleId === rule.id"
              aria-label="启用状态"
              @change="toggleRule(rule)"
            />
          </header>
          <p>{{ rule.description || '暂无说明' }}</p>
          <div class="mobile-rule-meta">
            <span>{{ typeLabel(rule.questionType) }}</span>
            <span>{{ scoreRangeLabel(rule) }}</span>
            <span>优先级 {{ rule.priority }}</span>
          </div>
          <div class="mobile-rule-actions">
            <ElButton size="small" type="primary" plain @click="openEdit(rule)">编辑</ElButton>
            <ElButton size="small" @click="copyRule(rule)">复制</ElButton>
            <ElButton size="small" type="danger" plain @click="deleteRule(rule)">删除</ElButton>
          </div>
        </article>
      </div>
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

  const loading = ref(false)
  const saving = ref(false)
  const changingRuleId = ref<number>()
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
    changingRuleId.value = rule.id
    try {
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
    } finally {
      changingRuleId.value = undefined
    }
  }

  const deleteRule = async (rule: Api.Bigo.GradingRule): Promise<void> => {
    try {
      const detail = rule.builtIn
        ? `删除“${rule.name}”后，该默认规则将停止参与阅卷且不会自动恢复。`
        : `确认删除规则“${rule.name}”吗？`
      await ElMessageBox.confirm(detail, '删除阅卷规则', {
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

  onMounted(loadRules)
</script>

<style scoped lang="scss">
  .grading-rules-page {
    min-height: 100%;
    padding: 20px;
    background: #f6f7f9;
  }

  .page-header,
  .content-card {
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 10px;
  }

  .page-header {
    display: flex;
    gap: 20px;
    align-items: center;
    justify-content: space-between;
    padding: 18px 20px;
    margin-bottom: 12px;

    h2 {
      margin: 0;
      font-size: 22px;
      color: #111827;
    }

    p {
      margin: 4px 0 0;
      font-size: 13px;
      color: #6b7280;
    }
  }

  .header-actions,
  .row-actions {
    display: flex;
    gap: 8px;
  }

  .content-card {
    padding: 16px;
  }

  .toolbar {
    display: flex;
    gap: 16px;
    align-items: center;
    justify-content: space-between;
    padding-bottom: 14px;
  }

  .result-count {
    flex: none;
    font-size: 13px;
    color: #6b7280;
  }

  .rule-table {
    width: 100%;
  }

  .rule-name-row {
    display: flex;
    gap: 8px;
    align-items: center;

    strong {
      color: #111827;
    }
  }

  .rule-description {
    margin: 5px 0 0;
    overflow: hidden;
    font-size: 12px;
    color: #6b7280;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .scope-list {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 5px 10px;
    font-size: 12px;
    color: #4b5563;

    span {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    b {
      display: inline-block;
      min-width: 34px;
      margin-right: 4px;
      font-weight: 500;
      color: #9ca3af;
    }
  }

  .instruction {
    display: -webkit-box;
    overflow: hidden;
    font-size: 13px;
    line-height: 1.55;
    color: #374151;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
  }

  .mobile-rule-list {
    display: none;
  }

  .form-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0 18px;
  }

  .score-tip {
    margin: -8px 0 16px 102px;
    font-size: 12px;
    color: #9ca3af;
  }

  @media (max-width: 768px) {
    .grading-rules-page {
      padding: 12px;
    }

    .page-header {
      align-items: flex-start;
      padding: 16px;

      p {
        display: none;
      }
    }

    .content-card {
      padding: 12px;
    }

    .toolbar {
      align-items: stretch;
      flex-direction: column;

      :deep(.el-space) {
        display: grid;
        grid-template-columns: 1fr 1fr;
        width: 100%;
      }

      :deep(.el-input) {
        grid-column: 1 / -1;
        width: 100% !important;
      }

      :deep(.el-select) {
        width: 100% !important;
      }
    }

    .desktop-rule-table {
      display: none;
    }

    .mobile-rule-list {
      display: grid;
      gap: 10px;
    }

    .mobile-rule-card {
      padding: 14px;
      border: 1px solid #e5e7eb;
      border-radius: 8px;

      header,
      header > div,
      .mobile-rule-actions {
        display: flex;
        gap: 8px;
        align-items: center;
      }

      header {
        justify-content: space-between;

        strong {
          font-size: 14px;
          color: #111827;
        }
      }

      p {
        margin: 8px 0;
        overflow: hidden;
        font-size: 12px;
        color: #6b7280;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
    }

    .mobile-rule-meta {
      display: flex;
      gap: 6px 12px;
      flex-wrap: wrap;
      margin-bottom: 12px;
      font-size: 12px;
      color: #4b5563;
    }

    .mobile-rule-actions {
      :deep(.el-button) {
        flex: 1;
        margin: 0;
      }
    }

    .form-grid {
      grid-template-columns: 1fr;
    }

    .score-tip {
      margin-left: 0;
    }

    :deep(.el-dialog) {
      width: calc(100% - 24px) !important;
    }
  }
</style>
