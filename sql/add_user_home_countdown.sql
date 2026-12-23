CREATE TABLE IF NOT EXISTS user_home_countdown (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  deleted_at DATETIME(3) NULL,
  user_id BIGINT NOT NULL,
  enabled TINYINT(1) NOT NULL DEFAULT 0,
  title VARCHAR(128) NOT NULL,
  target_date VARCHAR(10) NOT NULL DEFAULT '',
  quotes_json TEXT NOT NULL,
  UNIQUE KEY idx_home_countdown_user (user_id),
  KEY idx_user_home_countdown_deleted_at (deleted_at)
) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
