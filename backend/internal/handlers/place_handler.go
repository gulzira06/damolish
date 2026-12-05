package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"damolish/internal/models"
	"damolish/internal/services"
)

type PlaceHandler struct {
	DB *sql.DB
}

func NewPlaceHandler(db *sql.DB) *PlaceHandler {
	return &PlaceHandler{DB: db}
}

func (h *PlaceHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	centralOnly := q.Get("central") == "true"
	availableOnly := q.Get("available") == "true"
	search := strings.ToLower(strings.TrimSpace(q.Get("q")))

	var hasUserLoc bool
	var userLat, userLng float64
	if q.Get("lat") != "" && q.Get("lng") != "" {
		lat, err1 := strconv.ParseFloat(q.Get("lat"), 64)
		lng, err2 := strconv.ParseFloat(q.Get("lng"), 64)
		if err1 == nil && err2 == nil {
			hasUserLoc = true
			userLat, userLng = lat, lng
		}
	}

	var maxPrice float64
	if q.Get("max_price") != "" {
		if v, err := strconv.ParseFloat(q.Get("max_price"), 64); err == nil {
			maxPrice = v
		}
	}

	var radiusKM float64
	if q.Get("radius") != "" {
		if v, err := strconv.ParseFloat(q.Get("radius"), 64); err == nil {
			radiusKM = v
		}
	}

	rows, err := h.DB.Query(
		`SELECT id, name, description, price, address, latitude, longitude, is_central, booking_enabled, status, amenities, capacity, created_at
		 FROM places ORDER BY is_central DESC, price ASC, id ASC`,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Joylar ro'yxatini yuklashda xato")
		return
	}
	defer rows.Close()

	items := make([]models.Place, 0)
	for rows.Next() {
		var p models.Place
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.Price, &p.Address,
			&p.Latitude, &p.Longitude, &p.IsCentral, &p.BookingEnabled,
			&p.Status, &p.Amenities, &p.Capacity, &p.CreatedAt,
		); err != nil {
			writeError(w, http.StatusInternalServerError, "Ma'lumotlarni o'qishda xato")
			return
		}

		if centralOnly && !p.IsCentral {
			continue
		}
		if availableOnly && p.Status != "available" {
			continue
		}
		if maxPrice > 0 && p.Price > maxPrice {
			continue
		}
		if search != "" {
			haystack := strings.ToLower(p.Name + " " + p.Address + " " + p.Description + " " + p.Amenities)
			if !strings.Contains(haystack, search) {
				continue
			}
		}

		if hasUserLoc {
			dist := services.HaversineKM(userLat, userLng, p.Latitude, p.Longitude)
			if radiusKM > 0 && dist > radiusKM {
				continue
			}
			p.DistanceKM = &dist
		}

		items = append(items, p)
	}
	_ = rows.Close()

	for i := range items {
		items[i].Images, _ = h.loadPlaceImages(items[i].ID)
	}

	if hasUserLoc {
		sort.SliceStable(items, func(i, j int) bool {
			if items[i].DistanceKM == nil || items[j].DistanceKM == nil {
				return false
			}
			return *items[i].DistanceKM < *items[j].DistanceKM
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *PlaceHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri joy identifikatori")
		return
	}

	var p models.Place
	err = h.DB.QueryRow(
		`SELECT id, name, description, price, address, latitude, longitude, is_central, booking_enabled, status, amenities, capacity, created_at
		 FROM places WHERE id = ?`,
		id,
	).Scan(
		&p.ID, &p.Name, &p.Description, &p.Price, &p.Address,
		&p.Latitude, &p.Longitude, &p.IsCentral, &p.BookingEnabled,
		&p.Status, &p.Amenities, &p.Capacity, &p.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Dam olish joyi topilmadi")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Server xatosi")
		return
	}

	p.Images, _ = h.loadPlaceImages(p.ID)
	writeJSON(w, http.StatusOK, p)
}

func (h *PlaceHandler) AdminAvailable(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(
		`SELECT id, name, description, price, address, latitude, longitude, is_central, booking_enabled, status, amenities, capacity, created_at
		 FROM places ORDER BY CASE WHEN status = 'available' THEN 0 ELSE 1 END, is_central DESC, id ASC`,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Bo'sh joylarni yuklashda xato")
		return
	}
	defer rows.Close()

	all := make([]models.Place, 0)
	for rows.Next() {
		var p models.Place
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.Price, &p.Address,
			&p.Latitude, &p.Longitude, &p.IsCentral, &p.BookingEnabled,
			&p.Status, &p.Amenities, &p.Capacity, &p.CreatedAt,
		); err != nil {
			continue
		}
		all = append(all, p)
	}
	_ = rows.Close()

	available := make([]models.Place, 0)
	for i := range all {
		all[i].Images, _ = h.loadPlaceImages(all[i].ID)
		if all[i].Status == "available" {
			available = append(available, all[i])
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"available_count": len(available),
		"total_count":     len(all),
		"available":       available,
		"items":           all,
	})
}

type toggleBookingServiceRequest struct {
	BookingEnabled *bool   `json:"booking_enabled"`
	Status         *string `json:"status"`
}

func (h *PlaceHandler) AdminUpdateBookingService(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri joy ID")
		return
	}

	var req toggleBookingServiceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri JSON formati")
		return
	}

	if req.BookingEnabled != nil {
		if _, err := h.DB.Exec(`UPDATE places SET booking_enabled = ? WHERE id = ?`, *req.BookingEnabled, id); err != nil {
			writeError(w, http.StatusInternalServerError, "Band qilish xizmatini yangilashda xato")
			return
		}
	}
	if req.Status != nil {
		st := *req.Status
		if st != "available" && st != "occupied" && st != "maintenance" {
			writeError(w, http.StatusBadRequest, "Holat 'available', 'occupied' yoki 'maintenance' bo'lishi kerak")
			return
		}
		if _, err := h.DB.Exec(`UPDATE places SET status = ? WHERE id = ?`, st, id); err != nil {
			writeError(w, http.StatusInternalServerError, "Holatni yangilashda xato")
			return
		}
	}

	h.GetByID(w, r)
}

func (h *PlaceHandler) loadPlaceImages(placeID int64) ([]models.PlaceImage, error) {
	rows, err := h.DB.Query(
		`SELECT id, place_id, image_url, parallax_speed, sort_order
		 FROM place_images WHERE place_id = ? ORDER BY sort_order ASC, id ASC`,
		placeID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	imgs := make([]models.PlaceImage, 0)
	for rows.Next() {
		var img models.PlaceImage
		if err := rows.Scan(&img.ID, &img.PlaceID, &img.ImageURL, &img.ParallaxSpeed, &img.SortOrder); err == nil {
			imgs = append(imgs, img)
		}
	}
	return imgs, nil
}
