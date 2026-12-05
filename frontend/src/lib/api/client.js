// API client supporting the Go + SQLite backend with an automatic local demo fallback
// when the Go server is not running locally.

const TOKEN_KEY = 'tabiat_token';
const DEMO_STATE_KEY = 'tabiat_demo_state_v1';

export let isDemoMode = false;

export function getToken() {
  return localStorage.getItem(TOKEN_KEY) || '';
}

export function setToken(token) {
  if (token) localStorage.setItem(TOKEN_KEY, token);
  else localStorage.removeItem(TOKEN_KEY);
}

function haversineKM(lat1, lon1, lat2, lon2) {
  const R = 6371;
  const dLat = ((lat2 - lat1) * Math.PI) / 180;
  const dLon = ((lon2 - lon1) * Math.PI) / 180;
  const a =
    Math.sin(dLat / 2) ** 2 +
    Math.cos((lat1 * Math.PI) / 180) *
      Math.cos((lat2 * Math.PI) / 180) *
      Math.sin(dLon / 2) ** 2;
  return Math.round(R * 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a)) * 100) / 100;
}

function initialDemoState() {
  return {
    users: [
      { id: 1, full_name: 'Sardorbek (Admin)', contact: '+998901000001', role: 'admin', created_at: new Date().toISOString() },
      { id: 2, full_name: 'Dilnoza Karimova', contact: '+998902000002', role: 'user', registered_by_admin_id: 1, created_at: new Date().toISOString() }
    ],
    places: [
      {
        id: 1,
        name: "Markaziy Eko-Bog' Soyaboni",
        description: "Shahar markazidagi salqin daraxtzor va favvora yonida oilaviy dam olish uchun hamyonbop yog'och ayvon.",
        price: 45000,
        address: "Amir Temur shoh ko'chasi, 18-uy, Toshkent markazi",
        latitude: 41.3111,
        longitude: 69.2797,
        is_central: true,
        booking_enabled: true,
        status: 'available',
        amenities: "Wi-Fi, Choyxona stoli, Bolalar maydonchasi, Salqin soyabon",
        capacity: 6,
        images: [
          { id: 1, image_url: '/images/place-park.svg', parallax_speed: 0.35 },
          { id: 2, image_url: '/images/season-spring.svg', parallax_speed: 0.25 }
        ]
      },
      {
        id: 2,
        name: "Anhor Bo'yi Terassasi",
        description: "Anhor kanali bo'yida joylashgan, markazga piyoda 5 daqiqalik masofadagi ochiq havo terassasi.",
        price: 60000,
        address: "Navoiy ko'chasi, 24-A, Markaziy hudud",
        latitude: 41.3168,
        longitude: 69.2665,
        is_central: true,
        booking_enabled: true,
        status: 'available',
        amenities: "Suv bo'yi manzarasi, Samovar, Wi-Fi, Qulay o'rindiqlar",
        capacity: 8,
        images: [
          { id: 3, image_url: '/images/place-lake.svg', parallax_speed: 0.4 },
          { id: 4, image_url: '/images/season-summer.svg', parallax_speed: 0.3 }
        ]
      },
      {
        id: 3,
        name: "Yashil Bog' Kotteji",
        description: "Hamyonbop narxda shinam tabiat qo'ynidagi dam olish maskani. Kichik jamoa va oilalar uchun ideal.",
        price: 75000,
        address: "Mustaqillik maydoni yonida, 7-uy",
        latitude: 41.3145,
        longitude: 69.2712,
        is_central: true,
        booking_enabled: true,
        status: 'available',
        amenities: "Isitish/Konditsioner, Oshxona burchagi, Yopiq ayvon, Avtoturargoh",
        capacity: 10,
        images: [
          { id: 5, image_url: '/images/place-garden.svg', parallax_speed: 0.38 },
          { id: 6, image_url: '/images/season-autumn.svg', parallax_speed: 0.28 }
        ]
      },
      {
        id: 4,
        name: "Alpomish Xiyoboni O'tovlari",
        description: "Milliy uslubdagi qulay dam olish o'tovlari. Markaziy transport bekatlariga juda yaqin.",
        price: 40000,
        address: "Bobur ko'chasi, 31-uy, Markaziy bog'",
        latitude: 41.2995,
        longitude: 69.2682,
        is_central: true,
        booking_enabled: false,
        status: 'available',
        amenities: "Milliy gilamlar, Choy xizmati, Stol o'yinlari, Soyabon",
        capacity: 6,
        images: [
          { id: 7, image_url: '/images/place-pavilion.svg', parallax_speed: 0.35 },
          { id: 8, image_url: '/images/season-winter.svg', parallax_speed: 0.25 }
        ]
      },
      {
        id: 5,
        name: "Botanika Tabiat Burchagi",
        description: "Sokin yashil hudud, qushlar ovozi va musaffo havo bilan to'yingan hamyonbop dam olish zonasi.",
        price: 35000,
        address: "Bog'ishamol ko'chasi, 112-uy",
        latitude: 41.3452,
        longitude: 69.3105,
        is_central: false,
        booking_enabled: true,
        status: 'occupied',
        amenities: "Yashil bog', Piknik stoli, Ichimlik suvi, Velosiped turargohi",
        capacity: 4,
        images: [{ id: 9, image_url: '/images/place-forest.svg', parallax_speed: 0.42 }]
      }
    ],
    bookings: [],
    rooms: [
      {
        id: 1,
        user_id: 2,
        user_name: 'Dilnoza Karimova',
        user_contact: '+998902000002',
        admin_id: 1,
        admin_name: 'Sardorbek (Admin)',
        user_needs_summary: "Oilaviy dam olish uchun markaziy hududda, hamyonbop narxdagi tinch joy kerak.",
        recommended_place_id: 1,
        created_at: new Date().toISOString()
      }
    ],
    messages: [
      {
        id: 1,
        room_id: 1,
        sender_id: 2,
        sender_name: 'Dilnoza Karimova',
        sender_role: 'user',
        content: "Assalomu alaykum! Markaziy hududda 6 kishilik hamyonbop dam olish joyi bormi?",
        sent_at: new Date().toISOString()
      },
      {
        id: 2,
        room_id: 1,
        sender_id: 1,
        sender_name: 'Sardorbek (Admin)',
        sender_role: 'admin',
        content: "Vaalaykum assalom! Siz uchun Markaziy Eko-Bog' Soyaboni juda mos keladi. Narxi soatiga 45 000 so'm, band qilish xizmati faol!",
        sent_at: new Date().toISOString()
      }
    ]
  };
}

function loadDemo() {
  try {
    const raw = localStorage.getItem(DEMO_STATE_KEY);
    if (raw) return JSON.parse(raw);
  } catch {
    // ignore storage errors
  }
  const s = initialDemoState();
  saveDemo(s);
  return s;
}

function saveDemo(state) {
  try {
    localStorage.setItem(DEMO_STATE_KEY, JSON.stringify(state));
  } catch {
    // ignore
  }
}

function demoUserFromToken() {
  const tok = getToken();
  if (!tok.startsWith('demo:')) return null;
  const uid = Number(tok.split(':')[1]);
  const s = loadDemo();
  return s.users.find((u) => u.id === uid) || null;
}

async function request(path, options = {}) {
  const headers = { ...(options.headers || {}) };
  const token = getToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;
  if (options.body && !(options.body instanceof FormData)) {
    headers['Content-Type'] = 'application/json';
  }

  try {
    const res = await fetch(path, { ...options, headers });
    const ct = res.headers.get('content-type') || '';
    if (!ct.includes('application/json')) {
      throw new Error('non-json');
    }
    const data = await res.json();
    isDemoMode = false;
    if (!res.ok) {
      throw new Error(data.error || 'So‘rovda xatolik yuz berdi');
    }
    return data;
  } catch (err) {
    // Only fall back to local demo when server is unreachable (network / proxy / non-JSON)
    if (err instanceof TypeError || err.message === 'non-json' || err.message.includes('Failed to fetch')) {
      isDemoMode = true;
      return handleDemoRequest(path, options);
    }
    throw err;
  }
}

function handleDemoRequest(path, options = {}) {
  const method = (options.method || 'GET').toUpperCase();
  const body = options.body ? JSON.parse(options.body) : {};
  const state = loadDemo();
  const me = demoUserFromToken();

  const [pathname, qs] = path.split('?');
  const params = new URLSearchParams(qs || '');

  if (pathname === '/api/auth/login' && method === 'POST') {
    const user = state.users.find((u) => u.contact === (body.contact || '').trim());
    const validPass =
      user &&
      ((user.role === 'admin' && body.password === 'admin123') ||
        (user.role === 'user' && body.password === 'user123') ||
        body.password === user._password);
    if (!validPass) throw new Error("Kontakt yoki parol noto'g'ri");
    return { token: `demo:${user.id}`, user };
  }

  if (pathname === '/api/auth/me') {
    if (!me) throw new Error('Tizimga kirish talab qilinadi');
    return me;
  }

  if (pathname === '/api/places' && method === 'GET') {
    let items = state.places.map((p) => ({ ...p }));
    if (params.get('central') === 'true') items = items.filter((p) => p.is_central);
    if (params.get('available') === 'true') items = items.filter((p) => p.status === 'available');
    const maxP = Number(params.get('max_price') || 0);
    if (maxP > 0) items = items.filter((p) => p.price <= maxP);
    const q = (params.get('q') || '').trim().toLowerCase();
    if (q) {
      items = items.filter((p) =>
        `${p.name} ${p.address} ${p.description} ${p.amenities}`.toLowerCase().includes(q)
      );
    }
    if (params.get('lat') && params.get('lng')) {
      const uLat = Number(params.get('lat'));
      const uLng = Number(params.get('lng'));
      items = items.map((p) => ({ ...p, distance_km: haversineKM(uLat, uLng, p.latitude, p.longitude) }));
      items.sort((a, b) => a.distance_km - b.distance_km);
    }
    return { items };
  }

  if (pathname === '/api/admin/places/available') {
    const available = state.places.filter((p) => p.status === 'available');
    return { available_count: available.length, total_count: state.places.length, available, items: state.places };
  }

  const placeToggleMatch = pathname.match(/^\/api\/admin\/places\/(\d+)\/booking-service$/);
  if (placeToggleMatch && method === 'PATCH') {
    const pid = Number(placeToggleMatch[1]);
    const place = state.places.find((p) => p.id === pid);
    if (!place) throw new Error('Joy topilmadi');
    if (typeof body.booking_enabled === 'boolean') place.booking_enabled = body.booking_enabled;
    if (body.status) place.status = body.status;
    saveDemo(state);
    return place;
  }

  if (pathname === '/api/admin/users' && method === 'GET') {
    return { items: state.users };
  }

  if (pathname === '/api/admin/users' && method === 'POST') {
    if (state.users.some((u) => u.contact === body.contact)) {
      throw new Error("Bu kontakt allaqachon ro'yxatga olingan");
    }
    const newUser = {
      id: Math.max(0, ...state.users.map((u) => u.id)) + 1,
      full_name: body.full_name,
      contact: body.contact,
      role: body.role || 'user',
      _password: body.password || 'user123',
      registered_by_admin_id: me?.id || 1,
      created_at: new Date().toISOString()
    };
    state.users.push(newUser);
    saveDemo(state);
    return newUser;
  }

  if (pathname === '/api/chats' && method === 'POST') {
    if (!me) throw new Error('Kirish talab qilinadi');
    let room = state.rooms.find((r) => r.user_id === me.id);
    if (!room) {
      room = {
        id: Math.max(0, ...state.rooms.map((r) => r.id)) + 1,
        user_id: me.id,
        user_name: me.full_name,
        user_contact: me.contact,
        admin_id: 1,
        admin_name: 'Sardorbek (Admin)',
        user_needs_summary: '',
        recommended_place_id: null,
        created_at: new Date().toISOString()
      };
      state.rooms.push(room);
      saveDemo(state);
    }
    return {
      ...room,
      recommended_place: state.places.find((p) => p.id === room.recommended_place_id) || null
    };
  }

  if (pathname === '/api/chats' && method === 'GET') {
    if (!me) throw new Error('Kirish talab qilinadi');
    const rooms = (me.role === 'admin' ? state.rooms : state.rooms.filter((r) => r.user_id === me.id)).map((r) => ({
      ...r,
      recommended_place: state.places.find((p) => p.id === r.recommended_place_id) || null
    }));
    return { items: rooms };
  }

  const msgMatch = pathname.match(/^\/api\/chats\/(\d+)\/messages$/);
  if (msgMatch && method === 'GET') {
    const rid = Number(msgMatch[1]);
    return { items: state.messages.filter((m) => m.room_id === rid) };
  }
  if (msgMatch && method === 'POST') {
    if (!me) throw new Error('Kirish talab qilinadi');
    const rid = Number(msgMatch[1]);
    const msg = {
      id: Math.max(0, ...state.messages.map((m) => m.id)) + 1,
      room_id: rid,
      sender_id: me.id,
      sender_name: me.full_name,
      sender_role: me.role,
      content: body.content,
      sent_at: new Date().toISOString()
    };
    state.messages.push(msg);
    saveDemo(state);
    return msg;
  }

  const recMatch = pathname.match(/^\/api\/admin\/chats\/(\d+)\/recommend$/);
  if (recMatch && method === 'POST') {
    const rid = Number(recMatch[1]);
    const room = state.rooms.find((r) => r.id === rid);
    const place = state.places.find((p) => p.id === Number(body.recommended_place_id));
    if (!room || !place) throw new Error('Xona yoki joy topilmadi');
    room.user_needs_summary = body.user_needs_summary || '';
    room.recommended_place_id = place.id;
    state.messages.push({
      id: Math.max(0, ...state.messages.map((m) => m.id)) + 1,
      room_id: rid,
      sender_id: me?.id || 1,
      sender_name: me?.full_name || 'Sardorbek (Admin)',
      sender_role: 'admin',
      content: `Tavsiya: "${place.name}" (${place.address}) — ${place.price} so'm/soat. Ehtiyojingiz: ${room.user_needs_summary}`,
      sent_at: new Date().toISOString()
    });
    saveDemo(state);
    return { ...room, recommended_place: place };
  }

  if (pathname === '/api/bookings' && method === 'POST') {
    if (!me) throw new Error('Kirish talab qilinadi');
    if (!body.agreement_accepted) throw new Error("Joy band qilish uchun kelishuv shartlarini tasdiqlash majburiy");
    const place = state.places.find((p) => p.id === Number(body.place_id));
    if (!place) throw new Error('Joy topilmadi');
    if (!place.booking_enabled) throw new Error('Ushbu joy uchun band qilish xizmati hali ishga tushirilmagan');
    const inDate = new Date(body.check_in_at);
    const outDate = new Date(body.check_out_at);
    if (!(outDate > inDate)) throw new Error("Ketish vaqti kelish vaqtidan keyin bo'lishi kerak");

    const overlap = state.bookings.some(
      (b) =>
        b.place_id === place.id &&
        ['pending', 'confirmed', 'active'].includes(b.status) &&
        new Date(b.check_in_at) < outDate &&
        new Date(b.check_out_at) > inDate
    );
    if (overlap) throw new Error("Tanlangan vaqt oralig'ida ushbu joy allaqachon band qilingan");

    const booking = {
      id: Math.max(0, ...state.bookings.map((b) => b.id)) + 1,
      user_id: me.id,
      user_name: me.full_name,
      place_id: place.id,
      place_name: place.name,
      place_address: place.address,
      check_in_at: inDate.toISOString(),
      check_out_at: outDate.toISOString(),
      status: 'confirmed',
      created_at: new Date().toISOString(),
      agreement: {
        id: Date.now(),
        terms: `Foydalanuvchi kelishuvda belgilangan vaqtda (${body.check_in_at}) yetib kelishi va kelishuv muddati tugashi (${body.check_out_at}) bilan joyni o'z vaqtida tark etishi shart.`,
        user_accepted: true,
        accepted_at: new Date().toISOString(),
        actual_arrival_at: null,
        actual_departure_at: null
      }
    };
    state.bookings.unshift(booking);
    saveDemo(state);
    return booking;
  }

  if (pathname === '/api/bookings/my' && method === 'GET') {
    if (!me) throw new Error('Kirish talab qilinadi');
    return { items: state.bookings.filter((b) => b.user_id === me.id) };
  }

  if (pathname === '/api/admin/bookings' && method === 'GET') {
    return { items: state.bookings };
  }

  const checkInMatch = pathname.match(/^\/api\/bookings\/(\d+)\/check-in$/);
  if (checkInMatch && method === 'PATCH') {
    const bid = Number(checkInMatch[1]);
    const b = state.bookings.find((x) => x.id === bid);
    if (!b) throw new Error('Band qilish topilmadi');
    b.status = 'active';
    b.agreement.actual_arrival_at = new Date().toISOString();
    const p = state.places.find((x) => x.id === b.place_id);
    if (p) p.status = 'occupied';
    saveDemo(state);
    return { status: 'active', message: 'Kelish vaqti qayd etildi' };
  }

  const checkOutMatch = pathname.match(/^\/api\/bookings\/(\d+)\/check-out$/);
  if (checkOutMatch && method === 'PATCH') {
    const bid = Number(checkOutMatch[1]);
    const b = state.bookings.find((x) => x.id === bid);
    if (!b) throw new Error('Band qilish topilmadi');
    b.status = 'completed';
    b.agreement.actual_departure_at = new Date().toISOString();
    const p = state.places.find((x) => x.id === b.place_id);
    if (p) p.status = 'available';
    saveDemo(state);
    return { status: 'completed', message: 'Joyni tark etish qayd etildi' };
  }

  throw new Error('Demo endpoint topilmadi');
}

export const api = {
  login: (contact, password) =>
    request('/api/auth/login', { method: 'POST', body: JSON.stringify({ contact, password }) }),
  me: () => request('/api/auth/me'),
  listPlaces: (filters = {}) => {
    const p = new URLSearchParams();
    if (filters.q) p.set('q', filters.q);
    if (filters.central) p.set('central', 'true');
    if (filters.available) p.set('available', 'true');
    if (filters.maxPrice) p.set('max_price', String(filters.maxPrice));
    if (filters.lat != null && filters.lng != null) {
      p.set('lat', String(filters.lat));
      p.set('lng', String(filters.lng));
    }
    const qs = p.toString();
    return request(`/api/places${qs ? '?' + qs : ''}`);
  },
  adminAvailablePlaces: () => request('/api/admin/places/available'),
  adminUpdatePlaceService: (id, payload) =>
    request(`/api/admin/places/${id}/booking-service`, { method: 'PATCH', body: JSON.stringify(payload) }),
  adminListUsers: () => request('/api/admin/users'),
  adminRegisterUser: (payload) =>
    request('/api/admin/users', { method: 'POST', body: JSON.stringify(payload) }),
  openMyChat: () => request('/api/chats', { method: 'POST' }),
  listChats: () => request('/api/chats'),
  listMessages: (roomId) => request(`/api/chats/${roomId}/messages`),
  sendMessage: (roomId, content) =>
    request(`/api/chats/${roomId}/messages`, { method: 'POST', body: JSON.stringify({ content }) }),
  adminRecommend: (roomId, user_needs_summary, recommended_place_id) =>
    request(`/api/admin/chats/${roomId}/recommend`, {
      method: 'POST',
      body: JSON.stringify({ user_needs_summary, recommended_place_id })
    }),
  createBooking: (payload) =>
    request('/api/bookings', { method: 'POST', body: JSON.stringify(payload) }),
  myBookings: () => request('/api/bookings/my'),
  adminBookings: () => request('/api/admin/bookings'),
  checkIn: (id) => request(`/api/bookings/${id}/check-in`, { method: 'PATCH' }),
  checkOut: (id) => request(`/api/bookings/${id}/check-out`, { method: 'PATCH' })
};
