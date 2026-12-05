export const SEASONS = [
  {
    id: 'spring',
    label: 'Bahor',
    emoji: '🌸',
    image: '/images/season-spring.svg',
    tagline: 'Yangi gullar va musaffo yashillik faslida maroqli hordiq chiqaring'
  },
  {
    id: 'summer',
    label: 'Yoz',
    emoji: '☀️',
    image: '/images/season-summer.svg',
    tagline: 'Salqin suv bo‘yi va quyoshli kunlar uchun hamyonbop maskanlar'
  },
  {
    id: 'autumn',
    label: 'Kuz',
    emoji: '🍂',
    image: '/images/season-autumn.svg',
    tagline: 'Oltin barglar va iliq choyxona suhbatlari bilan xotirjam dam olish'
  },
  {
    id: 'winter',
    label: 'Qish',
    emoji: '❄️',
    image: '/images/season-winter.svg',
    tagline: 'Qorli manzara va issiq shinam ayvonlarda oilaviy dam olish'
  }
];

export function detectCurrentSeason(date = new Date()) {
  const month = date.getMonth() + 1;
  if (month >= 3 && month <= 5) return 'spring';
  if (month >= 6 && month <= 8) return 'summer';
  if (month >= 9 && month <= 11) return 'autumn';
  return 'winter';
}
