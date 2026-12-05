package services_test

import (
	"testing"
	"time"

	"damolish/internal/db"
	"damolish/internal/services"
	"damolish/migrations"
)

func TestHaversineKM(t *testing.T) {
	// Distance from Amir Temur Square to Anhor Park is roughly 1.2 - 1.5 km
	dist := services.HaversineKM(41.3111, 69.2797, 41.3168, 69.2665)
	if dist < 1.0 || dist > 2.0 {
		t.Fatalf("expected distance between 1.0 and 2.0 km, got %v", dist)
	}
}

func TestBookingLifecycleAndConflict(t *testing.T) {
	conn, err := db.Open(":memory:", migrations.InitSQL)
	if err != nil {
		t.Fatalf("open in-memory db: %v", err)
	}
	defer conn.Close()

	svc := services.NewBookingService(conn)

	// Place 1 is seeded as central, available, booking_enabled=true; User 2 is seeded user.
	checkIn := time.Now().Add(2 * time.Hour).Truncate(time.Minute)
	checkOut := checkIn.Add(3 * time.Hour)

	// Must reject without agreement acceptance
	_, err = svc.CreateBooking(services.CreateBookingInput{
		UserID:            2,
		PlaceID:           1,
		CheckInAt:         checkIn,
		CheckOutAt:        checkOut,
		AgreementAccepted: false,
	})
	if err == nil {
		t.Fatal("expected error when agreement is not accepted")
	}

	booking, err := svc.CreateBooking(services.CreateBookingInput{
		UserID:            2,
		PlaceID:           1,
		CheckInAt:         checkIn,
		CheckOutAt:        checkOut,
		AgreementAccepted: true,
	})
	if err != nil {
		t.Fatalf("unexpected booking error: %v", err)
	}
	if booking.Status != "confirmed" || booking.Agreement == nil || !booking.Agreement.UserAccepted {
		t.Fatalf("unexpected booking state: %+v", booking)
	}

	// Overlapping booking must be rejected
	_, err = svc.CreateBooking(services.CreateBookingInput{
		UserID:            2,
		PlaceID:           1,
		CheckInAt:         checkIn.Add(30 * time.Minute),
		CheckOutAt:        checkOut.Add(30 * time.Minute),
		AgreementAccepted: true,
	})
	if err == nil {
		t.Fatal("expected overlap conflict error")
	}

	// Check-in and check-out
	if err := svc.CheckIn(booking.ID, 2, false); err != nil {
		t.Fatalf("check-in failed: %v", err)
	}
	if err := svc.CheckOut(booking.ID, 2, false); err != nil {
		t.Fatalf("check-out failed: %v", err)
	}
}
