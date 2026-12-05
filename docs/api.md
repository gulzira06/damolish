# API Spetsifikatsiyasi (Go Backend)

Ushbu hujjat Svelte frontend va Go backend o'rtasidagi asosiy REST API hamda WebSocket nuqtalarini belgilaydi. Barcha JSON javoblar UTF-8 formatida qaytariladi.

---

## 1. Autentifikatsiya va Foydalanuvchilar

| Metod | Endpoint | Rol | Vazifasi |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/auth/login` | Hammasi | Tizimga kirish va imzolangan token olish |
| `GET` | `/api/auth/me` | Hammasi | Joriy foydalanuvchi profilini olish |
| `POST` | `/api/admin/users` | Admin | Yangi foydalanuvchini ro'yxatga olish |
| `GET` | `/api/admin/users` | Admin | Ro'yxatga olingan foydalanuvchilar ro'yxatini olish |

### Misol: Foydalanuvchini ro'yxatga olish (`POST /api/admin/users`)
```json
{
  "full_name": "Ali Valiyev",
  "contact": "+998901234567",
  "role": "user"
}
```

---

## 2. Dam olish joylari va Lokatsiya

| Metod | Endpoint | Rol | Vazifasi |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/places` | Hammasi | Joylar ro'yxati (`lat`, `lng`, `radius`, `central`, `available`, `max_price` filtrlari bilan) |
| `GET` | `/api/places/{id}` | Hammasi | Joy haqida batafsil ma'lumot, aniq manzil va parallax rasmlar |
| `GET` | `/api/admin/places/available` | Admin | Bo'sh dam olish joylarini aniqlash va holatini ko'rish |
| `PATCH` | `/api/admin/places/{id}/booking-service` | Admin | Joy band qilish xizmatini ishga tushirish / to'xtatish |

### Misol: Lokatsiya bo'yicha qidirish (`GET /api/places?lat=41.3111&lng=69.2797&central=true`)
```json
{
  "items": [
    {
      "id": 1,
      "name": "Markaziy Bog' Dam Olish Maskani",
      "price": 80000,
      "address": "Amir Temur ko'chasi, 15-uy",
      "latitude": 41.3115,
      "longitude": 69.2799,
      "is_central": true,
      "booking_enabled": true,
      "status": "available"
    }
  ]
}
```

---

## 3. Suhbat va Ehtiyoj asosida tavsiya qilish

| Metod | Endpoint | Rol | Vazifasi |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/chats` | Foydalanuvchi | Admin bilan alohida suhbat xonasi ochish |
| `GET` | `/api/chats` | Admin / Foydalanuvchi | Mavjud suhbatlar ro'yxatini ko'rish |
| `GET` | `/api/chats/{roomId}/messages` | Admin / Foydalanuvchi | Suhbat xabarlari tarixini olish |
| `POST` | `/api/chats/{roomId}/messages` | Admin / Foydalanuvchi | Suhbatga yangi xabar yuborish |
| `GET` | `/api/chats/{roomId}/stream` | Admin / Foydalanuvchi | Real-vaqtda SSE orqali xabarlar oqimini olish |
| `POST` | `/api/admin/chats/{roomId}/recommend` | Admin | Foydalanuvchi ehtiyojini qayd etish va mos joyni tavsiya qilish |

### Misol: Ehtiyojni qayd etish va tavsiya (`POST /api/admin/chats/{roomId}/recommend`)
```json
{
  "user_needs_summary": "4 kishilik oilaviy dam olish, markazga yaqin, hamyonbop narxda",
  "recommended_place_id": 1
}
```

---

## 4. Oldindan band qilish va Kelishuv

| Metod | Endpoint | Rol | Vazifasi |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/bookings` | Foydalanuvchi | Kelishuv shartlarini tasdiqlagan holda oldindan band qilish |
| `GET` | `/api/bookings/my` | Foydalanuvchi | Shaxsiy band qilishlar va kelishuv vaqtlarini ko'rish |
| `PATCH` | `/api/bookings/{id}/check-in` | Admin / Foydalanuvchi | Kelishuvda belgilangan vaqtda kelishni qayd etish |
| `PATCH` | `/api/bookings/{id}/check-out` | Admin / Foydalanuvchi | Belgilangan vaqtda joyni tark etishni qayd etish |

### Misol: Band qilish so'rovi (`POST /api/bookings`)
```json
{
  "place_id": 1,
  "check_in_at": "2026-12-05T14:00:00+05:00",
  "check_out_at": "2026-12-05T18:00:00+05:00",
  "agreement_accepted": true
}
```
