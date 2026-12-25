/**
 * API 接口类型定义
 */

declare namespace Api {
  namespace Common {
    interface PaginationParams {
      current: number
      size: number
      total: number
    }

    type CommonSearchParams = Pick<PaginationParams, 'current' | 'size'>

    interface PaginatedResponse<T = any> {
      records: T[]
      current: number
      size: number
      total: number
    }

    type EnableStatus = '1' | '2'
  }

  namespace Auth {
    interface LoginParams {
      account?: string
      userName?: string
      password: string
      loginType?: string
    }

    interface RegisterParams {
      account: string
      password: string
      code: string
    }

    interface LoginUser {
      id: number
      account?: string
      name: string
      avatar?: string
      roles?: string[]
      permissions?: string[]
    }

    interface LoginResponse {
      token: string
      refreshToken?: string
      user: LoginUser
    }

    interface UserInfo {
      buttons: string[]
      roles: string[]
      userId: number
      userName: string
      email?: string
      avatar?: string
    }
  }

  namespace Bigo {
    interface StudyNodeImage { url: string; width: number; height: number }
    interface StudyNode {
      id: string
      parentId: string
      title: string
      kind: 'topic' | 'task' | 'milestone'
      status: 'pending' | 'doing' | 'done' | 'paused'
      progress: number
      startDate: string
      endDate: string
      estimateMinutes: number
      notes: string
      priority: 'low' | 'medium' | 'high'
      collapsed: boolean
      dependsOn: string[]
      color: string
      side: 'auto' | 'left' | 'right'
      offsetX?: number
      offsetY?: number
      link: string
      image?: StudyNodeImage
    }
    interface StudyDocument {
      version: 1
      title: string
      kind: 'plan' | 'mindmap' | 'review'
      startDate: string
      endDate: string
      dailyMinutes: number
      rootId: string
      nodes: StudyNode[]
    }
    interface StudyPlan {
      id: number
      title: string
      kind: 'plan' | 'mindmap' | 'review'
      startDate: string
      endDate: string
      revision: number
      taskCount: number
      doneCount: number
      progress: number
      updatedAt: string
      document?: StudyDocument
    }
    interface SaveHomeCountdownPayload {
      enabled: boolean
      title: string
      targetDate: string
      quotes: string[]
    }

    interface HomeCountdown extends SaveHomeCountdownPayload {
      configured: boolean
      timeZone: string
    }
    type QuestionType = 'single' | 'multi' | 'judge' | 'blank' | 'open' | string
    type WrongBookQuestionType = 'single' | 'multi' | 'judge' | 'blank' | 'open'

    interface BankItem {
      id: number
      name: string
      subjectId?: number
      subjectName?: string
      categoryId?: number
      categoryName?: string
      description?: string
      coverUrl?: string
      tags?: string[]
      progress: number
      studiedCount: number
      totalCount: number
      isPublic?: boolean
      isOwner?: boolean
      updatedAt?: string
    }

    interface QuestionItem {
      id: number
      title: string
      type: QuestionType
      chapter?: string
      options?: string[]
      answer?: string
      analysis?: string
      aiExplanation?: string
      note?: QuestionNote
      subQuestions?: OpenSubQuestion[]
      completed?: boolean
      correct?: boolean
      inWrongBook?: boolean
    }

    interface QuestionSearchItem extends QuestionItem {
      bankId: number
      bankName: string
      subjectName?: string
      categoryName?: string
    }

    interface QuestionSearchPage {
      records: QuestionSearchItem[]
      current: number
      size: number
      total: number
      keyword: string
    }

    interface QuestionNote {
      id?: number
      bankId: number
      questionId: number
      questionTitle?: string
      questionType?: string
      chapter?: string
      content: string
      updatedAt?: string
    }

    interface OpenSubQuestion {
      id: string
      title: string
      answer?: string
      analysis?: string
    }

    interface BankDetail {
      id: number
      name: string
      subjectId?: number
      subjectName?: string
      categoryId?: number
      categoryName?: string
      description?: string
      progress: number
      studiedCount: number
      totalCount: number
      isPublic?: boolean
      isOwner?: boolean
      tags?: string[]
      questions: QuestionItem[]
    }

    interface PracticeOverview {
      bankId: number
      bankName: string
      progress: number
      studiedCount: number
      totalCount: number
      remainingCount: number
      nextQuestion?: QuestionItem
    }

    interface PracticeSubmitPayload {
      correct?: boolean
      selectedOption?: string
      userAnswer?: string
      durationSeconds?: number
      gradingMethod?: 'ai' | 'manual'
      manualCorrect?: boolean
    }

    interface SubmitResult {
      questionId: number
      completed: boolean
      correct: boolean
      selectedOption?: string
      correctAnswer?: string
      analysis?: string
      aiScore?: number
      aiFeedback?: string
      gradingMethod?: 'automatic' | 'ai' | 'manual'
      inWrongBook: boolean
      bankProgress: number
      bankStudiedCount: number
      bankTotalCount: number
      questionsToday?: number
      defeatRate?: number
      userAccuracyRate?: number
      userTotalQuestions?: number
      record?: QuestionAnswerRecord
    }

    interface QuestionAnswerRecord {
      id: number
      questionId: number
      userAnswer: string
      correct: boolean
      correctAnswer?: string
      aiScore?: number
      aiFeedback?: string
      gradingMethod?: 'automatic' | 'ai' | 'manual'
      durationSeconds: number
      answeredAt: string
    }

    interface WrongBookStatus {
      questionId: number
      inWrongBook: boolean
      wrongBookId: number
      wrongBookName: string
      completed: boolean
      correct: boolean
      selectedOption: string
      correctAnswer: string
      record?: QuestionAnswerRecord
    }

    interface WrongBook {
      id: number
      name: string
      description: string
      isDefault: boolean
      isImportDefault: boolean
      reminderEnabled: boolean
      reminderDays: number[]
      emailEnabled: boolean
      reminderEmail: string
      itemCount: number
      dueCount: number
      masteredCount: number
    }

    interface SaveWrongBookRequest {
      name: string
      description: string
      reminderEnabled: boolean
      reminderDays: number[]
      emailEnabled: boolean
      reminderEmail: string
    }

    interface WrongBookItem {
      id: number
      wrongBookId: number
      bankId?: number
      questionId?: number
      bankName: string
      sourceType: 'automatic' | 'manual' | 'ai'
      title: string
      type: string
      chapter: string
      options: string[]
      answer: string
      analysis: string
      imageUrls: string[]
      hasOriginalImages: boolean
      useOriginalImage: boolean
      reviewStage: number
      nextReviewAt: string
      lastReviewedAt: string
      lastResult?: boolean
      mastered: boolean
      reminderDue: boolean
      reminderPending: boolean
    }

    interface UpdateWrongBookItemRequest {
      title: string
      type: 'single' | 'multi' | 'judge' | 'blank' | 'open'
      chapter: string
      options: string[]
      answer: string
      analysis: string
      useOriginalImage: boolean
    }

    interface WrongBookAIMessage {
      id: number
      role: 'user' | 'assistant'
      content: string
      imageUrls: string[]
      createdAt: string
    }

    interface WrongBookAIAddResult {
      reply: string
      createdItems: WrongBookItem[]
    }

    interface LearningDriveFile {
      id: number
      originalName: string
      contentType: string
      sizeBytes: number
      createdAt: string
    }

    interface LearningDrive {
      files: LearningDriveFile[]
      usedBytes: number
      quotaBytes: number
      maxFileBytes: number
      unlimited: boolean
    }

    interface DailyNote {
      id: number
      noteDate: string
      title: string
      content: string
      createdAt: string
      updatedAt: string
    }

    interface SaveDailyNotePayload {
      noteDate: string
      title: string
      content: string
    }

    type TodoPriority = 'low' | 'medium' | 'high'
    type TodoStatus = 'pending' | 'completed' | 'cancelled'

    interface TodoItem {
      id: number
      title: string
      description: string
      dueAt: string | null
      priority: TodoPriority
      status: TodoStatus
      reminderEnabled: boolean
      reminderAt: string | null
      reminderEmail: string
      remindedAt: string | null
      completedAt: string | null
      createdAt: string
      updatedAt: string
    }

    interface SaveTodoPayload {
      title: string
      description: string
      dueAt: string | null
      priority: TodoPriority
      reminderEnabled: boolean
      reminderAt: string | null
      reminderEmail: string
    }

    type DailyQuestionStrategy = 'balanced' | 'unanswered_first' | 'wrong_first' | 'random'
    type DailyQuestionAssignmentStatus = 'pending' | 'completed' | 'skipped'

    interface DailyQuestionConfig {
      enabled: boolean
      bankIds: number[]
      questionTypes: QuestionType[]
      chapters: string[]
      strategy: DailyQuestionStrategy
      questionCount: number
      weekdays: number[]
      avoidRepeatDays: number
      effectiveDate: string
    }

    type SaveDailyQuestionConfigPayload = Omit<DailyQuestionConfig, 'effectiveDate'>

    interface DailyQuestionAssignment {
      id: number
      date: string
      bankId: number
      bankName: string
      questionIds: number[]
      questions: QuestionItem[]
      status: DailyQuestionAssignmentStatus
      completedQuestionIds: number[]
      totalCount: number
      completedCount: number
      createdAt: string
      updatedAt: string
    }

    interface DailyQuestionToday {
      configured: boolean
      scheduled: boolean
      config: DailyQuestionConfig | null
      assignment: DailyQuestionAssignment | null
    }

    interface DailyQuestionHistoryPage {
      list: DailyQuestionAssignment[]
      total: number
      page: number
      pageSize: number
    }

    interface DriveSetting {
      maxFileSizeMb: number
      userQuotaMb: number
      source: 'default' | 'database'
    }

    interface SaveDriveSettingPayload {
      maxFileSizeMb: number
      userQuotaMb: number
    }

    interface TranslationResult {
      sourceText: string
      sourceLanguage: string
      targetLanguage: string
      translations: string[]
      phonetic: string
      usPhonetic: string
      ukPhonetic: string
      explains: string[]
      provider: 'youdao'
      providerAttribution: string
    }

    interface TranslationSetting {
      enabled: boolean
      provider: 'youdao'
      appKey: string
      apiSecretConfigured: boolean
      source: 'default' | 'database'
    }

    interface SaveTranslationSettingPayload {
      enabled: boolean
      provider: 'youdao'
      appKey: string
      apiSecret: string
      clearApiSecret: boolean
    }

    interface ShortcutBinding {
      action: string
      label: string
      description: string
      shortcut: string
      defaultShortcut: string
      source: 'default' | 'database'
    }

    interface ShortcutSettings {
      bindings: ShortcutBinding[]
    }

    interface SaveShortcutSettingsPayload {
      bindings: Array<Pick<ShortcutBinding, 'action' | 'shortcut'>>
    }

    interface AIProviderSetting {
      model: string
      baseUrl: string
      proxyUrl: string
      apiKeyConfigured: boolean
      maskedApiKey: string
    }

    interface AIProfile extends AIProviderSetting {
      id: number
      name: string
      source: 'environment' | 'database'
      editable: boolean
    }

    interface AISetting {
      chat: AIProviderSetting
      multimodal: AIProviderSetting
      source: 'environment' | 'database'
      profiles: AIProfile[]
      chatProfileId: number
      multimodalProfileId: number
    }

    interface SaveAIProviderSettingPayload {
      model: string
      baseUrl: string
      proxyUrl: string
      apiKey: string
      clearApiKey: boolean
    }

    interface SaveAIProfilePayload extends SaveAIProviderSettingPayload {
      name: string
    }

    interface TestAIProfilePayload extends SaveAIProviderSettingPayload {
      profileId: number
    }

    interface AIProfileTestResult {
      message: string
      latencyMs: number
      responsePreview: string
    }

    interface SaveAIUsageSettingPayload {
      chatProfileId: number
      multimodalProfileId: number
    }

    interface EmailSetting {
      enabled: boolean
      smtpHost: string
      smtpPort: number
      username: string
      fromName: string
      fromAddress: string
      useTls: boolean
      passwordConfigured: boolean
      source: 'environment' | 'database'
      backupEnabled: boolean
      backupRecipient: string
    }

    interface SaveEmailSettingPayload {
      enabled: boolean
      smtpHost: string
      smtpPort: number
      username: string
      password: string
      clearPassword: boolean
      fromName: string
      fromAddress: string
      useTls: boolean
      backupEnabled: boolean
      backupRecipient: string
    }

    interface DataBackupRun {
      id: number
      backupDate: string
      recipient: string
      status: 'running' | 'success' | 'warning' | 'failed'
      filename: string
      fileSize: number
      errorMessage: string
      manual: boolean
      createdAt: string
      completedAt: string
      downloadable: boolean
    }

    interface ImportResult {
      detectedCount: number
      importedCount: number
      failedCount: number
      failureReasons?: string[]
    }

    interface AIImportQuestionDraft {
      tempId: string
      title: string
      type: QuestionType
      chapter?: string
      options?: string[]
      answer?: string
      analysis?: string
      subQuestions?: OpenSubQuestion[]
      useOriginalImage?: boolean
      imageRegions?: AIQuestionImageRegion[]
    }

    interface AIQuestionImageRegion {
      imageIndex: number
      x: number
      y: number
      width: number
      height: number
    }

    interface AIQuestionParseResult {
      questions: AIImportQuestionDraft[]
      rawText?: string
      warnings?: string[]
    }

    interface UploadImageResult {
      url: string
      key: string
      filename: string
    }

    interface PaperQuestionScore {
      questionId: number
      score: number
    }

    interface PaperGradeSummary {
      gradeId: number
      earnedScore: number
      totalScore: number
      percentage: number
      gradedAt: string
    }

    interface PaperExam {
      id: number
      paperCode: string
      bankId: number
      sourceType: 'bank' | 'wrong_book'
      sourceId: number
      title: string
      questionCount: number
      totalScore: number
      hasConfiguredScores: boolean
      gradeCount: number
      createdAt: string
      latestGrade?: PaperGradeSummary
    }

    interface PaperExamPage {
      list: PaperExam[]
      total: number
      pendingCount: number
      gradedCount: number
      page: number
      pageSize: number
    }

    interface PaperLocator {
      paper: PaperExam
      bankId: number
      sourceType: 'bank' | 'wrong_book'
      sourceId: number
    }

    interface ManualPaperQuestion extends Omit<QuestionItem, 'correct'> {
      index: number
      maxScore: number
      correct: boolean | null
    }

    interface ManualPaperGradeForm {
      paperId: number
      baseGradeId: number
      hasConfiguredScores: boolean
      totalScore: number
      questions: ManualPaperQuestion[]
    }

    interface ManualPaperGradePayload {
      baseGradeId: number
      requestKey: string
      items: { questionId: number; correct: boolean }[]
    }

    interface PaperGradeQuestion {
      questionId: number
      index: number
      type: QuestionType
      title: string
      recognizedAnswer: string
      correctAnswer: string
      awardedScore: number
      maxScore: number
      correct: boolean
      confidence: number
      feedback: string
      appliedRules: AppliedGradingRule[]
    }

    interface AppliedGradingRule {
      id: number
      name: string
      builtIn: boolean
      priority: number
    }

    interface GradingRule {
      id: number
      name: string
      description?: string
      subjectPattern?: string
      bankPattern?: string
      questionType: QuestionType | 'any'
      questionPattern?: string
      minFullScore: number
      maxFullScore: number
      priority: number
      instruction: string
      enabled: boolean
      builtIn: boolean
      createdAt: string
      updatedAt: string
    }

    interface SaveGradingRulePayload {
      name: string
      description?: string
      subjectPattern?: string
      bankPattern?: string
      questionType: QuestionType | 'any'
      questionPattern?: string
      minFullScore: number
      maxFullScore: number
      priority: number
      instruction: string
      enabled: boolean
    }

    interface PaperGradeResult {
      gradeId: number
      gradingMethod?: 'manual'
      paperId: number
      paperCode: string
      scoringMode: 'configured' | 'percentage'
      hasConfiguredScores: boolean
      earnedScore: number
      totalScore: number
      percentage: number
      summary: string
      items: PaperGradeQuestion[]
      gradedAt: string
    }

    interface PaperGradeImage {
      id: number
      pageIndex: number
      originalName: string
      contentType: string
      sizeBytes: number
    }

    interface PaperGradeTask {
      id: number
      paperId: number
      paperCode: string
      paperTitle: string
      status: 'queued' | 'running' | 'succeeded' | 'failed'
      gradeId: number
      imageCount: number
      errorMessage: string
      createdAt: string
      startedAt?: string
      finishedAt?: string
      images?: PaperGradeImage[]
    }

    interface PaperGradeTaskPage {
      list: PaperGradeTask[]
      total: number
      activeCount: number
      page: number
      pageSize: number
    }

    interface PaperGradeRecord {
      gradeId: number
      gradingMethod?: 'manual'
      paperId: number
      paperCode: string
      paperTitle: string
      bankId: number
      sourceType: 'bank' | 'wrong_book'
      sourceId: number
      earnedScore: number
      totalScore: number
      percentage: number
      summary: string
      imageCount: number
      questionCount: number
      gradedAt: string
    }

    interface PaperGradeHistoryPage {
      list: PaperGradeRecord[]
      total: number
      page: number
      pageSize: number
    }

    interface PaperGradeDetail extends PaperGradeResult {
      paperTitle: string
      bankId: number
      sourceType: 'bank' | 'wrong_book'
      sourceId: number
      images: PaperGradeImage[]
    }

    interface QuestionAIExplanation {
      questionId: number
      content: string
      cached: boolean
    }

    interface FillMissingAnswersResult {
      missingCount: number
      processedCount: number
      filledCount: number
      failedCount: number
      remainingCount: number
      failureReasons?: string[]
    }

    interface HomeStats {
      defeatRate: number
      questionsToday: number
      studyHoursToday: number
      studySecondsToday: number
      recentBank?: {
        id: number
        name: string
        progress: number
      }
    }

    interface StudyTime {
      studySecondsToday: number
      studyHoursToday: number
    }

    interface Profile {
      userId: number
      name: string
      avatarUrl?: string
      level?: number
      studyDays?: number
      points?: number
      title?: string
      totalQuestions?: number
      accuracyRate?: number
      weeklyGrowth?: number
      badges?: Array<{ name: string; icon?: string; obtainedAt?: string }>
    }

    interface StatsAnalysis {
      totalQuestions: number
      weeklyIncreasePercent: number
      accuracyRate: number
      totalHours: number
      focusLevel: string
      radarChart?: Array<{ name: string; value: number }>
      analysisTags?: Array<{ name: string; value?: string }>
      aiRecommendation?: { title?: string; content?: string }
    }

    interface AiChatRequest {
      message: string
      imageUrl?: string
      contextBankId?: number
      sessionId?: number
      context?: string
    }

    interface AiChatResponse {
      sessionId: number
      title: string
      scopeType: 'bank' | 'daily'
      scopeKey: string
      reply?: string
      content?: string
      messageId?: string
      insight?: {
        title?: string
        content?: string
        tags?: string[]
      }
      suggestedQuestions?: string[]
    }

    interface AiChatMessage {
      id: number
      role: string
      content: string
      imageUrl?: string
      createdAt: string
    }

    interface AiChatSession {
      sessionId: number
      title: string
      scopeType: 'bank' | 'daily' | ''
      scopeKey: string
      contextBankId?: number
      messages: AiChatMessage[]
      updatedAt: string
    }

    interface AiHistory {
      sessions: AiChatSession[]
      total: number
    }
  }

  namespace SystemManage {
    type UserList = Api.Common.PaginatedResponse<UserListItem>

    interface UserListItem {
      id: number
      avatar: string
      status: string
      userName: string
      userGender: string
      nickName: string
      userPhone: string
      userEmail: string
      userRoles: string[]
      createBy: string
      createTime: string
      updateBy: string
      updateTime: string
    }

    type UserSearchParams = Partial<
      Pick<UserListItem, 'id' | 'userName' | 'userGender' | 'userPhone' | 'userEmail' | 'status'> &
        Api.Common.CommonSearchParams
    >

    type RoleList = Api.Common.PaginatedResponse<RoleListItem>

    interface RoleListItem {
      roleId: number
      roleName: string
      roleCode: string
      description: string
      enabled: boolean
      createTime: string
    }

    type RoleSearchParams = Partial<
      Pick<RoleListItem, 'roleId' | 'roleName' | 'roleCode' | 'description' | 'enabled'> &
        Api.Common.CommonSearchParams & {
          startTime: string | null
          endTime: string | null
        }
    >
  }
}
