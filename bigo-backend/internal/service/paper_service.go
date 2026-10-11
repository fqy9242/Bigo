package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"mime/multipart"
	"strings"
	"time"

	"gorm.io/gorm"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

type paperAnswerUpload struct {
	Filename    string
	ContentType string
	Data        []byte
	PageIndex   int
}

const (
	maxPaperQuestionScore = 1000
	maxPaperTotalScore    = 10000
	paperSourceBank       = "bank"
	paperSourceWrongBook  = "wrong_book"
)

type paperBuildOptions struct {
	IncludeAnswerSheet   bool
	IncludeInlineAnswers bool
	PaperCode            string
	QuestionScores       map[int64]float64
	TotalScore           float64
	HasConfiguredScores  bool
}

func resolvePaperQuestionScores(
	questions []dto.BankQuestionVO,
	typeScores map[string]float64,
	questionScores []dto.PaperQuestionScoreRequest,
) (map[int64]float64, float64, bool, error) {
	normalizedTypeScores := make(map[string]float64, len(typeScores))
	for rawType, score := range typeScores {
		questionType := strings.ToLower(strings.TrimSpace(rawType))
		if !isKnownPaperQuestionType(questionType) {
			return nil, 0, false, fmt.Errorf("不支持的题型分值: %s", rawType)
		}
		normalized, err := normalizePaperScore(score)
		if err != nil {
			return nil, 0, false, fmt.Errorf("%s分值无效: %w", questionTypeLabel(questionType), err)
		}
		if normalized > 0 {
			normalizedTypeScores[questionType] = normalized
		}
	}

	questionByID := make(map[int64]dto.BankQuestionVO, len(questions))
	for _, question := range questions {
		questionByID[question.ID] = question
	}
	overrides := make(map[int64]float64, len(questionScores))
	for _, item := range questionScores {
		if _, ok := questionByID[item.QuestionID]; !ok {
			return nil, 0, false, fmt.Errorf("单题分值对应的题目 %d 不在本次试卷中", item.QuestionID)
		}
		normalized, err := normalizePaperScore(item.Score)
		if err != nil {
			return nil, 0, false, fmt.Errorf("题目 %d 的分值无效: %w", item.QuestionID, err)
		}
		if normalized > 0 {
			overrides[item.QuestionID] = normalized
		}
	}

	result := make(map[int64]float64, len(questions))
	total := 0.0
	for _, question := range questions {
		score := normalizedTypeScores[normalizeQuestionType(question.Type)]
		if override, ok := overrides[question.ID]; ok {
			score = override
		}
		if score <= 0 {
			continue
		}
		result[question.ID] = score
		total += score
		if total > maxPaperTotalScore {
			return nil, 0, false, fmt.Errorf("试卷总分不能超过 %d 分", maxPaperTotalScore)
		}
	}
	total = roundPaperScore(total)
	return result, total, len(result) > 0, nil
}

func normalizePaperScore(score float64) (float64, error) {
	if math.IsNaN(score) || math.IsInf(score, 0) || score < 0 {
		return 0, errors.New("分值不能为负数或非数字")
	}
	if score > maxPaperQuestionScore {
		return 0, fmt.Errorf("单题分值不能超过 %d 分", maxPaperQuestionScore)
	}
	return roundPaperScore(score), nil
}

func roundPaperScore(score float64) float64 {
	return math.Round(score*100) / 100
}

func isKnownPaperQuestionType(questionType string) bool {
	switch questionType {
	case "single", "multi", "judge", "blank", "open":
		return true
	default:
		return false
	}
}

func generatePaperCode() (string, error) {
	buffer := make([]byte, 8)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return "BG" + strings.ToUpper(hex.EncodeToString(buffer)), nil
}

func paperExportFilename(baseName, paperCode string, generatedAt time.Time) string {
	base := sanitizeASCIIFilename(strings.TrimSuffix(strings.TrimSpace(baseName), ".pdf"))
	if base == "" {
		base = "paper"
	}
	parts := []string{base, generatedAt.Format("20060102-150405")}
	if code := sanitizeASCIIFilename(paperCode); code != "" {
		parts = append(parts, code)
	}
	return strings.Join(parts, "-") + ".pdf"
}

func persistPaperExam(
	userID int64,
	bankID int64,
	title string,
	paperCode string,
	questionIDs []int64,
	questions []dto.BankQuestionVO,
	scores map[int64]float64,
	totalScore float64,
	hasConfiguredScores bool,
) error {
	_, err := createPaperExam(
		userID,
		bankID,
		paperSourceBank,
		bankID,
		title,
		paperCode,
		questionIDs,
		questions,
		scores,
		totalScore,
		hasConfiguredScores,
	)
	return err
}

func createPaperExam(
	userID int64,
	bankID int64,
	sourceType string,
	sourceID int64,
	title string,
	paperCode string,
	questionIDs []int64,
	questions []dto.BankQuestionVO,
	scores map[int64]float64,
	totalScore float64,
	hasConfiguredScores bool,
) (*model.PaperExam, error) {
	questionIDsJSON, err := json.Marshal(questionIDs)
	if err != nil {
		return nil, err
	}
	questionsJSON, err := json.Marshal(questions)
	if err != nil {
		return nil, err
	}
	scoresJSON, err := json.Marshal(scores)
	if err != nil {
		return nil, err
	}

	paper := model.PaperExam{
		PaperCode:           paperCode,
		UserID:              userID,
		BankID:              bankID,
		SourceType:          sourceType,
		SourceID:            sourceID,
		Title:               title,
		QuestionIDsJSON:     string(questionIDsJSON),
		QuestionsJSON:       string(questionsJSON),
		QuestionScoresJSON:  string(scoresJSON),
		TotalScore:          totalScore,
		HasConfiguredScores: hasConfiguredScores,
	}
	if err := repository.DB.Create(&paper).Error; err != nil {
		return nil, err
	}
	return &paper, nil
}

func (s *BankService) ListExportedPapers(userID int64, bankID int64) ([]dto.PaperExamVO, error) {
	if _, err := s.ensureBankReadable(userID, bankID); err != nil {
		return nil, err
	}

	var papers []model.PaperExam
	if err := repository.DB.
		Where("user_id = ? AND bank_id = ?", userID, bankID).
		Order("created_at desc").
		Limit(50).
		Find(&papers).Error; err != nil {
		return nil, err
	}
	return buildPaperExamVOs(userID, papers)
}

func (s *BankService) LocateExportedPaper(userID int64, rawPaperCode string) (*dto.PaperLocatorVO, error) {
	paperCode := strings.ToUpper(strings.TrimSpace(rawPaperCode))
	if !strings.HasPrefix(paperCode, "BG") || len(paperCode) > 32 {
		return nil, errors.New("试卷条形码无效")
	}

	var paper model.PaperExam
	if err := repository.DB.
		Where("user_id = ? AND paper_code = ?", userID, paperCode).
		First(&paper).Error; err != nil {
		return nil, errors.New("当前账号下未找到该条形码对应的试卷")
	}
	items, err := buildPaperExamVOs(userID, []model.PaperExam{paper})
	if err != nil {
		return nil, err
	}
	if len(items) != 1 {
		return nil, errors.New("试卷记录异常")
	}
	return &dto.PaperLocatorVO{
		Paper:      items[0],
		BankID:     paper.BankID,
		SourceType: paper.SourceType,
		SourceID:   paper.SourceID,
	}, nil
}

func buildPaperExamVOs(userID int64, papers []model.PaperExam) ([]dto.PaperExamVO, error) {
	paperIDs := make([]int64, 0, len(papers))
	for _, paper := range papers {
		paperIDs = append(paperIDs, paper.ID)
	}
	latestGrades := make(map[int64]model.PaperGrade, len(paperIDs))
	gradeCounts := make(map[int64]int, len(paperIDs))
	if len(paperIDs) > 0 {
		var grades []model.PaperGrade
		if err := repository.DB.
			Where("user_id = ? AND paper_id IN ?", userID, paperIDs).
			Order("created_at desc").
			Find(&grades).Error; err != nil {
			return nil, err
		}
		for _, grade := range grades {
			gradeCounts[grade.PaperID]++
			if _, ok := latestGrades[grade.PaperID]; !ok {
				latestGrades[grade.PaperID] = grade
			}
		}
	}

	result := make([]dto.PaperExamVO, 0, len(papers))
	for _, paper := range papers {
		questionIDs := make([]int64, 0)
		_ = json.Unmarshal([]byte(paper.QuestionIDsJSON), &questionIDs)
		item := dto.PaperExamVO{
			ID:                  paper.ID,
			PaperCode:           paper.PaperCode,
			BankID:              paper.BankID,
			SourceType:          paper.SourceType,
			SourceID:            paper.SourceID,
			Title:               paper.Title,
			QuestionCount:       len(questionIDs),
			TotalScore:          roundPaperScore(paper.TotalScore),
			HasConfiguredScores: paper.HasConfiguredScores,
			GradeCount:          gradeCounts[paper.ID],
			CreatedAt:           paper.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		if grade, ok := latestGrades[paper.ID]; ok {
			item.LatestGrade = &dto.PaperGradeSummaryVO{
				GradeID:     grade.ID,
				EarnedScore: roundPaperScore(grade.EarnedScore),
				TotalScore:  roundPaperScore(grade.TotalScore),
				Percentage:  roundPaperScore(grade.Percentage),
				GradedAt:    grade.CreatedAt.Format("2006-01-02 15:04:05"),
			}
		}
		result = append(result, item)
	}
	return result, nil
}

func (s *BankService) GradePaperImages(
	ctx context.Context,
	userID int64,
	bankID int64,
	paperID int64,
	confirmExternalAI bool,
	imageHeaders []*multipart.FileHeader,
) (*dto.PaperGradeResultVO, error) {
	if !confirmExternalAI {
		return nil, errors.New("请先确认允许将答卷图片发送到当前配置的外部 AI 服务")
	}
	if _, err := s.ensureBankReadable(userID, bankID); err != nil {
		return nil, err
	}

	var paper model.PaperExam
	if err := repository.DB.
		Where("id = ? AND user_id = ? AND bank_id = ?", paperID, userID, bankID).
		First(&paper).Error; err != nil {
		return nil, errors.New("试卷不存在或无权限")
	}
	task, err := DefaultPaperGradeTaskService.Submit(userID, paper.ID, confirmExternalAI, imageHeaders, "")
	if err != nil {
		return nil, err
	}
	return DefaultPaperGradeTaskService.Wait(ctx, userID, task.ID)
}

func gradeStoredPaperImages(
	ctx context.Context,
	userID int64,
	gradeBankID int64,
	paper model.PaperExam,
	gradingRules []model.GradingRule,
	subjectName string,
	bankName string,
	imageHeaders []*multipart.FileHeader,
) (*dto.PaperGradeResultVO, error) {
	startedAt := time.Now()
	imageParts, enhancedImageParts, answerUploads, err := readPaperAnswerImages(imageHeaders)
	if err != nil {
		return nil, err
	}
	preparedAt := time.Now()
	return gradePreparedPaperImages(
		ctx,
		userID,
		gradeBankID,
		paper,
		gradingRules,
		subjectName,
		bankName,
		imageParts,
		enhancedImageParts,
		answerUploads,
		startedAt,
		preparedAt,
	)
}

func gradePreparedPaperImages(
	ctx context.Context,
	userID int64,
	gradeBankID int64,
	paper model.PaperExam,
	gradingRules []model.GradingRule,
	subjectName string,
	bankName string,
	imageParts []aiImportFilePart,
	enhancedImageParts []aiImportFilePart,
	answerUploads []paperAnswerUpload,
	startedAt time.Time,
	preparedAt time.Time,
) (*dto.PaperGradeResultVO, error) {
	return gradePreparedPaperImagesWithOptions(ctx, userID, gradeBankID, paper, gradingRules, subjectName, bankName,
		imageParts, enhancedImageParts, answerUploads, startedAt, preparedAt, paperGradePersistenceOptions{})
}

type paperGradePersistenceOptions struct {
	TaskID             *int64
	Images             []model.PaperGradeImage
	ReviewBook         *model.WrongBook
	PreviousResultJSON *string
}

func gradePreparedPaperImagesWithOptions(
	ctx context.Context, userID, gradeBankID int64, paper model.PaperExam, gradingRules []model.GradingRule,
	subjectName, bankName string, imageParts, enhancedImageParts []aiImportFilePart, answerUploads []paperAnswerUpload,
	startedAt, preparedAt time.Time, persistence paperGradePersistenceOptions,
) (*dto.PaperGradeResultVO, error) {
	questions, scores, totalScore, hasConfiguredScores, err := decodePaperExam(paper)
	if err != nil {
		return nil, err
	}
	if len(questions) == 0 {
		return nil, errors.New("试卷中没有可阅卷题目")
	}
	if !hasConfiguredScores || totalScore <= 0 {
		scores = buildPercentagePaperScores(questions)
		totalScore = 100
		hasConfiguredScores = false
	}
	aiQuestions := make([]aiPaperQuestion, 0, len(questions))
	for index, question := range questions {
		aiQuestion := aiPaperQuestion{
			ID:              question.ID,
			Index:           index + 1,
			Type:            normalizeQuestionType(question.Type),
			Title:           question.Title,
			Options:         cleanOptionList(question.Options),
			ReferenceAnswer: question.Answer,
			Analysis:        question.Analysis,
			SubQuestions:    question.SubQuestions,
			MaxScore:        scores[question.ID],
		}
		aiQuestion.GradingRules = matchGradingRules(gradingRules, gradingRuleContext{
			SubjectName:  subjectName,
			BankName:     bankName,
			QuestionType: aiQuestion.Type,
			QuestionText: gradingRuleQuestionText(question),
			MaxScore:     aiQuestion.MaxScore,
		})
		aiQuestions = append(aiQuestions, aiQuestion)
	}
	storedImages := persistence.Images
	if persistence.TaskID == nil {
		storedImages, err = uploadPaperGradeImages(userID, answerUploads)
		if err != nil {
			return nil, err
		}
	}
	storedAt := time.Now()
	committed := false
	defer func() {
		if !committed && persistence.TaskID == nil {
			deleteStoredPaperGradeImages(storedImages)
		}
	}()

	payload, err := DefaultAiService.GradePaperImages(ctx, aiQuestions, imageParts, enhancedImageParts)
	if err != nil {
		log.Printf(
			"paper grade failed user_id=%d paper_id=%d pages=%d prepare=%s storage=%s ai=%s error=%v",
			userID,
			paper.ID,
			len(answerUploads),
			preparedAt.Sub(startedAt).Round(time.Millisecond),
			storedAt.Sub(preparedAt).Round(time.Millisecond),
			time.Since(storedAt).Round(time.Millisecond),
			err,
		)
		return nil, paperGradeAIError(err)
	}
	aiCompletedAt := time.Now()
	items, earnedScore := normalizePaperGradeItems(aiQuestions, payload.Items)
	percentage := 0.0
	if totalScore > 0 {
		percentage = roundPaperScore(earnedScore / totalScore * 100)
	}
	summary := truncateRunes(payload.Summary, 1000)
	if summary == "" {
		summary = buildPaperGradeSummary(items, percentage)
	}

	result := &dto.PaperGradeResultVO{
		PaperID:             paper.ID,
		PaperCode:           paper.PaperCode,
		ScoringMode:         "configured",
		HasConfiguredScores: hasConfiguredScores,
		EarnedScore:         earnedScore,
		TotalScore:          roundPaperScore(totalScore),
		Percentage:          percentage,
		Summary:             summary,
		Items:               items,
		GradedAt:            time.Now().Format("2006-01-02 15:04:05"),
	}
	if !hasConfiguredScores {
		result.ScoringMode = "percentage"
	}
	grade := model.PaperGrade{
		TaskID:      persistence.TaskID,
		PaperID:     paper.ID,
		UserID:      userID,
		BankID:      gradeBankID,
		EarnedScore: result.EarnedScore,
		TotalScore:  result.TotalScore,
		Percentage:  result.Percentage,
		Summary:     result.Summary,
		ResultJSON:  "{}",
	}
	if err := repository.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&grade).Error; err != nil {
			return err
		}
		for index := range storedImages {
			storedImages[index].GradeID = grade.ID
		}
		if len(storedImages) > 0 {
			if err := tx.Create(&storedImages).Error; err != nil {
				return err
			}
		}
		result.GradeID = grade.ID
		result.GradedAt = grade.CreatedAt.Format("2006-01-02 15:04:05")
		resultJSON, err := json.Marshal(result)
		if err != nil {
			return err
		}
		if err := tx.Model(&grade).UpdateColumn("result_json", string(resultJSON)).Error; err != nil {
			return err
		}
		if persistence.ReviewBook != nil {
			reviewItems := result.Items
			if persistence.PreviousResultJSON != nil {
				reviewItems = changedReliablePaperGradeItems(*persistence.PreviousResultJSON, reviewItems)
			}
			if err := applyPaperGradeToReviewScheduleTx(tx, *persistence.ReviewBook, reviewItems, time.Now()); err != nil {
				return err
			}
		}
		if persistence.TaskID != nil {
			completed := tx.Model(&model.PaperGradeTask{}).
				Where("id = ? AND user_id = ? AND status = ?", *persistence.TaskID, userID, gradeTaskRunning).
				Updates(map[string]interface{}{"status": gradeTaskSucceeded, "grade_id": grade.ID,
					"finished_at": time.Now(), "error_message": ""})
			if completed.Error != nil {
				return completed.Error
			}
			if completed.RowsAffected != 1 {
				return errors.New("阅卷任务状态已改变，未保存重复评分")
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	committed = true
	log.Printf(
		"paper grade completed user_id=%d paper_id=%d grade_id=%d pages=%d prepare=%s storage=%s ai=%s total=%s",
		userID,
		paper.ID,
		grade.ID,
		len(answerUploads),
		preparedAt.Sub(startedAt).Round(time.Millisecond),
		storedAt.Sub(preparedAt).Round(time.Millisecond),
		aiCompletedAt.Sub(storedAt).Round(time.Millisecond),
		time.Since(startedAt).Round(time.Millisecond),
	)
	return result, nil
}

func paperGradeAIError(err error) error {
	if err == nil {
		return nil
	}
	message := strings.ToLower(err.Error())
	if errors.Is(err, context.DeadlineExceeded) || strings.Contains(message, "timeout") || strings.Contains(message, "deadline exceeded") {
		return errors.New("AI 阅卷超时，系统重试后仍未完成；请稍后重试，或减少单次上传页数")
	}
	if strings.Contains(message, "429") || strings.Contains(message, "rate limit") || strings.Contains(message, "too many requests") {
		return errors.New("AI 阅卷服务当前繁忙，系统重试后仍不可用，请稍后再试")
	}
	if strings.Contains(message, "json") || strings.Contains(message, "未找到完整") || strings.Contains(message, "返回内容为空") {
		return errors.New("AI 返回的阅卷结果格式异常，系统重试后仍无法解析，请稍后再试")
	}
	return errors.New("AI 阅卷失败，系统已自动重试，请稍后再试")
}

func readPaperAnswerImages(headers []*multipart.FileHeader) ([]aiImportFilePart, []aiImportFilePart, []paperAnswerUpload, error) {
	if len(headers) == 0 {
		return nil, nil, nil, errors.New("请至少上传一张答卷图片")
	}
	if len(headers) > 8 {
		return nil, nil, nil, errors.New("一次最多上传 8 张答卷图片")
	}

	parts := make([]aiImportFilePart, 0, len(headers))
	enhancedParts := make([]aiImportFilePart, 0, len(headers))
	uploads := make([]paperAnswerUpload, 0, len(headers))
	for index, header := range headers {
		file, err := header.Open()
		if err != nil {
			return nil, nil, nil, err
		}
		data, readErr := io.ReadAll(io.LimitReader(file, maxAIImportFileSize+1))
		closeErr := file.Close()
		if readErr != nil {
			return nil, nil, nil, readErr
		}
		if closeErr != nil {
			return nil, nil, nil, closeErr
		}
		if int64(len(data)) > maxAIImportFileSize {
			return nil, nil, nil, fmt.Errorf("%s 超过 8MB", header.Filename)
		}
		contentType := resolveContentType(header, data)
		if !strings.HasPrefix(contentType, "image/") {
			return nil, nil, nil, fmt.Errorf("%s 不是支持的图片文件", header.Filename)
		}
		filename, filenameErr := normalizeLearningDriveFilename(header.Filename)
		if filenameErr != nil {
			filename = fmt.Sprintf("answer-page-%d", index+1)
		}
		original, enhanced := buildPaperAnswerImageParts(filename, contentType, data)
		parts = append(parts, original)
		enhancedParts = append(enhancedParts, enhanced)
		uploads = append(uploads, paperAnswerUpload{
			Filename:    filename,
			ContentType: contentType,
			Data:        data,
			PageIndex:   index + 1,
		})
	}
	return parts, enhancedParts, uploads, nil
}

func uploadPaperGradeImages(userID int64, uploads []paperAnswerUpload) ([]model.PaperGradeImage, error) {
	images := make([]model.PaperGradeImage, 0, len(uploads))
	for _, upload := range uploads {
		objectKey, err := DefaultStorageService.UploadPrivatePaperGradeImage(
			userID,
			upload.Filename,
			upload.ContentType,
			bytes.NewReader(upload.Data),
			int64(len(upload.Data)),
		)
		if err != nil {
			deleteStoredPaperGradeImages(images)
			return nil, fmt.Errorf("保存第 %d 页答卷失败: %w", upload.PageIndex, err)
		}
		images = append(images, model.PaperGradeImage{
			UserID:       userID,
			PageIndex:    upload.PageIndex,
			OriginalName: upload.Filename,
			ObjectKey:    objectKey,
			ContentType:  upload.ContentType,
			SizeBytes:    int64(len(upload.Data)),
		})
	}
	return images, nil
}

func deleteStoredPaperGradeImages(images []model.PaperGradeImage) {
	for _, image := range images {
		if strings.TrimSpace(image.ObjectKey) != "" {
			_ = DefaultStorageService.DeletePrivateFile(image.ObjectKey)
		}
	}
}

func decodePaperExam(paper model.PaperExam) ([]dto.BankQuestionVO, map[int64]float64, float64, bool, error) {
	var questions []dto.BankQuestionVO
	if err := json.Unmarshal([]byte(paper.QuestionsJSON), &questions); err != nil {
		return nil, nil, 0, false, errors.New("试卷题目快照损坏，无法阅卷")
	}
	scores := make(map[int64]float64)
	if strings.TrimSpace(paper.QuestionScoresJSON) != "" {
		if err := json.Unmarshal([]byte(paper.QuestionScoresJSON), &scores); err != nil {
			return nil, nil, 0, false, errors.New("试卷分值配置损坏，无法阅卷")
		}
	}
	return questions, scores, roundPaperScore(paper.TotalScore), paper.HasConfiguredScores, nil
}

func buildPercentagePaperScores(questions []dto.BankQuestionVO) map[int64]float64 {
	result := make(map[int64]float64, len(questions))
	if len(questions) == 0 {
		return result
	}
	base := math.Floor((100/float64(len(questions)))*100) / 100
	assigned := 0.0
	for index, question := range questions {
		score := base
		if index == len(questions)-1 {
			score = roundPaperScore(100 - assigned)
		}
		result[question.ID] = score
		assigned += score
	}
	return result
}

func paperQuestionsInRenderOrder(questions []dto.BankQuestionVO) []dto.BankQuestionVO {
	sections := buildPaperQuestionSections(questions)
	result := make([]dto.BankQuestionVO, 0, len(questions))
	for _, section := range sections {
		result = append(result, section.Questions...)
	}
	return result
}

func normalizePaperGradeItems(aiQuestions []aiPaperQuestion, aiItems []aiPaperGradeItem) ([]dto.PaperGradeQuestionVO, float64) {
	byQuestionID := make(map[int64]aiPaperGradeItem, len(aiItems))
	for _, item := range aiItems {
		if _, exists := byQuestionID[item.QuestionID]; !exists {
			byQuestionID[item.QuestionID] = item
		}
	}

	result := make([]dto.PaperGradeQuestionVO, 0, len(aiQuestions))
	total := 0.0
	for _, question := range aiQuestions {
		aiItem, recognized := byQuestionID[question.ID]
		awarded := clampPaperScore(aiItem.Score, question.MaxScore)
		correct := aiItem.Correct
		confidence := aiItem.Confidence
		feedback := truncateRunes(aiItem.Feedback, 500)
		if !recognized || strings.TrimSpace(aiItem.RecognizedAnswer) == "" {
			awarded = 0
			correct = false
			if feedback == "" {
				feedback = "AI 未能识别该题作答，请人工核对。"
			}
		}
		if isObjectivePaperQuestion(question.Type) {
			if strings.TrimSpace(stripPaperText(question.ReferenceAnswer)) == "" {
				if recognized && strings.TrimSpace(aiItem.RecognizedAnswer) != "" {
					correct = aiItem.Correct
					if correct {
						awarded = question.MaxScore
					} else {
						awarded = 0
					}
					feedback = missingObjectiveReferenceFeedback(feedback, correct)
				}
			} else if recognized && strings.TrimSpace(aiItem.RecognizedAnswer) != "" && objectiveAnswerKey(aiItem.RecognizedAnswer, question.Type) == "" {
				correct, awarded, confidence = false, 0, 0
				feedback = "未能明确识别学生选择的选项，请人工核对；不会自动修改错题复习进度。"
			} else if recognized && strings.TrimSpace(aiItem.RecognizedAnswer) != "" && objectiveAnswerKey(question.ReferenceAnswer, question.Type) == "" {
				// A textual/cropped reference or an ambiguous recognition is not
				// evidence of a wrong answer. Preserve the AI estimate for review,
				// but never reset a review cycle on this unverified comparison.
				if correct {
					awarded = question.MaxScore
				} else {
					awarded = 0
				}
				confidence = minInt(confidence, 59)
				feedback = "参考答案或识别作答未能明确对应选项字母，当前为 AI 估分，请人工核对；不会自动修改错题复习进度。"
			} else if recognized && strings.TrimSpace(aiItem.RecognizedAnswer) != "" {
				correct = objectivePaperAnswerMatches(aiItem.RecognizedAnswer, question.ReferenceAnswer, question.Type)
				if correct {
					awarded = question.MaxScore
				} else {
					awarded = 0
				}
				feedback = objectivePaperGradeFeedback(
					aiItem.RecognizedAnswer,
					question.ReferenceAnswer,
					aiItem.Confidence,
					question.Type,
				)
			}
		}
		if question.MaxScore <= 0 {
			awarded = 0
		}
		if feedback == "" {
			feedback = "AI 已完成识别和判分。"
		}
		if confidence < 0 {
			confidence = 0
		}
		if confidence > 100 {
			confidence = 100
		}
		item := dto.PaperGradeQuestionVO{
			QuestionID:       question.ID,
			Index:            question.Index,
			Type:             question.Type,
			Title:            truncateRunes(stripPaperText(question.Title), 120),
			RecognizedAnswer: truncateRunes(aiItem.RecognizedAnswer, 2000),
			CorrectAnswer:    truncateRunes(stripPaperText(question.ReferenceAnswer), 1000),
			AwardedScore:     awarded,
			MaxScore:         roundPaperScore(question.MaxScore),
			Correct:          correct,
			Confidence:       confidence,
			Feedback:         feedback,
			AppliedRules:     appliedGradingRuleVOs(question.GradingRules),
		}
		result = append(result, item)
		total += awarded
	}
	return result, roundPaperScore(total)
}

func missingObjectiveReferenceFeedback(aiFeedback string, correct bool) string {
	judgment := "需订正"
	if correct {
		judgment = "正确"
	}
	prefix := "题库未设置参考答案，本题由 AI 独立判断为" + judgment + "，建议人工核对。"
	aiFeedback = strings.TrimSpace(aiFeedback)
	if aiFeedback == "" || strings.Contains(aiFeedback, "参考答案") {
		return prefix
	}
	return truncateRunes(prefix+" "+aiFeedback, 500)
}

func gradingRuleQuestionText(question dto.BankQuestionVO) string {
	var builder strings.Builder
	builder.WriteString(stripPaperText(question.Title))
	builder.WriteString("\n")
	builder.WriteString(stripPaperText(question.Chapter))
	for _, subQuestion := range question.SubQuestions {
		builder.WriteString("\n")
		builder.WriteString(stripPaperText(subQuestion.Title))
	}
	return builder.String()
}

func clampPaperScore(score float64, maxScore float64) float64 {
	if math.IsNaN(score) || math.IsInf(score, 0) || score < 0 {
		return 0
	}
	if score > maxScore {
		score = maxScore
	}
	return roundPaperScore(score)
}

func isObjectivePaperQuestion(questionType string) bool {
	questionType = normalizeQuestionType(questionType)
	return questionType == "single" || questionType == "multi" || questionType == "judge"
}

func objectivePaperGradeFeedback(recognized string, reference string, confidence int, questionType string) string {
	judgment := "判定错误。"
	if objectivePaperAnswerMatches(recognized, reference, questionType) {
		judgment = "判定正确。"
	}
	feedback := fmt.Sprintf(
		"识别作答：%s；参考答案：%s。%s",
		truncateRunes(stripPaperText(recognized), 200),
		truncateRunes(stripPaperText(reference), 200),
		judgment,
	)
	if confidence < 60 {
		feedback += " 识别置信度较低，建议人工核对。"
	}
	return truncateRunes(feedback, 500)
}

func normalizeStoredObjectivePaperFeedback(items []dto.PaperGradeQuestionVO) bool {
	changed := false
	for index := range items {
		item := &items[index]
		if !isObjectivePaperQuestion(item.Type) ||
			strings.TrimSpace(stripPaperText(item.CorrectAnswer)) == "" ||
			strings.TrimSpace(item.RecognizedAnswer) == "" {
			continue
		}
		if objectiveAnswerKey(item.RecognizedAnswer, item.Type) == "" || objectiveAnswerKey(item.CorrectAnswer, item.Type) == "" {
			confidence := minInt(item.Confidence, 59)
			changed = changed || item.Confidence != confidence
			item.Confidence = confidence
			item.Feedback = "参考答案或识别作答未能明确对应选项字母，当前为 AI 估分，请人工核对；不会自动修改错题复习进度。"
			continue
		}
		correct := objectivePaperAnswerMatches(item.RecognizedAnswer, item.CorrectAnswer, item.Type)
		score := 0.0
		if correct {
			score = item.MaxScore
		}
		changed = changed || item.Correct != correct || item.AwardedScore != score
		item.Correct, item.AwardedScore = correct, score
		item.Feedback = objectivePaperGradeFeedback(
			item.RecognizedAnswer,
			item.CorrectAnswer,
			item.Confidence,
			item.Type,
		)
	}
	return changed
}

func buildPaperGradeSummary(items []dto.PaperGradeQuestionVO, percentage float64) string {
	correct := 0
	needsReview := 0
	for _, item := range items {
		if item.Correct {
			correct++
		}
		if item.Confidence < 60 {
			needsReview++
		}
	}
	summary := fmt.Sprintf("本次得分率 %s%%，答对或基本答对 %d/%d 题。", formatPaperScore(percentage), correct, len(items))
	if needsReview > 0 {
		summary += fmt.Sprintf("其中 %d 题识别置信度较低，建议人工核对。", needsReview)
	}
	return summary
}

func truncateRunes(value string, max int) string {
	runes := []rune(strings.TrimSpace(value))
	if len(runes) <= max {
		return string(runes)
	}
	return string(runes[:max]) + "..."
}
