package queries

const CreateRoomType = `
	INSERT INTO room_type (
		hotel_id,
		name,
		capacity,
		total_rooms,
		description
	)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id, hotel_id, name, capacity, total_rooms, description
`

const GetRoomTypeByID = `
	SELECT id, hotel_id, name, capacity, total_rooms, description
	FROM room_type
	WHERE id = $1
`

const ListRoomTypes = `
	SELECT id, hotel_id, name, capacity, total_rooms, description
	FROM room_type
	WHERE hotel_id = $1
	ORDER BY name
`

const UpdateRoomType = `
	UPDATE room_type
	SET name = $2,
		capacity = $3,
		total_rooms = $4,
		description = $5
	WHERE id = $1
	RETURNING id, hotel_id, name, capacity, total_rooms, description
`

const DeleteRoomType = `
	DELETE FROM room_type
	WHERE id = $1
`
