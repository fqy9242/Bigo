package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math/big"
	"strings"
	"sync"
	"time"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
	"bigo-backend-go/pkg/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const recoveryReset = "password_reset"
const recoveryBind = "bind_email"

var errRecoveryCode = errors.New("验证码无效或已过期，请重新获取")

type recoveryWindow struct {
	Started time.Time
	Count   int
}
type recoveryEmail struct{ ChallengeID, Recipient, Code, Purpose string }
type AuthRecoveryService struct {
	mu      sync.Mutex
	windows map[string]recoveryWindow
	now     func() time.Time
	enabled func() bool
	send    func(recoveryEmail) error
}

var DefaultAuthRecoveryService = &AuthRecoveryService{}
var recoveryMailQueue = make(chan recoveryEmail, 16)
var recoveryMailOnce sync.Once

func (s *AuthRecoveryService) clock() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}
func (s *AuthRecoveryService) allowRequest(account, ip string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.windows == nil {
		s.windows = make(map[string]recoveryWindow)
	}
	now := s.clock()
	if len(s.windows) > 8192 {
		for key, w := range s.windows {
			if now.Sub(w.Started) > 15*time.Minute {
				delete(s.windows, key)
			}
		}
	}
	if len(s.windows) > 16384 {
		return false
	}
	keys := []string{"account:" + strings.ToLower(account), "ip:" + ip}
	limits := []int{1, 10}
	periods := []time.Duration{time.Minute, 10 * time.Minute}
	for i, key := range keys {
		w := s.windows[key]
		if now.Sub(w.Started) < periods[i] && w.Count >= limits[i] {
			return false
		}
	}
	for i, key := range keys {
		w := s.windows[key]
		if now.Sub(w.Started) >= periods[i] {
			w = recoveryWindow{Started: now}
		}
		w.Count++
		s.windows[key] = w
	}
	return true
}
func validateRecoveryPassword(password, confirmation string) error {
	if password != confirmation {
		return errors.New("两次输入的新密码不一致")
	}
	if len(password) < 8 || len(password) > 72 || strings.TrimSpace(password) != password {
		return errors.New("密码需为8至72字节，首尾请勿使用空格")
	}
	return nil
}
func recoveryAddress(user model.UserAccount) string {
	if isValidEmail(user.RecoveryEmail) {
		return user.RecoveryEmail
	}
	if isValidEmail(user.Account) {
		return user.Account
	}
	return ""
}
func (s *AuthRecoveryService) Security(userID int64) (*dto.AccountSecurityVO, error) {
	var user model.UserAccount
	if userID <= 0 {
		return nil, errors.New("请先登录")
	}
	if err := repository.DB.First(&user, userID).Error; err != nil {
		return nil, err
	}
	return &dto.AccountSecurityVO{Account: user.Account, RecoveryEmail: recoveryAddress(user)}, nil
}
func (s *AuthRecoveryService) Request(userID int64, req dto.RecoveryCodeRequest, ip string) (*dto.RecoveryCodeVO, error) {
	purpose := recoveryReset
	key := strings.TrimSpace(req.Account)
	if userID > 0 {
		purpose = recoveryBind
		key = fmt.Sprintf("bind:%d", userID)
	}
	if key == "" || len(key) > 64 {
		return nil, errors.New("请输入有效账号")
	}
	enabled := DefaultReminderService.currentConfig().Enabled()
	if s.enabled != nil {
		enabled = s.enabled()
	}
	if !enabled {
		return nil, errors.New("邮件服务尚未配置，请联系管理员")
	}
	if !s.allowRequest(key, ip) {
		return nil, errors.New("操作频繁，请稍后再试")
	}
	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		return nil, err
	}
	publicID := hex.EncodeToString(buffer)
	n, err := rand.Int(rand.Reader, big.NewInt(100000000))
	if err != nil {
		return nil, err
	}
	code := fmt.Sprintf("%08d", n.Int64())
	hash, err := utils.PasswordHash(code)
	if err != nil {
		return nil, err
	}
	result := &dto.RecoveryCodeVO{ChallengeID: publicID, ExpiresIn: 600, Message: "若账号存在且已设置找回邮箱，验证码将发送到邮箱，10分钟内有效。"}
	var user model.UserAccount
	query := repository.DB.Where("account = ?", key)
	if userID > 0 {
		query = repository.DB.Where("id = ?", userID)
	}
	err = query.First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) && userID == 0 {
		return result, nil
	}
	if err != nil {
		return nil, err
	}
	address := recoveryAddress(user)
	if userID > 0 {
		if !utils.PasswordVerify(req.CurrentPassword, user.Password) {
			return nil, errors.New("当前密码错误")
		}
		address = strings.TrimSpace(req.Email)
		if !isValidEmail(address) || len(address) > 254 {
			return nil, errors.New("请输入有效邮箱")
		}
		result.Message = "验证码已受理，请在新邮箱中查看后完成绑定。"
	}
	if address == "" {
		return result, nil
	}
	now := s.clock()
	challenge := model.AuthRecoveryChallenge{PublicID: publicID, UserID: user.ID, Purpose: purpose, Email: address, CodeHash: hash, ExpiresAt: now.Add(10 * time.Minute)}
	if err := repository.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.AuthRecoveryChallenge{}).Where("user_id = ? AND purpose = ? AND consumed_at IS NULL", user.ID, purpose).Update("consumed_at", now).Error; err != nil {
			return err
		}
		return tx.Create(&challenge).Error
	}); err != nil {
		return nil, err
	}
	mail := recoveryEmail{publicID, address, code, purpose}
	if s.send != nil {
		err = s.send(mail)
	} else {
		err = queueRecoveryEmail(mail)
	}
	if err != nil {
		_ = repository.DB.Model(&challenge).Update("consumed_at", now).Error
		// Keep the public response identical for existing and nonexistent accounts.
		if userID > 0 {
			return nil, errors.New("验证码暂未发送，请稍后重试")
		}
	}
	return result, nil
}
func queueRecoveryEmail(mail recoveryEmail) error {
	recoveryMailOnce.Do(func() {
		go func() {
			for mail := range recoveryMailQueue {
				var challenge model.AuthRecoveryChallenge
				if err := repository.DB.Where("public_id = ? AND consumed_at IS NULL AND expires_at > ?", mail.ChallengeID, time.Now()).First(&challenge).Error; err != nil {
					continue
				}
				purpose := "重置登录密码"
				if mail.Purpose == recoveryBind {
					purpose = "绑定找回邮箱"
				}
				body := fmt.Sprintf("您正在%s。\n\n验证码：%s\n\n验证码10分钟内有效，仅可使用一次。若非本人操作，请忽略本邮件。", purpose, mail.Code)
				if err := DefaultReminderService.SendMessage(mail.Recipient, "Bigo - "+purpose, body); err != nil {
					log.Printf("[account-recovery] email delivery failed for challenge %s", mail.ChallengeID)
					_ = repository.DB.Model(&model.AuthRecoveryChallenge{}).Where("public_id = ?", mail.ChallengeID).Update("consumed_at", time.Now()).Error
				}
			}
		}()
	})
	select {
	case recoveryMailQueue <- mail:
		return nil
	default:
		return errors.New("邮件队列繁忙")
	}
}
func validRecoveryCode(value string) bool {
	if len(value) != 8 {
		return false
	}
	for _, ch := range value {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}
func (s *AuthRecoveryService) Confirm(userID int64, req dto.ConfirmRecoveryRequest) error {
	if len(req.ChallengeID) != 32 || !validRecoveryCode(req.Code) {
		return errRecoveryCode
	}
	purpose := recoveryReset
	if userID > 0 {
		purpose = recoveryBind
	} else {
		if err := validateRecoveryPassword(req.Password, req.ConfirmPassword); err != nil {
			return err
		}
	}
	var verdict error
	err := repository.DB.Transaction(func(tx *gorm.DB) error {
		var challenge model.AuthRecoveryChallenge
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("public_id = ? AND purpose = ?", req.ChallengeID, purpose).First(&challenge).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			verdict = errRecoveryCode
			return nil
		}
		if err != nil {
			return err
		}
		if challenge.ConsumedAt != nil || !s.clock().Before(challenge.ExpiresAt) || challenge.Attempts >= 5 || (userID > 0 && challenge.UserID != userID) {
			verdict = errRecoveryCode
			return nil
		}
		if !utils.PasswordVerify(req.Code, challenge.CodeHash) {
			verdict = errRecoveryCode
			return tx.Model(&challenge).Update("attempts", gorm.Expr("attempts + 1")).Error
		}
		var user model.UserAccount
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, challenge.UserID).Error; err != nil {
			return err
		}
		updates := map[string]interface{}{"recovery_email": challenge.Email}
		if purpose == recoveryReset {
			passwordHash, err := utils.PasswordHash(req.Password)
			if err != nil {
				return err
			}
			updates = map[string]interface{}{"password": passwordHash}
		}
		if err := tx.Model(&user).Updates(updates).Error; err != nil {
			return err
		}
		if purpose == recoveryReset {
			if err := tx.Model(&model.AuthTokenSession{}).Where("user_id = ? AND revoked = ?", user.ID, false).Update("revoked", true).Error; err != nil {
				return err
			}
		}
		return tx.Model(&model.AuthRecoveryChallenge{}).Where("user_id = ? AND consumed_at IS NULL", user.ID).Update("consumed_at", s.clock()).Error
	})
	if err != nil {
		return err
	}
	return verdict
}
func (s *AuthRecoveryService) ChangePassword(userID int64, req dto.ChangePasswordRequest) error {
	if userID <= 0 {
		return errors.New("请先登录")
	}
	if err := validateRecoveryPassword(req.Password, req.ConfirmPassword); err != nil {
		return err
	}
	return repository.DB.Transaction(func(tx *gorm.DB) error {
		var user model.UserAccount
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, userID).Error; err != nil {
			return err
		}
		if !utils.PasswordVerify(req.CurrentPassword, user.Password) {
			return errors.New("当前密码错误")
		}
		hash, err := utils.PasswordHash(req.Password)
		if err != nil {
			return err
		}
		if err := tx.Model(&user).Update("password", hash).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.AuthTokenSession{}).Where("user_id = ? AND revoked = ?", userID, false).Update("revoked", true).Error; err != nil {
			return err
		}
		return tx.Model(&model.AuthRecoveryChallenge{}).Where("user_id = ? AND consumed_at IS NULL", userID).Update("consumed_at", s.clock()).Error
	})
}
