-- +goose Up
ALTER TABLE user_signatures
    DROP CONSTRAINT IF EXISTS user_signatures_user_id_key;

ALTER TABLE user_signatures
    ADD CONSTRAINT uq_user_signatures_user_id UNIQUE (user_id);

-- +goose Down
ALTER TABLE user_signatures
    DROP CONSTRAINT IF EXISTS uq_user_signatures_user_id;

ALTER TABLE user_signatures
    ADD CONSTRAINT user_signatures_user_id_key UNIQUE (user_id);