<template>
  <div class="admin-dashboard">
    <header class="dashboard-header">
      <h2>管理概览</h2>
      <ElSpace wrap>
        <ElButton :loading="loading" @click="refresh">刷新</ElButton>
        <ElButton @click="router.push({ name: 'AdminBanks' })">题库</ElButton>
        <ElButton @click="router.push({ name: 'AdminQuestions' })">题目</ElButton>
        <ElButton type="primary" @click="router.push({ name: 'AdminGradingRules' })"
          >阅卷规则</ElButton
        >
      </ElSpace>
    </header>

    <ElRow :gutter="12" class="metric-grid">
      <ElCol :xs="12" :md="6" v-for="item in metricCards" :key="item.label">
        <ElCard shadow="never" class="metric-card">
          <div class="metric-label">{{ item.label }}</div>
          <div class="metric-value">{{ item.value }}</div>
        </ElCard>
      </ElCol>
    </ElRow>

    <ElRow :gutter="16" class="mt-4">
      <ElCol :xs="24" :lg="14">
        <ElCard shadow="never">
          <template #header>
            <div class="card-head">
              <span>题库进度排行</span>
              <span class="sub">按完成度降序</span>
            </div>
          </template>

          <ElTable :data="rankedBanks" border height="360">
            <ElTableColumn type="index" label="#" width="56" />
            <ElTableColumn prop="name" label="题库" min-width="180" show-overflow-tooltip />
            <ElTableColumn label="进度" width="180">
              <template #default="scope">
                <ElProgress :percentage="scope.row.progress || 0" :stroke-width="12" />
              </template>
            </ElTableColumn>
            <ElTableColumn label="题量" width="120">
              <template #default="scope"
                >{{ scope.row.studiedCount || 0 }}/{{ scope.row.totalCount || 0 }}</template
              >
            </ElTableColumn>
            <ElTableColumn label="状态" width="110">
              <template #default="scope">
                <ElTag
                  :type="
                    scope.row.progress >= 100
                      ? 'success'
                      : scope.row.progress >= 60
                        ? 'warning'
                        : 'info'
                  "
                >
                  {{
                    scope.row.progress >= 100
                      ? '完成'
                      : scope.row.progress >= 60
                        ? '推进中'
                        : '待强化'
                  }}
                </ElTag>
              </template>
            </ElTableColumn>
          </ElTable>
        </ElCard>
      </ElCol>

      <ElCol :xs="24" :lg="10">
        <ElCard shadow="never">
          <template #header>
            <div class="card-head">
              <span>题型分布</span>
              <span class="sub">按题目数量</span>
            </div>
          </template>

          <div class="dist-list">
            <div class="dist-item" v-for="item in typeDistribution" :key="item.type">
              <div class="flex items-center justify-between mb-1">
                <span>{{ item.label }}</span>
                <strong>{{ item.count }}</strong>
              </div>
              <ElProgress :percentage="item.percent" :stroke-width="10" />
            </div>
          </div>
        </ElCard>
      </ElCol>
    </ElRow>

    <ElCard class="mt-4" shadow="never">
      <template #header>
        <div class="card-head">
          <span>章节热度</span>
          <span class="sub">Top 12 章节题量</span>
        </div>
      </template>

      <ElTable :data="chapterDistribution" border>
        <ElTableColumn type="index" label="#" width="56" />
        <ElTableColumn prop="chapter" label="章节" min-width="220" />
        <ElTableColumn prop="count" label="题目数" width="120" />
        <ElTableColumn label="占比" min-width="180">
          <template #default="scope">
            <ElProgress :percentage="scope.row.percent" :stroke-width="12" />
          </template>
        </ElTableColumn>
      </ElTable>
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { fetchBankDetail, fetchBankList } from '@/api/bigo'

  defineOptions({ name: 'BigoAdminDashboard' })

  interface DetailData {
    bank: Api.Bigo.BankItem
    detail: Api.Bigo.BankDetail
  }

  const router = useRouter()
  const loading = ref(false)
  const banks = ref<Api.Bigo.BankItem[]>([])
  const details = ref<DetailData[]>([])

  const summary = computed(() => {
    const bankCount = banks.value.length
    const questionCount = details.value.reduce(
      (sum, item) => sum + (item.detail.questions?.length || 0),
      0
    )
    let answered = 0
    let correct = 0
    details.value.forEach((item) => {
      item.detail.questions?.forEach((question) => {
        if (question.correct === true) {
          answered += 1
          correct += 1
        } else if (question.correct === false) {
          answered += 1
        }
      })
    })

    const accuracy = answered > 0 ? (correct / answered) * 100 : 0

    return {
      bankCount,
      questionCount,
      answered,
      accuracy
    }
  })

  const metricCards = computed(() => {
    return [
      {
        label: '题库',
        value: summary.value.bankCount
      },
      {
        label: '题目',
        value: summary.value.questionCount
      },
      {
        label: '已答题',
        value: summary.value.answered
      },
      {
        label: '正确率',
        value: `${summary.value.accuracy.toFixed(1)}%`
      }
    ]
  })

  const rankedBanks = computed(() => {
    return [...banks.value].sort((a, b) => {
      const progressDiff = (b.progress || 0) - (a.progress || 0)
      if (progressDiff !== 0) {
        return progressDiff
      }
      return (b.totalCount || 0) - (a.totalCount || 0)
    })
  })

  const typeDistribution = computed(() => {
    const map: Record<string, number> = {
      single: 0,
      multi: 0,
      judge: 0,
      blank: 0,
      other: 0
    }

    const normalizeType = (type: string | undefined) => {
      const value = String(type || '')
        .trim()
        .toLowerCase()
      if (['single', 'single_choice', 'single-choice', 'radio'].includes(value)) {
        return 'single'
      }
      if (['multi', 'multiple', 'multiple_choice', 'multiple-choice', 'checkbox'].includes(value)) {
        return 'multi'
      }
      if (['judge', 'boolean', 'true_false', 'judgement'].includes(value)) {
        return 'judge'
      }
      if (['blank', 'fill', 'fill_blank', 'fill-in-the-blank'].includes(value)) {
        return 'blank'
      }
      return 'other'
    }

    details.value.forEach((item) => {
      item.detail.questions?.forEach((question) => {
        map[normalizeType(question.type)] += 1
      })
    })

    const total = Object.values(map).reduce((sum, value) => sum + value, 0)
    const toPercent = (count: number) => {
      if (total === 0) {
        return 0
      }
      return Math.round((count / total) * 100)
    }

    return [
      { type: 'single', label: '单选题', count: map.single, percent: toPercent(map.single) },
      { type: 'multi', label: '多选题', count: map.multi, percent: toPercent(map.multi) },
      { type: 'judge', label: '判断题', count: map.judge, percent: toPercent(map.judge) },
      { type: 'blank', label: '填空题', count: map.blank, percent: toPercent(map.blank) },
      { type: 'other', label: '其他题型', count: map.other, percent: toPercent(map.other) }
    ]
  })

  const chapterDistribution = computed(() => {
    const map = new Map<string, number>()

    details.value.forEach((item) => {
      item.detail.questions?.forEach((question) => {
        const chapter = String(question.chapter || '').trim() || '未分章'
        map.set(chapter, (map.get(chapter) || 0) + 1)
      })
    })

    const total = Array.from(map.values()).reduce((sum, value) => sum + value, 0)

    return Array.from(map.entries())
      .map(([chapter, count]) => ({
        chapter,
        count,
        percent: total > 0 ? Math.round((count / total) * 100) : 0
      }))
      .sort((a, b) => b.count - a.count)
      .slice(0, 12)
  })

  const refresh = async () => {
    loading.value = true
    try {
      const bankList = await fetchBankList('all')
      banks.value = bankList

      const detailList = await Promise.all(
        bankList.map(async (bank) => {
          const detail = await fetchBankDetail(bank.id)
          return {
            bank,
            detail
          }
        })
      )

      details.value = detailList
    } finally {
      loading.value = false
    }
  }

  onMounted(() => {
    refresh()
  })
</script>

<style scoped>
  .admin-dashboard {
    min-height: 100%;
    padding: 20px;
    background: #f6f7f9;
  }

  .dashboard-header {
    display: flex;
    gap: 16px;
    align-items: center;
    justify-content: space-between;
    padding: 18px 20px;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 10px;
  }

  .dashboard-header h2 {
    margin: 0;
    font-size: 22px;
    color: #111827;
  }

  .metric-grid {
    margin-top: 12px;
  }

  .metric-card {
    min-height: 96px;
    border: 1px solid #e5e7eb;
    border-radius: 10px;
  }

  .metric-label {
    font-size: 13px;
    color: #6b7280;
  }

  .metric-value {
    margin-top: 10px;
    font-size: 25px;
    font-weight: 650;
    line-height: 1.2;
    color: #111827;
  }

  .card-head {
    display: flex;
    gap: 10px;
    align-items: baseline;
    justify-content: space-between;
  }

  .card-head .sub {
    font-size: 12px;
    color: #9ca3af;
  }

  .dist-list {
    display: grid;
    gap: 14px;
  }

  :deep(.el-card) {
    border-color: #e5e7eb;
    border-radius: 10px;
  }

  @media (max-width: 640px) {
    .admin-dashboard {
      padding: 12px;
    }

    .dashboard-header {
      align-items: flex-start;
      flex-direction: column;
      padding: 16px;

      :deep(.el-space) {
        gap: 6px !important;
      }
    }

    .metric-card {
      min-height: 84px;

      :deep(.el-card__body) {
        padding: 14px;
      }
    }

    .metric-value {
      font-size: 22px;
    }
  }
</style>
