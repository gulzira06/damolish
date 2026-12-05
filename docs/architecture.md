# Tizim Arxitekturasi

Loyiha uchta asosiy texnologik qatlamga asoslanadi: **Svelte** (Frontend), **Go** (Backend) va **SQLite** (Ma'lumotlar bazasi). Ushbu yondashuv yengil, tezkor va kam resurs talab qiluvchi yagona tizim qurish imkonini beradi.

---

## 1. Umumiy arxitektura diagrammasi

```mermaid
flowchart LR
    User["Foydalanuvchi / Admin Brauzeri"] -->|HTTP / JSON & WebSocket| Svelte["Svelte Frontend SPA"]
    Svelte -->|REST API / WS| Go["Go Backend Server"]
    Go -->|SQL so'rovlar| SQLite[("SQLite Database")]
    Go -->|Statik fayllar / Rasmlar| Media["Mahalliy Media Saqlash (Rasmlar)"]
```

---

## 2. Qatlamlar vazifasi

### 2.1. Frontend (Svelte)
- **Komponentga asoslangan UI:** Dam olish joylari kartochkalari, qidiruv filtrlari, band qilish formasi, admin paneli va shaxsiy chat oynasi.
- **4 fasl mavzusi (Theme Engine):** Joriy faslga qarab yoki foydalanuvchi tanlovi bilan CSS custom properties (rang tokenlari) ni dinamik almashtirish.
- **Parallax effekti:** Sahifani aylantirishda (scroll) joy rasmlariga chuqurlik beruvchi yengil Svelte harakatlari / CSS transformatsiyalar.
- **Lokatsiya integratsiyasi:** Brauzer Geolocation API va xarita vidjeti orqali markaziy hududdagi aniq manzilni ko'rsatish.

### 2.2. Backend (Go)
- **HTTP/REST API:** Foydalanuvchilar, dam olish joylari, band qilish va kelishuvlarni boshqarish.
- **Real-vaqt suhbat (WebSocket / SSE):** Admin va foydalanuvchi o'rtasidagi alohida chat xabarlarini kechikishsiz yetkazish.
- **Autentifikatsiya va Avtorizatsiya:** Rolga asoslangan kirish nazorati (`admin` va `foydalanuvchi` rollarini ajratish).
- **Band qilish va vaqt tekshiruvi:** Tanlangan sana/vaqt oralig'ida joyning bo'sh ekanligini tekshirish va to'qnashuvlarni (double-booking) oldini olish.

### 2.3. Ma'lumotlar bazasi (SQLite)
- Bitta fayl ko'rinishida saqlanadigan relyatsion baza (masalan, `data/app.db`).
- WAL (Write-Ahead Logging) rejimini yoqish orqali Go serveridan bir vaqtning o'zida ko'plab o'qish so'rovlarini tez bajarish.

---

## 3. Tavsiya etiladigan loyiha papka tuzilmasi

> [!NOTE]
> Quyidagi papka tuzilmasi `spec.md` da ko'rsatilgan texnologiyalar (Go, Svelte, SQLite) asosida tavsiya etiladigan boshlang'ich loyiha strukturasi hisoblanadi.

```text
project-root/
├── spec.md
├── docs/                        # Loyiha hujjatlari
├── backend/                     # Go backend
│   ├── cmd/server/main.go       # Kirish nuqtasi
│   ├── internal/
│   │   ├── config/              # Konfiguratsiya
│   │   ├── db/                  # SQLite ulanish va migratsiyalar
│   │   ├── models/              # Ma'lumot modellari
│   │   ├── handlers/            # HTTP va WebSocket handlerlar
│   │   ├── services/            # Biznes mantiq (band qilish, tavsiya)
│   │   └── middleware/          # Auth va rol tekshiruvlari
│   ├── migrations/              # SQL migratsiya fayllari
│   └── go.mod
└── frontend/                    # Svelte frontend
    ├── src/
    │   ├── lib/
    │   │   ├── api/             # Backend bilan ishlash mijozlari
    │   │   ├── components/      # UI komponentlar (Chat, Map, ParallaxImage)
    │   │   └── themes/          # 4 fasl rang palitralari
    │   ├── routes/              # Sahifalar (Bosh sahifa, Joylar, Admin, Chat)
    │   └── app.css              # Global stillar va CSS tokenlar
    └── package.json
```
