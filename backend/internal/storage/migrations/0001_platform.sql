-- 平台基础表：用户、房间、成员、审计日志。
-- 迁移只增不改，新变更追加 0002_*.sql；本表结构与 proto/linzhouji/v1/platform.proto 对应。

CREATE TABLE IF NOT EXISTS users (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    openid     TEXT UNIQUE,                          -- 微信 openid；H5 临时账号可为 NULL
    nickname   TEXT NOT NULL DEFAULT '酒友',
    avatar_url TEXT NOT NULL DEFAULT '',
    is_temp    INTEGER NOT NULL DEFAULT 0,           -- 1=H5 临时账号（不可当房主）
    created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS rooms (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    code          TEXT NOT NULL UNIQUE,             -- 6 位房间号，关房后可复用
    title         TEXT NOT NULL DEFAULT '',
    owner_user_id INTEGER NOT NULL REFERENCES users(id),
    -- 房间设置 JSON，对应 proto RoomSettings
    settings_json TEXT NOT NULL,
    status        TEXT NOT NULL DEFAULT 'active',   -- active | closed
    version       INTEGER NOT NULL DEFAULT 0,       -- 单调递增，WS 事件对账用
    created_at    INTEGER NOT NULL,
    closed_at     INTEGER
);

CREATE INDEX IF NOT EXISTS idx_rooms_status ON rooms(status);

CREATE TABLE IF NOT EXISTS room_members (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    room_id    INTEGER NOT NULL REFERENCES rooms(id),
    user_id    INTEGER NOT NULL REFERENCES users(id),
    role       TEXT NOT NULL DEFAULT 'member',      -- owner | admin | member
    joined_at  INTEGER NOT NULL,
    UNIQUE(room_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_members_user ON room_members(user_id);

CREATE TABLE IF NOT EXISTS audit_logs (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    room_id       INTEGER NOT NULL REFERENCES rooms(id),
    actor_user_id INTEGER NOT NULL,
    action        TEXT NOT NULL,                    -- settings_changed | role_changed | ...
    detail_json   TEXT NOT NULL DEFAULT '{}',
    created_at    INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_audit_room ON audit_logs(room_id, id);

CREATE TABLE IF NOT EXISTS schema_migrations (
    version  TEXT PRIMARY KEY,
    applied_at INTEGER NOT NULL
);
