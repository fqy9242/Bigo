<template>
  <div class="admin-questions p-4">
    <ElCard shadow="never" class="hero-card">
      <div class="hero-head">
        <div>
          <h3>题目资产中心</h3>
          <p>集中管理题库题目，支持筛选检索、详情审阅、批量导入与快速新增。</p>
        </div>
        <ElSpace class="hero-actions" wrap>
          <ElButton @click="refresh" :loading="loading">刷新</ElButton>
          <ElPopconfirm
            :title="`确认删除题库“${currentBankName || ''}”吗？删除后不可恢复。`"
            @confirm="removeCurrentBank"
          >
            <template #reference>
              <ElButton type="danger" plain :disabled="!currentBankId">删除题库</ElButton>
            </template>
          </ElPopconfirm>
          <ElButton :disabled="!currentBankId" @click="openExportDialog">导出题目/试卷</ElButton>
          <ElButton type="primary" plain :disabled="!currentBankId" @click="openPaperGradeDialog">
            AI 图片阅卷
          </ElButton>
          <ElButton :disabled="!currentBankId" @click="paperGradeHistoryVisible = true">
            阅卷记录
          </ElButton>
          <ElButton @click="router.push({ name: 'AdminGradingRules' })">阅卷规则</ElButton>
          <ElButton
            type="warning"
            plain
            :disabled="!currentBankId"
            :loading="aiFilling"
            @click="fillMissingAnswers"
          >
            AI 补全答案
          </ElButton>
          <ElButton type="primary" :disabled="!currentBankId" @click="openImportDialog"
            >导入题目</ElButton
          >
          <ElButton type="success" :disabled="!currentBankId" @click="openCreateQuestion"
            >新增题目</ElButton
          >
        </ElSpace>
      </div>

      <ElForm :inline="true" class="filter-form mt-3">
        <ElFormItem label="题库">
          <ElSelect
            v-model="currentBankId"
            style="width: 280px"
            placeholder="请选择题库"
            @change="loadBankDetail"
          >
            <ElOption v-for="item in banks" :key="item.id" :label="item.name" :value="item.id" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="关键字">
          <ElInput
            v-model.trim="filters.keyword"
            placeholder="题干/答案/解析"
            clearable
            style="width: 220px"
          />
        </ElFormItem>
        <ElFormItem label="题型">
          <ElSelect v-model="filters.type" style="width: 140px">
            <ElOption label="全部" value="all" />
            <ElOption label="单选题" value="single" />
            <ElOption label="多选题" value="multi" />
            <ElOption label="判断题" value="judge" />
            <ElOption label="填空题" value="blank" />
            <ElOption label="问答题" value="open" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="状态">
          <ElSelect v-model="filters.status" style="width: 140px">
            <ElOption label="全部" value="all" />
            <ElOption label="未作答" value="unanswered" />
            <ElOption label="已答对" value="correct" />
            <ElOption label="已答错" value="wrong" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="排序">
          <ElSelect v-model="filters.sort" style="width: 170px">
            <ElOption label="最新题目优先" value="id_desc" />
            <ElOption label="最早题目优先" value="id_asc" />
            <ElOption label="错题优先" value="wrong_first" />
            <ElOption label="未作答优先" value="unanswered_first" />
          </ElSelect>
        </ElFormItem>
      </ElForm>
    </ElCard>

    <ElRow :gutter="16" class="mt-4">
      <ElCol :xs="24" :sm="12" :md="8" :lg="4" v-for="item in summaryCards" :key="item.label">
        <ElCard shadow="hover" class="summary-card">
          <div class="sum-label">{{ item.label }}</div>
          <div class="sum-value">{{ item.value }}</div>
        </ElCard>
      </ElCol>
    </ElRow>

    <ElCard class="mt-4" shadow="never">
      <template #header>
        <div class="table-head">
          <span>{{ currentBankName || '题目列表' }}</span>
          <span class="sub"
            >共 {{ pagination.total }} 题，已选 {{ selectedQuestions.length }} 题</span
          >
        </div>
      </template>

      <ElTable
        :data="questions"
        border
        height="560"
        v-loading="tableLoading"
        @selection-change="onSelectionChange"
      >
        <ElTableColumn type="selection" width="48" />
        <ElTableColumn prop="id" label="ID" width="90" />
        <ElTableColumn label="题目信息" min-width="360">
          <template #default="scope">
            <div class="question-main">
              <div class="title">{{ questionTitleSummary(scope.row) }}</div>
              <div class="meta">
                <ElTag size="small" type="info">{{ typeLabel(scope.row.type) }}</ElTag>
                <ElTag size="small" effect="plain">{{ questionChapter(scope.row) }}</ElTag>
              </div>
            </div>
          </template>
        </ElTableColumn>
        <ElTableColumn label="选项数" width="90" align="center">
          <template #default="scope">{{ normalizeOptions(scope.row).length }}</template>
        </ElTableColumn>
        <ElTableColumn label="作答状态" width="120" align="center">
          <template #default="scope">
            <ElTag v-if="scope.row.correct === true" type="success">已答对</ElTag>
            <ElTag v-else-if="scope.row.correct === false" type="danger">已答错</ElTag>
            <ElTag v-else type="info">未作答</ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn label="操作" width="320" fixed="right">
          <template #default="scope">
            <ElSpace wrap>
              <ElButton size="small" @click="openDetail(scope.row)">详情</ElButton>
              <ElButton size="small" type="primary" @click="openEditQuestion(scope.row)"
                >编辑</ElButton
              >
              <ElButton size="small" type="primary" plain @click="cloneQuestion(scope.row)"
                >复制新增</ElButton
              >
              <ElPopconfirm title="确认删除该题目吗？" @confirm="removeQuestion(scope.row)">
                <template #reference>
                  <ElButton size="small" type="danger" plain>删除</ElButton>
                </template>
              </ElPopconfirm>
            </ElSpace>
          </template>
        </ElTableColumn>
      </ElTable>

      <div class="pagination-row">
        <ElPagination
          v-model:current-page="pagination.current"
          v-model:page-size="pagination.size"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="pagination.total"
          @size-change="handlePageSizeChange"
          @current-change="loadQuestionPage"
        />
      </div>
    </ElCard>

    <ElDrawer v-model="detailVisible" size="620px" :title="`题目详情 #${detailQuestion?.id || ''}`">
      <template v-if="detailQuestion">
        <ElDescriptions :column="1" border>
          <ElDescriptionsItem label="题型">{{ typeLabel(detailQuestion.type) }}</ElDescriptionsItem>
          <ElDescriptionsItem label="章节">{{
            questionChapter(detailQuestion)
          }}</ElDescriptionsItem>
          <ElDescriptionsItem label="作答状态">
            <ElTag v-if="detailQuestion.correct === true" type="success">已答对</ElTag>
            <ElTag v-else-if="detailQuestion.correct === false" type="danger">已答错</ElTag>
            <ElTag v-else type="info">未作答</ElTag>
          </ElDescriptionsItem>
          <ElDescriptionsItem label="题干">
            <div
              class="markdown-body question-markdown"
              v-highlight
              v-html="renderQuestionMarkdown(detailQuestion.title)"
            />
          </ElDescriptionsItem>
          <ElDescriptionsItem label="答案">
            <div
              v-if="normalizeType(detailQuestion.type) === 'open'"
              class="markdown-body question-markdown"
              v-highlight
              v-html="renderQuestionMarkdown(detailQuestion.answer || '-')"
            />
            <span v-else>{{ detailQuestion.answer || '-' }}</span>
          </ElDescriptionsItem>
        </ElDescriptions>

        <div class="section-block" v-if="normalizeOptions(detailQuestion).length > 0">
          <h4>选项列表</h4>
          <ElTimeline>
            <ElTimelineItem
              v-for="(item, index) in normalizeOptions(detailQuestion)"
              :key="`${detailQuestion.id}-${index}`"
              :timestamp="optionLabel(index)"
            >
              {{ item }}
            </ElTimelineItem>
          </ElTimeline>
        </div>

        <div class="section-block" v-if="detailQuestion.analysis">
          <h4>题目解析</h4>
          <ElAlert type="info" :closable="false">
            <div
              class="markdown-body question-markdown"
              v-highlight
              v-html="renderQuestionMarkdown(detailQuestion.analysis)"
            />
          </ElAlert>
        </div>

        <div
          class="section-block"
          v-if="
            normalizeType(detailQuestion.type) === 'open' && detailQuestion.subQuestions?.length
          "
        >
          <h4>小问</h4>
          <div
            v-for="(item, index) in detailQuestion.subQuestions"
            :key="item.id || index"
            class="sub-question-preview"
          >
            <div class="sub-question-title">小问 {{ index + 1 }}</div>
            <div
              class="markdown-body question-markdown"
              v-highlight
              v-html="renderQuestionMarkdown(item.title)"
            />
            <div v-if="item.answer" class="sub-question-meta">
              <strong>参考答案：</strong>
              <div
                class="markdown-body question-markdown"
                v-highlight
                v-html="renderQuestionMarkdown(item.answer)"
              />
            </div>
            <div v-if="item.analysis" class="sub-question-meta">
              <strong>解析：</strong>
              <div
                class="markdown-body question-markdown"
                v-highlight
                v-html="renderQuestionMarkdown(item.analysis)"
              />
            </div>
          </div>
        </div>
      </template>
    </ElDrawer>

    <ElDialog v-model="createVisible" :title="questionDialogTitle" width="760px" destroy-on-close>
      <ElForm ref="formRef" :model="createForm" :rules="rules" label-width="90px">
        <ElFormItem label="题型" prop="type">
          <ElSelect v-model="createForm.type" style="width: 200px" @change="handleTypeChange">
            <ElOption label="单选题" value="single" />
            <ElOption label="多选题" value="multi" />
            <ElOption label="判断题" value="judge" />
            <ElOption label="填空题" value="blank" />
            <ElOption label="问答题" value="open" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem
          :label="normalizeType(createForm.type) === 'open' ? '图文题干' : '题干'"
          prop="title"
        >
          <BigoMarkdownEditor
            v-if="normalizeType(createForm.type) === 'open'"
            v-model="createForm.title"
            placeholder="请输入 Markdown 题干，可粘贴、拖拽或选择图片"
            :min-height="320"
            :upload-image="uploadQuestionImage"
          />
          <ElInput
            v-else
            v-model.trim="createForm.title"
            type="textarea"
            :rows="5"
            maxlength="4000"
            show-word-limit
          />
        </ElFormItem>
        <ElFormItem v-if="normalizeType(createForm.type) === 'open'" label="小问">
          <div class="sub-question-editor">
            <div
              v-for="(item, index) in createForm.subQuestions"
              :key="item.id"
              class="sub-question-item"
            >
              <div class="sub-question-head">
                <span>小问 {{ index + 1 }}</span>
                <ElButton type="danger" link @click="removeSubQuestion(index)">删除</ElButton>
              </div>
              <BigoMarkdownEditor
                v-model="item.title"
                placeholder="请输入小问题干，可粘贴、拖拽或选择图片"
                :min-height="220"
                :upload-image="uploadQuestionImage"
              />
              <BigoMarkdownEditor
                v-model="item.answer"
                class="mt-2"
                placeholder="该小问参考答案，可使用 Markdown 和图片"
                :min-height="160"
                :upload-image="uploadQuestionImage"
              />
              <BigoMarkdownEditor
                v-model="item.analysis"
                class="mt-2"
                placeholder="该小问解析，可使用 Markdown，可空"
                :min-height="160"
                :upload-image="uploadQuestionImage"
              />
            </div>

            <ElButton plain @click="addSubQuestion">添加小问</ElButton>
          </div>
        </ElFormItem>
        <ElFormItem label="选项" v-if="!isTextAnswerType(createForm.type)">
          <div class="option-editor">
            <div class="option-row" v-for="(item, index) in optionInputs" :key="index">
              <span class="index">{{ optionLabel(index) }}</span>
              <ElInput
                v-model.trim="optionInputs[index]"
                :disabled="createForm.type === 'judge'"
                :placeholder="createForm.type === 'judge' ? '' : '请输入选项内容'"
              />
              <ElButton
                v-if="createForm.type !== 'judge'"
                type="danger"
                plain
                @click="removeOption(index)"
                :disabled="optionInputs.length <= 2"
              >
                删除
              </ElButton>
            </div>

            <ElButton v-if="createForm.type !== 'judge'" plain @click="addOption"
              >新增选项</ElButton
            >
            <p class="tips" v-else>判断题固定为 A: 正确，B: 错误。</p>
          </div>
        </ElFormItem>

        <ElFormItem
          :label="normalizeType(createForm.type) === 'open' ? '参考答案' : '答案'"
          prop="answer"
        >
          <BigoMarkdownEditor
            v-if="normalizeType(createForm.type) === 'open'"
            v-model="createForm.answer"
            placeholder="请输入 Markdown 参考答案，可粘贴、拖拽或选择图片"
            :min-height="260"
            :upload-image="uploadQuestionImage"
          />
          <ElInput v-else v-model.trim="createForm.answer" :placeholder="answerPlaceholder" />
        </ElFormItem>

        <ElFormItem label="解析">
          <BigoMarkdownEditor
            v-if="normalizeType(createForm.type) === 'open'"
            v-model="createForm.analysis"
            placeholder="请输入 Markdown 解析，可粘贴、拖拽或选择图片"
            :min-height="220"
            :upload-image="uploadQuestionImage"
          />
          <ElInput
            v-else
            v-model.trim="createForm.analysis"
            type="textarea"
            :rows="3"
            maxlength="1000"
            show-word-limit
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="createVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="submitting" @click="submitQuestion">{{
          questionSubmitText
        }}</ElButton>
      </template>
    </ElDialog>

    <ElDialog v-model="importVisible" title="批量导入题目" width="620px" destroy-on-close>
      <ElAlert
        type="info"
        show-icon
        :closable="false"
        title="支持考试宝格式 docx/pdf/txt：编号题干、A/B/C/D 选项、答案：X；也兼容题目管理导出的 JSON 或 Markdown。"
      />

      <ElUpload
        class="mt-4"
        drag
        :auto-upload="false"
        :limit="1"
        accept=".docx,.pdf,.txt,.json,.md,.markdown"
        :file-list="importFileList"
        @change="handleImportFileChange"
        @remove="handleImportFileRemove"
      >
        <div class="el-upload__text">拖拽文件到此处，或 <em>点击选择文件</em></div>
      </ElUpload>

      <ElAlert
        v-if="importResult"
        class="mt-4"
        type="success"
        :closable="false"
        :title="`识别 ${importResult.detectedCount} 题，成功导入 ${importResult.importedCount} 题，失败 ${importResult.failedCount} 题`"
      />

      <template #footer>
        <ElButton @click="importVisible = false">关闭</ElButton>
        <ElButton
          type="primary"
          :loading="importing"
          :disabled="!importRawFile"
          @click="submitImport"
          >开始导入</ElButton
        >
      </template>
    </ElDialog>

    <ElDialog v-model="exportVisible" title="导出题目/试卷" width="760px" destroy-on-close>
      <ElForm label-width="96px">
        <ElFormItem label="导出范围">
          <ElRadioGroup v-model="exportScope" @change="refreshPaperScoreQuestions">
            <ElRadio value="selected" :disabled="selectedQuestions.length === 0">已选题目</ElRadio>
            <ElRadio value="page">当前页</ElRadio>
            <ElRadio value="all">当前题库全部题目</ElRadio>
          </ElRadioGroup>
        </ElFormItem>
        <ElFormItem label="文件格式">
          <ElRadioGroup v-model="exportFormat">
            <ElRadio value="paper">试卷 PDF</ElRadio>
            <ElRadio value="json">JSON</ElRadio>
            <ElRadio value="markdown">Markdown</ElRadio>
          </ElRadioGroup>
        </ElFormItem>
        <ElFormItem v-if="exportFormat === 'paper'" label="试卷内容">
          <ElCheckbox v-model="includeAnswerSheet">附答案与解析页</ElCheckbox>
          <ElCheckbox v-model="includeInlineAnswers">题目中显示答案</ElCheckbox>
        </ElFormItem>
        <template v-if="exportFormat === 'paper'">
          <ElFormItem label="组卷方式">
            <ElRadioGroup v-model="paperComposeMode">
              <ElRadio value="range">按导出范围</ElRadio>
              <ElRadio value="random">随机组卷</ElRadio>
            </ElRadioGroup>
          </ElFormItem>
          <ElFormItem v-if="paperComposeMode === 'random'" label="题型数量">
            <div class="compose-grid">
              <label v-for="item in paperTypeSettings" :key="item.type" class="compose-item">
                <span>{{ item.label }}</span>
                <ElInputNumber v-model="item.count" :min="0" :max="999" controls-position="right" />
              </label>
            </div>
          </ElFormItem>
          <ElFormItem v-if="paperComposeMode === 'random'" label="章节比例">
            <div class="chapter-compose">
              <ElAlert
                type="info"
                :closable="false"
                title="比例按当前导出范围内题目的章节字段计算；未设置时会按题型数量随机抽取。"
              />
              <div
                v-for="item in paperChapterSettings"
                :key="item.chapter"
                class="chapter-ratio-row"
              >
                <span :title="item.chapter">{{ item.chapter }}</span>
                <ElInputNumber v-model="item.ratio" :min="0" :max="100" controls-position="right" />
                <em>%</em>
              </div>
            </div>
          </ElFormItem>
          <ElFormItem v-if="paperComposeMode === 'random'" label="随机选项">
            <ElCheckbox v-model="shufflePaperQuestions">打乱题目顺序</ElCheckbox>
          </ElFormItem>
          <ElFormItem label="分值设置">
            <div class="score-switch-row">
              <ElSwitch v-model="enablePaperScores" />
              <span>默认不设置；开启后可按题型设置，并用单题分值覆盖。</span>
            </div>
          </ElFormItem>
          <template v-if="enablePaperScores">
            <ElFormItem label="题型分值">
              <div class="compose-grid">
                <label
                  v-for="item in paperTypeSettings"
                  :key="`score-${item.type}`"
                  class="compose-item"
                >
                  <span>{{ item.label }}</span>
                  <ElInputNumber
                    v-model="item.score"
                    :min="0"
                    :max="1000"
                    :step="0.5"
                    :precision="2"
                    controls-position="right"
                    placeholder="未设置"
                  />
                </label>
              </div>
            </ElFormItem>
            <ElFormItem label="单题分值">
              <div class="question-score-panel" v-loading="paperScoreCandidatesLoading">
                <div class="question-score-head">
                  <span>只填写需要覆盖题型分值的题目</span>
                  <ElButton link type="primary" @click="clearIndividualPaperScores"
                    >清空单题设置</ElButton
                  >
                </div>
                <ElScrollbar max-height="240px">
                  <div
                    v-for="(question, index) in paperScoreQuestions"
                    :key="question.id"
                    class="question-score-row"
                  >
                    <span class="question-score-index">{{ index + 1 }}</span>
                    <ElTag size="small" effect="plain">{{ typeLabel(question.type) }}</ElTag>
                    <span class="question-score-title" :title="questionTitleSummary(question)">
                      {{ questionTitleSummary(question) }}
                    </span>
                    <ElInputNumber
                      v-model="paperQuestionScores[question.id]"
                      :min="0"
                      :max="1000"
                      :step="0.5"
                      :precision="2"
                      controls-position="right"
                      placeholder="按题型"
                    />
                  </div>
                  <ElEmpty
                    v-if="!paperScoreCandidatesLoading && paperScoreQuestions.length === 0"
                    description="当前范围没有题目"
                  />
                </ElScrollbar>
              </div>
            </ElFormItem>
          </template>
        </template>
      </ElForm>
      <ElAlert
        type="info"
        :closable="false"
        title="JSON/Markdown 可回导；试卷 PDF 由后端生成，文字可复制。"
      />
      <template #footer>
        <ElButton @click="exportVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="exporting" @click="exportQuestions">导出</ElButton>
      </template>
    </ElDialog>

    <ElDialog v-model="paperGradeVisible" title="AI 图片阅卷" width="1100px" destroy-on-close>
      <ElAlert
        type="info"
        show-icon
        :closable="false"
        title="先选择从本题库导出的试卷，再按页码顺序上传写完的答卷照片。系统会按科目、题库、题型、题干和满分自动匹配阅卷规则。"
      />

      <ElForm class="paper-grade-form" label-width="100px">
        <ElFormItem label="对应试卷">
          <ElSelect
            v-model="selectedPaperId"
            filterable
            :loading="paperListLoading"
            :disabled="paperGrading"
            placeholder="请选择已导出的试卷"
            style="width: 100%"
          >
            <ElOption
              v-for="paper in exportedPapers"
              :key="paper.id"
              :label="paperOptionLabel(paper)"
              :value="paper.id"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="答卷图片">
          <ElUpload
            class="paper-grade-upload"
            drag
            multiple
            accept="image/*"
            :auto-upload="false"
            :limit="8"
            :file-list="paperGradeFileList"
            :disabled="paperGrading"
            @change="handlePaperGradeFileChange"
            @remove="handlePaperGradeFileRemove"
            @exceed="handlePaperGradeFileExceed"
          >
            <div class="el-upload__text">
              按页码顺序选择或拖入答卷图片，最多 8 张，每张不超过 8MB；请包含试卷首页
            </div>
          </ElUpload>
          <AnswerImagePreview :files="paperGradeFileList" />
          <ElAlert
            v-if="paperBarcodeFeedback"
            class="paper-barcode-feedback"
            :type="paperBarcodeFeedback.type"
            show-icon
            :closable="false"
            :title="paperBarcodeFeedback.message"
          />
        </ElFormItem>
        <ElFormItem label="外部 AI 授权">
          <ElCheckbox v-model="paperGradeConsent" :disabled="paperGrading">
            我确认允许将该试卷的题干、题图、参考答案和本次答卷图片发送到当前配置的外部 AI
            服务进行阅卷
          </ElCheckbox>
        </ElFormItem>
      </ElForm>

      <PaperGradeProgress
        :active="paperGrading"
        :image-count="paperGradeFileList.length"
        :error-message="paperGradingError"
      />

      <template v-if="paperGradeResult">
        <ElDivider />
        <div class="paper-grade-overview">
          <div class="paper-grade-score">
            <strong>{{ formatPaperScoreValue(paperGradeResult.earnedScore) }}</strong>
            <span>/ {{ formatPaperScoreValue(paperGradeResult.totalScore) }} 分</span>
          </div>
          <div class="paper-grade-summary">
            <div>
              <ElTag type="success"
                >得分率 {{ formatPaperScoreValue(paperGradeResult.percentage) }}%</ElTag
              >
              <ElTag class="ml-2" effect="plain">试卷编号 {{ paperGradeResult.paperCode }}</ElTag>
              <ElTag class="ml-2" type="info" effect="plain">
                {{ paperGradeResult.hasConfiguredScores ? '按自定义分值' : '按 100 分等权' }}
              </ElTag>
            </div>
            <p>{{ paperGradeResult.summary }}</p>
          </div>
        </div>

        <ElTable :data="paperGradeResult.items" border max-height="420" class="paper-grade-table">
          <ElTableColumn prop="index" label="题号" width="64" align="center" />
          <ElTableColumn label="题目" min-width="190">
            <template #default="scope">
              <div class="grade-question-title">{{ scope.row.title }}</div>
              <ElTag size="small" effect="plain">{{ typeLabel(scope.row.type) }}</ElTag>
            </template>
          </ElTableColumn>
          <ElTableColumn label="识别作答" min-width="150">
            <template #default="scope">{{
              scope.row.recognizedAnswer || '未识别/未作答'
            }}</template>
          </ElTableColumn>
          <ElTableColumn label="参考答案" min-width="150">
            <template #default="scope">{{ scope.row.correctAnswer || '未设置' }}</template>
          </ElTableColumn>
          <ElTableColumn label="得分" width="100" align="center">
            <template #default="scope">
              {{ formatPaperScoreValue(scope.row.awardedScore) }} /
              {{ formatPaperScoreValue(scope.row.maxScore) }}
            </template>
          </ElTableColumn>
          <ElTableColumn label="命中规则" min-width="180">
            <template #default="scope">
              <ElSpace v-if="scope.row.appliedRules?.length" wrap :size="4">
                <ElTag
                  v-for="rule in scope.row.appliedRules"
                  :key="rule.id"
                  size="small"
                  :type="rule.builtIn ? 'info' : 'primary'"
                  effect="plain"
                >
                  {{ rule.name }}
                </ElTag>
              </ElSpace>
              <span v-else class="text-gray-400">严格答案判定</span>
            </template>
          </ElTableColumn>
          <ElTableColumn label="置信度" width="88" align="center">
            <template #default="scope">{{ scope.row.confidence }}%</template>
          </ElTableColumn>
          <ElTableColumn prop="feedback" label="阅卷反馈" min-width="210" />
        </ElTable>
        <ElAlert
          class="mt-3"
          type="warning"
          show-icon
          :closable="false"
          title="AI 阅卷可能受字迹、拍摄角度和图片清晰度影响；低置信度或关键考试结果请人工复核。"
        />
      </template>

      <template #footer>
        <ElButton @click="paperGradeVisible = false">{{
          paperGrading ? '收起弹窗' : '关闭'
        }}</ElButton>
        <ElButton
          type="primary"
          :loading="paperGrading"
          :disabled="!selectedPaperId || paperGradeFileList.length === 0 || !paperGradeConsent"
          @click="submitPaperGrade"
        >
          上传并开始阅卷
        </ElButton>
      </template>
    </ElDialog>

    <PaperGradeHistory
      v-model="paperGradeHistoryVisible"
      source-type="bank"
      :bank-id="currentBankId"
      @deleted="loadExportedPapers"
    />
  </div>
</template>

<script setup lang="ts">
  import {
    fetchBankList,
    fetchCreateQuestion,
    fetchDeleteBank,
    fetchDeleteQuestion,
    fetchExportPaperPdf,
    fetchExportedPapers,
    fetchFillMissingAnswers,
    fetchGradePaperImages,
    fetchImportQuestions,
    fetchPaperByCode,
    fetchQuestionPage,
    fetchUpdateQuestion,
    fetchUploadImage
  } from '@/api/bigo'
  import AnswerImagePreview from '@/components/business/answer-image-preview/index.vue'
  import PaperGradeProgress from '@/components/business/paper-grade-progress/index.vue'
  import BigoMarkdownEditor from '@/components/business/bigo-markdown-editor/index.vue'
  import PaperGradeHistory from '@/components/business/paper-grade-history/index.vue'
  import '@/assets/styles/core/md.scss'
  import { renderQuestionMarkdown } from '@/utils/bigo/markdown'
  import { detectPaperCodeFromImages, findPaperByBarcode } from '@/utils/bigo/paper-barcode'
  import {
    ElMessage,
    ElMessageBox,
    type FormInstance,
    type FormRules,
    type UploadFile,
    type UploadUserFile
  } from 'element-plus'

  defineOptions({ name: 'BigoAdminQuestions' })

  type QuestionTypeFilter = 'all' | 'single' | 'multi' | 'judge' | 'blank' | 'open'
  type QuestionStatusFilter = 'all' | 'unanswered' | 'correct' | 'wrong'
  type QuestionSort = 'id_desc' | 'id_asc' | 'wrong_first' | 'unanswered_first'

  const route = useRoute()
  const router = useRouter()
  const loading = ref(false)
  const tableLoading = ref(false)
  const aiFilling = ref(false)

  const banks = ref<Api.Bigo.BankItem[]>([])
  const currentBankId = ref<number>()
  const currentBankName = ref('')
  const currentChapterName = ref('')
  const questions = ref<Api.Bigo.QuestionItem[]>([])
  const selectedQuestions = ref<Api.Bigo.QuestionItem[]>([])
  const pagination = reactive({
    current: 1,
    size: 10,
    total: 0
  })

  const filters = reactive({
    keyword: '',
    type: 'all' as QuestionTypeFilter,
    status: 'all' as QuestionStatusFilter,
    sort: 'id_desc' as QuestionSort
  })

  const detailVisible = ref(false)
  const detailQuestion = ref<Api.Bigo.QuestionItem>()

  const createVisible = ref(false)
  const editingQuestion = ref<Api.Bigo.QuestionItem | null>(null)
  const formRef = ref<FormInstance>()
  const submitting = ref(false)
  const optionInputs = ref<string[]>(['', ''])
  const createForm = reactive({
    title: '',
    type: 'single',
    answer: '',
    analysis: '',
    subQuestions: [] as Api.Bigo.OpenSubQuestion[]
  })

  const importVisible = ref(false)
  const importing = ref(false)
  const importRawFile = ref<File>()
  const importFileList = ref<UploadUserFile[]>([])
  const importResult = ref<Api.Bigo.ImportResult>()
  const exportVisible = ref(false)
  const exportFormat = ref<'paper' | 'json' | 'markdown'>('paper')
  const exportScope = ref<'selected' | 'page' | 'all'>('selected')
  const includeAnswerSheet = ref(false)
  const includeInlineAnswers = ref(false)
  const exporting = ref(false)
  const paperComposeMode = ref<'range' | 'random'>('range')
  const shufflePaperQuestions = ref(true)
  const enablePaperScores = ref(false)
  const paperScoreQuestions = ref<Api.Bigo.QuestionItem[]>([])
  const paperScoreCandidatesLoading = ref(false)
  const paperQuestionScores = reactive<Record<number, number | undefined>>({})
  const paperTypeSettings = reactive([
    { type: 'single' as QuestionTypeFilter, label: '单选题', count: 0, score: 0 },
    { type: 'multi' as QuestionTypeFilter, label: '多选题', count: 0, score: 0 },
    { type: 'judge' as QuestionTypeFilter, label: '判断题', count: 0, score: 0 },
    { type: 'blank' as QuestionTypeFilter, label: '填空题', count: 0, score: 0 },
    { type: 'open' as QuestionTypeFilter, label: '问答题', count: 0, score: 0 }
  ])
  const paperChapterSettings = ref<Array<{ chapter: string; ratio: number }>>([])
  const paperGradeVisible = ref(false)
  const paperGradeHistoryVisible = ref(false)
  const paperListLoading = ref(false)
  const paperGrading = ref(false)
  const exportedPapers = ref<Api.Bigo.PaperExam[]>([])
  const selectedPaperId = ref<number>()
  const paperGradeFileList = ref<UploadUserFile[]>([])
  const paperGradeConsent = ref(false)
  const paperGradeResult = ref<Api.Bigo.PaperGradeResult>()
  const paperGradingError = ref('')
  const paperBarcodeFeedback = ref<{
    type: 'success' | 'warning' | 'info'
    message: string
  }>()
  let paperBarcodeScanTimer: ReturnType<typeof setTimeout> | undefined
  let paperBarcodeScanRevision = 0

  const rules = reactive<FormRules>({
    title: [{ required: true, message: '请输入题干', trigger: 'blur' }],
    type: [{ required: true, message: '请选择题型', trigger: 'change' }],
    answer: [{ required: true, message: '请输入答案', trigger: 'blur' }]
  })

  const questionDialogTitle = computed(() => (editingQuestion.value ? '编辑题目' : '新增题目'))

  const questionSubmitText = computed(() => (editingQuestion.value ? '保存修改' : '保存'))

  const answerPlaceholder = computed(() => {
    const normalized = normalizeType(createForm.type)
    if (normalized === 'single') {
      return '示例：A'
    }
    if (normalized === 'multi') {
      return '示例：A,B'
    }
    if (normalized === 'judge') {
      return '示例：A（正确）或 B（错误）'
    }
    if (normalized === 'open') {
      return '填写参考答案，AI 判分时会作为评分参考，不要求用户逐字一致'
    }
    return '填空题请输入文本答案'
  })

  const stats = computed(() => {
    const total = questions.value.length
    const singleCount = questions.value.filter(
      (item) => normalizeType(item.type) === 'single'
    ).length
    const multiCount = questions.value.filter((item) => normalizeType(item.type) === 'multi').length
    const judgeCount = questions.value.filter((item) => normalizeType(item.type) === 'judge').length
    const blankCount = questions.value.filter((item) => normalizeType(item.type) === 'blank').length
    const openCount = questions.value.filter((item) => normalizeType(item.type) === 'open').length

    const answered = questions.value.filter(
      (item) => item.correct === true || item.correct === false
    ).length
    const correct = questions.value.filter((item) => item.correct === true).length
    const wrong = questions.value.filter((item) => item.correct === false).length

    const accuracy = answered > 0 ? (correct / answered) * 100 : 0

    return {
      total,
      singleCount,
      multiCount,
      judgeCount,
      blankCount,
      openCount,
      answered,
      wrong,
      accuracy
    }
  })

  const summaryCards = computed(() => {
    return [
      { label: '题目总数', value: stats.value.total },
      { label: '单选题', value: stats.value.singleCount },
      { label: '多选题', value: stats.value.multiCount },
      { label: '判断题', value: stats.value.judgeCount },
      { label: '填空题', value: stats.value.blankCount },
      { label: '问答题', value: stats.value.openCount },
      { label: '已作答', value: stats.value.answered },
      { label: '错题数', value: stats.value.wrong },
      { label: '正确率', value: `${stats.value.accuracy.toFixed(2)}%` }
    ]
  })

  function normalizeType(type: string | undefined): QuestionTypeFilter {
    const value = String(type || '')
      .trim()
      .toLowerCase()
    if (['single', 'single_choice', 'single-choice', 'radio', '单选', '单选题'].includes(value)) {
      return 'single'
    }
    if (
      [
        'multi',
        'multiple',
        'multiple_choice',
        'multiple-choice',
        'checkbox',
        '多选',
        '多选题'
      ].includes(value)
    ) {
      return 'multi'
    }
    if (['judge', 'boolean', 'true_false', 'judgement', '判断', '判断题'].includes(value)) {
      return 'judge'
    }
    if (['blank', 'fill', 'fill_blank', 'fill-in-the-blank', '填空', '填空题'].includes(value)) {
      return 'blank'
    }
    if (
      [
        'open',
        'qa',
        'essay',
        'short_answer',
        'short-answer',
        '问答',
        '问答题',
        '开放题',
        '简答',
        '简答题'
      ].includes(value)
    ) {
      return 'open'
    }
    return 'single'
  }

  function typeLabel(type: string | undefined): string {
    const normalized = normalizeType(type)
    if (normalized === 'multi') {
      return '多选题'
    }
    if (normalized === 'judge') {
      return '判断题'
    }
    if (normalized === 'blank') {
      return '填空题'
    }
    if (normalized === 'open') {
      return '问答题'
    }
    return '单选题'
  }

  function isTextAnswerType(type: string | undefined): boolean {
    const normalized = normalizeType(type)
    return normalized === 'blank' || normalized === 'open'
  }

  function optionLabel(index: number): string {
    return String.fromCharCode(65 + index)
  }

  function questionChapter(question: Api.Bigo.QuestionItem | undefined): string {
    return String(question?.chapter || '').trim() || currentChapterName.value || '未设置章节'
  }

  function normalizeOptions(question: Api.Bigo.QuestionItem): string[] {
    return (question.options || [])
      .map((item) => String(item || '').trim())
      .filter(Boolean)
      .map((item) => item.replace(/^[A-Ha-h][.、\s]+/, '').trim())
  }

  function questionTitleSummary(question: Api.Bigo.QuestionItem): string {
    const rawTitle = String(question.title || '')
    const normalized = rawTitle
      .replace(/!\[[^\]]*]\([^)]+\)/g, '[图片]')
      .replace(/```[\s\S]*?```/g, '[代码]')
      .replace(/[#>*_`~[\]()]/g, '')
      .replace(/\s+/g, ' ')
      .trim()

    const summary =
      normalized || (normalizeType(question.type) === 'open' ? '图文题干' : '未填写题干')
    return summary.length > 120 ? `${summary.slice(0, 120)}...` : summary
  }

  function addOption(): void {
    if (optionInputs.value.length >= 8) {
      ElMessage.warning('最多支持 8 个选项')
      return
    }
    optionInputs.value.push('')
  }

  function removeOption(index: number): void {
    if (optionInputs.value.length <= 2) {
      return
    }
    optionInputs.value.splice(index, 1)
  }

  function resetCreateForm(): void {
    editingQuestion.value = null
    createForm.title = ''
    createForm.type = 'single'
    createForm.answer = ''
    createForm.analysis = ''
    createForm.subQuestions = []
    optionInputs.value = ['', '']
  }

  function handleTypeChange(value: string): void {
    const normalized = normalizeType(value)

    if (normalized === 'blank' || normalized === 'open') {
      optionInputs.value = []
      if (normalized !== 'open') {
        createForm.subQuestions = []
      }
      return
    }

    createForm.subQuestions = []

    if (normalized === 'judge') {
      optionInputs.value = ['正确', '错误']
      if (!createForm.answer) {
        createForm.answer = 'A'
      }
      return
    }

    if (optionInputs.value.length === 0) {
      optionInputs.value = ['', '']
    }
  }

  function buildPayloadOptions(): string[] | undefined {
    if (isTextAnswerType(createForm.type)) {
      return undefined
    }

    return optionInputs.value
      .map((item) => String(item || '').trim())
      .filter(Boolean)
      .map((item) => item.replace(/^[A-Ha-h][.、\s]+/, '').trim())
  }

  function addSubQuestion(): void {
    createForm.subQuestions.push({
      id: `sub-${Date.now()}-${createForm.subQuestions.length + 1}`,
      title: '',
      answer: '',
      analysis: ''
    })
  }

  function removeSubQuestion(index: number): void {
    createForm.subQuestions.splice(index, 1)
  }

  function cleanSubQuestions(items: Api.Bigo.OpenSubQuestion[]): Api.Bigo.OpenSubQuestion[] {
    return items
      .map((item, index) => ({
        id: item.id || `sub-${index + 1}`,
        title: String(item.title || '').trim(),
        answer: String(item.answer || '').trim(),
        analysis: String(item.analysis || '').trim()
      }))
      .filter((item) => item.title || item.answer || item.analysis)
  }

  function cloneSubQuestions(
    items: Api.Bigo.OpenSubQuestion[] | undefined
  ): Api.Bigo.OpenSubQuestion[] {
    return (items || []).map((item, index) => ({
      id: item.id || `sub-${index + 1}`,
      title: item.title || '',
      answer: item.answer || '',
      analysis: item.analysis || ''
    }))
  }

  const uploadQuestionImage = async (file: File): Promise<string> => {
    const result = await fetchUploadImage(file)
    return result.url
  }

  const loadBanks = async (): Promise<void> => {
    banks.value = await fetchBankList('all')
    if (!currentBankId.value && banks.value.length > 0) {
      currentBankId.value = banks.value[0].id
    }
  }

  const loadBankDetail = async (): Promise<void> => {
    if (!currentBankId.value) {
      currentBankName.value = ''
      currentChapterName.value = ''
      questions.value = []
      return
    }

    const selectedBank = banks.value.find((item) => item.id === currentBankId.value)
    currentBankName.value = selectedBank?.name || ''
    currentChapterName.value = selectedBank?.categoryName || ''
    await loadQuestionPage()
  }

  const loadQuestionPage = async (): Promise<void> => {
    if (!currentBankId.value) {
      questions.value = []
      pagination.total = 0
      selectedQuestions.value = []
      return
    }

    tableLoading.value = true
    try {
      const result = await fetchQuestionPage(currentBankId.value, {
        current: pagination.current,
        size: pagination.size,
        keyword: filters.keyword || undefined,
        type: filters.type === 'all' ? undefined : filters.type,
        status: filters.status === 'all' ? undefined : filters.status,
        sort: filters.sort
      })
      questions.value = result.records || []
      pagination.current = result.current || pagination.current
      pagination.size = result.size || pagination.size
      pagination.total = result.total || 0
      selectedQuestions.value = []
    } finally {
      tableLoading.value = false
    }
  }

  const handlePageSizeChange = async (): Promise<void> => {
    pagination.current = 1
    await loadQuestionPage()
  }

  const refresh = async (): Promise<void> => {
    loading.value = true
    try {
      await loadBanks()
      await loadBankDetail()
    } finally {
      loading.value = false
    }
  }

  const openDetail = (question: Api.Bigo.QuestionItem): void => {
    detailQuestion.value = question
    detailVisible.value = true
  }

  const openCreateQuestion = (): void => {
    resetCreateForm()
    createVisible.value = true
  }

  const cloneQuestion = (question: Api.Bigo.QuestionItem): void => {
    editingQuestion.value = null
    createForm.title = question.title
    createForm.type = normalizeType(question.type)
    createForm.answer = question.answer || ''
    createForm.analysis = question.analysis || ''
    createForm.subQuestions =
      normalizeType(question.type) === 'open' ? cloneSubQuestions(question.subQuestions) : []

    if (isTextAnswerType(createForm.type)) {
      optionInputs.value = []
    } else {
      const options = normalizeOptions(question)
      optionInputs.value = options.length > 0 ? options : ['', '']
      if (createForm.type === 'judge') {
        optionInputs.value = ['正确', '错误']
      }
    }

    createVisible.value = true
  }

  const openEditQuestion = (question: Api.Bigo.QuestionItem): void => {
    editingQuestion.value = question
    createForm.title = question.title
    createForm.type = normalizeType(question.type)
    createForm.answer = question.answer || ''
    createForm.analysis = question.analysis || ''
    createForm.subQuestions =
      normalizeType(question.type) === 'open' ? cloneSubQuestions(question.subQuestions) : []

    if (isTextAnswerType(createForm.type)) {
      optionInputs.value = []
    } else if (createForm.type === 'judge') {
      optionInputs.value = ['正确', '错误']
    } else {
      const options = normalizeOptions(question)
      optionInputs.value = options.length > 0 ? options : ['', '']
    }

    createVisible.value = true
  }

  const submitQuestion = async (): Promise<void> => {
    if (!formRef.value || !currentBankId.value) {
      return
    }

    await formRef.value.validate()

    const payloadOptions = buildPayloadOptions()
    if (!isTextAnswerType(createForm.type) && (!payloadOptions || payloadOptions.length < 2)) {
      ElMessage.error('选择题或判断题至少需要 2 个选项')
      return
    }
    const subQuestions =
      normalizeType(createForm.type) === 'open' ? cleanSubQuestions(createForm.subQuestions) : []
    const invalidSubQuestion = subQuestions.findIndex((item) => !item.title)
    if (invalidSubQuestion >= 0) {
      ElMessage.error(`第 ${invalidSubQuestion + 1} 个小问缺少题干`)
      return
    }

    submitting.value = true
    try {
      const payload = {
        title: createForm.title,
        type: createForm.type,
        answer: createForm.answer,
        analysis: createForm.analysis || undefined,
        options: payloadOptions,
        subQuestions
      }

      if (editingQuestion.value) {
        await fetchUpdateQuestion(currentBankId.value, editingQuestion.value.id, payload)
      } else {
        await fetchCreateQuestion(currentBankId.value, payload)
      }
      createVisible.value = false
      editingQuestion.value = null
      await loadQuestionPage()
    } finally {
      submitting.value = false
    }
  }

  const removeQuestion = async (question: Api.Bigo.QuestionItem): Promise<void> => {
    if (!currentBankId.value) {
      return
    }
    await fetchDeleteQuestion(currentBankId.value, question.id)
    if (detailQuestion.value?.id === question.id) {
      detailVisible.value = false
      detailQuestion.value = undefined
    }
    await loadQuestionPage()
  }

  const removeCurrentBank = async (): Promise<void> => {
    const bankId = currentBankId.value
    if (!bankId) {
      return
    }

    await fetchDeleteBank(bankId)
    currentBankId.value = undefined
    currentBankName.value = ''
    currentChapterName.value = ''
    pagination.current = 1
    await loadBanks()
    await loadBankDetail()
  }

  const fillMissingAnswers = async (): Promise<void> => {
    const bankId = currentBankId.value
    if (!bankId) {
      ElMessage.warning('请先选择题库')
      return
    }

    try {
      await ElMessageBox.confirm(
        '本次会将最多 50 道缺少答案的题干和题图发送给当前配置的外部 AI 服务。已有答案绝不会被覆盖，是否继续？',
        '确认使用外部 AI',
        {
          confirmButtonText: '确认并开始',
          cancelButtonText: '取消',
          type: 'warning'
        }
      )
    } catch {
      return
    }

    aiFilling.value = true
    try {
      const result = await fetchFillMissingAnswers(bankId, {
        confirmExternalAI: true,
        limit: 50
      })
      if (result.processedCount === 0) {
        ElMessage.success('当前题库没有缺少答案的题目')
      } else {
        const summary = `已补全 ${result.filledCount} 道，失败 ${result.failedCount} 道，剩余 ${result.remainingCount} 道`
        if (result.failedCount > 0) {
          const firstReason = result.failureReasons?.[0]
          ElMessage.warning(firstReason ? `${summary}；${firstReason}` : summary)
        } else {
          ElMessage.success(summary)
        }
      }
      await loadQuestionPage()
    } finally {
      aiFilling.value = false
    }
  }

  const onSelectionChange = (items: Api.Bigo.QuestionItem[]): void => {
    selectedQuestions.value = items
  }

  const openExportDialog = async (): Promise<void> => {
    if (!currentBankId.value) {
      ElMessage.warning('请先选择题库')
      return
    }
    exportScope.value = selectedQuestions.value.length > 0 ? 'selected' : 'page'
    enablePaperScores.value = false
    const source = exportScope.value === 'selected' ? selectedQuestions.value : questions.value
    syncPaperComposeDefaults(source)
    exportVisible.value = true
    await refreshPaperScoreQuestions()
  }

  const refreshPaperScoreQuestions = async (): Promise<void> => {
    if (!exportVisible.value) {
      return
    }
    paperScoreCandidatesLoading.value = true
    try {
      const source = await resolveExportQuestions()
      paperScoreQuestions.value = source
      syncPaperComposeDefaults(source)
    } finally {
      paperScoreCandidatesLoading.value = false
    }
  }

  const clearIndividualPaperScores = (): void => {
    Object.keys(paperQuestionScores).forEach((key) => {
      delete paperQuestionScores[Number(key)]
    })
  }

  const openPaperGradeDialog = async (): Promise<void> => {
    if (!currentBankId.value) {
      ElMessage.warning('请先选择题库')
      return
    }
    paperGradeVisible.value = true
    paperGradeConsent.value = false
    paperGradeFileList.value = []
    paperGradeResult.value = undefined
    paperGradingError.value = ''
    if (paperBarcodeScanTimer) clearTimeout(paperBarcodeScanTimer)
    paperBarcodeScanRevision++
    paperBarcodeFeedback.value = undefined
    await loadExportedPapers()
  }

  const loadExportedPapers = async (): Promise<void> => {
    if (!currentBankId.value) {
      return
    }
    paperListLoading.value = true
    try {
      exportedPapers.value = await fetchExportedPapers(currentBankId.value)
      if (!exportedPapers.value.some((paper) => paper.id === selectedPaperId.value)) {
        selectedPaperId.value = exportedPapers.value[0]?.id
      }
      if (exportedPapers.value.length === 0) {
        ElMessage.info('当前题库还没有可阅卷的导出试卷，请先导出一次试卷 PDF')
      }
    } finally {
      paperListLoading.value = false
    }
  }

  const paperOptionLabel = (paper: Api.Bigo.PaperExam): string => {
    const score = paper.hasConfiguredScores
      ? `${formatPaperScoreValue(paper.totalScore)} 分`
      : '100 分等权'
    const latest = paper.latestGrade
      ? ` · 最近 ${formatPaperScoreValue(paper.latestGrade.percentage)}%`
      : ''
    return `${paper.paperCode} · ${paper.questionCount} 题 · ${score} · ${paper.createdAt}${latest}`
  }

  const handlePaperGradeFileChange = (_file: UploadFile, fileList: UploadUserFile[]): void => {
    paperGradeFileList.value = fileList
    paperGradeResult.value = undefined
    schedulePaperBarcodeScan(fileList)
  }

  const handlePaperGradeFileRemove = (_file: UploadFile, fileList: UploadUserFile[]): void => {
    paperGradeFileList.value = fileList
    schedulePaperBarcodeScan(fileList)
  }

  const handlePaperGradeFileExceed = (): void => {
    ElMessage.warning('一次最多上传 8 张答卷图片')
  }

  const schedulePaperBarcodeScan = (files: UploadUserFile[]): void => {
    if (paperBarcodeScanTimer) clearTimeout(paperBarcodeScanTimer)
    const images = files.flatMap((file) => (file.raw ? [file.raw] : []))
    const revision = ++paperBarcodeScanRevision
    if (!images.length) {
      paperBarcodeFeedback.value = undefined
      return
    }
    paperBarcodeFeedback.value = { type: 'info', message: '正在识别试卷条形码…' }
    paperBarcodeScanTimer = setTimeout(async () => {
      const paperCode = await detectPaperCodeFromImages(images)
      if (revision !== paperBarcodeScanRevision) return
      if (!paperCode) {
        paperBarcodeFeedback.value = {
          type: 'info',
          message: '未识别到试卷条形码，请检查首页是否完整清晰，或手动选择对应试卷。'
        }
        return
      }
      let paper = findPaperByBarcode(exportedPapers.value, paperCode)
      if (!paper) {
        try {
          const located = await fetchPaperByCode(paperCode)
          if (located.sourceType === 'bank' && located.bankId === currentBankId.value) {
            paper = located.paper
            exportedPapers.value = [paper, ...exportedPapers.value]
          }
        } catch {
          // The status below provides a focused barcode lookup message.
        }
      }
      if (revision !== paperBarcodeScanRevision) return
      if (!paper) {
        paperBarcodeFeedback.value = {
          type: 'warning',
          message: `已识别试卷编号 ${paperCode}，但它不属于当前题库，请手动确认。`
        }
        return
      }
      selectedPaperId.value = paper.id
      paperBarcodeFeedback.value = {
        type: 'success',
        message: `已通过条形码自动定位试卷：${paper.paperCode}`
      }
    }, 160)
  }

  const submitPaperGrade = async (): Promise<void> => {
    const bankId = currentBankId.value
    const paperId = selectedPaperId.value
    if (!bankId || !paperId) {
      ElMessage.warning('请选择对应试卷')
      return
    }
    const images = paperGradeFileList.value.reduce<File[]>((result, file) => {
      if (file.raw) {
        result.push(file.raw)
      }
      return result
    }, [])
    if (images.length === 0) {
      ElMessage.warning('请上传答卷图片')
      return
    }
    if (!paperGradeConsent.value) {
      ElMessage.warning('请先确认外部 AI 阅卷授权')
      return
    }

    paperGradingError.value = ''
    paperGradeResult.value = undefined
    paperGrading.value = true
    try {
      paperGradeResult.value = await fetchGradePaperImages(bankId, paperId, images)
      ElMessage.success('AI 阅卷完成，请核对低置信度题目')
      await loadExportedPapers()
    } catch (error) {
      const message = error instanceof Error ? error.message : 'AI 阅卷失败，请稍后重试'
      paperGradingError.value = `${message}。请先检查“阅卷记录”是否已有结果；没有新增记录时再重试。`
    } finally {
      paperGrading.value = false
    }
  }

  const formatPaperScoreValue = (value: number): string => {
    const normalized = Number(value || 0)
    return Number.isInteger(normalized)
      ? String(normalized)
      : normalized.toFixed(2).replace(/0+$/, '').replace(/\.$/, '')
  }

  const exportQuestions = async (): Promise<void> => {
    const rawSource = await resolveExportQuestions()
    const source = exportFormat.value === 'paper' ? composePaperQuestions(rawSource) : rawSource
    if (source.length === 0) {
      ElMessage.warning('没有可导出的题目')
      return
    }

    if (exportFormat.value === 'paper') {
      await downloadPaperPdf(source)
      exportVisible.value = false
      return
    }

    const payload = {
      format: 'bigo-question-export-v1',
      exportedAt: new Date().toISOString(),
      questions: source.map(toExportQuestion)
    }

    const filename = `${currentBankName.value || 'questions'}-${Date.now()}`
    if (exportFormat.value === 'markdown') {
      downloadTextFile(`${filename}.md`, buildMarkdownExport(payload))
    } else {
      downloadTextFile(`${filename}.json`, JSON.stringify(payload, null, 2))
    }
    exportVisible.value = false
  }

  const resolveExportQuestions = async (): Promise<Api.Bigo.QuestionItem[]> => {
    if (exportScope.value === 'selected') {
      return selectedQuestions.value
    }
    if (exportScope.value === 'page') {
      return questions.value
    }
    if (!currentBankId.value) {
      return []
    }

    exporting.value = true
    try {
      const pageSize = 100
      const firstPage = await fetchQuestionPage(currentBankId.value, {
        current: 1,
        size: pageSize,
        keyword: filters.keyword || undefined,
        type: filters.type === 'all' ? undefined : filters.type,
        status: filters.status === 'all' ? undefined : filters.status,
        sort: filters.sort
      })
      const records = [...(firstPage.records || [])]
      const total = firstPage.total || records.length
      const pageCount = Math.ceil(total / pageSize)

      for (let page = 2; page <= pageCount; page++) {
        const result = await fetchQuestionPage(currentBankId.value, {
          current: page,
          size: pageSize,
          keyword: filters.keyword || undefined,
          type: filters.type === 'all' ? undefined : filters.type,
          status: filters.status === 'all' ? undefined : filters.status,
          sort: filters.sort
        })
        records.push(...(result.records || []))
      }
      return records
    } finally {
      exporting.value = false
    }
  }

  const syncPaperComposeDefaults = (source: Api.Bigo.QuestionItem[]): void => {
    const counts = countQuestionsByType(source)
    paperTypeSettings.forEach((item) => {
      item.count = counts[item.type] || 0
    })

    const chapters = uniquePaperChapters(source)
    const defaultRatio = chapters.length > 0 ? Math.floor(100 / chapters.length) : 0
    let remaining = 100
    paperChapterSettings.value = chapters.map((chapter, index) => {
      const ratio = index === chapters.length - 1 ? remaining : defaultRatio
      remaining -= ratio
      return { chapter, ratio }
    })
  }

  const composePaperQuestions = (source: Api.Bigo.QuestionItem[]): Api.Bigo.QuestionItem[] => {
    if (paperComposeMode.value !== 'random') {
      return shufflePaperQuestions.value ? shuffleQuestions(source) : source
    }

    const requestedTotal = paperTypeSettings.reduce(
      (total, item) => total + Number(item.count || 0),
      0
    )
    if (requestedTotal <= 0) {
      ElMessage.warning('请至少设置一道组卷题目')
      return []
    }

    const chapterTargets = buildChapterTargets(requestedTotal)
    const selected: Api.Bigo.QuestionItem[] = []
    const selectedIds = new Set<number>()

    for (const setting of paperTypeSettings) {
      const count = Number(setting.count || 0)
      if (count <= 0) {
        continue
      }

      const typePool = source.filter((question) => normalizeType(question.type) === setting.type)
      const picked = pickQuestionsByChapterTargets(typePool, count, chapterTargets, selectedIds)
      selected.push(...picked)
      picked.forEach((question) => selectedIds.add(question.id))
    }

    if (selected.length < requestedTotal) {
      ElMessage.warning(`题库数量不足，实际组卷 ${selected.length} 题`)
    }

    return shufflePaperQuestions.value ? shuffleQuestions(selected) : selected
  }

  const countQuestionsByType = (source: Api.Bigo.QuestionItem[]): Record<string, number> => {
    return source.reduce(
      (result, question) => {
        const type = normalizeType(question.type)
        result[type] = (result[type] || 0) + 1
        return result
      },
      {} as Record<string, number>
    )
  }

  const uniquePaperChapters = (source: Api.Bigo.QuestionItem[]): string[] => {
    const chapters = new Set<string>()
    source.forEach((question) => {
      chapters.add(normalizePaperChapter(question))
    })
    return [...chapters]
  }

  const buildChapterTargets = (total: number): Record<string, number> => {
    const validSettings = paperChapterSettings.value.filter((item) => item.ratio > 0)
    if (validSettings.length === 0) {
      return {}
    }

    const ratioSum = validSettings.reduce((sum, item) => sum + Number(item.ratio || 0), 0)
    if (ratioSum <= 0) {
      return {}
    }

    const targets: Record<string, number> = {}
    let assigned = 0
    validSettings.forEach((item, index) => {
      const count =
        index === validSettings.length - 1
          ? total - assigned
          : Math.floor((total * Number(item.ratio || 0)) / ratioSum)
      targets[item.chapter] = Math.max(0, count)
      assigned += targets[item.chapter]
    })
    return targets
  }

  const pickQuestionsByChapterTargets = (
    pool: Api.Bigo.QuestionItem[],
    count: number,
    chapterTargets: Record<string, number>,
    selectedIds: Set<number>
  ): Api.Bigo.QuestionItem[] => {
    const picked: Api.Bigo.QuestionItem[] = []
    const shuffledPool = shuffleQuestions(pool).filter((question) => !selectedIds.has(question.id))
    const chapters = Object.keys(chapterTargets)

    if (chapters.length > 0) {
      chapters.forEach((chapter) => {
        if (picked.length >= count) {
          return
        }
        const chapterCount = Math.min(chapterTargets[chapter] || 0, count - picked.length)
        const chapterPool = shuffledPool.filter(
          (question) =>
            normalizePaperChapter(question) === chapter &&
            !picked.some((item) => item.id === question.id)
        )
        picked.push(...chapterPool.slice(0, chapterCount))
      })
    }

    if (picked.length < count) {
      const fallback = shuffledPool.filter(
        (question) => !picked.some((item) => item.id === question.id)
      )
      picked.push(...fallback.slice(0, count - picked.length))
    }

    return picked
  }

  const shuffleQuestions = <T,>(source: T[]): T[] => {
    const result = [...source]
    for (let index = result.length - 1; index > 0; index--) {
      const swapIndex = Math.floor(Math.random() * (index + 1))
      ;[result[index], result[swapIndex]] = [result[swapIndex], result[index]]
    }
    return result
  }

  const normalizePaperChapter = (question: Api.Bigo.QuestionItem): string => {
    return (
      String(question.chapter || currentChapterName.value || '未设置章节').trim() || '未设置章节'
    )
  }

  const toExportQuestion = (question: Api.Bigo.QuestionItem) => ({
    title: question.title || '',
    type: normalizeType(question.type),
    chapter: question.chapter || '',
    options: normalizeOptions(question),
    answer: question.answer || '',
    analysis: question.analysis || '',
    subQuestions: cloneSubQuestions(question.subQuestions)
  })

  const buildMarkdownExport = (payload: {
    format: string
    exportedAt: string
    questions: any[]
  }) => {
    const readable = payload.questions
      .map((question, index) => {
        const lines = [
          `## ${index + 1}. ${questionTitleForExport(question.title)}`,
          '',
          `题型：${typeLabel(question.type)}`
        ]
        if (question.title) {
          lines.push('', '题干：', '', question.title)
        }
        if (question.options?.length) {
          lines.push('', '选项：')
          question.options.forEach((option: string, optionIndex: number) => {
            lines.push(`- ${optionLabel(optionIndex)}. ${option}`)
          })
        }
        lines.push('', `参考答案：${question.answer || '-'}`)
        if (question.analysis) {
          lines.push('', `解析：${question.analysis}`)
        }
        if (question.subQuestions?.length) {
          lines.push('', '小问：')
          question.subQuestions.forEach((item: Api.Bigo.OpenSubQuestion, subIndex: number) => {
            lines.push('', `### 小问 ${subIndex + 1}`, '', item.title || '')
            if (item.answer) {
              lines.push('', `参考答案：${item.answer}`)
            }
            if (item.analysis) {
              lines.push('', `解析：${item.analysis}`)
            }
          })
        }
        return lines.join('\n')
      })
      .join('\n\n---\n\n')

    return [
      '# BIGO 题目导出',
      '',
      readable,
      '',
      '<!-- 以下数据块用于回导，请勿删除 -->',
      '```bigo-json',
      JSON.stringify(payload, null, 2),
      '```',
      ''
    ].join('\n')
  }

  const downloadPaperPdf = async (source: Api.Bigo.QuestionItem[]): Promise<void> => {
    if (!currentBankId.value) {
      return
    }
    exporting.value = true
    try {
      const typeScores = enablePaperScores.value
        ? Object.fromEntries(
            paperTypeSettings
              .filter((item) => Number(item.score || 0) > 0)
              .map((item) => [item.type, Number(item.score)])
          )
        : undefined
      const questionScores = enablePaperScores.value
        ? source
            .filter((question) => Number(paperQuestionScores[question.id] || 0) > 0)
            .map((question) => ({
              questionId: question.id,
              score: Number(paperQuestionScores[question.id])
            }))
        : undefined
      const result = await fetchExportPaperPdf(currentBankId.value, {
        questionIds: source.map((question) => question.id),
        includeAnswerSheet: includeAnswerSheet.value,
        includeInlineAnswers: includeInlineAnswers.value,
        typeScores,
        questionScores
      })
      downloadBlobFile(
        `${sanitizeFilename(currentBankName.value || '试卷')}-${Date.now()}.pdf`,
        result.blob
      )
      ElMessage.success(result.paperCode ? `试卷已导出，编号：${result.paperCode}` : '试卷已导出')
    } finally {
      exporting.value = false
    }
  }

  const sanitizeFilename = (value: string): string => {
    return String(value || '试卷')
      .replace(/[\\/:*?"<>|]/g, '_')
      .replace(/\s+/g, ' ')
      .trim()
      .slice(0, 80)
  }

  const downloadBlobFile = (filename: string, blob: Blob): void => {
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = filename
    link.click()
    URL.revokeObjectURL(url)
  }

  const questionTitleForExport = (title: string) => {
    const summary = title
      .replace(/!\[[^\]]*]\([^)]+\)/g, '[图片]')
      .replace(/\s+/g, ' ')
      .trim()
    return summary.length > 80 ? `${summary.slice(0, 80)}...` : summary || '题干'
  }

  const downloadTextFile = (filename: string, content: string): void => {
    const blob = new Blob([content], { type: 'text/plain;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = filename
    link.click()
    URL.revokeObjectURL(url)
  }

  const openImportDialog = (): void => {
    if (!currentBankId.value) {
      ElMessage.warning('请先选择题库')
      return
    }

    importVisible.value = true
    importResult.value = undefined
    importRawFile.value = undefined
    importFileList.value = []
  }

  const handleImportFileChange = (file: UploadFile, fileList: UploadUserFile[]): void => {
    importRawFile.value = file.raw as File | undefined
    importFileList.value = fileList.slice(-1)
  }

  const handleImportFileRemove = (): void => {
    importRawFile.value = undefined
    importFileList.value = []
  }

  const submitImport = async (): Promise<void> => {
    if (!currentBankId.value || !importRawFile.value) {
      ElMessage.warning('请先选择导入文件')
      return
    }

    importing.value = true
    try {
      importResult.value = await fetchImportQuestions(currentBankId.value, importRawFile.value)
      await loadQuestionPage()
    } finally {
      importing.value = false
    }
  }

  onMounted(async () => {
    await loadBanks()

    const bankId = Number(route.query.bankId || 0)
    if (bankId > 0) {
      currentBankId.value = bankId
    }

    await loadBankDetail()

    if (String(route.query.import || '') === '1' && currentBankId.value) {
      openImportDialog()
    }
  })

  watch(
    [() => filters.keyword, () => filters.type, () => filters.status, () => filters.sort],
    async () => {
      pagination.current = 1
      await loadQuestionPage()
    }
  )
</script>

<style scoped>
  .admin-questions {
    background: linear-gradient(180deg, #f8faff 0%, #fbfdff 100%);
  }

  .hero-card {
    border-radius: 12px;
    border: 1px solid #dce6ff;
  }

  .hero-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .hero-head h3 {
    margin: 0;
    font-size: 22px;
    color: #0f172a;
  }

  .hero-head p {
    margin-top: 6px;
    color: #64748b;
  }

  .summary-card {
    border-radius: 12px;
  }

  .sum-label {
    color: #64748b;
    font-size: 12px;
  }

  .sum-value {
    margin-top: 8px;
    font-size: 26px;
    font-weight: 700;
    color: #0f172a;
  }

  .table-head {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 10px;
  }

  .table-head .sub {
    color: #94a3b8;
    font-size: 12px;
  }

  .question-main .title {
    font-weight: 600;
    color: #0f172a;
  }

  .question-main .meta {
    margin-top: 8px;
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
  }

  .section-block {
    margin-top: 16px;
  }

  .pagination-row {
    display: flex;
    justify-content: flex-end;
    padding-top: 16px;
  }

  .section-block h4 {
    margin-bottom: 10px;
    font-size: 15px;
    font-weight: 700;
    color: #1f2937;
  }

  .option-editor {
    width: 100%;
    display: grid;
    gap: 10px;
  }

  .option-row {
    display: grid;
    grid-template-columns: 28px 1fr auto;
    gap: 8px;
    align-items: center;
  }

  .option-row .index {
    color: #475569;
    font-weight: 700;
    text-align: center;
  }

  .option-editor .tips {
    margin: 0;
    color: #64748b;
    font-size: 12px;
  }

  .sub-question-editor {
    display: flex;
    width: 100%;
    flex-direction: column;
    gap: 14px;
  }

  .sub-question-item,
  .sub-question-preview {
    padding: 12px;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;
    background: var(--el-fill-color-extra-light);
  }

  .sub-question-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 10px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }

  .sub-question-title {
    margin-bottom: 8px;
    font-weight: 700;
    color: var(--el-text-color-primary);
  }

  .sub-question-meta {
    margin-top: 8px;
    color: var(--el-text-color-regular);
    line-height: 1.6;
  }

  .compose-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
    width: 100%;
  }

  .compose-item {
    display: grid;
    grid-template-columns: 72px minmax(0, 1fr);
    gap: 8px;
    align-items: center;
    min-width: 0;
  }

  .compose-item span {
    font-size: 13px;
    color: var(--el-text-color-regular);
  }

  .compose-item :deep(.el-input-number) {
    width: 100%;
  }

  .chapter-compose {
    display: flex;
    flex-direction: column;
    gap: 10px;
    width: 100%;
  }

  .chapter-ratio-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 132px 18px;
    gap: 8px;
    align-items: center;
  }

  .chapter-ratio-row span {
    overflow: hidden;
    font-size: 13px;
    color: var(--el-text-color-regular);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .chapter-ratio-row em {
    font-style: normal;
    color: var(--el-text-color-secondary);
  }

  .score-switch-row {
    display: flex;
    align-items: center;
    gap: 10px;
    color: var(--el-text-color-regular);
    font-size: 13px;
  }

  .question-score-panel {
    width: 100%;
    padding: 10px 12px;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;
    background: var(--el-fill-color-extra-light);
  }

  .question-score-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 8px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }

  .question-score-row {
    display: grid;
    grid-template-columns: 28px 66px minmax(0, 1fr) 132px;
    gap: 8px;
    align-items: center;
    min-height: 42px;
    border-top: 1px solid var(--el-border-color-lighter);
  }

  .question-score-row:first-child {
    border-top: 0;
  }

  .question-score-index {
    color: var(--el-text-color-secondary);
    text-align: center;
  }

  .question-score-title {
    overflow: hidden;
    color: var(--el-text-color-primary);
    font-size: 13px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .question-score-row :deep(.el-input-number) {
    width: 100%;
  }

  .paper-grade-form {
    margin-top: 18px;
  }

  .paper-grade-upload {
    width: 100%;
  }

  .paper-grade-upload :deep(.el-upload),
  .paper-grade-upload :deep(.el-upload-dragger) {
    width: 100%;
  }

  .paper-barcode-feedback {
    width: 100%;
    margin-top: 10px;
  }

  .paper-grade-overview {
    display: grid;
    grid-template-columns: 180px minmax(0, 1fr);
    gap: 20px;
    align-items: center;
    padding: 18px;
    border: 1px solid var(--el-color-primary-light-7);
    border-radius: 12px;
    background: var(--el-color-primary-light-9);
  }

  .paper-grade-score {
    text-align: center;
  }

  .paper-grade-score strong {
    display: block;
    color: var(--el-color-primary);
    font-size: 42px;
    line-height: 1;
  }

  .paper-grade-score span {
    display: block;
    margin-top: 8px;
    color: var(--el-text-color-secondary);
  }

  .paper-grade-summary p {
    margin: 12px 0 0;
    color: var(--el-text-color-primary);
    line-height: 1.7;
  }

  .paper-grade-table {
    margin-top: 16px;
  }

  .grade-question-title {
    margin-bottom: 6px;
    color: var(--el-text-color-primary);
    line-height: 1.5;
  }

  :deep(.question-markdown) {
    max-width: 100%;

    img {
      max-width: 100%;
      border-radius: 6px;
      border: 1px solid #e5e7eb;
    }
  }

  @media (max-width: 992px) {
    .hero-head {
      flex-direction: column;
      align-items: flex-start;
    }
  }
</style>
