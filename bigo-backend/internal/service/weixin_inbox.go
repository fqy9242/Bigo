package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/repository"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const wxApp = "weixin"

func (s *WeixinBotService) run(id int64) {
	s.mu.Lock()
	if s.workers[id] != nil {
		s.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.workers[id] = cancel
	s.mu.Unlock()
	defer func() {
		cancel()
		s.mu.Lock()
		delete(s.workers, id)
		s.mu.Unlock()
	}()
	var b model.WeixinBinding
	if err := repository.DB.Table("weixin_bot_binding AS b").Select("b.*").
		Joins("JOIN user_account u ON u.id=b.user_id AND u.deleted_at IS NULL").
		Where("b.id = ? AND active = ?", id, true).First(&b).Error; err != nil {
		return
	}
	token, err := s.open(wxScope(b.UserID, b.BotID, "token"), b.TokenCipher)
	if err != nil || token == "" {
		s.offline(id, "微信凭据读取失败，请重新扫码")
		return
	}
	cursor := ""
	if b.CursorCipher != "" {
		cursor, err = s.open(wxScope(b.UserID, b.BotID, "cursor"), b.CursorCipher)
		if err != nil {
			s.offline(id, "微信接收进度异常，请重新扫码")
			return
		}
	}
	delay := time.Second
	for ctx.Err() == nil {
		if err := s.drain(ctx, b, token); err != nil {
			if errors.Is(err, errWXExpired) {
				s.offline(id, errWXExpired.Error())
				return
			}
			if ctx.Err() == nil {
				log.Printf("Weixin inbox unavailable: binding %d", id)
			}
			return
		}
		var batch wxBatch
		err = s.client.call(ctx, b.BaseURL, "getupdates", token, map[string]any{"get_updates_buf": cursor}, &batch)
		if ctx.Err() != nil {
			return
		}
		if errors.Is(err, errWXExpired) {
			s.offline(id, errWXExpired.Error())
			return
		}
		if err != nil && !errors.Is(err, context.DeadlineExceeded) {
			if delay == time.Second {
				repository.DB.Model(&b).Update("last_error", "微信连接暂时中断，正在重连")
			}
			delay = min(time.Minute, delay*2)
		} else {
			if delay > time.Second {
				repository.DB.Model(&b).Update("last_error", "")
			}
			delay = time.Second
			if len(batch.Messages) > 0 || batch.Cursor != "" && batch.Cursor != cursor {
				if err := s.enqueue(ctx, b, batch); err != nil {
					return
				}
				if batch.Cursor != "" {
					cursor = batch.Cursor
				}
				if len(batch.Messages) > 0 {
					continue
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}

func (s *WeixinBotService) offline(id int64, reason string) {
	repository.DB.Model(&model.WeixinBinding{}).Where("id = ?", id).
		Updates(map[string]any{"active": false, "last_error": reason, "token_cipher": "", "cursor_cipher": ""})
}

func wxAccept(b model.WeixinBinding, m wxMessage) bool {
	if b.OwnerID == "" || m.From != b.OwnerID || m.Group != "" || m.Type != 1 || m.State == 1 || len(m.Items) == 0 {
		return false
	}
	// Don't import a backlog from a previous binding.
	if m.Created > 0 && m.Created < b.CreatedAt.Add(-5*time.Second).UnixMilli() {
		return false
	}
	return true
}

func wxMessageKey(b model.WeixinBinding, m wxMessage) string {
	id := strings.Trim(string(m.ID), "\"")
	if id == "" || id == "null" || id == "0" {
		id = m.ClientID
	}
	if id == "" {
		raw, _ := json.Marshal(m.Items)
		id = fmt.Sprintf("%d:%x", m.Created, sha256.Sum256(raw))
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(wxScope(b.UserID, b.BotID, id))))
}

// The cursor advances only when the entire batch is durable. Replayed
// updates will hit the unique event key instead of resetting a review twice.
func (s *WeixinBotService) enqueue(ctx context.Context, b model.WeixinBinding, batch wxBatch) error {
	return repository.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var live model.WeixinBinding
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where("id = ? AND active = ?", b.ID, true).First(&live).Error; err != nil {
			return err
		}
		for _, m := range batch.Messages {
			if !wxAccept(b, m) {
				continue
			}
			raw, err := json.Marshal(m)
			if err != nil {
				return err
			}
			key := wxMessageKey(b, m)
			cipher, err := s.seal("event:"+key, string(raw))
			if err != nil {
				return err
			}
			row := model.StudyBotEvent{EventKey: key, AppID: wxApp, BindingID: b.ID, Payload: cipher, State: "pending"}
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
				return err
			}
		}
		if batch.Cursor == "" {
			return nil
		}
		cursor, err := s.seal(wxScope(b.UserID, b.BotID, "cursor"), batch.Cursor)
		if err != nil {
			return err
		}
		return tx.Model(&b).Update("cursor_cipher", cursor).Error
	})
}

func (s *WeixinBotService) drain(ctx context.Context, b model.WeixinBinding, token string) error {
	for ctx.Err() == nil {
		var event model.StudyBotEvent
		err := repository.DB.Where("app_id = ? AND binding_id = ? AND state = ?", wxApp, b.ID, "pending").Order("id").First(&event).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		claim := repository.DB.Model(&model.StudyBotEvent{}).Where("id = ? AND state = ?", event.ID, "pending").Updates(map[string]any{"state": "running", "payload": ""})
		if claim.Error != nil {
			return claim.Error
		}
		if claim.RowsAffected == 0 {
			continue
		}
		raw, err := s.open("event:"+event.EventKey, event.Payload)
		var m wxMessage
		if err != nil || json.Unmarshal([]byte(raw), &m) != nil || !wxAccept(b, m) {
			return errWXDB
		}
		work, cancel := context.WithTimeout(ctx, 10*time.Minute)
		err = s.handle(work, b, token, m)
		cancel()
		state, reason := botState(event.ID, err)
		repository.DB.Model(&model.StudyBotEvent{}).Where("id = ?", event.ID).Update("state", state)
		repository.DB.Model(&b).Updates(map[string]any{"last_error": reason, "last_message_at": time.Now()})
		if errors.Is(err, errWXExpired) {
			return err
		}
	}
	return ctx.Err()
}

func (s *WeixinBotService) handle(ctx context.Context, b model.WeixinBinding, token string, msg wxMessage) error {
	if !wxAccept(b, msg) {
		return nil
	}
	reply := func(text string) error { return s.client.reply(ctx, b.BaseURL, token, msg, text) }
	var images []wxImage
	var text []string
	for _, item := range msg.Items {
		switch item.Type {
		case 2:
			images = append(images, item.Image)
		case 1:
			text = append(text, item.Text.Value)
		}
	}
	message := strings.TrimSpace(strings.Join(text, "\n"))
	cmd, arg := botCommand(message)
	// Picture alone is a complete command. A caption can never switch books.
	if len(images) == 0 && cmd != "记错题" {
		switch cmd {
		case "补识别":
			return botRetryOCR(ctx, b.UserID, arg, reply)
		case "错题本", "当前", "列表", "切换", "切换错题本":
			return botBookCommand(b.UserID, cmd, arg, reply)
		case "今日", "早报":
			report, err := qqDigest(b.UserID, time.Now())
			if err != nil {
				return reply("暂时无法加载早报")
			}
			return reply(report)
		}
		return reply("直接发一张题图即可记录，不用打字。\n「错题本」查看当前本；「切换 高数」更换默认本。")
	}
	if len(images) > 6 {
		return botFailure(reply, "一次最多 6 张，请分开发送。")
	}
	if cmd == "记错题" {
		message = arg
	}
	if len(images) == 0 && message == "" {
		return reply("直接发图即可记错题。")
	}
	book, err := DefaultWrongBookService.ensureDefaultImportBook(b.UserID)
	if err != nil {
		return botFailure(reply, "读取默认导入本失败，请在 Bigo 错题本检查。")
	}
	var parts []aiImportFilePart
	for i, img := range images {
		part, err := s.client.image(ctx, img, i)
		if err != nil {
			return botFailure(reply, err.Error())
		}
		parts = append(parts, part)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return botRecord(ctx, b.UserID, *book, message, parts, reply)
}
