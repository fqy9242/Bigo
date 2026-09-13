<template>
  <div class="admin-banks p-4">
    <ElCard shadow="never" class="header-card">
      <div class="header-grid">
        <div>
          <h3>题库资产管理</h3>
          <p>支持题库检索、批量删除、结构分析与题目入口跳转。</p>
        </div>
        <ElSpace class="header-actions" wrap>
          <ElButton @click="refresh" :loading="loading">刷新</ElButton>
          <ElButton type="primary" @click="openCreateDialog">新建题库</ElButton>
        </ElSpace>
      </div>
    </ElCard>

    <ElRow :gutter="16" class="mt-4">
      <ElCol :xs="24" :md="8" :lg="6" v-for="item in summaryCards" :key="item.label">
        <ElCard shadow="hover">
          <div class="sum-label">{{ item.label }}</div>
          <div class="sum-value">{{ item.value }}</div>
        </ElCard>
      </ElCol>
    </ElRow>

    <ElCard class="mt-4" shadow="never">
      <ElForm :inline="true" class="filter-form mb-3">
        <ElFormItem label="关键字">
          <ElInput v-model.trim="keyword" placeholder="题库名/描述" clearable style="width: 220px" />
        </ElFormItem>
        <ElFormItem label="进度">
          <ElSelect v-model="progressFilter" style="width: 180px">
            <ElOption label="全部" value="all" />
            <ElOption label="未开始(0%)" value="idle" />
            <ElOption label="学习中(1-99%)" value="in_progress" />
            <ElOption label="已完成(100%)" value="done" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="排序">
          <ElSelect v-model="sortBy" style="width: 180px">
            <ElOption label="更新时间(新到旧)" value="updated_desc" />
            <ElOption label="进度(高到低)" value="progress_desc" />
            <ElOption label="题量(高到低)" value="count_desc" />
          </ElSelect>
        </ElFormItem>
      </ElForm>

      <div class="mb-2">
        <ElSpace>
          <ElButton
            type="danger"
            plain
            :disabled="selectedRows.length === 0"
            @click="batchDelete"
          >
            批量删除 ({{ selectedRows.length }})
          </ElButton>
          <span class="text-xs text-gray-500">仅删除当前账号下题库</span>
        </ElSpace>
      </div>

      <ElTable
        :data="filteredBanks"
        border
        height="520"
        @selection-change="onSelectionChange"
      >
        <ElTableColumn type="selection" width="52" />
        <ElTableColumn label="题库信息" min-width="280">
          <template #default="scope">
            <div class="bank-cell">
              <div class="avatar">{{ scope.row.name?.slice(0, 1) || '?' }}</div>
              <div>
                <div class="name">{{ scope.row.name }}</div>
                <div class="desc">{{ scope.row.description || '暂无描述' }}</div>
                <div class="tag-list">
                  <ElTag v-for="tag in scope.row.tags || []" :key="tag" size="small" type="info">{{ tag }}</ElTag>
                </div>
              </div>
            </div>
          </template>
        </ElTableColumn>

        <ElTableColumn label="进度" width="180">
          <template #default="scope">
            <ElProgress :percentage="scope.row.progress || 0" :stroke-width="12" />
          </template>
        </ElTableColumn>

        <ElTableColumn label="题量" width="120">
          <template #default="scope">{{ scope.row.studiedCount || 0 }}/{{ scope.row.totalCount || 0 }}</template>
        </ElTableColumn>

        <ElTableColumn label="正确率" width="120">
          <template #default="scope">{{ getAccuracy(scope.row.id).toFixed(2) }}%</template>
        </ElTableColumn>

        <ElTableColumn label="更新时间" min-width="170">
          <template #default="scope">{{ formatDateTime(scope.row.updatedAt) }}</template>
        </ElTableColumn>

        <ElTableColumn label="操作" fixed="right" width="340">
          <template #default="scope">
            <ElSpace wrap>
              <ElButton size="small" @click="openDetail(scope.row)">详情</ElButton>
              <ElButton size="small" @click="openEditDialog(scope.row)">编辑</ElButton>
              <ElButton size="small" type="primary" @click="manageQuestions(scope.row.id)">题目管理</ElButton>
              <ElButton size="small" @click="goImport(scope.row.id)">导入</ElButton>
              <ElPopconfirm title="确认删除该题库吗？" @confirm="removeBank(scope.row.id)">
                <template #reference>
                  <ElButton size="small" type="danger" plain>删除</ElButton>
                </template>
              </ElPopconfirm>
            </ElSpace>
          </template>
        </ElTableColumn>
      </ElTable>
    </ElCard>

    <ElDialog v-model="createVisible" :title="bankDialogTitle" width="560px" destroy-on-close>
      <ElForm ref="formRef" :model="createForm" :rules="rules" label-width="90px">
        <ElFormItem label="名称" prop="name">
          <ElInput v-model.trim="createForm.name" maxlength="128" show-word-limit />
        </ElFormItem>
        <ElFormItem label="描述">
          <ElInput v-model.trim="createForm.description" type="textarea" :rows="3" maxlength="512" show-word-limit />
        </ElFormItem>
        <ElFormItem label="标签">
          <ElSelect
            v-model="tagInput"
            style="width: 240px"
            filterable
            allow-create
            default-first-option
            @change="addTag"
          >
            <ElOption v-for="tag in createForm.tags" :key="tag" :label="tag" :value="tag" />
          </ElSelect>
          <ElSpace wrap class="mt-2">
            <ElTag
              v-for="tag in createForm.tags"
              :key="tag"
              closable
              @close="removeTag(tag)"
            >
              {{ tag }}
            </ElTag>
          </ElSpace>
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="createVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="saving" @click="submitBank">{{ bankSubmitText }}</ElButton>
      </template>
    </ElDialog>

    <ElDrawer v-model="detailVisible" size="680px" :title="detailBank?.name || '题库详情'">
      <template v-if="detailBank && detailData">
        <ElDescriptions :column="2" border>
          <ElDescriptionsItem label="题库ID">{{ detailBank.id }}</ElDescriptionsItem>
          <ElDescriptionsItem label="进度">{{ detailBank.progress || 0 }}%</ElDescriptionsItem>
          <ElDescriptionsItem label="已学题数">{{ detailBank.studiedCount || 0 }}</ElDescriptionsItem>
          <ElDescriptionsItem label="题目总数">{{ detailBank.totalCount || 0 }}</ElDescriptionsItem>
          <ElDescriptionsItem label="正确率">{{ getAccuracy(detailBank.id).toFixed(2) }}%</ElDescriptionsItem>
          <ElDescriptionsItem label="更新时间">{{ formatDateTime(detailBank.updatedAt) }}</ElDescriptionsItem>
        </ElDescriptions>

        <ElDivider />

        <h4 class="section-title">章节分布</h4>
        <ElTable :data="chapterStats(detailData.questions || [])" border size="small">
          <ElTableColumn type="index" label="#" width="52" />
          <ElTableColumn prop="chapter" label="章节" min-width="180" />
          <ElTableColumn prop="count" label="题目数" width="100" />
        </ElTable>

        <ElDivider />

        <h4 class="section-title">题目预览（前 10 条）</h4>
        <ElTimeline>
          <ElTimelineItem v-for="item in (detailData.questions || []).slice(0, 10)" :key="item.id" :timestamp="typeLabel(item.type)">
            {{ item.title }}
          </ElTimelineItem>
        </ElTimeline>
      </template>
    </ElDrawer>
  </div>
</template>

<script setup lang="ts">
  import { fetchBankDetail, fetchBankList, fetchCreateBank, fetchDeleteBank, fetchUpdateBank } from '@/api/bigo'
  import { ElMessageBox, type FormInstance, type FormRules } from 'element-plus'

  defineOptions({ name: 'BigoAdminBanks' })

  const router = useRouter()
  const loading = ref(false)
  const saving = ref(false)

  const banks = ref<Api.Bigo.BankItem[]>([])
  const detailMap = reactive<Record<number, Api.Bigo.BankDetail>>({})
  const selectedRows = ref<Api.Bigo.BankItem[]>([])

  const keyword = ref('')
  const progressFilter = ref<'all' | 'idle' | 'in_progress' | 'done'>('all')
  const sortBy = ref<'updated_desc' | 'progress_desc' | 'count_desc'>('updated_desc')

  const createVisible = ref(false)
  const editingBank = ref<Api.Bigo.BankItem | null>(null)
  const formRef = ref<FormInstance>()
  const tagInput = ref('')
  const createForm = reactive({
    name: '',
    description: '',
    tags: [] as string[]
  })

  const detailVisible = ref(false)
  const detailBank = ref<Api.Bigo.BankItem>()
  const detailData = ref<Api.Bigo.BankDetail>()

  const rules = reactive<FormRules>({
    name: [{ required: true, message: '请输入题库名称', trigger: 'blur' }]
  })

  const bankDialogTitle = computed(() => (editingBank.value ? '编辑题库' : '新建题库'))

  const bankSubmitText = computed(() => (editingBank.value ? '保存修改' : '创建'))

  const summaryCards = computed(() => {
    const totalBanks = banks.value.length
    const totalQuestions = banks.value.reduce((sum, item) => sum + (item.totalCount || 0), 0)
    const avgProgress = totalBanks > 0
      ? banks.value.reduce((sum, item) => sum + (item.progress || 0), 0) / totalBanks
      : 0

    const doneCount = banks.value.filter((item) => (item.progress || 0) >= 100).length

    return [
      { label: '题库总数', value: totalBanks },
      { label: '题目总量', value: totalQuestions },
      { label: '平均进度', value: `${avgProgress.toFixed(1)}%` },
      { label: '完成题库', value: doneCount }
    ]
  })

  const filteredBanks = computed(() => {
    let list = [...banks.value]

    const normalizedKeyword = keyword.value.trim().toLowerCase()
    if (normalizedKeyword) {
      list = list.filter((item) => {
        const name = String(item.name || '').toLowerCase()
        const desc = String(item.description || '').toLowerCase()
        return name.includes(normalizedKeyword) || desc.includes(normalizedKeyword)
      })
    }

    if (progressFilter.value === 'idle') {
      list = list.filter((item) => (item.progress || 0) <= 0)
    } else if (progressFilter.value === 'in_progress') {
      list = list.filter((item) => {
        const p = item.progress || 0
        return p > 0 && p < 100
      })
    } else if (progressFilter.value === 'done') {
      list = list.filter((item) => (item.progress || 0) >= 100)
    }

    if (sortBy.value === 'progress_desc') {
      list.sort((a, b) => (b.progress || 0) - (a.progress || 0))
    } else if (sortBy.value === 'count_desc') {
      list.sort((a, b) => (b.totalCount || 0) - (a.totalCount || 0))
    } else {
      list.sort((a, b) => {
        const ta = new Date(a.updatedAt || '').getTime()
        const tb = new Date(b.updatedAt || '').getTime()
        return tb - ta
      })
    }

    return list
  })

  function typeLabel(type: string | undefined): string {
    const normalized = String(type || '').toLowerCase()
    if (normalized.includes('multi')) {
      return '多选题'
    }
    if (normalized.includes('judge') || normalized.includes('true')) {
      return '判断题'
    }
    if (normalized.includes('blank') || normalized.includes('fill')) {
      return '填空题'
    }
    return '单选题'
  }

  function chapterStats(questions: Api.Bigo.QuestionItem[]) {
    const map = new Map<string, number>()
    questions.forEach((item) => {
      const chapter = String(item.chapter || '').trim() || '未分章'
      map.set(chapter, (map.get(chapter) || 0) + 1)
    })

    return Array.from(map.entries())
      .map(([chapter, count]) => ({ chapter, count }))
      .sort((a, b) => b.count - a.count)
  }

  function getAccuracy(bankId: number): number {
    const detail = detailMap[bankId]
    if (!detail?.questions?.length) {
      return 0
    }

    let answered = 0
    let correct = 0
    detail.questions.forEach((item) => {
      if (item.correct === true) {
        answered += 1
        correct += 1
      } else if (item.correct === false) {
        answered += 1
      }
    })

    if (answered === 0) {
      return 0
    }
    return (correct / answered) * 100
  }

  function formatDateTime(value: string | undefined): string {
    if (!value) {
      return '-'
    }
    const time = new Date(value)
    if (Number.isNaN(time.getTime())) {
      return value
    }

    return `${time.getFullYear()}-${String(time.getMonth() + 1).padStart(2, '0')}-${String(time.getDate()).padStart(2, '0')} ${String(time.getHours()).padStart(2, '0')}:${String(time.getMinutes()).padStart(2, '0')}`
  }

  const refresh = async () => {
    loading.value = true
    try {
      const bankList = await fetchBankList('all')
      banks.value = bankList

      const details = await Promise.all(
        bankList.map((item) => fetchBankDetail(item.id))
      )

      Object.keys(detailMap).forEach((key) => {
        delete detailMap[Number(key)]
      })

      details.forEach((item) => {
        detailMap[item.id] = item
      })
    } finally {
      loading.value = false
    }
  }

  const onSelectionChange = (rows: Api.Bigo.BankItem[]) => {
    selectedRows.value = rows
  }

  const openCreateDialog = () => {
    editingBank.value = null
    createForm.name = ''
    createForm.description = ''
    createForm.tags = []
    tagInput.value = ''
    createVisible.value = true
  }

  const openEditDialog = (bank: Api.Bigo.BankItem) => {
    editingBank.value = bank
    createForm.name = bank.name || ''
    createForm.description = bank.description || ''
    createForm.tags = [...(bank.tags || [])]
    tagInput.value = ''
    createVisible.value = true
  }

  const addTag = (value: string) => {
    const normalized = String(value || '').trim()
    if (!normalized) {
      return
    }
    if (!createForm.tags.includes(normalized)) {
      createForm.tags.push(normalized)
    }
    tagInput.value = ''
  }

  const removeTag = (tag: string) => {
    createForm.tags = createForm.tags.filter((item) => item !== tag)
  }

  const submitBank = async () => {
    if (!formRef.value) {
      return
    }
    await formRef.value.validate()

    saving.value = true
    try {
      if (editingBank.value) {
        await fetchUpdateBank(editingBank.value.id, {
          name: createForm.name,
          subjectId: editingBank.value.subjectId,
          categoryId: editingBank.value.categoryId,
          description: createForm.description,
          tags: createForm.tags
        })
      } else {
        await fetchCreateBank({
          name: createForm.name,
          description: createForm.description,
          tags: createForm.tags
        })
      }
      createVisible.value = false
      editingBank.value = null
      await refresh()
    } finally {
      saving.value = false
    }
  }

  const removeBank = async (bankId: number) => {
    await fetchDeleteBank(bankId)
    await refresh()
  }

  const batchDelete = async () => {
    if (selectedRows.value.length === 0) {
      return
    }

    await ElMessageBox.confirm(
      `确认删除选中的 ${selectedRows.value.length} 个题库吗？此操作不可恢复。`,
      '批量删除',
      {
        type: 'warning'
      }
    )

    for (const row of selectedRows.value) {
      await fetchDeleteBank(row.id)
    }

    selectedRows.value = []
    await refresh()
  }

  const openDetail = async (bank: Api.Bigo.BankItem) => {
    detailBank.value = bank
    detailData.value = detailMap[bank.id] || (await fetchBankDetail(bank.id))
    detailVisible.value = true
  }

  const manageQuestions = (bankId: number) => {
    router.push({
      name: 'AdminQuestions',
      query: {
        bankId: String(bankId)
      }
    })
  }

  const goImport = (bankId: number) => {
    router.push({
      name: 'AdminQuestions',
      query: {
        bankId: String(bankId),
        import: '1'
      }
    })
  }

  onMounted(() => {
    refresh()
  })
</script>

<style scoped>
  .admin-banks {
    background: linear-gradient(180deg, #f8faff 0%, #f9fcff 100%);
  }

  .header-card {
    border-radius: 12px;
    border: 1px solid #dce6ff;
  }

  .header-grid {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
  }

  .header-grid h3 {
    font-size: 22px;
    margin-bottom: 4px;
    color: #111827;
  }

  .header-grid p {
    color: #64748b;
  }

  .sum-label {
    font-size: 12px;
    color: #64748b;
  }

  .sum-value {
    margin-top: 8px;
    font-size: 28px;
    font-weight: 700;
    color: #0f172a;
  }

  .bank-cell {
    display: flex;
    gap: 10px;
    align-items: flex-start;
  }

  .bank-cell .avatar {
    width: 34px;
    height: 34px;
    line-height: 34px;
    text-align: center;
    border-radius: 8px;
    background: #dbeafe;
    color: #1d4ed8;
    font-weight: 700;
    flex-shrink: 0;
  }

  .bank-cell .name {
    font-weight: 600;
    color: #111827;
  }

  .bank-cell .desc {
    margin-top: 2px;
    font-size: 12px;
    color: #6b7280;
  }

  .tag-list {
    margin-top: 6px;
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .section-title {
    font-size: 15px;
    font-weight: 700;
    margin-bottom: 10px;
    color: #1f2937;
  }

  @media (max-width: 768px) {
    .header-grid {
      flex-direction: column;
      align-items: flex-start;
    }
  }
</style>

