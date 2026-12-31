-- +goose Up
-- seats_snapshot holds a JSON array of seats; the old default '{}' is an object.
ALTER TABLE bookings ALTER COLUMN seats_snapshot SET DEFAULT '[]'::jsonb;

-- +goose Down
ALTER TABLE bookings ALTER COLUMN seats_snapshot SET DEFAULT '{}'::jsonb;
