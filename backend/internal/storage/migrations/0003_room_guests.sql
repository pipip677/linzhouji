-- 标记房主手动添加的成员，旧成员保持正常加入语义
ALTER TABLE room_members ADD COLUMN is_guest INTEGER NOT NULL DEFAULT 0 CHECK (is_guest IN (0, 1));
