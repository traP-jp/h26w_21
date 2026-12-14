-- 知恵袋の DB スキーマ。サーバーが起動時に sqldef でこの形に合わせる。
-- ALTER 文は書かず、ここにある CREATE TABLE を書き換える。
-- 列やテーブルの名前の変更、列の削除、型の変更をする前に、必ず docs/migration.md を読むこと。

CREATE TABLE qa_profiles (
  traq_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin PRIMARY KEY,
  display_name VARCHAR(32) NOT NULL
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_questions (
  id INT PRIMARY KEY AUTO_INCREMENT,
  author_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  title VARCHAR(120) NOT NULL,
  body MEDIUMTEXT NOT NULL,
  category ENUM('algorithm', 'SysAd', 'graphics', 'sound', 'CTF', 'game', 'kaggle', 'Univ', '日常') CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL,
  status ENUM('open', 'closed') NOT NULL DEFAULT 'open',
  created_at DATETIME(6) NOT NULL,
  updated_at DATETIME(6) NOT NULL,
  INDEX qa_questions_created (created_at, id),
  INDEX qa_questions_category_created (category, created_at, id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_answers (
  id INT PRIMARY KEY AUTO_INCREMENT,
  question_id INT NOT NULL,
  author_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  body MEDIUMTEXT NOT NULL,
  created_at DATETIME(6) NOT NULL,
  updated_at DATETIME(6) NOT NULL,
  FOREIGN KEY (question_id) REFERENCES qa_questions (id),
  INDEX qa_answers_question_created (question_id, created_at, id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_question_interests (
  question_id INT NOT NULL,
  traq_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (question_id, traq_id),
  FOREIGN KEY (question_id) REFERENCES qa_questions (id) ON DELETE RESTRICT
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;
