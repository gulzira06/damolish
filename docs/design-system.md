# Dizayn Tizimi va Vizual Qoidalar

`spec.md` da belgilangan dizayn talablari asosida veb-saytning vizual tili uchta asosiy ustunga tayanadi:
1. **Yorqin tabiat ranglari**
2. **Har 4 fasl uchun o'ziga xos rang palitrasi**
3. **Rasmlar uchun parallax effekti**

---

## 1. 4 Fasl Rang Palitralari (Yorqin Tabiat Ranglari)

Sayt joriy faslga qarab (yoki foydalanuvchi tanlagan fasl rejimi asosida) CSS custom properties (`data-season="spring | summer | autumn | winter"`) orqali avtomatik rang o'zgarishini qo'llab-quvvatlaydi.

### 1.1. Bahor (`spring`) — Yangi barg va gullar yorqinligi
| Token | Rang kodi | Qo'llanilishi |
| :--- | :--- | :--- |
| `--color-primary` | `#22C55E` | Asosiy tugmalar, band qilish harakatlari (Yorqin yashil) |
| `--color-secondary` | `#F472B6` | Aksentlar, bahor gullari urg'usi (Pushti gul) |
| `--color-bg` | `#F0FDF4` | Asosiy fon (Mayin yashil-oq) |
| `--color-surface` | `#FFFFFF` | Kartochkalar va modal oynalar |
| `--color-text` | `#14532D` | Asosiy matnlar (To'q o'rmon yashili) |

### 1.2. Yoz (`summer`) — Quyosh, osmon va ko'l musaffoligi
| Token | Rang kodi | Qo'llanilishi |
| :--- | :--- | :--- |
| `--color-primary` | `#0EA5E9` | Asosiy tugmalar (Yorqin osmon moviy) |
| `--color-secondary` | `#FACC15` | Quyosh aksentlari va narx yorliqlari (Yorqin sariq) |
| `--color-bg` | `#F0F9FF` | Asosiy fon (Salqin havorang) |
| `--color-surface` | `#FFFFFF` | Kartochkalar |
| `--color-text` | `#0C4A6E` | Asosiy matnlar (To'q dengiz ko'ki) |

### 1.3. Kuz (`autumn`) — Oltin barglar va iliq tabiat
| Token | Rang kodi | Qo'llanilishi |
| :--- | :--- | :--- |
| `--color-primary` | `#EA580C` | Asosiy tugmalar (Yorqin to'q sariq) |
| `--color-secondary` | `#EAB308` | Aksentlar va chegirma/tavsiya belgilari (Oltin sariq) |
| `--color-bg` | `#FFFBEB` | Asosiy fon (Iliq qaymoqrang) |
| `--color-surface` | `#FFFFFF` | Kartochkalar |
| `--color-text` | `#7C2D12` | Asosiy matnlar (To'q kashtan) |

### 1.4. Qish (`winter`) — Qor sofligi va archa yashili
| Token | Rang kodi | Qo'llanilishi |
| :--- | :--- | :--- |
| `--color-primary` | `#0284C7` | Asosiy tugmalar (Muzdek ko'k) |
| `--color-secondary` | `#10B981` | Archa yashili aksentlar |
| `--color-bg` | `#F8FAFC` | Asosiy fon (Qor oqish-havorang) |
| `--color-surface` | `#FFFFFF` | Kartochkalar |
| `--color-text` | `#0F172A` | Asosiy matnlar (To'q tungi ko'k) |

### CSS Tokenlar namunasi (`app.css`)
```css
:root[data-season="spring"] {
  --color-primary: #22C55E;
  --color-secondary: #F472B6;
  --color-bg: #F0FDF4;
  --color-surface: #FFFFFF;
  --color-text: #14532D;
}

:root[data-season="summer"] {
  --color-primary: #0EA5E9;
  --color-secondary: #FACC15;
  --color-bg: #F0F9FF;
  --color-surface: #FFFFFF;
  --color-text: #0C4A6E;
}

:root[data-season="autumn"] {
  --color-primary: #EA580C;
  --color-secondary: #EAB308;
  --color-bg: #FFFBEB;
  --color-surface: #FFFFFF;
  --color-text: #7C2D12;
}

:root[data-season="winter"] {
  --color-primary: #0284C7;
  --color-secondary: #10B981;
  --color-bg: #F8FAFC;
  --color-surface: #FFFFFF;
  --color-text: #0F172A;
}
```

---

## 2. Rasmlar uchun Parallax Effekti

Dam olish maskanlarining tabiat manzaralarini jonli va ta'sirchan ko'rsatish uchun **parallax effekti** qo'llaniladi.

### Qoidalar
- **Qo'llanish joylari:** Bosh sahifa banneri (Hero section), dam olish joyi sahifasidagi katta galereya rasmlari va fasllar bo'limi fonlari.
- **Samaradorlik:** Siljish animatsiyasi faqat GPU da tez ishlaydigan `transform: translate3d(...)` xossasi orqali bajarilishi kerak (`top`/`margin` o'zgartirilmasin).
- **Qulaylik (Accessibility):** Foydalanuvchi qurilmasida `prefers-reduced-motion: reduce` yoqilgan bo'lsa, parallax harakati avtomatik o'chiriladi.

### Svelte komponent namunasi (`ParallaxImage.svelte`)
```svelte
<script>
  export let src;
  export let alt = "";
  export let speed = 0.35;

  let scrollY = 0;
</script>

<svelte:window bind:scrollY />

<div class="parallax-container">
  <img
    {src}
    {alt}
    class="parallax-img"
    style="transform: translate3d(0, {scrollY * speed}px, 0);"
  />
</div>

<style>
  .parallax-container {
    overflow: hidden;
    position: relative;
    height: 420px;
  }

  .parallax-img {
    width: 100%;
    height: 130%;
    object-fit: cover;
    will-change: transform;
  }

  @media (prefers-reduced-motion: reduce) {
    .parallax-img {
      transform: none !important;
    }
  }
</style>
```
