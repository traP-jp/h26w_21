-- 知恵袋の DB スキーマ。サーバーが起動時に sqldef でこの形に合わせる。
-- ALTER 文は書かず、ここにある CREATE TABLE を書き換える。
-- 列やテーブルの名前の変更、列の削除、型の変更をする前に、必ず docs/migration.md を読むこと。

CREATE TABLE qa_profiles (
  traq_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin PRIMARY KEY,
  display_name VARCHAR(32) NOT NULL,
  bio VARCHAR(1000) NOT NULL DEFAULT ''
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_questions (
  id INT PRIMARY KEY AUTO_INCREMENT,
  author_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  title VARCHAR(120) NOT NULL,
  body MEDIUMTEXT NOT NULL,
  category ENUM('creation', 'programming', 'study', 'life', 'relationship', 'other') CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL,
  status ENUM('open', 'closed') NOT NULL DEFAULT 'open',
  created_at DATETIME(6) NOT NULL,
  updated_at DATETIME(6) NOT NULL,
  last_activity_at DATETIME(6) NOT NULL,
  closed_at DATETIME(6) NULL,
  INDEX qa_questions_created (created_at, id),
  INDEX qa_questions_last_activity (last_activity_at, created_at, id),
  INDEX qa_questions_category_created (category, created_at, id),
  INDEX qa_questions_author_created (author_id, created_at, id),
  INDEX qa_questions_status_created (status, created_at, id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_question_tags (
  question_id INT NOT NULL,
  position SMALLINT UNSIGNED NOT NULL,
  tag VARCHAR(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_bin NOT NULL,
  PRIMARY KEY (question_id, position),
  UNIQUE KEY qa_question_tags_question_tag (question_id, tag),
  INDEX qa_question_tags_tag_question (tag, question_id),
  FOREIGN KEY (question_id) REFERENCES qa_questions (id) ON DELETE RESTRICT
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_answers (
  id INT PRIMARY KEY AUTO_INCREMENT,
  question_id INT NOT NULL,
  author_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  body MEDIUMTEXT NOT NULL,
  hearted TINYINT(1) NOT NULL DEFAULT 0,
  created_at DATETIME(6) NOT NULL,
  updated_at DATETIME(6) NOT NULL,
  FOREIGN KEY (question_id) REFERENCES qa_questions (id) ON DELETE RESTRICT,
  INDEX qa_answers_question_created (question_id, created_at, id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_question_interests (
  question_id INT NOT NULL,
  traq_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  last_read_answer_id INT NOT NULL DEFAULT 0,
  PRIMARY KEY (question_id, traq_id),
  INDEX qa_question_interests_question_created (question_id, created_at, traq_id),
  INDEX qa_question_interests_traq_question (traq_id, question_id),
  FOREIGN KEY (question_id) REFERENCES qa_questions (id) ON DELETE RESTRICT
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_question_stamps (
  question_id INT NOT NULL,
  stamp_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  created_at DATETIME(6) NOT NULL,
  PRIMARY KEY (question_id, stamp_id),
  INDEX qa_question_stamps_question_created (question_id, created_at, stamp_id),
  FOREIGN KEY (question_id) REFERENCES qa_questions (id) ON DELETE RESTRICT
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_question_stamp_members (
  question_id INT NOT NULL,
  stamp_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  traq_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  count INT NOT NULL DEFAULT 1,
  created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  PRIMARY KEY (question_id, stamp_id, traq_id),
  INDEX qa_question_stamp_members_question_stamp_created (question_id, stamp_id, created_at, traq_id),
  FOREIGN KEY (question_id, stamp_id) REFERENCES qa_question_stamps (question_id, stamp_id) ON DELETE RESTRICT
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_answer_stamps (
  answer_id INT NOT NULL,
  stamp_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  created_at DATETIME(6) NOT NULL,
  PRIMARY KEY (answer_id, stamp_id),
  INDEX qa_answer_stamps_answer_created (answer_id, created_at, stamp_id),
  FOREIGN KEY (answer_id) REFERENCES qa_answers (id) ON DELETE RESTRICT
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_answer_stamp_members (
  answer_id INT NOT NULL,
  stamp_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  traq_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  count INT NOT NULL DEFAULT 1,
  created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  PRIMARY KEY (answer_id, stamp_id, traq_id),
  INDEX qa_answer_stamp_members_answer_stamp_created (answer_id, stamp_id, created_at, traq_id),
  FOREIGN KEY (answer_id, stamp_id) REFERENCES qa_answer_stamps (answer_id, stamp_id) ON DELETE RESTRICT
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_question_embeddings (
  question_id INT PRIMARY KEY,
  embedder_id VARCHAR(128) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  source_updated_at DATETIME(6) NOT NULL,
  content_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  dimensions SMALLINT UNSIGNED NOT NULL,
  embedding BLOB NOT NULL,
  updated_at DATETIME(6) NOT NULL,
  FOREIGN KEY (question_id) REFERENCES qa_questions (id) ON DELETE RESTRICT
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_answer_embeddings (
  answer_id INT PRIMARY KEY,
  question_id INT NOT NULL,
  embedder_id VARCHAR(128) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  source_updated_at DATETIME(6) NOT NULL,
  content_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  dimensions SMALLINT UNSIGNED NOT NULL,
  embedding BLOB NOT NULL,
  updated_at DATETIME(6) NOT NULL,
  INDEX qa_answer_embeddings_question (question_id),
  FOREIGN KEY (answer_id) REFERENCES qa_answers (id) ON DELETE RESTRICT,
  FOREIGN KEY (question_id) REFERENCES qa_questions (id) ON DELETE RESTRICT
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_files (
  id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin PRIMARY KEY,
  uploader_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  name VARCHAR(255) NOT NULL,
  mime VARCHAR(255) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  size BIGINT UNSIGNED NOT NULL,
  created_at DATETIME(6) NOT NULL,
  INDEX qa_files_uploader_created (uploader_id, created_at, id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;
