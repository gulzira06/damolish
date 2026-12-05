<script>
  import { api, getToken, isDemoMode } from '../api/client.js';

  let { user, places = [], preselectedPlace = null, onSelectPlace } = $props();

  let rooms = $state([]);
  let activeRoom = $state(null);
  let messages = $state([]);
  let textInput = $state('');
  let needsSummary = $state('');
  let recommendedPlaceId = $state('');
  let loading = $state(false);
  let statusMsg = $state('');
  let eventSource = null;
  let pollTimer = null;

  async function initChat() {
    if (!user) return;
    loading = true;
    try {
      if (user.role === 'admin') {
        const res = await api.listChats();
        rooms = res.items || [];
        if (rooms.length > 0 && !activeRoom) {
          await selectRoom(rooms[0]);
        }
      } else {
        const room = await api.openMyChat();
        rooms = [room];
        await selectRoom(room);
      }
    } catch (err) {
      statusMsg = err.message;
    } finally {
      loading = false;
    }
  }

  async function selectRoom(room) {
    activeRoom = room;
    needsSummary = room.user_needs_summary || '';
    recommendedPlaceId = room.recommended_place_id ? String(room.recommended_place_id) : '';
    const res = await api.listMessages(room.id);
    messages = res.items || [];
    connectSSE(room.id);
  }

  function connectSSE(roomId) {
    if (eventSource) {
      eventSource.close();
      eventSource = null;
    }
    if (isDemoMode || typeof EventSource === 'undefined') return;
    const token = getToken();
    if (!token || token.startsWith('demo:')) return;
    eventSource = new EventSource(`/api/chats/${roomId}/stream?token=${encodeURIComponent(token)}`);
    eventSource.onmessage = (ev) => {
      try {
        const payload = JSON.parse(ev.data);
        if (payload.type === 'message' && payload.message) {
          if (!messages.some((m) => m.id === payload.message.id)) {
            messages = [...messages, payload.message];
          }
        } else if (payload.type === 'recommendation' && payload.room) {
          activeRoom = payload.room;
        }
      } catch {
        // ignore parse issues
      }
    };
  }

  $effect(() => {
    if (user) {
      initChat();
    }
    if (pollTimer) clearInterval(pollTimer);
    pollTimer = setInterval(async () => {
      if (!activeRoom || isDemoMode) return;
      try {
        const res = await api.listMessages(activeRoom.id);
        const next = res.items || [];
        if (next.length !== messages.length || next[next.length - 1]?.id !== messages[messages.length - 1]?.id) {
          messages = next;
        }
      } catch {
        // ignore transient polling errors
      }
    }, 4000);
    return () => {
      if (eventSource) eventSource.close();
      if (pollTimer) clearInterval(pollTimer);
    };
  });

  $effect(() => {
    if (preselectedPlace && user?.role !== 'admin') {
      textInput = `Assalomu alaykum! "${preselectedPlace.name}" (${preselectedPlace.address}) haqida batafsil ma'lumot va band qilish bo'yicha maslahat bera olasizmi?`;
    }
  });

  async function sendMessage(e) {
    e.preventDefault();
    if (!activeRoom || !textInput.trim()) return;
    const content = textInput.trim();
    textInput = '';
    try {
      const msg = await api.sendMessage(activeRoom.id, content);
      if (!messages.some((m) => m.id === msg.id)) {
        messages = [...messages, msg];
      }
    } catch (err) {
      statusMsg = err.message;
    }
  }

  async function submitRecommendation(e) {
    e.preventDefault();
    if (!activeRoom || !recommendedPlaceId) return;
    statusMsg = '';
    try {
      const updated = await api.adminRecommend(activeRoom.id, needsSummary, Number(recommendedPlaceId));
      activeRoom = updated;
      rooms = rooms.map((r) => (r.id === updated.id ? updated : r));
      const res = await api.listMessages(activeRoom.id);
      messages = res.items || [];
      statusMsg = 'Foydalanuvchi ehtiyoji va tavsiya muvaffaqiyatli saqlandi!';
    } catch (err) {
      statusMsg = err.message;
    }
  }
</script>

{#if !user}
  <div class="card empty-box">
    <h3>💬 Admin bilan alohida suhbat</h3>
    <p>Admin bilan bog‘lanish, dam olish joyi haqida ma’lumot olish va shaxsiy tavsiya olish uchun tizimga kiring.</p>
  </div>
{:else}
  <div class="chat-layout">
    {#if user.role === 'admin'}
      <aside class="card rooms-list">
        <h3>Foydalanuvchilar suhbatlari</h3>
        {#if rooms.length === 0}
          <p class="muted">Hozircha faol suhbatlar yo‘q.</p>
        {/if}
        {#each rooms as room}
          <button
            class="room-item"
            class:active={activeRoom?.id === room.id}
            onclick={() => selectRoom(room)}
          >
            <strong>{room.user_name}</strong>
            <span>{room.user_contact}</span>
          </button>
        {/each}
      </aside>
    {/if}

    <section class="card chat-main">
      {#if loading}
        <p class="muted">Suhbat yuklanmoqda...</p>
      {:else if activeRoom}
        <header class="chat-header">
          <div>
            <h3>
              {user.role === 'admin'
                ? `Suhbat: ${activeRoom.user_name}`
                : `Admin bilan alohida suhbat (${activeRoom.admin_name || 'Admin'})`}
            </h3>
            <p class="muted">Ehtiyojni aniqlash, hamyonbop joy tavsiyasi va band qilish maslahati</p>
          </div>
        </header>

        {#if activeRoom.recommended_place}
          <div class="rec-banner">
            <div>
              <span class="badge badge-central">⭐ Tavsiya etilgan maskan</span>
              <h4>{activeRoom.recommended_place.name}</h4>
              <p>{activeRoom.recommended_place.address} • {Number(activeRoom.recommended_place.price).toLocaleString('uz-UZ')} so'm/soat</p>
              {#if activeRoom.user_needs_summary}
                <small>Aniqlangan ehtiyoj: {activeRoom.user_needs_summary}</small>
              {/if}
            </div>
            <button class="btn btn-primary" onclick={() => onSelectPlace(activeRoom.recommended_place)}>
              Joyni ko‘rish / Band qilish
            </button>
          </div>
        {/if}

        <div class="messages-box">
          {#each messages as msg}
            <div class="msg-row" class:mine={msg.sender_id === user.id}>
              <div class="msg-bubble">
                <div class="msg-author">
                  {msg.sender_name} ({msg.sender_role === 'admin' ? 'Admin' : 'Foydalanuvchi'})
                </div>
                <div>{msg.content}</div>
              </div>
            </div>
          {/each}
        </div>

        <form class="send-form" onsubmit={sendMessage}>
          <input
            class="input"
            type="text"
            placeholder="Xabaringizni yozing..."
            bind:value={textInput}
          />
          <button type="submit" class="btn btn-primary">Yuborish</button>
        </form>

        {#if user.role === 'admin'}
          <form class="admin-rec-form" onsubmit={submitRecommendation}>
            <h4>🎯 Foydalanuvchi ehtiyojini aniqlash va joy tavsiya qilish</h4>
            <div class="rec-fields">
              <input
                class="input"
                type="text"
                placeholder="Foydalanuvchi ehtiyoji (masalan: 6 kishilik, markaziy, arzon)"
                bind:value={needsSummary}
              />
              <select class="select" bind:value={recommendedPlaceId} required>
                <option value="">-- Tavsiya etiladigan joyni tanlang --</option>
                {#each places as p}
                  <option value={String(p.id)}>
                    {p.name} ({Number(p.price).toLocaleString('uz-UZ')} so'm • {p.status === 'available' ? "Bo'sh" : 'Band'})
                  </option>
                {/each}
              </select>
              <button type="submit" class="btn btn-accent">Tavsiya yuborish</button>
            </div>
            {#if statusMsg}
              <p class="status-ok">{statusMsg}</p>
            {/if}
          </form>
        {/if}
      {/if}
    </section>
  </div>
{/if}

<style>
  .empty-box {
    padding: 32px;
    text-align: center;
  }

  .chat-layout {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
    gap: 18px;
  }

  .rooms-list {
    padding: 16px;
    max-width: 300px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .room-item {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    padding: 10px 12px;
    border-radius: 12px;
    border: 1px solid var(--color-border);
    background: var(--color-surface-alt);
    color: var(--color-text);
    cursor: pointer;
  }

  .room-item.active {
    background: var(--color-primary);
    color: #fff;
  }

  .chat-main {
    padding: 18px;
    grid-column: span 2;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .chat-header h3,
  .chat-header p {
    margin: 0;
  }

  .muted {
    color: var(--color-text-muted);
    font-size: 0.88rem;
  }

  .rec-banner {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    flex-wrap: wrap;
    padding: 14px;
    border-radius: 14px;
    background: var(--color-surface-alt);
    border: 1px solid var(--color-border);
  }

  .rec-banner h4,
  .rec-banner p {
    margin: 4px 0;
  }

  .messages-box {
    max-height: 360px;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 12px;
    background: var(--color-bg);
    border-radius: 14px;
    border: 1px solid var(--color-border);
  }

  .msg-row {
    display: flex;
  }

  .msg-row.mine {
    justify-content: flex-end;
  }

  .msg-bubble {
    max-width: 75%;
    padding: 10px 14px;
    border-radius: 14px;
    background: var(--color-surface);
    border: 1px solid var(--color-border);
  }

  .msg-row.mine .msg-bubble {
    background: var(--color-primary);
    color: #ffffff;
    border-color: transparent;
  }

  .msg-author {
    font-size: 0.74rem;
    opacity: 0.8;
    margin-bottom: 4px;
    font-weight: 700;
  }

  .send-form {
    display: flex;
    gap: 10px;
  }

  .admin-rec-form {
    padding: 14px;
    border-radius: 14px;
    background: var(--color-surface-alt);
    border: 1px dashed var(--color-primary);
  }

  .admin-rec-form h4 {
    margin: 0 0 10px;
  }

  .rec-fields {
    display: grid;
    grid-template-columns: 1fr 1fr auto;
    gap: 10px;
  }

  .status-ok {
    margin: 8px 0 0;
    color: #166534;
    font-weight: 600;
  }

  @media (max-width: 720px) {
    .chat-main {
      grid-column: span 1;
    }
    .rec-fields {
      grid-template-columns: 1fr;
    }
  }
</style>
