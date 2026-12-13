CREATE TABLE IF NOT EXISTS qa_question_interests (
  question_id INT NOT NULL,
  traq_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (question_id, traq_id),
  FOREIGN KEY (question_id) REFERENCES qa_questions (id) ON DELETE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;
