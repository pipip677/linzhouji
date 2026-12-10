-- 喝酒记分模块自有表，迁移由 drink.Module.Migrate 在事务内执行。
-- 流水只追加；撤销走 revoked 软删，审计另写 audit_logs。

CREATE TABLE IF NOT EXISTS drink_records (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    room_id          INTEGER NOT NULL REFERENCES rooms(id),
    target_user_id   INTEGER NOT NULL REFERENCES users(id),
    delta            INTEGER NOT NULL,               -- 个：正=喝，负=冲减
    operator_user_id INTEGER NOT NULL REFERENCES users(id),
    remark           TEXT NOT NULL DEFAULT '',
    revoked          INTEGER NOT NULL DEFAULT 0,
    revoked_by       INTEGER REFERENCES users(id),
    revoked_at       INTEGER,
    created_at       INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_drink_room_time
    ON drink_records(room_id, id DESC);
CREATE INDEX IF NOT EXISTS idx_drink_target
    ON drink_records(room_id, target_user_id);
