<template>
  <div class="wrong-book-page">
    <section class="wrong-hero">
      <div class="hero-copy">
        <div class="hero-kicker">
          <ElIcon><WarningFilled /></ElIcon>
          错题复盘中心
        </div>
        <h1>把每一次出错，变成下一次得分</h1>
        <p>集中回顾答错与主动收藏的题目，完成针对性练习，也可以导出适合打印的复习卷。</p>
      </div>
      <div class="hero-metrics" aria-label="错题本概览">
        <div class="hero-metric">
          <span>可用题库</span>
          <strong>{{ banksLoading ? '—' : banks.length }}</strong>
          <small>个题库</small>
        </div>
        <div class="hero-metric is-accent">
          <span>当前错题</span>
          <strong>{{ wrongCountText }}</strong>
          <small>道待复习</small>
        </div>
        <div class="hero-metric">
          <span>学习进度</span>
          <strong>{{ selectedBank ? `${selectedProgress}%` : '—' }}</strong>
          <small>当前题库</small>
        </div>
      </div>
    </section>

    <section class="wrong-workspace">
      <header class="workspace-header">
        <div>
          <span>REVIEW WORKSPACE</span>
          <h2>选择本次复习范围</h2>
          <p>错题本按题库独立整理，切换题库即可查看对应的错题情况。</p>
        </div>
        <ElButton :loading="banksLoading || detailLoading" @click="refreshAll">
          <ElIcon><Refresh /></ElIcon>
          刷新数据
        </ElButton>
      </header>

      <div v-if="!banksLoading && banks.length === 0" class="empty-library">
        <span
          ><ElIcon><Collection /></ElIcon
        ></span>
        <h3>还没有可以复习的题库</h3>
        <p>先创建或加入题库，完成练习后，错题会自动汇集到这里。</p>
        <ElButton type="primary" @click="goToBanks">前往我的题库</ElButton>
      </div>

      <div v-else class="workspace-grid">
        <main class="review-panel">
          <div class="bank-picker">
            <div>
              <strong>当前题库</strong>
              <small>选择后自动统计其中的错题</small>
            </div>
            <ElSelect
              v-model="selectedBankId"
              filterable
              class="bank-select"
              :loading="banksLoading"
              placeholder="请选择题库"
            >
              <ElOption v-for="item in banks" :key="item.id" :label="item.name" :value="item.id">
                <div class="bank-option">
                  <span>{{ item.name }}</span>
                  <small>{{ item.totalCount || 0 }} 题</small>
                </div>
              </ElOption>
            </ElSelect>
          </div>

          <div v-if="detailLoading" class="detail-box"><ElSkeleton animated :rows="5" /></div>
          <div v-else-if="detailError" class="detail-error">
            <ElIcon><WarningFilled /></ElIcon>
            <div
              ><strong>错题数据暂时没有加载成功</strong><span>{{ detailError }}</span></div
            >
            <ElButton link type="primary" @click="reloadSelectedBank">重新加载</ElButton>
          </div>

          <template v-else-if="selectedBank">
            <article class="selected-bank-card">
              <div class="bank-heading">
                <span class="bank-icon"
                  ><ElIcon><Notebook /></ElIcon
                ></span>
                <div>
                  <div class="bank-meta">
                    <ElTag size="small" effect="light" round>{{
                      selectedBank.subjectName || '综合题库'
                    }}</ElTag>
                    <span>{{ selectedBank.categoryName || '全部章节' }}</span>
                  </div>
                  <h3>{{ selectedBank.name }}</h3>
                  <p>{{ selectedBank.description || '专注薄弱知识点，逐题完成订正与巩固。' }}</p>
                </div>
              </div>
              <div class="progress-title">
                <span>题库完成进度</span><strong>{{ selectedProgress }}%</strong>
              </div>
              <ElProgress
                :percentage="selectedProgress"
                :stroke-width="9"
                :show-text="false"
                color="#f97316"
              />
              <div class="wrong-stats">
                <div
                  ><span class="dot total"></span><small>当前错题</small
                  ><strong>{{ activeWrongCount }}</strong></div
                >
                <div
                  ><span class="dot auto"></span><small>答错收录</small
                  ><strong>{{ automaticWrongCount }}</strong></div
                >
                <div
                  ><span class="dot manual"></span><small>手动保留</small
                  ><strong>{{ manualKeptCount }}</strong></div
                >
                <div
                  ><span class="dot studied"></span><small>已学习</small
                  ><strong
                    >{{ selectedBank.studiedCount || 0 }}/{{ selectedBank.totalCount || 0 }}</strong
                  ></div
                >
              </div>
            </article>

            <div v-if="activeWrongCount === 0" class="clean-state">
              <ElIcon><CircleCheck /></ElIcon>
              <div
                ><strong>这个题库暂时没有待复习错题</strong
                ><p>继续练习新题；出现答错或手动加入后，这里会自动更新。</p></div
              >
              <ElButton @click="goPractice">去练新题</ElButton>
            </div>

            <div class="action-grid">
              <article class="action-card">
                <span class="action-icon review"
                  ><ElIcon><VideoPlay /></ElIcon
                ></span>
                <div
                  ><small>在线复习</small><h3>逐题重做，立即核对</h3
                  ><p>进入错题模式，只练当前题库中仍需巩固的题目。</p></div
                >
                <ElButton type="primary" :disabled="!canReview" @click="enterWrongBook"
                  >开始复习<ElIcon><ArrowRight /></ElIcon
                ></ElButton>
              </article>
              <article class="action-card">
                <span class="action-icon export"
                  ><ElIcon><Download /></ElIcon
                ></span>
                <div
                  ><small>打印复习</small><h3>导出错题本 PDF</h3
                  ><p>按照题库原顺序排版，适合离线重做和集中订正。</p></div
                >
                <div class="export-setting">
                  <div
                    ><strong>附答案与解析</strong><small>{{ answerSheetHint }}</small></div
                  >
                  <ElSwitch v-model="includeAnswerSheet" aria-label="附答案与解析" />
                </div>
                <ElButton :loading="exporting" :disabled="!canReview" @click="exportWrongBook"
                  >导出复习卷</ElButton
                >
              </article>
            </div>

            <div v-if="lastExport" class="export-result">
              <ElIcon><DocumentChecked /></ElIcon>
              最近导出 {{ lastExport.questionCount }} 道错题
              <template v-if="lastExport.paperCode">
                · 试卷编号 {{ lastExport.paperCode }}</template
              >
            </div>
          </template>
        </main>

        <aside class="rules-panel">
          <header>
            <span
              ><ElIcon><InfoFilled /></ElIcon
            ></span>
            <div><small>错题本规则</small><h2>什么时候加入，什么时候退出？</h2></div>
          </header>
          <div class="rule-list">
            <div v-for="rule in wrongBookRules" :key="rule.number" class="rule-item">
              <span>{{ rule.number }}</span>
              <div
                ><strong>{{ rule.title }}</strong
                ><p>{{ rule.description }}</p></div
              >
            </div>
          </div>
          <div class="export-rule"
            ><strong>导出范围</strong
            ><p>只导出当前所选题库中仍在错题本的题目，并按照题库原有顺序排列。</p></div
          >
          <div class="review-tip"
            ><ElIcon><MagicStick /></ElIcon
            ><p><strong>建议：</strong>先关闭答案完成一遍，再带着解析复盘。</p></div
          >
        </aside>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
  import { fetchBankDetail, fetchBankList, fetchExportWrongBookPdf } from '@/api/bigo'
  import {
    ArrowRight,
    CircleCheck,
    Collection,
    DocumentChecked,
    Download,
    InfoFilled,
    MagicStick,
    Notebook,
    Refresh,
    VideoPlay,
    WarningFilled
  } from '@element-plus/icons-vue'

  defineOptions({ name: 'BigoUserWrongBook' })

  const router = useRouter()
  const banks = ref<Api.Bigo.BankItem[]>([])
  const selectedBankId = ref<number>()
  const selectedBankDetail = ref<Api.Bigo.BankDetail>()
  const banksLoading = ref(false)
  const detailLoading = ref(false)
  const detailError = ref('')
  const exporting = ref(false)
  const includeAnswerSheet = ref(true)
  const lastExport = ref<{ questionCount: number; paperCode: string }>()
  let detailRequestVersion = 0

  const wrongBookRules = [
    {
      number: '01',
      title: '答错自动收录',
      description: '题目提交后被判定为错误，会自动进入所属题库的错题本。'
    },
    {
      number: '02',
      title: '支持主动加入',
      description: '遇到不确定或值得反复看的题目，可以在刷题页手动加入。'
    },
    {
      number: '03',
      title: '掌握后动态退出',
      description: '自动收录的错题重新答对后会退出；手动加入的题目仍会保留。'
    }
  ]

  const selectedBank = computed(() => banks.value.find((item) => item.id === selectedBankId.value))
  const selectedProgress = computed(() => {
    const value = Number(selectedBankDetail.value?.progress ?? selectedBank.value?.progress ?? 0)
    return Math.max(0, Math.min(100, Math.round(value)))
  })
  const wrongQuestions = computed(() =>
    (selectedBankDetail.value?.questions || []).filter((item) => item.inWrongBook === true)
  )
  const activeWrongCount = computed(() => wrongQuestions.value.length)
  const automaticWrongCount = computed(
    () => wrongQuestions.value.filter((item) => item.correct === false).length
  )
  const manualKeptCount = computed(
    () => wrongQuestions.value.filter((item) => item.correct !== false).length
  )
  const wrongCountText = computed(() =>
    !selectedBank.value || banksLoading.value || detailLoading.value
      ? '—'
      : String(activeWrongCount.value)
  )
  const canReview = computed(() =>
    Boolean(
      selectedBankId.value &&
      !detailLoading.value &&
      !detailError.value &&
      activeWrongCount.value > 0
    )
  )
  const answerSheetHint = computed(() =>
    includeAnswerSheet.value ? 'PDF 末尾附完整参考答案' : '仅导出题目，适合独立作答'
  )

  const loadSelectedBank = async (bankId?: number) => {
    const requestVersion = ++detailRequestVersion
    selectedBankDetail.value = undefined
    detailError.value = ''
    lastExport.value = undefined
    if (!bankId) return
    detailLoading.value = true
    try {
      const detail = await fetchBankDetail(bankId)
      if (requestVersion === detailRequestVersion) selectedBankDetail.value = detail
    } catch (error) {
      if (requestVersion === detailRequestVersion)
        detailError.value = error instanceof Error ? error.message : '请稍后重试'
    } finally {
      if (requestVersion === detailRequestVersion) detailLoading.value = false
    }
  }

  const loadBanks = async () => {
    banksLoading.value = true
    try {
      const currentBankId = selectedBankId.value
      banks.value = await fetchBankList('all')
      const nextBankId = banks.value.some((item) => item.id === currentBankId)
        ? currentBankId
        : banks.value[0]?.id
      if (nextBankId === selectedBankId.value) await loadSelectedBank(nextBankId)
      else selectedBankId.value = nextBankId
    } catch (error) {
      ElMessage.error(error instanceof Error ? error.message : '题库加载失败')
    } finally {
      banksLoading.value = false
    }
  }

  const enterWrongBook = () => {
    if (!selectedBankId.value || activeWrongCount.value === 0)
      return ElMessage.info('当前题库还没有待复习错题')
    router.push({
      name: 'UserPractice',
      params: { bankId: String(selectedBankId.value) },
      query: { mode: 'wrong' }
    })
  }
  const goPractice = () =>
    selectedBankId.value &&
    router.push({
      name: 'UserPractice',
      params: { bankId: String(selectedBankId.value) },
      query: { mode: 'sequential' }
    })
  const goToBanks = () => router.push({ name: 'UserBanks' })
  const refreshAll = () => loadBanks()
  const reloadSelectedBank = () => void loadSelectedBank(selectedBankId.value)

  const exportWrongBook = async () => {
    const bankId = selectedBankId.value
    if (!bankId || activeWrongCount.value === 0)
      return ElMessage.info('当前题库还没有可以导出的错题')
    exporting.value = true
    try {
      const result = await fetchExportWrongBookPdf(bankId, {
        includeAnswerSheet: includeAnswerSheet.value
      })
      const bankName = selectedBank.value?.name || '错题本'
      const url = URL.createObjectURL(result.blob)
      const anchor = document.createElement('a')
      anchor.href = url
      anchor.download = `${bankName}-错题本.pdf`
      document.body.appendChild(anchor)
      anchor.click()
      anchor.remove()
      URL.revokeObjectURL(url)
      lastExport.value = result
      ElMessage.success(
        `错题本已导出，共 ${result.questionCount} 题${result.paperCode ? `，编号 ${result.paperCode}` : ''}`
      )
    } catch (error) {
      ElMessage.error(error instanceof Error ? error.message : '导出错题本失败')
    } finally {
      exporting.value = false
    }
  }

  watch(selectedBankId, (bankId) => void loadSelectedBank(bankId))
  onMounted(() => void loadBanks())
</script>

<style scoped>
  .wrong-book-page {
    min-height: 100%;
    padding: 24px;
    background:
      radial-gradient(circle at 88% 2%, rgba(251, 146, 60, 0.11), transparent 28%),
      linear-gradient(180deg, #fffaf3 0, transparent 360px);
  }
  .wrong-hero {
    position: relative;
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 32px;
    align-items: center;
    min-height: 226px;
    padding: 34px 38px;
    overflow: hidden;
    color: #fff;
    background:
      radial-gradient(circle at 88% 12%, rgba(251, 146, 60, 0.33), transparent 28%),
      linear-gradient(135deg, #111827, #334155);
    border-radius: 18px;
    box-shadow: 0 20px 48px rgba(15, 23, 42, 0.14);
  }
  .wrong-hero::after {
    position: absolute;
    right: -80px;
    bottom: -120px;
    width: 300px;
    height: 300px;
    content: '';
    border: 52px solid rgba(255, 255, 255, 0.035);
    border-radius: 50%;
  }
  .hero-copy {
    position: relative;
    z-index: 1;
    max-width: 680px;
  }
  .hero-kicker {
    display: inline-flex;
    gap: 7px;
    align-items: center;
    padding: 6px 11px;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.08em;
    color: #fed7aa;
    background: rgba(249, 115, 22, 0.13);
    border: 1px solid rgba(251, 146, 60, 0.26);
    border-radius: 999px;
  }
  .hero-copy h1 {
    margin: 18px 0 10px;
    font-size: clamp(28px, 3vw, 40px);
    font-weight: 800;
    line-height: 1.18;
    letter-spacing: -0.03em;
  }
  .hero-copy p {
    max-width: 620px;
    margin: 0;
    font-size: 15px;
    line-height: 1.8;
    color: #cbd5e1;
  }
  .hero-metrics {
    position: relative;
    z-index: 1;
    display: grid;
    grid-template-columns: repeat(3, 126px);
    gap: 10px;
  }
  .hero-metric {
    display: flex;
    flex-direction: column;
    min-height: 118px;
    padding: 17px;
    background: rgba(255, 255, 255, 0.075);
    border: 1px solid rgba(255, 255, 255, 0.12);
    border-radius: 12px;
    backdrop-filter: blur(8px);
  }
  .hero-metric.is-accent {
    background: rgba(249, 115, 22, 0.15);
    border-color: rgba(251, 146, 60, 0.32);
  }
  .hero-metric span {
    font-size: 12px;
    color: #cbd5e1;
  }
  .hero-metric strong {
    margin-top: 10px;
    font-size: 28px;
    font-weight: 800;
    line-height: 1;
  }
  .hero-metric small {
    margin-top: 8px;
    font-size: 11px;
    color: #94a3b8;
  }
  .wrong-workspace {
    margin-top: 18px;
    padding: 22px;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 16px;
    box-shadow: 0 14px 34px rgba(15, 23, 42, 0.055);
  }
  .workspace-header {
    display: flex;
    gap: 20px;
    align-items: flex-start;
    justify-content: space-between;
    padding-bottom: 18px;
    border-bottom: 1px solid #eef2f7;
  }
  .workspace-header span {
    font-size: 11px;
    font-weight: 800;
    letter-spacing: 0.13em;
    color: #f97316;
  }
  .workspace-header h2 {
    margin: 5px 0 3px;
    font-size: 22px;
    font-weight: 800;
    color: #111827;
  }
  .workspace-header p {
    margin: 0;
    font-size: 13px;
    color: #64748b;
  }
  .workspace-header :deep(.el-icon) {
    margin-right: 5px;
  }
  .workspace-grid {
    display: grid;
    grid-template-columns: minmax(0, 1.55fr) minmax(300px, 0.72fr);
    gap: 18px;
    margin-top: 20px;
  }
  .review-panel {
    min-width: 0;
  }
  .bank-picker {
    display: flex;
    gap: 18px;
    align-items: center;
    justify-content: space-between;
    padding: 15px 16px;
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
  }
  .bank-picker > div {
    display: flex;
    flex-direction: column;
  }
  .bank-picker strong {
    font-size: 14px;
    color: #1f2937;
  }
  .bank-picker small {
    margin-top: 4px;
    font-size: 12px;
    color: #94a3b8;
  }
  .bank-select {
    width: min(100%, 430px);
  }
  .bank-select :deep(.el-select__wrapper) {
    min-height: 42px;
    background: #fff;
    border-radius: 9px;
    box-shadow: 0 0 0 1px #dbe2ea inset;
  }
  .bank-option {
    display: flex;
    gap: 20px;
    align-items: center;
    justify-content: space-between;
    width: 100%;
  }
  .detail-box,
  .detail-error {
    margin-top: 14px;
    padding: 22px;
    border: 1px solid #e5e7eb;
    border-radius: 12px;
  }
  .detail-error {
    display: flex;
    gap: 12px;
    align-items: center;
    color: #b45309;
    background: #fffbeb;
    border-color: #fde68a;
  }
  .detail-error > div {
    display: flex;
    flex: 1;
    flex-direction: column;
  }
  .detail-error span {
    margin-top: 3px;
    font-size: 12px;
  }
  .selected-bank-card {
    margin-top: 14px;
    padding: 20px;
    border: 1px solid #e5e7eb;
    border-radius: 14px;
  }
  .bank-heading {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    gap: 14px;
  }
  .bank-icon,
  .action-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 48px;
    height: 48px;
    font-size: 23px;
    color: #ea580c;
    background: #fff7ed;
    border: 1px solid #fed7aa;
    border-radius: 11px;
  }
  .bank-meta {
    display: flex;
    gap: 8px;
    align-items: center;
    font-size: 12px;
    color: #94a3b8;
  }
  .bank-heading h3 {
    margin: 7px 0 4px;
    overflow: hidden;
    font-size: 19px;
    font-weight: 800;
    color: #111827;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .bank-heading p {
    margin: 0;
    overflow: hidden;
    font-size: 13px;
    color: #64748b;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .progress-title {
    display: flex;
    justify-content: space-between;
    margin: 19px 0 8px;
    font-size: 12px;
    color: #64748b;
  }
  .progress-title strong {
    color: #1f2937;
  }
  .wrong-stats {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 8px;
    margin-top: 18px;
  }
  .wrong-stats > div {
    position: relative;
    display: flex;
    flex-direction: column;
    padding: 12px 13px;
    background: #f8fafc;
    border: 1px solid #eef2f7;
    border-radius: 10px;
  }
  .wrong-stats small {
    padding-left: 12px;
    color: #64748b;
  }
  .wrong-stats strong {
    margin-top: 7px;
    font-size: 19px;
    font-weight: 800;
    color: #1f2937;
  }
  .dot {
    position: absolute;
    top: 17px;
    left: 13px;
    width: 6px;
    height: 6px;
    background: #f97316;
    border-radius: 50%;
  }
  .dot.auto {
    background: #ef4444;
  }
  .dot.manual {
    background: #8b5cf6;
  }
  .dot.studied {
    background: #0ea5e9;
  }
  .clean-state {
    display: flex;
    gap: 13px;
    align-items: center;
    margin-top: 14px;
    padding: 15px 17px;
    color: #166534;
    background: #f0fdf4;
    border: 1px solid #bbf7d0;
    border-radius: 12px;
  }
  .clean-state > .el-icon {
    font-size: 25px;
  }
  .clean-state > div {
    flex: 1;
  }
  .clean-state p {
    margin: 3px 0 0;
    font-size: 12px;
    color: #4d7c5b;
  }
  .action-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
    margin-top: 14px;
  }
  .action-card {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    gap: 13px;
    padding: 18px;
    border: 1px solid #e5e7eb;
    border-radius: 14px;
    transition: 0.18s ease;
  }
  .action-card:hover {
    border-color: #cbd5e1;
    box-shadow: 0 12px 24px rgba(15, 23, 42, 0.06);
    transform: translateY(-1px);
  }
  .action-icon {
    width: 40px;
    height: 40px;
    font-size: 20px;
    color: #2563eb;
    background: #eff6ff;
    border-color: #dbeafe;
    border-radius: 9px;
  }
  .action-icon.export {
    color: #7c3aed;
    background: #f5f3ff;
    border-color: #ede9fe;
  }
  .action-card small {
    color: #64748b;
  }
  .action-card h3 {
    margin: 3px 0 5px;
    font-size: 16px;
    color: #111827;
  }
  .action-card p {
    margin: 0;
    font-size: 12px;
    line-height: 1.65;
    color: #64748b;
  }
  .action-card > .el-button,
  .export-setting {
    grid-column: 1 / -1;
    width: 100%;
  }
  .action-card > .el-button .el-icon {
    margin-left: 5px;
  }
  .export-setting {
    display: flex;
    gap: 12px;
    align-items: center;
    justify-content: space-between;
    padding: 10px 11px;
    background: #fafafa;
    border-radius: 9px;
  }
  .export-setting > div {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }
  .export-setting strong {
    font-size: 12px;
  }
  .export-setting small {
    margin-top: 2px;
    overflow: hidden;
    font-size: 10px;
    color: #94a3b8;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .export-result {
    display: flex;
    gap: 7px;
    align-items: center;
    margin-top: 12px;
    padding: 10px 13px;
    font-size: 12px;
    color: #166534;
    background: #f0fdf4;
    border-radius: 9px;
  }
  .rules-panel {
    align-self: start;
    padding: 20px;
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 14px;
  }
  .rules-panel > header {
    display: flex;
    gap: 11px;
    align-items: center;
    padding-bottom: 16px;
    border-bottom: 1px solid #e2e8f0;
  }
  .rules-panel > header > span {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 39px;
    height: 39px;
    font-size: 19px;
    color: #f97316;
    background: #fff7ed;
    border: 1px solid #fed7aa;
    border-radius: 9px;
  }
  .rules-panel header small {
    font-weight: 800;
    color: #f97316;
  }
  .rules-panel header h2 {
    margin: 3px 0 0;
    font-size: 15px;
    color: #1f2937;
  }
  .rule-item {
    position: relative;
    display: grid;
    grid-template-columns: 34px minmax(0, 1fr);
    gap: 11px;
    padding: 17px 0;
  }
  .rule-item > span {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 34px;
    height: 34px;
    font-size: 11px;
    font-weight: 800;
    color: #475569;
    background: #fff;
    border: 1px solid #dbe2ea;
    border-radius: 50%;
  }
  .rule-item:not(:last-child)::after {
    position: absolute;
    bottom: -3px;
    left: 16px;
    width: 1px;
    height: 22px;
    content: '';
    background: #dbe2ea;
  }
  .rule-item strong {
    font-size: 13px;
    color: #1f2937;
  }
  .rule-item p {
    margin: 5px 0 0;
    font-size: 12px;
    line-height: 1.65;
    color: #64748b;
  }
  .export-rule,
  .review-tip {
    padding: 13px;
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 10px;
  }
  .export-rule p,
  .review-tip p {
    margin: 5px 0 0;
    font-size: 12px;
    line-height: 1.65;
    color: #64748b;
  }
  .review-tip {
    display: flex;
    gap: 9px;
    margin-top: 12px;
    color: #92400e;
    background: #fffbeb;
    border-color: #fde68a;
  }
  .review-tip p {
    margin: 0;
    color: #92400e;
  }
  .empty-library {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 64px 20px;
    text-align: center;
  }
  .empty-library > span {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 64px;
    height: 64px;
    font-size: 29px;
    color: #f97316;
    background: #fff7ed;
    border: 1px solid #fed7aa;
    border-radius: 16px;
  }
  .empty-library h3 {
    margin: 18px 0 7px;
    font-size: 18px;
  }
  .empty-library p {
    margin: 0 0 18px;
    color: #64748b;
  }
  @media (max-width: 1180px) {
    .wrong-hero,
    .workspace-grid {
      grid-template-columns: 1fr;
    }
    .hero-metrics {
      grid-template-columns: repeat(3, minmax(0, 1fr));
    }
  }
  @media (max-width: 768px) {
    .wrong-book-page {
      padding: 12px;
    }
    .wrong-hero {
      min-height: auto;
      padding: 24px 20px;
      border-radius: 14px;
    }
    .hero-copy h1 {
      font-size: 28px;
    }
    .hero-metrics {
      grid-template-columns: 1fr;
    }
    .hero-metric {
      display: grid;
      grid-template-columns: 1fr auto;
      min-height: 78px;
      padding: 14px 16px;
    }
    .hero-metric strong {
      grid-row: 1 / 3;
      grid-column: 2;
      align-self: center;
      margin: 0;
    }
    .wrong-workspace {
      padding: 16px;
    }
    .workspace-header,
    .bank-picker {
      align-items: stretch;
      flex-direction: column;
    }
    .workspace-header > .el-button,
    .bank-select {
      width: 100%;
    }
    .wrong-stats,
    .action-grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
    .clean-state {
      align-items: flex-start;
      flex-wrap: wrap;
    }
    .clean-state > .el-button {
      width: 100%;
    }
  }
  @media (max-width: 480px) {
    .wrong-stats,
    .action-grid {
      grid-template-columns: 1fr;
    }
    .bank-heading p {
      white-space: normal;
    }
  }
</style>
