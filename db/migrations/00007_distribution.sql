-- +goose Up
CREATE TABLE distribution (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    headquarters_id BIGINT NOT NULL REFERENCES headquarters(id),
    actor_user_id BIGINT NOT NULL REFERENCES user_account(id),
    created_at TIMESTAMPTZ NOT NULL
);

ALTER TABLE distribution_line
    ADD COLUMN distribution_id BIGINT NOT NULL REFERENCES distribution(id) ON DELETE CASCADE,
    ADD COLUMN category_id BIGINT NOT NULL REFERENCES category(id),
    ADD COLUMN quantity BIGINT NOT NULL CHECK (quantity > 0);

CREATE INDEX distribution_headquarters_created_idx
    ON distribution (headquarters_id, created_at DESC, id DESC);

CREATE INDEX distribution_line_distribution_idx
    ON distribution_line (distribution_id, id ASC);

-- +goose StatementBegin
CREATE FUNCTION distribution_scope_guard() RETURNS trigger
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
        RAISE EXCEPTION 'headquarters % not found for distribution', NEW.headquarters_id;
    END IF;

    IF headquarters_kind <> 'regional' THEN
        RAISE EXCEPTION 'distribution must belong to a regional headquarters';
    END IF;

    SELECT role, headquarters_id
    INTO actor_role, actor_headquarters_id
    FROM user_account
    WHERE id = NEW.actor_user_id;

    IF actor_role IS NULL THEN
        RAISE EXCEPTION 'actor user % not found for distribution', NEW.actor_user_id;
    END IF;

    IF actor_role <> 'regional_admin' THEN
        RAISE EXCEPTION 'distribution actor must be a regional admin';
    END IF;

    IF actor_headquarters_id <> NEW.headquarters_id THEN
        RAISE EXCEPTION 'distribution actor must belong to the same regional headquarters';
    END IF;

    RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER distribution_scope_guard_trigger
BEFORE INSERT OR UPDATE OF headquarters_id, actor_user_id
ON distribution
FOR EACH ROW
EXECUTE FUNCTION distribution_scope_guard();

-- +goose Down
DROP TRIGGER distribution_scope_guard_trigger ON distribution;
DROP FUNCTION distribution_scope_guard();

DROP INDEX distribution_line_distribution_idx;
DROP INDEX distribution_headquarters_created_idx;

ALTER TABLE distribution_line
    DROP COLUMN quantity,
    DROP COLUMN category_id,
    DROP COLUMN distribution_id;

DROP TABLE distribution;
