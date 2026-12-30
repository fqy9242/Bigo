CREATE TABLE IF NOT EXISTS qq_bot_setting (
  id BIGINT NOT NULL PRIMARY KEY, app_id VARCHAR(32) NOT NULL, secret_cipher TEXT NOT NULL,
  enabled TINYINT(1) NOT NULL, updated_at DATETIME(3) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS qq_bot_binding (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  app_id VARCHAR(32) NOT NULL, user_id BIGINT NOT NULL, open_id VARCHAR(128) NULL,
  code_hash CHAR(64) NULL, expires_at DATETIME(3) NULL, bound_at DATETIME(3) NULL,
  daily_pdf TINYINT(1) NOT NULL, daily_digest TINYINT(1) NOT NULL,
  created_at DATETIME(3) NOT NULL, updated_at DATETIME(3) NOT NULL,
  UNIQUE KEY uk_qq_user (app_id, user_id), UNIQUE KEY uk_qq_peer (app_id, open_id),
  UNIQUE KEY uk_qq_code (code_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS weixin_bot_binding (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY, user_id BIGINT NOT NULL,
  bot_id VARCHAR(160) NOT NULL, owner_id VARCHAR(160) NOT NULL,
  base_url VARCHAR(256) NOT NULL, token_cipher TEXT NOT NULL, cursor_cipher MEDIUMTEXT NOT NULL,
  active TINYINT(1) NOT NULL, last_error VARCHAR(180) NOT NULL, last_message_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL, updated_at DATETIME(3) NOT NULL,
  UNIQUE KEY uk_wx_user (user_id), UNIQUE KEY uk_wx_bot (bot_id), UNIQUE KEY uk_wx_owner (owner_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS study_bot_event (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  event_key CHAR(64) NOT NULL, app_id VARCHAR(32) NOT NULL, binding_id BIGINT NOT NULL,
  payload MEDIUMTEXT NOT NULL, state VARCHAR(16) NOT NULL,
  created_at DATETIME(3) NOT NULL, updated_at DATETIME(3) NOT NULL,
  UNIQUE KEY uk_bot_event (event_key), KEY idx_bot_work (app_id,state), KEY idx_bot_received (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS qq_bot_delivery (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  binding_id BIGINT NOT NULL, day CHAR(10) NOT NULL, book_id BIGINT NOT NULL,
  state VARCHAR(16) NOT NULL, attempts INT NOT NULL, last_error VARCHAR(180) NOT NULL,
  created_at DATETIME(3) NOT NULL, updated_at DATETIME(3) NOT NULL,
  UNIQUE KEY uk_qq_delivery (binding_id, day, book_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
