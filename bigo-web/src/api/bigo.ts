import request from '@/utils/http'
import { normalizeTranslationResult } from '@/utils/bigo/translation'
import { useUserStore } from '@/store/modules/user'
import { createPaperGradeRequestKey, waitForPaperGradeTask } from '@/utils/bigo/paper-grade-task'

export function fetchStudyPlans(page = 1, size = 100, kind = '') {
  return request.get<{ items: Api.Bigo.StudyPlan[]; total: number }>({
    url: '/study-plans',
    params: { page, size, kind }
  })
}
export function fetchStudyPlan(id: number) {
  return request.get<Api.Bigo.StudyPlan>({ url: `/study-plans/${id}` })
}
export async function fetchStudyNodeImage(planId: number, nodeId: string): Promise<Blob> {
  const result = await fetchDailyNoteBinary(`/study-plans/${planId}/images/${encodeURIComponent(nodeId)}`, { method: 'GET' }, 20000, '读取导图图片失败')
  return result.blob
}
export function fetchStudyReviews(date = '', page = 1) {
  return request.get<{ items: Api.Bigo.StudyPlan[]; total: number }>({
    url: '/study-plans',
    params: { kind: 'review', date, page, size: 100 },
    showErrorMessage: false
  })
}
export function fetchCreateStudyPlan(document: Api.Bigo.StudyDocument) {
  return request.post<Api.Bigo.StudyPlan>({
    url: '/study-plans',
    params: { document },
    showErrorMessage: false
  })
}
export function fetchSaveStudyPlan(id: number, revision: number, document: Api.Bigo.StudyDocument) {
  return request.put<Api.Bigo.StudyPlan>({
    url: `/study-plans/${id}`,
    params: { revision, document },
    showErrorMessage: false
  })
}
export function fetchDeleteStudyPlan(id: number, revision: number) {
  return request.del<boolean>({
    url: `/study-plans/${id}`,
    params: { revision },
    showErrorMessage: false
  })
}
export function fetchImportStudyPlan(file: File) {
  const data = new FormData()
  data.append('file', file)
  return request.post<{ document: Api.Bigo.StudyDocument; warnings: string[] }>({
    url: '/study-plans/import',
    data,
    timeout: 60000,
    showErrorMessage: false
  })
}

export function fetchHomeCountdown() {
  return request.get<Api.Bigo.HomeCountdown>({
    url: '/user/home/countdown',
    showErrorMessage: false
  })
}

export function fetchSaveHomeCountdown(payload: Api.Bigo.SaveHomeCountdownPayload) {
  return request.put<Api.Bigo.HomeCountdown>({
    url: '/user/home/countdown',
    params: payload,
    showErrorMessage: false
  })
}

export function fetchResetHomeCountdown() {
  return request.del<Api.Bigo.HomeCountdown>({
    url: '/user/home/countdown',
    showErrorMessage: false
  })
}

export function fetchHomeStats() {
  return request.get<Api.Bigo.HomeStats>({
    url: '/user/home/stats'
  })
}

export function fetchRecordStudyTime(durationSeconds: number) {
  return request.post<Api.Bigo.StudyTime>({
    url: '/user/study-time',
    params: { durationSeconds },
    showErrorMessage: false
  })
}

export function fetchProfile() {
  return request.get<Api.Bigo.Profile>({
    url: '/user/profile'
  })
}

export function fetchStatsAnalysis() {
  return request.get<Api.Bigo.StatsAnalysis>({
    url: '/user/stats/analysis'
  })
}

export function fetchBankList(filter: string = 'all') {
  return request.get<Api.Bigo.BankItem[]>({
    url: '/banks',
    params: {
      filter
    }
  })
}

export function fetchSubjectList() {
  return request.get<any[]>({
    url: '/banks/subjects'
  })
}

export function fetchCreateSubject(payload: { name: string; description?: string }) {
  return request.post<any>({
    url: '/banks/subjects',
    params: payload,
    showSuccessMessage: true
  })
}

export function fetchDeleteSubject(subjectId: number) {
  return request.del<boolean>({
    url: `/banks/subjects/${subjectId}`,
    showSuccessMessage: true
  })
}

export function fetchCreateCategory(payload: {
  subjectId: number
  name: string
  description?: string
}) {
  return request.post<any>({
    url: '/banks/categories',
    params: payload,
    showSuccessMessage: true
  })
}

export function fetchUpdateCategory(
  categoryId: number,
  payload: { name: string; description?: string }
) {
  return request.put<any>({
    url: `/banks/categories/${categoryId}`,
    params: payload,
    showSuccessMessage: true
  })
}

export function fetchDeleteCategory(categoryId: number) {
  return request.del<boolean>({
    url: `/banks/categories/${categoryId}`,
    showSuccessMessage: true
  })
}

export function fetchCreateBank(payload: {
  name: string
  subjectId?: number
  categoryId?: number
  description?: string
  coverUrl?: string
  tags?: string[]
  isPublic?: boolean
}) {
  return request.post<Api.Bigo.BankItem>({
    url: '/banks',
    params: payload,
    showSuccessMessage: true
  })
}

export function fetchUpdateBank(
  bankId: number,
  payload: {
    name: string
    subjectId?: number
    categoryId?: number
    description?: string
    coverUrl?: string
    tags?: string[]
    isPublic?: boolean
  }
) {
  return request.put<Api.Bigo.BankItem>({
    url: `/banks/${bankId}`,
    params: payload,
    showSuccessMessage: true
  })
}

export function fetchDeleteBank(bankId: number) {
  return request.del<boolean>({
    url: `/banks/${bankId}`,
    showSuccessMessage: true
  })
}

export function fetchBankDetail(bankId: number) {
  return request.get<Api.Bigo.BankDetail>({
    url: `/banks/${bankId}`
  })
}

export function fetchPracticeOverview(bankId: number) {
  return request.get<Api.Bigo.PracticeOverview>({
    url: `/banks/${bankId}/practice`
  })
}

export function fetchResetPractice(bankId: number) {
  return request.post<boolean>({
    url: `/banks/${bankId}/practice/reset`,
    showSuccessMessage: true
  })
}

export function fetchCreateQuestion(
  bankId: number,
  payload: {
    title: string
    type: string
    options?: string[]
    answer?: string
    chapter?: string
    analysis?: string
    subQuestions?: Api.Bigo.OpenSubQuestion[]
  }
) {
  return request.post<Api.Bigo.QuestionItem>({
    url: `/banks/${bankId}/questions`,
    params: payload,
    showSuccessMessage: true
  })
}

export function fetchUpdateQuestion(
  bankId: number,
  questionId: number,
  payload: {
    title: string
    type: string
    options?: string[]
    answer?: string
    chapter?: string
    analysis?: string
    subQuestions?: Api.Bigo.OpenSubQuestion[]
  }
) {
  return request.put<Api.Bigo.QuestionItem>({
    url: `/banks/${bankId}/questions/${questionId}`,
    params: payload,
    showSuccessMessage: true
  })
}

export function fetchUploadImage(file: File) {
  const formData = new FormData()
  formData.append('file', file)

  return request.post<Api.Bigo.UploadImageResult>({
    url: '/uploads/images',
    data: formData,
    timeout: 60000,
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
}

export function fetchQuestionPage(
  bankId: number,
  params: {
    current?: number
    size?: number
    keyword?: string
    type?: string
    status?: string
    sort?: string
  }
) {
  return request.get<Api.Common.PaginatedResponse<Api.Bigo.QuestionItem>>({
    url: `/banks/${bankId}/questions`,
    params
  })
}

export function fetchQuestionSearch(params: {
  current?: number
  size?: number
  keyword: string
  type?: string
  bankId?: number
}) {
  return request.get<Api.Bigo.QuestionSearchPage>({
    url: '/banks/search/questions',
    params
  })
}

export function fetchDeleteQuestion(bankId: number, questionId: number) {
  return request.del<boolean>({
    url: `/banks/${bankId}/questions/${questionId}`,
    showSuccessMessage: true
  })
}

export function fetchImportQuestions(bankId: number, file: File, showSuccessMessage = true) {
  const formData = new FormData()
  formData.append('file', file)

  return request.post<Api.Bigo.ImportResult>({
    url: `/banks/${bankId}/questions/import`,
    data: formData,
    headers: {
      'Content-Type': 'multipart/form-data'
    },
    showSuccessMessage
  })
}

export function fetchAiParseQuestions(
  bankId: number,
  questionFiles: File[],
  answerFiles: File[] = []
) {
  const formData = new FormData()
  questionFiles.forEach((file) => {
    formData.append('questionFiles', file)
  })
  answerFiles.forEach((file) => {
    formData.append('answerFiles', file)
  })

  return request.post<Api.Bigo.AIQuestionParseResult>({
    url: `/banks/${bankId}/questions/ai-parse`,
    data: formData,
    timeout: 600000,
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
}

export function fetchConfirmAiImportQuestions(
  bankId: number,
  questions: Api.Bigo.AIImportQuestionDraft[]
) {
  return request.post<Api.Bigo.ImportResult>({
    url: `/banks/${bankId}/questions/ai-confirm`,
    params: {
      questions
    },
    showSuccessMessage: true
  })
}

export async function fetchExportPaperPdf(
  bankId: number,
  payload: {
    questionIds: number[]
    includeAnswerSheet: boolean
    includeInlineAnswers?: boolean
    typeScores?: Record<string, number>
    questionScores?: Array<{ questionId: number; score: number }>
  }
): Promise<{ blob: Blob; paperCode: string }> {
  const userStore = useUserStore()
  const accessToken = userStore.accessToken
  const normalizedToken = accessToken?.startsWith('Bearer ')
    ? accessToken
    : accessToken
      ? `Bearer ${accessToken}`
      : ''
  const response = await fetch(
    `${import.meta.env.VITE_API_URL}/banks/${bankId}/questions/export-paper`,
    {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        ...(normalizedToken ? { Authorization: normalizedToken } : {}),
        ...(userStore.info?.userId ? { 'X-USER-ID': String(userStore.info.userId) } : {})
      },
      body: JSON.stringify(payload)
    }
  )

  const contentType = response.headers.get('content-type') || ''
  if (contentType.includes('application/json')) {
    const result = await response.json()
    if (result?.code !== 200) {
      throw new Error(result?.message || '导出 PDF 失败')
    }
  }
  if (!response.ok) {
    throw new Error('导出 PDF 失败')
  }
  return {
    blob: await response.blob(),
    paperCode: response.headers.get('x-bigo-paper-code') || ''
  }
}

export async function fetchExportWrongBookPdf(
  bankId: number,
  payload: { includeAnswerSheet: boolean }
): Promise<{ blob: Blob; paperCode: string; questionCount: number }> {
  const userStore = useUserStore()
  const accessToken = userStore.accessToken
  const normalizedToken = accessToken?.startsWith('Bearer ')
    ? accessToken
    : accessToken
      ? `Bearer ${accessToken}`
      : ''
  const response = await fetch(
    `${import.meta.env.VITE_API_URL}/banks/${bankId}/wrong-book/export`,
    {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        ...(normalizedToken ? { Authorization: normalizedToken } : {}),
        ...(userStore.info?.userId ? { 'X-USER-ID': String(userStore.info.userId) } : {})
      },
      body: JSON.stringify(payload)
    }
  )

  const contentType = response.headers.get('content-type') || ''
  if (contentType.includes('application/json')) {
    const result = await response.json()
    if (result?.code !== 200) {
      throw new Error(result?.message || '导出错题本失败')
    }
  }
  if (!response.ok) {
    throw new Error('导出错题本失败')
  }
  return {
    blob: await response.blob(),
    paperCode: response.headers.get('x-bigo-paper-code') || '',
    questionCount: Number(response.headers.get('x-bigo-question-count') || 0)
  }
}

export function fetchExportedPapers(bankId: number) {
  return request.get<Api.Bigo.PaperExam[]>({
    url: `/banks/${bankId}/papers`
  })
}

export function fetchPaperByCode(paperCode: string) {
  return request.get<Api.Bigo.PaperLocator>({
    url: `/papers/by-code/${encodeURIComponent(paperCode)}`,
    showErrorMessage: false
  })
}

export function fetchPapers(params: {
  keyword?: string
  sourceType?: 'all' | 'bank' | 'wrong_book'
  status?: 'all' | 'pending' | 'graded'
  page?: number
  pageSize?: number
}) {
  return request.get<Api.Bigo.PaperExamPage>({
    url: '/papers',
    params
  })
}

export function fetchPaperById(paperId: number) {
  return request.get<Api.Bigo.PaperLocator>({
    url: `/papers/${paperId}`,
    showErrorMessage: false
  })
}

export function fetchManualPaperGradeForm(paperId: number) {
  return request.get<Api.Bigo.ManualPaperGradeForm>({
    url: `/papers/${paperId}/manual-grade`,
    showErrorMessage: false
  })
}

export function fetchSaveManualPaperGrade(
  paperId: number,
  payload: Api.Bigo.ManualPaperGradePayload
) {
  return request.post<Api.Bigo.PaperGradeResult>({
    url: `/papers/${paperId}/manual-grade`,
    params: payload,
    showErrorMessage: false
  })
}

export function fetchSubmitPaperGradeTask(
  paperId: number,
  images: File[],
  requestKey = createPaperGradeRequestKey()
) {
  const formData = new FormData()
  images.forEach((image) => {
    formData.append('answerImages', image)
  })
  formData.append('confirmExternalAI', 'true')

  return request.post<Api.Bigo.PaperGradeTask>({
    url: `/papers/${paperId}/grade-tasks`,
    data: formData,
    timeout: 180000,
    headers: {
      'Content-Type': 'multipart/form-data',
      'Idempotency-Key': requestKey
    }
  })
}

export function fetchPaperGradeTasks(params: {
  paperId?: number
  page?: number
  pageSize?: number
}) {
  return request.get<Api.Bigo.PaperGradeTaskPage>({
    url: '/paper-grade-tasks',
    params,
    showErrorMessage: false
  })
}

export function fetchPaperGradeTask(taskId: number) {
  return request.get<Api.Bigo.PaperGradeTask>({
    url: `/paper-grade-tasks/${taskId}`,
    showErrorMessage: false
  })
}

export function fetchSubmitPaperRegradeTask(
  gradeId: number,
  requestKey = createPaperGradeRequestKey()
) {
  return request.post<Api.Bigo.PaperGradeTask>({
    url: `/paper-grades/${gradeId}/regrade-tasks`,
    data: { confirmExternalAI: true },
    headers: { 'Idempotency-Key': requestKey },
    timeout: 180000
  })
}

export function fetchRetryPaperGradeTask(taskId: number) {
  return request.post<Api.Bigo.PaperGradeTask>({
    url: `/paper-grade-tasks/${taskId}/retry`,
    data: { confirmExternalAI: true }
  })
}

export async function fetchGradeUnifiedPaperImages(paperId: number, images: File[]) {
  const task = await fetchSubmitPaperGradeTask(paperId, images)
  return waitForPaperGradeTask(task, fetchPaperGradeTask, fetchPaperGradeDetail)
}

export async function fetchPaperGradeTaskImage(taskId: number, imageId: number): Promise<Blob> {
  const userStore = useUserStore()
  const token = userStore.accessToken || ''
  const response = await fetch(
    `${import.meta.env.VITE_API_URL}/paper-grade-tasks/${taskId}/images/${imageId}`,
    {
      headers: {
        ...(token
          ? { Authorization: token.startsWith('Bearer ') ? token : `Bearer ${token}` }
          : {}),
        ...(userStore.info?.userId ? { 'X-USER-ID': String(userStore.info.userId) } : {})
      }
    }
  )
  if ((response.headers.get('content-type') || '').includes('application/json')) {
    const result = await response.json()
    throw new Error(result?.message || '读取保存的答卷失败')
  }
  if (!response.ok) throw new Error('读取保存的答卷失败')
  return response.blob()
}

export function fetchDeletePaper(paperId: number) {
  return request.del<boolean>({
    url: `/papers/${paperId}`
  })
}

export function fetchDeleteAllPapers() {
  return request.post<{ deletedCount: number }>({
    url: '/papers/delete-all',
    params: { confirm: true }
  })
}

export function fetchClearWrongBookItems(bookId?: number) {
  return request.post<{ deletedCount: number }>({
    url: bookId ? `/wrong-books/${bookId}/clear` : '/wrong-books/clear-all',
    params: { confirm: true }
  })
}

export async function fetchPaperPdf(paperId: number): Promise<Blob> {
  const userStore = useUserStore()
  const accessToken = userStore.accessToken
  const normalizedToken = accessToken?.startsWith('Bearer ')
    ? accessToken
    : accessToken
      ? `Bearer ${accessToken}`
      : ''
  const response = await fetch(`${import.meta.env.VITE_API_URL}/papers/${paperId}/pdf`, {
    headers: {
      ...(normalizedToken ? { Authorization: normalizedToken } : {}),
      ...(userStore.info?.userId ? { 'X-USER-ID': String(userStore.info.userId) } : {})
    }
  })
  const contentType = response.headers.get('content-type') || ''
  if (contentType.includes('application/json')) {
    const result = await response.json()
    throw new Error(result?.message || '下载试卷失败')
  }
  if (!response.ok) throw new Error('下载试卷失败')
  return response.blob()
}

export function fetchGradePaperImages(_bankId: number, paperId: number, images: File[]) {
  return fetchGradeUnifiedPaperImages(paperId, images)
}

export function fetchPaperGradeHistory(params: {
  sourceType?: 'bank' | 'wrong_book'
  sourceId?: number
  bankId?: number
  paperId?: number
  page?: number
  pageSize?: number
}) {
  return request.get<Api.Bigo.PaperGradeHistoryPage>({
    url: '/paper-grades',
    params
  })
}

export function fetchPaperGradeDetail(gradeId: number) {
  return request.get<Api.Bigo.PaperGradeDetail>({
    url: `/paper-grades/${gradeId}`
  })
}

export async function fetchRegradePaperGrade(gradeId: number) {
  const task = await fetchSubmitPaperRegradeTask(gradeId)
  return waitForPaperGradeTask(task, fetchPaperGradeTask, fetchPaperGradeDetail)
}

export function fetchDeletePaperGrade(gradeId: number) {
  return request.del<boolean>({
    url: `/paper-grades/${gradeId}`
  })
}

export async function fetchPaperGradeImage(
  gradeId: number,
  imageId: number,
  signal?: AbortSignal
): Promise<Blob> {
  const userStore = useUserStore()
  const accessToken = userStore.accessToken
  const normalizedToken = accessToken?.startsWith('Bearer ')
    ? accessToken
    : accessToken
      ? `Bearer ${accessToken}`
      : ''
  const response = await fetch(
    `${import.meta.env.VITE_API_URL}/paper-grades/${gradeId}/images/${imageId}`,
    {
      signal,
      headers: {
        ...(normalizedToken ? { Authorization: normalizedToken } : {}),
        ...(userStore.info?.userId ? { 'X-USER-ID': String(userStore.info.userId) } : {})
      }
    }
  )
  const contentType = response.headers.get('content-type') || ''
  if (contentType.includes('application/json')) {
    const result = await response.json()
    throw new Error(result?.message || '读取答卷图片失败')
  }
  if (!response.ok) throw new Error('读取答卷图片失败')
  return response.blob()
}

export function fetchGradingRules() {
  return request.get<Api.Bigo.GradingRule[]>({
    url: '/grading-rules'
  })
}

export function fetchCreateGradingRule(payload: Api.Bigo.SaveGradingRulePayload) {
  return request.post<Api.Bigo.GradingRule>({
    url: '/grading-rules',
    params: payload,
    showSuccessMessage: true
  })
}

export function fetchUpdateGradingRule(ruleId: number, payload: Api.Bigo.SaveGradingRulePayload) {
  return request.put<Api.Bigo.GradingRule>({
    url: `/grading-rules/${ruleId}`,
    params: payload,
    showSuccessMessage: true
  })
}

export function fetchDeleteGradingRule(ruleId: number) {
  return request.del<boolean>({
    url: `/grading-rules/${ruleId}`,
    showSuccessMessage: true
  })
}

export function fetchSubmitQuestion(
  bankId: number,
  questionId: number,
  payload: Api.Bigo.PracticeSubmitPayload
) {
  const usesAI = payload.gradingMethod !== 'manual' && Boolean(payload.userAnswer)
  return request.post<Api.Bigo.SubmitResult>({
    url: `/banks/${bankId}/questions/${questionId}/submit`,
    params: payload,
    // AI grading waits for a complete result; do not inherit the ordinary 15-second timeout.
    timeout: usesAI ? 180000 : undefined,
    timeoutErrorMessage: usesAI
      ? 'AI 判分等待超时，作答已保留，请稍后重试，勿连续重复提交。'
      : undefined
  })
}

export function fetchQuestionAnswerRecords(bankId: number, questionId: number, limit = 20) {
  return request.get<Api.Bigo.QuestionAnswerRecord[]>({
    url: `/banks/${bankId}/questions/${questionId}/answer-records`,
    params: { limit }
  })
}

export function fetchAddQuestionToWrongBook(bankId: number, questionId: number) {
  return request.post<Api.Bigo.WrongBookStatus>({
    url: `/banks/${bankId}/questions/${questionId}/wrong-book`
  })
}

export function fetchQuestionAiExplanation(bankId: number, questionId: number) {
  return request.post<Api.Bigo.QuestionAIExplanation>({
    url: `/banks/${bankId}/questions/${questionId}/ai-explain`,
    // Reasoning models can legitimately need around a minute for a complete
    // explanation. Keep this endpoint independent from the 15s UI default.
    timeout: 180000
  })
}

export function fetchFillMissingAnswers(
  bankId: number,
  payload: { confirmExternalAI: boolean; limit?: number }
) {
  return request.post<Api.Bigo.FillMissingAnswersResult>({
    url: `/banks/${bankId}/questions/ai-fill-answers`,
    params: payload,
    timeout: 600000
  })
}

export function fetchQuestionNote(bankId: number, questionId: number) {
  return request.get<Api.Bigo.QuestionNote>({
    url: `/banks/${bankId}/questions/${questionId}/note`
  })
}

export function fetchSaveQuestionNote(bankId: number, questionId: number, content: string) {
  return request.put<Api.Bigo.QuestionNote>({
    url: `/banks/${bankId}/questions/${questionId}/note`,
    params: {
      content
    },
    showSuccessMessage: true
  })
}

export function fetchQuestionNotes(bankId: number) {
  return request.get<Api.Bigo.QuestionNote[]>({
    url: `/banks/${bankId}/notes`
  })
}

export function fetchAiChat(payload: Api.Bigo.AiChatRequest) {
  return request.post<Api.Bigo.AiChatResponse>({
    url: '/ai/chat',
    params: payload,
    timeout: 300000
  })
}

export async function streamAiChat(
  payload: Api.Bigo.AiChatRequest,
  options: {
    onDelta?: (delta: string) => void
    signal?: AbortSignal
  } = {}
): Promise<Api.Bigo.AiChatResponse> {
  const userStore = useUserStore()
  const accessToken = userStore.accessToken
  const normalizedToken = accessToken?.startsWith('Bearer ')
    ? accessToken
    : accessToken
      ? `Bearer ${accessToken}`
      : ''
  const response = await fetch(`${import.meta.env.VITE_API_URL}/ai/chat/stream`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Accept: 'text/event-stream',
      ...(normalizedToken ? { Authorization: normalizedToken } : {}),
      ...(userStore.info?.userId ? { 'X-USER-ID': String(userStore.info.userId) } : {})
    },
    body: JSON.stringify(payload),
    signal: options.signal
  })

  if (!response.ok) {
    let message = 'AI 请求失败，请稍后重试'
    try {
      const result = await response.json()
      message = result?.message || result?.msg || message
    } catch {
      const text = await response.text()
      message = text || message
    }
    throw new Error(message)
  }
  if (!response.body) {
    throw new Error('当前浏览器不支持流式响应')
  }

  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  let result: Api.Bigo.AiChatResponse | undefined
  let streamError = ''

  const processEvent = (rawEvent: string): void => {
    let eventName = 'message'
    const dataLines: string[] = []
    rawEvent.split(/\r?\n/).forEach((line) => {
      if (line.startsWith('event:')) {
        eventName = line.slice(6).trim()
      } else if (line.startsWith('data:')) {
        dataLines.push(line.slice(5).trimStart())
      }
    })
    if (!dataLines.length) return

    const rawData = dataLines.join('\n')
    let data: any = rawData
    try {
      data = JSON.parse(rawData)
    } catch {
      // The event data is still useful as plain text.
    }

    if (eventName === 'delta') {
      const delta = typeof data === 'string' ? data : String(data?.delta || '')
      if (delta) options.onDelta?.(delta)
    } else if (eventName === 'done') {
      result = data
    } else if (eventName === 'error') {
      streamError = typeof data === 'string' ? data : String(data?.message || 'AI 请求失败')
    }
  }

  while (true) {
    const { done, value } = await reader.read()
    buffer += decoder.decode(value || new Uint8Array(), { stream: !done })
    buffer = buffer.replace(/\r\n/g, '\n')
    let boundary = buffer.indexOf('\n\n')
    while (boundary >= 0) {
      processEvent(buffer.slice(0, boundary))
      buffer = buffer.slice(boundary + 2)
      boundary = buffer.indexOf('\n\n')
    }
    if (done) break
  }
  if (buffer.trim()) processEvent(buffer)

  if (streamError) throw new Error(streamError)
  if (!result) throw new Error('AI 响应已中断，请稍后重试')
  return result
}

export function fetchAiHistory(page: number = 1, limit: number = 20, contextBankId?: number) {
  return request.get<Api.Bigo.AiHistory>({
    url: '/ai/chat/history',
    params: {
      page,
      limit,
      contextBankId
    }
  })
}

export function fetchWrongBooks() {
  return request.get<Api.Bigo.WrongBook[]>({ url: '/wrong-books' })
}

export function fetchCreateWrongBook(payload: Api.Bigo.SaveWrongBookRequest) {
  return request.post<Api.Bigo.WrongBook>({ url: '/wrong-books', params: payload })
}

export function fetchUpdateWrongBook(bookId: number, payload: Api.Bigo.SaveWrongBookRequest) {
  return request.put<Api.Bigo.WrongBook>({ url: `/wrong-books/${bookId}`, params: payload })
}

export function fetchSetDefaultImportWrongBook(bookId: number) {
  return request.put<Api.Bigo.WrongBook>({
    url: '/wrong-books/default-import',
    params: { bookId }
  })
}

export function fetchDeleteWrongBook(bookId: number) {
  return request.del<boolean>({ url: `/wrong-books/${bookId}` })
}

export function fetchWrongBookItems(
  bookId: number,
  includeMastered: boolean = false,
  reviewScope: 'all' | 'today' | 'tomorrow' = 'all',
  questionType?: Api.Bigo.WrongBookQuestionType
) {
  return request.get<Api.Bigo.WrongBookItem[]>({
    url: `/wrong-books/${bookId}/items`,
    params: { includeMastered, reviewScope, questionType }
  })
}

export async function fetchExportCustomWrongBookPdf(
  bookId: number,
  payload: { includeAnswerSheet: boolean; dueOnly: boolean }
): Promise<{ blob: Blob; questionCount: number; paperCode: string; paperId: number }> {
  const userStore = useUserStore()
  const accessToken = userStore.accessToken
  const normalizedToken = accessToken?.startsWith('Bearer ')
    ? accessToken
    : accessToken
      ? `Bearer ${accessToken}`
      : ''
  const controller = new AbortController()
  const timeoutId = window.setTimeout(() => controller.abort(), 120_000)
  let response: Response
  try {
    response = await fetch(`${import.meta.env.VITE_API_URL}/wrong-books/${bookId}/export`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        ...(normalizedToken ? { Authorization: normalizedToken } : {}),
        ...(userStore.info?.userId ? { 'X-USER-ID': String(userStore.info.userId) } : {})
      },
      body: JSON.stringify(payload),
      signal: controller.signal
    })
  } catch (error) {
    if (controller.signal.aborted) {
      throw new Error('PDF 生成超时，请稍后重试或减少导出题目数量')
    }
    throw error
  } finally {
    window.clearTimeout(timeoutId)
  }
  const contentType = response.headers.get('content-type') || ''
  if (contentType.includes('application/json')) {
    const result = await response.json()
    throw new Error(result?.message || '导出错题本失败')
  }
  if (!response.ok) throw new Error('导出错题本失败')
  return {
    blob: await response.blob(),
    questionCount: Number(response.headers.get('x-bigo-question-count') || 0),
    paperCode: response.headers.get('x-bigo-paper-code') || '',
    paperId: Number(response.headers.get('x-bigo-paper-id') || 0)
  }
}

export function fetchWrongBookPapers(bookId: number) {
  return request.get<Api.Bigo.PaperExam[]>({
    url: `/wrong-books/${bookId}/papers`
  })
}

export function fetchDeleteWrongBookPaper(bookId: number, paperId: number) {
  return request.del<boolean>({
    url: `/wrong-books/${bookId}/papers/${paperId}`
  })
}

export function fetchGradeWrongBookPaperImages(_bookId: number, paperId: number, images: File[]) {
  return fetchGradeUnifiedPaperImages(paperId, images)
}

export function fetchAddQuestionToCustomWrongBook(
  bookId: number,
  bankId: number,
  questionId: number
) {
  return request.post<Api.Bigo.WrongBookItem>({
    url: `/wrong-books/${bookId}/items`,
    params: { bankId, questionId }
  })
}

export function fetchDeleteWrongBookItem(bookId: number, itemId: number) {
  return request.del<boolean>({ url: `/wrong-books/${bookId}/items/${itemId}` })
}

export function fetchUpdateWrongBookItem(
  bookId: number,
  itemId: number,
  payload: Api.Bigo.UpdateWrongBookItemRequest
) {
  return request.put<Api.Bigo.WrongBookItem>({
    url: `/wrong-books/${bookId}/items/${itemId}`,
    params: payload
  })
}

export function fetchMoveWrongBookItem(bookId: number, itemId: number, targetBookId: number) {
  return request.post<Api.Bigo.WrongBookItem>({
    url: `/wrong-books/${bookId}/items/${itemId}/move`,
    params: { targetBookId }
  })
}

export function fetchReviewWrongBookItem(bookId: number, itemId: number, correct: boolean) {
  return request.post<Api.Bigo.WrongBookItem>({
    url: `/wrong-books/${bookId}/items/${itemId}/review`,
    params: { correct }
  })
}

export function fetchTestWrongBookReminder(bookId: number) {
  return request.post<boolean>({ url: `/wrong-books/${bookId}/test-reminder` })
}

export function fetchWrongBookAIHistory(bookId: number) {
  return request.get<Api.Bigo.WrongBookAIMessage[]>({
    url: `/wrong-books/${bookId}/ai/history`
  })
}

export function fetchWrongBookAIAdd(bookId: number, message: string, files: File[]) {
  const formData = new FormData()
  formData.append('message', message)
  files.forEach((file) => formData.append('files', file))

  return request.post<Api.Bigo.WrongBookAIAddResult>({
    url: `/wrong-books/${bookId}/ai-add`,
    data: formData,
    timeout: 600000,
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
}

export function fetchLearningDrive() {
  return request.get<Api.Bigo.LearningDrive>({ url: '/drive' })
}

export function fetchUploadLearningDriveFile(file: File) {
  const formData = new FormData()
  formData.append('file', file)
  return request.post<Api.Bigo.LearningDriveFile>({
    url: '/drive/files',
    data: formData,
    timeout: 1800000,
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
}

export function fetchDeleteLearningDriveFile(fileId: number) {
  return request.del<boolean>({ url: `/drive/files/${fileId}` })
}

export function fetchDailyNotes(date?: string) {
  return request.get<Api.Bigo.DailyNote[]>({
    url: '/daily-notes',
    params: date ? { date } : undefined
  })
}

export function fetchDailyQuestionConfig() {
  return request.get<Api.Bigo.DailyQuestionConfig>({
    url: '/daily-questions/config'
  })
}

export function fetchSaveDailyQuestionConfig(payload: Api.Bigo.SaveDailyQuestionConfigPayload) {
  return request.put<Api.Bigo.DailyQuestionConfig>({
    url: '/daily-questions/config',
    params: payload
  })
}

export function fetchDailyQuestionToday() {
  return request.get<Api.Bigo.DailyQuestionToday>({
    url: '/daily-questions/today'
  })
}

export function fetchCompleteDailyQuestion(questionId: number) {
  return request.post<Api.Bigo.DailyQuestionAssignment>({
    url: '/daily-questions/today/progress',
    params: { questionId }
  })
}

export function fetchSkipDailyQuestion() {
  return request.post<Api.Bigo.DailyQuestionAssignment>({
    url: '/daily-questions/today/skip'
  })
}

export function fetchDailyQuestionHistory(page: number = 1, pageSize: number = 20) {
  return request.get<Api.Bigo.DailyQuestionHistoryPage>({
    url: '/daily-questions/history',
    params: { page, pageSize }
  })
}

export function fetchCreateDailyNote(payload: Api.Bigo.SaveDailyNotePayload) {
  return request.post<Api.Bigo.DailyNote>({
    url: '/daily-notes',
    params: payload,
    showErrorMessage: false
  })
}

export function fetchUpdateDailyNote(noteId: number, payload: Api.Bigo.SaveDailyNotePayload) {
  return request.put<Api.Bigo.DailyNote>({
    url: `/daily-notes/${noteId}`,
    params: payload,
    showErrorMessage: false
  })
}

export function fetchDeleteDailyNote(noteId: number) {
  return request.del<boolean>({
    url: `/daily-notes/${noteId}`,
    showSuccessMessage: true
  })
}

export function fetchTodos(status?: Api.Bigo.TodoStatus) {
  return request.get<Api.Bigo.TodoItem[]>({
    url: '/todos',
    params: status ? { status } : undefined
  })
}

export function fetchCreateTodo(payload: Api.Bigo.SaveTodoPayload) {
  return request.post<Api.Bigo.TodoItem>({
    url: '/todos',
    params: payload
  })
}

export function fetchUpdateTodo(todoId: number, payload: Api.Bigo.SaveTodoPayload) {
  return request.put<Api.Bigo.TodoItem>({
    url: `/todos/${todoId}`,
    params: payload
  })
}

export function fetchUpdateTodoStatus(todoId: number, status: Api.Bigo.TodoStatus) {
  return request.request<Api.Bigo.TodoItem>({
    url: `/todos/${todoId}/status`,
    method: 'PATCH',
    data: { status }
  })
}

export function fetchDeleteTodo(todoId: number) {
  return request.del<boolean>({
    url: `/todos/${todoId}`
  })
}

export function fetchExportDailyNotePdf(noteId: number, email: string) {
  return fetchDailyNoteBinary(
    `/daily-notes/${noteId}/export/pdf`,
    {
      method: 'POST',
      body: JSON.stringify({ email })
    },
    180_000,
    '导出并发送 PDF 失败'
  )
}

export function fetchExportDailyNoteImage(noteId: number) {
  return fetchDailyNoteBinary(
    `/daily-notes/${noteId}/export/image`,
    { method: 'GET' },
    150_000,
    '导出图片失败'
  )
}

async function fetchDailyNoteBinary(
  path: string,
  init: RequestInit,
  timeoutMs: number,
  fallbackMessage: string
): Promise<{ blob: Blob; filename: string }> {
  const userStore = useUserStore()
  const accessToken = userStore.accessToken
  const normalizedToken = accessToken?.startsWith('Bearer ')
    ? accessToken
    : accessToken
      ? `Bearer ${accessToken}`
      : ''
  const controller = new AbortController()
  const timeoutId = window.setTimeout(() => controller.abort(), timeoutMs)
  let response: Response
  try {
    response = await fetch(`${import.meta.env.VITE_API_URL}${path}`, {
      ...init,
      headers: {
        ...(init.body ? { 'Content-Type': 'application/json' } : {}),
        ...(normalizedToken ? { Authorization: normalizedToken } : {}),
        ...(userStore.info?.userId ? { 'X-USER-ID': String(userStore.info.userId) } : {})
      },
      signal: controller.signal
    })
  } catch (error) {
    if (controller.signal.aborted) {
      throw new Error('导出超时，请稍后重试')
    }
    throw error
  } finally {
    window.clearTimeout(timeoutId)
  }

  const contentType = response.headers.get('content-type') || ''
  if (contentType.includes('application/json')) {
    const result = await response.json()
    throw new Error(result?.message || fallbackMessage)
  }
  if (!response.ok) throw new Error(fallbackMessage)
  const disposition = response.headers.get('content-disposition') || ''
  const filename = disposition.match(/filename="?([^";]+)"?/i)?.[1] || ''
  return { blob: await response.blob(), filename }
}

export async function fetchDownloadLearningDriveFile(fileId: number): Promise<Blob> {
  const userStore = useUserStore()
  const accessToken = userStore.accessToken
  const normalizedToken = accessToken?.startsWith('Bearer ')
    ? accessToken
    : accessToken
      ? `Bearer ${accessToken}`
      : ''
  const response = await fetch(`${import.meta.env.VITE_API_URL}/drive/files/${fileId}/download`, {
    headers: {
      ...(normalizedToken ? { Authorization: normalizedToken } : {}),
      ...(userStore.info?.userId ? { 'X-USER-ID': String(userStore.info.userId) } : {})
    }
  })
  const contentType = response.headers.get('content-type') || ''
  if (contentType.includes('application/json')) {
    const result = await response.json()
    throw new Error(result?.message || '下载文件失败')
  }
  if (!response.ok) throw new Error('下载文件失败')
  return response.blob()
}

export function fetchEmailSetting() {
  return request.get<Api.Bigo.EmailSetting>({ url: '/admin/email-settings' })
}

export function fetchSaveEmailSetting(payload: Api.Bigo.SaveEmailSettingPayload) {
  return request.put<Api.Bigo.EmailSetting>({
    url: '/admin/email-settings',
    params: payload
  })
}

export function fetchTestEmailSetting(recipient: string) {
  return request.post<boolean>({
    url: '/admin/email-settings/test',
    params: { recipient },
    timeout: 60000
  })
}

export function fetchDatabaseBackupNow() {
  return request.post<boolean>({
    url: '/admin/email-settings/backup-now'
  })
}

export function fetchDataBackups() {
  return request.get<Api.Bigo.DataBackupRun[]>({
    url: '/admin/email-settings/backups'
  })
}

export async function fetchDownloadDataBackup(backupId: number): Promise<Blob> {
  const userStore = useUserStore()
  const accessToken = userStore.accessToken
  const normalizedToken = accessToken?.startsWith('Bearer ')
    ? accessToken
    : accessToken
      ? `Bearer ${accessToken}`
      : ''
  const response = await fetch(
    `${import.meta.env.VITE_API_URL}/admin/email-settings/backups/${backupId}/download`,
    {
      headers: {
        ...(normalizedToken ? { Authorization: normalizedToken } : {}),
        ...(userStore.info?.userId ? { 'X-USER-ID': String(userStore.info.userId) } : {})
      }
    }
  )
  const contentType = response.headers.get('content-type') || ''
  if (contentType.includes('application/json')) {
    const result = await response.json()
    throw new Error(result?.message || '下载备份失败')
  }
  if (!response.ok) throw new Error('下载备份失败')
  return response.blob()
}

export function fetchAISetting() {
  return request.get<Api.Bigo.AISetting>({ url: '/admin/ai-settings' })
}

export function fetchCreateAIProfile(payload: Api.Bigo.SaveAIProfilePayload) {
  return request.post<Api.Bigo.AIProfile>({
    url: '/admin/ai-settings/profiles',
    params: payload
  })
}

export function fetchTestAIProfile(payload: Api.Bigo.TestAIProfilePayload) {
  return request.post<Api.Bigo.AIProfileTestResult>({
    url: '/admin/ai-settings/profiles/test',
    params: payload,
    timeout: 40000,
    showErrorMessage: false
  })
}

export function fetchUpdateAIProfile(profileId: number, payload: Api.Bigo.SaveAIProfilePayload) {
  return request.put<Api.Bigo.AIProfile>({
    url: `/admin/ai-settings/profiles/${profileId}`,
    params: payload
  })
}

export function fetchDeleteAIProfile(profileId: number) {
  return request.del<boolean>({ url: `/admin/ai-settings/profiles/${profileId}` })
}

export function fetchSaveAIUsage(payload: Api.Bigo.SaveAIUsageSettingPayload) {
  return request.put<Api.Bigo.AISetting>({
    url: '/admin/ai-settings/bindings',
    params: payload
  })
}

export function fetchDriveSetting() {
  return request.get<Api.Bigo.DriveSetting>({ url: '/admin/drive-settings' })
}

export function fetchSaveDriveSetting(payload: Api.Bigo.SaveDriveSettingPayload) {
  return request.put<Api.Bigo.DriveSetting>({
    url: '/admin/drive-settings',
    params: payload
  })
}

export async function fetchTranslateText(text: string, targetLanguage = 'auto') {
  const result = await request.post<Api.Bigo.TranslationResult>({
    url: '/translate',
    params: { text, targetLanguage },
    timeout: 20000,
    showErrorMessage: false
  })
  return normalizeTranslationResult(result)
}

export function fetchTranslationSetting() {
  return request.get<Api.Bigo.TranslationSetting>({ url: '/admin/translation-settings' })
}

export function fetchSaveTranslationSetting(payload: Api.Bigo.SaveTranslationSettingPayload) {
  return request.put<Api.Bigo.TranslationSetting>({
    url: '/admin/translation-settings',
    params: payload
  })
}

export async function fetchTestTranslationSetting() {
  const result = await request.post<Api.Bigo.TranslationResult>({
    url: '/admin/translation-settings/test',
    timeout: 20000,
    showErrorMessage: false
  })
  return normalizeTranslationResult(result)
}

export function fetchShortcutSettings() {
  return request.get<Api.Bigo.ShortcutSettings>({ url: '/shortcut-settings' })
}

export function fetchAdminShortcutSettings() {
  return request.get<Api.Bigo.ShortcutSettings>({ url: '/admin/shortcut-settings' })
}

export function fetchSaveShortcutSettings(payload: Api.Bigo.SaveShortcutSettingsPayload) {
  return request.put<Api.Bigo.ShortcutSettings>({
    url: '/admin/shortcut-settings',
    params: payload
  })
}

export function fetchAiCurrentSession(contextBankId?: number) {
  return request.get<Api.Bigo.AiChatSession | null>({
    url: '/ai/chat/current',
    params: contextBankId ? { contextBankId } : undefined
  })
}
