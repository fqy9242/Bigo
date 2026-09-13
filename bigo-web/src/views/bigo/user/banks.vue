<template>
  <div class="bank-page">
    <section class="bank-overview">
      <div class="overview-title">
        <div class="overview-kicker">
          <ElIcon><Collection /></ElIcon>
          <span>{{ publicMode ? '公开资料库' : '学习资料库' }}</span>
        </div>
        <h1>{{ publicMode ? '公开题库' : '我的题库' }}</h1>
        <p>{{ overviewText }}</p>
      </div>

      <div class="overview-stats" aria-label="题库概览">
        <div class="overview-stat">
          <ElIcon class="stat-mark"><Collection /></ElIcon>
          <span>科目</span>
          <strong>{{ subjectTree.length }}</strong>
        </div>
        <div class="overview-stat">
          <ElIcon class="stat-mark"><FolderOpened /></ElIcon>
          <span>章节</span>
          <strong>{{ totalCategoryCount }}</strong>
        </div>
        <div class="overview-stat">
          <ElIcon class="stat-mark"><Files /></ElIcon>
          <span>题库</span>
          <strong>{{ totalBankCount }}</strong>
        </div>
        <div class="overview-stat">
          <ElIcon class="stat-mark"><TrendCharts /></ElIcon>
          <span>平均进度</span>
          <strong>{{ averageProgress }}%</strong>
        </div>
      </div>
    </section>

    <section class="bank-main">
      <div class="bank-main-header">
        <div class="path-area">
          <ElBreadcrumb separator="/" class="bank-breadcrumb">
            <ElBreadcrumbItem>
              <a href="javascript:void(0)" @click="goToLevel('subject')">
                {{ publicMode ? '公开题库' : '我的题库' }}
              </a>
            </ElBreadcrumbItem>
            <ElBreadcrumbItem v-if="currentSubject">
              <a href="javascript:void(0)" @click="goToLevel('category')">
                {{ currentSubject.name }}
              </a>
            </ElBreadcrumbItem>
            <ElBreadcrumbItem v-if="currentCategory">
              {{ currentCategory.name }}
            </ElBreadcrumbItem>
          </ElBreadcrumb>

          <div class="level-title-row">
            <ElIcon class="level-icon">
              <component :is="levelIconComponent" />
            </ElIcon>
            <div class="level-title-copy">
              <h2>{{ contentTitle }}</h2>
              <p>{{ contentSubtitle }}</p>
            </div>
          </div>
        </div>

        <div class="header-actions">
          <ElButton size="large" @click="openQuestionSearch">
            <ElIcon><Search /></ElIcon>
            搜索题目
          </ElButton>

          <ElButton size="large" @click="togglePublicMode">
            <ElIcon><Collection /></ElIcon>
            {{ publicMode ? '返回我的题库' : '公开题库' }}
          </ElButton>

          <div v-if="viewLevel === 'bank'" class="filter-tabs">
            <button
              v-for="option in statusFilters"
              :key="option.value"
              type="button"
              :class="{ active: filter === option.value }"
              @click="filter = option.value"
            >
              {{ option.label }}
            </button>
          </div>

          <ElButton
            v-if="!publicMode"
            type="primary"
            size="large"
            class="primary-page-action"
            @click="openPrimaryAction"
          >
            <ElIcon>
              <component :is="primaryActionIconComponent" />
            </ElIcon>
            {{ primaryActionText }}
          </ElButton>
        </div>
      </div>

      <div v-if="viewLevel === 'subject'" class="collection-grid">
        <article
          v-for="sub in subjectTree"
          :key="sub.id"
          class="collection-card is-subject"
          role="button"
          tabindex="0"
          @click="selectSubject(sub)"
          @keydown.enter.prevent="selectSubject(sub)"
        >
          <ElIcon class="collection-icon"><Collection /></ElIcon>
          <span class="collection-body">
            <span class="collection-name">{{ sub.name }}</span>
            <span class="collection-desc">
              {{ subjectBankCount(sub) }} 个题库 · {{ subjectQuestionCount(sub) }} 道题
            </span>
          </span>
          <span class="collection-count">{{ sub.children.length }} 章节</span>
          <span class="collection-actions subject-actions">
            <button
              type="button"
              class="category-icon-action is-danger"
              title="删除科目"
              aria-label="删除科目"
              @click.stop="removeSubject(sub)"
            >
              <ElIcon><Delete /></ElIcon>
            </button>
            <ElIcon class="collection-arrow"><ArrowRight /></ElIcon>
          </span>
        </article>

        <ElEmpty
          v-if="subjectTree.length === 0"
          class="empty-state"
          :image-size="120"
          description="暂无科目"
        >
          <ElButton type="primary" @click="openCreateSubject">添加科目</ElButton>
        </ElEmpty>
      </div>

      <div v-else-if="viewLevel === 'category'" class="collection-grid">
        <article
          v-for="cat in currentSubject?.children || []"
          :key="cat.id"
          class="collection-card is-category"
          role="button"
          tabindex="0"
          @click="selectCategory(cat)"
          @keydown.enter.prevent="selectCategory(cat)"
        >
          <ElIcon class="collection-icon"><FolderOpened /></ElIcon>
          <span class="collection-body">
            <span class="collection-name" :title="cat.name || '未命名章节'">{{
              cat.name || '未命名章节'
            }}</span>
            <span class="collection-desc"
              >{{ categoryQuestionCount(cat) }} 道题 · {{ cat.banks.length }} 题库</span
            >
          </span>
          <span class="collection-actions">
            <button
              type="button"
              class="category-icon-action"
              title="改名"
              aria-label="改名章节"
              @click.stop="openEditCategory(cat)"
            >
              <ElIcon><EditPen /></ElIcon>
            </button>
            <ElPopconfirm :title="categoryDeleteTitle(cat)" @confirm="removeCategory(cat.id)">
              <template #reference>
                <button
                  type="button"
                  class="category-icon-action is-danger"
                  title="删除"
                  aria-label="删除章节"
                  @click.stop
                >
                  <ElIcon><Delete /></ElIcon>
                </button>
              </template>
            </ElPopconfirm>
          </span>
        </article>

        <ElEmpty
          v-if="(currentSubject?.children.length || 0) === 0"
          class="empty-state"
          :image-size="120"
          description="暂无章节"
        >
          <ElButton type="primary" @click="openPrimaryAction">添加章节</ElButton>
        </ElEmpty>
      </div>

      <div v-else-if="viewLevel === 'bank'" class="bank-level">
        <div class="bank-level-meta">
          <div>
            <span>当前章节</span>
            <strong>{{ currentCategory?.name || '-' }}</strong>
          </div>
          <div>
            <span>筛选结果</span>
            <strong>{{ displayBanks.length }} 个题库</strong>
          </div>
          <div>
            <span>题目总量</span>
            <strong>{{ currentCategoryQuestionCount }} 道</strong>
          </div>
        </div>

        <div v-if="displayBanks.length > 0" class="study-bank-grid">
          <article v-for="bank in displayBanks" :key="bank.id" class="study-bank-card">
            <div class="study-card-top">
              <ElIcon class="bank-avatar"><Notebook /></ElIcon>
              <div class="study-card-title">
                <h3 :title="bank.name">{{ bank.name }}</h3>
                <p>{{ bank.description || '暂无描述' }}</p>
              </div>
              <ElTag size="small" :type="bankStatusType(bank)" effect="light" round>
                {{ bankStatusLabel(bank) }}
              </ElTag>
              <ElTag v-if="bank.isPublic" size="small" type="success" effect="light" round>
                公开
              </ElTag>
            </div>

            <div v-if="bank.tags?.length" class="bank-tags">
              <ElTag v-for="tag in bank.tags.slice(0, 4)" :key="tag" size="small" effect="plain">
                {{ tag }}
              </ElTag>
            </div>

            <div class="progress-block">
              <div class="progress-text">
                <span>完成进度</span>
                <strong>{{ normalizedProgress(bank) }}%</strong>
              </div>
              <ElProgress
                :percentage="normalizedProgress(bank)"
                :stroke-width="9"
                :show-text="false"
                :color="progressColor"
              />
            </div>

            <div class="study-card-metrics">
              <div>
                <span>已学</span>
                <strong>{{ bank.studiedCount || 0 }}</strong>
              </div>
              <div>
                <span>题量</span>
                <strong>{{ bank.totalCount || 0 }}</strong>
              </div>
              <div>
                <span>章节</span>
                <strong :title="bank.categoryName">{{ bank.categoryName || '-' }}</strong>
              </div>
            </div>

            <div class="bank-actions">
              <ElButton type="primary" @click="goPractice(bank.id, 'sequential')">
                <ElIcon><VideoPlay /></ElIcon>
                顺序练习
              </ElButton>
              <ElButton @click="goPractice(bank.id, 'random')">
                <ElIcon><RefreshRight /></ElIcon>
                随机练习
              </ElButton>
            </div>

            <div v-if="bank.isOwner !== false" class="bank-secondary-actions">
              <ElButton link type="primary" @click="openEditBank(bank)">
                <ElIcon><EditPen /></ElIcon>
                编辑
              </ElButton>
              <ElButton link type="primary" @click="goImport(bank.id)">
                <ElIcon><Upload /></ElIcon>
                导入
              </ElButton>
              <ElButton link type="primary" @click="goAdminQuestions(bank.id)">
                <ElIcon><Setting /></ElIcon>
                管理
              </ElButton>
              <ElPopconfirm title="确认删除该题库吗？" @confirm="removeBank(bank.id)">
                <template #reference>
                  <ElButton link type="danger">
                    <ElIcon><Delete /></ElIcon>
                    删除
                  </ElButton>
                </template>
              </ElPopconfirm>
            </div>
          </article>
        </div>

        <ElEmpty v-else class="empty-state" :image-size="120" description="当前筛选下暂无题库">
          <ElButton v-if="!publicMode" type="primary" @click="openCreateBank">新建题库</ElButton>
        </ElEmpty>
      </div>
    </section>

    <ElDialog v-model="subjectVisible" title="新建科目" width="420px" destroy-on-close>
      <ElForm ref="subjectFormRef" :model="subjectForm" :rules="subjectRules" label-width="80px">
        <ElFormItem label="科目名称" prop="name">
          <ElInput v-model.trim="subjectForm.name" maxlength="128" placeholder="例如：计算机基础" />
        </ElFormItem>
        <ElFormItem label="描述" prop="description">
          <ElInput
            v-model.trim="subjectForm.description"
            type="textarea"
            :rows="3"
            placeholder="可选，补充科目说明"
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="subjectVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="saving" @click="submitSubject">确定</ElButton>
      </template>
    </ElDialog>

    <ElDialog v-model="categoryVisible" :title="categoryDialogTitle" width="420px" destroy-on-close>
      <ElForm ref="categoryFormRef" :model="categoryForm" :rules="categoryRules" label-width="80px">
        <ElFormItem label="章节名称" prop="name">
          <ElInput
            v-model.trim="categoryForm.name"
            maxlength="128"
            placeholder="例如：第一章 基础知识"
          />
        </ElFormItem>
        <ElFormItem label="描述" prop="description">
          <ElInput
            v-model.trim="categoryForm.description"
            type="textarea"
            :rows="3"
            placeholder="可选，补充章节说明"
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="categoryVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="saving" @click="submitCategory">{{
          categorySubmitText
        }}</ElButton>
      </template>
    </ElDialog>

    <ElDialog v-model="createVisible" :title="bankDialogTitle" width="540px" destroy-on-close>
      <ElForm ref="formRef" :model="createForm" :rules="rules" label-width="90px">
        <ElFormItem label="名称" prop="name">
          <ElInput
            v-model.trim="createForm.name"
            maxlength="128"
            show-word-limit
            placeholder="请输入题库名称"
          />
        </ElFormItem>
        <ElFormItem label="描述" prop="description">
          <ElInput
            v-model.trim="createForm.description"
            type="textarea"
            :rows="3"
            maxlength="512"
            show-word-limit
            placeholder="可选，补充题库说明"
          />
        </ElFormItem>
        <ElFormItem label="标签">
          <div class="tag-editor">
            <ElSelect
              v-model="tagInput"
              class="tag-select"
              filterable
              allow-create
              default-first-option
              placeholder="输入后回车添加标签"
              @change="addTag"
            >
              <ElOption v-for="item in createForm.tags" :key="item" :label="item" :value="item" />
            </ElSelect>
            <ElSpace v-if="createForm.tags.length" wrap class="tag-list">
              <ElTag v-for="tag in createForm.tags" :key="tag" closable @close="removeTag(tag)">
                {{ tag }}
              </ElTag>
            </ElSpace>
          </div>
        </ElFormItem>
        <ElFormItem label="公开题库">
          <ElSwitch
            v-model="createForm.isPublic"
            active-text="所有登录用户可练习"
            inactive-text="仅自己可见"
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="createVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="saving" @click="submitBank">{{
          bankSubmitText
        }}</ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
  import {
    fetchBankList,
    fetchSubjectList,
    fetchCreateSubject,
    fetchDeleteSubject,
    fetchCreateCategory,
    fetchUpdateCategory,
    fetchDeleteCategory,
    fetchCreateBank,
    fetchUpdateBank,
    fetchDeleteBank
  } from '@/api/bigo'
  import type { FormInstance, FormRules } from 'element-plus'
  import {
    ArrowRight,
    CirclePlus,
    Collection,
    Delete,
    EditPen,
    Files,
    FolderOpened,
    Notebook,
    Plus,
    RefreshRight,
    Search,
    Setting,
    TrendCharts,
    Upload,
    VideoPlay
  } from '@element-plus/icons-vue'
  import { useRouter } from 'vue-router'
  import { ref, reactive, onMounted, computed } from 'vue'

  defineOptions({ name: 'BigoUserBanks' })

  type ViewLevel = 'subject' | 'category' | 'bank'
  type FilterValue = 'all' | 'in_progress' | 'completed'

  interface BankRecord extends Api.Bigo.BankItem {
    subjectId?: number
    categoryId?: number
    subjectName?: string
    categoryName?: string
  }

  interface CategoryNode {
    id: number
    name: string
    description?: string
    type: 'category'
    subjectId: number
    banks: BankRecord[]
  }

  interface SubjectNode {
    id: number
    name: string
    description?: string
    type: 'subject'
    children: CategoryNode[]
  }

  const router = useRouter()

  function openQuestionSearch(): void {
    router.push({ name: 'UserQuestionSearch' })
  }

  const viewLevel = ref<ViewLevel>('subject')
  const publicMode = ref(false)
  const subjectTree = ref<SubjectNode[]>([])
  const allBanks = ref<BankRecord[]>([])
  const currentSubject = ref<SubjectNode | null>(null)
  const currentCategory = ref<CategoryNode | null>(null)

  const filter = ref<FilterValue>('all')
  const saving = ref(false)

  const subjectVisible = ref(false)
  const categoryVisible = ref(false)
  const createVisible = ref(false)
  const editingCategory = ref<CategoryNode | null>(null)
  const editingBank = ref<BankRecord | null>(null)

  const subjectFormRef = ref<FormInstance>()
  const subjectForm = reactive({ name: '', description: '' })
  const subjectRules = reactive<FormRules>({
    name: [{ required: true, message: '请输入科目名称', trigger: 'blur' }]
  })

  const categoryFormRef = ref<FormInstance>()
  const categoryForm = reactive({ subjectId: 0, name: '', description: '' })
  const categoryRules = reactive<FormRules>({
    name: [{ required: true, message: '请输入章节名称', trigger: 'blur' }]
  })

  const formRef = ref<FormInstance>()
  const tagInput = ref('')
  const createForm = reactive({
    name: '',
    description: '',
    tags: [] as string[],
    isPublic: false
  })
  const rules = reactive<FormRules>({
    name: [{ required: true, message: '请输入题库名称', trigger: 'blur' }]
  })

  const categoryDialogTitle = computed(() => (editingCategory.value ? '编辑章节' : '新建章节'))
  const categorySubmitText = computed(() => (editingCategory.value ? '保存' : '确定'))

  const statusFilters: Array<{ label: string; value: FilterValue }> = [
    { label: '全部', value: 'all' },
    { label: '进行中', value: 'in_progress' },
    { label: '已完成', value: 'completed' }
  ]

  const totalCategoryCount = computed(() => {
    return subjectTree.value.reduce((total, subject) => total + subject.children.length, 0)
  })

  const totalBankCount = computed(() => allBanks.value.length)

  const totalQuestionCount = computed(() => {
    return allBanks.value.reduce((total, bank) => total + Number(bank.totalCount || 0), 0)
  })

  const averageProgress = computed(() => {
    if (totalBankCount.value === 0) {
      return 0
    }
    const totalProgress = allBanks.value.reduce(
      (total, bank) => total + normalizedProgress(bank),
      0
    )
    return Math.round(totalProgress / totalBankCount.value)
  })

  const overviewText = computed(() => {
    if (publicMode.value) {
      return totalBankCount.value === 0
        ? '这里会展示所有用户共享出来的题库。'
        : `${totalBankCount.value} 个公开题库，累计 ${totalQuestionCount.value} 道题。`
    }
    if (totalBankCount.value === 0) {
      return '从科目开始建立你的学习结构。'
    }
    return `${totalBankCount.value} 个题库，累计 ${totalQuestionCount.value} 道题。`
  })

  const contentTitle = computed(() => {
    if (publicMode.value) {
      return '公开题库'
    }
    if (viewLevel.value === 'subject') {
      return '科目'
    }
    if (viewLevel.value === 'category') {
      return currentSubject.value?.name || '章节'
    }
    return currentCategory.value?.name || '题库'
  })

  const contentSubtitle = computed(() => {
    if (publicMode.value) {
      return `${displayBanks.value.length} 个公开题库 · ${totalQuestionCount.value} 道题`
    }
    if (viewLevel.value === 'subject') {
      return `${totalCategoryCount.value} 个章节 · ${totalBankCount.value} 个题库`
    }
    if (viewLevel.value === 'category') {
      const count = currentSubject.value?.children.length || 0
      return `${count} 个章节 · ${currentSubjectBankCount.value} 个题库`
    }
    return `${displayBanks.value.length} 个题库 · ${currentCategoryQuestionCount.value} 道题`
  })

  const levelIconComponent = computed(() => {
    if (viewLevel.value === 'subject') {
      return Collection
    }
    if (viewLevel.value === 'category') {
      return FolderOpened
    }
    return Notebook
  })

  const primaryActionText = computed(() => {
    if (publicMode.value) {
      return '返回我的题库'
    }
    if (viewLevel.value === 'subject') {
      return '添加科目'
    }
    if (viewLevel.value === 'category') {
      return '添加章节'
    }
    return '新建题库'
  })

  const primaryActionIconComponent = computed(() => {
    if (viewLevel.value === 'bank') {
      return CirclePlus
    }
    return Plus
  })

  const bankDialogTitle = computed(() => (editingBank.value ? '编辑题库' : '新建题库'))

  const bankSubmitText = computed(() => (editingBank.value ? '保存修改' : '创建'))

  const currentSubjectBankCount = computed(() => {
    if (!currentSubject.value) {
      return 0
    }
    return subjectBankCount(currentSubject.value)
  })

  const currentCategoryQuestionCount = computed(() => {
    if (publicMode.value) {
      return totalQuestionCount.value
    }
    if (!currentCategory.value) {
      return 0
    }
    return categoryQuestionCount(currentCategory.value)
  })

  const currentCategoryBanks = computed(() => {
    if (publicMode.value) {
      return allBanks.value
    }
    if (!currentCategory.value) {
      return allBanks.value
    }
    return allBanks.value.filter((bank) => bank.categoryId === currentCategory.value?.id)
  })

  const displayBanks = computed(() => {
    let list = currentCategoryBanks.value
    if (filter.value === 'in_progress') {
      list = list.filter((bank) => normalizedProgress(bank) > 0 && normalizedProgress(bank) < 100)
    } else if (filter.value === 'completed') {
      list = list.filter((bank) => normalizedProgress(bank) === 100)
    }
    return list
  })

  const normalizedProgress = (bank: BankRecord) => {
    const value = Math.round(Number(bank.progress || 0))
    return Math.min(100, Math.max(0, value))
  }

  const subjectBankCount = (subject: SubjectNode) => {
    return subject.children.reduce((total, category) => total + category.banks.length, 0)
  }

  const subjectQuestionCount = (subject: SubjectNode) => {
    return subject.children.reduce((total, category) => total + categoryQuestionCount(category), 0)
  }

  const categoryQuestionCount = (category: CategoryNode) => {
    return category.banks.reduce((total, bank) => total + Number(bank.totalCount || 0), 0)
  }

  const bankStatusLabel = (bank: BankRecord) => {
    const progress = normalizedProgress(bank)
    if (progress >= 100) {
      return '已完成'
    }
    if (progress > 0) {
      return '进行中'
    }
    return '未开始'
  }

  const bankStatusType = (bank: BankRecord): 'success' | 'warning' | 'info' => {
    const progress = normalizedProgress(bank)
    if (progress >= 100) {
      return 'success'
    }
    if (progress > 0) {
      return 'warning'
    }
    return 'info'
  }

  const progressColor = (percentage: number) => {
    if (percentage >= 100) {
      return '#16a34a'
    }
    if (percentage > 0) {
      return '#2563eb'
    }
    return '#94a3b8'
  }

  const loadData = async () => {
    publicMode.value = false
    const res = await fetchSubjectList()

    const banksExtract: BankRecord[] = []
    const tree = res.map((sub: any): SubjectNode => {
      const children = (sub.categories || []).map((cat: any): CategoryNode => {
        const banks = (cat.banks || []).map((bank: any): BankRecord => {
          const normalizedBank = {
            ...bank,
            subjectId: sub.id,
            categoryId: cat.id,
            subjectName: sub.name,
            categoryName: cat.name
          }
          banksExtract.push(normalizedBank)
          return normalizedBank
        })

        return {
          id: cat.id,
          name: cat.name,
          description: cat.description,
          type: 'category',
          subjectId: sub.id,
          banks
        }
      })

      return {
        id: sub.id,
        name: sub.name,
        description: sub.description,
        type: 'subject',
        children
      }
    })

    subjectTree.value = tree
    allBanks.value = banksExtract

    if (currentSubject.value) {
      const updatedSub = tree.find((subject) => subject.id === currentSubject.value?.id)
      if (updatedSub) {
        currentSubject.value = updatedSub
        if (currentCategory.value) {
          const updatedCat = updatedSub.children.find(
            (category) => category.id === currentCategory.value?.id
          )
          currentCategory.value = updatedCat || null
          if (!updatedCat) {
            viewLevel.value = 'category'
          }
        }
      } else {
        currentSubject.value = null
        currentCategory.value = null
        viewLevel.value = 'subject'
      }
    }
  }

  const loadPublicBanks = async () => {
    const list = await fetchBankList('public')
    allBanks.value = list.map(
      (bank): BankRecord => ({
        ...bank,
        subjectId: bank.subjectId || 0,
        categoryId: bank.categoryId || 0,
        subjectName: bank.subjectName || '',
        categoryName: bank.categoryName || ''
      })
    )
    subjectTree.value = []
    currentSubject.value = null
    currentCategory.value = null
    publicMode.value = true
    viewLevel.value = 'bank'
  }

  const togglePublicMode = async () => {
    if (publicMode.value) {
      await loadData()
      return
    }
    await loadPublicBanks()
  }

  const selectSubject = (subject: SubjectNode) => {
    currentSubject.value = subject
    currentCategory.value = null
    viewLevel.value = 'category'
  }

  const selectCategory = (category: CategoryNode) => {
    currentCategory.value = category
    viewLevel.value = 'bank'
  }

  const goToLevel = (level: 'subject' | 'category') => {
    if (publicMode.value) {
      return
    }
    if (level === 'subject') {
      currentSubject.value = null
      currentCategory.value = null
      viewLevel.value = 'subject'
    } else if (level === 'category' && currentSubject.value) {
      currentCategory.value = null
      viewLevel.value = 'category'
    }
  }

  const openPrimaryAction = () => {
    if (publicMode.value) {
      loadData()
      return
    }
    if (viewLevel.value === 'subject') {
      openCreateSubject()
      return
    }
    if (viewLevel.value === 'category' && currentSubject.value) {
      openCreateCategory(currentSubject.value.id)
      return
    }
    if (viewLevel.value === 'bank') {
      openCreateBank()
    }
  }

  const openCreateSubject = () => {
    subjectForm.name = ''
    subjectForm.description = ''
    subjectVisible.value = true
  }

  const submitSubject = async () => {
    if (!subjectFormRef.value) return
    await subjectFormRef.value.validate()
    saving.value = true
    try {
      await fetchCreateSubject({ ...subjectForm })
      subjectVisible.value = false
      await loadData()
    } finally {
      saving.value = false
    }
  }

  const openCreateCategory = (subjectId: number) => {
    editingCategory.value = null
    categoryForm.subjectId = subjectId
    categoryForm.name = ''
    categoryForm.description = ''
    categoryVisible.value = true
  }

  const openEditCategory = (category: CategoryNode) => {
    editingCategory.value = category
    categoryForm.subjectId = category.subjectId
    categoryForm.name = category.name || ''
    categoryForm.description = category.description || ''
    categoryVisible.value = true
  }

  const submitCategory = async () => {
    if (!categoryFormRef.value) return
    await categoryFormRef.value.validate()
    saving.value = true
    try {
      if (editingCategory.value) {
        await fetchUpdateCategory(editingCategory.value.id, {
          name: categoryForm.name,
          description: categoryForm.description
        })
      } else {
        await fetchCreateCategory({ ...categoryForm })
      }
      categoryVisible.value = false
      editingCategory.value = null
      await loadData()
    } finally {
      saving.value = false
    }
  }

  const removeSubject = async (subject: SubjectNode) => {
    const categoryCount = subject.children.length
    const bankCount = subjectBankCount(subject)
    if (categoryCount > 0 || bankCount > 0) {
      ElMessage.warning(
        `“${subject.name}”下仍有 ${categoryCount} 个章节、${bankCount} 个题库，请先清空后再删除科目`
      )
      return
    }

    await ElMessageBox.confirm(`确认删除科目“${subject.name}”吗？`, '删除科目', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消'
    })
    await fetchDeleteSubject(subject.id)
    await loadData()
  }

  const categoryDeleteTitle = (category: CategoryNode) => {
    if (category.banks.length === 0) {
      return '确认删除该章节吗？'
    }
    return `确认删除该章节及其 ${category.banks.length} 个题库吗？`
  }

  const removeCategory = async (categoryId: number) => {
    await fetchDeleteCategory(categoryId)
    await loadData()
  }

  const openCreateBank = () => {
    editingBank.value = null
    createForm.name = ''
    createForm.description = ''
    createForm.tags = []
    createForm.isPublic = false
    tagInput.value = ''
    createVisible.value = true
  }

  const openEditBank = (bank: BankRecord) => {
    editingBank.value = bank
    createForm.name = bank.name || ''
    createForm.description = bank.description || ''
    createForm.tags = [...(bank.tags || [])]
    createForm.isPublic = Boolean(bank.isPublic)
    tagInput.value = ''
    createVisible.value = true
  }

  const submitBank = async () => {
    if (!formRef.value) return
    await formRef.value.validate()
    saving.value = true
    try {
      if (editingBank.value) {
        await fetchUpdateBank(editingBank.value.id, {
          name: createForm.name,
          subjectId: editingBank.value.subjectId,
          categoryId: editingBank.value.categoryId,
          description: createForm.description,
          isPublic: createForm.isPublic,
          tags: createForm.tags
        })
      } else {
        if (!currentCategory.value) return
        await fetchCreateBank({
          name: createForm.name,
          subjectId: currentCategory.value.subjectId,
          categoryId: currentCategory.value.id,
          description: createForm.description,
          isPublic: createForm.isPublic,
          tags: createForm.tags
        })
      }
      createVisible.value = false
      editingBank.value = null
      await loadData()
    } finally {
      saving.value = false
    }
  }

  const addTag = (value: string) => {
    const normalized = (value || '').trim()
    if (!normalized) return
    if (!createForm.tags.includes(normalized)) {
      createForm.tags.push(normalized)
    }
    tagInput.value = ''
  }

  const removeTag = (tag: string) => {
    createForm.tags = createForm.tags.filter((item) => item !== tag)
  }

  const removeBank = async (bankId: number) => {
    await fetchDeleteBank(bankId)
    await loadData()
  }

  const goPractice = (bankId: number, mode: string) => {
    router.push({
      name: 'UserPractice',
      params: { bankId: String(bankId) },
      query: { mode }
    })
  }

  const goImport = (bankId: number) => {
    router.push({ name: 'UserImport', query: { bankId: String(bankId) } })
  }

  const goAdminQuestions = (bankId: number) => {
    router.push({ name: 'UserQuestions', query: { bankId: String(bankId) } })
  }

  onMounted(() => {
    loadData()
  })
</script>

<style scoped>
  .bank-page {
    min-height: calc(100vh - 120px);
    padding: 20px;
    color: var(--art-gray-900);
    background: #f6f8fb;
  }

  .bank-overview {
    display: grid;
    grid-template-columns: minmax(280px, 1fr) minmax(520px, 0.86fr);
    gap: 16px;
    align-items: stretch;
    padding: 22px;
    margin-bottom: 16px;
    overflow: hidden;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 8px;
    box-shadow: 0 10px 24px rgba(15, 23, 42, 0.04);
  }

  .overview-title {
    min-width: 0;
    padding-right: 10px;
  }

  .overview-kicker {
    display: inline-flex;
    gap: 7px;
    align-items: center;
    height: 28px;
    padding: 0 10px;
    font-size: 12px;
    font-weight: 700;
    color: #1d4ed8;
    background: #eff6ff;
    border: 1px solid #dbeafe;
    border-radius: 999px;
  }

  .overview-kicker .el-icon {
    font-size: 14px;
  }

  .overview-title h1 {
    margin: 14px 0 7px;
    font-size: 28px;
    font-weight: 800;
    line-height: 1.2;
    letter-spacing: 0;
    color: #111827;
  }

  .overview-title p {
    max-width: 620px;
    margin: 0;
    font-size: 14px;
    line-height: 1.7;
    color: #64748b;
  }

  .overview-stats {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 10px;
  }

  .overview-stat {
    position: relative;
    display: flex;
    flex-direction: column;
    justify-content: flex-end;
    min-width: 0;
    min-height: 102px;
    padding: 14px 14px 13px;
    overflow: hidden;
    background: #f9fafb;
    border: 1px solid #edf0f3;
    border-radius: 8px;
  }

  .stat-mark {
    position: absolute;
    top: 12px;
    right: 12px;
    width: 28px;
    height: 28px;
    font-size: 16px;
    color: #2563eb;
    background: #eff6ff;
    border: 1px solid #dbeafe;
    border-radius: 8px;
  }

  .overview-stat:nth-child(2) .stat-mark {
    color: #0f766e;
    background: #ecfdf5;
    border-color: #ccfbf1;
  }

  .overview-stat:nth-child(3) .stat-mark {
    color: #7c3aed;
    background: #f5f3ff;
    border-color: #ede9fe;
  }

  .overview-stat:nth-child(4) .stat-mark {
    color: #b45309;
    background: #fffbeb;
    border-color: #fde68a;
  }

  .overview-stat span {
    font-size: 12px;
    color: #64748b;
  }

  .overview-stat strong {
    margin-top: 7px;
    overflow: hidden;
    font-size: 25px;
    font-weight: 800;
    line-height: 1.1;
    color: #111827;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .bank-main {
    display: flex;
    flex-direction: column;
    gap: 16px;
    padding: 18px;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 8px;
    box-shadow: 0 10px 24px rgba(15, 23, 42, 0.035);
  }

  .bank-main-header {
    display: flex;
    gap: 16px;
    align-items: flex-end;
    justify-content: space-between;
    padding-bottom: 16px;
    border-bottom: 1px solid #eef2f7;
  }

  .path-area {
    min-width: 0;
  }

  .bank-breadcrumb {
    margin-bottom: 12px;
  }

  .bank-breadcrumb a {
    font-weight: 600;
    color: #2563eb;
  }

  .level-title-row {
    display: flex;
    gap: 12px;
    align-items: center;
    min-width: 0;
  }

  .level-icon {
    display: inline-flex;
    flex: 0 0 auto;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    font-size: 20px;
    color: #0f766e;
    background: #ecfdf5;
    border: 1px solid #ccfbf1;
    border-radius: 8px;
  }

  .level-title-copy {
    min-width: 0;
  }

  .level-title-copy h2 {
    max-width: 640px;
    margin: 0;
    overflow: hidden;
    font-size: 21px;
    font-weight: 800;
    line-height: 1.3;
    color: #111827;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .level-title-copy p {
    margin: 4px 0 0;
    font-size: 13px;
    color: #64748b;
  }

  .header-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    align-items: center;
    justify-content: flex-end;
  }

  .filter-tabs {
    display: inline-flex;
    gap: 4px;
    padding: 4px;
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
  }

  .filter-tabs button {
    min-width: 64px;
    height: 32px;
    padding: 0 12px;
    font-size: 13px;
    font-weight: 700;
    color: #64748b;
    cursor: pointer;
    background: transparent;
    border: 0;
    border-radius: 6px;
    transition: all 0.18s ease;
  }

  .filter-tabs button.active {
    color: #2563eb;
    background: #fff;
    box-shadow: 0 1px 4px rgba(15, 23, 42, 0.08);
  }

  .primary-page-action {
    min-width: 116px;
  }

  .primary-page-action .el-icon,
  .bank-actions .el-icon,
  .bank-secondary-actions .el-icon {
    margin-right: 4px;
    font-size: 16px;
  }

  .collection-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(292px, 1fr));
    gap: 12px;
  }

  .collection-card {
    position: relative;
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto auto;
    gap: 13px;
    align-items: center;
    min-height: 108px;
    padding: 16px;
    overflow: hidden;
    font: inherit;
    text-align: left;
    cursor: pointer;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 8px;
    transition:
      background-color 0.18s ease,
      border-color 0.18s ease,
      box-shadow 0.18s ease,
      transform 0.18s ease;
  }

  .collection-card::before {
    position: absolute;
    top: 0;
    bottom: 0;
    left: 0;
    width: 4px;
    content: '';
    background: #2563eb;
  }

  .collection-card.is-category::before {
    background: #0f766e;
  }

  .collection-card.is-category {
    grid-template-columns: auto minmax(0, 1fr) auto;
    padding-right: 16px;
  }

  .collection-card:hover {
    background: #fbfdff;
    border-color: #bfdbfe;
    box-shadow: 0 12px 24px rgba(15, 23, 42, 0.07);
    transform: translateY(-1px);
  }

  .collection-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 44px;
    height: 44px;
    font-size: 22px;
    color: #2563eb;
    background: #eff6ff;
    border: 1px solid #dbeafe;
    border-radius: 8px;
  }

  .collection-card.is-category .collection-icon {
    color: #0f766e;
    background: #ecfdf5;
    border-color: #ccfbf1;
  }

  .collection-body {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .collection-name {
    overflow: hidden;
    font-size: 16px;
    font-weight: 800;
    color: #111827;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .collection-desc {
    margin-top: 6px;
    overflow: hidden;
    font-size: 13px;
    color: #64748b;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .collection-count {
    padding: 5px 9px;
    font-size: 12px;
    font-weight: 700;
    color: #475569;
    white-space: nowrap;
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 999px;
  }

  .collection-actions {
    display: flex;
    gap: 8px;
    align-items: center;
    justify-content: flex-end;
    min-width: 68px;
  }

  .subject-actions {
    min-width: 58px;
  }

  .category-icon-action {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 30px;
    height: 30px;
    padding: 0;
    color: #475569;
    cursor: pointer;
    background: rgba(255, 255, 255, 0.86);
    border: 1px solid #e2e8f0;
    border-radius: 8px;
    transition:
      color 0.18s ease,
      background-color 0.18s ease,
      border-color 0.18s ease,
      box-shadow 0.18s ease;
  }

  .category-icon-action:hover {
    color: #2563eb;
    background: #eff6ff;
    border-color: #bfdbfe;
    box-shadow: 0 4px 10px rgba(37, 99, 235, 0.1);
  }

  .category-icon-action.is-danger:hover {
    color: #dc2626;
    background: #fef2f2;
    border-color: #fecaca;
    box-shadow: 0 4px 10px rgba(220, 38, 38, 0.1);
  }

  .category-icon-action .el-icon {
    margin: 0;
    font-size: 16px;
  }

  .collection-arrow {
    font-size: 18px;
    color: #94a3b8;
  }

  .bank-level {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .bank-level-meta {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 10px;
  }

  .bank-level-meta > div {
    min-width: 0;
    padding: 13px 14px;
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
  }

  .bank-level-meta span,
  .study-card-metrics span,
  .progress-text span {
    display: block;
    font-size: 12px;
    color: #64748b;
  }

  .bank-level-meta strong {
    display: block;
    margin-top: 5px;
    overflow: hidden;
    font-size: 15px;
    color: #111827;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .study-bank-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(330px, 1fr));
    gap: 12px;
  }

  .study-bank-card {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 13px;
    min-width: 0;
    min-height: 300px;
    padding: 16px;
    overflow: hidden;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 8px;
    transition:
      background-color 0.18s ease,
      border-color 0.18s ease,
      box-shadow 0.18s ease,
      transform 0.18s ease;
  }

  .study-bank-card::before {
    position: absolute;
    top: 0;
    right: 0;
    left: 0;
    height: 3px;
    content: '';
    background: #2563eb;
  }

  .study-bank-card:hover {
    background: #fbfdff;
    border-color: #bfdbfe;
    box-shadow: 0 14px 28px rgba(15, 23, 42, 0.07);
    transform: translateY(-1px);
  }

  .study-card-top {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    gap: 12px;
    align-items: start;
  }

  .bank-avatar {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 42px;
    height: 42px;
    font-size: 21px;
    color: #2563eb;
    background: #eff6ff;
    border: 1px solid #dbeafe;
    border-radius: 8px;
  }

  .study-card-title {
    min-width: 0;
  }

  .study-card-title h3 {
    margin: 0;
    overflow: hidden;
    font-size: 16px;
    font-weight: 800;
    line-height: 1.35;
    color: #111827;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .study-card-title p {
    display: -webkit-box;
    height: 42px;
    margin: 6px 0 0;
    overflow: hidden;
    font-size: 13px;
    line-height: 1.6;
    color: #64748b;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
  }

  .bank-tags {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    min-height: 24px;
  }

  .progress-block {
    padding: 12px;
    margin-top: auto;
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
  }

  .progress-text {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 10px;
  }

  .progress-text strong {
    font-size: 16px;
    color: #111827;
  }

  .study-card-metrics {
    display: grid;
    grid-template-columns: 0.8fr 0.8fr 1.4fr;
    gap: 8px;
  }

  .study-card-metrics > div {
    min-width: 0;
    padding: 10px;
    background: #fff;
    border: 1px solid #eef2f7;
    border-radius: 8px;
  }

  .study-card-metrics strong {
    display: block;
    margin-top: 4px;
    overflow: hidden;
    font-size: 15px;
    color: #111827;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .bank-actions {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
  }

  .bank-actions :deep(.el-button) {
    width: 100%;
    margin-left: 0;
  }

  .bank-secondary-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    align-items: center;
    justify-content: space-between;
    padding-top: 6px;
    border-top: 1px solid #f1f5f9;
  }

  .bank-secondary-actions :deep(.el-button) {
    margin-left: 0;
  }

  .empty-state {
    grid-column: 1 / -1;
    min-height: 280px;
    padding: 30px 0;
    background: #f8fafc;
    border: 1px dashed #cbd5e1;
    border-radius: 8px;
  }

  .tag-editor {
    width: 100%;
  }

  .tag-select {
    width: 100%;
    max-width: 280px;
  }

  .tag-list {
    margin-top: 10px;
  }

  .bank-page :deep(.el-button) {
    border-radius: 8px;
  }

  .bank-page :deep(.el-button .el-icon) {
    flex-shrink: 0;
  }

  .bank-page :deep(.el-progress-bar__outer) {
    background-color: #e2e8f0;
  }

  @media (max-width: 1180px) {
    .bank-overview {
      grid-template-columns: 1fr;
    }

    .bank-main-header {
      align-items: stretch;
      flex-direction: column;
    }

    .header-actions {
      justify-content: space-between;
    }
  }

  @media (max-width: 768px) {
    .bank-page {
      padding: 12px;
    }

    .bank-overview {
      padding: 16px;
    }

    .overview-title h1 {
      font-size: 25px;
    }

    .overview-stats,
    .bank-level-meta {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    .overview-stat {
      min-height: 82px;
    }

    .overview-stat strong {
      font-size: 22px;
    }

    .collection-grid,
    .study-bank-grid {
      grid-template-columns: 1fr;
    }

    .collection-card {
      grid-template-columns: auto minmax(0, 1fr) auto;
      min-height: 104px;
      padding: 16px;
    }

    .collection-card.is-category {
      grid-template-columns: auto minmax(0, 1fr) auto;
      padding-right: 16px;
    }

    .collection-count {
      display: none;
    }

    .filter-tabs {
      width: 100%;
    }

    .filter-tabs button {
      flex: 1;
      min-width: 0;
    }

    .primary-page-action {
      width: 100%;
    }

    .study-card-top {
      grid-template-columns: auto minmax(0, 1fr);
    }

    .study-card-top :deep(.el-tag) {
      grid-column: 1 / -1;
      width: fit-content;
    }

    .study-card-metrics {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    .study-card-metrics > div:last-child {
      grid-column: 1 / -1;
    }

    .bank-actions {
      grid-template-columns: 1fr;
    }
  }
</style>
