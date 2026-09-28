package service

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

const dailyNoteContentLimit = 50000

type DailyNoteService struct{}

var DefaultDailyNoteService = &DailyNoteService{}

func (s *DailyNoteService) List(userID int64, date string) ([]dto.DailyNoteVO, error) {
	query := repository.DB.Where("user_id = ?", userID)
	if strings.TrimSpace(date) != "" {
		noteDate, err := parseDailyNoteDate(date)
		if err != nil {
			return nil, err
		}
		query = query.Where("note_date = ?", noteDate)
	}

	var notes []model.DailyNote
	if err := query.Order("note_date DESC, created_at DESC, id DESC").Find(&notes).Error; err != nil {
		return nil, err
	}
	result := make([]dto.DailyNoteVO, 0, len(notes))
	for _, note := range notes {
		result = append(result, dailyNoteVO(note))
	}
	return result, nil
}

func (s *DailyNoteService) Create(userID int64, req dto.SaveDailyNoteRequest) (*dto.DailyNoteVO, error) {
	note, err := buildDailyNote(userID, req)
	if err != nil {
		return nil, err
	}
	if err := repository.DB.Create(&note).Error; err != nil {
		return nil, err
	}
	result := dailyNoteVO(note)
	return &result, nil
}

func (s *DailyNoteService) Update(userID, noteID int64, req dto.SaveDailyNoteRequest) (*dto.DailyNoteVO, error) {
	note, err := s.ownedNote(userID, noteID)
	if err != nil {
		return nil, err
	}
	next, err := buildDailyNote(userID, req)
	if err != nil {
		return nil, err
	}
	note.NoteDate = next.NoteDate
	note.Title = next.Title
	note.Content = next.Content
	if err := repository.DB.Save(note).Error; err != nil {
		return nil, err
	}
	result := dailyNoteVO(*note)
	return &result, nil
}

func (s *DailyNoteService) Delete(userID, noteID int64) error {
	note, err := s.ownedNote(userID, noteID)
	if err != nil {
		return err
	}
	return repository.DB.Delete(note).Error
}

func (s *DailyNoteService) ownedNote(userID, noteID int64) (*model.DailyNote, error) {
	var note model.DailyNote
	if err := repository.DB.Where("id = ? AND user_id = ?", noteID, userID).First(&note).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("笔记不存在")
		}
		return nil, err
	}
	return &note, nil
}

func buildDailyNote(userID int64, req dto.SaveDailyNoteRequest) (model.DailyNote, error) {
	title := strings.TrimSpace(req.Title)
	content := strings.TrimSpace(req.Content)
	if title == "" {
		return model.DailyNote{}, errors.New("请输入笔记标题")
	}
	if len([]rune(title)) > 128 {
		return model.DailyNote{}, errors.New("笔记标题不能超过 128 个字符")
	}
	if content == "" {
		return model.DailyNote{}, errors.New("请输入笔记内容")
	}
	if len([]rune(content)) > dailyNoteContentLimit {
		return model.DailyNote{}, errors.New("笔记内容不能超过 50000 个字符")
	}

	noteDate, err := parseDailyNoteDate(req.NoteDate)
	if err != nil {
		return model.DailyNote{}, err
	}
	return model.DailyNote{
		UserID:   userID,
		NoteDate: noteDate,
		Title:    title,
		Content:  content,
	}, nil
}

func parseDailyNoteDate(value string) (time.Time, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		now := time.Now()
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()), nil
	}
	noteDate, err := time.ParseInLocation("2006-01-02", trimmed, time.Local)
	if err != nil {
		return time.Time{}, errors.New("笔记日期格式必须为 YYYY-MM-DD")
	}
	return noteDate, nil
}

func dailyNoteVO(note model.DailyNote) dto.DailyNoteVO {
	return dto.DailyNoteVO{
		ID:        note.ID,
		NoteDate:  note.NoteDate.In(time.Local).Format("2006-01-02"),
		Title:     note.Title,
		Content:   note.Content,
		CreatedAt: note.CreatedAt.In(time.Local).Format("2006-01-02 15:04:05"),
		UpdatedAt: note.UpdatedAt.In(time.Local).Format("2006-01-02 15:04:05"),
	}
}
