package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"net/http/cgi"
	"net/http/fcgi"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"damolish/internal/config"
	"damolish/internal/db"
	"damolish/internal/handlers"
	"damolish/internal/middleware"
	"damolish/internal/services"
	"damolish/migrations"
)

func main() {
	cgiMode := strings.HasPrefix(os.Getenv("GATEWAY_INTERFACE"), "CGI/")
	fcgiMode := !cgiMode && isFastCGI()
	gatewayMode := fcgiMode || cgiMode
	if gatewayMode {
		// Use DELETE journal mode by default under CGI/FastCGI (often NFS-backed) and keep DB outside web root.
		if os.Getenv("DB_JOURNAL_MODE") == "" {
			_ = os.Setenv("DB_JOURNAL_MODE", "DELETE")
		}
		if os.Getenv("DB_PATH") == "" {
			_ = os.Setenv("DB_PATH", "../data/app.db")
		}
	}

	cfg := config.Load()
	if gatewayMode && os.Getenv("APP_SECRET") == "" {
		cfg.JWTSecret = loadOrCreateSecret(filepath.Join(filepath.Dir(cfg.DBPath), ".jwt_secret"), cfg.JWTSecret)
	}

	conn, err := db.Open(cfg.DBPath, migrations.InitSQL)
	if err != nil {
		log.Fatalf("ma'lumotlar bazasini ochishda xato: %v", err)
	}
	defer conn.Close()

	chatHub := services.NewChatHub()
	bookingSvc := services.NewBookingService(conn)

	authH := handlers.NewAuthHandler(conn, cfg.JWTSecret)
	placeH := handlers.NewPlaceHandler(conn)
	chatH := handlers.NewChatHandler(conn, chatHub)
	chatH.OneShotStream = gatewayMode
	bookingH := handlers.NewBookingHandler(conn, bookingSvc)

	mux := http.NewServeMux()

	// Healthcheck
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// Auth & Admin User Registration
	mux.HandleFunc("POST /api/auth/login", authH.Login)
	mux.HandleFunc("GET /api/auth/me", middleware.RequireAuth(cfg.JWTSecret, authH.Me))
	mux.HandleFunc("POST /api/admin/users", middleware.RequireRole(cfg.JWTSecret, "admin", authH.AdminRegisterUser))
	mux.HandleFunc("GET /api/admin/users", middleware.RequireRole(cfg.JWTSecret, "admin", authH.AdminListUsers))

	// Places & Location search
	mux.HandleFunc("GET /api/places", placeH.List)
	mux.HandleFunc("GET /api/places/{id}", placeH.GetByID)
	mux.HandleFunc("GET /api/admin/places/available", middleware.RequireRole(cfg.JWTSecret, "admin", placeH.AdminAvailable))
	mux.HandleFunc("PATCH /api/admin/places/{id}/booking-service", middleware.RequireRole(cfg.JWTSecret, "admin", placeH.AdminUpdateBookingService))

	// Private Chat & Recommendations
	mux.HandleFunc("POST /api/chats", middleware.RequireAuth(cfg.JWTSecret, chatH.OpenOrGetRoom))
	mux.HandleFunc("GET /api/chats", middleware.RequireAuth(cfg.JWTSecret, chatH.ListRooms))
	mux.HandleFunc("GET /api/chats/{roomId}/messages", middleware.RequireAuth(cfg.JWTSecret, chatH.ListMessages))
	mux.HandleFunc("POST /api/chats/{roomId}/messages", middleware.RequireAuth(cfg.JWTSecret, chatH.SendMessage))
	mux.HandleFunc("GET /api/chats/{roomId}/stream", middleware.RequireAuth(cfg.JWTSecret, chatH.Stream))
	mux.HandleFunc("POST /api/admin/chats/{roomId}/recommend", middleware.RequireRole(cfg.JWTSecret, "admin", chatH.AdminRecommend))

	// Bookings & Agreements
	mux.HandleFunc("POST /api/bookings", middleware.RequireAuth(cfg.JWTSecret, bookingH.Create))
	mux.HandleFunc("GET /api/bookings/my", middleware.RequireAuth(cfg.JWTSecret, bookingH.ListMy))
	mux.HandleFunc("GET /api/admin/bookings", middleware.RequireRole(cfg.JWTSecret, "admin", bookingH.AdminListAll))
	mux.HandleFunc("PATCH /api/bookings/{id}/check-in", middleware.RequireAuth(cfg.JWTSecret, bookingH.CheckIn))
	mux.HandleFunc("PATCH /api/bookings/{id}/check-out", middleware.RequireAuth(cfg.JWTSecret, bookingH.CheckOut))

	// Serve compiled Svelte SPA when available (unless Apache handles static files in CGI/FastCGI mode)
	if !gatewayMode {
		if info, err := os.Stat(cfg.FrontendDist); err == nil && info.IsDir() {
			mux.Handle("/", spaFileServer(cfg.FrontendDist))
		}
	}

	handler := middleware.CORS(mux)
	if cgiMode {
		if err := cgi.Serve(handler); err != nil {
			log.Fatalf("cgi xatosi: %v", err)
		}
		return
	}
	if fcgiMode {
		if err := fcgi.Serve(nil, handler); err != nil {
			log.Fatalf("fcgi xatosi: %v", err)
		}
		return
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("Server http://localhost:%s manzilida ishga tushdi", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server xatosi: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func spaFileServer(distDir string) http.Handler {
	fs := http.FileServer(http.Dir(distDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		target := filepath.Join(distDir, filepath.Clean(r.URL.Path))
		if info, err := os.Stat(target); err == nil && !info.IsDir() {
			fs.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(distDir, "index.html"))
	})
}

func isFastCGI() bool {
	if os.Getenv("FCGI_MODE") == "1" {
		return true
	}
	fi, err := os.Stdin.Stat()
	return err == nil && (fi.Mode()&os.ModeSocket) != 0
}

func loadOrCreateSecret(path, fallback string) string {
	if raw, err := os.ReadFile(path); err == nil {
		if s := strings.TrimSpace(string(raw)); len(s) >= 32 {
			return s
		}
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return fallback
	}
	secret := hex.EncodeToString(buf)
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	_ = os.WriteFile(path, []byte(secret+"\n"), 0o600)
	return secret
}
