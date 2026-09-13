<template>
  <div class="user-home-page p-4">
    <ElRow :gutter="16">
      <ElCol :xs="24" :md="6">
        <ElCard>
          <div class="stat-title">今日刷题</div>
          <div class="stat-value">{{ homeStats?.questionsToday ?? 0 }}</div>
        </ElCard>
      </ElCol>
      <ElCol :xs="24" :md="6">
        <ElCard>
          <div class="stat-title">今日学习时长</div>
          <div class="stat-value">{{ formatNumber(homeStats?.studyHoursToday ?? 0, 1) }} h</div>
        </ElCard>
      </ElCol>
      <ElCol :xs="24" :md="6">
        <ElCard>
          <div class="stat-title">击败率</div>
          <div class="stat-value">{{ formatNumber(homeStats?.defeatRate ?? 0, 2) }}%</div>
        </ElCard>
      </ElCol>
      <ElCol :xs="24" :md="6">
        <ElCard>
          <div class="stat-title">总做题量</div>
          <div class="stat-value">{{ profile?.totalQuestions ?? 0 }}</div>
        </ElCard>
      </ElCol>
    </ElRow>

    <ElRow :gutter="16" class="mt-4">
      <ElCol :xs="24" :md="14">
        <ElCard>
          <template #header>
            <div class="flex items-center justify-between">
              <span>学习档案</span>
              <ElButton link type="primary" @click="refreshAll">刷新</ElButton>
            </div>
          </template>

          <div class="profile-grid">
            <div>
              <div class="profile-label">昵称</div>
              <div class="profile-value">{{ profile?.name || '-' }}</div>
            </div>
            <div>
              <div class="profile-label">等级</div>
              <div class="profile-value">Lv.{{ profile?.level ?? 1 }}</div>
            </div>
            <div>
              <div class="profile-label">学习天数</div>
              <div class="profile-value">{{ profile?.studyDays ?? 0 }}</div>
            </div>
            <div>
              <div class="profile-label">正确率</div>
              <div class="profile-value">{{ formatNumber(profile?.accuracyRate ?? 0, 2) }}%</div>
            </div>
          </div>

          <ElDivider />

          <div class="profile-label mb-2">AI 学习建议</div>
          <div class="text-sm leading-6 text-gray-700">
            {{ statsAnalysis?.aiRecommendation?.content || '继续保持每天刷题节奏，建议优先练习错题本。' }}
          </div>
        </ElCard>
      </ElCol>

      <ElCol :xs="24" :md="10">
        <ElCard>
          <template #header>
            <span>最近题库</span>
          </template>
          <div v-if="homeStats?.recentBank" class="space-y-2">
            <div class="text-base font-semibold">{{ homeStats.recentBank.name }}</div>
            <ElProgress :percentage="homeStats.recentBank.progress || 0" />
            <ElButton type="primary" @click="goPractice(homeStats.recentBank.id)">继续练习</ElButton>
          </div>
          <ElEmpty v-else description="暂无最近题库" />
        </ElCard>
      </ElCol>
    </ElRow>
  </div>
</template>

<script setup lang="ts">
  import { fetchHomeStats, fetchProfile, fetchStatsAnalysis } from '@/api/bigo'

  defineOptions({ name: 'BigoUserHome' })

  const router = useRouter()
  const homeStats = ref<Api.Bigo.HomeStats>()
  const profile = ref<Api.Bigo.Profile>()
  const statsAnalysis = ref<Api.Bigo.StatsAnalysis>()

  const formatNumber = (value: number, digits: number) => Number(value || 0).toFixed(digits)

  const refreshAll = async () => {
    const [home, userProfile, analysis] = await Promise.all([
      fetchHomeStats(),
      fetchProfile(),
      fetchStatsAnalysis()
    ])
    homeStats.value = home
    profile.value = userProfile
    statsAnalysis.value = analysis
  }

  const goPractice = (bankId: number) => {
    router.push({
      name: 'UserPractice',
      params: { bankId: String(bankId) },
      query: { mode: 'sequential' }
    })
  }

  onMounted(() => {
    refreshAll()
  })
</script>

<style scoped>
  .stat-title {
    color: var(--art-gray-600);
    font-size: 13px;
  }

  .stat-value {
    margin-top: 10px;
    font-size: 28px;
    font-weight: 700;
    color: var(--art-gray-900);
  }

  .profile-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 14px;
  }

  .profile-label {
    font-size: 12px;
    color: var(--art-gray-600);
  }

  .profile-value {
    margin-top: 4px;
    font-size: 16px;
    font-weight: 600;
  }
</style>
