package queries

const CreateRoomInventory = `
    INSERT INTO room_inventory (
        room_type_id,
        hotel_id,
        stay_date,
        price,
        available_rooms
    )
    VALUES ($1, $2, $3, $4, $5)
    RETURNING id, room_type_id, hotel_id, stay_date, price, available_rooms
`

const GetRoomInventoryByID = `
    SELECT id, room_type_id, hotel_id, stay_date, price, available_rooms
    FROM room_inventory
    WHERE id = $1
`

const ListRoomInventory = `
    SELECT id, room_type_id, hotel_id, stay_date, price, available_rooms
    FROM room_inventory
    WHERE room_type_id = $1
    ORDER BY stay_date
`

const UpdateRoomInventory = `
    UPDATE room_inventory
    SET stay_date = $2,
        price = $3,
        available_rooms = $4
    WHERE id = $1
    RETURNING id, room_type_id, hotel_id, stay_date, price, available_rooms
`

const DeleteRoomInventory = `
    DELETE FROM room_inventory
    WHERE id = $1
`
