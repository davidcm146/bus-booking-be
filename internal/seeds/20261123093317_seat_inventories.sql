-- =====================================================================
-- Seed data: seat_inventories (sơ đồ ghế bán vé cho từng chuyến)
-- Phụ thuộc (phải chạy trước): vehicles (đã có seat_layout), trips
--
--   * Mỗi chuyến sinh đúng 1 dòng / ghế, lấy từ vehicles.seat_layout của xe chạy chuyến đó:
--       seat_layout = {"floors":[{"floor":1,"seats":[{"seat_no","row","col"}...]}...]}
--       -> seat_no, floor, row_no = row, column_no = col.
--   * type: xe giường nằm (sleeper) = 'bed', limousine / ghế ngồi = 'seat'.
--   * price = trips.base_price (giá vé đã tính theo km, loại xe, cuối tuần trong seed trips).
--   * Chưa có booking/giữ chỗ: status = 'available', held_until / held_by_user_id / booking_id = NULL.
--     Khớp với trips: available_seats_count = total_seats, booked/held = 0.
--   * Chỉ sinh cho chuyến chưa có ghế nào -> chạy lại không bị trùng
--     (thêm ON CONFLICT (trip_id, seat_no) cho chắc).
--     Muốn sinh lại: DELETE FROM seat_inventories WHERE trip_id = ...; rồi chạy lại file.
-- =====================================================================
BEGIN;

-- ---------------------------------------------------------------------
-- 1) Kiểm tra dữ liệu phụ thuộc
-- ---------------------------------------------------------------------
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM trips WHERE NOT deleted) THEN
        RAISE EXCEPTION 'Chưa có trips, hãy chạy seed trips trước';
    END IF;
    IF EXISTS (
        SELECT 1
        FROM vehicles v
        WHERE NOT v.deleted
          AND v.total_seats <> COALESCE((
                  SELECT sum(jsonb_array_length(f -> 'seats'))
                  FROM jsonb_array_elements(v.seat_layout -> 'floors') f), 0)
    ) THEN
        RAISE EXCEPTION 'Có xe có seat_layout không khớp total_seats, hãy kiểm tra seed vehicles';
    END IF;
END $$;

-- ---------------------------------------------------------------------
-- 2) Insert seat_inventories (mỗi chuyến x mỗi ghế trong seat_layout)
-- ---------------------------------------------------------------------
INSERT INTO seat_inventories
    (trip_id, seat_no, floor, row_no, column_no, type, price, status,
     held_until, held_by_user_id, booking_id, created_at, updated_at)
SELECT
    t.id,
    s.seat ->> 'seat_no',
    (f.fl ->> 'floor')::int,
    (s.seat ->> 'row')::int,
    (s.seat ->> 'col')::int,
    CASE v.type WHEN 'sleeper' THEN 'bed' ELSE 'seat' END,
    t.base_price,
    'available',
    NULL,
    NULL,
    NULL,
    NOW(),
    NOW()
FROM trips t
JOIN vehicles v ON v.id = t.vehicle_id
CROSS JOIN LATERAL jsonb_array_elements(v.seat_layout -> 'floors') AS f(fl)
CROSS JOIN LATERAL jsonb_array_elements(f.fl -> 'seats') AS s(seat)
WHERE NOT t.deleted
  AND NOT EXISTS (SELECT 1 FROM seat_inventories si WHERE si.trip_id = t.id)
ON CONFLICT (trip_id, seat_no) DO NOTHING;

COMMIT;

-- Kiểm tra:
--   -- Số ghế mỗi chuyến khớp với xe (kỳ vọng 0 dòng):
--   SELECT t.id, v.total_seats, count(si.id)
--   FROM trips t JOIN vehicles v ON v.id = t.vehicle_id
--   LEFT JOIN seat_inventories si ON si.trip_id = t.id
--   GROUP BY t.id, v.total_seats HAVING count(si.id) <> v.total_seats;
--   -- Bộ đếm trên trips khớp với seat_inventories (kỳ vọng 0 dòng):
--   SELECT t.id FROM trips t
--   JOIN LATERAL (
--       SELECT count(*) FILTER (WHERE status = 'available') AS available,
--              count(*) FILTER (WHERE status = 'held')      AS held,
--              count(*) FILTER (WHERE status = 'booked')    AS booked
--       FROM seat_inventories WHERE trip_id = t.id) c ON true
--   WHERE (t.available_seats_count, t.held_seats_count, t.booked_seats_count)
--         <> (c.available, c.held, c.booked);
--   -- Sơ đồ ghế của 1 chuyến:
--   SELECT floor, row_no, column_no, seat_no, type, price, status
--   FROM seat_inventories WHERE trip_id = ... ORDER BY floor, row_no, column_no;
