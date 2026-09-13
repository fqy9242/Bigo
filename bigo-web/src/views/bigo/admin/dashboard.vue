<template>
  <div class="admin-dashboard p-4">
    <ElCard shadow="never" class="hero-card">
      <div class="hero-grid">
        <div>
          <p class="hero-eyebrow">BIGO ADMIN CENTER</p>
          <h2 class="hero-title">运营驾驶舱</h2>
          <p class="hero-desc">统一查看题库资产、题型结构、章节分布与完成质量。</p>
          <ElSpace class="hero-actions" wrap>
            <ElButton type="primary" @click="refresh" :loading="loading">刷新数据</ElButton>
            <ElButton @click="router.push({ name: 'AdminBanks' })">题库管理</ElButton>
            <ElButton @click="router.push({ name: 'AdminQuestions' })">题目管理</ElButton>
            <ElButton @click="router.push({ name: 'AdminGradingRules' })">阅卷规则</ElButton>
          </ElSpace>
        </div>
        <div class="hero-status">
          <div class="hero-status-item">
            <span>当前在线题库</span>
            <strong>{{ summary.bankCount }}</strong>
          </div>
          <div class="hero-status-item">
            <span>总题量</span>
            <strong>{{ summary.questionCount }}</strong>
          </div>
          <div class="hero-status-item">
            <span>总体正确率</span>
            <strong>{{ summary.accuracy.toFixed(2) }}%</strong>
          </div>
        </div>
      </div>
    </ElCard>

    <ElRow :gutter="16" class="mt-4">
      <ElCol :xs="24" :md="8" :lg="4" v-for="item in metricCards" :key="item.label">
        <ElCard shadow="hover" class="metric-card">
          <div class="metric-label">{{ item.label }}</div>
          <div class="metric-value">{{ item.value }}</div>
          <div class="metric-hint">{{ item.hint }}</div>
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

          <ElDivider />

          <div class="card-head mb-2">
            <span>待办提醒</span>
          </div>
          <ElTimeline>
            <ElTimelineItem v-for="(item, index) in todoList" :key="index" :type="item.type">
              {{ item.text }}
            </ElTimelineItem>
          </ElTimeline>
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
    const completedBanks = banks.value.filter((item) => (item.progress || 0) >= 100).length
    const avgProgress =
      bankCount > 0
        ? banks.value.reduce((sum, item) => sum + (item.progress || 0), 0) / bankCount
        : 0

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
      completedBanks,
      avgProgress,
      answered,
      accuracy
    }
  })

  const metricCards = computed(() => {
    return [
      {
        label: '题库总数',
        value: summary.value.bankCount,
        hint: '当前账号可管理'
      },
      {
        label: '题目总量',
        value: summary.value.questionCount,
        hint: '全部题库累计'
      },
      {
        label: '完成题库',
        value: summary.value.completedBanks,
        hint: '进度 100%'
      },
      {
        label: '平均进度',
        value: `${summary.value.avgProgress.toFixed(1)}%`,
        hint: '全量题库均值'
      },
      {
        label: '已答题数',
        value: summary.value.answered,
        hint: '历史作答累计'
      },
      {
        label: '总体正确率',
        value: `${summary.value.accuracy.toFixed(2)}%`,
        hint: '仅统计已答题'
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

  const todoList = computed(() => {
    const lowProgress = banks.value.filter((item) => (item.progress || 0) < 40).length
    const noQuestion = banks.value.filter((item) => (item.totalCount || 0) === 0).length

    return [
      {
        type: lowProgress > 0 ? 'warning' : 'success',
        text:
          lowProgress > 0
            ? `${lowProgress} 个题库进度低于 40%，建议安排专项推进。`
            : '所有题库进度整体良好。'
      },
      {
        type: noQuestion > 0 ? 'danger' : 'success',
        text:
          noQuestion > 0 ? `${noQuestion} 个题库暂无题目，请及时导入。` : '所有题库均已配置题目。'
      },
      {
        type: 'primary',
        text: '建议每周至少一次检查“章节热度”并补齐薄弱章节题量。'
      }
    ] as Array<{ type: 'success' | 'primary' | 'warning' | 'danger'; text: string }>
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
    background: linear-gradient(180deg, #f7f9ff 0%, #f6fbff 100%);
  }

  .hero-card {
    border-radius: 14px;
    border: 1px solid #dce7ff;
    background: linear-gradient(120deg, #0f1d3a 0%, #1f3f73 100%);
    color: #f0f4ff;
  }

  .hero-grid {
    display: grid;
    grid-template-columns: 2fr 1fr;
    gap: 20px;
    align-items: center;
  }

  .hero-eyebrow {
    font-size: 12px;
    letter-spacing: 1.5px;
    opacity: 0.8;
    margin-bottom: 10px;
  }

  .hero-title {
    font-size: 30px;
    font-weight: 700;
    margin-bottom: 8px;
    color: #ffffff;
  }

  .hero-desc {
    margin-bottom: 20px;
    color: #d6e4ff;
  }

  .hero-status {
    display: grid;
    gap: 10px;
  }

  .hero-status-item {
    background: rgba(255, 255, 255, 0.08);
    border: 1px solid rgba(255, 255, 255, 0.16);
    border-radius: 12px;
    padding: 10px 12px;
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .hero-status-item strong {
    font-size: 18px;
    color: #ffffff;
  }

  .metric-card {
    border-radius: 12px;
  }

  .metric-label {
    color: #5b6780;
    font-size: 12px;
  }

  .metric-value {
    margin-top: 8px;
    font-size: 26px;
    line-height: 1.2;
    font-weight: 700;
    color: #0f172a;
  }

  .metric-hint {
    margin-top: 6px;
    font-size: 12px;
    color: #8c97ab;
  }

  .card-head {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 10px;
  }

  .card-head .sub {
    color: #94a3b8;
    font-size: 12px;
  }

  .dist-list {
    display: grid;
    gap: 14px;
  }

  @media (max-width: 1200px) {
    .hero-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
