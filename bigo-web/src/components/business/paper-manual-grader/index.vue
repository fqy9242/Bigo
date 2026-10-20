<template>
  <ElDialog
    :model-value="true"
    title="手动判题"
    width="min(880px, 96vw)"
    append-to-body
    :close-on-click-modal="false"
    :close-on-press-escape="!saving"
    :before-close="requestClose"
  >
    <div class="manual-grader">
      <p class="manual-help">
        无需上传答卷，不调用 AI。做对记满分，做错记 0 分；保存后生成一条新的阅卷记录。
      </p>
      <p v-if="sourceType === 'wrong_book'" class="manual-help">
        做对推进复习轮次，做错重新开始；与上一条可靠结果相同的题目不会重复推进。
      </p>
      <ElSkeleton v-if="loading" :rows="5" animated />
      <ElAlert v-if="error" :title="error" type="error" :closable="false" />
      <ElButton v-if="!form && !loading" @click="loadForm">重新读取题目</ElButton>
      <template v-if="form">
        <div class="manual-progress" role="status">
          <strong
            >{{ progress.correct + progress.wrong }} / {{ form.questions.length }} 题已标记</strong
          >
          <span
            >做对 {{ progress.correct }} · 做错 {{ progress.wrong }} · 未标记
            {{ progress.remaining }}</span
          >
          <span>得分 {{ progress.score }} / {{ form.totalScore }}</span>
        </div>
        <div v-if="progress.remaining" class="bulk-actions">
          <span>其余未标记题目：</span>
          <ElButton size="small" :disabled="saving" @click="markRemaining(true)">全部做对</ElButton>
          <ElButton size="small" :disabled="saving" @click="markRemaining(false)"
            >全部做错</ElButton
          >
        </div>
        <div class="manual-questions">
          <article v-for="question in form.questions" :key="question.id" class="manual-question">
            <header>
              <strong
                >第 {{ question.index }} 题 <small>{{ question.maxScore }} 分</small></strong
              >
              <ElRadioGroup
                :model-value="verdicts[question.id]"
                :disabled="saving"
                :aria-label="`第 ${question.index} 题判题结果`"
                @update:model-value="markQuestion(question.id, $event === true)"
              >
                <ElRadioButton :value="true">做对了</ElRadioButton>
                <ElRadioButton :value="false">做错了</ElRadioButton>
              </ElRadioGroup>
            </header>
            <div
              class="markdown-body"
              v-highlight
              v-html="renderQuestionMarkdown(question.title)"
            />
            <div v-if="question.options?.length" class="question-options">
              <div
                v-for="(option, index) in question.options"
                :key="index"
                class="markdown-body"
                v-highlight
                v-html="renderQuestionMarkdown(option)"
              />
            </div>
            <div v-for="sub in question.subQuestions || []" :key="sub.id" class="sub-question">
              <div class="markdown-body" v-highlight v-html="renderQuestionMarkdown(sub.title)" />
            </div>
            <details class="reference-answer">
              <summary>查看参考答案与解析</summary>
              <div
                class="markdown-body"
                v-highlight
                v-html="renderQuestionMarkdown(question.answer || '未设置参考答案，请自行核对')"
              />
              <div
                v-if="question.analysis"
                class="markdown-body"
                v-highlight
                v-html="renderQuestionMarkdown(question.analysis)"
              />
              <div v-for="sub in question.subQuestions || []" :key="sub.id" class="sub-question">
                <strong>{{ sub.id }}</strong>
                <div
                  class="markdown-body"
                  v-highlight
                  v-html="renderQuestionMarkdown(sub.answer || '未设置')"
                />
                <div
                  v-if="sub.analysis"
                  class="markdown-body"
                  v-highlight
                  v-html="renderQuestionMarkdown(sub.analysis)"
                />
              </div>
            </details>
          </article>
        </div>
      </template>
    </div>
    <template #footer>
      <div class="manual-footer">
        <ElButton :disabled="saving" @click="requestClose()">取消</ElButton>
        <ElButton
          type="primary"
          :loading="saving"
          :disabled="loading || !form || progress.remaining > 0"
          @click="save"
        >
          保存判题结果
        </ElButton>
      </div>
    </template>
  </ElDialog>
</template>

<script setup lang="ts">
  import { fetchManualPaperGradeForm, fetchSaveManualPaperGrade } from '@/api/bigo'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'
  import { createPaperGradeRequestKey } from '@/utils/bigo/paper-grade-task'
  import {
    buildManualPaperPayload,
    manualPaperProgress,
    type PaperManualVerdicts
  } from '@/utils/bigo/paper-manual-grade'

  const props = defineProps<{ paperId: number; sourceType: 'bank' | 'wrong_book' }>()
  const emit = defineEmits<{ close: []; saved: [result: Api.Bigo.PaperGradeResult] }>()
  const form = ref<Api.Bigo.ManualPaperGradeForm>()
  const verdicts = ref<PaperManualVerdicts>({})
  const loading = ref(false)
  const saving = ref(false)
  const dirty = ref(false)
  const error = ref('')
  const requestKey = ref('')
  const progress = computed(() => manualPaperProgress(form.value?.questions || [], verdicts.value))
  let revision = 0

  async function loadForm(): Promise<void> {
    const current = ++revision
    loading.value = true
    error.value = ''
    try {
      const loaded = await fetchManualPaperGradeForm(props.paperId)
      if (current !== revision) return
      form.value = loaded
      verdicts.value = Object.fromEntries(
        loaded.questions.map((question) => [question.id, question.correct ?? undefined])
      )
      dirty.value = false
      requestKey.value = ''
    } catch (cause) {
      if (current === revision)
        error.value = cause instanceof Error ? cause.message : '读取试卷题目失败'
    } finally {
      if (current === revision) loading.value = false
    }
  }

  function markQuestion(id: number, correct: boolean): void {
    if (saving.value || verdicts.value[id] === correct) return
    verdicts.value[id] = correct
    dirty.value = true
    requestKey.value = ''
  }

  function markRemaining(correct: boolean): void {
    for (const question of form.value?.questions || []) {
      if (verdicts.value[question.id] === undefined) markQuestion(question.id, correct)
    }
  }

  async function requestClose(done?: () => void): Promise<void> {
    if (saving.value) return
    if (dirty.value) {
      try {
        await ElMessageBox.confirm('当前标记尚未保存，确定关闭？', '未保存的判题', {
          confirmButtonText: '放弃并关闭',
          cancelButtonText: '继续标记'
        })
      } catch {
        return
      }
    }
    done?.()
    emit('close')
  }

  async function save(): Promise<void> {
    const currentForm = form.value
    if (!currentForm || saving.value) return
    error.value = ''
    try {
      if (!requestKey.value) requestKey.value = createPaperGradeRequestKey()
      const payload = buildManualPaperPayload(currentForm, verdicts.value, requestKey.value)
      saving.value = true
      const result = await fetchSaveManualPaperGrade(props.paperId, payload)
      dirty.value = false
      emit('saved', result)
    } catch (cause) {
      error.value = cause instanceof Error ? cause.message : '保存失败，标记已保留，请重试'
    } finally {
      saving.value = false
    }
  }

  onMounted(loadForm)
  onBeforeUnmount(() => {
    revision++
  })
</script>

<style scoped lang="scss">
  .manual-grader {
    display: grid;
    gap: 12px;
  }
  .manual-help {
    margin: 0;
    color: var(--el-text-color-secondary);
    font-size: 13px;
    line-height: 1.7;
  }
  .manual-progress {
    display: flex;
    flex-wrap: wrap;
    gap: 8px 18px;
    padding: 12px;
    background: var(--el-fill-color-light);
    border-radius: 8px;
    font-size: 13px;
  }
  .manual-progress strong {
    width: 100%;
  }
  .bulk-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
    font-size: 13px;
  }
  .manual-questions {
    display: grid;
    max-height: 58dvh;
    gap: 14px;
    overflow-y: auto;
    overscroll-behavior: contain;
    padding: 2px;
  }
  .manual-question {
    min-width: 0;
    padding: 16px;
    border: 1px solid var(--el-border-color-light);
    border-radius: 8px;
  }
  .manual-question header {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    margin-bottom: 12px;
  }
  .manual-question small {
    margin-left: 8px;
    color: var(--el-text-color-secondary);
    font-weight: 400;
  }
  .question-options,
  .sub-question {
    display: grid;
    gap: 6px;
    margin-top: 10px;
  }
  .reference-answer {
    margin-top: 12px;
    padding-top: 10px;
    border-top: 1px solid var(--el-border-color-lighter);
  }
  .reference-answer summary {
    cursor: pointer;
    color: var(--el-color-primary);
    margin-bottom: 10px;
  }
  .manual-footer {
    display: flex;
    gap: 8px;
    justify-content: flex-end;
  }
  .bulk-actions :deep(.el-button),
  .manual-footer :deep(.el-button) {
    margin-left: 0;
  }
  @media (max-width: 600px) {
    .manual-question {
      padding: 12px;
    }
    .manual-questions {
      max-height: 53dvh;
    }
  }
</style>
