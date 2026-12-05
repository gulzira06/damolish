<script>
  import { SEASONS, detectCurrentSeason } from './lib/themes/seasons.js';
  import { api, getToken, setToken, isDemoMode } from './lib/api/client.js';
  import ParallaxImage from './lib/components/ParallaxImage.svelte';
  import PlaceCard from './lib/components/PlaceCard.svelte';
  import BookingModal from './lib/components/BookingModal.svelte';
  import ChatPanel from './lib/components/ChatPanel.svelte';
  import MyBookings from './lib/components/MyBookings.svelte';
  import AdminDashboard from './lib/components/AdminDashboard.svelte';

  let season = $state(detectCurrentSeason());
  let activeTab = $state('places');
  let user = $state(null);
  let places = $state([]);
  let loadingPlaces = $state(false);
  let demoNotice = $state(false);

  // Filters
  let searchQ = $state('');
  let centralOnly = $state(false);
  let availableOnly = $state(false);
  let maxPrice = $state('');
  let userLoc = $state(null);
  let locLabel = $state('');

  // Modals & selected items
  let selectedPlace = $state(null);
  let chatPreselectedPlace = $state(null);
  let showLoginModal = $state(false);
  let loginContact = $state('');
  let loginPassword = $state('');
  let loginError = $state('');

  let currentSeasonObj = $derived(SEASONS.find((s) => s.id === season) || SEASONS[0]);

  $effect(() => {
    if (typeof document !== 'undefined') {
      document.documentElement.setAttribute('data-season', season);
    }
  });

  async function restoreSession() {
    if (!getToken()) return;
    try {
      user = await api.me();
      demoNotice = isDemoMode;
    } catch {
      setToken('');
      user = null;
    }
  }

  async function fetchPlaces() {
    loadingPlaces = true;
    try {
      const res = await api.listPlaces({
        q: searchQ,
        central: centralOnly,
        available: availableOnly,
        maxPrice: maxPrice ? Number(maxPrice) : 0,
        lat: userLoc?.lat,
        lng: userLoc?.lng
      });
      places = res.items || [];
      demoNotice = isDemoMode;
    } finally {
      loadingPlaces = false;
    }
  }

  $effect(() => {
    restoreSession();
    fetchPlaces();
  });

  function detectLocation() {
    if (typeof navigator !== 'undefined' && navigator.geolocation) {
      navigator.geolocation.getCurrentPosition(
        (pos) => {
          userLoc = { lat: pos.coords.latitude, lng: pos.coords.longitude };
          locLabel = `Sizning joylashuvingiz (${userLoc.lat.toFixed(4)}, ${userLoc.lng.toFixed(4)})`;
          fetchPlaces();
        },
        () => {
          useCentralTashkentLoc();
        },
        { timeout: 4000 }
      );
    } else {
      useCentralTashkentLoc();
    }
  }

  function useCentralTashkentLoc() {
    userLoc = { lat: 41.3111, lng: 69.2797 };
    locLabel = 'Toshkent markazi (41.3111, 69.2797)';
    fetchPlaces();
  }

  function clearLocation() {
    userLoc = null;
    locLabel = '';
    fetchPlaces();
  }

  async function handleLogin(e) {
    e.preventDefault();
    loginError = '';
    try {
      const res = await api.login(loginContact, loginPassword);
      setToken(res.token);
      user = res.user;
      demoNotice = isDemoMode;
      showLoginModal = false;
      if (user.role === 'admin') {
        activeTab = 'admin';
      }
    } catch (err) {
      loginError = err.message;
    }
  }

  function fillDemo(role) {
    if (role === 'admin') {
      loginContact = '+998901000001';
      loginPassword = 'admin123';
    } else {
      loginContact = '+998902000002';
      loginPassword = 'user123';
    }
  }

  function logout() {
    setToken('');
    user = null;
    if (activeTab === 'admin') activeTab = 'places';
  }

  function openAskAdmin(place) {
    chatPreselectedPlace = place;
    if (!user) {
      showLoginModal = true;
      return;
    }
    activeTab = 'chat';
  }
</script>

<header class="topbar">
  <div class="container topbar-inner">
    <div class="brand">
      <span class="logo">🌿</span>
      <div>
        <strong>TabiatMaskan</strong>
        <small>Hamyonbop va markaziy dam olish joylari</small>
      </div>
    </div>

    <div class="season-switcher" role="group" aria-label="Fasl mavzusini tanlash">
      {#each SEASONS as s}
        <button
          class="season-btn"
          class:active={season === s.id}
          onclick={() => (season = s.id)}
          title="{s.label} fasli ranglari"
        >
          <span>{s.emoji}</span>
          <span>{s.label}</span>
        </button>
      {/each}
    </div>

    <div class="auth-box">
      {#if user}
        <div class="user-pill">
          <span>{user.role === 'admin' ? '🛡️' : '👤'} {user.full_name}</span>
          <button class="btn btn-secondary btn-xs" onclick={logout}>Chiqish</button>
        </div>
      {:else}
        <button class="btn btn-primary" onclick={() => (showLoginModal = true)}>Kirish</button>
      {/if}
    </div>
  </div>
</header>

<section class="hero">
  <ParallaxImage src={currentSeasonObj.image} alt={currentSeasonObj.label} speed={0.45} height="340px" borderRadius="0">
    <div class="hero-content" style="background: var(--hero-gradient);">
      <div class="container hero-inner">
        <span class="badge badge-central">
          {currentSeasonObj.emoji} {currentSeasonObj.label} fasli • Yorqin tabiat ranglari
        </span>
        <h1>Maroqli dam olish — hamyonbop narxda va shahar markazida</h1>
        <p>{currentSeasonObj.tagline}</p>
        <div class="hero-cta">
          <button class="btn btn-accent" onclick={detectLocation}>
            📍 Lokatsiyam bo‘yicha aniq manzil topish
          </button>
          <button class="btn btn-secondary" onclick={() => (user ? (activeTab = 'chat') : (showLoginModal = true))}>
            💬 Admin bilan bog‘lanish
          </button>
        </div>
      </div>
    </div>
  </ParallaxImage>
</section>

<main class="container main-wrap">
  {#if demoNotice}
    <div class="demo-banner">
      ℹ️ Mahalliy demo rejimda ishlamoqda (Go backend serveriga ulanmaganda brauzer ichida test qilish imkoniyati).
    </div>
  {/if}

  <nav class="tabs">
    <button class="tab-btn" class:active={activeTab === 'places'} onclick={() => (activeTab = 'places')}>
      🏞️ Dam olish joylari
    </button>
    <button class="tab-btn" class:active={activeTab === 'chat'} onclick={() => (activeTab = 'chat')}>
      💬 Admin bilan Suhbat
    </button>
    <button class="tab-btn" class:active={activeTab === 'bookings'} onclick={() => (activeTab = 'bookings')}>
      📅 Mening Bandlarim
    </button>
    {#if user?.role === 'admin'}
      <button class="tab-btn" class:active={activeTab === 'admin'} onclick={() => (activeTab = 'admin')}>
        🛡️ Admin Panel
      </button>
    {/if}
  </nav>

  {#if activeTab === 'places'}
    <section class="card filter-bar">
      <input
        class="input"
        type="search"
        placeholder="Joy nomi, manzil yoki qulaylik bo‘yicha qidirish..."
        bind:value={searchQ}
        oninput={fetchPlaces}
      />
      <select class="select" bind:value={maxPrice} onchange={fetchPlaces}>
        <option value="">Barcha hamyonbop narxlar</option>
        <option value="45000">45 000 so‘mgacha</option>
        <option value="60000">60 000 so‘mgacha</option>
        <option value="80000">80 000 so‘mgacha</option>
      </select>
      <label class="toggle-chip">
        <input type="checkbox" bind:checked={centralOnly} onchange={fetchPlaces} />
        <span>Markaziy hudud</span>
      </label>
      <label class="toggle-chip">
        <input type="checkbox" bind:checked={availableOnly} onchange={fetchPlaces} />
        <span>Faqat bo‘sh</span>
      </label>
      {#if userLoc}
        <button class="btn btn-secondary" onclick={clearLocation}>✕ {locLabel}</button>
      {:else}
        <button class="btn btn-primary" onclick={detectLocation}>📍 Yaqinini topish</button>
      {/if}
    </section>

    {#if loadingPlaces}
      <p class="loading-txt">Dam olish maskanlari yuklanmoqda...</p>
    {:else if places.length === 0}
      <div class="card empty-state">
        <p>Tanlangan mezonlarga mos dam olish joyi topilmadi.</p>
      </div>
    {:else}
      <section class="places-grid">
        {#each places as place (place.id)}
          <PlaceCard
            {place}
            onSelect={(p) => (selectedPlace = p)}
            onAskAdmin={openAskAdmin}
          />
        {/each}
      </section>
    {/if}
  {:else if activeTab === 'chat'}
    <ChatPanel
      {user}
      {places}
      preselectedPlace={chatPreselectedPlace}
      onSelectPlace={(p) => {
        selectedPlace = p;
      }}
    />
  {:else if activeTab === 'bookings'}
    <MyBookings {user} onBookingsChanged={fetchPlaces} />
  {:else if activeTab === 'admin' && user?.role === 'admin'}
    <AdminDashboard onPlacesUpdated={fetchPlaces} />
  {/if}
</main>

{#if selectedPlace}
  <BookingModal
    place={selectedPlace}
    {user}
    onClose={() => (selectedPlace = null)}
    onRequireLogin={() => {
      selectedPlace = null;
      showLoginModal = true;
    }}
    onBooked={() => {
      fetchPlaces();
    }}
  />
{/if}

{#if showLoginModal}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="modal-backdrop" onclick={() => (showLoginModal = false)}>
    <div class="card login-modal" onclick={(e) => e.stopPropagation()}>
      <h2>Tizimga kirish</h2>
      <p class="muted">Admin yoki foydalanuvchi sifatida kiring:</p>

      <div class="demo-btns">
        <button type="button" class="btn btn-secondary" onclick={() => fillDemo('user')}>
          👤 Foydalanuvchi (Demo)
        </button>
        <button type="button" class="btn btn-secondary" onclick={() => fillDemo('admin')}>
          🛡️ Admin (Demo)
        </button>
      </div>

      <form onsubmit={handleLogin} class="login-form">
        <input class="input" type="text" placeholder="Telefon (+998...)" bind:value={loginContact} required />
        <input class="input" type="password" placeholder="Parol" bind:value={loginPassword} required />
        {#if loginError}
          <div class="err-box">{loginError}</div>
        {/if}
        <button type="submit" class="btn btn-primary">Kirish</button>
      </form>
    </div>
  </div>
{/if}

<style>
  .topbar {
    position: sticky;
    top: 0;
    z-index: 40;
    background: color-mix(in srgb, var(--color-surface) 90%, transparent);
    backdrop-filter: blur(10px);
    border-bottom: 1px solid var(--color-border);
  }

  .topbar-inner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 14px;
    padding-top: 12px;
    padding-bottom: 12px;
    flex-wrap: wrap;
  }

  .brand {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .logo {
    font-size: 1.7rem;
  }

  .brand strong {
    display: block;
    font-size: 1.1rem;
  }

  .brand small {
    color: var(--color-text-muted);
    font-size: 0.78rem;
  }

  .season-switcher {
    display: flex;
    gap: 6px;
    background: var(--color-bg);
    padding: 4px;
    border-radius: 999px;
    border: 1px solid var(--color-border);
    flex-wrap: wrap;
  }

  .season-btn {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 6px 12px;
    border-radius: 999px;
    border: none;
    background: transparent;
    color: var(--color-text);
    font-weight: 600;
    font-size: 0.84rem;
    cursor: pointer;
    transition: background-color 0.25s ease, color 0.25s ease;
  }

  .season-btn.active {
    background: var(--color-primary);
    color: #fff;
  }

  .user-pill {
    display: flex;
    align-items: center;
    gap: 10px;
    font-weight: 600;
    font-size: 0.9rem;
  }

  .btn-xs {
    padding: 6px 10px;
    font-size: 0.8rem;
  }

  .hero-content {
    height: 100%;
    display: flex;
    align-items: center;
    color: #ffffff;
    text-shadow: 0 2px 10px rgba(0, 0, 0, 0.28);
  }

  .hero-inner {
    padding-top: 28px;
    padding-bottom: 28px;
  }

  .hero-inner h1 {
    margin: 10px 0 8px;
    font-size: clamp(1.6rem, 3.3vw, 2.5rem);
    max-width: 720px;
    line-height: 1.18;
  }

  .hero-inner p {
    margin: 0 0 18px;
    font-size: 1.05rem;
    max-width: 620px;
  }

  .hero-cta {
    display: flex;
    gap: 10px;
    flex-wrap: wrap;
  }

  .main-wrap {
    padding-top: 24px;
    padding-bottom: 56px;
  }

  .demo-banner {
    background: var(--color-accent-soft);
    border: 1px solid var(--color-border);
    padding: 10px 14px;
    border-radius: 12px;
    margin-bottom: 16px;
    font-size: 0.88rem;
  }

  .tabs {
    display: flex;
    gap: 10px;
    margin-bottom: 18px;
    flex-wrap: wrap;
  }

  .tab-btn {
    padding: 10px 16px;
    border-radius: 12px;
    border: 1px solid var(--color-border);
    background: var(--color-surface);
    color: var(--color-text);
    font-weight: 700;
    cursor: pointer;
  }

  .tab-btn.active {
    background: var(--color-primary);
    color: #fff;
    border-color: transparent;
  }

  .filter-bar {
    padding: 14px;
    display: grid;
    grid-template-columns: 1.5fr 1fr auto auto auto;
    gap: 10px;
    align-items: center;
    margin-bottom: 22px;
  }

  .toggle-chip {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 8px 12px;
    border-radius: 10px;
    background: var(--color-surface-alt);
    border: 1px solid var(--color-border);
    font-size: 0.88rem;
    font-weight: 600;
    cursor: pointer;
    white-space: nowrap;
  }

  .places-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
    gap: 20px;
  }

  .empty-state,
  .loading-txt {
    padding: 28px;
    text-align: center;
  }

  .modal-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(15, 23, 42, 0.58);
    backdrop-filter: blur(4px);
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 20px;
    z-index: 60;
  }

  .login-modal {
    max-width: 420px;
    width: 100%;
    padding: 24px;
  }

  .login-modal h2 {
    margin: 0 0 6px;
  }

  .muted {
    color: var(--color-text-muted);
    font-size: 0.9rem;
    margin-top: 0;
  }

  .demo-btns {
    display: flex;
    gap: 8px;
    margin-bottom: 14px;
    flex-wrap: wrap;
  }

  .demo-btns .btn {
    flex: 1;
    font-size: 0.82rem;
    padding: 8px 10px;
  }

  .login-form {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .err-box {
    background: #fee2e2;
    color: #991b1b;
    padding: 8px 12px;
    border-radius: 8px;
    font-size: 0.88rem;
  }

  @media (max-width: 900px) {
    .filter-bar {
      grid-template-columns: 1fr;
    }
  }
</style>
