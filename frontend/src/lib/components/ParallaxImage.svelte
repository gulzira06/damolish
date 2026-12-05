<script>
  let {
    src,
    alt = '',
    speed = 0.3,
    height = '240px',
    borderRadius = '16px',
    children
  } = $props();

  let containerEl = $state(null);
  let scrollY = $state(0);

  let offsetY = $derived.by(() => {
    // Re-evaluate whenever scrollY changes
    void scrollY;
    if (!containerEl || typeof window === 'undefined') return 0;
    const rect = containerEl.getBoundingClientRect();
    const viewportCenter = window.innerHeight / 2;
    const elementCenter = rect.top + rect.height / 2;
    const delta = elementCenter - viewportCenter;
    return Math.max(-45, Math.min(45, delta * speed * -0.25));
  });
</script>

<svelte:window bind:scrollY />

<div
  bind:this={containerEl}
  class="parallax-box"
  style="height: {height}; border-radius: {borderRadius};"
>
  <img
    {src}
    {alt}
    class="parallax-img"
    style="transform: translate3d(0, {offsetY}px, 0) scale(1.16);"
  />
  {#if children}
    <div class="parallax-overlay">
      {@render children()}
    </div>
  {/if}
</div>

<style>
  .parallax-box {
    position: relative;
    overflow: hidden;
    width: 100%;
    background-color: var(--color-accent-soft);
  }

  .parallax-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
    will-change: transform;
    transition: transform 0.06s linear;
  }

  .parallax-overlay {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    justify-content: flex-end;
  }

  @media (prefers-reduced-motion: reduce) {
    .parallax-img {
      transform: scale(1.02) !important;
    }
  }
</style>
