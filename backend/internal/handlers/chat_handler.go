package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"damolish/internal/middleware"
	"damolish/internal/models"
	"damolish/internal/services"
)

type ChatHandler struct {
	DB            *sql.DB
	Hub           *services.ChatHub
	OneShotStream bool
}

func NewChatHandler(db *sql.DB, hub *services.ChatHub) *ChatHandler {
	return &ChatHandler{DB: db, Hub: hub}
}

// OpenOrGetRoom ensures a private chat room exists between the logged-in user and an admin.
func (h *ChatHandler) OpenOrGetRoom(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	if claims.Role == "admin" {
		h.ListRooms(w, r)
		return
	}

	var roomID int64
	err := h.DB.QueryRow(`SELECT id FROM chat_rooms WHERE user_id = ? ORDER BY id DESC LIMIT 1`, claims.UserID).Scan(&roomID)
	if errors.Is(err, sql.ErrNoRows) {
		var adminID sql.NullInt64
		_ = h.DB.QueryRow(`SELECT id FROM users WHERE role = 'admin' ORDER BY id ASC LIMIT 1`).Scan(&adminID)
		res, err := h.DB.Exec(
			`INSERT INTO chat_rooms (user_id, admin_id) VALUES (?, ?)`,
			claims.UserID, adminID,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Suhbat xonasini yaratishda xato")
			return
		}
		roomID, _ = res.LastInsertId()
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "Suhbat xonasini olishda xato")
		return
	}

	room, err := h.loadRoom(roomID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Xonani yuklashda xato")
		return
	}
	writeJSON(w, http.StatusOK, room)
}

func (h *ChatHandler) ListRooms(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())

	query := `
		SELECT cr.id, cr.user_id, u.full_name, u.contact, cr.admin_id, COALESCE(a.full_name, ''),
		       cr.user_needs_summary, cr.recommended_place_id, cr.created_at
		FROM chat_rooms cr
		JOIN users u ON u.id = cr.user_id
		LEFT JOIN users a ON a.id = cr.admin_id`
	var args []any
	if claims.Role != "admin" {
		query += ` WHERE cr.user_id = ?`
		args = append(args, claims.UserID)
	}
	query += ` ORDER BY cr.id DESC`

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Suhbatlarni yuklashda xato")
		return
	}
	defer rows.Close()

	rooms := make([]models.ChatRoom, 0)
	for rows.Next() {
		var rm models.ChatRoom
		if err := rows.Scan(
			&rm.ID, &rm.UserID, &rm.UserName, &rm.UserContact,
			&rm.AdminID, &rm.AdminName, &rm.UserNeedsSummary, &rm.RecommendedPlaceID, &rm.CreatedAt,
		); err != nil {
			continue
		}
		rooms = append(rooms, rm)
	}
	_ = rows.Close()

	for i := range rooms {
		if rooms[i].RecommendedPlaceID != nil {
			rooms[i].RecommendedPlace = h.loadRecommendedPlace(*rooms[i].RecommendedPlaceID)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": rooms})
}

func (h *ChatHandler) ListMessages(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	roomID, err := strconv.ParseInt(r.PathValue("roomId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri xona ID")
		return
	}
	if !h.canAccessRoom(roomID, claims) {
		writeError(w, http.StatusForbidden, "Ushbu suhbatga kirish ruxsatingiz yo'q")
		return
	}

	rows, err := h.DB.Query(
		`SELECT m.id, m.room_id, m.sender_id, u.full_name, u.role, m.content, m.sent_at
		 FROM messages m
		 JOIN users u ON u.id = m.sender_id
		 WHERE m.room_id = ?
		 ORDER BY m.id ASC`,
		roomID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Xabarlarni yuklashda xato")
		return
	}
	defer rows.Close()

	msgs := make([]models.Message, 0)
	for rows.Next() {
		var msg models.Message
		if err := rows.Scan(&msg.ID, &msg.RoomID, &msg.SenderID, &msg.SenderName, &msg.SenderRole, &msg.Content, &msg.SentAt); err == nil {
			msgs = append(msgs, msg)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": msgs})
}

type sendMessageRequest struct {
	Content string `json:"content"`
}

func (h *ChatHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	roomID, err := strconv.ParseInt(r.PathValue("roomId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri xona ID")
		return
	}
	if !h.canAccessRoom(roomID, claims) {
		writeError(w, http.StatusForbidden, "Ushbu suhbatga xabar yuborish ruxsatingiz yo'q")
		return
	}

	var req sendMessageRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri JSON formati")
		return
	}
	req.Content = strings.TrimSpace(req.Content)
	if req.Content == "" {
		writeError(w, http.StatusBadRequest, "Xabar matni bo'sh bo'lishi mumkin emas")
		return
	}

	if claims.Role == "admin" {
		_, _ = h.DB.Exec(`UPDATE chat_rooms SET admin_id = COALESCE(admin_id, ?) WHERE id = ?`, claims.UserID, roomID)
	}

	res, err := h.DB.Exec(
		`INSERT INTO messages (room_id, sender_id, content) VALUES (?, ?, ?)`,
		roomID, claims.UserID, req.Content,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Xabarni saqlashda xato")
		return
	}
	msgID, _ := res.LastInsertId()

	var msg models.Message
	_ = h.DB.QueryRow(
		`SELECT m.id, m.room_id, m.sender_id, u.full_name, u.role, m.content, m.sent_at
		 FROM messages m JOIN users u ON u.id = m.sender_id WHERE m.id = ?`,
		msgID,
	).Scan(&msg.ID, &msg.RoomID, &msg.SenderID, &msg.SenderName, &msg.SenderRole, &msg.Content, &msg.SentAt)

	h.Hub.Broadcast(roomID, services.ChatEvent{Type: "message", Message: &msg})
	writeJSON(w, http.StatusCreated, msg)
}

type recommendRequest struct {
	UserNeedsSummary   string `json:"user_needs_summary"`
	RecommendedPlaceID int64  `json:"recommended_place_id"`
}

// AdminRecommend records user needs and attaches a recommended place to the private chat room.
func (h *ChatHandler) AdminRecommend(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	roomID, err := strconv.ParseInt(r.PathValue("roomId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri xona ID")
		return
	}

	var req recommendRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri JSON formati")
		return
	}
	req.UserNeedsSummary = strings.TrimSpace(req.UserNeedsSummary)
	if req.RecommendedPlaceID <= 0 {
		writeError(w, http.StatusBadRequest, "Tavsiya etiladigan joyni tanlang")
		return
	}

	place := h.loadRecommendedPlace(req.RecommendedPlaceID)
	if place == nil {
		writeError(w, http.StatusNotFound, "Tavsiya etilgan joy topilmadi")
		return
	}

	if _, err := h.DB.Exec(
		`UPDATE chat_rooms SET admin_id = ?, user_needs_summary = ?, recommended_place_id = ? WHERE id = ?`,
		claims.UserID, req.UserNeedsSummary, req.RecommendedPlaceID, roomID,
	); err != nil {
		writeError(w, http.StatusInternalServerError, "Tavsiyani saqlashda xato")
		return
	}

	autoText := fmt.Sprintf("Tavsiya: \"%s\" (%s) — %.0f so'm/soat. Ehtiyojingiz: %s",
		place.Name, place.Address, place.Price, req.UserNeedsSummary)
	res, err := h.DB.Exec(
		`INSERT INTO messages (room_id, sender_id, content) VALUES (?, ?, ?)`,
		roomID, claims.UserID, autoText,
	)
	if err == nil {
		msgID, _ := res.LastInsertId()
		var msg models.Message
		_ = h.DB.QueryRow(
			`SELECT m.id, m.room_id, m.sender_id, u.full_name, u.role, m.content, m.sent_at
			 FROM messages m JOIN users u ON u.id = m.sender_id WHERE m.id = ?`,
			msgID,
		).Scan(&msg.ID, &msg.RoomID, &msg.SenderID, &msg.SenderName, &msg.SenderRole, &msg.Content, &msg.SentAt)
		h.Hub.Broadcast(roomID, services.ChatEvent{Type: "message", Message: &msg})
	}

	room, err := h.loadRoom(roomID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Xona ma'lumotini yuklashda xato")
		return
	}
	h.Hub.Broadcast(roomID, services.ChatEvent{Type: "recommendation", Room: room})
	writeJSON(w, http.StatusOK, room)
}

// Stream provides a real-time Server-Sent Events stream for a chat room.
func (h *ChatHandler) Stream(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())
	roomID, err := strconv.ParseInt(r.PathValue("roomId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri xona ID")
		return
	}
	if !h.canAccessRoom(roomID, claims) {
		writeError(w, http.StatusForbidden, "Ushbu suhbat oqimiga ruxsat yo'q")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "Streaming qo'llab-quvvatlanmaydi")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	if h.OneShotStream {
		// Under single-process FastCGI, return promptly so SSE does not block other API requests.
		_, _ = fmt.Fprintf(w, "retry: 3500\nevent: connected\ndata: {\"room_id\":%d}\n\n", roomID)
		flusher.Flush()
		return
	}
	w.Header().Set("Connection", "keep-alive")

	ch := h.Hub.Subscribe(roomID)
	defer h.Hub.Unsubscribe(roomID, ch)

	_, _ = fmt.Fprintf(w, "event: connected\ndata: {\"room_id\":%d}\n\n", roomID)
	flusher.Flush()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case payload := <-ch:
			_, _ = fmt.Fprintf(w, "data: %s\n\n", payload)
			flusher.Flush()
		}
	}
}

func (h *ChatHandler) canAccessRoom(roomID int64, claims middleware.Claims) bool {
	if claims.Role == "admin" {
		return true
	}
	var ownerID int64
	err := h.DB.QueryRow(`SELECT user_id FROM chat_rooms WHERE id = ?`, roomID).Scan(&ownerID)
	return err == nil && ownerID == claims.UserID
}

func (h *ChatHandler) loadRoom(roomID int64) (*models.ChatRoom, error) {
	var rm models.ChatRoom
	err := h.DB.QueryRow(
		`SELECT cr.id, cr.user_id, u.full_name, u.contact, cr.admin_id, COALESCE(a.full_name, ''),
		        cr.user_needs_summary, cr.recommended_place_id, cr.created_at
		 FROM chat_rooms cr
		 JOIN users u ON u.id = cr.user_id
		 LEFT JOIN users a ON a.id = cr.admin_id
		 WHERE cr.id = ?`,
		roomID,
	).Scan(
		&rm.ID, &rm.UserID, &rm.UserName, &rm.UserContact,
		&rm.AdminID, &rm.AdminName, &rm.UserNeedsSummary, &rm.RecommendedPlaceID, &rm.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if rm.RecommendedPlaceID != nil {
		rm.RecommendedPlace = h.loadRecommendedPlace(*rm.RecommendedPlaceID)
	}
	return &rm, nil
}

func (h *ChatHandler) loadRecommendedPlace(placeID int64) *models.Place {
	var p models.Place
	err := h.DB.QueryRow(
		`SELECT id, name, description, price, address, latitude, longitude, is_central, booking_enabled, status, amenities, capacity, created_at
		 FROM places WHERE id = ?`,
		placeID,
	).Scan(
		&p.ID, &p.Name, &p.Description, &p.Price, &p.Address,
		&p.Latitude, &p.Longitude, &p.IsCentral, &p.BookingEnabled,
		&p.Status, &p.Amenities, &p.Capacity, &p.CreatedAt,
	)
	if err != nil {
		return nil
	}
	return &p
}
