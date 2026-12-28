<template>
  <ElDialog
    v-model="visible"
    :title="receipt ? '卡片已保存' : cardId ? '编辑记忆卡片' : '新建记忆卡片'"
    class="bigo-bounded-dialog"
    width="min(600px, calc(100vw - 24px))"
    append-to-body
    align-center
    :close-on-click-modal="false"
    :show-close="!saving"
    :close-on-press-escape="!saving"
    :before-close="beforeClose"
    @closed="emit('close')"
  >
    <section v-if="receipt" class="card-receipt">
      <div class="receipt-mark"
        ><ElIcon><CircleCheck /></ElIcon>AI 已生成答案并保存</div
      >
      <div class="receipt-question" v-html="memoryMarkup(draft.question)" />
      <div class="answer-preview" v-html="memoryMarkup(draft.answer)" />
      <small>请核对 AI 答案，如有遗漏可直接修订。</small>
    </section>
    <div v-else class="card-form">
      <div>
        <label for="memory-question">正面 · 问题</label>
        <ElInput
          id="memory-question"
          v-model="draft.question"
          type="textarea"
          :autosize="{ minRows: 2, maxRows: 6 }"
          placeholder="例如：cot x 的原函数是什么？"
          maxlength="2000"
          :disabled="saving"
        />
        <div
          v-if="hasMath(draft.question)"
          class="math-preview"
          v-html="memoryMarkup(draft.question)"
        />
      </div>
      <div>
        <label for="memory-answer">背面 · 答案 <span>可留空</span></label>
        <ElInput
          id="memory-answer"
          v-model="draft.answer"
          type="textarea"
          :autosize="{ minRows: 3, maxRows: 8 }"
          placeholder="自己写答案，或留空让 AI 补全。支持 Markdown 和 $公式$。"
          maxlength="6000"
          :disabled="saving"
        />
        <p v-if="autoAnswer" class="ai-hint"
          ><ElIcon><MagicStick /></ElIcon>保存时仅将问题发送给已配置的 AI，自动填写答案。</p
        >
        <div
          v-else-if="hasMath(draft.answer)"
          class="math-preview"
          v-html="memoryMarkup(draft.answer)"
        />
      </div>
      <div class="field-pair">
        <div>
          <label for="memory-topic">分类 <span>可选</span></label>
          <ElInput
            id="memory-topic"
            v-model="draft.topic"
            placeholder="例如：高数"
            maxlength="40"
            :disabled="saving"
          />
        </div>
        <div>
          <label for="memory-date">{{ cardId ? '下次复习' : '首次复习' }}</label>
          <ElDatePicker
            id="memory-date"
            v-model="draft.nextReviewDate"
            type="date"
            value-format="YYYY-MM-DD"
            :editable="false"
            :clearable="false"
            :disabled="saving"
            style="width: 100%"
          />
        </div>
      </div>
      <div class="schedule-box">
        <button
          type="button"
          class="schedule-toggle"
          :aria-expanded="expanded"
          @click="expanded = !expanded"
        >
          <ElIcon><Clock /></ElIcon>复习间隔
          <span v-if="gaps && !expanded"
            >未掌握 {{ draft.retryDays }} 天 · 掌握 {{ gaps.join(' / ') }} 天</span
          >
          <ElIcon :class="{ rotated: expanded }"><ArrowDown /></ElIcon>
        </button>
        <ElCollapseTransition>
          <div v-show="expanded" class="schedule-fields">
            <div class="field-pair">
              <div>
                <label for="memory-retry">未掌握后（天）</label>
                <ElInputNumber
                  id="memory-retry"
                  v-model="draft.retryDays"
                  :min="1"
                  :max="364"
                  :precision="0"
                  :disabled="saving"
                  controls-position="right"
                  style="width: 100%"
                />
              </div>
              <div>
                <label for="memory-gaps">连续掌握后（天）</label>
                <ElInput
                  id="memory-gaps"
                  v-model="gapText"
                  maxlength="72"
                  placeholder="3, 7, 14, 30"
                  :disabled="saving"
                />
              </div>
            </div>
            <p>从每次自评当天起算。连续掌握按顺序延长，最后一个间隔循环使用；未掌握则重新开始。</p>
          </div>
        </ElCollapseTransition>
      </div>
    </div>
    <template #footer>
      <div v-if="problem" role="alert" class="form-problem">{{ problem }}</div>
      <div v-if="receipt" class="form-actions">
        <ElButton @click="receipt = false">修订答案</ElButton>
        <ElButton type="primary" @click="visible = false">完成</ElButton>
      </div>
      <div v-else class="form-actions">
        <ElButton :disabled="saving" @click="beforeClose(() => (visible = false))">取消</ElButton>
        <ElButton type="primary" :loading="saving" :disabled="!draft.question.trim()" @click="save">
          <ElIcon v-if="autoAnswer && !saving"><MagicStick /></ElIcon>
          {{ autoAnswer ? (saving ? 'AI 生成中…' : 'AI 生成并保存') : '保存卡片' }}
        </ElButton>
      </div>
    </template>
  </ElDialog>
</template>

<script setup lang="ts">
  import { ArrowDown, CircleCheck, Clock, MagicStick } from '@element-plus/icons-vue'
  import { ElMessageBox } from 'element-plus'
  import { onBeforeRouteLeave } from 'vue-router'
  import { saveMemoryCard, type MemoryCard } from '@/api/memory-cards'
  import {
    memoryDraft,
    memoryDraftError,
    memoryMarkup,
    parseMemoryIntervals,
    sampleCard
  } from '@/utils/bigo/memory-cards'

  const props = defineProps<{ today: string; card?: MemoryCard; example?: boolean }>()
  const emit = defineEmits<{ saved: [card: MemoryCard]; close: [] }>()
  const visible = ref(true)
  const cardId = ref(props.card?.id)
  const draft = reactive(memoryDraft(props.today, props.card))
  if (props.example) Object.assign(draft, sampleCard)
  const gapText = ref(draft.intervals.join(', '))
  const gaps = computed(() => parseMemoryIntervals(gapText.value, draft.retryDays))
  const expanded = ref(false)
  const saving = ref(false)
  const receipt = ref(false)
  const problem = ref('')
  const autoAnswer = computed(() => !draft.answer.trim())
  const snapshot = () => JSON.stringify([draft, gapText.value])
  let savedDraft = snapshot()
  const hasMath = (value: string) => /\$|\\\(|\\\[/.test(value)

  async function canClose() {
    if (saving.value) return false
    if (!visible.value || snapshot() === savedDraft) return true
    try {
      await ElMessageBox.confirm('当前修改还没保存，确定放弃吗？', '放弃修改', {
        confirmButtonText: '放弃',
        cancelButtonText: '继续编辑'
      })
      return true
    } catch {
      return false
    }
  }
  async function beforeClose(done: () => void) {
    if (await canClose()) done()
  }
  onBeforeRouteLeave(canClose)

  async function save() {
    if (saving.value || receipt.value) return
    problem.value = memoryDraftError(draft, gapText.value)
    if (problem.value || !gaps.value) {
      expanded.value = true
      return
    }
    const generated = autoAnswer.value
    saving.value = true
    try {
      const result = await saveMemoryCard(
        {
          ...draft,
          intervals: gaps.value,
          question: draft.question.trim(),
          answer: draft.answer.trim(),
          topic: draft.topic.trim()
        },
        cardId.value
      )
      cardId.value = result.id
      Object.assign(draft, memoryDraft(props.today, result))
      savedDraft = snapshot()
      emit('saved', result)
      if (generated) receipt.value = true
      else visible.value = false
    } catch (err) {
      problem.value = err instanceof Error ? err.message : '保存失败，请重试'
    } finally {
      saving.value = false
    }
  }
</script>

<style scoped lang="scss">
  .card-form,
  .card-receipt {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 18px;
    color: var(--el-text-color-primary);
  }

  label {
    display: block;
    margin-bottom: 8px;
    font-size: 14px;
    font-weight: 550;
  }

  label span,
  small {
    font-size: 12px;
    font-weight: 400;
    color: var(--el-text-color-secondary);
  }

  .field-pair {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1.25fr);
    gap: 14px;
  }

  .field-pair > div {
    min-width: 0;
  }

  .field-pair :deep(.el-date-editor) {
    min-width: 0;
    max-width: 100%;
  }

  .ai-hint,
  .schedule-fields p {
    margin: 8px 0 0;
    font-size: 12px;
    line-height: 1.7;
    color: var(--el-text-color-secondary);
  }

  .ai-hint .el-icon {
    margin-right: 5px;
    color: var(--el-color-primary);
    vertical-align: -2px;
  }

  .math-preview,
  .answer-preview,
  .receipt-question {
    min-width: 0;
    overflow: auto;
    line-height: 1.8;
    overflow-wrap: anywhere;

    :deep(.katex-display) {
      padding-block: 4px;
      margin: 0.45em 0;
      overflow: auto hidden;
    }

    :deep(p) {
      margin: 0;
    }
  }

  .math-preview,
  .answer-preview {
    padding: 10px 14px;
    background: var(--el-fill-color-light);
    border-radius: 10px;
  }

  .math-preview {
    max-height: 145px;
    margin-top: 7px;
  }

  .answer-preview {
    font-size: 16px;
  }

  .receipt-question {
    font-size: 18px;
    font-weight: 550;
  }

  .receipt-mark {
    display: flex;
    gap: 8px;
    align-items: center;
    color: var(--el-color-success);
  }

  .schedule-box {
    padding: 0 12px;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 10px;
  }

  .schedule-toggle {
    display: flex;
    gap: 8px;
    align-items: center;
    width: 100%;
    padding: 13px 0;
    font-size: 13px;
    font-weight: 500;
    color: inherit;
    text-align: left;
    cursor: pointer;
    background: none;
    border: 0;
  }

  .schedule-toggle span {
    min-width: 0;
    overflow: hidden;
    font-size: 12px;
    font-weight: 400;
    color: var(--el-text-color-secondary);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .schedule-toggle .el-icon:last-child {
    margin-left: auto;
  }

  .rotated {
    transform: rotate(180deg);
  }

  .schedule-fields {
    padding: 4px 0 12px;
  }

  .form-problem {
    margin: 0 0 10px;
    line-height: 1.6;
    color: var(--el-color-danger);
    text-align: left;
  }

  .form-actions {
    display: flex;
    justify-content: flex-end;
  }

  .form-actions .el-icon {
    margin-right: 5px;
  }

  @media (width <= 510px) {
    .field-pair {
      grid-template-columns: minmax(0, 1fr) minmax(0, 1.4fr);
      gap: 10px;
    }

    .schedule-toggle span {
      flex: 1;
    }

    .card-form {
      gap: 14px;
    }

    .form-actions .el-button {
      height: 42px;
    }

    label {
      font-size: 13px;
    }

    .schedule-fields .field-pair {
      grid-template-columns: 1fr;
    }
  }
</style>
