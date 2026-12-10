package queries

// LockUserForBooking verifies that a user exists and prevents deletion during booking creation.
const LockUserForBooking = `
    SELECT id
    FROM users
    WHERE id = $1
    FOR KEY SHARE
`

// LockHotelForBooking verifies that a hotel exists and prevents deletion during booking creation.
const LockHotelForBooking = `
    SELECT id
    FROM hotels
    WHERE id = $1
    FOR KEY SHARE
`

// LockRoomTypeForBooking verifies that a room type belongs to the selected hotel.
const LockRoomTypeForBooking = `
    SELECT id
    FROM room_type
    WHERE id = $1 AND hotel_id = $2
    FOR KEY SHARE
`

// CreateBooking создаёт новое бронирование.
const CreateBooking = `
    INSERT INTO booking (
        user_id,
        hotel_id,
        check_in,
        check_out,
        status,
        total_price
    )
    VALUES ($1, $2, $3, $4, $5, $6)
    RETURNING
        id,
        user_id,
        hotel_id,
        check_in,
        check_out,
        status,
        total_price,
        created_at
`

// CreateBookingItem добавляет тип номера в бронирование.
const CreateBookingItem = `
    INSERT INTO booking_item (
        booking_id,
        room_type_id,
        rooms_count
    )
    VALUES ($1, $2, $3)
    RETURNING
        id,
        booking_id,
        room_type_id,
        rooms_count
`

// GetBookingByID получает бронирование по ID.
const GetBookingByID = `
    SELECT
        id,
        user_id,
        hotel_id,
        check_in,
        check_out,
        status,
        total_price,
        created_at
    FROM booking
    WHERE id = $1
`

// GetBookingItems получает позиции бронирования.
const GetBookingItems = `
    SELECT
        id,
        booking_id,
        room_type_id,
        rooms_count
    FROM booking_item
    WHERE booking_id = $1
    ORDER BY id
`

// ListBookingsByUserID получает бронирования пользователя.
const ListBookingsByUserID = `
    SELECT
        id,
        user_id,
        hotel_id,
        check_in,
        check_out,
        status,
        total_price,
        created_at
    FROM booking
    WHERE user_id = $1
    ORDER BY created_at DESC
`

// ReserveRoomInventory резервирует номера на каждую ночь проживания.
const ReserveRoomInventory = `
    UPDATE room_inventory AS ri
    SET available_rooms = ri.available_rooms - $1
    FROM room_type AS rt
    WHERE ri.room_type_id = rt.id
      AND rt.hotel_id = $2
      AND ri.hotel_id = $2
      AND ri.room_type_id = $3
      AND ri.stay_date >= $4
      AND ri.stay_date < $5
      AND ri.available_rooms >= $1
    RETURNING
        ri.stay_date,
        ri.price
`

// GetBookingForUpdate получает бронирование и блокирует его до завершения транзакции.
const GetBookingForUpdate = `
    SELECT
        id,
        hotel_id,
        check_in,
        check_out,
        status
    FROM booking
    WHERE id = $1 AND user_id = $2
    FOR UPDATE
`

// RestoreRoomInventory возвращает номера в доступный инвентарь.
const RestoreRoomInventory = `
    UPDATE room_inventory AS ri
    SET available_rooms = ri.available_rooms + $1
    FROM room_type AS rt
    WHERE ri.room_type_id = rt.id
      AND rt.hotel_id = $3
      AND ri.room_type_id = $2
      AND ri.stay_date >= $4
      AND ri.stay_date < $5
      AND ri.available_rooms + $1 <= rt.total_rooms
    RETURNING ri.stay_date
`

// CancelBooking меняет статус бронирования на CANCELLED.
const CancelBooking = `
    UPDATE booking
    SET status = 'CANCELLED'
    WHERE id = $1 AND user_id = $2
      AND status = 'CONFIRMED'
`
