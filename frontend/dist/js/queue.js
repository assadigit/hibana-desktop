// Shared offline queue (spec §3.4 + Q5-A): Canvas + Spark quick-add + the Scratch Paper
// (WEB-2, the whole-object 'scratchpaper' op). Writes land in IndexedDB first (works
// with zero connectivity), then flush on reconnect, plus a periodic retry. The badge
// keeps you honest: "N unsynced changes" while non-empty.
//
// Items are stored with an explicit `id` keyPath so flush can delete exactly the rows it
// successfully pushed — using autoIncrement here silently broke deletion (the key is not
// part of the value), which left items queued and caused duplicate-upsert 500s.

window.hibanaQueue = (() => {
  const DB = 'hibana-queue'
  const STORE = 'pending'
  const VERSION = 2
  let db = null
  let flushing = false
  const listeners = new Set()

  // Save-status states (canvas/notebook bottom-left badge):
  //   'idle'   → “N unsynced changes” while the queue holds items, hidden when empty
  //   'saving' → spinner + “Saving…” for the whole flush request
  //   'saved'  → static “Saved” until the confirm hint times out
  //   'auth'   → “Sign in to sync” — 401/403 kept the items; the next good flush clears it
  let state = 'idle'
  let savedTimer = null
  const SAVED_HINT_MS = 2200

  function open() {
    return new Promise((resolve, reject) => {
      const req = indexedDB.open(DB, VERSION)
      req.onupgradeneeded = (ev) => {
        const d = ev.target.result
        // Fresh-start: drop any legacy (autoIncrement) store and use the id keyPath.
        if (d.objectStoreNames.contains(STORE)) d.deleteObjectStore(STORE)
        d.createObjectStore(STORE, { keyPath: 'id' })
      }
      req.onsuccess = () => { db = req.result; resolve(db) }
      req.onerror = () => reject(req.error)
    })
  }

  async function withStore(mode, fn) {
    if (!db) await open()
    return new Promise((resolve, reject) => {
      const tx = db.transaction(STORE, mode)
      const store = tx.objectStore(STORE)
      const out = fn(store)
      tx.oncomplete = () => resolve(out?.result)
      tx.onerror = () => reject(tx.error)
    })
  }

  function paintBadge(n) {
    const badge = document.querySelector('[data-syncbadge]')
    if (!badge) return
    if (state === 'saving') {
      badge.innerHTML = '<span class="sync-spin" aria-hidden="true"></span>' + (window.hibanaI18n?.t('queue.saving') || 'Saving…')
      badge.hidden = false
      return
    }
    if (state === 'saved') {
      badge.textContent = window.hibanaI18n?.t('queue.saved') || 'Saved'
      badge.hidden = false
      return
    }
    if (state === 'auth') {
      badge.textContent = window.hibanaI18n?.t('queue.auth') || 'Sign in to sync'
      badge.hidden = false
      return
    }
    badge.textContent = `${n} ${window.hibanaI18n?.t('queue.unsynced') || 'unsynced changes'}`
    badge.hidden = n === 0
  }

  function emit() {
    // P2-a F4 (Phase 2): an IndexedDB failure (private mode, quota) used to surface as
    // an unhandledrejection on every emit — the badge simply stays as-is instead.
    count()
      .then((n) => {
        paintBadge(n)
        for (const l of listeners) l(n)
      })
      .catch(() => { /* IndexedDB unavailable — badge stays as-is */ })
  }

  async function count() {
    return withStore('readonly', (s) => s.count())
  }

  async function enqueue(item) {
    // A new edit invalidates any lingering “Saved” confirmation.
    state = 'idle'
    clearTimeout(savedTimer)
    const row = { id: crypto.randomUUID(), ...item }
    mirror.set(row.id, row) // synchronous mirror for the pagehide beacon
    await withStore('readwrite', (s) => s.add(row))
    emit()
    scheduleFlush()
  }

  async function pendingItems() {
    return withStore('readonly', (s) => s.getAll())
  }

  async function remove(ids) {
    if (!ids || ids.length === 0) return
    for (const k of ids) mirror.delete(k)
    await withStore('readwrite', (s) => {
      for (const k of ids) s.delete(k)
    })
    emit()
  }

  async function flush() {
    // An in-flight flush must be waited out, not abandoned: entries enqueued mid-flush would
    // otherwise sit behind a `return false` and depend on the debounce timer alone.
    if (typeof navigator !== 'undefined' && navigator.onLine === false) return false
    while (flushing) await new Promise((r) => setTimeout(r, 150))
    flushing = true
    try {
      const items = (await pendingItems()) ?? []
      if (items.length === 0) return true
      state = 'saving' // stays up for the whole request(s) below
      paintBadge(items.length)
      // 401/403 (expired session / CSRF rejection) must NEVER drop queued work — the
      // queue's whole promise is “never lose an idea”. Keep every item, park the badge in
      // the 'auth' state, and stop this flush cycle; the periodic retry (or the next login)
      // picks the items back up and a 200 returns the badge to normal. Only genuinely
      // invalid payloads (400/404/409/422) are dropped; other 4xx (429, …) keep the
      // existing retry-later behavior.
      const authBlocked = (res) => res.status === 401 || res.status === 403
      const invalidInput = (res) => [400, 404, 409, 422].includes(res.status)
      // Server errors (500) used to retry forever — a corrupt FTS5 index caused 1836
      // failed syncs that left "45 unsynced" stuck for days. Now: a 500 increments the
      // item's retry count; after MAX_RETRIES the item is dropped (with a console warning)
      // so the badge clears + the user isn't stuck. The data stays in the user's
      // IndexedDB backup until then (sendBeacon still fires on pagehide).
      const MAX_RETRIES = 5
      // AP-34 (Phase 2): the server caps one sync POST at 500 elements. A long-offline
      // queue can exceed that (one row per edit — a layer renumber writes one row per
      // element), and the single oversized POST used to 400 and mass-drop EVERY queued
      // edit via the invalidInput rule. Chunk the flush instead.
      const SYNC_CHUNK = 400
      const canvasBatch = items.filter((i) => i.kind === 'canvas')
      for (let ci = 0; ci < canvasBatch.length; ci += SYNC_CHUNK) {
        const chunk = canvasBatch.slice(ci, ci + SYNC_CHUNK)
        const res = await fetch('/api/canvas/sync', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ elements: chunk.map((i) => i.data) }),
        })
        if (res.ok) await remove(chunk.map((i) => i.id))
        else if (authBlocked(res)) { state = 'auth'; emit(); return false }
        else if (invalidInput(res)) await remove(chunk.map((i) => i.id)) // permanently invalid — stop retrying
        else if (res.status >= 500) {
          // Server error — bump retry counts, drop items that exceeded MAX_RETRIES.
          // PERSISTENCE (AUDIT AP-1, fixed): getAll() returns structured clones, so the
          // bumped counter must be written back or it silently resets to 0 on every
          // flush — which made the MAX_RETRIES drop unreachable and left items queued
          // forever on persistent 5xx. Survivors are now re-put (and mirrored) on EVERY
          // 5xx, not just inside the drop branch.
          const drop = chunk.filter((i) => (i.retries = (i.retries || 0) + 1) >= MAX_RETRIES)
          if (drop.length > 0) {
            console.warn('[queue] dropping', drop.length, 'canvas items after', MAX_RETRIES, 'failed syncs (server error)')
            await remove(drop.map((i) => i.id))
          }
          // Re-queue the survivors with their updated retry count
          const survivors = chunk.filter((i) => !drop.includes(i))
          for (const s of survivors) {
            mirror.set(s.id, s)
            await withStore('readwrite', (store) => store.put(s))
          }
          state = 'idle'; emit(); return false
        }
        else { state = 'idle'; emit(); return false } // rate-limited / other — retry later
      }
      const projectCreates = items.filter((i) => i.kind === 'project')
      for (const item of projectCreates) {
        const res = await fetch('/api/projects', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(item.data),
        })
        if (res.ok) {
          await remove([item.id])
          window.hibana?.rail?.refresh?.() // S148: the rail's sparks/projects sections follow the (offline-queued) create
        }
        else if (authBlocked(res)) { state = 'auth'; emit(); return false } // keep the idea — re-auth and retry
        else if (invalidInput(res)) await remove([item.id]) // permanently invalid — stop retrying
        else if (res.status >= 500) {
          // AUDIT AP-1 (fixed): persist the bumped counter — same structured-clone
          // rule as the canvas batch above; without the write-back this loop never
          // reached MAX_RETRIES on the Node/self-host path either.
          item.retries = (item.retries || 0) + 1
          if (item.retries >= MAX_RETRIES) {
            console.warn('[queue] dropping project', item.id, 'after', MAX_RETRIES, 'failed syncs')
            await remove([item.id])
          } else {
            mirror.set(item.id, item)
            await withStore('readwrite', (store) => store.put(item))
          }
          state = 'idle'; emit(); return false
        }
        else { state = 'idle'; emit(); return false } // rate-limited / server error — retry later
      }
      // WEB-2 (the Scratch Paper, SPEC §4.6): the offline paper op — the whole-object
      // upsert model. IndexedDB keys are random uuids (array order is not time order),
      // so several queued snapshots of ONE row can drain in any order; the NEWEST
      // snapshot is the only write that matters (its stamp wins the server's LWW
      // compare regardless), so one PUT drains the whole kind. On 200 the server's
      // current row is dispatched as 'hibana:sp-synced' so scratchpaper.js can advance
      // its honest last-updated stamp + reconcile a lost LWW race without a refetch.
      const spBatch = items.filter((i) => i.kind === 'scratchpaper')
      if (spBatch.length > 0) {
        const newest = spBatch.reduce((a, b) => (a.data.updated_at > b.data.updated_at ? a : b))
        const res = await fetch('/api/scratchpaper', {
          method: 'PUT',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(newest.data),
        })
        if (res.ok) {
          await remove(spBatch.map((i) => i.id))
          try {
            const row = await res.json()
            window.dispatchEvent(new CustomEvent('hibana:sp-synced', { detail: row }))
          } catch { /* the row is advisory — the items are already confirmed drained */ }
        }
        else if (authBlocked(res)) { state = 'auth'; emit(); return false }
        else if (invalidInput(res)) await remove(spBatch.map((i) => i.id)) // over-cap content — the text survives in localStorage, the stamp honestly never advances
        else if (res.status >= 500) {
          // Same retry law as the project arm: bump + persist the counters, drop past
          // MAX_RETRIES (the paper's text stays in localStorage + the next session's
          // boot re-enqueues from the dirty flag — never silently lost).
          for (const item of spBatch) item.retries = (item.retries || 0) + 1
          const drop = spBatch.filter((i) => i.retries >= MAX_RETRIES)
          if (drop.length > 0) {
            console.warn('[queue] dropping', drop.length, 'scratchpaper items after', MAX_RETRIES, 'failed syncs (server error)')
            await remove(drop.map((i) => i.id))
          }
          const survivors = spBatch.filter((i) => i.retries < MAX_RETRIES)
          for (const s of survivors) {
            mirror.set(s.id, s)
            await withStore('readwrite', (store) => store.put(s))
          }
          state = 'idle'; emit(); return false
        }
        else { state = 'idle'; emit(); return false } // rate-limited / other — retry later
      }
      // WEB-3 (the Link Dump, SPEC §6.7): the offline link ops — the per-row model
      // (each op is ONE row's add/delete, or one clear). The client-generated uuid
      // is the row's identity on both sides, so replays answer the existing row
      // (the route's idempotency) and an undo + a queued add can never duplicate.
      // Order matters within one drain: DELs before ADDs would resurrect — the
      // array order (the drain is sequential) is the user's real order, so they
      // ride as queued; a same-id ADD after its DEL is the undo case and the
      // INSERT answers the delete's tombstone with the same row back.
      const ldAdd = items.filter((i) => i.kind === 'linkdump_add')
      for (const item of ldAdd) {
        const res = await fetch('/api/linkdump', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(item.data),
        })
        if (res.ok) await remove([item.id])
        else if (authBlocked(res)) { state = 'auth'; emit(); return false }
        else if (invalidInput(res)) await remove([item.id]) // a scheme the client check missed — the URL stays in the row's local paint, the server never holds it
        else if (res.status >= 500) {
          item.retries = (item.retries || 0) + 1
          if (item.retries >= MAX_RETRIES) {
            console.warn('[queue] dropping linkdump add', item.id, 'after', MAX_RETRIES, 'failed syncs')
            await remove([item.id])
          } else {
            mirror.set(item.id, item)
            await withStore('readwrite', (store) => store.put(item))
          }
          state = 'idle'; emit(); return false
        }
        else { state = 'idle'; emit(); return false }
      }
      const ldDel = items.filter((i) => i.kind === 'linkdump_del')
      for (const item of ldDel) {
        // A 404 is the drain's honest end (the row is gone — a replayed delete or
        // a clear already took it); it confirms, never retries.
        const res = await fetch('/api/linkdump/' + item.data.id, { method: 'DELETE' })
        if (res.ok || res.status === 404) await remove([item.id])
        else if (authBlocked(res)) { state = 'auth'; emit(); return false }
        else if (invalidInput(res)) await remove([item.id])
        else if (res.status >= 500) {
          item.retries = (item.retries || 0) + 1
          if (item.retries >= MAX_RETRIES) {
            console.warn('[queue] dropping linkdump del', item.id, 'after', MAX_RETRIES, 'failed syncs')
            await remove([item.id])
          } else {
            mirror.set(item.id, item)
            await withStore('readwrite', (store) => store.put(item))
          }
          state = 'idle'; emit(); return false
        }
        else { state = 'idle'; emit(); return false }
      }
      const ldClear = items.filter((i) => i.kind === 'linkdump_clear')
      for (const item of ldClear) {
        const res = await fetch('/api/linkdump/clear', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(item.data || {}),
        })
        if (res.ok || res.status === 404) await remove([item.id])
        else if (authBlocked(res)) { state = 'auth'; emit(); return false }
        else if (invalidInput(res)) await remove([item.id])
        else if (res.status >= 500) {
          item.retries = (item.retries || 0) + 1
          if (item.retries >= MAX_RETRIES) {
            console.warn('[queue] dropping linkdump clear after', MAX_RETRIES, 'failed syncs')
            await remove([item.id])
          } else {
            mirror.set(item.id, item)
            await withStore('readwrite', (store) => store.put(item))
          }
          state = 'idle'; emit(); return false
        }
        else { state = 'idle'; emit(); return false }
      }
      const left = await pendingItems()
      if (left.length === 0) {
        // Server confirmed — static confirmation, then the badge goes quiet.
        state = 'saved'
        paintBadge(0)
        clearTimeout(savedTimer)
        savedTimer = setTimeout(() => {
          state = 'idle'
          emit()
        }, SAVED_HINT_MS)
      }
      return left.length === 0
    } catch (err) {
      console.warn('queue flush failed (will retry):', err)
      state = 'idle'
      emit()
      return false
    } finally {
      flushing = false
    }
  }

  let timer = null
  // Synchronous mirror of the pending queue (id → item). IndexedDB reads are async and
  // DO NOT reliably complete during pagehide — the beacon below reads this instead.
  const mirror = new Map()
  function scheduleFlush() {
    if (timer) clearTimeout(timer)
    timer = setTimeout(flush, 1500) // debounce rapid edits into one flush
  }

  if (typeof window !== 'undefined' && 'indexedDB' in window) {
    open().catch(() => {})
    window.addEventListener('online', () => scheduleFlush())
    setInterval(scheduleFlush, 15000) // periodic retry while offline
    document.addEventListener('DOMContentLoaded', emit)

    // Phase 6 (2026-09-09, item 1 — "notebook said Saved but the content vanished"):
    // leaving the page while a flush was mid-debounce aborted the POST and the queued
    // items sat in IndexedDB until some later page's 15s retry — and if that page had
    // no queue (or the tab closed) the work never landed. sendBeacon delivers the
    // pending canvas batch DURING unload (fire-and-forget, cookies included), reading
    // the synchronous mirror (an IDB read would race the teardown). The items STAY
    // queued: the sync endpoint is idempotent LWW, so the next regular flush
    // re-sending them is a harmless no-op (same updated_at → skipped).
    // ORDERING (the first version of this missed it): boards register a PRE-BEACON
    // hook (window.hibanaQueuePreBeacon) that commits any live text edits SYNCHRONOUSLY
    // (their enqueue mirrors synchronously) — the beacon listener must run it FIRST,
    // because whiteboard.js loads AFTER queue.js and would otherwise enqueue only
    // after the beacon already read an empty mirror.
    window.addEventListener('pagehide', () => {
      try {
        if (typeof window.hibanaQueuePreBeacon === 'function') window.hibanaQueuePreBeacon()
      } catch { /* a consumer error must not block the beacon */ }
      try {
        if (typeof navigator.sendBeacon !== 'function' || mirror.size === 0) return
        const canvasBatch = [...mirror.values()].filter((i) => i.kind === 'canvas')
        if (canvasBatch.length === 0) return
        // AP-34 (Phase 2): chunk the beacon like the flush — the server caps one sync at
        // 500 elements and the browser's beacon size quota silently drops oversized
        // payloads (sendBeacon returns false, which nothing checked either).
        for (let bi = 0; bi < canvasBatch.length; bi += 400) {
          const chunk = canvasBatch.slice(bi, bi + 400)
          const blob = new Blob([JSON.stringify({ elements: chunk.map((ci) => ci.data) })], { type: 'application/json' })
          navigator.sendBeacon('/api/canvas/sync', blob)
        }
      } catch { /* best effort — the queue itself survives in IndexedDB */ }
    })
  }

  return { enqueue, flush, count, get pendingCount() { return count() }, onCount: (fn) => listeners.add(fn),
    // Clear all stuck items (user-facing "clear queue" for when items are stuck due to
    // server errors that won't resolve). Drops everything from IndexedDB + the mirror.
    clearAll: async function() {
      const ids = [...mirror.keys()]
      mirror.clear()
      await withStore('readwrite', (s) => s.clear())
      state = 'idle'
      emit()
      return ids.length
    } }
})()