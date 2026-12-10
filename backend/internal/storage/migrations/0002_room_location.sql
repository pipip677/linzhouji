-- 酒局档案：房间增加地点字段（proto RoomLocation）。
-- 迁移只增不改；老数据地点为空，应用层按零值处理。
ALTER TABLE rooms ADD COLUMN location_name TEXT NOT NULL DEFAULT '';
ALTER TABLE rooms ADD COLUMN location_address TEXT NOT NULL DEFAULT '';
ALTER TABLE rooms ADD COLUMN latitude REAL NOT NULL DEFAULT 0;
ALTER TABLE rooms ADD COLUMN longitude REAL NOT NULL DEFAULT 0;

-- 历史酒局按用户查询：room_members 已有 (room_id,user_id) 唯一索引，
-- 这里补 user 维度的复合索引，支撑「我参与过的房间」倒序分页。
CREATE INDEX IF NOT EXISTS idx_members_user_joined
    ON room_members(user_id, id DESC);
