package service

import (
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"mime"
	"net"
	"net/smtp"
	"sort"
	"strings"
	"sync"
	"time"

	"bigo-backend-go/internal/config"
	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/repository"
)

type ReminderService struct {
	mu     sync.RWMutex
	config config.EmailConfig
}

var DefaultReminderService = &ReminderService{}

type dueReminderGroup struct {
	Book      model.WrongBook
	ItemIDs   []int64
	Questions []string
}

func InitReminderService(cfg config.EmailConfig) {
	effective, err := DefaultEmailSettingsService.Initialize(cfg)
	if err != nil {
		log.Printf("Failed to load database email settings, using environment config: %v", err)
		effective = cfg
	}
	DefaultReminderService = &ReminderService{config: effective}
}

func (s *ReminderService) Start() {
	if s == nil {
		return
	}
	if !s.currentConfig().Enabled() {
		log.Println("Wrong-book email reminders disabled: SMTP is not configured.")
	}
	go func() {
		if s.currentConfig().Enabled() {
			if err := s.SendDueReminders(); err != nil {
				log.Printf("wrong-book reminder scan failed: %v", err)
			}
		}
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			if !s.currentConfig().Enabled() {
				continue
			}
			if err := s.SendDueReminders(); err != nil {
				log.Printf("wrong-book reminder scan failed: %v", err)
			}
		}
	}()
}

func (s *ReminderService) ApplyConfig(cfg config.EmailConfig) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.config = cfg
	s.mu.Unlock()
	if cfg.Enabled() {
		go func() {
			if err := s.SendDueReminders(); err != nil {
				log.Printf("wrong-book reminder scan after config update failed: %v", err)
			}
		}()
	}
}

func (s *ReminderService) currentConfig() config.EmailConfig {
	if s == nil {
		return config.EmailConfig{Disabled: true}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.config
}

func (s *ReminderService) SendTestAddress(recipient string) error {
	return s.sendMail(
		recipient,
		"[Bigo] 邮件服务测试",
		"这是一封来自 Bigo 管理后台的测试邮件。收到此邮件表示 SMTP 配置已经生效。",
	)
}

func (s *ReminderService) SendDueReminders() error {
	if s == nil || !s.currentConfig().Enabled() {
		return errors.New("邮件服务尚未配置")
	}
	now := time.Now()
	var items []model.WrongBookItem
	if err := repository.DB.
		Joins("JOIN wrong_book ON wrong_book.id = wrong_book_item.wrong_book_id AND wrong_book.deleted_at IS NULL").
		Where("wrong_book.reminder_enabled = ? AND wrong_book.email_enabled = ?", true, true).
		Where("wrong_book.reminder_email <> ''").
		Where("wrong_book_item.mastered = ? AND wrong_book_item.next_review_at IS NOT NULL AND wrong_book_item.next_review_at <= ?", false, now).
		Where("wrong_book_item.reminder_sent_at IS NULL OR wrong_book_item.reminder_sent_at < wrong_book_item.next_review_at").
		Order("wrong_book_item.wrong_book_id asc, wrong_book_item.next_review_at asc").
		Find(&items).Error; err != nil {
		return err
	}

	groups := make(map[int64]*dueReminderGroup)
	for _, item := range items {
		group := groups[item.WrongBookID]
		if group == nil {
			var book model.WrongBook
			if err := repository.DB.First(&book, item.WrongBookID).Error; err != nil {
				continue
			}
			group = &dueReminderGroup{Book: book}
			groups[item.WrongBookID] = group
		}
		group.ItemIDs = append(group.ItemIDs, item.ID)
		if len(group.Questions) < 20 {
			group.Questions = append(group.Questions, truncateWrongBookRunes(strings.TrimSpace(item.QuestionTitle), 80))
		}
	}

	bookIDs := make([]int64, 0, len(groups))
	for bookID := range groups {
		bookIDs = append(bookIDs, bookID)
	}
	sort.Slice(bookIDs, func(i, j int) bool { return bookIDs[i] < bookIDs[j] })
	for _, bookID := range bookIDs {
		group := groups[bookID]
		if err := s.sendGroup(*group); err != nil {
			log.Printf("wrong-book reminder email failed for book %d: %v", bookID, err)
			continue
		}
		if err := repository.DB.Model(&model.WrongBookItem{}).
			Where("id IN ?", group.ItemIDs).
			Update("reminder_sent_at", now).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *ReminderService) SendTest(userID, bookID int64) error {
	book, err := DefaultWrongBookService.ensureBookOwner(userID, bookID)
	if err != nil {
		return err
	}
	if !isValidEmail(book.ReminderEmail) {
		return errors.New("请先填写有效的提醒邮箱")
	}
	return s.sendMail(
		book.ReminderEmail,
		"[Bigo] 错题复习提醒测试",
		fmt.Sprintf("这是一封测试邮件。错题本“%s”的定期复习提醒已可用。", book.Name),
	)
}

func (s *ReminderService) sendGroup(group dueReminderGroup) error {
	lines := []string{
		fmt.Sprintf("你的错题本“%s”有 %d 道题已到复习时间。", group.Book.Name, len(group.ItemIDs)),
		"",
	}
	for index, title := range group.Questions {
		if title == "" {
			title = "未命名题目"
		}
		lines = append(lines, fmt.Sprintf("%d. %s", index+1, title))
	}
	if len(group.ItemIDs) > len(group.Questions) {
		lines = append(lines, fmt.Sprintf("……另有 %d 道题", len(group.ItemIDs)-len(group.Questions)))
	}
	lines = append(lines, "", "登录 Bigo 后进入错题本即可开始重做。答对会进入下一复习阶段，答错会从第一阶段重新开始。")
	return s.sendMail(
		group.Book.ReminderEmail,
		fmt.Sprintf("[Bigo] %s 有 %d 道错题待复习", group.Book.Name, len(group.ItemIDs)),
		strings.Join(lines, "\n"),
	)
}

func (s *ReminderService) sendMail(to, subject, body string) error {
	cfg := s.currentConfig()
	if !cfg.Enabled() {
		return errors.New("邮件服务尚未配置")
	}
	if !isValidEmail(to) {
		return errors.New("收件邮箱格式不正确")
	}
	host := strings.TrimSpace(cfg.SMTPHost)
	address := net.JoinHostPort(host, fmt.Sprintf("%d", cfg.SMTPPort))
	tlsConfig := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}

	var client *smtp.Client
	if cfg.UseTLS && cfg.SMTPPort == 465 {
		connection, err := tls.Dial("tcp", address, tlsConfig)
		if err != nil {
			return err
		}
		client, err = smtp.NewClient(connection, host)
		if err != nil {
			_ = connection.Close()
			return err
		}
	} else {
		var err error
		client, err = smtp.Dial(address)
		if err != nil {
			return err
		}
		if cfg.UseTLS {
			if err := client.StartTLS(tlsConfig); err != nil {
				_ = client.Close()
				return err
			}
		}
	}
	defer client.Close()

	if username := strings.TrimSpace(cfg.Username); username != "" {
		if err := client.Auth(smtp.PlainAuth("", username, cfg.Password, host)); err != nil {
			return err
		}
	}
	from := strings.TrimSpace(cfg.FromAddress)
	if err := client.Mail(from); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	fromHeader := from
	if name := strings.TrimSpace(cfg.FromName); name != "" {
		fromHeader = fmt.Sprintf("%s <%s>", mime.BEncoding.Encode("UTF-8", name), from)
	}
	message := strings.Join([]string{
		"From: " + fromHeader,
		"To: " + to,
		"Subject: " + mime.BEncoding.Encode("UTF-8", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"Content-Transfer-Encoding: 8bit",
		"",
		body,
	}, "\r\n")
	if _, err := writer.Write([]byte(message)); err != nil {
		_ = writer.Close()
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}
