<script>
  import { api } from '../api/client.js';

  let { user, onBookingsChanged } = $props();

  let bookings = $state([]);
  let loading = $state(false);
  let feedback = $state('');

  async function load() {
    if (!user) return;
    loading = true;
    try {
      const res = await api.myBookings();
      bookings = res.items || [];
    } catch (err) {
      feedback = err.message;
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    if (user) load();
  });

  async function handleCheckIn(id) {
    feedback = '';
    try {
      const res = await api.checkIn(id);
      feedback = res.message;
      await load();
      onBookingsChanged?.();
    } catch (err) {
      feedback = err.message;
    }
  }

  async function handleCheckOut(id) {
    feedback = '';
    try {
      const res = await api.checkOut(id);
      feedback = res.message;
      await load();
      onBookingsChanged?.();
    } catch (err) {
      feedback = err.message;
    }
  }

  const fmt = (iso) => (iso ? new Date(iso).toLocaleString('uz-UZ') : '-');
</script>

{#if !user}
  <div class="card empty-box">
    <h3>📅 Mening band qilishlarim va Kelishuvlar</h3>
    <p>Oldindan band qilingan joylar va kelishuv vaqtlarini ko‘rish uchun tizimga kiring.</p>
  </div>
{:else}
  <div class="bookings-wrap">
    <div class="section-head">
      <div>
        <h2>Mening band qilishlarim va Kelishuv nazorati</h2>
        <p class="muted">Kelishuvda belgilangan vaqtda kelish va vaqtida joyni tark etishni qayd eting.</p>
      </div>
      <button class="btn btn-secondary" onclick={load}>↻ Yangilash</button>
    </div>

    {#if feedback}
      <div class="notice">{feedback}</div>
    {/if}

    {#if loading}
      <p>Yuklanmoqda...</p>
    {:else if bookings.length === 0}
      <div class="card empty-box">
        <p>Hozircha sizda band qilingan dam olish joylari yo‘q.</p>
      </div>
    {:else}
      <div class="bookings-grid">
        {#each bookings as b}
          <article class="card booking-card">
            <div class="b-head">
              <div>
                <h3>{b.place_name}</h3>
                <p class="muted">📍 {b.place_address}</p>
              </div>
              <span class="badge badge-central">{b.status}</span>
            </div>

            <div class="time-row">
              <div><strong>Kelish vaqti:</strong> {fmt(b.check_in_at)}</div>
              <div><strong>Tark etish vaqti:</strong> {fmt(b.check_out_at)}</div>
            </div>

            {#if b.agreement}
              <div class="agreement-note">
                <strong>Kelishuv:</strong> {b.agreement.terms}
                {#if b.agreement.actual_arrival_at}
                  <div>✅ Haqiqiy kelish: {fmt(b.agreement.actual_arrival_at)}</div>
                {/if}
                {#if b.agreement.actual_departure_at}
                  <div>🏁 Tark etish: {fmt(b.agreement.actual_departure_at)}</div>
                {/if}
              </div>
            {/if}

            <div class="b-actions">
              {#if b.status === 'confirmed'}
                <button class="btn btn-primary" onclick={() => handleCheckIn(b.id)}>
                  ✅ Keldim (Check-in)
                </button>
              {/if}
              {#if b.status === 'active'}
                <button class="btn btn-accent" onclick={() => handleCheckOut(b.id)}>
                  🏁 Joyni tark etdim (Check-out)
                </button>
              {/if}
            </div>
          </article>
        {/each}
      </div>
    {/if}
  </div>
{/if}

<style>
  .empty-box {
    padding: 32px;
    text-align: center;
  }

  .section-head {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    margin-bottom: 16px;
    flex-wrap: wrap;
  }

  .section-head h2,
  .section-head p {
    margin: 0;
  }

  .muted {
    color: var(--color-text-muted);
    font-size: 0.9rem;
  }

  .notice {
    background: var(--color-accent-soft);
    border: 1px solid var(--color-border);
    padding: 10px 14px;
    border-radius: 12px;
    margin-bottom: 14px;
    font-weight: 600;
  }

  .bookings-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(310px, 1fr));
    gap: 16px;
  }

  .booking-card {
    padding: 18px;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .b-head {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 10px;
  }

  .b-head h3,
  .b-head p {
    margin: 0;
  }

  .time-row {
    background: var(--color-surface-alt);
    padding: 10px 12px;
    border-radius: 10px;
    font-size: 0.88rem;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .agreement-note {
    font-size: 0.85rem;
    background: var(--color-bg);
    padding: 10px 12px;
    border-radius: 10px;
    border: 1px solid var(--color-border);
  }

  .b-actions {
    display: flex;
    gap: 10px;
    margin-top: auto;
  }
</style>
