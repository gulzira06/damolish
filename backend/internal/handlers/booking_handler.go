package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"damolish/internal/middleware"
	"damolish/internal/models"
	"damolish/internal/services"
)

type BookingHandler struct {
	DB      *sql.DB
	Service *services.BookingService
}

func NewBookingHandler(db *sql.DB, svc *services.BookingService) *BookingHandler {
	return &BookingHandler{DB: db, Service: svc}
}

type createBookingRequest struct {
	PlaceID           int64  `json:"place_id"`
	CheckInAt         string `json:"check_in_at"`
	CheckOutAt        string `json:"check_out_at"`
	AgreementAccepted bool   `json:"agreement_accepted"`
}

func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())

	var req createBookingRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri JSON formati")
		return
	}

	checkIn, err := parseFlexibleTime(req.CheckInAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Kelish vaqti formati noto'g'ri")
		return
	}
	checkOut, err := parseFlexibleTime(req.CheckOutAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Ketish vaqti formati noto'g'ri")
		return
	}

	booking, err := h.Service.CreateBooking(services.CreateBookingInput{
		UserID:            claims.UserID,
		PlaceID:           req.PlaceID,
		CheckInAt:         checkIn,
		CheckOutAt:        checkOut,
		AgreementAccepted: req.AgreementAccepted,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, booking)
}

func (h *BookingHandler) ListMy(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	h.listBookings(w, &claims.UserID)
}

func (h *BookingHandler) AdminListAll(w http.ResponseWriter, r *http.Request) {
	h.listBookings(w, nil)
}

func (h *BookingHandler) listBookings(w http.ResponseWriter, onlyUserID *int64) {
	query := `
		SELECT b.id, b.user_id, u.full_name, b.place_id, p.name, p.address,
		       b.check_in_at, b.check_out_at, b.status, b.created_at,
		       a.id, a.terms, a.user_accepted, a.accepted_at, a.actual_arrival_at, a.actual_departure_at
		FROM bookings b
		JOIN users u ON u.id = b.user_id
		JOIN places p ON p.id = b.place_id
		LEFT JOIN agreements a ON a.booking_id = b.id`
	var args []any
	if onlyUserID != nil {
		query += ` WHERE b.user_id = ?`
		args = append(args, *onlyUserID)
	}
	query += ` ORDER BY b.check_in_at DESC, b.id DESC`

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Band qilishlar ro'yxatini yuklashda xato")
		return
	}
	defer rows.Close()

	items := make([]models.Booking, 0)
	for rows.Next() {
		var b models.Booking
		var agID sql.NullInt64
		var agTerms sql.NullString
		var agAccepted sql.NullBool
		var agAcceptedAt, agArrival, agDeparture sql.NullTime
		if err := rows.Scan(
			&b.ID, &b.UserID, &b.UserName, &b.PlaceID, &b.PlaceName, &b.PlaceAddr,
			&b.CheckInAt, &b.CheckOutAt, &b.Status, &b.CreatedAt,
			&agID, &agTerms, &agAccepted, &agAcceptedAt, &agArrival, &agDeparture,
		); err != nil {
			continue
		}
		if agID.Valid {
			ag := &models.Agreement{
				ID:           agID.Int64,
				BookingID:    b.ID,
				Terms:        agTerms.String,
				UserAccepted: agAccepted.Bool,
			}
			if agAcceptedAt.Valid {
				t := agAcceptedAt.Time
				ag.AcceptedAt = &t
			}
			if agArrival.Valid {
				t := agArrival.Time
				ag.ActualArrivalAt = &t
			}
			if agDeparture.Valid {
				t := agDeparture.Time
				ag.ActualDepartureAt = &t
			}
			b.Agreement = ag
		}
		items = append(items, b)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *BookingHandler) CheckIn(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri band qilish ID")
		return
	}
	if err := h.Service.CheckIn(id, claims.UserID, claims.Role == "admin"); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "active", "message": "Kelish vaqti qayd etildi"})
}

func (h *BookingHandler) CheckOut(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri band qilish ID")
		return
	}
	if err := h.Service.CheckOut(id, claims.UserID, claims.Role == "admin"); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "completed", "message": "Joyni tark etish qayd etildi"})
}

func parseFlexibleTime(raw string) (time.Time, error) {
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04",
		"2006-01-02 15:04",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, strconv.ErrSyntax
}
