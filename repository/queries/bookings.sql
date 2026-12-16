-- name: CreateBooking :one
INSERT INTO bookings (user_id, title)
VALUES ($1, $2)
RETURNING *;

-- name: ListBookings :many
SELECT * FROM bookings ORDER BY created_at;

-- name: BookingDetail :one
SELECT * FROM bookings;