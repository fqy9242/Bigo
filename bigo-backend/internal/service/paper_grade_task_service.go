package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

const (
	gradeTaskQueued    = "queued"
	gradeTaskRunning   = "running"
	gradeTaskSucceeded = "succeeded"
	gradeTaskFailed    = "failed"
)

type PaperGradeTaskService struct {
	once sync.Once
	wake chan struct{}
	// These seams allow the real worker lifetime to be tested without an AI
	// provider, object storage or a production database.
	claim   func() (*model.PaperGradeTask, error)
	process func(context.Context, model.PaperGradeTask) error
	fail    func(int64, string)
	timeout time.Duration
}

var DefaultPaperGradeTaskService = &PaperGradeTaskService{wake: make(chan struct{}, 1)}

func (s *PaperGradeTaskService) Start() {
	s.once.Do(func() {
		// Never silently repeat an interrupted, potentially billed AI request.
		// Queued work resumes; interrupted running work is retained for manual retry.
		now := time.Now()
		if err := repository.DB.Model(&model.PaperGradeTask{}).Where("status = ?", gradeTaskRunning).
			Updates(map[string]interface{}{"status": gradeTaskFailed, "finished_at": now,
				"error_message": "服务器曾重启，本次阅卷未完成。答卷已保留，可使用原答卷重试。"}).Error; err != nil {
			log.Printf("paper grade task recovery failed: %v", err)
		}
		go s.run(context.Background())
	})
}

func (s *PaperGradeTaskService) notify() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *PaperGradeTaskService) Submit(userID, paperID int64, confirm bool, headers []*multipart.FileHeader, requestKey string) (*dto.PaperGradeTaskVO, error) {
	if !confirm {
		return nil, errors.New("请先确认允许将答卷图片发送到当前配置的外部 AI 服务")
	}
	paper, err := ownedPaperExam(userID, paperID)
	if err != nil {
		return nil, err
	}
	if _, _, _, _, _, err := paperGradeTaskContext(userID, *paper); err != nil {
		return nil, err
	}
	if existing, err := s.existing(userID, paperID, requestKey); existing != nil || err != nil {
		return existing, err
	}
	_, _, uploads, err := readPaperAnswerImages(headers)
	if err != nil {
		return nil, err
	}
	return s.submitUploads(userID, *paper, 0, requestKey, uploads)
}

func (s *PaperGradeTaskService) SubmitRegrade(userID, gradeID int64, confirm bool, requestKey string) (*dto.PaperGradeTaskVO, error) {
	if !confirm {
		return nil, errors.New("请先确认允许将已保存的答卷图片发送到当前配置的外部 AI 服务")
	}
	_, paper, err := ownedPaperGrade(userID, gradeID)
	if err != nil {
		return nil, err
	}
	if _, _, _, _, _, err := paperGradeTaskContext(userID, *paper); err != nil {
		return nil, err
	}
	if existing, err := s.existing(userID, paper.ID, requestKey); existing != nil || err != nil {
		return existing, err
	}
	var images []model.PaperGradeImage
	if err := repository.DB.Where("grade_id = ? AND user_id = ?", gradeID, userID).Order("page_index ASC").Find(&images).Error; err != nil {
		return nil, err
	}
	if len(images) == 0 {
		return nil, errors.New("该阅卷记录没有保存原答卷，请重新上传答卷图片")
	}
	_, _, uploads, err := readStoredPaperAnswerImages(images)
	if err != nil {
		return nil, err
	}
	return s.submitUploads(userID, *paper, gradeID, requestKey, uploads)
}

func (s *PaperGradeTaskService) existing(userID, paperID int64, requestKey string) (*dto.PaperGradeTaskVO, error) {
	requestKey = strings.TrimSpace(requestKey)
	if len(requestKey) > 64 {
		return nil, errors.New("提交标识无效")
	}
	if requestKey != "" {
		var task model.PaperGradeTask
		err := repository.DB.Where("user_id = ? AND request_key = ?", userID, requestKey).First(&task).Error
		if err == nil {
			if task.PaperID != paperID {
				return nil, errors.New("提交标识已用于其他试卷")
			}
			return s.Detail(userID, task.ID)
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	var active int64
	if err := repository.DB.Model(&model.PaperGradeTask{}).Where("user_id = ? AND paper_id = ? AND status IN ?", userID, paperID, []string{gradeTaskQueued, gradeTaskRunning}).Count(&active).Error; err != nil {
		return nil, err
	}
	if active > 0 {
		return nil, errors.New("该试卷已有正在进行的阅卷，请查看后台阅卷进度，不要重复提交")
	}
	return nil, nil
}

func (s *PaperGradeTaskService) submitUploads(userID int64, paper model.PaperExam, previousGradeID int64, requestKey string, uploads []paperAnswerUpload) (*dto.PaperGradeTaskVO, error) {
	images, err := uploadPaperGradeImages(userID, uploads)
	if err != nil {
		return nil, err
	}
	saved := false
	defer func() {
		if !saved {
			deleteStoredPaperGradeImages(images)
		}
	}()
	manifest, err := marshalPaperGradeTaskImages(images)
	if err != nil {
		return nil, err
	}
	requestKey = strings.TrimSpace(requestKey)
	if requestKey == "" {
		requestKey = uuid.NewString()
	}
	task := model.PaperGradeTask{UserID: userID, PaperID: paper.ID, RequestKey: requestKey,
		RegradeGradeID: previousGradeID, Status: gradeTaskQueued, ImagesJSON: string(manifest)}
	err = repository.DB.Transaction(func(tx *gorm.DB) error {
		// Serialise submissions for this paper, including races with a retry.
		var locked model.PaperExam
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND user_id = ?", paper.ID, userID).First(&locked).Error; err != nil {
			return err
		}
		var duplicate model.PaperGradeTask
		if err := tx.Where("user_id = ? AND request_key = ?", userID, requestKey).First(&duplicate).Error; err == nil {
			if duplicate.PaperID != paper.ID {
				return errors.New("提交标识已用于其他试卷")
			}
			task = duplicate
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var count int64
		if err := tx.Model(&model.PaperGradeTask{}).Where("paper_id = ? AND user_id = ? AND status IN ?", paper.ID, userID, []string{gradeTaskQueued, gradeTaskRunning}).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return errors.New("该试卷已有正在进行的阅卷，请查看后台阅卷进度")
		}
		if err := tx.Create(&task).Error; err != nil {
			return err
		}
		saved = true
		return nil
	})
	if err != nil {
		saved = false
		return nil, err
	}
	s.notify()
	return paperGradeTaskVO(task, paper, false), nil
}

func (s *PaperGradeTaskService) run(ctx context.Context) {
	for ctx.Err() == nil {
		claim := s.claim
		if claim == nil {
			claim = s.claimNext
		}
		task, err := claim()
		if err != nil {
			log.Printf("paper grade queue read failed: %v", err)
		}
		if task != nil && err == nil {
			s.runTask(*task)
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
		case <-time.After(3 * time.Second):
		}
	}
}

func (s *PaperGradeTaskService) claimNext() (*model.PaperGradeTask, error) {
	var task model.PaperGradeTask
	err := repository.DB.Where("status = ?", gradeTaskQueued).Order("id ASC").First(&task).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	now := time.Now()
	claimed := repository.DB.Model(&task).Where("status = ?", gradeTaskQueued).
		Updates(map[string]interface{}{"status": gradeTaskRunning, "started_at": now, "finished_at": nil, "error_message": ""})
	if claimed.Error != nil {
		return nil, claimed.Error
	}
	if claimed.RowsAffected == 0 {
		return nil, nil
	}
	task.Status, task.StartedAt = gradeTaskRunning, &now
	return &task, nil
}

func (s *PaperGradeTaskService) runTask(task model.PaperGradeTask) {
	fail := s.fail
	if fail == nil {
		fail = s.markFailed
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("paper grade task panic task_id=%d", task.ID)
			fail(task.ID, "后台阅卷异常，答卷已保留，请稍后重试。")
		}
	}()
	timeout := s.timeout
	if timeout <= 0 {
		timeout = 20 * time.Minute
	}
	// Deliberately not a child of an upload request or a mobile connection.
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	process := s.process
	if process == nil {
		process = s.processTask
	}
	if err := process(ctx, task); err != nil {
		log.Printf("paper grade task failed task_id=%d user_id=%d paper_id=%d error=%v", task.ID, task.UserID, task.PaperID, err)
		message := truncateRunes(err.Error(), 900)
		if errors.Is(err, context.DeadlineExceeded) {
			message = "后台阅卷超时，原答卷已保留，可稍后重试或更换 AI 配置。"
		}
		if errors.Is(err, context.Canceled) {
			message = "后台阅卷未完成，原答卷已保留，可稍后重试。"
		}
		fail(task.ID, message)
	}
}

func (s *PaperGradeTaskService) markFailed(taskID int64, message string) {
	if err := repository.DB.Model(&model.PaperGradeTask{}).Where("id = ? AND status = ?", taskID, gradeTaskRunning).
		Updates(map[string]interface{}{"status": gradeTaskFailed, "error_message": message, "finished_at": time.Now()}).Error; err != nil {
		log.Printf("paper grade task failure save failed task_id=%d: %v", taskID, err)
	}
}

func paperGradeTaskContext(userID int64, paper model.PaperExam) ([]model.GradingRule, string, string, int64, *model.WrongBook, error) {
	switch paper.SourceType {
	case paperSourceWrongBook:
		book, err := DefaultWrongBookService.ensureBookOwner(userID, paper.SourceID)
		if err != nil {
			return nil, "", "", 0, nil, err
		}
		rules, err := loadGradingRulesForOwner(userID)
		return rules, book.Name, book.Name, 0, book, err
	case paperSourceBank:
		bank, err := DefaultBankService.ensureBankReadable(userID, paper.BankID)
		if err != nil {
			return nil, "", "", 0, nil, err
		}
		rules, subject, err := loadGradingRulesForBank(bank)
		return rules, subject, bank.Name, bank.ID, nil, err
	default:
		return nil, "", "", 0, nil, errors.New("不支持的试卷来源")
	}
}

func (s *PaperGradeTaskService) processTask(ctx context.Context, task model.PaperGradeTask) error {
	paper, err := ownedPaperExam(task.UserID, task.PaperID)
	if err != nil {
		return err
	}
	rules, subject, bankName, bankID, book, err := paperGradeTaskContext(task.UserID, *paper)
	if err != nil {
		return err
	}
	images, err := paperGradeTaskImages(task)
	if err != nil {
		return err
	}
	started := time.Now()
	parts, enhanced, uploads, err := readStoredPaperAnswerImages(images)
	if err != nil {
		return err
	}
	options := paperGradePersistenceOptions{TaskID: &task.ID, Images: images, ReviewBook: book}
	if task.RegradeGradeID > 0 {
		grade, _, err := ownedPaperGrade(task.UserID, task.RegradeGradeID)
		if err != nil {
			return err
		}
		options.PreviousResultJSON = &grade.ResultJSON
	}
	_, err = gradePreparedPaperImagesWithOptions(ctx, task.UserID, bankID, *paper, rules, subject, bankName,
		parts, enhanced, uploads, started, time.Now(), options)
	return err
}

func (s *PaperGradeTaskService) Detail(userID, taskID int64) (*dto.PaperGradeTaskVO, error) {
	var task model.PaperGradeTask
	if err := repository.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		return nil, errors.New("阅卷任务不存在或无权限")
	}
	paper, err := ownedPaperExam(userID, task.PaperID)
	if err != nil {
		return nil, err
	}
	return paperGradeTaskVO(task, *paper, true), nil
}

func (s *PaperGradeTaskService) List(userID, paperID int64, page, pageSize int) (*dto.PaperGradeTaskPageVO, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}
	query := repository.DB.Model(&model.PaperGradeTask{}).
		Joins("JOIN paper_exam ON paper_exam.id = paper_grade_task.paper_id AND paper_exam.deleted_at IS NULL").
		Where("paper_grade_task.user_id = ?", userID)
	if paperID > 0 {
		query = query.Where("paper_grade_task.paper_id = ?", paperID)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	var tasks []model.PaperGradeTask
	if err := query.Select("paper_grade_task.*").Order("paper_grade_task.id DESC").Limit(pageSize).Offset((page - 1) * pageSize).Find(&tasks).Error; err != nil {
		return nil, err
	}
	items := make([]dto.PaperGradeTaskVO, 0, len(tasks))
	for _, task := range tasks {
		paper, err := ownedPaperExam(userID, task.PaperID)
		if err != nil {
			continue
		}
		items = append(items, *paperGradeTaskVO(task, *paper, false))
	}
	activeQuery := repository.DB.Model(&model.PaperGradeTask{}).
		Joins("JOIN paper_exam ON paper_exam.id = paper_grade_task.paper_id AND paper_exam.deleted_at IS NULL").
		Where("paper_grade_task.user_id = ? AND paper_grade_task.status IN ?", userID, []string{gradeTaskQueued, gradeTaskRunning})
	if paperID > 0 {
		activeQuery = activeQuery.Where("paper_grade_task.paper_id = ?", paperID)
	}
	var activeCount int64
	if err := activeQuery.Count(&activeCount).Error; err != nil {
		return nil, err
	}
	return &dto.PaperGradeTaskPageVO{List: items, Total: total, ActiveCount: activeCount, Page: page, PageSize: pageSize}, nil
}

type privatePaperGradeTaskImage struct {
	UserID       int64  `json:"userId"`
	PageIndex    int    `json:"pageIndex"`
	OriginalName string `json:"originalName"`
	ObjectKey    string `json:"objectKey"`
	ContentType  string `json:"contentType"`
	SizeBytes    int64  `json:"sizeBytes"`
}

func marshalPaperGradeTaskImages(images []model.PaperGradeImage) ([]byte, error) {
	manifest := make([]privatePaperGradeTaskImage, 0, len(images))
	for _, image := range images {
		manifest = append(manifest, privatePaperGradeTaskImage{
			UserID: image.UserID, PageIndex: image.PageIndex, OriginalName: image.OriginalName,
			ObjectKey: image.ObjectKey, ContentType: image.ContentType, SizeBytes: image.SizeBytes,
		})
	}
	return json.Marshal(manifest)
}

func paperGradeTaskImages(task model.PaperGradeTask) ([]model.PaperGradeImage, error) {
	var manifest []privatePaperGradeTaskImage
	if err := json.Unmarshal([]byte(task.ImagesJSON), &manifest); err != nil || len(manifest) == 0 || len(manifest) > 8 {
		return nil, errors.New("已保存答卷的数据异常，请重新上传答卷")
	}
	images := make([]model.PaperGradeImage, 0, len(manifest))
	for _, image := range manifest {
		if image.UserID != task.UserID || strings.TrimSpace(image.ObjectKey) == "" {
			return nil, errors.New("已保存答卷无效")
		}
		images = append(images, model.PaperGradeImage{UserID: image.UserID, PageIndex: image.PageIndex, OriginalName: image.OriginalName,
			ObjectKey: image.ObjectKey, ContentType: image.ContentType, SizeBytes: image.SizeBytes})
	}
	return images, nil
}

func paperGradeTaskVO(task model.PaperGradeTask, paper model.PaperExam, includeImages bool) *dto.PaperGradeTaskVO {
	images, _ := paperGradeTaskImages(task)
	value := &dto.PaperGradeTaskVO{ID: task.ID, PaperID: task.PaperID, PaperCode: paper.PaperCode, PaperTitle: paper.Title,
		Status: task.Status, GradeID: task.GradeID, ImageCount: len(images), ErrorMessage: task.ErrorMessage, CreatedAt: task.CreatedAt.Format("2006-01-02 15:04:05")}
	if task.StartedAt != nil {
		value.StartedAt = task.StartedAt.Format("2006-01-02 15:04:05")
	}
	if task.FinishedAt != nil {
		value.FinishedAt = task.FinishedAt.Format("2006-01-02 15:04:05")
	}
	if includeImages {
		for index, image := range images {
			imageVO := paperGradeImageVO(image)
			imageVO.ID = int64(index + 1)
			value.Images = append(value.Images, imageVO)
		}
	}
	return value
}

func (s *PaperGradeTaskService) OpenImage(userID, taskID int64, pageIndex int) (*model.PaperGradeImage, io.ReadCloser, error) {
	var task model.PaperGradeTask
	if err := repository.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		return nil, nil, errors.New("阅卷任务不存在或无权限")
	}
	if _, err := ownedPaperExam(userID, task.PaperID); err != nil {
		return nil, nil, err
	}
	images, err := paperGradeTaskImages(task)
	if err != nil {
		return nil, nil, err
	}
	if pageIndex <= 0 || pageIndex > len(images) {
		return nil, nil, errors.New("答卷页码无效")
	}
	image := images[pageIndex-1]
	body, err := DefaultStorageService.OpenPrivateFile(image.ObjectKey)
	return &image, body, err
}

func (s *PaperGradeTaskService) Retry(userID, taskID int64, confirm bool) (*dto.PaperGradeTaskVO, error) {
	if !confirm {
		return nil, errors.New("请先确认允许再次将答卷图片发送到外部 AI 服务")
	}
	current, err := s.Detail(userID, taskID)
	if err != nil {
		return nil, err
	}
	err = repository.DB.Transaction(func(tx *gorm.DB) error {
		var paper model.PaperExam
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND user_id = ?", current.PaperID, userID).First(&paper).Error; err != nil {
			return err
		}
		var task model.PaperGradeTask
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
			return err
		}
		if task.Status == gradeTaskQueued || task.Status == gradeTaskRunning {
			return nil
		}
		if task.Status != gradeTaskFailed || task.GradeID != 0 {
			return errors.New("该阅卷任务不需要重试")
		}
		var count int64
		if err := tx.Model(&model.PaperGradeTask{}).Where("paper_id = ? AND user_id = ? AND status IN ?", task.PaperID, userID, []string{gradeTaskQueued, gradeTaskRunning}).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return errors.New("该试卷已有正在进行的阅卷，请先等待完成")
		}
		return tx.Model(&task).Updates(map[string]interface{}{"status": gradeTaskQueued, "error_message": "", "started_at": nil, "finished_at": nil, "retry_count": gorm.Expr("retry_count + 1")}).Error
	})
	if err != nil {
		return nil, err
	}
	s.notify()
	return s.Detail(userID, taskID)
}

// Wait preserves the old synchronous response contract for cached clients;
// canceling this wait does not cancel the independently persisted worker job.
func (s *PaperGradeTaskService) Wait(ctx context.Context, userID, taskID int64) (*dto.PaperGradeResultVO, error) {
	for {
		task, err := s.Detail(userID, taskID)
		if err != nil {
			return nil, err
		}
		switch task.Status {
		case gradeTaskSucceeded:
			detail, err := DefaultPaperGradeHistoryService.Detail(userID, task.GradeID)
			if err != nil {
				return nil, err
			}
			return &detail.PaperGradeResultVO, nil
		case gradeTaskFailed:
			return nil, errors.New(task.ErrorMessage)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

func (s *PaperGradeTaskService) EnsurePapersIdle(userID int64, paperIDs []int64) error {
	if len(paperIDs) == 0 {
		return nil
	}
	var count int64
	if err := repository.DB.Model(&model.PaperGradeTask{}).Where("user_id = ? AND paper_id IN ? AND status IN ?", userID, paperIDs, []string{gradeTaskQueued, gradeTaskRunning}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("试卷正在后台阅卷，请完成后再删除")
	}
	return nil
}

func (s *PaperGradeTaskService) DeleteForPapers(userID int64, paperIDs []int64) error {
	if err := s.EnsurePapersIdle(userID, paperIDs); err != nil {
		return err
	}
	if len(paperIDs) == 0 {
		return nil
	}
	var tasks []model.PaperGradeTask
	if err := repository.DB.Where("user_id = ? AND paper_id IN ?", userID, paperIDs).Find(&tasks).Error; err != nil {
		return err
	}
	for _, task := range tasks {
		if task.Status == gradeTaskSucceeded {
			continue
		} // Result deletion owns these same objects.
		images, err := paperGradeTaskImages(task)
		if err != nil {
			continue
		}
		for _, image := range images {
			if err := DefaultStorageService.DeletePrivateFile(image.ObjectKey); err != nil {
				return fmt.Errorf("删除保存答卷失败: %w", err)
			}
		}
	}
	return repository.DB.Unscoped().Where("user_id = ? AND paper_id IN ?", userID, paperIDs).Delete(&model.PaperGradeTask{}).Error
}
