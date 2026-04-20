-- +goose Up
CREATE TABLE low_stock_threshold (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    headquarters_id BIGINT NOT NULL REFERENCES headquarters(id) ON DELETE CASCADE,
    category_id BIGINT NOT NULL REFERENCES category(id),
    quantity BIGINT NOT NULL CHECK (quantity >= 0),
    UNIQUE (headquarters_id, category_id)
);

CREATE INDEX low_stock_threshold_headquarters_idx
    ON low_stock_threshold (headquarters_id, category_id);

-- +goose StatementBegin
CREATE FUNCTION low_stock_threshold_scope_guard() RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    headquarters_kind TEXT;
BEGIN
    SELECT kind INTO headquarters_kind
    FROM headquarters
    WHERE id = NEW.headquarters_id;

    IF headquarters_kind IS NULL THEN
        RAISE EXCEPTION 'headquarters % not found for low_stock_threshold', NEW.headquarters_id;
    END IF;

    IF headquarters_kind <> 'regional' THEN
        RAISE EXCEPTION 'low_stock_threshold must belong to a regional headquarters';
    END IF;

    RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER low_stock_threshold_scope_guard_trigger
BEFORE INSERT OR UPDATE OF headquarters_id
ON low_stock_threshold
FOR EACH ROW
EXECUTE FUNCTION low_stock_threshold_scope_guard();

-- +goose Down
DROP TRIGGER low_stock_threshold_scope_guard_trigger ON low_stock_threshold;
DROP FUNCTION low_stock_threshold_scope_guard();

DROP INDEX low_stock_threshold_headquarters_idx;
DROP TABLE low_stock_threshold;
