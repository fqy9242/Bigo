package service

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	mimeMultipart "mime/multipart"
	"net"
	"net/smtp"
	"net/textproto"
	"os"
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
	sendMu sync.Mutex
	config config.EmailConfig
}

const (
	wrongBookReminderHour   = 6
	wrongBookReminderMinute = 30
)

var DefaultReminderService = &ReminderService{}

type dueReminderGroup struct {
	Book      model.WrongBook
	ItemIDs   []int64
	Items     []model.WrongBookItem
	Questions []string
}

type mailAttachment struct {
	Filename    string
	ContentType string
	Data        []byte
	FilePath    string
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
		for {
			timer := time.NewTimer(time.Until(nextDailyReminderRun(time.Now())))
			<-timer.C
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
	s.sendMu.Lock()
	defer s.sendMu.Unlock()
	now := time.Now()
	dueDayEnd := reminderDueDayEnd(now)
	var items []model.WrongBookItem
	if err := repository.DB.
		Joins("JOIN wrong_book ON wrong_book.id = wrong_book_item.wrong_book_id AND wrong_book.deleted_at IS NULL").
		Where("wrong_book.reminder_enabled = ? AND wrong_book.email_enabled = ?", true, true).
		Where("wrong_book.reminder_email <> ''").
		Where("wrong_book_item.mastered = ? AND wrong_book_item.next_review_at IS NOT NULL AND wrong_book_item.next_review_at < ?", false, dueDayEnd).
		Order("wrong_book_item.wrong_book_id asc, wrong_book_item.next_review_at asc").
		Find(&items).Error; err != nil {
		return err
	}

	groups := make(map[int64]*dueReminderGroup)
	for _, item := range items {
		if reminderWasSentToday(item, now) {
			continue
		}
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
		group.Items = append(group.Items, item)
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

func nextDailyReminderRun(now time.Time) time.Time {
	next := time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		wrongBookReminderHour,
		wrongBookReminderMinute,
		0,
		0,
		now.Location(),
	)
	if !now.Before(next) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

func reminderDueDayEnd(now time.Time) time.Time {
	return time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
}

func reminderWasSentToday(item model.WrongBookItem, now time.Time) bool {
	if item.ReminderSentAt == nil {
		return false
	}
	sentAt := item.ReminderSentAt.In(now.Location())
	sentDate := time.Date(
		sentAt.Year(), sentAt.Month(), sentAt.Day(),
		0, 0, 0, 0, now.Location(),
	)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return sentDate.Equal(today)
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
	questionCount := len(wrongBookPaperQuestions(group.Items))
	lines := []string{
		fmt.Sprintf("你的错题本“%s”有 %d 道题已到复习时间。", group.Book.Name, questionCount),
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
	pdfData, paperCode, _, err := DefaultWrongBookService.createReviewPaper(
		group.Book.UserID,
		group.Book,
		group.Items,
		false,
	)
	if err != nil {
		return fmt.Errorf("生成当日复习 PDF 失败: %w", err)
	}
	lines = append(
		lines,
		"",
		"试卷编号："+paperCode,
		"打印附件并完成作答后，登录 Bigo 进入对应错题本，点击“上传答卷 AI 阅卷”即可提交。",
		"答对后进入下一复习阶段；答错后会重置为第一阶段，并从第 1 天重新开始。低置信度结果请人工核对。",
	)
	filename := paperExportFilename(group.Book.Name+"-due-review", paperCode, time.Now())
	return s.sendMailWithAttachment(
		group.Book.ReminderEmail,
		fmt.Sprintf("[Bigo] %s 有 %d 道错题待复习", group.Book.Name, questionCount),
		strings.Join(lines, "\n"),
		&mailAttachment{Filename: filename, ContentType: "application/pdf", Data: pdfData},
	)
}

func (s *ReminderService) sendMail(to, subject, body string) error {
	return s.sendMailWithAttachment(to, subject, body, nil)
}

// SendMessage sends a plain-text message through the configured SMTP service.
// All outbound mail is serialized because net/smtp connections are short-lived
// and several scheduled jobs can otherwise compete for provider rate limits.
func (s *ReminderService) SendMessage(to, subject, body string) error {
	if s == nil {
		return errors.New("邮件服务尚未配置")
	}
	s.sendMu.Lock()
	defer s.sendMu.Unlock()
	return s.sendMail(to, subject, body)
}

func (s *ReminderService) SendAttachment(
	to string,
	subject string,
	body string,
	filename string,
	contentType string,
	data []byte,
) error {
	if s == nil {
		return errors.New("邮件服务尚未配置")
	}
	s.sendMu.Lock()
	defer s.sendMu.Unlock()
	return s.sendMailWithAttachment(to, subject, body, &mailAttachment{
		Filename:    filename,
		ContentType: contentType,
		Data:        data,
	})
}

func (s *ReminderService) sendMailWithAttachment(to, subject, body string, attachment *mailAttachment) error {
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
	dialer := &net.Dialer{Timeout: 15 * time.Second}

	var connection net.Conn
	var err error
	if cfg.UseTLS && cfg.SMTPPort == 465 {
		connection, err = tls.DialWithDialer(dialer, "tcp", address, tlsConfig)
	} else {
		connection, err = dialer.Dial("tcp", address)
	}
	if err != nil {
		return err
	}
	if err := connection.SetDeadline(time.Now().Add(90 * time.Second)); err != nil {
		_ = connection.Close()
		return err
	}
	client, err := smtp.NewClient(connection, host)
	if err != nil {
		_ = connection.Close()
		return err
	}
	if cfg.UseTLS && cfg.SMTPPort != 465 {
		if err := client.StartTLS(tlsConfig); err != nil {
			_ = client.Close()
			return err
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
	dataWriter, err := client.Data()
	if err != nil {
		return err
	}
	fromHeader := from
	if name := strings.TrimSpace(cfg.FromName); name != "" {
		fromHeader = fmt.Sprintf("%s <%s>", mime.BEncoding.Encode("UTF-8", name), from)
	}
	headers := []string{
		"From: " + fromHeader,
		"To: " + to,
		"Subject: " + mime.BEncoding.Encode("UTF-8", subject),
		"MIME-Version: 1.0",
	}
	if attachment == nil {
		headers = append(headers, "Content-Type: text/plain; charset=UTF-8", "Content-Transfer-Encoding: 8bit")
		if _, err := io.WriteString(dataWriter, strings.Join(headers, "\r\n")+"\r\n\r\n"+body); err != nil {
			_ = dataWriter.Close()
			return err
		}
	} else {
		mimeWriter := mimeMultipart.NewWriter(dataWriter)
		headers = append(headers, `Content-Type: multipart/mixed; boundary="`+mimeWriter.Boundary()+`"`)
		if _, err := io.WriteString(dataWriter, strings.Join(headers, "\r\n")+"\r\n\r\n"); err != nil {
			_ = dataWriter.Close()
			return err
		}
		textHeader := make(textproto.MIMEHeader)
		textHeader.Set("Content-Type", "text/plain; charset=UTF-8")
		textHeader.Set("Content-Transfer-Encoding", "8bit")
		textPart, err := mimeWriter.CreatePart(textHeader)
		if err != nil {
			_ = dataWriter.Close()
			return err
		}
		if _, err := textPart.Write([]byte(body)); err != nil {
			_ = dataWriter.Close()
			return err
		}
		attachmentHeader := make(textproto.MIMEHeader)
		attachmentHeader.Set("Content-Type", attachment.ContentType+`; name="`+attachment.Filename+`"`)
		attachmentHeader.Set("Content-Disposition", `attachment; filename="`+attachment.Filename+`"`)
		attachmentHeader.Set("Content-Transfer-Encoding", "base64")
		attachmentPart, err := mimeWriter.CreatePart(attachmentHeader)
		if err != nil {
			_ = dataWriter.Close()
			return err
		}
		if err := writeMailAttachment(attachmentPart, attachment); err != nil {
			_ = dataWriter.Close()
			return err
		}
		if err := mimeWriter.Close(); err != nil {
			_ = dataWriter.Close()
			return err
		}
	}
	if err := dataWriter.Close(); err != nil {
		return err
	}
	return client.Quit()
}

func writeBase64MailPart(writer io.Writer, data []byte) error {
	return writeBase64MailReader(writer, bytes.NewReader(data))
}

func writeMailAttachment(writer io.Writer, attachment *mailAttachment) error {
	if attachment == nil {
		return errors.New("邮件附件不能为空")
	}
	if strings.TrimSpace(attachment.FilePath) == "" {
		return writeBase64MailPart(writer, attachment.Data)
	}
	file, err := os.Open(attachment.FilePath)
	if err != nil {
		return err
	}
	defer file.Close()
	return writeBase64MailReader(writer, file)
}

func writeBase64MailReader(writer io.Writer, reader io.Reader) error {
	const sourceLineSize = 57 // 57 bytes become one RFC 2045-compliant 76-character line.
	buffer := make([]byte, sourceLineSize)
	encoded := make([]byte, base64.StdEncoding.EncodedLen(sourceLineSize))
	for {
		readCount, readErr := io.ReadFull(reader, buffer)
		if readErr == io.EOF {
			return nil
		}
		if readErr != nil && readErr != io.ErrUnexpectedEOF {
			return readErr
		}
		encodedLength := base64.StdEncoding.EncodedLen(readCount)
		base64.StdEncoding.Encode(encoded[:encodedLength], buffer[:readCount])
		if _, err := writer.Write(encoded[:encodedLength]); err != nil {
			return err
		}
		if _, err := io.WriteString(writer, "\r\n"); err != nil {
			return err
		}
		if readErr == io.ErrUnexpectedEOF {
			return nil
		}
	}
}
