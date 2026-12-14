-- 保留历史流水为普通记分，新增划瓶类型
ALTER TABLE drink_records ADD COLUMN kind TEXT NOT NULL DEFAULT 'score' CHECK (kind IN ('score', 'bottle'));
