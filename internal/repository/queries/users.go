package queries

const CreateUser = `
    INSERT INTO users (name, surname, phone, email)
    VALUES ($1, $2, $3, $4)
    RETURNING id, name, surname, phone, email
`

const GetUserByID = `
    SELECT id, name, surname, phone, email
    FROM users
    WHERE id = $1
`

const ListUsers = `
    SELECT id, name, surname, phone, email
    FROM users
    ORDER BY surname, name, id
    LIMIT $1 OFFSET $2
`

const UpdateUser = `
    UPDATE users
    SET name = $2,
        surname = $3,
        phone = $4,
        email = $5
    WHERE id = $1
    RETURNING id, name, surname, phone, email
`

const DeleteUser = `
    DELETE FROM users
    WHERE id = $1
`
