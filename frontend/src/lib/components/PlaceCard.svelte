<script>
  import ParallaxImage from './ParallaxImage.svelte';

  let { place, onSelect, onAskAdmin } = $props();

  let coverImage = $derived(
    place.images && place.images.length > 0 ? place.images[0].image_url : '/images/place-park.svg'
  );
  let parallaxSpeed = $derived(
    place.images && place.images.length > 0 ? place.images[0].parallax_speed : 0.32
  );
  let amenitiesList = $derived(
    (place.amenities || '')
      .split(',')
      .map((s) => s.trim())
      .filter(Boolean)
      .slice(0, 3)
  );
</script>

<article class="card place-card">
  <ParallaxImage src={coverImage} alt={place.name} speed={parallaxSpeed} height="210px" borderRadius="19px 19px 0 0">
    <div class="card-badges">
      {#if place.is_central}
        <span class="badge badge-central">📍 Markaziy hudud</span>
      {/if}
      {#if place.status === 'available'}
        <span class="badge badge-available">Bo‘sh</span>
      {:else if place.status === 'occupied'}
        <span class="badge badge-occupied">Band</span>
      {:else}
        <span class="badge badge-warning">Ta'mirda</span>
      {/if}
    </div>
  </ParallaxImage>

  <div class="place-body">
    <div class="place-header">
      <h3>{place.name}</h3>
      <div class="price-tag">
        {Number(place.price).toLocaleString('uz-UZ')} <span>so'm/soat</span>
      </div>
    </div>

    <p class="place-desc">{place.description}</p>

    <div class="place-meta">
      <div class="meta-row">
        <strong>Aniq manzil:</strong> {place.address}
      </div>
      <div class="meta-row coords">
        <span>🌐 {place.latitude.toFixed(4)}, {place.longitude.toFixed(4)}</span>
        {#if place.distance_km != null}
          <span class="dist-pill">📏 {place.distance_km} km uzoqlikda</span>
        {/if}
      </div>
      <div class="meta-row">
        <span>👥 Sig‘imi: {place.capacity} kishi</span>
      </div>
    </div>

    {#if amenitiesList.length > 0}
      <div class="amenities">
        {#each amenitiesList as item}
          <span class="amenity-chip">{item}</span>
        {/each}
      </div>
    {/if}

    <div class="place-actions">
      <button class="btn btn-primary" onclick={() => onSelect(place)}>
        {place.booking_enabled ? 'Batafsil va Band qilish' : 'Batafsil ko‘rish'}
      </button>
      <button class="btn btn-secondary" onclick={() => onAskAdmin(place)}>
        💬 Admin bilan suhbat
      </button>
    </div>

    {#if !place.booking_enabled}
      <p class="service-note">⏳ Band qilish xizmati admin tomonidan ishga tushirilishi kutilmoqda</p>
    {/if}
  </div>
</article>

<style>
  .place-card {
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .place-card:hover {
    transform: translateY(-4px);
    box-shadow: var(--shadow-md);
  }

  .card-badges {
    display: flex;
    justify-content: space-between;
    padding: 12px;
    background: linear-gradient(to top, rgba(0, 0, 0, 0.38), transparent);
  }

  .place-body {
    padding: 18px;
    display: flex;
    flex-direction: column;
    gap: 12px;
    flex: 1;
  }

  .place-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 10px;
  }

  h3 {
    margin: 0;
    font-size: 1.15rem;
    line-height: 1.3;
  }

  .price-tag {
    background-color: var(--color-secondary);
    color: #0f172a;
    padding: 5px 10px;
    border-radius: 10px;
    font-weight: 800;
    font-size: 0.92rem;
    white-space: nowrap;
  }

  .price-tag span {
    font-weight: 500;
    font-size: 0.76rem;
  }

  .place-desc {
    margin: 0;
    font-size: 0.9rem;
    color: var(--color-text-muted);
  }

  .place-meta {
    background-color: var(--color-surface-alt);
    border: 1px solid var(--color-border);
    border-radius: 12px;
    padding: 10px 12px;
    font-size: 0.85rem;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .coords {
    display: flex;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 6px;
  }

  .dist-pill {
    font-weight: 700;
    color: var(--color-primary-dark);
  }

  .amenities {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .amenity-chip {
    font-size: 0.76rem;
    padding: 4px 9px;
    border-radius: 8px;
    background-color: var(--color-accent-soft);
    color: var(--color-text);
  }

  .place-actions {
    display: flex;
    gap: 8px;
    margin-top: auto;
    flex-wrap: wrap;
  }

  .place-actions .btn {
    flex: 1;
  }

  .service-note {
    margin: 0;
    font-size: 0.8rem;
    color: #92400e;
    background-color: #fef3c7;
    padding: 6px 10px;
    border-radius: 8px;
  }
</style>
