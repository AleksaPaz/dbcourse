# Hotel Booking API

REST API для поиска отелей и бронирования номеров в сети отелей.

## Технологии

- Go 1.27.1
- PostgreSQL
- `pgx/v5` — подключение к PostgreSQL и выполнение SQL-запросов
- `chi/v5` — HTTP-маршрутизация
- UUID — первичные ключи
- `golang-migrate` — миграции БД

SQL-запросы находятся отдельно от Go-кода в `internal/repository/queries/`.

### Функциональные требования:
- Пользователь должен иметь возможность найти отель по названию, городу, оценкам, наличию номеров в указанные даты, цене самого дешевого номера.
- Пользователь должен иметь возможность изучить карточку с описанием отеля. Карточка должна включать в себя название, адрес, существующие виды номеров
- Пользователь должен иметь возможность посмотреть то, сколько и какие виды номеров доступны в отеле на указанную дату. Он также должен иметь возможность увидеть стоимость номера определенного типа на свою дату.
Будем считать, что стоимость номера меняется раз в день и не чаще.
- Пользователь должен иметь возможность забронировать номер в отеле на сайте.
Одна бронь может включать в себя один или больше номеров.
Пока будем считать, что платят они кэшом по прибытии.
- Пользователь должен иметь возможность просмотреть свои брони.
- Пользователь должен иметь возможность отменить бронь.
- Нельзя принимать новую бронь, если этот тип комнат закончился в данном отеле на эти даты. 
- (Опционально) Пользователь должен иметь возможность найти номера определенного типа на определенную дату среди всех отелей.

### Нефункциональные требования:

- чтение будет чаще записи, нужна большая пропускная способность на чтение
- отдаем приоритет скорости в поиске и консистентности(нельзя забронить одно место дважды) в бронировании

## Структура проекта

```text
.
├── cmd/api/                  # точка входа HTTP-сервера
├── internal/
│   ├── domain/                # доменные модели
│   ├── handlers/              # HTTP handlers и маршруты
│   └── repository/            # интерфейс и реализация PostgreSQL
│       └── queries/           # SQL-запросы
├── migrations/                # SQL-миграции
├── pkg/postgres/              # настройка пула PostgreSQL
├── images/                    # ER-диаграмма
├── Makefile
└── README.md
```

## Выделенные сущности системы

```text 
User (users) — пользователи системы: имя, фамилия, телефон, email.
Hotel (hotels) — отели: название, город, адрес, описание, рейтинг.
RoomType (room_type) — типы номеров: отель, название, вместимость, общее количество номеров, описание.
RoomInventory (room_inventory) — доступность и стоимость номеров определённого типа на конкретную дату.
Booking (booking) — бронирования: пользователь, отель, даты проживания, статус, общая стоимость, дата создания.
BookingItem (booking_item) — состав бронирования: тип номера и количество забронированных номеров.
```

## Связи между сущностями

```text
users → booking (1:N)
hotels → booking (1:N)
hotels → room_type (1:N)
room_type → room_inventory (1:N)
booking → booking_item (1:N)
room_type → booking_item (1:N)
``` 
## Примерная схема зависимостей в БД 

![schema](images/onlydbschema.drawio.png)

### Причины наличия избыточности и нарушения нормальных форм

1. **`room_inventory.hotel_id`.** Отель можно определить через `room_inventory.room_type_id -> room_type.hotel_id`, поэтому `hotel_id` в `room_inventory` является повторяющимся атрибутом и формально создаёт транзитивную зависимость. Поле оставлено для ускорения фильтрации календаря по отелю. Составной внешний ключ `(room_type_id, hotel_id)` не позволяет сохранить противоречивую пару. (нарушение 3НФ)
2. **`room_inventory.available_rooms`.** Остаток можно вычислять из общего фонда `room_type.total_rooms` и активных бронирований. Однако такое вычисление при каждом поиске потребовало бы агрегирования бронирований. Поэтому доступность хранится как предварительно рассчитанный календарный остаток и атомарно уменьшается/увеличивается при создании/отмене брони. Ограничение `CHECK (available_rooms >= 0)` запрещает отрицательный остаток.(дублирование состояния)
3. **`booking.total_price`.** Итоговая стоимость является суммой цен по ночам и позициям бронирования, то есть вычисляемым значением. Она сохраняется в `booking`, чтобы зафиксировать сумму на момент бронирования и быстро показывать историю без повторного расчёта по текущему календарю цен. Индивидуальная цена каждой ночи в текущей модели отдельно не сохраняется; `booking_item` содержит только тип номера и количество.(историческое дублирование)

## REST API

### Health Check

GET /v1/healthcheck -> `{ "status": "available", "system_info": { "environment": "string", "version": "string" } }`

### Users

POST /v1/users -> `{ "user": { "id": "uuid", "name": "string", "surname": "string", "phone": "string", "email": "string" } }`

Request:
```json
{
  "name": "Alex",
  "surname": "Smith",
  "phone": "+79991234567",
  "email": "alex@example.com"
}
```

GET /v1/users?limit=20&offset=0 -> `{ "users": [User] }`

GET /v1/users/{id} -> `{ "user": User }`

PUT /v1/users/{id} -> `{ "user": User }`

Request:
```json
{
  "name": "Alex",
  "surname": "Smith",
  "phone": "+79991234567",
  "email": "alex.new@example.com"
}
```

PATCH /v1/users/{id} -> `{ "user": User }`

Request:
```json
{
  "surname": "Johnson"
}
```

DELETE /v1/users/{id} -> `{ "message": "user deleted" }`

### Hotels

POST /v1/hotels -> `{ "hotel": Hotel }`

Request:
```json
{
  "name": "Grand Hotel",
  "city": "Paris",
  "address": "10 Rue de Rivoli",
  "description": "Comfortable hotel in the city center",
  "rating": 4.7
}
```

GET /v1/hotels?city=Paris&limit=20&offset=0 -> `{ "hotels": [Hotel] }`

GET /v1/hotels/{id} -> `{ "hotel": Hotel }`

PUT /v1/hotels/{id} -> `{ "hotel": Hotel }`

Request:
```json
{
  "name": "Grand Hotel",
  "city": "Paris",
  "address": "10 Rue de Rivoli",
  "description": "Updated description",
  "rating": 4.8
}
```

PATCH /v1/hotels/{id} -> `{ "hotel": Hotel }`

Request:
```json
{
  "rating": 4.9
}
```

DELETE /v1/hotels/{id} -> `{ "message": "hotel deleted" }`

### Room Types

POST /v1/hotels/{hotel_id}/room-types -> `{ "room_type": RoomType }`

Request:
```json
{
  "name": "Standard Double",
  "capacity": 2,
  "total_rooms": 5,
  "description": "Standard room for two guests"
}
```

GET /v1/hotels/{hotel_id}/room-types -> `{ "room_types": [RoomType] }`

GET /v1/room-types/{id} -> `{ "room_type": RoomType }`

PUT /v1/room-types/{id} -> `{ "room_type": RoomType }`

Request:
```json
{
  "name": "Deluxe Double",
  "capacity": 3,
  "total_rooms": 7,
  "description": "Updated room description"
}
```

PATCH /v1/room-types/{id} -> `{ "room_type": RoomType }`

Request:
```json
{
  "capacity": 4
}
```

DELETE /v1/room-types/{id} -> `{ "message": "room type deleted" }`

### Room Inventory

POST /v1/room-types/{room_type_id}/inventory -> `{ "room_inventory": RoomInventory }`

Request:
```json
{
  "stay_date": "2027-01-20",
  "price": 100,
  "available_rooms": 5
}
```

GET /v1/room-types/{room_type_id}/inventory -> `{ "room_inventory": [RoomInventory] }`

GET /v1/room-inventory/{id} -> `{ "room_inventory": RoomInventory }`

PUT /v1/room-inventory/{id} -> `{ "room_inventory": RoomInventory }`

Request:
```json
{
  "stay_date": "2027-01-21",
  "price": 120,
  "available_rooms": 5
}
```

PATCH /v1/room-inventory/{id} -> `{ "room_inventory": RoomInventory }`

Request:
```json
{
  "price": 150
}
```

DELETE /v1/room-inventory/{id} -> `{ "message": "room inventory deleted" }`

### Bookings

POST /v1/bookings -> `{ "booking": Booking, "items": [BookingItem] }`

Request:
```json
{
  "user_id": "uuid",
  "hotel_id": "uuid",
  "check_in": "2027-01-20",
  "check_out": "2027-01-22",
  "items": [
    {
      "room_type_id": "uuid",
      "rooms_count": 2
    }
  ]
}
```

GET /v1/bookings/{id} -> `{ "booking": Booking, "items": [BookingItem] }`

GET /v1/users/{user_id}/bookings -> `{ "bookings": [Booking] }`

POST /v1/bookings/{id}/cancel -> `{ "message": "booking cancelled" }`

Request:
```json
{
  "user_id": "uuid"
}
```

### HTTP Status Codes

- **200 OK** — успешное чтение, обновление или удаление.
- **201 Created** — успешное создание ресурса.
- **400 Bad Request** — некорректный формат запроса или неверные данные.
- **404 Not Found** — запрашиваемая запись не найдена.
- **409 Conflict** — недостаточно свободных номеров для бронирования.
- **500 Internal Server Error** — внутренняя ошибка сервера или базы данных.
- **405 Method Not Allowed** — неподдерживаемый HTTP-метод.

## Для запуска проекта нужно:

### Требования

- Go 1.27.1
- PostgreSQL
- CLI `migrate` из `golang-migrate`

Скопировать себе проект локально и запустить postgresql
В makefile поменять DATABASE на путь к вашей локальной БД
В корне проекта выполнить make dbu
cd cmd/api
go run main.go -db-dsn=postgres://postgesuser:postgrespassword@localhost/databasename

## Проверки кода

```bash
go test ./...
go vet ./...
```
