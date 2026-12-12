-- 麻将记账模块（迁移自 uniCloud 单文档模型，拆为关系三表）。
-- 房号为 4 位独立空间，与 platform 的 6 位房间不共用表。

CREATE TABLE IF NOT EXISTS mj_rooms (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    code            TEXT NOT NULL UNIQUE,           -- 4 位房号
    host_user_id    INTEGER NOT NULL REFERENCES users(id),
    capacity        INTEGER NOT NULL DEFAULT 4,
    start_score     INTEGER NOT NULL DEFAULT 100,
    status          TEXT NOT NULL DEFAULT 'waiting', -- waiting|playing|settled|ended
    -- 待确认结算与结算结果用 JSON 存（状态机临时态/快照，读多写少）。
    pending_json    TEXT NOT NULL DEFAULT '',
    settlement_json TEXT NOT NULL DEFAULT '',
    version         INTEGER NOT NULL DEFAULT 0,
    created_at      INTEGER NOT NULL,
    started_at      INTEGER,
    settled_at      INTEGER,
    ended_at        INTEGER
);

CREATE INDEX IF NOT EXISTS idx_mj_rooms_status ON mj_rooms(status);

CREATE TABLE IF NOT EXISTS mj_players (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    room_id     INTEGER NOT NULL REFERENCES mj_rooms(id),
    user_id     INTEGER NOT NULL REFERENCES users(id),
    nickname    TEXT NOT NULL DEFAULT '',
    avatar_url  TEXT NOT NULL DEFAULT '',
    score       INTEGER NOT NULL DEFAULT 100,
    seat        INTEGER NOT NULL DEFAULT 0,          -- 座位顺序
    joined_at   INTEGER NOT NULL,
    UNIQUE(room_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_mj_players_user ON mj_players(user_id);

CREATE TABLE IF NOT EXISTS mj_records (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    room_id         INTEGER NOT NULL REFERENCES mj_rooms(id),
    from_user_id    INTEGER NOT NULL REFERENCES users(id),
    to_user_id      INTEGER NOT NULL REFERENCES users(id),
    amount          INTEGER NOT NULL,               -- 正整数转分
    type            TEXT NOT NULL DEFAULT 'normal', -- normal|dragon
    reverse_of_id   INTEGER,                         -- 冲正关联原流水，无则 NULL
    -- pending=待收款方确认（未改分）；confirmed=已确认改分；rejected=已拒收。
    -- 历史数据与冲正流水默认 confirmed。
    status          TEXT NOT NULL DEFAULT 'pending',
    created_at      INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_mj_records_room ON mj_records(room_id);
CREATE INDEX IF NOT EXISTS idx_mj_records_status ON mj_records(room_id, status);
