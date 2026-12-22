<template>
  <div class="practice-page p-4">
    <ElBreadcrumb separator="/" class="practice-breadcrumb mb-3">
      <ElBreadcrumbItem>
        <button type="button" class="practice-breadcrumb-link" @click="goToBanks">我的题库</button>
      </ElBreadcrumbItem>
      <ElBreadcrumbItem>{{ bankDetail?.name || `题库 #${bankId}` }}</ElBreadcrumbItem>
      <ElBreadcrumbItem v-if="questions.length">第 {{ currentIndex + 1 }} 题</ElBreadcrumbItem>
    </ElBreadcrumb>
    <ElCard>
      <template #header>
        <div class="practice-header flex items-center justify-between gap-4">
          <div class="truncate">
            <div class="text-base font-semibold">{{ bankDetail?.name || `题库 #${bankId}` }}</div>
            <div class="text-xs text-gray-500 mt-1"
              >{{ modeLabel(practiceMode) }} · {{ modeDetailText }}</div
            >
            <ElTag
              v-if="restoredPositionLabel"
              class="mt-2"
              size="small"
              type="success"
              effect="plain"
            >
              {{ restoredPositionLabel }}
            </ElTag>
          </div>
          <ElSpace class="practice-header-actions" wrap>
            <ElButton @click="openAnswerSheet">答题卡</ElButton>
            <ElButton @click="openNotesDrawer">我的笔记</ElButton>
            <ElButton :disabled="answering" @click="openModeDialog">刷题模式</ElButton>
            <ElButton
              :type="practiceMode === 'wrong' ? 'primary' : 'danger'"
              plain
              :disabled="answering"
              @click="resetPractice"
            >
              {{ practiceMode === 'wrong' ? '重练本轮错题' : '从头再来' }}
            </ElButton>
          </ElSpace>
        </div>
      </template>

      <ElAlert
        v-if="questions.length === 0"
        type="warning"
        :closable="false"
        title="当前模式下暂无可练习题目"
      />

      <template v-else>
        <div class="mb-4">
          <div class="text-sm text-gray-600 mb-2">
            第 {{ currentIndex + 1 }} / {{ questions.length }} 题 · 已完成
            {{ practiceStats.answered }} 题
          </div>
          <ElProgress
            :percentage="
              Math.min(
                100,
                Math.round((practiceStats.answered / Math.max(1, practiceStats.total)) * 100)
              )
            "
          />
        </div>

        <ElCard shadow="never" class="question-card">
          <template #header>
            <div class="question-card-head flex items-center justify-between gap-3">
              <div class="flex items-center gap-2">
                <ElTag>{{ questionTypeLabel(currentQuestionType) }}</ElTag>
                <ElTag
                  v-if="questionChapter(currentQuestion) !== questionTypeLabel(currentQuestionType)"
                  effect="plain"
                  type="info"
                  >{{ questionChapter(currentQuestion) }}</ElTag
                >
              </div>
              <div class="question-head-actions flex items-center gap-1">
                <ElButton
                  v-if="canEditCurrentQuestion"
                  link
                  type="primary"
                  :disabled="answering || aiLoading"
                  @click="openCurrentQuestionEditor"
                >
                  编辑本题
                </ElButton>
                <ElButton
                  v-if="questionAnswered"
                  link
                  type="primary"
                  :disabled="answering"
                  @click="retryCurrentQuestion"
                >
                  重新作答
                </ElButton>
                <ElButton
                  link
                  type="warning"
                  :loading="wrongBookAdding"
                  :disabled="currentQuestion.inWrongBook === true"
                  @click="addCurrentQuestionToWrongBook"
                >
                  {{ currentQuestion.inWrongBook ? '已在错题本' : '加入错题本' }}
                </ElButton>
                <ElButton link :loading="noteLoading" @click="openNoteDialog">
                  {{ currentNoteContent ? '编辑笔记' : '添加笔记' }}
                </ElButton>
              </div>
            </div>
          </template>

          <PracticeSelfAssessment
            v-if="isWrittenPracticeQuestion(currentQuestionType)"
            v-model:mode="writtenAnswerMode"
            :answered="questionAnswered"
            :correct="answerCorrect"
            :editing="paperReassessmentEditing"
            :busy="answering"
            :manual-choice="manualOpenChoice"
            :reference-visible="paperReferenceVisible"
            @reference="paperReferenceVisible = !paperReferenceVisible"
            @edit="paperReassessmentEditing = true"
            @manual="submitPaperSelfAssessment"
          />
          <div
            v-if="
              isWrittenPracticeQuestion(currentQuestionType) &&
              writtenAnswerMode === 'paper' &&
              paperReferenceVisible
            "
            class="paper-reference markdown-body mb-4"
            aria-label="参考答案与解析"
          >
            <div
              v-highlight
              v-html="
                renderQuestionMarkdown(
                  isOpenQuestion(currentQuestionType)
                    ? buildOpenReferenceAnswer() || '本题暂未设置参考答案。'
                    : currentQuestion.answer || '本题暂未设置参考答案。'
                )
              "
            />
            <div
              v-if="
                isOpenQuestion(currentQuestionType)
                  ? buildOpenReferenceAnalysis()
                  : currentQuestion.analysis
              "
              class="mt-3"
              v-highlight
              v-html="
                renderQuestionMarkdown(
                  isOpenQuestion(currentQuestionType)
                    ? buildOpenReferenceAnalysis()
                    : currentQuestion.analysis
                )
              "
            />
          </div>

          <div
            class="question-title markdown-body"
            v-highlight
            v-html="renderQuestionMarkdown(currentQuestion.title)"
          />

          <div v-if="currentOpenSubQuestions.length" class="open-sub-question-list mt-4">
            <div
              v-for="(item, index) in currentOpenSubQuestions"
              :key="item.id || index"
              class="open-sub-question"
            >
              <div class="open-sub-question-head">问题 {{ index + 1 }}</div>
              <div class="markdown-body" v-highlight v-html="renderQuestionMarkdown(item.title)" />
            </div>
          </div>

          <div v-if="isChoiceQuestion(currentQuestionType)" class="option-list mt-4">
            <div
              v-for="(option, index) in normalizedOptions"
              :key="index"
              class="option-item"
              :class="optionClass(option.label)"
              @click="onChoiceOptionClick(option.label)"
            >
              <span class="label">{{ option.label }}</span>
              <div
                class="text markdown-body"
                v-highlight
                v-html="renderQuestionMarkdown(option.text)"
              />
            </div>

            <ElSpace v-if="isMultiChoice(currentQuestionType)" class="mt-4">
              <ElButton
                :disabled="answering || questionAnswered || memorizeMode"
                @click="selectAllMultiChoice"
              >
                全选
              </ElButton>
              <ElButton
                type="primary"
                :disabled="answering || questionAnswered || memorizeMode"
                @click="submitMultiChoice"
              >
                提交多选答案
              </ElButton>
            </ElSpace>
          </div>

          <div v-if="isBlankQuestion(currentQuestionType)" v-show="writtenAnswerMode === 'online'">
            <PracticeBlankAnswerEditor
              :key="`${bankId}:${currentQuestion.id}`"
              v-model="blankAnswer"
              :question-title="currentQuestion.title"
              :disabled="answering || questionAnswered"
              :readonly="memorizeMode"
              :submitting="answering"
              :manual-choice="manualOpenChoice"
              :upload-image="uploadAnswerImage"
              @submit="submitBlankAnswer"
              @manual="submitBlankManualAnswer"
            />
            <ElCollapse v-if="!questionAnswered && !memorizeMode" class="open-self-check mt-3">
              <ElCollapseItem title="对照参考答案" name="blank-reference">
                <div
                  class="markdown-body"
                  v-highlight
                  v-html="
                    renderQuestionMarkdown(currentQuestion.answer || '本题暂未设置参考答案。')
                  "
                />
                <div
                  v-if="currentQuestion.analysis"
                  class="markdown-body mt-3"
                  v-highlight
                  v-html="renderQuestionMarkdown(currentQuestion.analysis)"
                />
              </ElCollapseItem>
            </ElCollapse>
          </div>

          <div
            v-if="isOpenQuestion(currentQuestionType)"
            v-show="writtenAnswerMode === 'online'"
            class="mt-4"
          >
            <div class="open-answer-title">作答</div>
            <div v-for="slot in openAnswerSlots" :key="slot.key" class="open-answer-block">
              <div class="open-answer-head">{{ slot.label }}</div>
              <BigoMarkdownEditor
                v-model="openSubAnswers[slot.key]"
                placeholder="请输入你的作答，可粘贴、拖拽或选择图片"
                :min-height="slot.isSubQuestion ? 220 : 280"
                :upload-image="uploadAnswerImage"
                :disabled="answering || questionAnswered || memorizeMode"
              />
            </div>
            <ElSpace wrap class="mt-3 open-grade-actions">
              <ElButton
                type="primary"
                :loading="answering && manualOpenChoice === undefined"
                :disabled="answering || questionAnswered || memorizeMode"
                @click="submitOpenAnswer"
              >
                {{
                  answering && manualOpenChoice === undefined
                    ? 'AI 正在判分，请稍候'
                    : '提交 AI 判分'
                }}
              </ElButton>
              <ElButton
                type="success"
                plain
                :loading="answering && manualOpenChoice === true"
                :disabled="answering || questionAnswered"
                @click="submitOpenManualAnswer(true)"
                >标记答对</ElButton
              >
              <ElButton
                type="danger"
                plain
                :loading="answering && manualOpenChoice === false"
                :disabled="answering || questionAnswered"
                @click="submitOpenManualAnswer(false)"
                >标记答错</ElButton
              >
            </ElSpace>
            <p class="mt-2 text-sm text-[var(--el-text-color-secondary)]">
              纸上已做可直接手动标记，无需填写作答或调用 AI。需要修改判定时，点击“重新作答”。
            </p>
            <ElCollapse v-if="!questionAnswered && !memorizeMode" class="open-self-check mt-3">
              <ElCollapseItem title="对照参考答案" name="reference">
                <div
                  class="markdown-body"
                  v-highlight
                  v-html="
                    renderQuestionMarkdown(buildOpenReferenceAnswer() || '本题暂未设置参考答案。')
                  "
                />
                <div
                  v-if="buildOpenReferenceAnalysis()"
                  class="markdown-body mt-3"
                  v-highlight
                  v-html="renderQuestionMarkdown(buildOpenReferenceAnalysis())"
                />
              </ElCollapseItem>
            </ElCollapse>
            <p
              v-if="answering && manualOpenChoice === undefined"
              class="mt-2 text-sm text-[var(--el-text-color-secondary)]"
            >
              AI 判分可能需要一些时间，请勿重复提交。
            </p>
          </div>

          <div class="practice-actions mt-4">
            <div class="practice-preferences">
              <ElCheckbox v-model="memorizeMode">背题模式</ElCheckbox>
              <ElCheckbox
                v-if="isChoiceQuestion(currentQuestionType)"
                :model-value="shuffleOptions"
                :disabled="answering"
                title="关闭后按题库原始顺序显示选项"
                @change="setShuffleOptions"
              >
                打乱选项
              </ElCheckbox>
              <ElCheckbox v-model="autoNextOnCorrect">答对自动下一题</ElCheckbox>
            </div>
            <div class="practice-nav">
              <ElButton :disabled="answering || !canGoPreviousQuestion" @click="goPreviousQuestion">
                <ElIcon><ArrowLeft /></ElIcon>
                上一题
              </ElButton>
              <ElButton
                type="primary"
                :disabled="answering || !canGoForwardQuestion"
                @click="goNextQuestion()"
              >
                {{ nextQuestionButtonText }}
                <ElIcon><ArrowRight /></ElIcon>
              </ElButton>
            </div>
          </div>

          <ElAlert
            v-if="submitError"
            class="mt-4"
            type="error"
            :title="submitError"
            :closable="false"
            show-icon
          />

          <div v-if="questionAnswered || memorizeMode" class="answer-result mt-4">
            <ElAlert
              :type="questionAnswered ? (answerCorrect ? 'success' : 'error') : 'info'"
              :title="
                questionAnswered
                  ? answerCorrect
                    ? '回答正确'
                    : '回答错误'
                  : '背题模式：已显示答案'
              "
              :closable="false"
            />
            <div class="result-item mt-3">
              <strong>正确答案：</strong>
              <div
                class="result-markdown markdown-body"
                v-highlight
                v-html="renderQuestionMarkdown(visibleAnswerText)"
              />
            </div>
            <div v-if="visibleAnswerAnalysis" class="result-item mt-2">
              <strong>解析：</strong>
              <div
                class="result-markdown markdown-body"
                v-highlight
                v-html="renderQuestionMarkdown(visibleAnswerAnalysis)"
              />
            </div>
            <div v-if="aiScore !== undefined" class="result-item mt-2"
              ><strong>AI 得分：</strong>{{ aiScore }}</div
            >
            <div v-if="aiFeedback" class="result-item mt-2">
              <strong>AI 反馈：</strong>
              <div class="markdown-body" v-highlight v-html="renderQuestionMarkdown(aiFeedback)" />
            </div>
          </div>

          <ElCollapse
            v-if="questionAnswered || answerRecords.length > 0"
            v-model="answerHistoryExpanded"
            class="answer-history mt-4"
          >
            <ElCollapseItem name="records">
              <template #title>
                <div class="answer-history-title">
                  <span>作答记录</span>
                  <ElTag v-if="answerRecords.length > 0" size="small" effect="plain">
                    最近 {{ answerRecords.length }} 次
                  </ElTag>
                </div>
              </template>
              <div v-loading="answerRecordsLoading" class="answer-record-list">
                <ElEmpty
                  v-if="!answerRecordsLoading && answerRecords.length === 0"
                  description="暂无历史作答"
                  :image-size="56"
                />
                <div v-for="record in answerRecords" :key="record.id" class="answer-record-item">
                  <div class="answer-record-head">
                    <div class="answer-record-status">
                      <ElTag :type="record.correct ? 'success' : 'danger'" size="small">
                        {{ record.correct ? '正确' : '错误' }}
                      </ElTag>
                      <ElTag
                        v-if="record.gradingMethod === 'manual'"
                        type="info"
                        size="small"
                        effect="plain"
                        >手动标记</ElTag
                      >
                      <span v-if="record.aiScore !== undefined" class="answer-record-score">
                        AI {{ record.aiScore }} 分
                      </span>
                    </div>
                    <span class="answer-record-time">{{ record.answeredAt }}</span>
                  </div>
                  <div class="answer-record-label">我的作答</div>
                  <div
                    class="answer-record-content markdown-body"
                    v-highlight
                    v-html="renderQuestionMarkdown(record.userAnswer || '-')"
                  />
                  <div v-if="record.aiFeedback" class="answer-record-feedback">
                    <strong>AI 反馈：</strong>
                    <div
                      class="markdown-body"
                      v-highlight
                      v-html="renderQuestionMarkdown(record.aiFeedback)"
                    />
                  </div>
                </div>
              </div>
            </ElCollapseItem>
          </ElCollapse>

          <div class="mt-4 note-box">
            <div class="flex items-center justify-between">
              <div class="font-semibold">我的笔记</div>
              <ElButton link :loading="noteSaving" @click="openNoteDialog">
                {{ currentNoteContent ? '编辑笔记' : '添加笔记' }}
              </ElButton>
            </div>
            <div
              v-if="currentNoteContent"
              class="note-content markdown-body mt-2"
              v-highlight
              v-html="renderQuestionMarkdown(currentNoteContent)"
            />
            <div v-else class="text-sm text-gray-500 mt-2">暂无笔记</div>
          </div>

          <div class="mt-4 ai-box">
            <div class="flex items-center justify-between">
              <div class="font-semibold">AI 解析</div>
              <ElButton
                link
                :loading="aiLoading"
                :disabled="aiLoading || Boolean(aiContent)"
                @click="generateAiExplain"
              >
                生成解析
              </ElButton>
            </div>
            <ElAlert v-if="aiError" type="error" :closable="false" :title="aiError" class="mt-2" />
            <div
              class="ai-content markdown-body mt-2"
              v-highlight
              v-html="renderQuestionMarkdown(aiContent || '点击“生成解析”获取 AI 讲解。')"
            />
          </div>
        </ElCard>

        <ElCard
          v-if="practiceStats.total > 0 && practiceStats.remaining === 0"
          class="mt-4"
          shadow="never"
        >
          <template #header>
            <span>本轮完成</span>
          </template>
          <ElDescriptions :column="2" border>
            <ElDescriptionsItem label="正确题数">{{ practiceStats.correct }}</ElDescriptionsItem>
            <ElDescriptionsItem label="错误题数">{{ practiceStats.wrong }}</ElDescriptionsItem>
            <ElDescriptionsItem label="正确率"
              >{{ practiceStats.accuracy.toFixed(2) }}%</ElDescriptionsItem
            >
            <ElDescriptionsItem label="得分">{{
              practiceStats.score.toFixed(1)
            }}</ElDescriptionsItem>
          </ElDescriptions>
        </ElCard>
      </template>
    </ElCard>

    <PracticeQuestionEditor
      v-if="canEditCurrentQuestion && editingPracticeQuestion && editingPracticeBankId === bankId"
      v-model="questionEditorVisible"
      :bank-id="editingPracticeBankId"
      :question="editingPracticeQuestion"
      :display-options="editingPracticeQuestion.id === currentQuestion.id ? normalizedOptions : []"
      @saved="applyEditedPracticeQuestion"
    />

    <ElDialog v-model="modeDialogVisible" title="选择刷题模式" width="520px" destroy-on-close>
      <ElForm label-width="110px">
        <ElFormItem label="刷题模式">
          <ElRadioGroup v-model="draftMode">
            <ElRadio value="sequential">顺序刷题</ElRadio>
            <ElRadio value="random">随机刷题</ElRadio>
            <ElRadio value="chapter">按章节顺序</ElRadio>
            <ElRadio value="type">按类型刷题</ElRadio>
            <ElRadio value="wrong">错题本</ElRadio>
            <ElRadio value="daily" disabled>每日一题（请从首页进入）</ElRadio>
          </ElRadioGroup>
        </ElFormItem>
        <ElFormItem v-if="draftMode === 'type'" label="题型">
          <ElSelect v-model="draftType" placeholder="请选择题型">
            <ElOption
              v-for="item in availableTypes"
              :key="item"
              :label="questionTypeLabel(item)"
              :value="item"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem v-if="draftMode === 'chapter'" label="章节">
          <ElSelect v-model="draftChapter" clearable placeholder="不选则按全部章节顺序">
            <ElOption v-for="item in availableChapters" :key="item" :label="item" :value="item" />
          </ElSelect>
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="modeDialogVisible = false">取消</ElButton>
        <ElButton type="primary" @click="applyModeChange">应用模式</ElButton>
      </template>
    </ElDialog>

    <ElDrawer v-model="answerSheetVisible" title="答题卡" size="560px">
      <ElDescriptions :column="2" border>
        <ElDescriptionsItem label="当前题"
          >{{ currentIndex + 1 }} / {{ practiceStats.total }}</ElDescriptionsItem
        >
        <ElDescriptionsItem label="剩余题数">{{ practiceStats.remaining }}</ElDescriptionsItem>
        <ElDescriptionsItem label="正确题数">
          <span class="text-green-600 font-semibold">{{ practiceStats.correct }}</span>
        </ElDescriptionsItem>
        <ElDescriptionsItem label="错误题数">
          <span class="text-red-500 font-semibold">{{ practiceStats.wrong }}</span>
        </ElDescriptionsItem>
        <ElDescriptionsItem label="正确率"
          >{{ practiceStats.accuracy.toFixed(2) }}%</ElDescriptionsItem
        >
        <ElDescriptionsItem label="得分">{{ practiceStats.score.toFixed(1) }}</ElDescriptionsItem>
      </ElDescriptions>

      <div class="sheet-grid mt-4">
        <div
          v-for="(item, index) in questions"
          :key="item.id || index"
          class="sheet-item"
          :class="sheetItemClass(item, index)"
          @click="switchQuestion(index)"
        >
          {{ index + 1 }}
        </div>
      </div>

      <template #footer>
        <ElButton type="danger" plain @click="resetPractice">清空答题状态</ElButton>
      </template>
    </ElDrawer>

    <ElDialog v-model="noteDialogVisible" title="题目笔记" width="640px" destroy-on-close draggable>
      <div v-loading="noteLoading">
        <BigoMarkdownEditor
          v-model="noteDraft"
          placeholder="记录这道题的思路、易错点或复盘"
          :min-height="260"
          :upload-image="uploadAnswerImage"
        />
      </div>
      <template #footer>
        <ElButton
          type="danger"
          plain
          :disabled="noteSaving || !currentNoteContent"
          @click="deleteCurrentNote"
        >
          删除
        </ElButton>
        <ElButton @click="noteDialogVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="noteSaving" @click="saveCurrentNote">保存</ElButton>
      </template>
    </ElDialog>

    <ElDrawer v-model="notesDrawerVisible" title="我的笔记" size="640px">
      <div class="notes-toolbar">
        <ElButton link :loading="noteLoading" @click="loadQuestionNotes">刷新</ElButton>
      </div>

      <ElEmpty v-if="!noteLoading && allNotes.length === 0" description="暂无笔记" />
      <div v-else v-loading="noteLoading" class="notes-list">
        <div
          v-for="note in allNotes"
          :key="note.id || note.questionId"
          class="note-card"
          @click="jumpToNoteQuestion(note)"
        >
          <div class="note-card-head">
            <div class="note-title">{{ questionTitleSummary(note.questionTitle) }}</div>
            <ElTag size="small">{{ questionTypeLabel(note.questionType) }}</ElTag>
          </div>
          <div class="note-meta">
            {{ note.chapter || '未分章' }}
            <span v-if="note.updatedAt"> · {{ note.updatedAt }}</span>
          </div>
          <div
            class="note-content markdown-body mt-2"
            v-highlight
            v-html="renderQuestionMarkdown(note.content)"
          />
        </div>
      </div>
    </ElDrawer>
  </div>
</template>

<script setup lang="ts">
  import {
    fetchAddQuestionToWrongBook,
    fetchBankDetail,
    fetchDailyQuestionToday,
    fetchQuestionAiExplanation,
    fetchQuestionAnswerRecords,
    fetchQuestionNote,
    fetchQuestionNotes,
    fetchResetPractice,
    fetchSaveQuestionNote,
    fetchSubmitQuestion,
    fetchUploadImage
  } from '@/api/bigo'
  import BigoMarkdownEditor from '@/components/business/bigo-markdown-editor/index.vue'
  import PracticeQuestionEditor from '@/components/business/practice-question-editor/index.vue'
  import PracticeBlankAnswerEditor from '@/components/business/practice-blank-answer-editor/index.vue'
  import PracticeSelfAssessment from '@/components/business/practice-self-assessment/index.vue'
  import {
    buildPaperPracticeAnswer,
    mergePracticeAnswerRecords,
    isWrittenPracticeQuestion,
    normalizeWrittenAnswerMode,
    writtenAnswerModeKey,
    type WrittenAnswerMode
  } from '@/utils/bigo/paper-practice'
  import { blankAnswerSubmission } from '@/utils/bigo/blank-answer'
  import {
    canEditPracticeBank,
    editedQuestionReference,
    mergePracticeQuestionEdit,
    practiceQuestionGradingChanged
  } from '@/utils/bigo/practice-question-edit'
  import { useUserStore } from '@/store/modules/user'
  import '@/assets/styles/core/md.scss'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'
  import {
    buildPracticeModeQuery,
    clearPracticeBankSessions,
    mergePracticeQuestionQuery,
    pickSavedPracticeQuestionId,
    readPracticeBankQuestionId,
    readPracticeSessionQuestionId,
    resolvePracticePosition,
    writePracticeBankQuestionId,
    writePracticeSessionQuestionId,
    type PracticeSessionScope
  } from '@/utils/bigo/practice-session'
  import { mittBus } from '@/utils/sys'
  import type { AiPracticeContextPayload } from '@/utils/sys/mittBus'
  import {
    buildOpenUserAnswer as buildOpenUserAnswerText,
    createEmptyPracticeAnswerState,
    getOpenAnswerSlots,
    getOpenSubQuestions,
    isChoiceQuestionType,
    normalizePracticeQuestionType,
    normalizeQuestionType,
    type OpenAnswerSlot,
    type PracticeAnswerState
  } from '@/utils/bigo/practice-answer'
  import { ArrowLeft, ArrowRight } from '@element-plus/icons-vue'
  import { ElMessageBox } from 'element-plus'
  import { onBeforeRouteLeave, onBeforeRouteUpdate } from 'vue-router'

  defineOptions({ name: 'UserPractice' })

  type PracticeMode = 'sequential' | 'random' | 'chapter' | 'type' | 'wrong' | 'daily'

  interface OptionItem {
    label: string
    originalLabel: string
    text: string
  }

  type PracticeQuestion = Api.Bigo.QuestionItem & {
    questionType?: string
    selectedOption?: string
    correctAnswer?: string
    aiScore?: number
    aiFeedback?: string
  }

  const route = useRoute()
  const router = useRouter()
  const userStore = useUserStore()
  const bankId = computed(() => Number(route.params.bankId || 0))
  const dailyQuestionIds = computed(() => {
    const rawValue = route.query.dailyQuestionIds
    const values = Array.isArray(rawValue) ? rawValue : [rawValue]
    const ids: number[] = []

    values.forEach((value) => {
      String(value || '')
        .split(',')
        .map((item) => Number(item.trim()))
        .filter((id) => Number.isInteger(id) && id > 0)
        .forEach((id) => {
          if (!ids.includes(id)) {
            ids.push(id)
          }
        })
    })

    return ids
  })

  const bankDetail = ref<Api.Bigo.BankDetail>()
  const questionEditorVisible = ref(false)
  const editingPracticeQuestion = ref<Api.Bigo.QuestionItem>()
  const editingPracticeBankId = ref(0)
  const allQuestions = ref<PracticeQuestion[]>([])
  const dailyAssignmentQuestions = ref<PracticeQuestion[]>([])
  const dailyAssignmentQuestionIds = ref<number[]>([])
  const questions = ref<PracticeQuestion[]>([])
  const allowCompletedPractice = ref(false)
  const currentIndex = ref(0)
  const randomSeed = Date.now()
  let timedQuestionId = 0
  let questionElapsedMilliseconds = 0
  let questionTimerStartedAt = 0

  const practiceMode = ref<PracticeMode>('sequential')
  const typeFilter = ref<string>()
  const chapterFilter = ref<string>()
  const practiceSessionScope = computed<PracticeSessionScope>(() => ({
    userId: Number(userStore.info?.userId || 0),
    bankId: bankId.value,
    mode: practiceMode.value,
    type: practiceMode.value === 'type' ? typeFilter.value : undefined,
    chapter: practiceMode.value === 'chapter' ? chapterFilter.value : undefined,
    dailyAssignmentId:
      practiceMode.value === 'daily'
        ? Array.isArray(route.query.dailyAssignmentId)
          ? route.query.dailyAssignmentId[0] || undefined
          : route.query.dailyAssignmentId || undefined
        : undefined
  }))

  const selectedOptions = ref<string[]>([])
  const correctOptions = ref<string[]>([])
  const blankAnswer = ref('')
  const openSubAnswers = ref<Record<string, string>>({})
  const questionAnswered = ref(false)
  const answerCorrect = ref(false)
  const answerText = ref('')
  const answerAnalysis = ref('')
  const aiScore = ref<number>()
  const aiFeedback = ref('')
  const answering = ref(false)
  const manualOpenChoice = ref<boolean>()
  const writtenAnswerMode = ref<WrittenAnswerMode>('paper')
  const paperReassessmentEditing = ref(false)
  const paperReferenceVisible = ref(false)
  const writtenAnswerStorageKey = computed(() => writtenAnswerModeKey(userStore.info?.userId))
  watch(
    writtenAnswerStorageKey,
    (key) => {
      try {
        writtenAnswerMode.value = normalizeWrittenAnswerMode(window.localStorage.getItem(key))
      } catch {
        writtenAnswerMode.value = 'paper'
      }
    },
    { immediate: true }
  )
  watch(writtenAnswerMode, (value) => {
    try {
      window.localStorage.setItem(writtenAnswerStorageKey.value, value)
    } catch {
      /* The current session remains usable when local storage is unavailable. */
    }
  })
  const submitError = ref('')
  const answerRecordsLoading = ref(false)
  const answerRecords = ref<Api.Bigo.QuestionAnswerRecord[]>([])
  const answerHistoryExpanded = ref<string[]>([])
  const autoNextOnCorrect = ref(true)
  const shuffleOptions = ref(true)
  const shuffleStorageKey = computed(
    () => `bigo.practice.shuffleOptions:user=${Number(userStore.info?.userId || 0)}`
  )
  const memorizeStorageKey = 'bigo.practice.memorizeMode'
  const memorizeMode = ref(
    typeof window !== 'undefined' && window.localStorage.getItem(memorizeStorageKey) === 'true'
  )
  const autoNextTimer = ref<number>()

  const aiLoading = ref(false)
  const aiContent = ref('')
  const aiError = ref('')

  const noteLoading = ref(false)
  const noteSaving = ref(false)
  const wrongBookAdding = ref(false)
  const noteDialogVisible = ref(false)
  const notesDrawerVisible = ref(false)
  const noteDraft = ref('')
  const allNotes = ref<Api.Bigo.QuestionNote[]>([])

  const modeDialogVisible = ref(false)
  const draftMode = ref<PracticeMode>('sequential')
  const draftType = ref<string>()
  const draftChapter = ref<string>()

  const answerSheetVisible = ref(false)
  const resettingPracticeSession = ref(false)
  const restoredPositionLabel = ref('')
  const practiceViewActive = ref(true)
  let wasPracticeViewDeactivated = false
  const answerStateCache = ref<Record<string, PracticeAnswerState>>({})
  const optionOrderCache = ref<Record<string, number[]>>({})

  const currentQuestion = computed<PracticeQuestion>(() => {
    return questions.value[currentIndex.value] || ({} as PracticeQuestion)
  })

  const currentNote = computed(() => currentQuestion.value.note)
  const currentNoteContent = computed(() => String(currentNote.value?.content || '').trim())

  const currentQuestionType = computed(() => normalizePracticeQuestionType(currentQuestion.value))
  const canEditCurrentQuestion = computed(
    () => canEditPracticeBank(bankDetail.value, bankId.value) && Boolean(currentQuestion.value.id)
  )

  const normalizedOptions = computed<OptionItem[]>(() => {
    const originalOptions = extractEffectiveOptions(
      currentQuestion.value,
      currentQuestionType.value
    )
    const order = optionOrderFor(currentQuestion.value, originalOptions.length)

    return order.map((originalIndex, displayIndex) => ({
      label: optionLabel(displayIndex),
      originalLabel: optionLabel(originalIndex),
      text: originalOptions[originalIndex] || ''
    }))
  })

  const currentOpenSubQuestions = computed<Api.Bigo.OpenSubQuestion[]>(() => {
    return getOpenSubQuestions(currentQuestion.value) as Api.Bigo.OpenSubQuestion[]
  })

  const openAnswerSlots = computed<OpenAnswerSlot[]>(() => {
    return getOpenAnswerSlots(currentQuestion.value)
  })

  const availableTypes = computed<string[]>(() => {
    const set = new Set<string>()
    allQuestions.value.forEach((item) => {
      const normalized = normalizePracticeQuestionType(item)
      if (normalized) {
        set.add(normalized)
      }
    })
    return Array.from(set)
  })

  const availableChapters = computed<string[]>(() => {
    const set = new Set<string>()
    allQuestions.value.forEach((item) => {
      set.add(questionChapter(item))
    })
    return Array.from(set)
  })

  const modeDetailText = computed(() => {
    if (practiceMode.value === 'wrong') return '本轮重做，保留历史记录'
    if (practiceMode.value === 'type' && typeFilter.value) {
      return questionTypeLabel(typeFilter.value)
    }
    if (practiceMode.value === 'chapter' && chapterFilter.value) {
      return chapterFilter.value
    }
    return ''
  })

  const getPracticeQuestionResult = (question: PracticeQuestion) => {
    if (practiceMode.value !== 'wrong') {
      return { completed: question.completed === true, correct: question.correct }
    }
    if (question.id === currentQuestion.value.id && questionAnswered.value) {
      return { completed: true, correct: answerCorrect.value }
    }
    const state = answerStateCache.value[questionStateKey(question)]
    return {
      completed: state?.questionAnswered === true,
      correct: state?.questionAnswered ? state.answerCorrect : undefined
    }
  }

  const practiceStats = computed(() => {
    const total = questions.value.length
    const results = questions.value.map(getPracticeQuestionResult)
    const correct = results.filter((item) => item.correct === true).length
    const wrong = results.filter((item) => item.correct === false).length
    const answered = correct + wrong
    const remaining = Math.max(total - answered, 0)
    const accuracy = answered > 0 ? (correct / answered) * 100 : 0
    const score = total > 0 ? (correct / total) * 100 : 0

    return {
      total,
      correct,
      wrong,
      answered,
      remaining,
      accuracy,
      score
    }
  })

  const canGoPreviousQuestion = computed(() => currentIndex.value > 0)

  const nextUnansweredIndex = computed(() => {
    return questions.value.findIndex(
      (item, index) => index !== currentIndex.value && !getPracticeQuestionResult(item).completed
    )
  })

  const canGoForwardQuestion = computed(() => {
    return currentIndex.value < questions.value.length - 1 || nextUnansweredIndex.value >= 0
  })

  const nextQuestionButtonText = computed(() => {
    if (currentIndex.value < questions.value.length - 1) {
      return '下一题'
    }
    if (nextUnansweredIndex.value >= 0) {
      return '下一道未完成'
    }
    return practiceStats.value.remaining === 0 ? '本轮已完成' : '已是最后一题'
  })

  const normalizeMode = (value: unknown): PracticeMode => {
    const mode = String(value || '')
      .trim()
      .toLowerCase()
    if (['sequential', 'random', 'chapter', 'type', 'wrong', 'daily'].includes(mode)) {
      return mode as PracticeMode
    }
    if (mode === 'normal') {
      return 'sequential'
    }
    return 'sequential'
  }

  const modeLabel = (mode: PracticeMode) => {
    const map: Record<PracticeMode, string> = {
      sequential: '顺序刷题',
      random: '随机刷题',
      chapter: '按章节顺序',
      type: '按类型刷题',
      wrong: '错题本',
      daily: '每日一题'
    }
    return map[mode]
  }

  const questionTypeLabel = (type: unknown) => {
    const normalized = normalizeQuestionType(type)
    const map: Record<string, string> = {
      single: '单选题',
      multi: '多选题',
      judge: '判断题',
      blank: '填空题',
      open: '问答题'
    }
    return map[normalized] || String(type || '未知题型')
  }

  const isMultiChoice = (type: unknown) => normalizeQuestionType(type) === 'multi'
  const isJudgeQuestion = (type: unknown) => normalizeQuestionType(type) === 'judge'
  const isBlankQuestion = (type: unknown) => normalizeQuestionType(type) === 'blank'
  const isOpenQuestion = (type: unknown) => normalizeQuestionType(type) === 'open'
  const isChoiceQuestion = (type: unknown) => isChoiceQuestionType(type)

  const optionLabel = (index: number) => String.fromCharCode(65 + index)

  const labelIndex = (label: string) => label.trim().toUpperCase().charCodeAt(0) - 65

  const normalizeOptionText = (value: string) => {
    return value
      .replace(/^[A-H][.．、:：)]\s*/i, '')
      .replace(/\s+/g, '')
      .trim()
      .toLowerCase()
  }

  const extractEffectiveOptions = (question: Api.Bigo.QuestionItem, type: unknown) => {
    const rawOptions = (question.options || [])
      .map((item) => String(item || '').trim())
      .filter(Boolean)
    if (isJudgeQuestion(type) && rawOptions.length === 0) {
      return ['正确', '错误']
    }
    return rawOptions
  }

  const stableStringHash = (value: string) => {
    let hash = 0x811c9dc5
    for (let index = 0; index < value.length; index++) {
      hash ^= value.charCodeAt(index)
      hash = Math.imul(hash, 0x01000193) & 0x7fffffff
    }
    return hash
  }

  const shuffleOrder = (order: number[], seed: number) => {
    let nextSeed = seed || 1
    for (let index = order.length - 1; index > 0; index--) {
      nextSeed = Math.imul(nextSeed ^ 0x6d2b79f5, 1664525) + 1013904223
      const swapIndex = Math.abs(nextSeed) % (index + 1)
      ;[order[index], order[swapIndex]] = [order[swapIndex], order[index]]
    }
  }

  const optionOrderFor = (question: PracticeQuestion, optionCount: number) => {
    if (!shuffleOptions.value) {
      return Array.from({ length: optionCount }, (_, index) => index)
    }
    const key = `${questionStateKey(question) || question.id || 'unknown'}:${optionCount}`
    const cached = optionOrderCache.value[key]
    if (cached && cached.length === optionCount) {
      return cached
    }

    const order = Array.from({ length: optionCount }, (_, index) => index)
    if (optionCount > 1) {
      shuffleOrder(order, stableStringHash(`${key}:${randomSeed}`))
      if (order.every((item, index) => item === index)) {
        order.push(order.shift() as number)
      }
    }
    optionOrderCache.value = {
      ...optionOrderCache.value,
      [key]: order
    }
    return order
  }

  const displayLabelToOriginalLabel = (label: string) => {
    return normalizedOptions.value.find((option) => option.label === label)?.originalLabel || label
  }

  const originalLabelToDisplayLabel = (label: string) => {
    return normalizedOptions.value.find((option) => option.originalLabel === label)?.label || label
  }

  const displayLabelsToOriginalLabels = (labels: string[]) =>
    labels.map(displayLabelToOriginalLabel)

  const originalLabelsToDisplayLabels = (labels: string[]) =>
    labels.map(originalLabelToDisplayLabel)

  const questionChapter = (question: Api.Bigo.QuestionItem) => {
    const value = String(question.chapter || '').trim()
    return value || '未分章'
  }

  const questionTitleSummary = (value: unknown) => {
    const text = String(value || '')
      .replace(/!\[[^\]]*]\([^)]+\)/g, '[图片]')
      .replace(/\[[^\]]+]\([^)]+\)/g, (match) => match.replace(/^\[|\]\([^)]+\)$/g, ''))
      .replace(/[#>*_`~]/g, '')
      .replace(/\s+/g, ' ')
      .trim()
    return text.length > 80 ? `${text.slice(0, 80)}...` : text || '未命名题目'
  }

  const questionSortNo = (question: Api.Bigo.QuestionItem) => {
    return Number(question.id || 0)
  }

  const parseOptionLabels = (value: string): string[] => {
    return value
      .split(/[，,、\s]+/)
      .map((item) => item.trim().toUpperCase())
      .filter((item) => /^[A-H]$/.test(item))
  }

  const resolveChoiceAnswerLabels = (
    value: string,
    question: PracticeQuestion = currentQuestion.value
  ): string[] => {
    const type = normalizePracticeQuestionType(question)
    const originalOptions = extractEffectiveOptions(question, type)
    const labels = parseOptionLabels(value).filter((label) => {
      const index = labelIndex(label)
      return index >= 0 && index < originalOptions.length
    })
    if (labels.length > 0) {
      return labels
    }

    const parts = value
      .split(/[，,、;；\n\r]+/)
      .map((item) => item.trim())
      .filter(Boolean)
    const candidates = parts.length > 0 ? parts : [value.trim()]
    const matchedLabels = new Set<string>()
    candidates.forEach((candidate) => {
      const normalizedCandidate = normalizeOptionText(candidate)
      if (!normalizedCandidate) {
        return
      }
      originalOptions.forEach((option, index) => {
        if (normalizeOptionText(option) === normalizedCandidate) {
          matchedLabels.add(optionLabel(index))
        }
      })
    })
    if (matchedLabels.size > 0) {
      return Array.from(matchedLabels)
    }

    if (!isJudgeQuestion(type)) {
      return []
    }

    const normalized = value.trim().toLowerCase()
    if (/错误|不正确|错|false|×|✗/.test(normalized)) {
      return ['B']
    }
    if (/正确|对|true|√|✓/.test(normalized)) {
      return ['A']
    }
    return []
  }

  const joinOptionLabels = (labels: string[]) =>
    labels.map((item) => item.trim().toUpperCase()).join(',')

  const memorizeCorrectOptions = computed(() => {
    if (
      !memorizeMode.value ||
      questionAnswered.value ||
      !isChoiceQuestion(currentQuestionType.value)
    ) {
      return []
    }
    return originalLabelsToDisplayLabels(
      resolveChoiceAnswerLabels(String(currentQuestion.value.answer || '').trim())
    )
  })

  const visibleCorrectOptions = computed(() => {
    if (questionAnswered.value) {
      return correctOptions.value
    }
    if (memorizeMode.value) {
      return memorizeCorrectOptions.value
    }
    return []
  })

  const optionClass = (label: string) => {
    if (questionAnswered.value || memorizeMode.value) {
      const correctLabels = visibleCorrectOptions.value
      if (correctLabels.includes(label)) {
        return 'is-correct'
      }
      if (
        questionAnswered.value &&
        selectedOptions.value.includes(label) &&
        !correctLabels.includes(label)
      ) {
        return 'is-wrong'
      }
      return ''
    }

    if (selectedOptions.value.includes(label)) {
      return 'is-selected'
    }
    return ''
  }

  const clearAutoNextTimer = () => {
    if (autoNextTimer.value !== undefined) {
      window.clearTimeout(autoNextTimer.value)
      autoNextTimer.value = undefined
    }
  }

  const resetQuestionState = () => {
    clearAutoNextTimer()
    selectedOptions.value = []
    correctOptions.value = []
    blankAnswer.value = ''
    openSubAnswers.value = {}
    questionAnswered.value = false
    submitError.value = ''
    answerCorrect.value = false
    answerText.value = ''
    answerAnalysis.value = ''
    aiScore.value = undefined
    aiFeedback.value = ''
    aiContent.value = ''
    aiError.value = ''
  }

  const questionStateKey = (question: PracticeQuestion = currentQuestion.value) => {
    const questionId = Number(question?.id || 0)
    if (!bankId.value || !questionId) {
      return ''
    }
    return `${bankId.value}:${questionId}${practiceMode.value === 'wrong' ? ':wrong' : ''}`
  }

  const captureQuestionState = (): PracticeAnswerState => ({
    selectedOptions: displayLabelsToOriginalLabels(selectedOptions.value),
    correctOptions: displayLabelsToOriginalLabels(correctOptions.value),
    blankAnswer: blankAnswer.value,
    openSubAnswers: { ...openSubAnswers.value },
    questionAnswered: questionAnswered.value,
    answerCorrect: answerCorrect.value,
    answerText: answerText.value,
    answerAnalysis: answerAnalysis.value,
    aiScore: aiScore.value,
    aiFeedback: aiFeedback.value,
    aiContent: aiContent.value,
    aiError: aiError.value
  })

  const buildCompletedQuestionState = (
    question: PracticeQuestion
  ): PracticeAnswerState | undefined => {
    if (question.completed !== true && typeof question.correct !== 'boolean') {
      return undefined
    }

    const correctAnswer = String(question.correctAnswer || question.answer || '').trim()
    const selectedAnswer = String(question.selectedOption || '').trim()
    const type = normalizePracticeQuestionType(question)
    const choiceLabels =
      isBlankQuestion(type) || isOpenQuestion(type) ? [] : resolveChoiceAnswerLabels(correctAnswer)

    return {
      selectedOptions: selectedAnswer ? parseOptionLabels(selectedAnswer) : [],
      correctOptions: choiceLabels,
      blankAnswer: isBlankQuestion(type) ? selectedAnswer : '',
      openSubAnswers: {},
      questionAnswered: true,
      answerCorrect: question.correct === true,
      answerText: buildCorrectAnswerText(correctAnswer),
      answerAnalysis: String(question.analysis || '').trim(),
      aiScore: question.aiScore,
      aiFeedback: String(question.aiFeedback || '').trim(),
      aiContent: '',
      aiError: ''
    }
  }

  const hasQuestionStateContent = (state: PracticeAnswerState) => {
    return (
      state.questionAnswered ||
      state.selectedOptions.length > 0 ||
      state.blankAnswer.trim().length > 0 ||
      Object.values(state.openSubAnswers).some((value) => String(value || '').trim().length > 0) ||
      state.aiContent.trim().length > 0 ||
      state.aiError.trim().length > 0
    )
  }

  const saveCurrentQuestionState = () => {
    const key = questionStateKey()
    if (!key) {
      return
    }

    const state = captureQuestionState()
    const nextCache = { ...answerStateCache.value }
    if (hasQuestionStateContent(state) || Object.hasOwn(nextCache, key)) {
      nextCache[key] = state
    } else {
      delete nextCache[key]
    }
    answerStateCache.value = nextCache
  }

  const restoreQuestionState = (state?: PracticeAnswerState) => {
    clearAutoNextTimer()
    if (!state) {
      resetQuestionState()
      return
    }

    selectedOptions.value = originalLabelsToDisplayLabels(state.selectedOptions)
    correctOptions.value = originalLabelsToDisplayLabels(state.correctOptions)
    blankAnswer.value = state.blankAnswer
    openSubAnswers.value = { ...state.openSubAnswers }
    questionAnswered.value = state.questionAnswered
    answerCorrect.value = state.answerCorrect
    answerText.value =
      state.questionAnswered && isChoiceQuestion(currentQuestionType.value)
        ? buildCorrectAnswerText(
            state.correctOptions.length
              ? joinOptionLabels(state.correctOptions)
              : String(
                  currentQuestion.value.correctAnswer || currentQuestion.value.answer || ''
                ).trim()
          )
        : state.answerText
    answerAnalysis.value = state.answerAnalysis
    aiScore.value = state.aiScore
    aiFeedback.value = state.aiFeedback
    aiContent.value = state.aiContent
    aiError.value = state.aiError
  }

  const restoreCurrentQuestionState = () => {
    const key = questionStateKey()
    const cachedState = key ? answerStateCache.value[key] : undefined
    const completedState =
      practiceMode.value === 'wrong'
        ? undefined
        : buildCompletedQuestionState(currentQuestion.value)
    restoreQuestionState(cachedState || completedState)
  }

  const retryCurrentQuestion = () => {
    const key = questionStateKey()
    if (!key || answering.value || resettingPracticeSession.value) return
    resetQuestionState()
    memorizeMode.value = false
    answerHistoryExpanded.value = []
    // An explicit blank attempt must survive navigation without restoring the last saved result.
    answerStateCache.value = { ...answerStateCache.value, [key]: captureQuestionState() }
    pauseQuestionTimer()
    timedQuestionId = 0
    resetQuestionTimer(Number(currentQuestion.value.id))
    persistCurrentPracticePosition()
  }

  const startWrongReviewRound = (options: { discardDrafts?: boolean } = {}) => {
    if (practiceMode.value !== 'wrong') return
    answerHistoryExpanded.value = []
    const prefix = `${bankId.value}:`
    answerStateCache.value = Object.fromEntries(
      Object.entries(answerStateCache.value).filter(([key, state]) => {
        const isCurrentReview = key.startsWith(prefix) && key.endsWith(':wrong')
        return !isCurrentReview || (!options.discardDrafts && !state.questionAnswered)
      })
    )
    if (questionAnswered.value || options.discardDrafts) {
      resetQuestionState()
      pauseQuestionTimer()
      timedQuestionId = 0
      resetQuestionTimer(Number(currentQuestion.value.id || 0))
    }
  }

  const clearCurrentBankAnswerStates = () => {
    const prefix = `${bankId.value}:`
    answerStateCache.value = Object.fromEntries(
      Object.entries(answerStateCache.value).filter(([key]) => !key.startsWith(prefix))
    )
  }

  const switchToQuestion = (index: number, options: { closeAnswerSheet?: boolean } = {}) => {
    if (index < 0 || index >= questions.value.length) {
      return false
    }

    if (index !== currentIndex.value) {
      saveCurrentQuestionState()
      currentIndex.value = index
      restoreCurrentQuestionState()
      restoredPositionLabel.value = ''
    }
    persistCurrentPracticePosition()
    if (options.closeAnswerSheet) {
      answerSheetVisible.value = false
    }
    return true
  }

  const getPracticeStorage = (): Storage | undefined => {
    if (typeof window === 'undefined') return undefined
    try {
      return window.localStorage
    } catch {
      return undefined
    }
  }

  const setShuffleOptions = (value: string | number | boolean, persist = true) => {
    if (answering.value) return
    const enabled = value === true
    if (enabled !== shuffleOptions.value) {
      saveCurrentQuestionState()
      shuffleOptions.value = enabled
      restoreCurrentQuestionState()
    }
    if (persist) {
      try {
        getPracticeStorage()?.setItem(shuffleStorageKey.value, String(enabled))
      } catch {
        // The preference still applies for this session when storage is unavailable.
      }
    }
  }

  const syncPracticeQuestionQuery = (questionId: number) => {
    if (
      !questionId ||
      route.name !== 'UserPractice' ||
      Number(route.params.bankId || 0) !== bankId.value ||
      Number(route.query.questionId || 0) === questionId
    ) {
      return
    }
    void router
      .replace({
        name: 'UserPractice',
        params: { bankId: String(bankId.value) },
        query: mergePracticeQuestionQuery(route.query, questionId)
      })
      .catch((error) => console.warn('同步刷题位置失败:', error))
  }

  const persistCurrentPracticePosition = (syncQuery = true) => {
    const questionId = Number(currentQuestion.value?.id || 0)
    if (!questionId) return
    const storage = getPracticeStorage()
    if (storage) {
      writePracticeSessionQuestionId(storage, practiceSessionScope.value, questionId)
      writePracticeBankQuestionId(
        storage,
        Number(userStore.info?.userId || 0),
        bankId.value,
        questionId
      )
    }
    if (syncQuery) syncPracticeQuestionQuery(questionId)
  }

  function pauseQuestionTimer(): void {
    if (!questionTimerStartedAt) return
    questionElapsedMilliseconds += Math.max(0, Date.now() - questionTimerStartedAt)
    questionTimerStartedAt = 0
  }

  function resumeQuestionTimer(): void {
    if (
      questionTimerStartedAt ||
      !timedQuestionId ||
      document.visibilityState !== 'visible' ||
      !document.hasFocus()
    )
      return
    questionTimerStartedAt = Date.now()
  }

  function resetQuestionTimer(questionId: number): void {
    if (timedQuestionId === questionId) return
    pauseQuestionTimer()
    timedQuestionId = questionId
    questionElapsedMilliseconds = 0
    resumeQuestionTimer()
  }

  function currentQuestionDurationSeconds(): number {
    const activeMilliseconds = questionTimerStartedAt
      ? Math.max(0, Date.now() - questionTimerStartedAt)
      : 0
    return Math.min(
      2 * 60 * 60,
      Math.max(1, Math.round((questionElapsedMilliseconds + activeMilliseconds) / 1000))
    )
  }

  function handleQuestionVisibilityChange(): void {
    if (document.visibilityState === 'hidden') pauseQuestionTimer()
    else resumeQuestionTimer()
  }

  const resolveNextIndex = () => {
    restoredPositionLabel.value = ''
    if (questions.value.length === 0) {
      currentIndex.value = 0
      return
    }

    const storage = getPracticeStorage()
    const scopedQuestionId = storage
      ? readPracticeSessionQuestionId(storage, practiceSessionScope.value)
      : undefined
    const bankQuestionId = storage
      ? readPracticeBankQuestionId(storage, Number(userStore.info?.userId || 0), bankId.value)
      : undefined
    const resolved = resolvePracticePosition({
      questions: questions.value,
      explicitQuestionId: Number(route.query.questionId || 0),
      savedQuestionId: pickSavedPracticeQuestionId(
        questions.value,
        scopedQuestionId,
        bankQuestionId
      ),
      allowCompletedPractice: allowCompletedPractice.value
    })
    currentIndex.value = resolved.index
    if (resolved.questionId && storage) {
      writePracticeSessionQuestionId(storage, practiceSessionScope.value, resolved.questionId)
      writePracticeBankQuestionId(
        storage,
        Number(userStore.info?.userId || 0),
        bankId.value,
        resolved.questionId
      )
    }
    if (resolved.source === 'saved') {
      restoredPositionLabel.value = `已回到上次练习的第 ${resolved.index + 1} 题`
    }
    if (resolved.questionId && resolved.shouldSyncQuery) {
      syncPracticeQuestionQuery(resolved.questionId)
    }
  }

  const arrangeQuestionsForMode = (source: Api.Bigo.QuestionItem[]) => {
    const arranged = source.map((item) => ({ ...item }))

    if (practiceMode.value === 'type' && typeFilter.value) {
      const normalizedType = normalizeQuestionType(typeFilter.value)
      return arranged.filter((item) => normalizePracticeQuestionType(item) === normalizedType)
    }

    if (practiceMode.value === 'chapter' && chapterFilter.value) {
      return arranged.filter((item) => questionChapter(item) === chapterFilter.value)
    }

    if (practiceMode.value === 'random') {
      return arranged.sort((left, right) => {
        const leftScore = Number(left.id || 0) ^ randomSeed
        const rightScore = Number(right.id || 0) ^ randomSeed
        if (leftScore !== rightScore) {
          return leftScore - rightScore
        }
        return questionSortNo(left) - questionSortNo(right)
      })
    }

    if (practiceMode.value === 'chapter') {
      return arranged.sort((left, right) => {
        const chapterCompare = questionChapter(left).localeCompare(questionChapter(right))
        if (chapterCompare !== 0) {
          return chapterCompare
        }
        return questionSortNo(left) - questionSortNo(right)
      })
    }

    return arranged.sort((left, right) => questionSortNo(left) - questionSortNo(right))
  }

  const isWrongBookQuestion = (question: Api.Bigo.QuestionItem) => {
    return typeof question.inWrongBook === 'boolean'
      ? question.inWrongBook
      : question.correct === false
  }

  const refreshQuestions = () => {
    const sourceQuestions = allQuestions.value

    if (practiceMode.value === 'daily') {
      allowCompletedPractice.value = true
      const assignmentQuestions = dailyAssignmentQuestions.value
      const orderedIDs = dailyAssignmentQuestionIds.value.length
        ? dailyAssignmentQuestionIds.value
        : dailyQuestionIds.value
      if (orderedIDs.length === 0) {
        questions.value = [...assignmentQuestions]
      } else {
        const questionMap = new Map(assignmentQuestions.map((item) => [item.id, item]))
        questions.value = orderedIDs
          .map((questionID) => questionMap.get(questionID))
          .filter((item): item is PracticeQuestion => Boolean(item))
      }
      resolveNextIndex()
      return
    }

    if (practiceMode.value === 'wrong') {
      allowCompletedPractice.value = true
      questions.value = arrangeQuestionsForMode(sourceQuestions.filter(isWrongBookQuestion))
      resolveNextIndex()
      return
    }

    const hasIncomplete = sourceQuestions.some((item) => item.completed !== true)

    let base = sourceQuestions
    allowCompletedPractice.value = false

    if (!hasIncomplete) {
      const wrongQuestions = sourceQuestions.filter(isWrongBookQuestion)
      if (wrongQuestions.length > 0) {
        base = wrongQuestions
        allowCompletedPractice.value = true
      }
    }

    questions.value = arrangeQuestionsForMode(base)
    resolveNextIndex()
  }

  let bankDetailLoadVersion = 0
  const loadBankDetail = async (options: { preserveState?: boolean } = {}) => {
    const requestedBankId = bankId.value
    const loadVersion = ++bankDetailLoadVersion
    if (!requestedBankId) {
      return
    }

    if (options.preserveState !== false) {
      saveCurrentQuestionState()
    }
    const detail = await fetchBankDetail(requestedBankId)
    if (loadVersion !== bankDetailLoadVersion || bankId.value !== requestedBankId) return
    bankDetail.value = detail
    allQuestions.value = detail.questions || []
    dailyAssignmentQuestions.value = []
    dailyAssignmentQuestionIds.value = []
    if (practiceMode.value === 'daily') {
      const today = await fetchDailyQuestionToday()
      if (loadVersion !== bankDetailLoadVersion || bankId.value !== requestedBankId) return
      const requestedAssignmentID = Number(route.query.dailyAssignmentId || 0)
      if (
        today.assignment &&
        (!requestedAssignmentID || today.assignment.id === requestedAssignmentID) &&
        today.assignment.bankId === requestedBankId
      ) {
        dailyAssignmentQuestionIds.value = [...(today.assignment.questionIds || [])]
        dailyAssignmentQuestions.value = (today.assignment.questions || []).map((item) => ({
          ...item
        }))
      }
    }
    refreshQuestions()
    if (options.preserveState === false) {
      resetQuestionState()
    } else {
      restoreCurrentQuestionState()
    }
  }

  const updateLocalQuestionResult = (
    questionId: number,
    result: {
      correct: boolean
      selectedOption?: string
      correctAnswer?: string
      analysis?: string
      aiScore?: number
      aiFeedback?: string
      inWrongBook: boolean
    }
  ) => {
    allQuestions.value = allQuestions.value.map((item) => {
      if (item.id === questionId) {
        return {
          ...item,
          completed: true,
          correct: result.correct,
          selectedOption: result.selectedOption,
          correctAnswer: result.correctAnswer,
          analysis: result.analysis ?? item.analysis,
          aiScore: result.aiScore,
          aiFeedback: result.aiFeedback,
          inWrongBook: result.inWrongBook
        }
      }
      return item
    })

    questions.value = questions.value.map((item) => {
      if (item.id === questionId) {
        return {
          ...item,
          completed: true,
          correct: result.correct,
          selectedOption: result.selectedOption,
          correctAnswer: result.correctAnswer,
          analysis: result.analysis ?? item.analysis,
          aiScore: result.aiScore,
          aiFeedback: result.aiFeedback,
          inWrongBook: result.inWrongBook
        }
      }
      return item
    })
    dailyAssignmentQuestions.value = dailyAssignmentQuestions.value.map((item) => {
      if (item.id === questionId) {
        return {
          ...item,
          completed: true,
          correct: result.correct,
          selectedOption: result.selectedOption,
          correctAnswer: result.correctAnswer,
          analysis: result.analysis ?? item.analysis,
          aiScore: result.aiScore,
          aiFeedback: result.aiFeedback,
          inWrongBook: result.inWrongBook
        }
      }
      return item
    })
    if (practiceMode.value === 'wrong') {
      const normalKey = `${bankId.value}:${questionId}`
      const previousState = answerStateCache.value[normalKey]
      const updatedQuestion = allQuestions.value.find((item) => item.id === questionId)
      // Keep completed history views current without overwriting an unfinished normal-mode draft.
      if (previousState?.questionAnswered && updatedQuestion) {
        const updatedState = buildCompletedQuestionState(updatedQuestion)
        if (updatedState) {
          answerStateCache.value = {
            ...answerStateCache.value,
            [normalKey]: {
              ...updatedState,
              aiContent: previousState.aiContent,
              aiError: previousState.aiError
            }
          }
        }
      }
    }
  }

  const updateLocalQuestionNote = (questionId: number, note?: Api.Bigo.QuestionNote) => {
    const normalizedNote = note && String(note.content || '').trim() ? note : undefined
    const patchNote = (item: PracticeQuestion) => {
      if (item.id !== questionId) {
        return item
      }
      const next = { ...item }
      if (normalizedNote) {
        next.note = normalizedNote
      } else {
        delete next.note
      }
      return next
    }

    allQuestions.value = allQuestions.value.map(patchNote)
    questions.value = questions.value.map(patchNote)
  }

  const buildCorrectAnswerText = (correctAnswer: string) => {
    if (isBlankQuestion(currentQuestionType.value) || isOpenQuestion(currentQuestionType.value)) {
      return correctAnswer || '-'
    }

    const labels = originalLabelsToDisplayLabels(resolveChoiceAnswerLabels(correctAnswer))
    if (labels.length === 0) {
      return correctAnswer || '-'
    }

    return labels
      .map((label) => {
        const optionText =
          normalizedOptions.value.find((option) => option.label === label)?.text || ''
        return optionText ? `${label}. ${optionText}` : label
      })
      .join('；')
  }

  const buildOpenReferenceAnswer = () => {
    const parts: string[] = []
    const answer = String(currentQuestion.value.answer || '').trim()
    if (answer) {
      parts.push(answer)
    }
    currentOpenSubQuestions.value.forEach((item, index) => {
      const subAnswer = String(item.answer || '').trim()
      if (subAnswer) {
        parts.push(`小问 ${index + 1} 参考答案：${subAnswer}`)
      }
    })
    return parts.join('\n\n')
  }

  const buildOpenReferenceAnalysis = () => {
    const parts: string[] = []
    const analysis = String(currentQuestion.value.analysis || '').trim()
    if (analysis) {
      parts.push(analysis)
    }
    currentOpenSubQuestions.value.forEach((item, index) => {
      const subAnalysis = String(item.analysis || '').trim()
      if (subAnalysis) {
        parts.push(`### 小问 ${index + 1} 解析\n${subAnalysis}`)
      }
    })
    return parts.join('\n\n')
  }

  const visibleAnswerText = computed(() => {
    if (questionAnswered.value) {
      return answerText.value
    }
    if (!memorizeMode.value) {
      return ''
    }
    if (isOpenQuestion(currentQuestionType.value)) {
      return buildOpenReferenceAnswer() || '-'
    }
    return buildCorrectAnswerText(String(currentQuestion.value.answer || '').trim())
  })

  const visibleAnswerAnalysis = computed(() => {
    if (questionAnswered.value) {
      return answerAnalysis.value
    }
    if (!memorizeMode.value) {
      return ''
    }
    if (isOpenQuestion(currentQuestionType.value)) {
      return buildOpenReferenceAnalysis()
    }
    return String(currentQuestion.value.analysis || '').trim()
  })

  const submitAnswer = async (payload: Api.Bigo.PracticeSubmitPayload) => {
    if (!bankId.value || !currentQuestion.value?.id || answering.value) {
      return
    }

    const requestedBankId = bankId.value
    const requestedQuestionId = currentQuestion.value.id
    answering.value = true
    submitError.value = ''
    try {
      const result = await fetchSubmitQuestion(requestedBankId, requestedQuestionId, {
        selectedOption: payload.selectedOption,
        userAnswer: payload.userAnswer,
        correct: payload.correct,
        gradingMethod: payload.gradingMethod,
        manualCorrect: payload.manualCorrect,
        durationSeconds: currentQuestionDurationSeconds()
      })

      // A request may finish after navigation; never paint its result onto another question.
      if (bankId.value !== requestedBankId || currentQuestion.value.id !== requestedQuestionId)
        return

      const correct = result.correct === true
      const selectedAnswer = String(
        result.selectedOption || payload.selectedOption || payload.userAnswer || ''
      ).trim()
      const correctAnswer = String(
        result.correctAnswer || currentQuestion.value.answer || ''
      ).trim()
      const analysis = String(result.analysis || currentQuestion.value.analysis || '').trim()
      questionAnswered.value = true
      answerCorrect.value = correct
      answerText.value = buildCorrectAnswerText(correctAnswer)
      answerAnalysis.value = analysis
      aiScore.value = result.aiScore
      aiFeedback.value = String(result.aiFeedback || '').trim()

      if (isBlankQuestion(currentQuestionType.value) || isOpenQuestion(currentQuestionType.value)) {
        correctOptions.value = []
      } else {
        correctOptions.value = originalLabelsToDisplayLabels(
          resolveChoiceAnswerLabels(correctAnswer)
        )
      }

      updateLocalQuestionResult(currentQuestion.value.id, {
        correct,
        selectedOption: selectedAnswer,
        correctAnswer,
        analysis,
        aiScore: result.aiScore,
        aiFeedback: String(result.aiFeedback || '').trim(),
        inWrongBook: result.inWrongBook === true
      })
      if (result.record) {
        answerRecords.value = [
          result.record,
          ...answerRecords.value.filter((record) => record.id !== result.record?.id)
        ].slice(0, 20)
      } else {
        await loadQuestionAnswerRecords()
      }
      answerHistoryExpanded.value = ['records']
      saveCurrentQuestionState()

      if (autoNextOnCorrect.value && correct) {
        const answeredQuestionId = currentQuestion.value.id
        clearAutoNextTimer()
        autoNextTimer.value = window.setTimeout(() => {
          autoNextTimer.value = undefined
          goNextQuestion({ fromQuestionId: answeredQuestionId, silent: true })
        }, 500)
      }
    } catch (error) {
      if (bankId.value === requestedBankId && currentQuestion.value.id === requestedQuestionId) {
        submitError.value = error instanceof Error ? error.message : '提交失败，请稍后重试。'
      }
    } finally {
      answering.value = false
    }
  }

  const onChoiceOptionClick = async (label: string) => {
    if (
      !isChoiceQuestion(currentQuestionType.value) ||
      questionAnswered.value ||
      answering.value ||
      memorizeMode.value
    ) {
      return
    }

    if (isMultiChoice(currentQuestionType.value)) {
      if (selectedOptions.value.includes(label)) {
        selectedOptions.value = selectedOptions.value.filter((item) => item !== label)
      } else {
        selectedOptions.value = [...selectedOptions.value, label]
      }
      return
    }

    selectedOptions.value = [label]
    await submitAnswer({ selectedOption: displayLabelToOriginalLabel(label) })
  }

  const selectAllMultiChoice = () => {
    if (
      !isMultiChoice(currentQuestionType.value) ||
      questionAnswered.value ||
      answering.value ||
      memorizeMode.value
    ) {
      return
    }
    selectedOptions.value = normalizedOptions.value.map((option) => option.label)
    saveCurrentQuestionState()
  }

  const submitMultiChoice = async () => {
    if (
      !isMultiChoice(currentQuestionType.value) ||
      questionAnswered.value ||
      answering.value ||
      memorizeMode.value
    ) {
      return
    }
    if (selectedOptions.value.length === 0) {
      ElMessage.warning('请先选择至少一个选项')
      return
    }

    await submitAnswer({
      selectedOption: joinOptionLabels(displayLabelsToOriginalLabels(selectedOptions.value))
    })
  }

  const submitBlankAnswer = async () => {
    if (
      !isBlankQuestion(currentQuestionType.value) ||
      questionAnswered.value ||
      answering.value ||
      memorizeMode.value
    ) {
      return
    }
    const prepared = blankAnswerSubmission(blankAnswer.value, currentQuestion.value.title)
    if (!prepared.userAnswer || prepared.missing.length) {
      ElMessage.warning(
        prepared.missing.length
          ? `请填写第 ${prepared.missing.join('、')} 空，或上传手写作答`
          : '请先填写答案或上传手写作答'
      )
      return
    }

    await submitAnswer({
      userAnswer: prepared.userAnswer,
      gradingMethod: prepared.needsAI ? 'ai' : undefined
    })
  }

  const submitBlankManualAnswer = async (correct: boolean) => {
    if (!isBlankQuestion(currentQuestionType.value) || questionAnswered.value || answering.value)
      return
    manualOpenChoice.value = correct
    try {
      await submitAnswer({
        gradingMethod: 'manual',
        manualCorrect: correct,
        userAnswer: blankAnswerSubmission(blankAnswer.value, currentQuestion.value.title).userAnswer
      })
    } finally {
      manualOpenChoice.value = undefined
    }
  }

  const submitPaperSelfAssessment = async (correct: boolean) => {
    if (
      !isWrittenPracticeQuestion(currentQuestionType.value) ||
      answering.value ||
      (questionAnswered.value && !paperReassessmentEditing.value)
    )
      return
    const requestedBankId = bankId.value
    const requestedQuestionId = currentQuestion.value.id
    manualOpenChoice.value = correct
    try {
      await submitAnswer({
        gradingMethod: 'manual',
        manualCorrect: correct,
        userAnswer: buildPaperPracticeAnswer({
          questionType: currentQuestionType.value,
          questionTitle: currentQuestion.value.title,
          blankAnswer: blankAnswer.value,
          openAnswerSlots: openAnswerSlots.value,
          openSubAnswers: openSubAnswers.value,
          previousAnswer: questionAnswered.value
            ? currentQuestion.value.selectedOption ||
              answerRecords.value.find((record) => record.questionId === requestedQuestionId)
                ?.userAnswer
            : undefined
        })
      })
      if (
        bankId.value === requestedBankId &&
        currentQuestion.value.id === requestedQuestionId &&
        !submitError.value
      )
        paperReassessmentEditing.value = false
    } finally {
      manualOpenChoice.value = undefined
    }
  }

  const submitOpenAnswer = async () => {
    if (
      !isOpenQuestion(currentQuestionType.value) ||
      questionAnswered.value ||
      answering.value ||
      memorizeMode.value
    ) {
      return
    }
    const value = buildOpenUserAnswerText(openAnswerSlots.value, openSubAnswers.value)
    if (!value) {
      ElMessage.warning('请先填写作答')
      return
    }

    await submitAnswer({ userAnswer: value })
  }

  const submitOpenManualAnswer = async (correct: boolean) => {
    if (!isOpenQuestion(currentQuestionType.value) || questionAnswered.value || answering.value)
      return
    manualOpenChoice.value = correct
    try {
      await submitAnswer({
        gradingMethod: 'manual',
        manualCorrect: correct,
        userAnswer: buildOpenUserAnswerText(openAnswerSlots.value, openSubAnswers.value)
      })
    } finally {
      manualOpenChoice.value = undefined
    }
  }

  const uploadAnswerImage = async (file: File): Promise<string> => {
    const result = await fetchUploadImage(file)
    return result.url
  }

  const addCurrentQuestionToWrongBook = async () => {
    const questionId = currentQuestion.value?.id
    if (
      !bankId.value ||
      !questionId ||
      currentQuestion.value.inWrongBook ||
      wrongBookAdding.value
    ) {
      return
    }

    wrongBookAdding.value = true
    try {
      const result = await fetchAddQuestionToWrongBook(bankId.value, questionId)
      if (result.inWrongBook) {
        const selectedAnswer = String(result.selectedOption || '').trim()
        const correctAnswer = String(
          result.correctAnswer || currentQuestion.value.answer || ''
        ).trim()
        questionAnswered.value = true
        answerCorrect.value = false
        answerText.value = buildCorrectAnswerText(correctAnswer)
        answerAnalysis.value = String(currentQuestion.value.analysis || '').trim()
        aiScore.value = undefined
        aiFeedback.value = ''
        selectedOptions.value = []
        correctOptions.value =
          isBlankQuestion(currentQuestionType.value) || isOpenQuestion(currentQuestionType.value)
            ? []
            : originalLabelsToDisplayLabels(resolveChoiceAnswerLabels(correctAnswer))
        blankAnswer.value = isBlankQuestion(currentQuestionType.value) ? selectedAnswer : ''
        if (isOpenQuestion(currentQuestionType.value)) {
          const firstSlot = openAnswerSlots.value[0]
          openSubAnswers.value = firstSlot ? { [firstSlot.key]: selectedAnswer } : {}
        }
        updateLocalQuestionResult(questionId, {
          correct: false,
          selectedOption: selectedAnswer,
          correctAnswer,
          analysis: answerAnalysis.value,
          inWrongBook: true
        })
        saveCurrentQuestionState()
        if (result.record) {
          answerRecords.value = [
            result.record,
            ...answerRecords.value.filter((record) => record.id !== result.record?.id)
          ].slice(0, 20)
        } else {
          await loadQuestionAnswerRecords()
        }
        ElMessage.success(
          result.wrongBookName
            ? `已记为作答错误并加入“${result.wrongBookName}”`
            : '已记为作答错误并加入错题本'
        )
      }
    } finally {
      wrongBookAdding.value = false
    }
  }

  const openNoteDialog = async () => {
    const questionId = currentQuestion.value?.id
    if (!bankId.value || !questionId) {
      return
    }

    noteDialogVisible.value = true
    noteDraft.value = currentNoteContent.value
    noteLoading.value = true
    try {
      const note = await fetchQuestionNote(bankId.value, questionId)
      updateLocalQuestionNote(questionId, note)
      noteDraft.value = String(note.content || '')
    } finally {
      noteLoading.value = false
    }
  }

  const saveCurrentNote = async () => {
    const questionId = currentQuestion.value?.id
    if (!bankId.value || !questionId || noteSaving.value) {
      return
    }

    noteSaving.value = true
    try {
      const note = await fetchSaveQuestionNote(bankId.value, questionId, noteDraft.value)
      updateLocalQuestionNote(questionId, note)
      noteDraft.value = String(note.content || '')
      noteDialogVisible.value = false
      if (notesDrawerVisible.value) {
        await loadQuestionNotes()
      }
    } finally {
      noteSaving.value = false
    }
  }

  const deleteCurrentNote = async () => {
    const questionId = currentQuestion.value?.id
    if (!bankId.value || !questionId || noteSaving.value) {
      return
    }

    await ElMessageBox.confirm('删除这道题的笔记后不可恢复，是否继续？', '删除笔记', {
      type: 'warning'
    })

    noteSaving.value = true
    try {
      await fetchSaveQuestionNote(bankId.value, questionId, '')
      updateLocalQuestionNote(questionId)
      noteDraft.value = ''
      noteDialogVisible.value = false
      if (notesDrawerVisible.value) {
        await loadQuestionNotes()
      }
    } finally {
      noteSaving.value = false
    }
  }

  const loadQuestionNotes = async () => {
    if (!bankId.value) {
      allNotes.value = []
      return
    }

    noteLoading.value = true
    try {
      allNotes.value = await fetchQuestionNotes(bankId.value)
    } finally {
      noteLoading.value = false
    }
  }

  const openNotesDrawer = async () => {
    notesDrawerVisible.value = true
    await loadQuestionNotes()
  }

  const jumpToNoteQuestion = async (note: Api.Bigo.QuestionNote) => {
    const questionId = Number(note.questionId || 0)
    if (!questionId) {
      return
    }

    let index = questions.value.findIndex((item) => item.id === questionId)
    if (index < 0) {
      saveCurrentQuestionState()
      practiceMode.value = 'sequential'
      typeFilter.value = undefined
      chapterFilter.value = undefined
      allowCompletedPractice.value = true
      questions.value = arrangeQuestionsForMode(allQuestions.value)
      index = questions.value.findIndex((item) => item.id === questionId)

      await router.replace({
        name: 'UserPractice',
        params: { bankId: String(bankId.value) },
        query: buildPracticeModeQuery(route.query, {
          mode: 'sequential',
          questionId
        })
      })
      index = questions.value.findIndex((item) => item.id === questionId)
    }

    if (index < 0) {
      ElMessage.warning('这道题可能已被删除')
      return
    }

    switchQuestion(index)
    notesDrawerVisible.value = false
  }

  const goPreviousQuestion = () => {
    if (currentIndex.value <= 0) {
      return
    }

    switchToQuestion(currentIndex.value - 1)
  }

  const goNextQuestion = (options: { fromQuestionId?: number; silent?: boolean } = {}) => {
    if (questions.value.length === 0) {
      return false
    }

    if (options.fromQuestionId && currentQuestion.value.id !== options.fromQuestionId) {
      return false
    }

    if (currentIndex.value < questions.value.length - 1) {
      return switchToQuestion(currentIndex.value + 1)
    }

    if (nextUnansweredIndex.value >= 0) {
      return switchToQuestion(nextUnansweredIndex.value)
    }

    if (!options.silent) {
      if (practiceStats.value.remaining === 0) {
        ElMessage.success('本轮练习已完成')
      } else {
        ElMessage.info('已经是最后一题')
      }
    }

    return false
  }

  const shouldIgnoreKeyboardNavigation = (target: EventTarget | null) => {
    if (
      answering.value ||
      modeDialogVisible.value ||
      noteDialogVisible.value ||
      notesDrawerVisible.value ||
      answerSheetVisible.value
    ) {
      return true
    }

    if (!(target instanceof HTMLElement)) {
      return false
    }

    return Boolean(
      target.closest(
        'input, textarea, select, button, [contenteditable="true"], .el-input, .el-textarea, .cm-editor, .ProseMirror'
      )
    )
  }

  const handlePracticeKeydown = (event: KeyboardEvent) => {
    if (!practiceViewActive.value || route.name !== 'UserPractice') return
    if (
      event.defaultPrevented ||
      event.altKey ||
      event.ctrlKey ||
      event.metaKey ||
      event.shiftKey
    ) {
      return
    }
    if (event.key !== 'ArrowUp' && event.key !== 'ArrowDown') {
      return
    }
    if (shouldIgnoreKeyboardNavigation(event.target)) {
      return
    }

    event.preventDefault()
    if (event.key === 'ArrowUp') {
      goPreviousQuestion()
      return
    }
    goNextQuestion()
  }

  const switchQuestion = (index: number) => {
    switchToQuestion(index, { closeAnswerSheet: true })
  }

  const sheetItemClass = (item: Api.Bigo.QuestionItem, index: number) => {
    if (index === currentIndex.value) {
      return 'is-current'
    }
    const result = getPracticeQuestionResult(item)
    if (result.correct === true) {
      return 'is-correct'
    }
    if (result.correct === false) {
      return 'is-wrong'
    }
    return 'is-default'
  }

  const resetPractice = async () => {
    if (!bankId.value || answering.value || resettingPracticeSession.value) {
      return
    }

    if (practiceMode.value === 'wrong') {
      resettingPracticeSession.value = true
      try {
        startWrongReviewRound({ discardDrafts: true })
        memorizeMode.value = false
        await loadBankDetail({ preserveState: false })
        currentIndex.value = 0
        restoreCurrentQuestionState()
        persistCurrentPracticePosition()
        answerSheetVisible.value = false
      } finally {
        resettingPracticeSession.value = false
      }
      return
    }

    await ElMessageBox.confirm('将清空当前题库作答状态，是否继续？', '从头再来', {
      type: 'warning'
    })

    resettingPracticeSession.value = true
    try {
      await fetchResetPractice(bankId.value)
      restoredPositionLabel.value = ''
      clearCurrentBankAnswerStates()
      const storage = getPracticeStorage()
      if (storage) {
        clearPracticeBankSessions(storage, userStore.info?.userId || 0, bankId.value)
      }
      await router.replace({
        name: 'UserPractice',
        params: { bankId: String(bankId.value) },
        query: buildPracticeModeQuery(route.query, {
          mode: practiceMode.value,
          type: typeFilter.value,
          chapter: chapterFilter.value
        })
      })
      await loadBankDetail({ preserveState: false })
      answerSheetVisible.value = false
    } finally {
      resettingPracticeSession.value = false
    }
  }

  watch(
    () => `${bankId.value}:${currentQuestion.value.id || 0}`,
    () => {
      paperReassessmentEditing.value = false
      paperReferenceVisible.value = false
    }
  )

  const loadQuestionAnswerRecords = async () => {
    const requestedBankId = bankId.value
    const requestedQuestionId = Number(currentQuestion.value?.id || 0)
    if (!requestedBankId || !requestedQuestionId) {
      answerRecords.value = []
      return
    }

    answerRecordsLoading.value = true
    try {
      const records = await fetchQuestionAnswerRecords(requestedBankId, requestedQuestionId, 20)
      if (
        bankId.value === requestedBankId &&
        Number(currentQuestion.value?.id || 0) === requestedQuestionId
      ) {
        answerRecords.value = mergePracticeAnswerRecords(
          answerRecords.value,
          records || [],
          requestedQuestionId
        )
      }
    } finally {
      if (
        bankId.value === requestedBankId &&
        Number(currentQuestion.value?.id || 0) === requestedQuestionId
      ) {
        answerRecordsLoading.value = false
      }
    }
  }

  const generateAiExplain = async () => {
    if (!bankId.value || !currentQuestion.value?.id) {
      return
    }

    const cachedContent = String(currentQuestion.value.aiExplanation || '').trim()
    if (cachedContent) {
      aiError.value = ''
      aiContent.value = cachedContent
      saveCurrentQuestionState()
      return
    }

    aiLoading.value = true
    aiError.value = ''
    try {
      const result = await fetchQuestionAiExplanation(bankId.value, currentQuestion.value.id)
      const content = String(result.content || '').trim()
      aiContent.value = content || '暂无 AI 解析，请稍后重试。'
      if (content) {
        cacheQuestionAIExplanation(currentQuestion.value.id, content)
      }
      saveCurrentQuestionState()
    } catch (error: any) {
      aiError.value = error?.message || '生成失败，请稍后重试'
      saveCurrentQuestionState()
    } finally {
      aiLoading.value = false
    }
  }

  const cacheQuestionAIExplanation = (questionId: number, content: string) => {
    allQuestions.value = allQuestions.value.map((item) => {
      if (item.id === questionId) {
        return { ...item, aiExplanation: content }
      }
      return item
    })
    questions.value = questions.value.map((item) => {
      if (item.id === questionId) {
        return { ...item, aiExplanation: content }
      }
      return item
    })
  }

  const openCurrentQuestionEditor = () => {
    if (!canEditCurrentQuestion.value || answering.value || aiLoading.value) return
    const original = allQuestions.value.find((item) => item.id === currentQuestion.value.id)
    if (!original) return void ElMessage.warning('题库原题已不存在，请重新载入题库')
    clearAutoNextTimer()
    editingPracticeQuestion.value = original
    editingPracticeBankId.value = bankId.value
    questionEditorVisible.value = true
  }

  const applyEditedPracticeQuestion = (updated: Api.Bigo.QuestionItem, requestedBankId: number) => {
    if (!canEditPracticeBank(bankDetail.value, bankId.value) || requestedBankId !== bankId.value)
      return
    const previous = allQuestions.value.find((item) => item.id === updated.id)
    const needsNewAttempt = !previous || practiceQuestionGradingChanged(previous, updated)
    const isCurrent = currentQuestion.value.id === updated.id
    if (isCurrent) saveCurrentQuestionState()
    const patch = (item: PracticeQuestion) =>
      item.id === updated.id ? mergePracticeQuestionEdit(item, updated) : item
    allQuestions.value = allQuestions.value.map(patch)
    questions.value = questions.value.map(patch)
    dailyAssignmentQuestions.value = dailyAssignmentQuestions.value.map(patch)
    if (bankDetail.value) bankDetail.value.questions = bankDetail.value.questions.map(patch)
    const reference = editedQuestionReference(updated)
    const keys = [`${requestedBankId}:${updated.id}`, `${requestedBankId}:${updated.id}:wrong`]
    const nextCache = { ...answerStateCache.value }
    for (const key of keys) {
      if (!nextCache[key]) continue
      if (needsNewAttempt) {
        nextCache[key] = createEmptyPracticeAnswerState()
        continue
      }
      nextCache[key] = {
        ...nextCache[key],
        correctOptions: isChoiceQuestion(updated.type)
          ? resolveChoiceAnswerLabels(updated.answer || '', updated)
          : [],
        answerText: reference.answer,
        answerAnalysis: reference.analysis,
        aiContent: '',
        aiError: ''
      }
    }
    answerStateCache.value = nextCache
    if (isCurrent) {
      if (needsNewAttempt) {
        retryCurrentQuestion()
        ElMessage.success('题目已更新，请重新作答；历史作答记录保留')
      } else {
        restoreCurrentQuestionState()
      }
      aiContent.value = ''
      aiError.value = ''
      persistCurrentPracticePosition(false)
    }
  }

  const buildAiPracticeContext = (): AiPracticeContextPayload | undefined => {
    const question = currentQuestion.value
    if (!question?.id) {
      return undefined
    }

    const includeAnswerContext = questionAnswered.value || memorizeMode.value
    return {
      bankId: bankId.value,
      bankName: bankDetail.value?.name,
      questionId: question.id,
      title: String(question.title || '').trim(),
      type: questionTypeLabel(currentQuestionType.value),
      chapter: questionChapter(question),
      options: normalizedOptions.value.map((option) => `${option.label}. ${option.text}`),
      subQuestions: currentOpenSubQuestions.value.map(
        (item, index) => `小问 ${index + 1}：${String(item.title || '').trim()}`
      ),
      answer: includeAnswerContext
        ? String(visibleAnswerText.value || question.answer || '').trim()
        : undefined,
      analysis: includeAnswerContext
        ? String(visibleAnswerAnalysis.value || question.analysis || '').trim()
        : undefined
    }
  }

  const syncAiPracticeContext = () => {
    mittBus.emit('setAiPracticeContext', buildAiPracticeContext())
  }

  const openModeDialog = () => {
    draftMode.value = practiceMode.value
    draftType.value = typeFilter.value
    draftChapter.value = chapterFilter.value
    modeDialogVisible.value = true
  }

  const applyModeChange = async () => {
    if (draftMode.value === 'type' && !draftType.value && availableTypes.value.length > 0) {
      draftType.value = availableTypes.value[0]
    }

    modeDialogVisible.value = false
    await router.replace({
      name: 'UserPractice',
      params: { bankId: String(bankId.value) },
      query: buildPracticeModeQuery(route.query, {
        mode: draftMode.value,
        type: draftMode.value === 'type' ? draftType.value : undefined,
        chapter: draftMode.value === 'chapter' ? draftChapter.value : undefined
      })
    })
    refreshQuestions()
    restoreCurrentQuestionState()
  }

  const goToBanks = () => {
    persistCurrentPracticePosition(false)
    router.push({ name: 'UserBanks' })
  }

  const openAnswerSheet = () => {
    answerSheetVisible.value = true
  }

  const applyPracticeRouteQuery = (query: typeof route.query) => {
    const mode = normalizeMode(query.mode)
    const type = String(query.type || '').trim()
    const chapter = String(query.chapter || '').trim()

    // Save under the outgoing mode before changing the cache scope.
    if (!resettingPracticeSession.value && allQuestions.value.length > 0) saveCurrentQuestionState()
    const enteringWrongReview = mode === 'wrong' && practiceMode.value !== 'wrong'
    practiceMode.value = mode
    typeFilter.value = type || undefined
    chapterFilter.value = chapter || undefined

    if (resettingPracticeSession.value) return
    if (enteringWrongReview) startWrongReviewRound()
    if (allQuestions.value.length > 0) {
      refreshQuestions()
      restoreCurrentQuestionState()
    }
  }

  watch(
    shuffleStorageKey,
    (key) => {
      try {
        setShuffleOptions(getPracticeStorage()?.getItem(key) !== 'false', false)
      } catch {
        setShuffleOptions(true, false)
      }
    },
    { immediate: true }
  )

  watch(
    () => route.query,
    (query) => {
      if (!practiceViewActive.value || route.name !== 'UserPractice') return
      applyPracticeRouteQuery(query)
    },
    { immediate: true }
  )

  watch(
    () => [route.name, route.params.bankId],
    () => {
      if (!practiceViewActive.value || route.name !== 'UserPractice') return
      loadBankDetail()
    },
    { immediate: true, flush: 'post' }
  )

  watch(memorizeMode, (value) => {
    if (typeof window !== 'undefined') {
      window.localStorage.setItem(memorizeStorageKey, String(value))
    }
  })

  watch(
    () => [bankId.value, bankDetail.value?.id, currentQuestion.value?.id],
    () => {
      if (
        !practiceViewActive.value ||
        route.name !== 'UserPractice' ||
        Number(bankDetail.value?.id || 0) !== bankId.value
      ) {
        return
      }
      answerRecords.value = []
      loadQuestionAnswerRecords()
    },
    { immediate: true }
  )

  watch(
    () => Number(currentQuestion.value?.id || 0),
    (questionId) => resetQuestionTimer(questionId),
    { immediate: true }
  )

  watch(
    () => [
      bankId.value,
      bankDetail.value?.id,
      bankDetail.value?.name,
      currentQuestion.value?.id,
      currentQuestion.value?.title,
      currentQuestionType.value,
      questionChapter(currentQuestion.value),
      normalizedOptions.value.map((item) => `${item.label}.${item.text}`).join('|'),
      currentOpenSubQuestions.value.map((item) => item.title).join('|'),
      questionAnswered.value,
      answerText.value,
      answerAnalysis.value,
      memorizeMode.value,
      visibleAnswerText.value,
      visibleAnswerAnalysis.value
    ],
    () => {
      if (
        !practiceViewActive.value ||
        route.name !== 'UserPractice' ||
        Number(bankDetail.value?.id || 0) !== bankId.value
      ) {
        return
      }
      syncAiPracticeContext()
    },
    { immediate: true }
  )

  onMounted(() => {
    window.addEventListener('keydown', handlePracticeKeydown)
    window.addEventListener('focus', resumeQuestionTimer)
    window.addEventListener('blur', pauseQuestionTimer)
    document.addEventListener('visibilitychange', handleQuestionVisibilityChange)
  })

  onActivated(() => {
    practiceViewActive.value = true
    if (wasPracticeViewDeactivated && route.name === 'UserPractice') {
      wasPracticeViewDeactivated = false
      applyPracticeRouteQuery(route.query)
      if (practiceMode.value === 'wrong') {
        startWrongReviewRound()
        restoreCurrentQuestionState()
        void loadBankDetail()
      } else if (
        practiceMode.value === 'daily' ||
        Number(bankDetail.value?.id || 0) !== bankId.value
      ) {
        void loadBankDetail()
      } else {
        void loadQuestionAnswerRecords()
      }
    }
    syncAiPracticeContext()
    resumeQuestionTimer()
  })

  onDeactivated(() => {
    pauseQuestionTimer()
    practiceViewActive.value = false
    wasPracticeViewDeactivated = true
    mittBus.emit('setAiPracticeContext', undefined)
  })

  onBeforeRouteUpdate((to, from) => {
    if (Number(to.params.bankId || 0) === Number(from.params.bankId || 0)) return
    saveCurrentQuestionState()
    persistCurrentPracticePosition(false)
    practiceViewActive.value = false
  })

  onBeforeRouteLeave(() => {
    pauseQuestionTimer()
    saveCurrentQuestionState()
    persistCurrentPracticePosition(false)
    practiceViewActive.value = false
  })

  onUnmounted(() => {
    window.removeEventListener('keydown', handlePracticeKeydown)
    window.removeEventListener('focus', resumeQuestionTimer)
    window.removeEventListener('blur', pauseQuestionTimer)
    document.removeEventListener('visibilitychange', handleQuestionVisibilityChange)
    pauseQuestionTimer()
    saveCurrentQuestionState()
    persistCurrentPracticePosition(false)
    clearAutoNextTimer()
    mittBus.emit('setAiPracticeContext', undefined)
  })
</script>

<style scoped>
  .practice-breadcrumb {
    padding: 0 2px;
  }

  .practice-breadcrumb-link {
    padding: 0;
    color: var(--art-gray-600);
    cursor: pointer;
    background: transparent;
    border: 0;

    &:hover {
      color: var(--main-color);
    }
  }

  .question-card {
    border-radius: 12px;
  }

  .question-title {
    font-size: 18px;
    font-weight: 700;
    color: var(--art-gray-900);
    line-height: 1.6;
  }

  :deep(.question-title.markdown-body) {
    font-weight: 400;

    img {
      max-width: 100%;
      border-radius: 8px;
      border: 1px solid var(--art-border-color);
    }

    p {
      margin-bottom: 0.75rem;
    }
  }

  .open-sub-question-list,
  .open-answer-block {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .open-sub-question,
  .open-answer-block {
    padding: 12px;
    border: 1px solid var(--art-border-color);
    border-radius: 8px;
    background: var(--el-fill-color-extra-light);
  }

  .open-sub-question-head,
  .open-answer-head {
    margin-bottom: 8px;
    font-weight: 700;
    color: var(--el-text-color-primary);
  }

  .option-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .option-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px 14px;
    border: 1px solid var(--art-border-color);
    border-radius: 10px;
    cursor: pointer;
    transition: all 0.2s;
  }

  .option-item:hover {
    border-color: var(--el-color-primary);
  }

  .option-item .label {
    width: 28px;
    height: 28px;
    border-radius: 999px;
    text-align: center;
    line-height: 28px;
    background: #f3f4f6;
    color: #374151;
    font-weight: 700;
    flex-shrink: 0;
  }

  .option-item .text {
    flex: 1;
    min-width: 0;
  }

  .option-item .text :deep(p) {
    margin: 0;
  }

  .option-item.is-selected {
    border-color: var(--el-color-primary);
    background: #eff6ff;
  }

  .option-item.is-correct {
    border-color: #16a34a;
    background: #ecfdf3;
  }

  .option-item.is-correct .label {
    background: #16a34a;
    color: #fff;
  }

  .option-item.is-wrong {
    border-color: #ef4444;
    background: #fef2f2;
  }

  .option-item.is-wrong .label {
    background: #ef4444;
    color: #fff;
  }

  .answer-result {
    padding: 12px;
    border-radius: 10px;
    background: #f8fafc;
  }

  .answer-history {
    padding: 0 12px;
    border: 1px solid var(--art-border-color);
    border-radius: 10px;
    background: var(--el-bg-color);
  }

  .answer-history-title,
  .answer-record-head,
  .answer-record-status {
    display: flex;
    align-items: center;
  }

  .answer-history-title,
  .answer-record-status {
    gap: 8px;
  }

  .answer-record-list {
    display: flex;
    min-height: 72px;
    flex-direction: column;
    gap: 10px;
    padding-bottom: 12px;
  }

  .answer-record-item {
    padding: 12px;
    border: 1px solid var(--art-border-color);
    border-radius: 8px;
    background: var(--el-fill-color-extra-light);
  }

  .answer-record-head {
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 10px;
  }

  .answer-record-time,
  .answer-record-score,
  .answer-record-label {
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }

  .answer-record-label {
    margin-bottom: 4px;
  }

  .answer-record-content {
    font-size: 14px;
    line-height: 1.7;
  }

  .answer-record-feedback {
    margin-top: 8px;
    color: var(--el-text-color-regular);
    font-size: 13px;
    line-height: 1.6;
  }

  .practice-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 12px;
    align-items: center;
    justify-content: space-between;
    padding: 12px;
    border: 1px solid var(--art-border-color);
    border-radius: 10px;
    background: #f8fafc;
  }

  .practice-preferences {
    display: flex;
    flex-wrap: wrap;
    gap: 8px 16px;
    align-items: center;
  }

  .practice-preferences :deep(.el-checkbox) {
    margin-right: 0;
  }

  .practice-nav {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    align-items: center;
    justify-content: flex-end;
  }

  .result-item {
    font-size: 14px;
    line-height: 1.7;
  }

  .ai-box {
    border: 1px dashed var(--art-border-color);
    border-radius: 10px;
    padding: 12px;
    background: #f8fbff;
  }

  .note-box {
    border: 1px solid #d7eadc;
    border-radius: 10px;
    padding: 12px;
    background: #f7fcf8;
  }

  .result-markdown,
  .ai-content,
  .note-content {
    font-size: 14px;
    line-height: 1.7;

    :deep(p),
    :deep(ol),
    :deep(ul),
    :deep(blockquote),
    :deep(pre),
    :deep(table) {
      margin-bottom: 8px;
    }

    :deep(:last-child) {
      margin-bottom: 0;
    }
  }

  .notes-toolbar {
    display: flex;
    justify-content: flex-end;
    margin-bottom: 12px;
  }

  .notes-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
    min-height: 120px;
  }

  .note-card {
    padding: 12px;
    border: 1px solid var(--art-border-color);
    border-radius: 8px;
    background: var(--el-fill-color-extra-light);
    cursor: pointer;
    transition:
      border-color 0.2s,
      background 0.2s;
  }

  .note-card:hover {
    border-color: var(--el-color-primary);
    background: #f8fbff;
  }

  .note-card-head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
  }

  .note-title {
    min-width: 0;
    color: var(--el-text-color-primary);
    font-weight: 700;
    line-height: 1.5;
    overflow-wrap: anywhere;
  }

  .note-meta {
    margin-top: 4px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }

  .sheet-grid {
    display: grid;
    grid-template-columns: repeat(8, minmax(0, 1fr));
    gap: 10px;
  }

  .sheet-item {
    height: 36px;
    border-radius: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 700;
    cursor: pointer;
    border: 1px solid transparent;
    background: #f3f4f6;
    color: #4b5563;
  }

  .sheet-item.is-current {
    border-color: var(--el-color-primary);
    color: var(--el-color-primary);
    background: #eef4ff;
  }

  .sheet-item.is-correct {
    color: #15803d;
    background: #e8f9ee;
  }

  .sheet-item.is-wrong {
    color: #dc2626;
    background: #feecec;
  }

  @media (max-width: 768px) {
    .question-card-head {
      align-items: flex-start;
      flex-wrap: wrap;
    }

    .question-head-actions {
      flex-wrap: wrap;
    }

    .practice-actions {
      align-items: stretch;
      flex-direction: column;
    }

    .practice-nav {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    .practice-nav :deep(.el-button) {
      width: 100%;
      margin-left: 0;
    }

    .sheet-grid {
      grid-template-columns: repeat(6, minmax(0, 1fr));
    }
  }
</style>
