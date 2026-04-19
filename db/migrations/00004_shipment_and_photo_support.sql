-- +goose Up
CREATE TABLE shipment (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    origin_headquarters_id BIGINT NOT NULL REFERENCES headquarters(id),
    destination_headquarters_id BIGINT NOT NULL REFERENCES headquarters(id),
    actor_user_id BIGINT NOT NULL REFERENCES user_account(id),
    status TEXT NOT NULL CHECK (status IN ('pending', 'received')),
    created_at TIMESTAMPTZ NOT NULL
);

ALTER TABLE shipment_line
    ADD COLUMN shipment_id BIGINT NOT NULL REFERENCES shipment(id) ON DELETE CASCADE,
    ADD COLUMN category_id BIGINT NOT NULL REFERENCES category(id),
    ADD COLUMN quantity BIGINT NOT NULL CHECK (quantity > 0);

CREATE TABLE shipment_photo (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    shipment_id BIGINT NOT NULL REFERENCES shipment(id) ON DELETE CASCADE,
    storage_path TEXT NOT NULL,
    original_filename TEXT NOT NULL,
    content_type TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX shipment_origin_status_created_idx
    ON shipment (origin_headquarters_id, status, created_at DESC, id DESC);

CREATE INDEX shipment_destination_status_created_idx
    ON shipment (destination_headquarters_id, status, created_at DESC, id DESC);

CREATE INDEX shipment_line_shipment_idx
    ON shipment_line (shipment_id);

CREATE INDEX shipment_photo_shipment_idx
    ON shipment_photo (shipment_id, created_at ASC, id ASC);

-- +goose StatementBegin
CREATE FUNCTION shipment_scope_guard() RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    origin_kind TEXT;
    destination_kind TEXT;
    actor_role TEXT;
    actor_headquarters_id BIGINT;
BEGIN
    SELECT kind INTO origin_kind
    FROM headquarters
    WHERE id = NEW.origin_headquarters_id;

    IF origin_kind IS NULL THEN
        RAISE EXCEPTION 'origin headquarters % not found for shipment', NEW.origin_headquarters_id;
    END IF;

    IF origin_kind <> 'central' THEN
        RAISE EXCEPTION 'shipment origin must be the central headquarters';
    END IF;

    SELECT kind INTO destination_kind
    FROM headquarters
    WHERE id = NEW.destination_headquarters_id;

    IF destination_kind IS NULL THEN
        RAISE EXCEPTION 'destination headquarters % not found for shipment', NEW.destination_headquarters_id;
    END IF;

    IF destination_kind <> 'regional' THEN
        RAISE EXCEPTION 'shipment destination must be a regional headquarters';
    END IF;

    SELECT role, headquarters_id
    INTO actor_role, actor_headquarters_id
    FROM user_account
    WHERE id = NEW.actor_user_id;

    IF actor_role IS NULL THEN
        RAISE EXCEPTION 'actor user % not found for shipment', NEW.actor_user_id;
    END IF;

    IF actor_role <> 'central_admin' THEN
        RAISE EXCEPTION 'shipment actor must be a central admin';
    END IF;

    IF actor_headquarters_id <> NEW.origin_headquarters_id THEN
        RAISE EXCEPTION 'shipment actor must belong to the origin central headquarters';
    END IF;

    RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER shipment_scope_guard_trigger
BEFORE INSERT OR UPDATE OF origin_headquarters_id, destination_headquarters_id, actor_user_id
ON shipment
FOR EACH ROW
EXECUTE FUNCTION shipment_scope_guard();

-- +goose Down
DROP TRIGGER shipment_scope_guard_trigger ON shipment;
DROP FUNCTION shipment_scope_guard();

DROP INDEX shipment_photo_shipment_idx;
DROP INDEX shipment_line_shipment_idx;
DROP INDEX shipment_destination_status_created_idx;
DROP INDEX shipment_origin_status_created_idx;

DROP TABLE shipment_photo;

ALTER TABLE shipment_line
    DROP COLUMN quantity,
    DROP COLUMN category_id,
    DROP COLUMN shipment_id;

DROP TABLE shipment;
