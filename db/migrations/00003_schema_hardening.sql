-- +goose Up
CREATE TABLE shipment_line (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY
);

CREATE TABLE shipment_reception_line (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY
);

CREATE TABLE distribution_line (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY
);

ALTER TABLE intake_line
    DROP CONSTRAINT intake_line_intake_id_fkey;

ALTER TABLE intake_line
    ADD CONSTRAINT intake_line_intake_id_fkey
        FOREIGN KEY (intake_id) REFERENCES intake(id);

ALTER TABLE movement_entry
    ADD COLUMN intake_line_id BIGINT,
    ADD COLUMN shipment_line_id BIGINT,
    ADD COLUMN shipment_reception_line_id BIGINT,
    ADD COLUMN distribution_line_id BIGINT;

WITH ranked_intake_lines AS (
    SELECT
        il.id,
        i.id AS intake_id,
        il.category_id,
        il.quantity,
        ROW_NUMBER() OVER (
            PARTITION BY i.id, il.category_id, il.quantity
            ORDER BY il.id
        ) AS row_num
    FROM intake_line il
    JOIN intake i ON i.id = il.intake_id
),
ranked_movement_entries AS (
    SELECT
        me.id,
        me.reference_id AS intake_id,
        me.category_id,
        me.quantity_delta,
        ROW_NUMBER() OVER (
            PARTITION BY me.reference_id, me.category_id, me.quantity_delta
            ORDER BY me.id
        ) AS row_num
    FROM movement_entry me
    WHERE me.reference_type = 'intake'
)
UPDATE movement_entry me
SET intake_line_id = ril.id
FROM ranked_movement_entries rme
JOIN ranked_intake_lines ril
    ON ril.intake_id = rme.intake_id
   AND ril.category_id = rme.category_id
   AND ril.quantity = rme.quantity_delta
   AND ril.row_num = rme.row_num
WHERE me.id = rme.id;

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM movement_entry
        WHERE reference_type <> 'intake'
    ) THEN
        RAISE EXCEPTION 'movement_entry backfill supports intake rows only before S2+';
    END IF;

    IF EXISTS (
        SELECT 1
        FROM movement_entry
        WHERE intake_line_id IS NULL
    ) THEN
        RAISE EXCEPTION 'movement_entry rows must be backfilled to intake_line_id before dropping weak references';
    END IF;
END
$$;
-- +goose StatementEnd

ALTER TABLE movement_entry
    ADD CONSTRAINT movement_entry_intake_line_id_fkey
        FOREIGN KEY (intake_line_id) REFERENCES intake_line(id),
    ADD CONSTRAINT movement_entry_shipment_line_id_fkey
        FOREIGN KEY (shipment_line_id) REFERENCES shipment_line(id),
    ADD CONSTRAINT movement_entry_shipment_reception_line_id_fkey
        FOREIGN KEY (shipment_reception_line_id) REFERENCES shipment_reception_line(id),
    ADD CONSTRAINT movement_entry_distribution_line_id_fkey
        FOREIGN KEY (distribution_line_id) REFERENCES distribution_line(id),
    ADD CONSTRAINT movement_entry_quantity_delta_nonzero_chk
        CHECK (quantity_delta <> 0),
    ADD CONSTRAINT movement_entry_exactly_one_source_line_chk
        CHECK (
            (CASE WHEN intake_line_id IS NOT NULL THEN 1 ELSE 0 END) +
            (CASE WHEN shipment_line_id IS NOT NULL THEN 1 ELSE 0 END) +
            (CASE WHEN shipment_reception_line_id IS NOT NULL THEN 1 ELSE 0 END) +
            (CASE WHEN distribution_line_id IS NOT NULL THEN 1 ELSE 0 END) = 1
        );

ALTER TABLE movement_entry
    DROP COLUMN reference_type,
    DROP COLUMN reference_id,
    DROP COLUMN unit_of_measure;

CREATE UNIQUE INDEX movement_entry_intake_line_uidx
    ON movement_entry (intake_line_id)
    WHERE intake_line_id IS NOT NULL;

CREATE UNIQUE INDEX movement_entry_shipment_line_uidx
    ON movement_entry (shipment_line_id)
    WHERE shipment_line_id IS NOT NULL;

CREATE UNIQUE INDEX movement_entry_shipment_reception_line_uidx
    ON movement_entry (shipment_reception_line_id)
    WHERE shipment_reception_line_id IS NOT NULL;

CREATE UNIQUE INDEX movement_entry_distribution_line_uidx
    ON movement_entry (distribution_line_id)
    WHERE distribution_line_id IS NOT NULL;

-- +goose StatementBegin
CREATE FUNCTION user_account_headquarters_kind_guard() RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    hq_kind TEXT;
BEGIN
    SELECT kind INTO hq_kind
    FROM headquarters
    WHERE id = NEW.headquarters_id;

    IF hq_kind IS NULL THEN
        RAISE EXCEPTION 'headquarters % not found for user_account', NEW.headquarters_id;
    END IF;

    IF NEW.role = 'central_admin' AND hq_kind <> 'central' THEN
        RAISE EXCEPTION 'central_admin must belong to a central headquarters';
    END IF;

    IF NEW.role = 'regional_admin' AND hq_kind <> 'regional' THEN
        RAISE EXCEPTION 'regional_admin must belong to a regional headquarters';
    END IF;

    RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER user_account_headquarters_kind_guard_trigger
BEFORE INSERT OR UPDATE OF role, headquarters_id
ON user_account
FOR EACH ROW
EXECUTE FUNCTION user_account_headquarters_kind_guard();

-- +goose StatementBegin
CREATE FUNCTION category_unit_immutable_guard() RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.unit_of_measure IS DISTINCT FROM OLD.unit_of_measure THEN
        RAISE EXCEPTION 'category unit_of_measure is immutable';
    END IF;

    RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER category_unit_immutable_guard_trigger
BEFORE UPDATE OF unit_of_measure
ON category
FOR EACH ROW
EXECUTE FUNCTION category_unit_immutable_guard();

-- +goose StatementBegin
CREATE FUNCTION intake_scope_guard() RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    headquarters_kind TEXT;
    actor_role TEXT;
    actor_headquarters_id BIGINT;
BEGIN
    SELECT kind INTO headquarters_kind
    FROM headquarters
    WHERE id = NEW.headquarters_id;

    IF headquarters_kind IS NULL THEN
        RAISE EXCEPTION 'headquarters % not found for intake', NEW.headquarters_id;
    END IF;

    IF headquarters_kind <> 'central' THEN
        RAISE EXCEPTION 'intake must belong to the central headquarters';
    END IF;

    SELECT role, headquarters_id
    INTO actor_role, actor_headquarters_id
    FROM user_account
    WHERE id = NEW.actor_user_id;

    IF actor_role IS NULL THEN
        RAISE EXCEPTION 'actor user % not found for intake', NEW.actor_user_id;
    END IF;

    IF actor_role <> 'central_admin' THEN
        RAISE EXCEPTION 'intake actor must be a central admin';
    END IF;

    IF actor_headquarters_id <> NEW.headquarters_id THEN
        RAISE EXCEPTION 'intake actor must belong to the same central headquarters';
    END IF;

    RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER intake_scope_guard_trigger
BEFORE INSERT OR UPDATE OF headquarters_id, actor_user_id
ON intake
FOR EACH ROW
EXECUTE FUNCTION intake_scope_guard();

-- +goose StatementBegin
CREATE FUNCTION movement_entry_append_only_guard() RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION 'movement_entry is append-only';
END
$$;
-- +goose StatementEnd

CREATE TRIGGER movement_entry_no_update_trigger
BEFORE UPDATE
ON movement_entry
FOR EACH ROW
EXECUTE FUNCTION movement_entry_append_only_guard();

CREATE TRIGGER movement_entry_no_delete_trigger
BEFORE DELETE
ON movement_entry
FOR EACH ROW
EXECUTE FUNCTION movement_entry_append_only_guard();

-- +goose Down
DROP TRIGGER movement_entry_no_delete_trigger ON movement_entry;
DROP TRIGGER movement_entry_no_update_trigger ON movement_entry;
DROP FUNCTION movement_entry_append_only_guard();

DROP TRIGGER intake_scope_guard_trigger ON intake;
DROP FUNCTION intake_scope_guard();

DROP TRIGGER category_unit_immutable_guard_trigger ON category;
DROP FUNCTION category_unit_immutable_guard();

DROP TRIGGER user_account_headquarters_kind_guard_trigger ON user_account;
DROP FUNCTION user_account_headquarters_kind_guard();

DROP INDEX movement_entry_distribution_line_uidx;
DROP INDEX movement_entry_shipment_reception_line_uidx;
DROP INDEX movement_entry_shipment_line_uidx;
DROP INDEX movement_entry_intake_line_uidx;

ALTER TABLE movement_entry
    ADD COLUMN reference_type TEXT,
    ADD COLUMN reference_id BIGINT,
    ADD COLUMN unit_of_measure TEXT;

UPDATE movement_entry me
SET
    reference_type = 'intake',
    reference_id = i.id,
    unit_of_measure = c.unit_of_measure
FROM intake_line il
JOIN intake i ON i.id = il.intake_id
JOIN category c ON c.id = me.category_id
WHERE me.intake_line_id = il.id;

ALTER TABLE movement_entry
    DROP CONSTRAINT movement_entry_exactly_one_source_line_chk,
    DROP CONSTRAINT movement_entry_quantity_delta_nonzero_chk,
    DROP CONSTRAINT movement_entry_distribution_line_id_fkey,
    DROP CONSTRAINT movement_entry_shipment_reception_line_id_fkey,
    DROP CONSTRAINT movement_entry_shipment_line_id_fkey,
    DROP CONSTRAINT movement_entry_intake_line_id_fkey,
    DROP COLUMN distribution_line_id,
    DROP COLUMN shipment_reception_line_id,
    DROP COLUMN shipment_line_id,
    DROP COLUMN intake_line_id;

ALTER TABLE intake_line
    DROP CONSTRAINT intake_line_intake_id_fkey;

ALTER TABLE intake_line
    ADD CONSTRAINT intake_line_intake_id_fkey
        FOREIGN KEY (intake_id) REFERENCES intake(id) ON DELETE CASCADE;

DROP TABLE distribution_line;
DROP TABLE shipment_reception_line;
DROP TABLE shipment_line;
