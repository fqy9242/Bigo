<template>
  <div class="p-4 h-[calc(100vh-120px)] flex flex-col">
    <ElCard class="flex-1 flex flex-col min-h-0" body-class="flex-1 flex flex-col min-h-0 overflow-auto p-4">
      <template #header>
        <div class="flex items-center justify-between">
          <div class="flex items-center">
            <ElBreadcrumb separator="/">
              <ElBreadcrumbItem>
                <a href="javascript:void(0)" @click="goToLevel('subject')">我的题库</a>
              </ElBreadcrumbItem>
              <ElBreadcrumbItem v-if="currentSubject">
                <a href="javascript:void(0)" @click="goToLevel('category')">{{ currentSubject.name }}</a>
              </ElBreadcrumbItem>
              <ElBreadcrumbItem v-if="currentCategory">
                {{ currentCategory.name }}
              </ElBreadcrumbItem>
            </ElBreadcrumb>
          </div>
          
          <div class="flex items-center gap-2">
            <ElButton v-if="viewLevel === 'subject'" type="primary" @click="openCreateSubject">添加科目</ElButton>
            <ElButton v-else-if="viewLevel === 'category'" type="primary" @click="openCreateCategory(currentSubject.id)">添加分类</ElButton>
            <ElButton v-else-if="viewLevel === 'bank'" type="primary" @click="openCreateBank">新建题库</ElButton>
          </div>
        </div>
      </template>

      <!-- 层级 1: 科目网格 -->
      <div v-if="viewLevel === 'subject'" class="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-5 gap-4">
        <div 
          v-for="sub in subjectTree" 
          :key="sub.id" 
          class="border rounded-lg p-4 cursor-pointer hover:shadow-md transition-shadow hover:border-blue-300 flex flex-col items-center justify-center h-32 bg-gray-50/50"
          @click="selectSubject(sub)"
        >
          <span class="i-ri-folder-open-fill text-blue-500 text-4xl mb-2"></span>
          <span class="font-medium text-gray-700 truncate w-full text-center">{{ sub.name }}</span>
          <span class="text-xs text-gray-400 mt-1">{{ sub.children?.length || 0 }} 个分类</span>
        </div>
        <div v-if="subjectTree.length === 0" class="col-span-full py-20 text-center text-gray-400">
          暂无科目，请先添加科目
        </div>
      </div>

      <!-- 层级 2: 分类网格 -->
      <div v-else-if="viewLevel === 'category'" class="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-5 gap-4">
        <div 
          v-for="cat in currentSubject.children" 
          :key="cat.id" 
          class="border rounded-lg p-4 cursor-pointer hover:shadow-md transition-shadow hover:border-green-300 flex flex-col items-center justify-center h-32 bg-gray-50/50"
          @click="selectCategory(cat)"
        >
          <span class="i-ri-folder-chart-fill text-green-500 text-4xl mb-2"></span>
          <span class="font-medium text-gray-700 truncate w-full text-center">{{ cat.name }}</span>
          <span class="text-xs text-gray-400 mt-1">{{ cat.banks?.length || 0 }} 个题库</span>
        </div>
        <div v-if="currentSubject.children.length === 0" class="col-span-full py-20 text-center text-gray-400">
          暂无分类，请先添加分类
        </div>
      </div>

      <!-- 层级 3: 题库列表 -->
      <div v-else-if="viewLevel === 'bank'" class="flex-1 flex flex-col min-h-0">
        <div class="mb-4 flex items-center justify-end">
          <ElSelect v-model="filter" style="width: 140px" @change="loadData">
            <ElOption label="全部" value="all" />
            <ElOption label="进行中" value="in_progress" />
            <ElOption label="已完成" value="completed" />
          </ElSelect>
        </div>
        <ElTable :data="displayBanks" border class="flex-1" height="100%">
          <ElTableColumn prop="name" label="题库名称" min-width="180" />
          <ElTableColumn prop="description" label="描述" min-width="200" show-overflow-tooltip />
          <ElTableColumn label="进度" width="160">
            <template #default="scope">
              <ElProgress :percentage="scope.row.progress || 0" :stroke-width="12" />
            </template>
          </ElTableColumn>
          <ElTableColumn label="题量" width="100">
            <template #default="scope">{{ scope.row.studiedCount || 0 }}/{{ scope.row.totalCount || 0 }}</template>
          </ElTableColumn>
          <ElTableColumn label="操作" width="400" fixed="right">
            <template #default="scope">
              <ElSpace>
                <ElButton size="small" type="primary" @click="goPractice(scope.row.id, 'sequential')">顺序</ElButton>
                <ElButton size="small" @click="goPractice(scope.row.id, 'random')">随机</ElButton>
                <ElButton size="small" @click="goImport(scope.row.id)">导入</ElButton>
                <ElButton size="small" @click="goAdminQuestions(scope.row.id)">管理</ElButton>
                <ElPopconfirm title="确认删除该题库吗？" @confirm="removeBank(scope.row.id)">
                  <template #reference>
                    <ElButton size="small" type="danger" plain>删除</ElButton>
                  </template>
                </ElPopconfirm>
              </ElSpace>
            </template>
          </ElTableColumn>
        </ElTable>
      </div>
    </ElCard>

    <!-- 新建科目对话框 -->
    <ElDialog v-model="subjectVisible" title="新建科目" width="400px" destroy-on-close>
      <ElForm ref="subjectFormRef" :model="subjectForm" :rules="subjectRules" label-width="80px">
        <ElFormItem label="科目名称" prop="name">
          <ElInput v-model.trim="subjectForm.name" maxlength="128" />
        </ElFormItem>
        <ElFormItem label="描述" prop="description">
          <ElInput v-model.trim="subjectForm.description" type="textarea" :rows="2" />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="subjectVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="saving" @click="submitSubject">确定</ElButton>
      </template>
    </ElDialog>

    <!-- 新建分类对话框 -->
    <ElDialog v-model="categoryVisible" title="新建分类" width="400px" destroy-on-close>
      <ElForm ref="categoryFormRef" :model="categoryForm" :rules="categoryRules" label-width="80px">
        <ElFormItem label="分类名称" prop="name">
          <ElInput v-model.trim="categoryForm.name" maxlength="128" />
        </ElFormItem>
        <ElFormItem label="描述" prop="description">
          <ElInput v-model.trim="categoryForm.description" type="textarea" :rows="2" />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="categoryVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="saving" @click="submitCategory">确定</ElButton>
      </template>
    </ElDialog>

    <!-- 新建题库对话框 -->
    <ElDialog v-model="createVisible" title="新建题库" width="520px" destroy-on-close>
      <ElForm ref="formRef" :model="createForm" :rules="rules" label-width="90px">
        <ElFormItem label="名称" prop="name">
          <ElInput v-model.trim="createForm.name" maxlength="128" show-word-limit />
        </ElFormItem>
        <ElFormItem label="描述" prop="description">
          <ElInput v-model.trim="createForm.description" type="textarea" :rows="3" maxlength="512" show-word-limit />
        </ElFormItem>
        <ElFormItem label="标签">
          <ElSelect v-model="tagInput" style="width: 240px" filterable allow-create default-first-option @change="addTag">
            <ElOption v-for="item in createForm.tags" :key="item" :label="item" :value="item" />
          </ElSelect>
          <ElSpace wrap class="mt-2">
            <ElTag v-for="tag in createForm.tags" :key="tag" closable @close="removeTag(tag)">{{ tag }}</ElTag>
          </ElSpace>
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="createVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="saving" @click="createBank">创建</ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
  import {
    fetchSubjectList,
    fetchCreateSubject,
    fetchCreateCategory,
    fetchCreateBank,
    fetchDeleteBank
  } from '@/api/bigo'
  import type { FormInstance, FormRules } from 'element-plus'
  import { useRouter } from 'vue-router'
  import { ref, reactive, onMounted, computed } from 'vue'

  defineOptions({ name: 'BigoUserBanks' })

  const router = useRouter()
  
  // Navigation State
  const viewLevel = ref<'subject' | 'category' | 'bank'>('subject')
  const subjectTree = ref<any[]>([])
  const allBanks = ref<any[]>([])
  const currentSubject = ref<any>(null)
  const currentCategory = ref<any>(null)
  
  const filter = ref('all')
  const saving = ref(false)

  // Modals visibility
  const subjectVisible = ref(false)
  const categoryVisible = ref(false)
  const createVisible = ref(false)

  // Forms
  const subjectFormRef = ref<FormInstance>()
  const subjectForm = reactive({ name: '', description: '' })
  const subjectRules = reactive<FormRules>({
    name: [{ required: true, message: '请输入科目名称', trigger: 'blur' }]
  })

  const categoryFormRef = ref<FormInstance>()
  const categoryForm = reactive({ subjectId: 0, name: '', description: '' })
  const categoryRules = reactive<FormRules>({
    name: [{ required: true, message: '请输入分类名称', trigger: 'blur' }]
  })

  const formRef = ref<FormInstance>()
  const tagInput = ref('')
  const createForm = reactive({
    name: '',
    description: '',
    tags: [] as string[]
  })
  const rules = reactive<FormRules>({
    name: [{ required: true, message: '请输入题库名称', trigger: 'blur' }]
  })

  // Computed display banks
  const displayBanks = computed(() => {
    let list = allBanks.value
    if (currentCategory.value) {
      list = list.filter((b) => b.categoryId === currentCategory.value.id)
    }
    if (filter.value === 'in_progress') {
      list = list.filter((b) => b.progress > 0 && b.progress < 100)
    } else if (filter.value === 'completed') {
      list = list.filter((b) => b.progress === 100)
    }
    return list
  })

  // Load All Data
  const loadData = async () => {
    const res = await fetchSubjectList()
    
    let banksExtract: any[] = []
    const tree = res.map((sub: any) => {
      const children = (sub.categories || []).map((cat: any) => {
        if (cat.banks) {
          cat.banks.forEach((b: any) => {
            b.subjectName = sub.name
            b.categoryName = cat.name
            banksExtract.push(b)
          })
        }
        return {
          id: cat.id,
          name: cat.name,
          type: 'category',
          subjectId: sub.id,
          banks: cat.banks || []
        }
      })

      return {
        id: sub.id,
        name: sub.name,
        type: 'subject',
        children
      }
    })

    subjectTree.value = tree
    allBanks.value = banksExtract

    // Re-sync navigation state after data refresh
    if (currentSubject.value) {
      const updatedSub = tree.find((s: any) => s.id === currentSubject.value.id)
      if (updatedSub) {
        currentSubject.value = updatedSub
        if (currentCategory.value) {
          const updatedCat = updatedSub.children.find((c: any) => c.id === currentCategory.value.id)
          currentCategory.value = updatedCat || null
          if (!updatedCat) viewLevel.value = 'category'
        }
      } else {
        currentSubject.value = null
        currentCategory.value = null
        viewLevel.value = 'subject'
      }
    }
  }

  // Navigation Click Handlers
  const selectSubject = (sub: any) => {
    currentSubject.value = sub
    currentCategory.value = null
    viewLevel.value = 'category'
  }

  const selectCategory = (cat: any) => {
    currentCategory.value = cat
    viewLevel.value = 'bank'
  }

  const goToLevel = (level: 'subject' | 'category') => {
    if (level === 'subject') {
      currentSubject.value = null
      currentCategory.value = null
      viewLevel.value = 'subject'
    } else if (level === 'category' && currentSubject.value) {
      currentCategory.value = null
      viewLevel.value = 'category'
    }
  }

  // Subject Actions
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

  // Category Actions
  const openCreateCategory = (subjectId: number) => {
    categoryForm.subjectId = subjectId
    categoryForm.name = ''
    categoryForm.description = ''
    categoryVisible.value = true
  }

  const submitCategory = async () => {
    if (!categoryFormRef.value) return
    await categoryFormRef.value.validate()
    saving.value = true
    try {
      await fetchCreateCategory({ ...categoryForm })
      categoryVisible.value = false
      await loadData()
    } finally {
      saving.value = false
    }
  }

  // Bank Actions
  const openCreateBank = () => {
    createForm.name = ''
    createForm.description = ''
    createForm.tags = []
    tagInput.value = ''
    createVisible.value = true
  }

  const createBank = async () => {
    if (!formRef.value || !currentCategory.value) return
    await formRef.value.validate()
    saving.value = true
    try {
      await fetchCreateBank({
        name: createForm.name,
        subjectId: currentCategory.value.subjectId,
        categoryId: currentCategory.value.id,
        description: createForm.description,
        tags: createForm.tags
      })
      createVisible.value = false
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

  // Navigation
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
    router.push({ name: 'AdminQuestions', query: { bankId: String(bankId) } })
  }

  onMounted(() => {
    loadData()
  })
</script>
