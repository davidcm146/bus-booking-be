-- +goose Up
-- Enum columns are named after what they classify within their own table (type/status/...);
-- the table-name prefix is redundant.
ALTER TABLE route_stops RENAME COLUMN stop_type TO type;
ALTER TABLE seat_inventories RENAME COLUMN seat_type TO type;

-- +goose Down
ALTER TABLE seat_inventories RENAME COLUMN type TO seat_type;
ALTER TABLE route_stops RENAME COLUMN type TO stop_type;
