-- +goose Up
CREATE TABLE intake (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    headquarters_id BIGINT NOT NULL REFERENCES headquarters(id),
    actor_user_id BIGINT NOT NULL REFERENCES user_account(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE intake_line (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    intake_id BIGINT NOT NULL REFERENCES intake(id) ON DELETE CASCADE,
    category_id BIGINT NOT NULL REFERENCES category(id),
    quantity BIGINT NOT NULL CHECK (quantity > 0)
);

CREATE TABLE movement_entry (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    headquarters_id BIGINT NOT NULL REFERENCES headquarters(id),
    category_id BIGINT NOT NULL REFERENCES category(id),
    actor_user_id BIGINT NOT NULL REFERENCES user_account(id),
    reference_type TEXT NOT NULL CHECK (reference_type IN ('intake', 'shipment', 'reception', 'distribution')),
    reference_id BIGINT NOT NULL,
    quantity_delta BIGINT NOT NULL,
    unit_of_measure TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX intake_headquarters_created_idx
    ON intake (headquarters_id, created_at DESC);

CREATE INDEX intake_line_intake_idx
    ON intake_line (intake_id);

CREATE INDEX movement_entry_headquarters_category_idx
    ON movement_entry (headquarters_id, category_id, created_at DESC, id DESC);

-- +goose Down
DROP INDEX movement_entry_headquarters_category_idx;
DROP INDEX intake_line_intake_idx;
DROP INDEX intake_headquarters_created_idx;
DROP TABLE movement_entry;
DROP TABLE intake_line;
DROP TABLE intake;
