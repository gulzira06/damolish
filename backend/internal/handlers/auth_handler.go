package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"damolish/internal/middleware"
	"damolish/internal/models"
)

type AuthHandler struct {
	DB        *sql.DB
	JWTSecret string
}

func NewAuthHandler(db *sql.DB, secret string) *AuthHandler {
	return &AuthHandler{DB: db, JWTSecret: secret}
}

type loginRequest struct {
	Contact  string `json:"contact"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri JSON formati")
		return
	}
	req.Contact = strings.TrimSpace(req.Contact)
	if req.Contact == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "Telefon/email va parol kiritilishi shart")
		return
	}

	var u models.User
	err := h.DB.QueryRow(
		`SELECT id, full_name, contact, password_hash, role, registered_by_admin_id, created_at
		 FROM users WHERE contact = ?`,
		req.Contact,
	).Scan(&u.ID, &u.FullName, &u.Contact, &u.PasswordHash, &u.Role, &u.RegisteredByAdminID, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) || !middleware.VerifyPassword(req.Password, u.PasswordHash) {
		writeError(w, http.StatusUnauthorized, "Kontakt yoki parol noto'g'ri")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Server xatosi")
		return
	}

	token, err := middleware.SignToken(middleware.Claims{
		UserID:   u.ID,
		Role:     u.Role,
		FullName: u.FullName,
	}, h.JWTSecret)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Token yaratishda xato")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  u,
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "Autentifikatsiya talab qilinadi")
		return
	}
	var u models.User
	err := h.DB.QueryRow(
		`SELECT id, full_name, contact, role, registered_by_admin_id, created_at FROM users WHERE id = ?`,
		claims.UserID,
	).Scan(&u.ID, &u.FullName, &u.Contact, &u.Role, &u.RegisteredByAdminID, &u.CreatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "Foydalanuvchi topilmadi")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

type registerUserRequest struct {
	FullName string `json:"full_name"`
	Contact  string `json:"contact"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// AdminRegisterUser allows the admin to register new users into the system.
func (h *AuthHandler) AdminRegisterUser(w http.ResponseWriter, r *http.Request) {
	claims, _ := middleware.ClaimsFromContext(r.Context())

	var req registerUserRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Noto'g'ri JSON formati")
		return
	}
	req.FullName = strings.TrimSpace(req.FullName)
	req.Contact = strings.TrimSpace(req.Contact)
	if req.Role == "" {
		req.Role = "user"
	}
	if req.Password == "" {
		req.Password = "user123"
	}
	if req.FullName == "" || req.Contact == "" {
		writeError(w, http.StatusBadRequest, "Ism-familiya va kontakt majburiy")
		return
	}
	if req.Role != "user" && req.Role != "admin" {
		writeError(w, http.StatusBadRequest, "Rol 'user' yoki 'admin' bo'lishi kerak")
		return
	}

	hash, err := middleware.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Parolni shifrlashda xato")
		return
	}

	res, err := h.DB.Exec(
		`INSERT INTO users (full_name, contact, password_hash, role, registered_by_admin_id) VALUES (?, ?, ?, ?, ?)`,
		req.FullName, req.Contact, hash, req.Role, claims.UserID,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			writeError(w, http.StatusConflict, "Bu kontakt allaqachon ro'yxatga olingan")
			return
		}
		writeError(w, http.StatusInternalServerError, "Foydalanuvchini saqlashda xato")
		return
	}
	id, _ := res.LastInsertId()

	var u models.User
	_ = h.DB.QueryRow(
		`SELECT id, full_name, contact, role, registered_by_admin_id, created_at FROM users WHERE id = ?`,
		id,
	).Scan(&u.ID, &u.FullName, &u.Contact, &u.Role, &u.RegisteredByAdminID, &u.CreatedAt)

	writeJSON(w, http.StatusCreated, u)
}

func (h *AuthHandler) AdminListUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(
		`SELECT id, full_name, contact, role, registered_by_admin_id, created_at
		 FROM users ORDER BY created_at DESC, id DESC`,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Foydalanuvchilarni yuklashda xato")
		return
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.FullName, &u.Contact, &u.Role, &u.RegisteredByAdminID, &u.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "Ma'lumotlarni o'qishda xato")
			return
		}
		users = append(users, u)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": users})
}
