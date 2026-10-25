<template>
  <ElDialog
    :model-value="modelValue"
    title="编辑本题"
    class="bigo-bounded-dialog"
    width="min(780px, 94vw)"
    append-to-body
    destroy-on-close
    :close-on-click-modal="false"
    :close-on-press-escape="!saving"
    :before-close="beforeClose"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div v-if="draft" class="question-edit-body">
      <p class="edit-hint">修改题库原题，保存后留在当前题目。历史作答和已导出的试卷不会被改写。</p>
      <ElTabs v-model="activeTab">
        <ElTabPane label="答案与解析" name="answer">
          <ElForm label-position="top" :disabled="saving">
            <div v-if="isChoice" class="original-options">
              <p>题库原始选项 · 未打乱，答案字母以此处为准</p>
              <div v-for="(option, index) in draft.options" :key="index" class="original-option">
                <span class="option-label">{{ optionLabel(index) }}</span>
                <span>{{ option }}</span>
                <small v-if="displayLabelFor(index)">刷题页显示 {{ displayLabelFor(index) }}</small>
              </div>
            </div>
            <ElFormItem label="正确答案 / 参考答案">
              <ElInput
                v-if="isChoice"
                v-model="draft.answer"
                placeholder="填写原始选项字母，例如 A；多选 A,C"
                :disabled="saving"
              />
              <BigoMarkdownEditor
                v-else
                v-model="draft.answer"
                :min-height="180"
                :upload-image="uploadImage"
                :disabled="saving"
                placeholder="参考答案，支持 Markdown、LaTeX 和图片"
              />
            </ElFormItem>
            <ElFormItem label="解析">
              <BigoMarkdownEditor
                v-model="draft.analysis"
                :min-height="180"
                :upload-image="uploadImage"
                :disabled="saving"
                placeholder="解析，支持 Markdown、LaTeX 和图片，可留空"
              />
            </ElFormItem>
            <section
              v-for="(item, index) in draft.subQuestions"
              :key="item.id"
              class="sub-question"
            >
              <h4>小问 {{ index + 1 }}</h4>
              <ElFormItem label="参考答案">
                <BigoMarkdownEditor
                  v-model="item.answer"
                  :min-height="140"
                  :upload-image="uploadImage"
                  :disabled="saving"
                />
              </ElFormItem>
              <ElFormItem label="解析">
                <BigoMarkdownEditor
                  v-model="item.analysis"
                  :min-height="140"
                  :upload-image="uploadImage"
                  :disabled="saving"
                />
              </ElFormItem>
            </section>
          </ElForm>
        </ElTabPane>
        <ElTabPane label="题干与选项" name="question">
          <ElForm label-position="top" :disabled="saving">
            <ElFormItem label="题干">
              <BigoMarkdownEditor
                v-model="draft.title"
                :min-height="220"
                :upload-image="uploadImage"
                :disabled="saving"
              />
            </ElFormItem>
            <ElFormItem label="章节">
              <ElInput v-model="draft.chapter" :disabled="saving" />
            </ElFormItem>
            <ElFormItem
              v-for="(_option, index) in draft.options"
              :key="index"
              :label="`选项 ${optionLabel(index)}`"
            >
              <ElInput
                v-model="draft.options[index]"
                type="textarea"
                :autosize="{ minRows: 1, maxRows: 5 }"
                :disabled="saving"
              />
            </ElFormItem>
            <ElFormItem
              v-for="(item, index) in draft.subQuestions"
              :key="item.id"
              :label="`小问 ${index + 1} 题干`"
            >
              <BigoMarkdownEditor
                v-model="item.title"
                :min-height="160"
                :upload-image="uploadImage"
                :disabled="saving"
              />
            </ElFormItem>
          </ElForm>
        </ElTabPane>
      </ElTabs>
      <ElAlert v-if="errorMessage" type="error" :title="errorMessage" :closable="false" />
    </div>
    <template #footer>
      <ElButton :disabled="saving" @click="emit('update:modelValue', false)">取消</ElButton>
      <ElButton type="primary" :loading="saving" :disabled="!draft" @click="saveQuestion"
        >保存修改</ElButton
      >
    </template>
  </ElDialog>
</template>

<script setup lang="ts">
  import { fetchUpdateQuestion, fetchUploadImage } from '@/api/bigo'
  import BigoMarkdownEditor from '@/components/business/bigo-markdown-editor/index.vue'
  import {
    buildPracticeQuestionUpdate,
    createPracticeQuestionDraft,
    type PracticeQuestionDraft
  } from '@/utils/bigo/practice-question-edit'

  const props = defineProps<{
    modelValue: boolean
    bankId: number
    question: Api.Bigo.QuestionItem
    displayOptions?: { label: string; originalLabel: string }[]
  }>()
  const emit = defineEmits<{
    'update:modelValue': [visible: boolean]
    saved: [question: Api.Bigo.QuestionItem, bankId: number]
  }>()
  const draft = ref<PracticeQuestionDraft>()
  const saving = ref(false)
  const activeTab = ref('answer')
  const errorMessage = ref('')
  const isChoice = computed(() => ['single', 'multi', 'judge'].includes(draft.value?.type || ''))
  const optionLabel = (index: number) => String.fromCharCode(65 + index)
  const displayLabelFor = (index: number) => {
    const original = optionLabel(index)
    const display = props.displayOptions?.find((option) => option.originalLabel === original)?.label
    return display && display !== original ? display : ''
  }
  const uploadImage = async (file: File) => (await fetchUploadImage(file)).url
  const beforeClose = (done: () => void) => {
    if (!saving.value) done()
  }

  watch(
    () => props.modelValue,
    (visible) => {
      if (!visible) return
      draft.value = createPracticeQuestionDraft(props.question)
      activeTab.value = 'answer'
      errorMessage.value = ''
    },
    { immediate: true }
  )

  const saveQuestion = async () => {
    if (saving.value || !draft.value) return
    const requestedBankId = props.bankId
    const requestedQuestionId = props.question.id
    errorMessage.value = ''
    saving.value = true
    try {
      const payload = buildPracticeQuestionUpdate(draft.value)
      const saved = await fetchUpdateQuestion(requestedBankId, requestedQuestionId, payload)
      emit('saved', saved, requestedBankId)
      emit('update:modelValue', false)
    } catch (error) {
      errorMessage.value = error instanceof Error ? error.message : '保存失败，请稍后重试'
    } finally {
      saving.value = false
    }
  }
</script>

<style scoped lang="scss">
  .edit-hint,
  .original-options p {
    margin: 0 0 12px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 1.7;
  }
  .original-options {
    margin-bottom: 20px;
    padding: 12px;
    border-radius: 8px;
    background: var(--el-fill-color-lighter);
  }
  .original-option {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    padding: 4px 0;
    overflow-wrap: anywhere;
    white-space: pre-wrap;
    small {
      margin-left: auto;
      color: var(--el-text-color-secondary);
    }
  }
  .option-label {
    flex-shrink: 0;
    color: var(--el-text-color-secondary);
    font-weight: 600;
  }
  .sub-question {
    margin-top: 20px;
    border-top: 1px solid var(--el-border-color-lighter);
  }
</style>
