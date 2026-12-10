-- Replace the values below with the same IDs, dates and rooms_count
-- that you send to POST /v1/bookings.
WITH request AS (
    SELECT
        '22222222-2222-4222-8222-222222222222'::uuid AS hotel_id,
        '33333333-3333-4333-8333-333333333333'::uuid AS room_type_id,
        DATE '2026-12-20' AS check_in,
        DATE '2026-12-22' AS check_out,
        1::integer AS rooms_count
),
required_nights AS (
    SELECT
        request.hotel_id,
        request.room_type_id,
        request.rooms_count,
        (request.check_in + dates.day_offset)::date AS stay_date
    FROM request
    CROSS JOIN LATERAL generate_series(
        0,
        request.check_out - request.check_in - 1
    ) AS dates(day_offset)
)
SELECT
    required_nights.stay_date,
    room_inventory.id AS inventory_id,
    room_inventory.price,
    room_inventory.available_rooms,
    required_nights.rooms_count AS requested_rooms,
    CASE
        WHEN room_inventory.id IS NULL THEN 'MISSING_DATE'
        WHEN room_inventory.available_rooms < required_nights.rooms_count THEN 'NOT_ENOUGH_ROOMS'
        ELSE 'OK'
    END AS availability_check
FROM required_nights
LEFT JOIN room_inventory
    ON room_inventory.hotel_id = required_nights.hotel_id
   AND room_inventory.room_type_id = required_nights.room_type_id
   AND room_inventory.stay_date = required_nights.stay_date
ORDER BY required_nights.stay_date;

-- Check that this room type belongs to the selected hotel.
-- The query must return exactly one row.
SELECT id, hotel_id, name, total_rooms
FROM room_type
WHERE id = '33333333-3333-4333-8333-333333333333'::uuid
  AND hotel_id = '22222222-2222-4222-8222-222222222222'::uuid;
