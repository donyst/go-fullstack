-- 0001_init_users.sql
-- Chạy migration: goose -dir . postgres "$DSN" up
-- Quy tắc: tên bảng số nhiều snake_case, luôn có created_at, giá trị UTC.

CREATE TABLE IF NOT EXISTS users (
    id          TEXT PRIMARY KEY,
    email       TEXT NOT NULL,
    name        TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- users_email_key: ràng buộc trùng nằm ở DB, không chỉ ở app.
-- App vẫn kiểm tra để trả lỗi thân thiện, nhưng UNIQUE index mới là thứ
-- thắng trong race giữa hai request cùng lúc.
CREATE UNIQUE INDEX IF NOT EXISTS users_email_key ON users (email);

CREATE INDEX IF NOT EXISTS users_created_at_idx ON users (created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS users;
