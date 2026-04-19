-- +goose Up
CREATE TABLE shipment_reception (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    shipment_id BIGINT NOT NULL UNIQUE REFERENCES shipment(id) ON DELETE CASCADE,
    headquarters_id BIGINT NOT NULL REFERENCES headquarters(id),
    actor_user_id BIGINT NOT NULL REFERENCES user_account(id),
    created_at TIMESTAMPTZ NOT NULL
);

ALTER TABLE shipment_reception_line
    ADD COLUMN shipment_reception_id BIGINT NOT NULL REFERENCES shipment_reception(id) ON DELETE CASCADE,
    ADD COLUMN shipment_line_id BIGINT NOT NULL REFERENCES shipment_line(id),
    ADD COLUMN actual_quantity BIGINT NOT NULL CHECK (actual_quantity >= 0);

ALTER TABLE shipment_reception_line
    ADD CONSTRAINT shipment_reception_line_shipment_line_uidx UNIQUE (shipment_line_id);

CREATE INDEX shipment_reception_headquarters_created_idx
    ON shipment_reception (headquarters_id, created_at DESC, id DESC);

CREATE INDEX shipment_reception_line_reception_idx
    ON shipment_reception_line (shipment_reception_id, id ASC);

-- +goose StatementBegin
CREATE FUNCTION shipment_reception_scope_guard() RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    headquarters_kind TEXT;
    actor_role TEXT;
    actor_headquarters_id BIGINT;
    shipment_destination_id BIGINT;
BEGIN
    SELECT kind INTO headquarters_kind
    FROM headquarters
    WHERE id = NEW.headquarters_id;

    IF headquarters_kind IS NULL THEN
        RAISE EXCEPTION 'headquarters % not found for shipment reception', NEW.headquarters_id;
    END IF;

    IF headquarters_kind <> 'regional' THEN
        RAISE EXCEPTION 'shipment reception must belong to a regional headquarters';
    END IF;

    SELECT destination_headquarters_id
    INTO shipment_destination_id
    FROM shipment
    WHERE id = NEW.shipment_id;

    IF shipment_destination_id IS NULL THEN
        RAISE EXCEPTION 'shipment % not found for reception', NEW.shipment_id;
    END IF;

    IF shipment_destination_id <> NEW.headquarters_id THEN
        RAISE EXCEPTION 'shipment reception headquarters must match shipment destination';
    END IF;

    SELECT role, headquarters_id
    INTO actor_role, actor_headquarters_id
    FROM user_account
    WHERE id = NEW.actor_user_id;

    IF actor_role IS NULL THEN
        RAISE EXCEPTION 'actor user % not found for shipment reception', NEW.actor_user_id;
    END IF;

    IF actor_role <> 'regional_admin' THEN
        RAISE EXCEPTION 'shipment reception actor must be a regional admin';
    END IF;

    IF actor_headquarters_id <> NEW.headquarters_id THEN
        RAISE EXCEPTION 'shipment reception actor must belong to the same regional headquarters';
    END IF;

    RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER shipment_reception_scope_guard_trigger
BEFORE INSERT OR UPDATE OF shipment_id, headquarters_id, actor_user_id
ON shipment_reception
FOR EACH ROW
EXECUTE FUNCTION shipment_reception_scope_guard();

-- +goose StatementBegin
CREATE FUNCTION shipment_reception_line_scope_guard() RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    reception_shipment_id BIGINT;
    shipment_line_shipment_id BIGINT;
    shipped_quantity BIGINT;
BEGIN
    SELECT shipment_id
    INTO reception_shipment_id
    FROM shipment_reception
    WHERE id = NEW.shipment_reception_id;

    IF reception_shipment_id IS NULL THEN
        RAISE EXCEPTION 'shipment reception % not found for shipment reception line', NEW.shipment_reception_id;
    END IF;

    SELECT shipment_id, quantity
    INTO shipment_line_shipment_id, shipped_quantity
    FROM shipment_line
    WHERE id = NEW.shipment_line_id;

    IF shipment_line_shipment_id IS NULL THEN
        RAISE EXCEPTION 'shipment line % not found for shipment reception line', NEW.shipment_line_id;
    END IF;

    IF shipment_line_shipment_id <> reception_shipment_id THEN
        RAISE EXCEPTION 'shipment reception line must reference a shipment line from the same shipment';
    END IF;

    IF NEW.actual_quantity > shipped_quantity THEN
        RAISE EXCEPTION 'shipment reception actual quantity cannot exceed shipped quantity';
    END IF;

    RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER shipment_reception_line_scope_guard_trigger
BEFORE INSERT OR UPDATE OF shipment_reception_id, shipment_line_id, actual_quantity
ON shipment_reception_line
FOR EACH ROW
EXECUTE FUNCTION shipment_reception_line_scope_guard();

-- +goose Down
DROP TRIGGER shipment_reception_line_scope_guard_trigger ON shipment_reception_line;
DROP FUNCTION shipment_reception_line_scope_guard();

DROP TRIGGER shipment_reception_scope_guard_trigger ON shipment_reception;
DROP FUNCTION shipment_reception_scope_guard();

DROP INDEX shipment_reception_line_reception_idx;
DROP INDEX shipment_reception_headquarters_created_idx;

ALTER TABLE shipment_reception_line
    DROP CONSTRAINT shipment_reception_line_shipment_line_uidx,
    DROP COLUMN actual_quantity,
    DROP COLUMN shipment_line_id,
    DROP COLUMN shipment_reception_id;

DROP TABLE shipment_reception;
