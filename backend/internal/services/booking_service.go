package services

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

	"damolish/internal/models"
)

const DefaultAgreementTerms = "Foydalanuvchi kelishuvda belgilangan vaqtda dam olish joyiga yetib kelishi, tozalik va tartibga rioya qilishi hamda kelishuv muddati tugashi bilan joyni o'z vaqtida tark etishi shart."

// HaversineKM computes great-circle distance in kilometers between two lat/lng coordinates.
func HaversineKM(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusKM = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0
	rLat1 := lat1 * math.Pi / 180.0
	rLat2 := lat2 * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(rLat1)*math.Cos(rLat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return math.Round(earthRadiusKM*c*100) / 100
}

type CreateBookingInput struct {
	UserID            int64
	PlaceID           int64
	CheckInAt         time.Time
	CheckOutAt        time.Time
	AgreementAccepted bool
	CustomTerms       string
}

type BookingService struct {
	DB *sql.DB
}

func NewBookingService(db *sql.DB) *BookingService {
	return &BookingService{DB: db}
}

// CreateBooking validates place availability, booking service activation, and agreement acceptance,
// then atomically inserts the booking and agreement rows.
func (s *BookingService) CreateBooking(in CreateBookingInput) (*models.Booking, error) {
	if !in.AgreementAccepted {
		return nil, errors.New("joy band qilish uchun kelishuv shartlarini tasdiqlash majburiy")
	}
	if !in.CheckOutAt.After(in.CheckInAt) {
		return nil, errors.New("ketish vaqti kelish vaqtidan keyin bo'lishi kerak")
	}

	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var placeName, placeAddr, placeStatus string
	var bookingEnabled bool
	err = tx.QueryRow(
		`SELECT name, address, status, booking_enabled FROM places WHERE id = ?`,
		in.PlaceID,
	).Scan(&placeName, &placeAddr, &placeStatus, &bookingEnabled)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("dam olish joyi topilmadi")
	}
	if err != nil {
		return nil, err
	}
	if !bookingEnabled {
		return nil, errors.New("ushbu joy uchun band qilish xizmati admin tomonidan hali ishga tushirilmagan")
	}
	if placeStatus == "maintenance" {
		return nil, errors.New("ushbu joy hozirda ta'mirlash holatida")
	}

	var overlapCount int
	err = tx.QueryRow(
		`SELECT COUNT(*) FROM bookings
		 WHERE place_id = ?
		   AND status IN ('pending', 'confirmed', 'active')
		   AND check_in_at < ?
		   AND check_out_at > ?`,
		in.PlaceID, in.CheckOutAt.UTC(), in.CheckInAt.UTC(),
	).Scan(&overlapCount)
	if err != nil {
		return nil, err
	}
	if overlapCount > 0 {
		return nil, errors.New("tanlangan vaqt oralig'ida ushbu joy allaqachon band qilingan")
	}

	res, err := tx.Exec(
		`INSERT INTO bookings (user_id, place_id, check_in_at, check_out_at, status)
		 VALUES (?, ?, ?, ?, 'confirmed')`,
		in.UserID, in.PlaceID, in.CheckInAt.UTC(), in.CheckOutAt.UTC(),
	)
	if err != nil {
		return nil, err
	}
	bookingID, _ := res.LastInsertId()

	terms := in.CustomTerms
	if terms == "" {
		terms = fmt.Sprintf("%s Kelish vaqti: %s, Tark etish vaqti: %s.",
			DefaultAgreementTerms,
			in.CheckInAt.Format("2006-01-02 15:04"),
			in.CheckOutAt.Format("2006-01-02 15:04"),
		)
	}
	now := time.Now().UTC()
	agRes, err := tx.Exec(
		`INSERT INTO agreements (booking_id, terms, user_accepted, accepted_at) VALUES (?, ?, 1, ?)`,
		bookingID, terms, now,
	)
	if err != nil {
		return nil, err
	}
	agID, _ := agRes.LastInsertId()

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &models.Booking{
		ID:         bookingID,
		UserID:     in.UserID,
		PlaceID:    in.PlaceID,
		PlaceName:  placeName,
		PlaceAddr:  placeAddr,
		CheckInAt:  in.CheckInAt,
		CheckOutAt: in.CheckOutAt,
		Status:     "confirmed",
		CreatedAt:  now,
		Agreement: &models.Agreement{
			ID:           agID,
			BookingID:    bookingID,
			Terms:        terms,
			UserAccepted: true,
			AcceptedAt:   &now,
		},
	}, nil
}

// CheckIn marks the booking as active, records actual arrival time, and marks the place occupied.
func (s *BookingService) CheckIn(bookingID, actorID int64, isAdmin bool) error {
	return s.transitionBooking(bookingID, actorID, isAdmin, "confirmed", "active", true)
}

// CheckOut marks the booking as completed, records actual departure time, and frees the place.
func (s *BookingService) CheckOut(bookingID, actorID int64, isAdmin bool) error {
	return s.transitionBooking(bookingID, actorID, isAdmin, "active", "completed", false)
}

func (s *BookingService) transitionBooking(bookingID, actorID int64, isAdmin bool, expectedStatus, nextStatus string, isArrival bool) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var ownerID, placeID int64
	var status string
	err = tx.QueryRow(`SELECT user_id, place_id, status FROM bookings WHERE id = ?`, bookingID).
		Scan(&ownerID, &placeID, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("band qilish topilmadi")
	}
	if err != nil {
		return err
	}
	if !isAdmin && ownerID != actorID {
		return errors.New("bu band qilishni o'zgartirishga ruxsatingiz yo'q")
	}
	if status != expectedStatus {
		return fmt.Errorf("band qilish holati '%s' bo'lishi kerak (hozirgi: '%s')", expectedStatus, status)
	}

	now := time.Now().UTC()
	if _, err := tx.Exec(`UPDATE bookings SET status = ? WHERE id = ?`, nextStatus, bookingID); err != nil {
		return err
	}

	if isArrival {
		if _, err := tx.Exec(`UPDATE agreements SET actual_arrival_at = ? WHERE booking_id = ?`, now, bookingID); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE places SET status = 'occupied' WHERE id = ?`, placeID); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(`UPDATE agreements SET actual_departure_at = ? WHERE booking_id = ?`, now, bookingID); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE places SET status = 'available' WHERE id = ?`, placeID); err != nil {
			return err
		}
	}

	return tx.Commit()
}
