-- +goose Up
ALTER TABLE user_account
    ADD COLUMN vk_peer_id BIGINT,
    ADD CONSTRAINT user_account_vk_peer_id_positive_chk
        CHECK (vk_peer_id IS NULL OR vk_peer_id > 0);

CREATE INDEX user_account_central_hq_vk_peer_idx
    ON user_account (headquarters_id, id)
    WHERE role = 'central_admin' AND is_active = TRUE;

-- +goose Down
DROP INDEX user_account_central_hq_vk_peer_idx;

ALTER TABLE user_account
    DROP CONSTRAINT user_account_vk_peer_id_positive_chk,
    DROP COLUMN vk_peer_id;
