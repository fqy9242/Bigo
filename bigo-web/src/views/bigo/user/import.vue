<template>
  <div class="p-4">
    <ElCard>
      <template #header>
        <div class="flex items-center justify-between">
          <span>导入题库（Word / PDF）</span>
          <ElButton @click="loadBanks">刷新题库</ElButton>
        </div>
      </template>

      <ElForm label-width="90px" style="max-width: 680px">
        <ElFormItem label="题库">
          <ElSelect v-model="selectedBankId" style="width: 380px" placeholder="请选择题库">
            <ElOption v-for="item in banks" :key="item.id" :label="item.name" :value="item.id" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="文件">
          <ElUpload
            ref="uploadRef"
            drag
            :auto-upload="false"
            :show-file-list="true"
            :limit="1"
            :on-change="onFileChange"
            :on-remove="onFileRemove"
            accept=".doc,.docx,.pdf,.txt"
          >
            <ElIcon class="el-icon--upload"><UploadFilled /></ElIcon>
            <div class="el-upload__text">拖拽文件到此处，或 <em>点击上传</em></div>
            <template #tip>
              <div class="el-upload__tip">支持 doc/docx/pdf/txt，建议使用考试宝模板</div>
            </template>
          </ElUpload>
        </ElFormItem>
        <ElFormItem>
          <ElButton type="primary" :loading="uploading" @click="submitImport">开始导入</ElButton>
        </ElFormItem>
      </ElForm>

      <ElAlert
        v-if="importResult"
        type="success"
        :closable="false"
        show-icon
        class="mt-4"
        :title="`识别 ${importResult.detectedCount} 条，成功 ${importResult.importedCount} 条，失败 ${importResult.failedCount} 条`"
      />

      <ElCard v-if="importResult?.failureReasons?.length" class="mt-4" shadow="never">
        <template #header>失败明细</template>
        <ElTag
          v-for="(item, index) in importResult.failureReasons"
          :key="index"
          type="danger"
          class="mr-2 mb-2"
        >
          {{ item }}
        </ElTag>
      </ElCard>
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { fetchBankList, fetchImportQuestions } from '@/api/bigo'
  import type { UploadFile, UploadFiles, UploadInstance } from 'element-plus'
  import { UploadFilled } from '@element-plus/icons-vue'

  defineOptions({ name: 'BigoUserImport' })

  const route = useRoute()
  const banks = ref<Api.Bigo.BankItem[]>([])
  const selectedBankId = ref<number | undefined>()
  const uploading = ref(false)
  const fileRef = ref<File | null>(null)
  const importResult = ref<Api.Bigo.ImportResult>()
  const uploadRef = ref<UploadInstance>()

  const loadBanks = async () => {
    banks.value = await fetchBankList('all')
    if (!selectedBankId.value && banks.value.length > 0) {
      selectedBankId.value = banks.value[0].id
    }
  }

  const onFileChange = (file: UploadFile, _files: UploadFiles) => {
    fileRef.value = file.raw || null
  }

  const onFileRemove = () => {
    fileRef.value = null
  }

  const submitImport = async () => {
    if (!selectedBankId.value) {
      ElMessage.warning('请先选择题库')
      return
    }
    if (!fileRef.value) {
      ElMessage.warning('请先选择文件')
      return
    }

    uploading.value = true
    try {
      importResult.value = await fetchImportQuestions(selectedBankId.value, fileRef.value)
      uploadRef.value?.clearFiles()
      fileRef.value = null
    } finally {
      uploading.value = false
    }
  }

  onMounted(async () => {
    await loadBanks()
    const queryBankId = Number(route.query.bankId || 0)
    if (queryBankId > 0) {
      selectedBankId.value = queryBankId
    }
  })
</script>
