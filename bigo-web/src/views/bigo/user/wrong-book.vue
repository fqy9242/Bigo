<template>
  <div class="p-4">
    <ElCard>
      <template #header>
        <span>错题本</span>
      </template>

      <ElAlert type="info" show-icon :closable="false" title="选择题库后进入错题模式，复习历史答错或手动加入的题目。" class="mb-4" />

      <ElForm label-width="90px" inline>
        <ElFormItem label="题库">
          <ElSelect v-model="selectedBankId" style="width: 320px" placeholder="请选择题库">
            <ElOption v-for="item in banks" :key="item.id" :label="item.name" :value="item.id" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem>
          <ElButton type="primary" @click="enterWrongBook">进入错题本</ElButton>
        </ElFormItem>
        <ElFormItem>
          <ElButton :loading="exporting" @click="exportWrongBook">导出错题本 PDF</ElButton>
        </ElFormItem>
        <ElFormItem>
          <ElCheckbox v-model="includeAnswerSheet">附答案与解析</ElCheckbox>
        </ElFormItem>
      </ElForm>
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { fetchBankList, fetchExportWrongBookPdf } from '@/api/bigo'

  defineOptions({ name: 'BigoUserWrongBook' })

  const router = useRouter()
  const banks = ref<Api.Bigo.BankItem[]>([])
  const selectedBankId = ref<number>()
  const exporting = ref(false)
  const includeAnswerSheet = ref(true)

  const loadBanks = async () => {
    banks.value = await fetchBankList('all')
    if (!selectedBankId.value && banks.value.length > 0) {
      selectedBankId.value = banks.value[0].id
    }
  }

  const enterWrongBook = () => {
    if (!selectedBankId.value) {
      ElMessage.warning('请先选择题库')
      return
    }
    router.push({
      name: 'UserPractice',
      params: {
        bankId: String(selectedBankId.value)
      },
      query: {
        mode: 'wrong'
      }
    })
  }

  const exportWrongBook = async () => {
    const bankId = selectedBankId.value
    if (!bankId) {
      ElMessage.warning('请先选择题库')
      return
    }

    exporting.value = true
    try {
      const result = await fetchExportWrongBookPdf(bankId, {
        includeAnswerSheet: includeAnswerSheet.value
      })
      const bankName = banks.value.find((item) => item.id === bankId)?.name || '错题本'
      const url = URL.createObjectURL(result.blob)
      const anchor = document.createElement('a')
      anchor.href = url
      anchor.download = `${bankName}-错题本.pdf`
      document.body.appendChild(anchor)
      anchor.click()
      anchor.remove()
      URL.revokeObjectURL(url)
      const countText = result.questionCount > 0 ? `，共 ${result.questionCount} 题` : ''
      const codeText = result.paperCode ? `，编号 ${result.paperCode}` : ''
      ElMessage.success(`错题本已导出${countText}${codeText}`)
    } catch (error) {
      ElMessage.error(error instanceof Error ? error.message : '导出错题本失败')
    } finally {
      exporting.value = false
    }
  }

  onMounted(() => {
    loadBanks()
  })
</script>
