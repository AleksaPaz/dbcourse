package queries

const CreateHotel = `
	INSERT INTO hotels (name, city, address, description, rating)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id, name, city, address, description, rating
`

const GetHotelByID = `
	SELECT id, name, city, address, description, rating
	FROM hotels
	WHERE id = $1
`

const ListHotels = `
	SELECT id, name, city, address, description, rating
	FROM hotels
	WHERE ($1 = '' OR city ILIKE '%' || $1 || '%')
	ORDER BY rating DESC, name
	LIMIT $2 OFFSET $3
`

const UpdateHotel = `
	UPDATE hotels
	SET name = $2,
		city = $3,
		address = $4,
		description = $5,
		rating = $6
	WHERE id = $1
	RETURNING id, name, city, address, description, rating
`

const DeleteHotel = `
	DELETE FROM hotels
	WHERE id = $1
`
