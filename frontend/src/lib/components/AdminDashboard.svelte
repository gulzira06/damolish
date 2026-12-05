<script>
  import { api } from '../api/client.js';

  let { onPlacesUpdated } = $props();

  let availableSummary = $state({ available_count: 0, total_count: 0, items: [] });
  let users = $state([]);
  let bookings = $state([]);
  let newUserName = $state('');
  let newUserContact = $state('');
  let newUserPassword = $state('user123');
  let feedback = $state('');
  let errorMsg = $state('');

  async function loadAll() {
    try {
      const [pRes, uRes, bRes] = await Promise.all([
        api.adminAvailablePlaces(),
        api.adminListUsers(),
        api.adminBookings()
      ]);
      availableSummary = pRes;
      users = uRes.items || [];
      bookings = bRes.items || [];
    } catch (err) {
      errorMsg = err.message;
    }
  }

  $effect(() => {
    loadAll();
  });

  async function toggleBookingService(place) {
    feedback = '';
    errorMsg = '';
    try {
      await api.adminUpdatePlaceService(place.id, { booking_enabled: !place.booking_enabled });
      feedback = `"${place.name}" uchun band qilish xizmati ${!place.booking_enabled ? 'ishga tushirildi' : "to'xtatildi"}.`;
      await loadAll();
      onPlacesUpdated?.();
    } catch (err) {
      errorMsg = err.message;
    }
  }

  async function togglePlaceStatus(place) {
    feedback = '';
    errorMsg = '';
    const nextStatus = place.status === 'available' ? 'occupied' : 'available';
    try {
      await api.adminUpdatePlaceService(place.id, { status: nextStatus });
      feedback = `"${place.name}" holati "${nextStatus}" ga o'zgartirildi.`;
      await loadAll();
      onPlacesUpdated?.();
    } catch (err) {
      errorMsg = err.message;
    }
  }

  async function registerUser(e) {
    e.preventDefault();
    feedback = '';
    errorMsg = '';
    try {
      const u = await api.adminRegisterUser({
        full_name: newUserName,
        contact: newUserContact,
        password: newUserPassword,
        role: 'user'
      });
      feedback = `Foydalanuvchi "${u.full_name}" muvaffaqiyatli ro'yxatga olindi!`;
      newUserName = '';
      newUserContact = '';
      await loadAll();
    } catch (err) {
      errorMsg = err.message;
    }
  }
</script>

<div class="admin-grid">
  {#if feedback}
    <div class="banner-ok">{feedback}</div>
  {/if}
  {#if errorMsg}
    <div class="banner-err">{errorMsg}</div>
  {/if}

  <!-- 1. Bo'sh joylarni aniqlash va Band qilish xizmatini ishga tushirish -->
  <section class="card panel">
    <div class="panel-head">
      <div>
        <h3>🏞️ Bo‘sh dam olish joylarini aniqlash va Band qilish xizmati</h3>
        <p class="muted">
          Bo‘sh joylar: <strong>{availableSummary.available_count}</strong> / {availableSummary.total_count}
        </p>
      </div>
      <button class="btn btn-secondary" onclick={loadAll}>↻ Yangilash</button>
    </div>

    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Joy nomi</th>
            <th>Narxi</th>
            <th>Holati</th>
            <th>Band qilish xizmati</th>
            <th>Amallar</th>
          </tr>
        </thead>
        <tbody>
          {#each availableSummary.items as place}
            <tr>
              <td>
                <strong>{place.name}</strong>
                <div class="sub">{place.address}</div>
              </td>
              <td>{Number(place.price).toLocaleString('uz-UZ')} so'm</td>
              <td>
                <span class="badge" class:badge-available={place.status === 'available'} class:badge-occupied={place.status !== 'available'}>
                  {place.status === 'available' ? "Bo'sh" : 'Band'}
                </span>
              </td>
              <td>
                <span class="badge" class:badge-available={place.booking_enabled} class:badge-warning={!place.booking_enabled}>
                  {place.booking_enabled ? 'Faol' : "O'chiq"}
                </span>
              </td>
              <td class="actions-cell">
                <button class="btn btn-primary btn-sm" onclick={() => toggleBookingService(place)}>
                  {place.booking_enabled ? "Xizmatni o'chirish" : 'Xizmatni ishga tushirish'}
                </button>
                <button class="btn btn-secondary btn-sm" onclick={() => togglePlaceStatus(place)}>
                  {place.status === 'available' ? 'Band deb belgilash' : "Bo'sh deb belgilash"}
                </button>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </section>

  <!-- 2. Foydalanuvchilarni ro'yxatga olish -->
  <section class="card panel">
    <h3>👤 Foydalanuvchilarni ro‘yxatga olish</h3>
    <form class="reg-form" onsubmit={registerUser}>
      <input class="input" type="text" placeholder="Ism-familiya" bind:value={newUserName} required />
      <input class="input" type="text" placeholder="Telefon (+998...)" bind:value={newUserContact} required />
      <input class="input" type="text" placeholder="Parol" bind:value={newUserPassword} required />
      <button type="submit" class="btn btn-primary">Ro‘yxatga olish</button>
    </form>

    <div class="users-list">
      {#each users as u}
        <div class="user-row">
          <div>
            <strong>{u.full_name}</strong>
            <span class="sub"> • {u.contact}</span>
          </div>
          <span class="badge badge-central">{u.role}</span>
        </div>
      {/each}
    </div>
  </section>

  <!-- 3. Barcha band qilishlar va kelishuvlar -->
  <section class="card panel">
    <h3>📋 Band qilishlar va Kelishuv nazorati ({bookings.length})</h3>
    {#if bookings.length === 0}
      <p class="muted">Hozircha band qilishlar mavjud emas.</p>
    {:else}
      <div class="users-list">
        {#each bookings as b}
          <div class="user-row">
            <div>
              <strong>{b.place_name}</strong> — {b.user_name}
              <div class="sub">
                {new Date(b.check_in_at).toLocaleString('uz-UZ')} → {new Date(b.check_out_at).toLocaleString('uz-UZ')}
              </div>
            </div>
            <span class="badge badge-central">{b.status}</span>
          </div>
        {/each}
      </div>
    {/if}
  </section>
</div>

<style>
  .admin-grid {
    display: flex;
    flex-direction: column;
    gap: 18px;
  }

  .panel {
    padding: 20px;
  }

  .panel-head {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    flex-wrap: wrap;
    margin-bottom: 14px;
  }

  .panel h3,
  .panel p {
    margin: 0 0 8px;
  }

  .muted,
  .sub {
    color: var(--color-text-muted);
    font-size: 0.85rem;
  }

  .table-wrap {
    overflow-x: auto;
  }

  table {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.9rem;
  }

  th,
  td {
    text-align: left;
    padding: 10px 8px;
    border-bottom: 1px solid var(--color-border);
  }

  .actions-cell {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
  }

  .btn-sm {
    padding: 6px 10px;
    font-size: 0.8rem;
  }

  .reg-form {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
    gap: 10px;
    margin: 12px 0 16px;
  }

  .users-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .user-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 10px 12px;
    border-radius: 10px;
    background: var(--color-surface-alt);
    border: 1px solid var(--color-border);
  }

  .banner-ok {
    background: #dcfce7;
    color: #166534;
    padding: 10px 14px;
    border-radius: 12px;
    font-weight: 600;
  }

  .banner-err {
    background: #fee2e2;
    color: #991b1b;
    padding: 10px 14px;
    border-radius: 12px;
    font-weight: 600;
  }
</style>
