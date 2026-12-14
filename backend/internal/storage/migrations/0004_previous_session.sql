-- 酒局关联上一局，仅保留来源，不自动带入旧账
ALTER TABLE rooms ADD COLUMN previous_room_id INTEGER REFERENCES rooms(id);
CREATE INDEX idx_rooms_previous ON rooms(previous_room_id);
