package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"damolish/internal/middleware"
	_ "modernc.org/sqlite"
)

// Open initializes the SQLite connection, ensures the directory exists, applies migrations, and seeds demo data.
func Open(dbPath, migrationSQL string) (*sql.DB, error) {
	if dbPath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}

	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	conn.SetMaxOpenConns(1)

	journalMode := strings.ToUpper(strings.TrimSpace(os.Getenv("DB_JOURNAL_MODE")))
	if journalMode == "" {
		journalMode = "WAL"
	}

	if _, err := conn.Exec(`PRAGMA busy_timeout = 5000; PRAGMA foreign_keys = ON;`); err != nil {
		conn.Close()
		return nil, fmt.Errorf("configure pragmas: %w", err)
	}
	if _, err := conn.Exec("PRAGMA journal_mode = " + journalMode + ";"); err != nil {
		// Fall back to DELETE mode when WAL is unsupported (e.g., NFS filesystems).
		if _, err2 := conn.Exec(`PRAGMA journal_mode = DELETE;`); err2 != nil {
			conn.Close()
			return nil, fmt.Errorf("configure journal_mode: %w", err2)
		}
	}

	if _, err := conn.Exec(migrationSQL); err != nil {
		conn.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}

	if err := seedIfEmpty(conn); err != nil {
		conn.Close()
		return nil, fmt.Errorf("seed data: %w", err)
	}

	return conn, nil
}

func seedIfEmpty(conn *sql.DB) error {
	var userCount int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&userCount); err != nil {
		return err
	}
	if userCount > 0 {
		return nil
	}

	adminHash, err := middleware.HashPassword("admin123")
	if err != nil {
		return err
	}
	userHash, err := middleware.HashPassword("user123")
	if err != nil {
		return err
	}

	res, err := conn.Exec(
		`INSERT INTO users (full_name, contact, password_hash, role) VALUES (?, ?, ?, 'admin')`,
		"Sardorbek (Admin)", "+998901000001", adminHash,
	)
	if err != nil {
		return err
	}
	adminID, _ := res.LastInsertId()

	res, err = conn.Exec(
		`INSERT INTO users (full_name, contact, password_hash, role, registered_by_admin_id) VALUES (?, ?, ?, 'user', ?)`,
		"Dilnoza Karimova", "+998902000002", userHash, adminID,
	)
	if err != nil {
		return err
	}
	userID, _ := res.LastInsertId()

	places := []struct {
		name, desc, addr, amenities, status string
		price, lat, lng                     float64
		central, booking                    bool
		capacity                            int
		images                              []struct {
			url   string
			speed float64
		}
	}{
		{
			name:      "Markaziy Eko-Bog' Soyaboni",
			desc:      "Shahar markazidagi salqin daraxtzor va favvora yonida oilaviy dam olish uchun hamyonbop yog'och ayvon.",
			addr:      "Amir Temur shoh ko'chasi, 18-uy, Toshkent markazi",
			amenities: "Wi-Fi, Choyxona stoli, Bolalar maydonchasi, Salqin soyabon",
			status:    "available",
			price:     45000,
			lat:       41.3111,
			lng:       69.2797,
			central:   true,
			booking:   true,
			capacity:  6,
			images: []struct {
				url   string
				speed float64
			}{
				{"/images/place-park.svg", 0.35},
				{"/images/season-spring.svg", 0.25},
			},
		},
		{
			name:      "Anhor Bo'yi Terassasi",
			desc:      "Anhor kanali bo'yida joylashgan, markazga piyoda 5 daqiqalik masofadagi ochiq havo terassasi.",
			addr:      "Navoiy ko'chasi, 24-A, Markaziy hudud",
			amenities: "Suv bo'yi manzarasi, Samovar, Wi-Fi, Qulay o'rindiqlar",
			status:    "available",
			price:     60000,
			lat:       41.3168,
			lng:       69.2665,
			central:   true,
			booking:   true,
			capacity:  8,
			images: []struct {
				url   string
				speed float64
			}{
				{"/images/place-lake.svg", 0.4},
				{"/images/season-summer.svg", 0.3},
			},
		},
		{
			name:      "Yashil Bog' Kotteji",
			desc:      "Hamyonbop narxda shinam tabiat qo'ynidagi dam olish maskani. Kichik jamoa va oilalar uchun ideal.",
			addr:      "Mustaqillik maydoni yonida, 7-uy",
			amenities: "Isitish/Konditsioner, Oshxona burchagi, Yopiq ayvon, Avtoturargoh",
			status:    "available",
			price:     75000,
			lat:       41.3145,
			lng:       69.2712,
			central:   true,
			booking:   true,
			capacity:  10,
			images: []struct {
				url   string
				speed float64
			}{
				{"/images/place-garden.svg", 0.38},
				{"/images/season-autumn.svg", 0.28},
			},
		},
		{
			name:      "Alpomish Xiyoboni O'tovlari",
			desc:      "Milliy uslubdagi qulay dam olish o'tovlari. Markaziy transport bekatlariga juda yaqin.",
			addr:      "Bobur ko'chasi, 31-uy, Markaziy bog'",
			amenities: "Milliy gilamlar, Choy xizmati, Stol o'yinlari, Soyabon",
			status:    "available",
			price:     40000,
			lat:       41.2995,
			lng:       69.2682,
			central:   true,
			booking:   false,
			capacity:  6,
			images: []struct {
				url   string
				speed float64
			}{
				{"/images/place-pavilion.svg", 0.35},
				{"/images/season-winter.svg", 0.25},
			},
		},
		{
			name:      "Botanika Tabiat Burchagi",
			desc:      "Sokin yashil hudud, qushlar ovozi va musaffo havo bilan to'yingan hamyonbop dam olish zonasi.",
			addr:      "Bog'ishamol ko'chasi, 112-uy",
			amenities: "Yashil bog', Piknik stoli, Ichimlik suvi, Velosiped turargohi",
			status:    "occupied",
			price:     35000,
			lat:       41.3452,
			lng:       69.3105,
			central:   false,
			booking:   true,
			capacity:  4,
			images: []struct {
				url   string
				speed float64
			}{
				{"/images/place-forest.svg", 0.42},
			},
		},
	}

	var firstPlaceID int64
	for i, p := range places {
		res, err := conn.Exec(
			`INSERT INTO places (name, description, price, address, latitude, longitude, is_central, booking_enabled, status, amenities, capacity)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.name, p.desc, p.price, p.addr, p.lat, p.lng, p.central, p.booking, p.status, p.amenities, p.capacity,
		)
		if err != nil {
			return err
		}
		placeID, _ := res.LastInsertId()
		if i == 0 {
			firstPlaceID = placeID
		}
		for idx, img := range p.images {
			if _, err := conn.Exec(
				`INSERT INTO place_images (place_id, image_url, parallax_speed, sort_order) VALUES (?, ?, ?, ?)`,
				placeID, img.url, img.speed, idx,
			); err != nil {
				return err
			}
		}
	}

	roomRes, err := conn.Exec(
		`INSERT INTO chat_rooms (user_id, admin_id, user_needs_summary, recommended_place_id) VALUES (?, ?, ?, ?)`,
		userID, adminID, "Oilaviy dam olish uchun markaziy hududda, hamyonbop narxdagi tinch joy kerak.", firstPlaceID,
	)
	if err != nil {
		return err
	}
	roomID, _ := roomRes.LastInsertId()

	if _, err := conn.Exec(
		`INSERT INTO messages (room_id, sender_id, content) VALUES (?, ?, ?), (?, ?, ?)`,
		roomID, userID, "Assalomu alaykum! Markaziy hududda 6 kishilik hamyonbop dam olish joyi bormi?",
		roomID, adminID, "Vaalaykum assalom! Siz uchun Markaziy Eko-Bog' Soyaboni juda mos keladi. Narxi soatiga 45 000 so'm, band qilish xizmati faol!",
	); err != nil {
		return err
	}

	return nil
}
