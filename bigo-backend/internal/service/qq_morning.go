package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/repository"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func morningCutoff(now time.Time) time.Time {
	return studyDateFor(now).Add(wrongBookReminderHour*time.Hour + wrongBookReminderMinute*time.Minute)
}

func qqDigest(uid int64, now time.Time) (string, error) {
	today := studyDateFor(now)
	tomorrow := today.AddDate(0, 0, 1)
	db := repository.DB
	var due, cards, todos int64
	if err := db.Model(&model.WrongBookItem{}).
		Joins("JOIN wrong_book w ON w.id=wrong_book_item.wrong_book_id AND w.deleted_at IS NULL").
		Where("w.user_id = ? AND w.reminder_enabled = ? AND wrong_book_item.mastered = ? AND wrong_book_item.next_review_at < ?", uid, true, false, tomorrow).
		Count(&due).Error; err != nil {
		return "", err
	}
	if err := db.Model(&model.MemoryCard{}).Where("user_id = ? AND next_review_date <= ?", uid, today.Format(time.DateOnly)).Count(&cards).Error; err != nil {
		return "", err
	}
	if err := db.Model(&model.TodoItem{}).Where("user_id = ? AND status = ? AND due_at < ?", uid, model.TodoStatusPending, tomorrow).Count(&todos).Error; err != nil {
		return "", err
	}
	lines := []string{today.Format("1 月 2 日") + " · 学习早报"}
	var goal model.UserHomeCountdown
	if err := db.Where("user_id = ? AND enabled = ?", uid, true).First(&goal).Error; err == nil {
		if target, e := time.ParseInLocation(time.DateOnly, goal.TargetDate, userStudyLocation); e == nil && !target.Before(today) {
			days := int(target.Sub(today).Hours() / 24)
			if days == 0 {
				lines = append(lines, goal.Title+" · 就是今天")
			} else {
				lines = append(lines, fmt.Sprintf("距%s还有 %d 天", goal.Title, days))
			}
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", err
	}
	lines = append(lines, fmt.Sprintf("到期错题 %d 道 · 记忆卡片 %d 张 · 到期待办 %d 项", due, cards, todos))
	if due > 0 {
		lines = append(lines, "含以前漏做的题。发「复习卷」可随时补领。")
	} else {
		lines = append(lines, "今天没有到期错题，先用几分钟回想昨天学过的内容吧。")
	}
	return strings.Join(lines, "\n"), nil
}

// Only one process may claim a given day, binding and delivery. Treat a
// missing send receipt as unknown, not as permission to duplicate a message.
func claimQQDelivery(bindingID, bookID int64, now time.Time) (*model.QQBotDelivery, error) {
	day := now.In(userStudyLocation).Format(time.DateOnly)
	job := model.QQBotDelivery{BindingID: bindingID, BookID: bookID, Day: day, State: "pending"}
	db := repository.DB
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&job).Error; err != nil {
		return nil, errQQStorage
	}
	var current model.QQBotDelivery
	if err := db.Where("binding_id = ? AND book_id = ? AND day = ?", bindingID, bookID, day).First(&current).Error; err != nil {
		return nil, errQQStorage
	}
	if current.State == "running" && current.UpdatedAt.Before(now.Add(-15*time.Minute)) {
		// The process could have stopped after a successful remote call.
		err := db.Model(&current).Where("state = ?", "running").Updates(map[string]any{"state": "unknown", "last_error": "上次发送中断，未确认回执，可私聊补领"}).Error
		return nil, err
	}
	if current.State != "pending" && current.State != "retry" {
		return nil, nil
	}
	if current.State == "retry" && now.Sub(current.UpdatedAt) < 25*time.Minute {
		return nil, errors.New("QQ 投递等待重试")
	}
	result := db.Model(&current).Where("state = ? AND attempts = ?", current.State, current.Attempts).
		Updates(map[string]any{"state": "running", "attempts": current.Attempts + 1, "last_error": ""})
	if result.Error != nil {
		return nil, errQQStorage
	}
	if result.RowsAffected != 1 {
		return nil, nil
	}
	return &current, nil
}

func qqResult(attempts int, err error) (string, string) {
	if err == nil {
		return "sent", ""
	}
	if errors.Is(err, errQQUnknown) {
		return "unknown", "未确认发送结果，可私聊补领"
	}
	if attempts >= 3 {
		return "failed", truncateWrongBookRunes(err.Error(), 160)
	}
	return "retry", truncateWrongBookRunes(err.Error(), 160)
}

func finishQQDelivery(job *model.QQBotDelivery, sendErr error) error {
	state, reason := qqResult(job.Attempts, sendErr)
	r := repository.DB.Model(job).Where("state = ?", "running").Updates(map[string]any{"state": state, "last_error": reason})
	if r.Error != nil || r.RowsAffected != 1 {
		return errQQStorage
	}
	if state == "retry" {
		return sendErr
	}
	return nil
}

func (s *QQBotService) stillBound(q *qqClient, b model.QQBotBinding, kind string) bool {
	if q == nil || q != s.active() || q.app != b.AppID || b.OpenID == nil {
		return false
	}
	current, err := qqBinding(q.app, b.UserID)
	if err != nil || current == nil || current.ID != b.ID || *current.OpenID != *b.OpenID {
		return false
	}
	return (kind == "manual") || (kind == "pdf" && current.DailyPDF) || (kind == "digest" && current.DailyDigest)
}

func (s *QQBotService) deliverDigest(q *qqClient, b model.QQBotBinding, now time.Time) error {
	job, err := claimQQDelivery(b.ID, 0, now)
	if err != nil || job == nil {
		return err
	}
	report, err := qqDigest(b.UserID, now)
	if err != nil {
		return finishQQDelivery(job, errors.New("读取早报数据失败"))
	}
	if !s.stillBound(q, b, "digest") {
		return finishQQDelivery(job, errQQUnavailable)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	return finishQQDelivery(job, q.text(ctx, *b.OpenID, "", 0, report))
}

func qqFilename(book model.WrongBook, code string, now time.Time) string {
	clean := strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`\/:*?"<>|`, r) {
			return '-'
		}
		return r
	}, book.Name)
	return now.In(userStudyLocation).Format("20060102") + "-" + truncateWrongBookRunes(clean, 24) + "-" + code + ".pdf"
}

func (s *QQBotService) deliverPDF(q *qqClient, b model.QQBotBinding, job *model.QQBotDelivery, book model.WrongBook, code string, pdf []byte) error {
	if b.UserID != book.UserID || !s.stillBound(q, b, "pdf") {
		return finishQQDelivery(job, errQQUnavailable)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	return finishQQDelivery(job, q.pdf(ctx, *b.OpenID, "", 0, qqFilename(book, code, time.Now()), pdf))
}

// Scheduled and on-demand delivery share this function and the reminder
// mutex. A matching exam keeps its code so a printout always opens that exam.
func dailyReviewPaper(book model.WrongBook, items []model.WrongBookItem, now time.Time) ([]byte, string, error) {
	if len(items) == 0 {
		return nil, "", errors.New("没有到期错题")
	}
	for _, item := range items {
		if item.WrongBookID != book.ID {
			return nil, "", errors.New("错题本不匹配")
		}
	}
	start := studyDateFor(now)
	var existing model.PaperExam
	err := repository.DB.Where("user_id = ? AND source_type = ? AND source_id = ? AND created_at >= ? AND created_at < ?", book.UserID, paperSourceWrongBook, book.ID, start, start.AddDate(0, 0, 1)).
		Order("id desc").First(&existing).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, "", err
	}
	if err == nil && existing.PaperCode != "" {
		questions := paperQuestionsInRenderOrder(wrongBookPaperQuestions(items))
		snapshot, err := json.Marshal(questions)
		if err == nil && existing.QuestionsJSON == string(snapshot) {
			data, err := buildPaperPDF(existing.Title, "", questions, paperBuildOptions{PaperCode: existing.PaperCode})
			return data, existing.PaperCode, err
		}
	}
	data, code, _, err := DefaultWrongBookService.createReviewPaper(book.UserID, book, items, false)
	return data, code, err
}

func (s *QQBotService) onDemandPapers(ctx context.Context, q *qqClient, b model.QQBotBinding, replyID, arg string) error {
	peer := *b.OpenID
	reply := func(seq int, msg string) error { return q.text(ctx, peer, replyID, seq, msg) }
	now := time.Now().In(userStudyLocation)
	var books []model.WrongBook
	if err := repository.DB.Where("user_id = ? AND reminder_enabled = ?", b.UserID, true).Order("id").Find(&books).Error; err != nil {
		return reply(1, "读取错题本失败，请重试。")
	}
	if arg != "" {
		book, e := selectBotBook(books, arg)
		if e != nil {
			return reply(1, "未找到指定本，或该本未开启定期复习。请先发「错题本」核对。")
		}
		books = []model.WrongBook{*book}
	}
	seq := 1
	var remaining []string
	for _, book := range books {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var items []model.WrongBookItem
		err := wrongBookItemsForOwnedBook(repository.DB, book).Where("mastered = ? AND next_review_at < ?", false, reminderDueDayEnd(now)).Order("next_review_at asc,id asc").Find(&items).Error
		if err != nil {
			return reply(seq, "读取错题失败，请稍后重试。")
		}
		if len(items) == 0 {
			continue
		}
		// Leave one reply slot for instructions when there are more than three books.
		if seq > 3 {
			remaining = append(remaining, fmt.Sprintf("#%d %s", book.ID, book.Name))
			continue
		}
		DefaultReminderService.sendMu.Lock()
		data, code, err := dailyReviewPaper(book, items, now)
		DefaultReminderService.sendMu.Unlock()
		if err != nil {
			return reply(seq, "「"+book.Name+"」生成试卷失败，请在考试中心核对。")
		}
		if !s.stillBound(q, b, "manual") {
			return nil
		}
		if err := q.pdf(ctx, peer, replyID, seq, qqFilename(book, code, now), data); err != nil {
			return reply(seq+1, "文件发送未确认，请在 Bigo 考试中心下载试卷 "+code+"。")
		}
		seq++
	}
	if len(remaining) > 0 {
		return reply(seq, "还有以下错题本，请发「复习卷 #编号」单独领取：\n"+strings.Join(remaining, "\n"))
	}
	if seq == 1 {
		return reply(1, "今天没有到期错题。仅统计开启定期复习的错题本。")
	}
	return nil
}
