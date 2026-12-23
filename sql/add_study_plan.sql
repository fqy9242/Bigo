CREATE TABLE IF NOT EXISTS study_plan (
 id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
 created_at DATETIME(3) NOT NULL, updated_at DATETIME(3) NOT NULL, deleted_at DATETIME(3) NULL,
 user_id BIGINT NOT NULL, title VARCHAR(160) NOT NULL, kind VARCHAR(16) NOT NULL,
 start_date VARCHAR(10) NOT NULL DEFAULT '', end_date VARCHAR(10) NOT NULL DEFAULT '',
 document_json LONGTEXT NOT NULL, revision BIGINT NOT NULL DEFAULT 1,
 task_count INT NOT NULL DEFAULT 0, done_count INT NOT NULL DEFAULT 0, progress INT NOT NULL DEFAULT 0,
 KEY idx_study_plan_user_updated (user_id,updated_at), KEY idx_study_plan_deleted_at (deleted_at)
) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
