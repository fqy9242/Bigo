CREATE TABLE IF NOT EXISTS memory_card (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  created_at DATETIME(3) NOT NULL, updated_at DATETIME(3) NOT NULL, deleted_at DATETIME(3) NULL,
  user_id BIGINT NOT NULL,
  question TEXT NOT NULL, answer TEXT NOT NULL, ai_answer TINYINT(1) NOT NULL DEFAULT 0,
  topic VARCHAR(40) NOT NULL DEFAULT '', intervals_json VARCHAR(128) NOT NULL, retry_days INT NOT NULL,
  next_review_date CHAR(10) NOT NULL, last_review_date CHAR(10) NOT NULL DEFAULT '',
  streak INT NOT NULL DEFAULT 0, review_count INT NOT NULL DEFAULT 0, revision BIGINT NOT NULL DEFAULT 1,
  KEY idx_memory_owner_due (user_id, next_review_date), KEY idx_memory_card_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
