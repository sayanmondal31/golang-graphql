package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/sayanmondal31/golang-graphql/repository/db"
)

type BookingService struct {
	q *db.Queries
}

func NewBookingSerive(q *db.Queries) *BookingService {
	return &BookingService{
		q: q,
	}
}

func (s *BookingService) Create(ctx context.Context, title string, userID uuid.UUID) (db.Booking, error) {

	return s.q.CreateBooking(ctx, db.CreateBookingParams{UserID: userID, Title: title})
}

func (s *BookingService) List(ctx context.Context) ([]db.Booking, error) {
	return s.q.ListBookings(ctx)
}

func (s *BookingService) Get(ctx context.Context, id uuid.UUID) (db.Booking, error) {
	return s.q.BookingDetail(ctx)
}
