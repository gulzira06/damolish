# TabiatMaskan — Hamyonbop va Maroqli Dam Olish Joylari

[`spec.md`](./spec.md) va [`docs/`](./docs/README.md) hujjatlari asosida yaratilgan to'liq veb-ilova (**Go + SQLite + Svelte**).

## Ishga tushirish

### 1. Backend (Go + SQLite)
> Go 1.22+ talab qilinadi. SQLite uchun pure-Go `modernc.org/sqlite` drayveri ishlatilgan (CGO/GCC shart emas).

```bash
cd backend
go mod tidy
go test ./...
go run ./cmd/server
```
Server `http://localhost:8080` da ishga tushadi va SQLite bazasini (`data/app.db`) hamda boshlang'ich ma'lumotlarni avtomatik yaratadi.

### 2. Frontend (Svelte + Vite)

```bash
cd frontend
npm install
npm run dev
```
Yoki ishlab chiqarish uchun yig'ish (`frontend/dist` tayyor bo'lganda Go serveri uni avtomatik taqdim etadi):
```bash
cd frontend
npm run build
```

## Demo hisoblar
- **Admin:** `+998901000001` / `admin123`
- **Foydalanuvchi:** `+998902000002` / `user123`
