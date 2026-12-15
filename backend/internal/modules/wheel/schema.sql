-- 单独保留初始化标记，允许用户删除所有条目。
CREATE TABLE IF NOT EXISTS wheel_lists (
    user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS wheel_items (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER NOT NULL REFERENCES wheel_lists(user_id) ON DELETE CASCADE,
    label      TEXT NOT NULL,
    source     TEXT NOT NULL CHECK (source IN ('default', 'custom')),
    created_at INTEGER NOT NULL,
    UNIQUE (user_id, label)
);

CREATE INDEX IF NOT EXISTS idx_wheel_items_user_id ON wheel_items(user_id, id);
