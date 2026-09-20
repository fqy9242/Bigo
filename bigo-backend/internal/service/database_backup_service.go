package service

import (
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"bigo-backend-go/internal/config"
	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

const (
	databaseBackupHour            = 12
	databaseBackupMinute          = 0
	databaseBackupTimeout         = 10 * time.Minute
	databaseBackupInsertBatchSize = 100
)

var backupNumericPattern = regexp.MustCompile(`^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?$`)
var databaseBackupLocation = time.FixedZone("Asia/Shanghai", 8*60*60)

type DataBackupService struct {
	runMu sync.Mutex
}

var DefaultDataBackupService = &DataBackupService{}

func (s *DataBackupService) Start() {
	if s == nil {
		return
	}
	go func() {
		if databaseBackupTimeReached(databaseBackupNow()) {
			if err := s.send(false); err != nil {
				log.Printf("daily database backup catch-up failed: %v", err)
			}
		}
		for {
			now := databaseBackupNow()
			timer := time.NewTimer(nextDailyDatabaseBackupRun(now).Sub(now))
			<-timer.C
			if err := s.send(false); err != nil {
				log.Printf("daily database backup failed: %v", err)
			}
		}
	}()
}

func (s *DataBackupService) SendNow(userID int64) error {
	if err := ensureSystemAdmin(userID); err != nil {
		return err
	}
	if err := validateDatabaseBackupConfig(DefaultReminderService.currentConfig()); err != nil {
		return err
	}
	if !s.runMu.TryLock() {
		return errors.New("已有数据库备份任务正在执行")
	}
	go func() {
		defer s.runMu.Unlock()
		if err := s.sendLocked(true); err != nil {
			log.Printf("manual database backup failed: %v", err)
		}
	}()
	return nil
}

func (s *DataBackupService) List(userID int64) ([]dto.DataBackupRunVO, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	var runs []model.SystemDataBackupRun
	if err := repository.DB.Order("created_at DESC, id DESC").Limit(50).Find(&runs).Error; err != nil {
		return nil, err
	}
	result := make([]dto.DataBackupRunVO, 0, len(runs))
	for _, run := range runs {
		result = append(result, dataBackupRunVO(run))
	}
	return result, nil
}

func (s *DataBackupService) OpenDownload(userID, backupID int64) (*model.SystemDataBackupRun, io.ReadCloser, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, nil, err
	}
	var run model.SystemDataBackupRun
	if err := repository.DB.First(&run, backupID).Error; err != nil {
		return nil, nil, errors.New("备份记录不存在")
	}
	if strings.TrimSpace(run.ObjectKey) == "" {
		return nil, nil, errors.New("该备份没有可下载文件")
	}
	body, err := DefaultStorageService.OpenPrivateFile(run.ObjectKey)
	if err != nil {
		return nil, nil, err
	}
	return &run, body, nil
}

func (s *DataBackupService) send(manual bool) error {
	if s == nil {
		return errors.New("数据库备份服务未初始化")
	}
	if !s.runMu.TryLock() {
		return errors.New("已有数据库备份任务正在执行")
	}
	defer s.runMu.Unlock()
	return s.sendLocked(manual)
}

func (s *DataBackupService) sendLocked(manual bool) error {
	cfg := DefaultReminderService.currentConfig()
	if err := validateDatabaseBackupConfig(cfg); err != nil {
		return err
	}
	recipient := strings.TrimSpace(cfg.BackupRecipient)

	now := databaseBackupNow()
	backupDate := now.Format("2006-01-02")
	if !manual {
		var successfulRuns int64
		if err := repository.DB.Model(&model.SystemDataBackupRun{}).
			Where("backup_date = ? AND status IN ?", backupDate, []string{"success", "warning"}).
			Count(&successfulRuns).Error; err != nil {
			return err
		}
		if successfulRuns > 0 {
			return nil
		}
	}

	run := model.SystemDataBackupRun{
		BackupDate: backupDate,
		Recipient:  recipient,
		Status:     "running",
		Manual:     manual,
	}
	if err := repository.DB.Create(&run).Error; err != nil {
		return err
	}

	filename, objectKey, fileSize, err := s.createStoreAndNotify(recipient, now)
	completedAt := databaseBackupNow()
	updates := map[string]any{
		"completed_at": completedAt,
		"filename":     filename,
		"file_size":    fileSize,
		"object_key":   objectKey,
	}
	if err != nil && strings.TrimSpace(objectKey) == "" {
		updates["status"] = "failed"
		updates["error_message"] = truncateWrongBookRunes(err.Error(), 2000)
	} else if err != nil {
		updates["status"] = "warning"
		updates["error_message"] = truncateWrongBookRunes(err.Error(), 2000)
	} else {
		updates["status"] = "success"
		updates["error_message"] = ""
	}
	if updateErr := repository.DB.Model(&model.SystemDataBackupRun{}).Where("id = ?", run.ID).Updates(updates).Error; updateErr != nil {
		if err == nil {
			return updateErr
		}
		log.Printf("failed to update database backup run %d: %v", run.ID, updateErr)
	}
	if err != nil && strings.TrimSpace(objectKey) != "" {
		log.Printf("database backup %d stored but notification failed: %v", run.ID, err)
		return nil
	}
	return err
}

func validateDatabaseBackupConfig(cfg config.EmailConfig) error {
	if !cfg.Enabled() {
		return errors.New("邮件服务尚未配置")
	}
	if !cfg.BackupEnabled {
		return errors.New("数据库自动备份尚未启用")
	}
	if !isValidEmail(strings.TrimSpace(cfg.BackupRecipient)) {
		return errors.New("数据库备份通知邮箱无效")
	}
	return nil
}

func (s *DataBackupService) createStoreAndNotify(recipient string, generatedAt time.Time) (string, string, int64, error) {
	tempFile, err := os.CreateTemp("", "bigo-database-backup-*.sql.gz")
	if err != nil {
		return "", "", 0, fmt.Errorf("创建数据库备份临时文件失败: %w", err)
	}
	tempPath := tempFile.Name()
	defer os.Remove(tempPath)

	ctx, cancel := context.WithTimeout(context.Background(), databaseBackupTimeout)
	defer cancel()
	if err := writeCompressedDatabaseBackup(ctx, tempFile, generatedAt); err != nil {
		_ = tempFile.Close()
		return "", "", 0, err
	}
	if err := tempFile.Sync(); err != nil {
		_ = tempFile.Close()
		return "", "", 0, fmt.Errorf("同步数据库备份失败: %w", err)
	}
	if err := tempFile.Close(); err != nil {
		return "", "", 0, fmt.Errorf("关闭数据库备份失败: %w", err)
	}
	info, err := os.Stat(tempPath)
	if err != nil {
		return "", "", 0, err
	}
	backupReader, err := os.Open(tempPath)
	if err != nil {
		return "", "", info.Size(), fmt.Errorf("读取数据库备份失败: %w", err)
	}
	defer backupReader.Close()
	filename := fmt.Sprintf("bigo-database-%s.sql.gz", generatedAt.Format("20060102-150405"))
	objectKey, err := DefaultStorageService.UploadPrivateSystemBackup(
		filename,
		"application/gzip",
		backupReader,
		info.Size(),
	)
	if err != nil {
		return filename, "", info.Size(), fmt.Errorf("保存数据库备份到私有存储失败: %w", err)
	}
	body := strings.Join([]string{
		"Bigo 数据库自动备份已完成。",
		"",
		"生成时间：" + generatedAt.Format("2006-01-02 15:04:05"),
		fmt.Sprintf("压缩大小：%.2f MB", float64(info.Size())/1024/1024),
		"文件格式：MySQL SQL（gzip 压缩）",
		"",
		"备份已保存到系统私有存储。为保护用户数据，邮件不附带数据库文件。",
		"请登录 Bigo 管理后台的“邮件设置”页面查看并下载备份。",
	}, "\n")
	if err := DefaultReminderService.sendMail(
		recipient,
		"[Bigo] 数据库备份完成 "+generatedAt.Format("2006-01-02"),
		body,
	); err != nil {
		return filename, objectKey, info.Size(), fmt.Errorf("发送数据库备份通知失败: %w", err)
	}
	return filename, objectKey, info.Size(), nil
}

func dataBackupRunVO(run model.SystemDataBackupRun) dto.DataBackupRunVO {
	completedAt := ""
	if run.CompletedAt != nil {
		completedAt = run.CompletedAt.In(databaseBackupLocation).Format("2006-01-02 15:04:05")
	}
	return dto.DataBackupRunVO{
		ID:           run.ID,
		BackupDate:   run.BackupDate,
		Recipient:    run.Recipient,
		Status:       run.Status,
		Filename:     run.Filename,
		FileSize:     run.FileSize,
		ErrorMessage: run.ErrorMessage,
		Manual:       run.Manual,
		CreatedAt:    run.CreatedAt.In(databaseBackupLocation).Format("2006-01-02 15:04:05"),
		CompletedAt:  completedAt,
		Downloadable: strings.TrimSpace(run.ObjectKey) != "",
	}
}

func databaseBackupNow() time.Time {
	return time.Now().In(databaseBackupLocation)
}

func nextDailyDatabaseBackupRun(now time.Time) time.Time {
	next := time.Date(now.Year(), now.Month(), now.Day(), databaseBackupHour, databaseBackupMinute, 0, 0, now.Location())
	if !now.Before(next) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

func databaseBackupTimeReached(now time.Time) bool {
	todayRun := time.Date(now.Year(), now.Month(), now.Day(), databaseBackupHour, databaseBackupMinute, 0, 0, now.Location())
	return !now.Before(todayRun)
}

func writeCompressedDatabaseBackup(ctx context.Context, destination io.Writer, generatedAt time.Time) error {
	if repository.DB == nil {
		return errors.New("数据库尚未初始化")
	}
	database, err := repository.DB.DB()
	if err != nil {
		return err
	}
	gzipWriter, err := gzip.NewWriterLevel(destination, gzip.BestSpeed)
	if err != nil {
		return fmt.Errorf("初始化数据库备份压缩失败: %w", err)
	}
	gzipWriter.Name = fmt.Sprintf("bigo-database-%s.sql", generatedAt.Format("20060102-150405"))
	gzipWriter.ModTime = generatedAt
	if err := writeMySQLDatabaseBackup(ctx, database, gzipWriter, generatedAt); err != nil {
		_ = gzipWriter.Close()
		return err
	}
	if err := gzipWriter.Close(); err != nil {
		return fmt.Errorf("压缩数据库备份失败: %w", err)
	}
	return nil
}

func writeMySQLDatabaseBackup(ctx context.Context, database *sql.DB, writer io.Writer, generatedAt time.Time) error {
	transaction, err := database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return fmt.Errorf("开始数据库一致性快照失败: %w", err)
	}
	defer transaction.Rollback()

	var databaseName string
	if err := transaction.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&databaseName); err != nil {
		return fmt.Errorf("读取数据库名称失败: %w", err)
	}
	tableRows, err := transaction.QueryContext(ctx, `
		SELECT TABLE_NAME
		FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_TYPE = 'BASE TABLE'
		ORDER BY TABLE_NAME`)
	if err != nil {
		return fmt.Errorf("读取数据库表清单失败: %w", err)
	}
	var tables []string
	for tableRows.Next() {
		var table string
		if err := tableRows.Scan(&table); err != nil {
			_ = tableRows.Close()
			return err
		}
		tables = append(tables, table)
	}
	if err := tableRows.Close(); err != nil {
		return err
	}
	if err := tableRows.Err(); err != nil {
		return err
	}

	header := fmt.Sprintf(
		"-- Bigo database backup\n-- Database: %s\n-- Generated at: %s\n\nSET NAMES utf8mb4;\nSET FOREIGN_KEY_CHECKS=0;\nSET UNIQUE_CHECKS=0;\n\n",
		databaseName,
		generatedAt.Format("2006-01-02 15:04:05 -07:00"),
	)
	if _, err := io.WriteString(writer, header); err != nil {
		return err
	}
	for _, table := range tables {
		if err := writeMySQLTableBackup(ctx, transaction, writer, table); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(writer, "SET UNIQUE_CHECKS=1;\nSET FOREIGN_KEY_CHECKS=1;\n"); err != nil {
		return err
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("结束数据库一致性快照失败: %w", err)
	}
	return nil
}

func writeMySQLTableBackup(ctx context.Context, transaction *sql.Tx, writer io.Writer, table string) error {
	identifier := quoteBackupIdentifier(table)
	var returnedTable, createStatement string
	if err := transaction.QueryRowContext(ctx, "SHOW CREATE TABLE "+identifier).Scan(&returnedTable, &createStatement); err != nil {
		return fmt.Errorf("读取表 %s 结构失败: %w", table, err)
	}
	if _, err := fmt.Fprintf(writer, "-- Table: %s\nDROP TABLE IF EXISTS %s;\n%s;\n\n", table, identifier, createStatement); err != nil {
		return err
	}

	rows, err := transaction.QueryContext(ctx, "SELECT * FROM "+identifier)
	if err != nil {
		return fmt.Errorf("读取表 %s 数据失败: %w", table, err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return err
	}
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return err
	}
	if len(columns) == 0 {
		return nil
	}
	quotedColumns := make([]string, len(columns))
	for index, column := range columns {
		quotedColumns[index] = quoteBackupIdentifier(column)
	}
	rowInBatch := 0
	for rows.Next() {
		values := make([]any, len(columns))
		destinations := make([]any, len(columns))
		for index := range values {
			destinations[index] = &values[index]
		}
		if err := rows.Scan(destinations...); err != nil {
			return err
		}
		if rowInBatch == 0 {
			if _, err := fmt.Fprintf(writer, "INSERT INTO %s (%s) VALUES\n", identifier, strings.Join(quotedColumns, ",")); err != nil {
				return err
			}
		} else if _, err := io.WriteString(writer, ",\n"); err != nil {
			return err
		}
		literals := make([]string, len(values))
		for index, value := range values {
			literals[index] = backupSQLLiteral(value, columnTypes[index].DatabaseTypeName())
		}
		if _, err := fmt.Fprintf(writer, "(%s)", strings.Join(literals, ",")); err != nil {
			return err
		}
		rowInBatch++
		if rowInBatch == databaseBackupInsertBatchSize {
			if _, err := io.WriteString(writer, ";\n"); err != nil {
				return err
			}
			rowInBatch = 0
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if rowInBatch > 0 {
		if _, err := io.WriteString(writer, ";\n"); err != nil {
			return err
		}
	}
	_, err = io.WriteString(writer, "\n")
	return err
}

func quoteBackupIdentifier(value string) string {
	return "`" + strings.ReplaceAll(value, "`", "``") + "`"
}

func backupSQLLiteral(value any, databaseType string) string {
	if value == nil {
		return "NULL"
	}
	switch typed := value.(type) {
	case []byte:
		return backupBytesSQLLiteral(typed, databaseType)
	case string:
		return quoteBackupSQLString(typed)
	case time.Time:
		if strings.EqualFold(databaseType, "DATE") {
			return quoteBackupSQLString(typed.Format("2006-01-02"))
		}
		return quoteBackupSQLString(typed.Format("2006-01-02 15:04:05.999999"))
	case bool:
		if typed {
			return "1"
		}
		return "0"
	case int:
		return strconv.Itoa(typed)
	case int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return fmt.Sprint(typed)
	case float32:
		return strconv.FormatFloat(float64(typed), 'g', -1, 32)
	case float64:
		return strconv.FormatFloat(typed, 'g', -1, 64)
	default:
		return quoteBackupSQLString(fmt.Sprint(typed))
	}
}

func backupBytesSQLLiteral(value []byte, databaseType string) string {
	if len(value) == 0 {
		return "''"
	}
	typeName := strings.ToUpper(strings.TrimSpace(databaseType))
	if isBackupNumericDatabaseType(typeName) {
		number := string(value)
		if backupNumericPattern.MatchString(number) {
			return number
		}
	}
	if strings.Contains(typeName, "BINARY") || strings.Contains(typeName, "BLOB") || typeName == "BIT" {
		return "X'" + strings.ToUpper(hex.EncodeToString(value)) + "'"
	}
	return quoteBackupSQLString(string(value))
}

func isBackupNumericDatabaseType(value string) bool {
	switch value {
	case "TINYINT", "SMALLINT", "MEDIUMINT", "INT", "INTEGER", "BIGINT", "DECIMAL", "NUMERIC", "FLOAT", "DOUBLE", "REAL", "YEAR":
		return true
	default:
		return false
	}
}

func quoteBackupSQLString(value string) string {
	replacer := strings.NewReplacer(
		"\\", "\\\\",
		"\x00", "\\0",
		"\n", "\\n",
		"\r", "\\r",
		"'", "\\'",
		"\x1a", "\\Z",
	)
	return "'" + replacer.Replace(value) + "'"
}
