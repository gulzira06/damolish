<script>
  import ParallaxImage from './ParallaxImage.svelte';
  import { api } from '../api/client.js';

  let { place, user, onClose, onBooked, onRequireLogin } = $props();

  const defaultIn = new Date(Date.now() + 2 * 3600 * 1000);
  const defaultOut = new Date(Date.now() + 5 * 3600 * 1000);
  const toLocalInput = (d) => new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 16);

  let checkInAt = $state(toLocalInput(defaultIn));
  let checkOutAt = $state(toLocalInput(defaultOut));
  let agreementAccepted = $state(false);
  let loading = $state(false);
  let errorMsg = $state('');
  let successMsg = $state('');

  let mapUrl = $derived(`https://www.openstreetmap.org/?mlat=${place.latitude}&mlon=${place.longitude}#map=16/${place.latitude}/${place.longitude}`);

  async function submitBooking(e) {
    e.preventDefault();
    if (!user) {
      onRequireLogin();
      return;
    }
    errorMsg = '';
    successMsg = '';
    loading = true;
    try {
      const booking = await api.createBooking({
        place_id: place.id,
        check_in_at: checkInAt,
        check_out_at: checkOutAt,
        agreement_accepted: agreementAccepted
      });
      successMsg = `Joy muvaffaqiyatli band qilindi! Kelishuv #${booking.id} faollashtirildi.`;
      onBooked(booking);
    } catch (err) {
      errorMsg = err.message;
    } finally {
      loading = false;
    }
  }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="modal-backdrop" onclick={onClose}>
  <div class="card modal-content" onclick={(e) => e.stopPropagation()}>
    <button class="close-btn" onclick={onClose} aria-label="Yopish">✕</button>

    <div class="gallery">
      {#each place.images && place.images.length ? place.images : [{ image_url: '/images/place-park.svg', parallax_speed: 0.35 }] as img}
        <ParallaxImage src={img.image_url} alt={place.name} speed={img.parallax_speed} height="220px" />
      {/each}
    </div>

    <div class="modal-body">
      <div class="title-row">
        <div>
          <h2>{place.name}</h2>
          <p class="addr">📍 {place.address}</p>
        </div>
        <div class="price-box">
          <strong>{Number(place.price).toLocaleString('uz-UZ')} so'm</strong>
          <span>soatiga • sig‘imi {place.capacity} kishi</span>
        </div>
      </div>

      <p>{place.description}</p>

      <div class="info-grid">
        <div class="info-tile">
          <strong>Markaziy joylashuv:</strong> {place.is_central ? 'Ha, shahar markazida' : 'Tabiat hududida'}
        </div>
        <div class="info-tile">
          <strong>Aniq koordinatalar:</strong>
          <a href={mapUrl} target="_blank" rel="noreferrer" class="map-link">
            {place.latitude}, {place.longitude} (Xaritada ochish ↗)
          </a>
        </div>
        <div class="info-tile">
          <strong>Qulayliklar:</strong> {place.amenities}
        </div>
      </div>

      <hr class="divider" />

      {#if !place.booking_enabled}
        <div class="alert-warn">
          ⏳ Ushbu maskan uchun oldindan joy band qilish xizmati admin tomonidan hali ishga tushirilmagan.
          Admin bilan suhbat bo‘limidan murojaat qilishingiz mumkin.
        </div>
      {:else}
        <form onsubmit={submitBooking} class="booking-form">
          <h3>Oldindan joy band qilish va Kelishuv</h3>

          <div class="time-grid">
            <label>
              <span>Kelish vaqti</span>
              <input class="input" type="datetime-local" bind:value={checkInAt} required />
            </label>
            <label>
              <span>Tark etish vaqti</span>
              <input class="input" type="datetime-local" bind:value={checkOutAt} required />
            </label>
          </div>

          <div class="agreement-box">
            <strong>📋 Kelishuv shartlari:</strong>
            <p>
              Men kelishuvda keltirilgan vaqtda ({checkInAt.replace('T', ' ')}) dam olish joyiga yetib kelishni
              va kelishuv muddati tugashi ({checkOutAt.replace('T', ' ')}) bilan joyni o‘z vaqtida tark etishni
              o‘z zimmamga olaman.
            </p>
            <label class="checkbox-row">
              <input type="checkbox" bind:checked={agreementAccepted} />
              <span>Kelishuv shartlarini o‘qidim va qabul qilaman</span>
            </label>
          </div>

          {#if errorMsg}
            <div class="alert-error">{errorMsg}</div>
          {/if}
          {#if successMsg}
            <div class="alert-ok">{successMsg}</div>
          {/if}

          <div class="form-actions">
            <button type="submit" class="btn btn-primary" disabled={loading || !agreementAccepted}>
              {loading ? 'Band qilinmoqda...' : 'Kelishuv asosida band qilish'}
            </button>
          </div>
        </form>
      {/if}
    </div>
  </div>
</div>

<style>
  .modal-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(15, 23, 42, 0.58);
    backdrop-filter: blur(4px);
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 20px;
    z-index: 50;
  }

  .modal-content {
    max-width: 760px;
    width: 100%;
    max-height: 90vh;
    overflow-y: auto;
    position: relative;
    padding: 22px;
  }

  .close-btn {
    position: sticky;
    top: 0;
    float: right;
    z-index: 5;
    width: 34px;
    height: 34px;
    border-radius: 50%;
    border: 1px solid var(--color-border);
    background: var(--color-surface);
    color: var(--color-text);
    cursor: pointer;
    font-weight: 700;
  }

  .gallery {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
    gap: 12px;
    margin-bottom: 18px;
  }

  .title-row {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 16px;
    flex-wrap: wrap;
  }

  h2 {
    margin: 0 0 4px 0;
  }

  .addr {
    margin: 0;
    color: var(--color-text-muted);
    font-weight: 500;
  }

  .price-box {
    background: var(--color-secondary);
    color: #0f172a;
    padding: 10px 14px;
    border-radius: 12px;
    display: flex;
    flex-direction: column;
    text-align: right;
  }

  .info-grid {
    display: grid;
    gap: 10px;
    margin: 14px 0;
  }

  .info-tile {
    background: var(--color-surface-alt);
    border: 1px solid var(--color-border);
    padding: 10px 12px;
    border-radius: 10px;
    font-size: 0.9rem;
  }

  .map-link {
    color: var(--color-primary-dark);
    font-weight: 600;
    text-decoration: underline;
  }

  .divider {
    border: none;
    border-top: 1px solid var(--color-border);
    margin: 16px 0;
  }

  .time-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
    gap: 12px;
    margin-bottom: 12px;
  }

  .time-grid label span {
    display: block;
    font-size: 0.85rem;
    font-weight: 600;
    margin-bottom: 4px;
  }

  .agreement-box {
    background: var(--color-accent-soft);
    border: 1px solid var(--color-border);
    border-radius: 12px;
    padding: 12px 14px;
    margin-bottom: 12px;
    font-size: 0.9rem;
  }

  .agreement-box p {
    margin: 6px 0 10px;
  }

  .checkbox-row {
    display: flex;
    align-items: center;
    gap: 8px;
    font-weight: 600;
    cursor: pointer;
  }

  .alert-error {
    background: #fee2e2;
    color: #991b1b;
    padding: 10px 12px;
    border-radius: 10px;
    margin-bottom: 10px;
  }

  .alert-ok {
    background: #dcfce7;
    color: #166534;
    padding: 10px 12px;
    border-radius: 10px;
    margin-bottom: 10px;
  }

  .alert-warn {
    background: #fef3c7;
    color: #92400e;
    padding: 12px 14px;
    border-radius: 12px;
  }

  .form-actions {
    display: flex;
    justify-content: flex-end;
  }
</style>
