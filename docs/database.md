# Ma'lumotlar Bazasi Sxemasi (SQLite)

Ushbu hujjat `spec.md` talablaridan kelib chiqib loyihalashtirilgan **SQLite** ma'lumotlar bazasi tuzilmasini tavsiflaydi.

---

## 1. ER Diagramma

```mermaid
erDiagram
    USERS ||--o{ BOOKINGS : "band qiladi"
    USERS ||--o{ CHAT_ROOMS : "ishtirok etadi"
    PLACES ||--o{ BOOKINGS : "band qilinadi"
    PLACES ||--o{ PLACE_IMAGES : "rasmlarga ega"
    BOOKINGS ||--|| AGREEMENTS : "kelishuvga ega"
    CHAT_ROOMS ||--o{ MESSAGES : "xabarlarni saqlaydi"

    USERS {
        int id PK
        string full_name
        string phone_or_email UK
        string password_hash
        string role "admin | user"
        datetime created_at
    }

    PLACES {
        int id PK
        string name
        string description
        decimal price_per_hour
        string address
        float latitude
        float longitude
        bool is_central
        bool booking_enabled
        string status "available | occupied | maintenance"
    }

    PLACE_IMAGES {
        int id PK
        int place_id FK
        string image_url
        int parallax_depth
        int sort_order
    }

    BOOKINGS {
        int id PK
        int user_id FK
        int place_id FK
        datetime check_in_at
        datetime check_out_at
        string status "pending | confirmed | active | completed | cancelled"
    }

    AGREEMENTS {
        int id PK
        int booking_id FK
        text terms
        bool user_accepted
        datetime accepted_at
        datetime actual_arrival_at
        datetime actual_departure_at
    }

    CHAT_ROOMS {
        int id PK
        int user_id FK
        int admin_id FK
        string user_needs_summary
        int recommended_place_id FK
        datetime created_at
    }

    MESSAGES {
        int id PK
        int room_id FK
        int sender_id FK
        text content
        datetime sent_at
    }
```

---

## 2. Jadvallar tavsifi

| Jadval | Vazifasi |
| :--- | :--- |
| `users` | Admin va foydalanuvchi hisoblarini saqlaydi. Admin tomonidan ro'yxatga olingan foydalanuvchilarni ajratadi. |
| `places` | Dam olish joylari: nomi, hamyonbop narxi, aniq manzili (`address`, `latitude`, `longitude`), markaziy joylashuvi (`is_central`) va band qilish xizmati yoqilganligi (`booking_enabled`). |
| `place_images` | Joy rasmlari va parallax effekti uchun qatlam chuqurligi sozlamalari. |
| `bookings` | Oldindan band qilish yozuvlari (`check_in_at`, `check_out_at` va holat). |
| `agreements` | Foydalanuvchi va tizim/admin o'rtasidagi kelishuv shartlari hamda haqiqiy kelish/ketish vaqtlarini qayd etish. |
| `chat_rooms` | Foydalanuvchi va admin o'rtasidagi alohida suhbat xonasi, foydalanuvchi ehtiyoji qaydnomasi va tavsiya qilingan joy. |
| `messages` | Alohida suhbatdagi xabarlar tarixi. |

---

## 3. SQLite DDL Namunasi

```sql
PRAGMA foreign_keys = ON;

CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    full_name TEXT NOT NULL,
    contact TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin', 'user')),
    registered_by_admin_id INTEGER REFERENCES users(id),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE places (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT NOT NULL,
    price REAL NOT NULL,
    address TEXT NOT NULL,
    latitude REAL NOT NULL,
    longitude REAL NOT NULL,
    is_central BOOLEAN NOT NULL DEFAULT 1,
    booking_enabled BOOLEAN NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'available' CHECK (status IN ('available', 'occupied', 'maintenance')),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE place_images (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    place_id INTEGER NOT NULL REFERENCES places(id) ON DELETE CASCADE,
    image_url TEXT NOT NULL,
    parallax_speed REAL NOT NULL DEFAULT 0.4,
    sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE bookings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id),
    place_id INTEGER NOT NULL REFERENCES places(id),
    check_in_at DATETIME NOT NULL,
    check_out_at DATETIME NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'active', 'completed', 'cancelled')),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    CHECK (check_out_at > check_in_at)
);

CREATE TABLE agreements (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    booking_id INTEGER NOT NULL UNIQUE REFERENCES bookings(id) ON DELETE CASCADE,
    terms TEXT NOT NULL,
    user_accepted BOOLEAN NOT NULL DEFAULT 0,
    accepted_at DATETIME,
    actual_arrival_at DATETIME,
    actual_departure_at DATETIME
);

CREATE TABLE chat_rooms (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id),
    admin_id INTEGER REFERENCES users(id),
    user_needs_summary TEXT,
    recommended_place_id INTEGER REFERENCES places(id),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    room_id INTEGER NOT NULL REFERENCES chat_rooms(id) ON DELETE CASCADE,
    sender_id INTEGER NOT NULL REFERENCES users(id),
    content TEXT NOT NULL,
    sent_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```
