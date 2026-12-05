# Loyiha Hujjatlari (Documentation)

Ushbu hujjatlar to'plami [`spec.md`](../spec.md) texnik topshirig'i asosida ishlab chiqilgan bo'lib, **hamyonbop va maroqli dam olish joylarini topish hamda oldindan band qilish** veb-saytining arxitekturasi, rollari, ma'lumotlar bazasi, API tuzilmasi va dizayn tizimini belgilaydi.

---

## 1. Loyiha maqsadi

Insonlarga **maroqli dam olish** va **hamyonbop narxlardagi** dam olish maskanlarini topish, tanlash hamda oldindan band qilish imkoniyatini beruvchi zamonaviy veb-sayt yaratish.

## 2. Asosiy imkoniyatlar

- **Lokatsiya bo'yicha aniq manzil topish:** Foydalanuvchilar o'z joylashuvi yoki tanlangan manzil bo'yicha dam olish maskanlarining aniq manzilini topa oladi.
- **Markaziy hudud ustuvorligi:** Taklif etiladigan dam olish hududlari qulay va markaziy joylashuvga ega bo'ladi.
- **Oldindan joy band qilish:** Foydalanuvchilar dam olish joylarini kelishuv asosida oldindan bron qilishlari mumkin.
- **Admin bilan shaxsiy muloqot:** Har bir foydalanuvchi ehtiyojini aniqlash va mos joyni tavsiya qilish uchun admin bilan alohida suhbat olib borish imkoniyati.

## 3. Texnologik stek

| Qatlam | Texnologiya | Izoh |
| :--- | :--- | :--- |
| **Backend** | **Go (Golang)** | Yuqori unumdorlikka ega REST API va real-vaqt suhbat (WebSocket/SSE) serveri |
| **Frontend** | **Svelte** | Tezkor, reaktiv foydalanuvchi interfeysi, 4 fasl mavzusi va parallax effektlar |
| **Ma'lumotlar bazasi** | **SQLite** | Yengil, faylga asoslangan va tezkor relyatsion ma'lumotlar bazasi |

## 4. Dizayn tamoyillari

- **Yorqin tabiat ranglari:** Tabiiy, ko'zga yoqimli va jonli rang palitrasi.
- **4 faslga mos rang tizimi:** Bahor, Yoz, Kuz va Qish fasllarining har biri uchun o'ziga xos rang mavzusi.
- **Parallax effekti:** Dam olish maskanlari rasmlari uchun chuqurlik va dinamika beruvchi parallax aylantirish effekti.

---

## 5. Hujjatlar mundarijasi

| Hujjat | Tavsif |
| :--- | :--- |
| [Rollar va Jarayonlar](./roles-and-flows.md) | Admin va foydalanuvchi vakolatlari, kelishuv qoidalari va asosiy biznes oqimlari |
| [Tizim Arxitekturasi](./architecture.md) | Go, Svelte va SQLite o'rtasidagi bog'lanish va tavsiya etiladigan loyiha tuzilmasi |
| [Ma'lumotlar Bazasi](./database.md) | SQLite jadvallari, ER-diagramma va SQL sxema loyihasi |
| [API Spetsifikatsiyasi](./api.md) | Frontend va Backend o'rtasidagi endpointlar, so'rov va javob formatlari |
| [Dizayn Tizimi](./design-system.md) | Yorqin tabiat ranglari, 4 fasl palitrasi va parallax effektini qo'llash qoidalari |
