-- Таблица пользователей системы бронирования.
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    surname TEXT NOT NULL,
    phone TEXT NOT NULL CHECK (phone ~ '^\+[1-9]\d{6,14}$'),
    email TEXT NOT NULL UNIQUE
);

-- Таблица отелей, доступных для бронирования.
CREATE TABLE hotels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    city TEXT NOT NULL,
    address TEXT NOT NULL,
    description TEXT,
    rating NUMERIC(3, 2) NOT NULL DEFAULT 0.00
        CHECK (rating >= 0 AND rating <= 5)
);

-- Типы номеров, принадлежащие конкретному отелю.
CREATE TABLE room_type (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    hotel_id UUID NOT NULL REFERENCES hotels(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    capacity SMALLINT NOT NULL CHECK (capacity > 0),
    total_rooms INTEGER NOT NULL CHECK (total_rooms > 0),
    description TEXT,
    CONSTRAINT room_type_hotel_name_unique UNIQUE (hotel_id, name),
    -- Ограничение необходимо для составного внешнего ключа в таблице room_inventory.
    CONSTRAINT room_type_id_hotel_unique UNIQUE (id, hotel_id)
);

-- Наличие и стоимость номеров определённого типа на конкретную дату.
CREATE TABLE room_inventory (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_type_id UUID NOT NULL,
    hotel_id UUID NOT NULL,
    stay_date DATE NOT NULL,
    price NUMERIC(10, 2) NOT NULL CHECK (price >= 0),
    available_rooms INTEGER NOT NULL CHECK (available_rooms >= 0),
    -- Проверяем, что указанный тип номера действительно принадлежит этому отелю.
    CONSTRAINT inventory_room_hotel_fk
        FOREIGN KEY (room_type_id, hotel_id)
        REFERENCES room_type(id, hotel_id) ON DELETE CASCADE,
    CONSTRAINT inventory_room_date_unique UNIQUE (room_type_id, stay_date)
);

-- Бронирования, созданные пользователями в определённых отелях.
CREATE TABLE booking (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    hotel_id UUID NOT NULL REFERENCES hotels(id) ON DELETE RESTRICT,
    check_in DATE NOT NULL,
    check_out DATE NOT NULL,
    status TEXT NOT NULL DEFAULT 'CONFIRMED'
        CHECK (status IN ('CONFIRMED', 'CANCELLED', 'COMPLETED')),
    total_price NUMERIC(12, 2) NOT NULL CHECK (total_price >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT booking_dates_check CHECK (check_out > check_in)
);

-- Состав бронирования: типы номеров, их количество и стоимость за ночь.
CREATE TABLE booking_item (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id UUID NOT NULL REFERENCES booking(id) ON DELETE CASCADE,
    room_type_id UUID NOT NULL REFERENCES room_type(id) ON DELETE RESTRICT,
    rooms_count INTEGER NOT NULL CHECK (rooms_count > 0),
    CONSTRAINT booking_item_room_type_unique UNIQUE (booking_id, room_type_id)
);

-- Индекс для поиска отелей по городу с сортировкой по рейтингу.
CREATE INDEX idx_hotels_city_rating
    ON hotels(city, rating DESC);

-- Частичный индекс для поиска доступных номеров по отелю, дате и цене.
CREATE INDEX idx_inventory_search
    ON room_inventory(hotel_id, stay_date, price)
    WHERE available_rooms > 0;

-- Индекс для быстрого поиска бронирований конкретного пользователя.
CREATE INDEX idx_booking_user
    ON booking(user_id);
