package service

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/repository"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type qqInbound struct {
	ID      string `json:"id"`
	Content string `json:"content"`
	Author  struct {
		OpenID string `json:"user_openid"`
		Bot    bool   `json:"bot"`
	} `json:"author"`
	Attachments []qqAttachment `json:"attachments"`
	Scene       struct {
		Ext []string `json:"ext"`
	} `json:"message_scene"`
	PlainToken string `json:"plain_token,omitempty"`
	EventTS    string `json:"event_ts,omitempty"`
}
type qqEnvelope struct {
	Op   *int      `json:"op"`
	Type string    `json:"t"`
	Data qqInbound `json:"d"`
}

func (m qqInbound) key(app string) string {
	idx := ""
	for _, value := range m.Scene.Ext {
		if strings.HasPrefix(value, "msg_idx=") {
			idx = value
			break
		}
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join([]string{app, m.Author.OpenID, m.ID, idx}, "\x00"))))
}

// Webhook returns a platform ACK, not the Bigo API envelope. Commit to the
// durable inbox before acknowledging: OCR and PDF production take much longer.
func (s *QQBotService) Webhook(headers http.Header, body []byte) (int, any) {
	q := s.active()
	if q == nil {
		return 503, nil
	}
	if headers.Get("X-Bot-Appid") != q.app {
		return 403, nil
	}
	var envelope qqEnvelope
	if json.Unmarshal(body, &envelope) != nil || envelope.Op == nil {
		return 400, nil
	}
	msg := envelope.Data
	now := time.Now()
	if *envelope.Op == 13 {
		if !qqFresh(msg.EventTS, now) || !qqChallenge.MatchString(msg.PlainToken) {
			return 400, nil
		}
		sig := ed25519.Sign(q.key(), []byte(msg.EventTS+msg.PlainToken))
		return 200, map[string]string{"plain_token": msg.PlainToken, "signature": hex.EncodeToString(sig)}
	}
	if !q.verify(body, headers, now) {
		return 403, nil
	}
	ack := map[string]int{"op": 12, "d": 0}
	if *envelope.Op != 0 || envelope.Type != "C2C_MESSAGE_CREATE" || msg.Author.Bot {
		return 200, ack
	}
	if !qqID.MatchString(msg.Author.OpenID) || msg.ID == "" || len(msg.ID) > 512 {
		return 400, nil
	}
	key := msg.key(q.app)
	// Do not retain unrelated scene metadata or attachment credentials in logs.
	msg.Scene.Ext = nil
	msg.PlainToken, msg.EventTS = "", ""
	raw, err := json.Marshal(msg)
	if err != nil {
		return 400, nil
	}
	sealed, err := s.seal("event:"+key, string(raw))
	if err != nil {
		return 503, nil
	}
	var binding model.QQBotBinding
	err = repository.DB.Select("id").Where("app_id = ? AND open_id = ?", q.app, msg.Author.OpenID).First(&binding).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return 503, nil
	}
	event := model.StudyBotEvent{EventKey: key, AppID: q.app, BindingID: binding.ID, Payload: sealed, State: "pending"}
	if err := repository.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&event).Error; err != nil {
		return 503, nil
	}
	select {
	case s.wake <- struct{}{}:
	default:
	}
	return 200, ack
}

func (s *QQBotService) consumeEvents() {
	tick := time.NewTicker(30 * time.Second)
	cleanup := time.NewTicker(time.Hour)
	for {
		q := s.active()
		if q != nil {
			for i := 0; i < 64 && s.active() == q; i++ {
				worked, err := s.processNext(q)
				if err != nil {
					log.Print("QQ inbox unavailable; retrying later")
					break
				}
				if !worked {
					break
				}
			}
		}
		select {
		case <-s.wake:
		case <-tick.C:
		case now := <-cleanup.C:
			// Don't repeat a possibly committed AI write after an interrupted worker.
			repository.DB.Model(&model.StudyBotEvent{}).Where("state IN ? AND updated_at < ?", []string{"pending", "running"}, now.Add(-time.Hour)).
				Updates(map[string]any{"state": "expired", "payload": ""})
			repository.DB.Where("created_at < ?", now.Add(-7*24*time.Hour)).Delete(&model.StudyBotEvent{})
			repository.DB.Where("created_at < ?", now.Add(-60*24*time.Hour)).Delete(&model.QQBotDelivery{})
			repository.DB.Where("open_id IS NULL AND expires_at < ?", now).Delete(&model.QQBotBinding{})
		}
	}
}

func (s *QQBotService) processNext(q *qqClient) (bool, error) {
	var e model.StudyBotEvent
	err := repository.DB.Where("app_id = ? AND state = ?", q.app, "pending").Order("id").First(&e).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	claim := repository.DB.Model(&model.StudyBotEvent{}).Where("id = ? AND state = ?", e.ID, "pending").Updates(map[string]any{"state": "running", "payload": ""})
	if claim.Error != nil || claim.RowsAffected != 1 {
		return false, claim.Error
	}
	state := "failed"
	raw, err := s.open("event:"+e.EventKey, e.Payload)
	var msg qqInbound
	if err == nil && json.Unmarshal([]byte(raw), &msg) == nil && time.Since(e.CreatedAt) < time.Hour && s.active() == q {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		state, _ = botState(e.ID, s.handleMessage(ctx, q, e.BindingID, msg))
	}
	return true, repository.DB.Model(&model.StudyBotEvent{}).Where("id = ?", e.ID).Update("state", state).Error
}

func botCommand(text string) (cmd, arg string) {
	text = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(text), "/"))
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return "", ""
	}
	return fields[0], strings.TrimSpace(text[len(fields[0]):])
}

func selectBotBook(books []model.WrongBook, arg string) (*model.WrongBook, error) {
	var found *model.WrongBook
	for i := range books {
		b := &books[i]
		match := b.Name == arg
		if strings.HasPrefix(arg, "#") {
			match = arg == "#"+strconv.FormatInt(b.ID, 10)
		}
		if match {
			if found != nil {
				return nil, errors.New("有多个同名本，请用「切换 #编号」")
			}
			found = b
		}
	}
	if found == nil {
		return nil, errors.New("未找到该错题本，默认本未改动。发「错题本」查看名称和编号。")
	}
	return found, nil
}

const qqHelp = "直接发图记错题，或发「记错题 题干」。\n错题本 · 查看列表和当前本\n切换 高数 或 切换 #27 · 切换默认导入本\n今日 · 学习早报\n复习卷 · 获取今日到期试卷\n复习卷 高数 · 只取指定本\n暂停推送 / 开启推送 · 管理早晨消息"

func (s *QQBotService) handleMessage(ctx context.Context, q *qqClient, bindingID int64, msg qqInbound) error {
	peer := msg.Author.OpenID
	reply := func(text string) error { return q.text(ctx, peer, msg.ID, 1, text) }
	cmd, arg := botCommand(msg.Content)
	if cmd == "绑定" && len(msg.Attachments) == 0 {
		if bindingID != 0 {
			return reply("此 QQ 已绑定。更换账号前请先到 Bigo 解除绑定。")
		}
		if _, err := bindQQ(q.app, peer, arg, time.Now()); err != nil {
			return reply(err.Error())
		}
		return reply("绑定成功。每天 06:30 推送复习卷和学习早报，可在账号与安全中调整。\n" + qqHelp)
	}
	if bindingID == 0 {
		return reply("请先登录 Bigo → 账号与安全 → QQ 机器人，生成绑定码后私聊发送「绑定 绑定码」。")
	}
	var b model.QQBotBinding
	if err := repository.DB.Where("id = ? AND app_id = ? AND open_id = ?", bindingID, q.app, peer).First(&b).Error; err != nil {
		return nil
	}
	uid := b.UserID
	if len(msg.Attachments) > 0 || cmd == "记错题" {
		if len(msg.Attachments) == 0 && arg == "" {
			return reply("直接发送题图，或在「记错题」后写上题目。")
		}
		if len(msg.Attachments) > 0 && cmd != "记错题" {
			arg = strings.TrimSpace(msg.Content)
		}
		book, err := DefaultWrongBookService.ensureDefaultImportBook(uid)
		if err != nil {
			return botFailure(reply, "未找到默认导入本，请到错题本页面检查设置。")
		}
		parts, err := q.images(ctx, msg.Attachments)
		if err != nil {
			return botFailure(reply, err.Error())
		}
		if s.active() != q {
			return nil
		}
		// A binding can be revoked while downloading an image.
		active, err := qqBinding(q.app, uid)
		if err != nil || active == nil || active.ID != bindingID {
			return nil
		}
		return botRecord(ctx, uid, *book, arg, parts, reply)
	}
	switch cmd {
	case "补识别":
		return botRetryOCR(ctx, uid, arg, reply)
	case "错题本", "列表", "当前", "切换", "切换错题本":
		return botBookCommand(uid, cmd, arg, reply)
	case "今日", "早报", "今日复习":
		report, err := qqDigest(uid, time.Now().In(userStudyLocation))
		if err != nil {
			return reply("学习早报暂时不可用")
		}
		return reply(report)
	case "复习卷", "试卷", "PDF", "pdf":
		return s.onDemandPapers(ctx, q, b, msg.ID, arg)
	case "暂停推送", "开启推送":
		yes := cmd == "开启推送"
		if err := s.Preferences(uid, yes, yes); err != nil {
			return reply("修改失败，请在账号与安全中检查推送设置。")
		}
		return reply("已" + cmd + "：06:30 复习卷和学习早报。邮箱提醒保持不变。")
	default:
		return reply(qqHelp)
	}
}

func botRecord(ctx context.Context, uid int64, book model.WrongBook, arg string, parts []aiImportFilePart, reply func(string) error) error {
	result, err := DefaultWrongBookService.importWrongBookParts(ctx, uid, book, arg, parts, nil, true)
	if err != nil {
		return botImportFailure(err, book.Name, reply)
	}
	if strings.HasPrefix(result.Reply, pendingReply) && len(result.CreatedItems) > 0 {
		text := "「" + book.Name + "」" + result.Reply
		if next := result.CreatedItems[0].NextReviewAt; next != "" {
			text += "\n下次复习：" + next
		} else {
			text += "\n此本未开启定期复习"
		}
		return &botOutcome{"photo_saved", strings.SplitN(result.Reply, "\n", 2)[0], reply(text)}
	}
	line := strings.SplitN(result.Reply, "\n", 2)[0]
	if len(result.CreatedItems) > 0 {
		first := result.CreatedItems[0]
		line += "\n" + truncateWrongBookRunes(first.Title, 74)
		if first.NextReviewAt != "" {
			line += "\n下次复习：" + first.NextReviewAt
		} else {
			line += "\n此本未开启定期复习"
		}
	}
	return reply("「" + book.Name + "」" + strings.ReplaceAll(line, "**", ""))
}

func botBookCommand(uid int64, cmd, arg string, reply func(string) error) error {
	switch cmd {
	case "错题本", "列表", "当前", "切换", "切换错题本":
		if _, err := DefaultWrongBookService.ensureDefaultImportBook(uid); err != nil {
			return reply("读取默认本失败，请稍后重试。")
		}
		var books []model.WrongBook
		if err := repository.DB.Where("user_id = ?", uid).Order("is_import_default desc,id asc").Find(&books).Error; err != nil {
			return reply("读取错题本失败，请重试。")
		}
		if cmd == "切换" || cmd == "切换错题本" {
			target, err := selectBotBook(books, arg)
			if err != nil {
				return reply(err.Error())
			}
			if _, err := DefaultWrongBookService.SetDefaultImport(uid, target.ID); err != nil {
				return reply("切换未确认，请发「错题本」核对。")
			}
			return reply("默认导入已切换到「" + target.Name + "」。直接发图即可，题库刷题归档不变。")
		}
		lines := []string{"错题本 · 发「切换 #编号」更换默认本"}
		for _, book := range books {
			label := fmt.Sprintf("#%d %s", book.ID, book.Name)
			if book.IsImportDefault {
				label += "（当前）"
			}
			lines = append(lines, label)
		}
		return reply(strings.Join(lines, "\n"))
	}
	return reply("发送「错题本」查看列表，发送「切换 高数」更换默认本。")
}
