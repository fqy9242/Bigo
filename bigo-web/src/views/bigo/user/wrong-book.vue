<template>
  <div class="p-4">
    <ElCard>
      <template #header>
        <span>错题本入口</span>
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
      </ElForm>
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { fetchBankList } from '@/api/bigo'

  defineOptions({ name: 'BigoUserWrongBook' })

  const router = useRouter()
  const banks = ref<Api.Bigo.BankItem[]>([])
  const selectedBankId = ref<number>()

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

  onMounted(() => {
    loadBanks()
  })
</script>
