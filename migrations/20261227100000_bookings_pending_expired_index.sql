-- +goose Up
-- The expiry worker only looks for pending bookings; the full index made it read every old one.
CREATE INDEX idx_bookings_pending_expired_at ON bookings USING btree (expired_at)
WHERE status = 'pending' AND NOT deleted;
DROP INDEX idx_bookings_expired_at;

-- +goose Down
CREATE INDEX idx_bookings_expired_at ON bookings USING btree (expired_at);
DROP INDEX idx_bookings_pending_expired_at;
