# Rollar va Biznes Jarayonlari

Ushbu hujjat tizimdagi ikki asosiy rol — **Admin** va **Foydalanuvchi** ning vazifalari, huquqlari hamda ular o'rtasidagi o'zaro hamkorlik jarayonlarini tavsiflaydi.

---

## 1. Rollar tavsifi

### 1.1. Admin
Admin tizim boshqaruvchisi va maslahatchisi sifatida quyidagi vazifalarni bajaradi:

1. **Bo'sh dam olish joylarini aniqlash:** Tizimdagi mavjud va bo'sh joylar holatini nazorat qilish, bandlik taqvimini yuritish.
2. **Foydalanuvchilarni ro'yxatga olish:** Yangi foydalanuvchilarni tizimga kiritish va ularning hisoblarini tasdiqlash/boshqarish.
3. **Foydalanuvchilar bilan alohida suhbat qilish:** Har bir mijoz bilan yakkama-yakka chat orqali bog'lanish.
4. **Dam olish joylari haqida ma'lumot berish:** Narx, markaziy joylashuv, sharoitlar va aniq lokatsiya haqida batafsil ma'lumot taqdim etish.
5. **Foydalanuvchi ehtiyojini aniqlash va tavsiya qilish:** Suhbat davomida foydalanuvchining byudjeti va istaklarini o'rganib, eng mos hamyonbop joyni tavsiya qilish.
6. **Joy band qilish xizmatini ishga tushirish:** Foydalanuvchi uchun tanlangan joyni band qilish jarayonini faollashtirish va tasdiqlash.

### 1.2. Foydalanuvchi
Foydalanuvchi dam olish maskanini izlayotgan va band qiluvchi mijoz bo'lib, quyidagi imkoniyatlarga ega:

1. **Admin bilan bog'lanish:** Savollar berish va maslahat olish uchun admin bilan shaxsiy suhbat boshlash.
2. **Dam olish joyi haqida ma'lumot olish:** Joylarning rasmlari, narxlari, markaziy hududdagi aniq manzili va sharoitlarini ko'rish.
3. **Oldindan joy band qilish:** O'ziga ma'qul bo'lgan vaqt va maskanni oldindan bron qilish.
4. **Kelishuv asosida ish yuritish:** Band qilish shartlari, narx va foydalanish tartibi bo'yicha rasmiy/raqamli kelishuvni qabul qilish.
5. **Vaqt intizomiga rioya qilish:** Kelishuvda belgilangan vaqtda yetib kelish va kelishuv muddati tugashi bilan joyni o'z vaqtida tark etish.

---

## 2. Asosiy foydalanuvchi oqimlari

### 2.1. Ro'yxatga olish, suhbat va joy band qilish jarayoni

```mermaid
sequenceDiagram
    autonumber
    actor F as Foydalanuvchi
    participant S as Veb-sayt (Svelte + Go)
    actor A as Admin

    F->>S: Saytga kiradi va joylarni ko'radi (lokatsiya bo'yicha qidiruv)
    F->>A: Admin bilan bog'lanish so'rovini yuboradi
    A->>S: Foydalanuvchini ro'yxatga oladi
    A->>F: Alohida suhbatda ehtiyojini aniqlaydi
    A->>F: Markaziy va hamyonbop bo'sh joyni tavsiya qiladi
    F->>S: Tavsiya etilgan joy ma'lumotlari va lokatsiyasini tekshiradi
    A->>S: Joy band qilish xizmatini ishga tushiradi
    F->>S: Kelishuv shartlarini tasdiqlab, joyni oldindan band qiladi
    Note over F,A: Kelishuv kuchga kiradi (kelish va ketish vaqtlari belgilanadi)
```

### 2.2. Kelishuv va vaqt nazorati hayotiy sikli

```mermaid
stateDiagram-v2
    [*] --> Kutilmoqda: Oldindan band qilindi
    Kutilmoqda --> KelishuvTasdiqlangan: Admin va foydalanuvchi kelishuvni tasdiqladi
    KelishuvTasdiqlangan --> Faol: Foydalanuvchi belgilangan vaqtda keldi
    Faol --> Yakunlangan: Foydalanuvchi kelishilgan vaqtda joyni tark etdi
    KelishuvTasdiqlangan --> BekorQilingan: Muddatdan oldin bekor qilindi
    Yakunlangan --> [*]
    BekorQilingan --> [*]
```

---

## 3. Kelishuv qoidalari

`spec.md` talablariga muvofiq har bir band qilish **kelishuv asosida** amalga oshiriladi:

- **Aniq vaqt oralig'i:** Kelishuvda `kelish_vaqti` (check-in) va `ketish_vaqti` (check-out) aniq ko'rsatilishi shart.
- **Intizom majburiyati:** Foydalanuvchi kelishuvda ko'rsatilgan vaqtda kelishi va vaqt tugaganda joyni o'z vaqtida bo'shatishi lozim.
- **Bo'sh joylarni yangilash:** Joy kelishuv muddati tugab bo'shatilgandan so'ng, admin yoki tizim uni keyingi foydalanuvchilar uchun "bo'sh" holatga qaytaradi.
