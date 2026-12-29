// linkdump.js — WEB-3 (the Quick Notebook Expansion pack): the Link Dump's client
// controller. The section renders server-side inside the dashboard's #notebook
// fragment (below the sticky carousel, SPEC §3's fixed order); this controller owns
// every behavior:
//   · CAPTURE (SPEC §6.3): Enter-to-save (the optional Save button is the companion).
//     WEB-8 (the owner's #12): EVERY URL SHAPE WITH A DOMAIN captures — a scheme-less
//     paste (google.com · www.google.com · sub.domain.co.ir) gets https:// prepended
//     client-side (the route re-runs the same law; a javascript:/data: URL still dies
//     inline, never at the server). WEB-8 (the owner's #13): the capture is
//     OPTIMISTIC — the row lands at the TOP the instant Enter is pressed (the server
//     round-trip reconciles in the background; a 400 rolls the row back + speaks the
//     inline notice); the input clears ONLY on a valid capture.
//     WEB-8 (the owner's ask): an optional NOTE rides the capture ([link] [note] [+]) —
//     "why I saved this", rendered under the URL, carried through Undo + Clear-all.
//   · DELETE + UNDO (SPEC §6.6): the sticky-delete toast pattern — the row leaves
//     immediately, the toast carries Undo, and Undo re-POSTs the SAME id (identity
//     + ordering preserved by construction: the id and created_at never change).
//   · CLEAR ALL + UNDO (SPEC §6.6): the whole visible collection leaves, the toast's
//     Undo re-POSTs every row with its own id + created_at + note (exact collection,
//     exact order). NOT hiding (the rows are really gone until Undo).
//   · VISIBILITY (WEB-6): the eye toggle is RETIRED — the UNIFIED Quick Notebook
//     settings modal owns the section's visibility now (notebook-settings.js: the
//     Read-later toggle PATCHes link_dump_visible + hides the section in place).
//   · OFFLINE (SPEC §6.7): every write that cannot reach the server falls to the
//     shared queue (queue.js's 'linkdump' per-row ops — the whole-object model
//     where it fits, per-row ops otherwise): add {id,url,note,created_at} / del {id} /
//     clear {restore:[...]}. The CLIENT-generated uuid is the row's identity on
//     both sides, so undo + sync never duplicate.
// WEB-3 renders the URL/domain fallback preview ONLY — no remote fetches (WEB-4
// owns rich metadata + SSRF).
;(() => {
  const _t = (k, f) => (window.hibanaI18n && window.hibanaI18n.t(k)) || f
  const $ = (sel, root) => (root || document).querySelector(sel)
  const $$ = (sel, root) => Array.from((root || document).querySelectorAll(sel))

  let lastStamp = 0 // the monotonic capture clock — same-millisecond captures must NEVER tie

  /** A distinct, monotonically increasing capture moment. Two captures inside one
   *  millisecond would tie on created_at and the collection's order would fall to
   *  physical insert order — which a Clear All + Undo ROUND TRIP INVERTS (the
   *  restore re-inserts newest-first, so the fresh rowids flip the tiebreak; the
   *  LD-5 e2e's own find). A +1ms nudge keeps every stamp unique and the order a
   *  property of the DATA (SPEC §6.6's exact-ordering law holds across the round
   *  trip by construction). */
  function nextStamp() {
    const now = Date.now()
    const t = now > lastStamp ? now : lastStamp + 1
    lastStamp = t
    return new Date(t).toISOString()
  }

  /** WEB-8 (the owner's #12): the capture's own URL law — a scheme-less paste gets
   *  https:// prepended, the hostname must be a real domain (the route re-runs the
   *  exact same law; the belt stays for offline + the server's answer).
   *  Returns the normalized URL or null. */
  const DOMAIN_SHAPE = /^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*\.[a-z]{2,}$/i
  const normalizeUrl = (raw) => {
    let u = String(raw || '').trim()
    if (!u || u.length > 2000) return null
    if (!/^[a-z][a-z0-9+.-]*:/i.test(u)) u = 'https://' + u
    try {
      const p = new URL(u)
      if (p.protocol !== 'http:' && p.protocol !== 'https:') return null
      if (!p.hostname || !DOMAIN_SHAPE.test(p.hostname)) return null
      return u
    } catch {
      return null
    }
  }

  function showErr(input, errEl, msg) {
    if (errEl) { errEl.textContent = msg; errEl.hidden = false }
    if (input) input.setAttribute('aria-invalid', 'true')
  }
  function clearErr(input, errEl) {
    if (errEl) { errEl.textContent = ''; errEl.hidden = true }
    if (input) input.removeAttribute('aria-invalid')
  }

  /** The offline path: queue.js's per-row op. The uuid identity is generated HERE
   *  (offline-born rows carry their own id — rule 2's offline-creatable class), so
   *  a later undo/delete targets the SAME row the server will hold. */
  function enqueue(kind, data) {
    try {
      if (window.hibanaQueue && typeof window.hibanaQueue.enqueue === 'function') {
        window.hibanaQueue.enqueue({ kind, data })
      }
    } catch { /* queue unavailable — the write is lost to this session only */ }
  }

  /** Paint a link row client-side (the immediate landing at the top). Mirrors
   *  linkRowHtml's shape (linkdump-helpers.ts) — the server's next re-render
   *  replaces it with the canonical bytes. WEB-8: the NOTE rides the row (its own
   *  quiet line + the data-ld-note attr the undo paths read back). */
  function makeRow(link) {
    const li = document.createElement('li')
    li.className = 'ld-row' // client rows land at the TOP — never past the fold cap
    li.id = 'ld-' + link.id
    li.setAttribute('data-ld-row', link.id)
    const note = typeof link.note === 'string' && link.note.trim() ? link.note.trim() : ''
    if (note) li.setAttribute('data-ld-note', note)
    const label = link.domain || link.url
    const a = document.createElement('a')
    a.className = 'ld-link'
    a.href = link.url
    a.target = '_blank'
    a.rel = 'noopener noreferrer'
    // WEB-9: the first line is a flex row — the domain + the quiet DATE at the
    // inline end (data-nb-short lets nb-dates.js re-render it in the user's
    // chosen calendar; the local text is the Gregorian/locale fallback).
    const line1 = document.createElement('span')
    line1.className = 'ld-line1'
    const dom = document.createElement('span')
    dom.className = 'ld-domain'
    dom.dir = 'ltr'
    dom.textContent = label
    const date = document.createElement('span')
    date.className = 'ld-date small muted'
    date.dir = 'ltr'
    if (link.created_at) {
      date.setAttribute('data-nb-short', link.created_at)
      const f = window.hibanaI18n && typeof window.hibanaI18n.fmtShortDay === 'function' ? window.hibanaI18n.fmtShortDay(link.created_at) : null
      date.textContent = f || new Date(link.created_at).toLocaleDateString(document.documentElement.lang === 'fa' ? 'fa-IR' : 'en-GB', { day: 'numeric', month: 'short' })
    }
    line1.append(dom, date)
    const url = document.createElement('span')
    url.className = 'ld-url small muted'
    url.dir = 'ltr'
    // WEB-11 (#8): the hyperlink glyph rides ahead of the address (the server row's
    // own shape — linkdump-helpers.ts writes the same markup).
    url.innerHTML = '<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M10 14a5 5 0 0 0 7 0l3-3a5 5 0 0 0-7-7l-1.2 1.2"/><path d="M14 10a5 5 0 0 0-7 0l-3 3a5 5 0 0 0 7 7l1.2-1.2"/></svg>'
    const urlTxt = document.createElement('span')
    urlTxt.className = 'ld-url-txt'
    urlTxt.textContent = link.url
    url.appendChild(urlTxt)
    a.append(line1, url)
    if (note) {
      const n = document.createElement('span')
      n.className = 'ld-note'
      n.dir = 'auto'
      n.textContent = note
      a.appendChild(n)
    }
    const del = document.createElement('button')
    del.type = 'button'
    del.className = 'ghost danger icon-btn ld-del'
    del.setAttribute('data-ld-del', link.id)
    del.setAttribute('aria-label', _t('ld.delete', 'Delete'))
    del.setAttribute('title', _t('ld.delete', 'Delete'))
    del.textContent = '✕'
    li.append(a, del)
    return li
  }

  function syncEmptyState(rowsEl) {
    if (!rowsEl) return
    let empty = rowsEl.querySelector('.ld-empty')
    if (rowsEl.querySelectorAll('.ld-row').length === 0) {
      if (!empty) {
        empty = document.createElement('li')
        empty.className = 'ld-empty small muted'
        empty.textContent = _t('ld.empty', 'Nothing saved yet — paste a link above.')
        rowsEl.appendChild(empty)
      }
    } else if (empty) empty.remove()
    const clearBtn = $('[data-ld-clear]')
    if (clearBtn) clearBtn.disabled = rowsEl.querySelectorAll('.ld-row').length === 0
    syncFold()
  }

  /** WEB-6 (the owner's order): the see-more fold — rows past the FOLD_CAP sit
   *  hidden until the button unfolds the list. A capture only EVER grows the
   *  collection, so a new row at the TOP pushes the tail down — the fold count
   *  and the overlay re-sync on every mutation (syncFold). */
  const FOLD_CAP = 5
  function syncFold() {
    const wrap = $('[data-ld-rows-wrap]')
    if (!wrap) return
    const rowsEl = $('[data-ld-rows]', wrap)
    if (!rowsEl) return
    const rows = $$('.ld-row', rowsEl)
    const extra = Math.max(0, rows.length - FOLD_CAP)
    if (extra === 0) {
      wrap.removeAttribute('data-ld-has-fold')
      wrap.removeAttribute('data-ld-open')
      const ov = wrap.querySelector('.ld-fold-overlay'); if (ov) ov.remove()
      const btn = wrap.querySelector('[data-ld-see-more]'); if (btn) btn.remove()
      return
    }
    if (wrap.getAttribute('data-ld-has-fold') !== '1') wrap.setAttribute('data-ld-has-fold', '1')
    // The server's initial render marks the tail; after a client mutation re-mark
    // by POSITION (the first FOLD_CAP visible rows, the rest folded).
    rows.forEach((r, i) => r.classList.toggle('is-folded', i >= FOLD_CAP && wrap.getAttribute('data-ld-open') !== '1'))
    if (wrap.getAttribute('data-ld-open') === '1') return // already unfolded — nothing hidden
    let btn = wrap.querySelector('[data-ld-see-more]')
    if (!btn) {
      const ov = document.createElement('div')
      ov.className = 'ld-fold-overlay'
      wrap.appendChild(ov)
      btn = document.createElement('button')
      btn.type = 'button'
      btn.className = 'ghost small ld-see-more'
      btn.setAttribute('data-ld-see-more', '')
      wrap.appendChild(btn)
    }
    // IDEMPOTENT: the label writes only when it changes (bind() runs on every
    // mutation — a redundant textContent write re-fires the observer forever).
    const label = _t('ld.seeMore', 'See more') + ' (' + extra + ')'
    if (btn.textContent !== label) btn.textContent = label
  }

  function insertRow(link) {
    const rowsEl = $('[data-ld-rows]')
    if (!rowsEl) return
    const existing = rowsEl.querySelector(`[data-ld-row="${link.id}"]`)
    if (existing) return // never duplicate (the undo race's belt)
    const empty = rowsEl.querySelector('.ld-empty')
    if (empty) empty.remove()
    rowsEl.insertBefore(makeRow(link), rowsEl.firstChild) // newest first — the top
    syncEmptyState(rowsEl)
  }

  function removeRow(id) {
    const row = $(`[data-ld-row="${id}"]`)
    if (row) row.remove()
    syncEmptyState($('[data-ld-rows]'))
  }

  /** Capture — SPEC §6.3's whole law in one function. WEB-8: OPTIMISTIC — the row
   *  lands the instant the capture is valid (the owner's #13: the old await-the-POST
   *  felt like a delay); the server's answer reconciles the canonical row in place,
   *  a 400 rolls the optimistic row back + speaks the inline notice, a network
   *  failure keeps the row + rides the queue (never lost).
   *  NO one-in-flight guard anymore: the optimistic instant-clear IS the
   *  accidental-double-Enter guard (the input is empty the moment Enter lands, so
   *  a stray second Enter submits nothing); a FAST second link is the owner's
   *  expressed freedom (WEB-5 bug 7) and every capture mints its own uuid. */
  async function capture(input, errEl) {
    const raw = (input.value || '').trim()
    if (!raw) return
    const url = normalizeUrl(raw)
    if (!url) {
      showErr(input, errEl, _t('ld.invalidUrl', 'Enter a valid web address (https://…)'))
      input.focus()
      return
    }
    clearErr(input, errEl)
    const noteInput = $('[data-ld-note-input]')
    const note = (noteInput?.value || '').trim().slice(0, 500)
    const id = crypto.randomUUID()
    const created_at = nextStamp()
    const row = { id, url, domain: '', note: note || null, created_at }
    try { row.domain = new URL(url).hostname.toLowerCase() } catch { /* the route re-derives */ }
    const noteField = noteInput || null
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      // Offline: the op rides the queue; the row lands locally (SPEC §6.7 — the
      // identity is the client uuid, the drain POSTs the same body).
      insertRow(row)
      input.value = ''
      if (noteField) noteField.value = ''
      enqueue('linkdump_add', { id, url, note: row.note, created_at })
      return
    }
    // OPTIMISTIC: the row lands NOW; Enter's feedback is instant.
    insertRow(row)
    input.value = ''
    if (noteField) noteField.value = ''
    try {
      const res = await fetch('/api/linkdump', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id, url, note: row.note, created_at }),
      })
      if (res.status === 400) {
        // The route's wall (a shape the client check missed — an exotic edge):
        // roll the optimistic row back, restore the input, speak the notice.
        removeRow(id)
        input.value = raw
        if (noteField) noteField.value = note
        showErr(input, errEl, _t('ld.invalidUrl', 'Enter a valid web address (https://…)'))
        input.select()
        return
      }
      if (!res.ok) throw new Error('ld-capture-' + res.status)
      const body = await res.json()
      if (body && body.link) {
        // reconcile in place with the server's canonical row (same id — never a dupe)
        const existing = $(`[data-ld-row="${id}"]`)
        if (existing) existing.replaceWith(makeRow(body.link))
      }
    } catch {
      // Network failure — the outbox takes the op (never lost); the row stays.
      enqueue('linkdump_add', { id, url, note: row.note, created_at })
    }
  }

  /** Delete one + Undo (SPEC §6.6): the row leaves immediately; Undo re-POSTs the
   *  SAME id + created_at (identity + ordering preserved). WEB-8: the NOTE rides
   *  the undo body (read back from the row's own data-ld-note attr). */
  async function delOne(id) {
    const row = $(`[data-ld-row="${id}"]`)
    if (!row) return
    const link = {
      id,
      url: (row.querySelector('.ld-url') || {}).textContent || '',
      domain: (row.querySelector('.ld-domain') || {}).textContent || '',
      note: row.getAttribute('data-ld-note') || null,
      created_at: new Date().toISOString(), // the row's own moment is server-held; the undo carries a fresh stamp only if the row was mid-flight
    }
    // Read the canonical row from the server's answer for the undo body.
    removeRow(id)
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      enqueue('linkdump_del', { id })
    } else {
      try {
        const res = await fetch('/api/linkdump/' + id, { method: 'DELETE' })
        if (res.ok) {
          const body = await res.json().catch(() => null)
          if (body && body.link) { link.url = body.link.url; link.note = body.link.note ?? link.note; link.created_at = body.link.created_at }
        } else if (res.status !== 404) {
          throw new Error('ld-del-' + res.status)
        }
      } catch {
        enqueue('linkdump_del', { id })
      }
    }
    window.hibana?.toast(
      _t('ld.deleted', 'Link deleted'),
      'info',
      6000,
      [{
        label: _t('ld.undo', 'Undo'),
        onClick: () => {
          // The SAME id re-POSTs — the server answers the existing row on a replay,
          // so identity + ordering survive (never a duplicate).
          fetch('/api/linkdump', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ id: link.id, url: link.url, note: link.note, created_at: link.created_at }),
          })
            .then((r) => { if (r.ok) insertRow({ id: link.id, url: link.url, domain: link.domain, note: link.note, created_at: link.created_at }) })
            .catch(() => enqueue('linkdump_add', { id: link.id, url: link.url, note: link.note, created_at: link.created_at }))
        },
      }],
    )
  }

  /** Clear All + collection Undo (SPEC §6.6): the whole visible collection leaves;
   *  the toast's Undo re-POSTs every row with its OWN id + created_at + note. */
  async function clearAll() {
    const rowsEl = $('[data-ld-rows]')
    if (!rowsEl) return
    const rows = $$('.ld-row', rowsEl)
    if (rows.length === 0) return
    const collection = rows.map((r) => ({
      id: r.getAttribute('data-ld-row'),
      url: (r.querySelector('.ld-url') || {}).textContent || '',
      domain: (r.querySelector('.ld-domain') || {}).textContent || '',
      note: r.getAttribute('data-ld-note') || null, // WEB-8: the note rides the row
    }))
    rowsEl.innerHTML = ''
    syncEmptyState(rowsEl)
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      enqueue('linkdump_clear', {})
    } else {
      try {
        const res = await fetch('/api/linkdump/clear', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({}),
        })
        if (!res.ok) throw new Error('ld-clear-' + res.status)
        const body = await res.json().catch(() => null)
        if (body && Array.isArray(body.links) && body.links.length) {
          // The server's canonical answer (created_at + note included) feeds the undo body.
          for (let i = 0; i < collection.length; i++) {
            const srv = body.links.find((l) => l.id === collection[i].id)
            if (srv) { collection[i].created_at = srv.created_at; if (srv.note) collection[i].note = srv.note }
          }
        }
      } catch {
        enqueue('linkdump_clear', {})
      }
    }
    window.hibana?.toast(
      _t('ld.cleared', 'Read later cleared'),
      'info',
      8000,
      [{
        label: _t('ld.undo', 'Undo'),
        onClick: () => {
          fetch('/api/linkdump/clear', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ restore: collection.map((c) => ({ id: c.id, url: c.url, note: c.note, created_at: c.created_at || new Date().toISOString() })) }),
          })
            .then(async (r) => {
              if (!r.ok) throw new Error('restore failed')
              // Refetch the canonical order (the collection's exact ordering law).
              const res = await fetch('/api/linkdump', { headers: { Accept: 'application/json' } })
              if (res.ok) {
                const body = await res.json()
                const rowsEl2 = $('[data-ld-rows]')
                if (rowsEl2 && Array.isArray(body.links)) {
                  // The server answers NEWEST-FIRST; insertRow prepends, so walking
                  // that list would REVERSE the collection (LD-5's own find). Append
                  // instead: the first (newest) row is prepended into the empty list,
                  // every following row lands AFTER it — the served order is the DOM
                  // order, byte-for-byte.
                  rowsEl2.innerHTML = ''
                  let anchor = null
                  for (const l of body.links) {
                    const li = makeRow(l)
                    anchor ? rowsEl2.insertBefore(li, anchor.nextSibling) : rowsEl2.insertBefore(li, rowsEl2.firstChild)
                    anchor = li
                  }
                  syncEmptyState(rowsEl2)
                }
              }
            })
            .catch(() => {
              enqueue('linkdump_clear', { restore: collection.map((c) => ({ id: c.id, url: c.url, note: c.note, created_at: c.created_at })) })
            })
        },
      }],
    )
  }

  /** WEB-11 (#5): THE VIEW — list | grid | carousel. A localStorage preference (the
   *  notebook's own view law): the choice paints the section's data-ld-view attr +
   *  the buttons' aria-pressed, and linkdump.css re-lays the ONE rendered row shape
   *  out. Re-applied on every swap (the server always renders the list face). */
  const VIEW_KEY = 'hibana-ld-view'
  const LD_VIEWS = ['list', 'grid', 'carousel']
  function ldView() {
    try {
      const v = localStorage.getItem(VIEW_KEY)
      return LD_VIEWS.includes(v) ? v : 'list'
    } catch { return 'list' }
  }
  function applyView(view) {
    const wrap = $('[data-ld-section]')
    if (!wrap) return
    const v = LD_VIEWS.includes(view) ? view : 'list'
    // IDEMPOTENT by construction: every write below happens ONLY when the value
    // actually differs. bind() runs on every #notebook mutation (the observer), so a
    // redundant setAttribute/textContent here would mutate → re-bind → mutate → the
    // infinite observer loop that once pinned the main thread (the LD-6a e2e's own
    // find: Enter stopped answering mid-fold).
    // WEB-12 (#1): the head's own view segment is RETIRED (the owner moved the
    // setting into the unified settings modal — the buttons no longer live here,
    // notebook-settings.js paints its own segment).
    if (wrap.getAttribute('data-ld-view') !== v) wrap.setAttribute('data-ld-view', v)
    // the fold is list-only: a grid/carousel shows the whole collection
    if (v !== 'list') {
      const rowsWrap = $('[data-ld-rows-wrap]', wrap)
      if (rowsWrap) {
        if (rowsWrap.hasAttribute('data-ld-has-fold')) rowsWrap.removeAttribute('data-ld-has-fold')
        if (rowsWrap.hasAttribute('data-ld-open')) rowsWrap.removeAttribute('data-ld-open')
        const ov = rowsWrap.querySelector('.ld-fold-overlay'); if (ov) ov.remove()
        const btn = rowsWrap.querySelector('[data-ld-see-more]'); if (btn) btn.remove()
        $$('.ld-row.is-folded', rowsWrap).forEach((r) => r.classList.remove('is-folded'))
      }
    } else {
      syncFold()
    }
  }
  function setView(view) {
    try { localStorage.setItem(VIEW_KEY, view) } catch { /* private mode — the view lasts for this page */ }
    applyView(view)
  }

  function bind() {
    const form = $('[data-ld-compose]')
    if (!form) return
    // WEB-11 (#5): the stored view re-applies on every swap (the server render is
    // always the list face — the preference is the user's own).
    applyView(ldView())
    if (!form.dataset.bound) {
      form.dataset.bound = '1'
      form.addEventListener('submit', (e) => {
        e.preventDefault()
        const input = $('[data-ld-input]')
        const errEl = $('[data-ld-err]')
        if (input) void capture(input, errEl)
      })
    }
    const input = $('[data-ld-input]')
    if (input && !input.dataset.bound) {
      input.dataset.bound = '1'
      input.addEventListener('input', () => clearErr(input, $('[data-ld-err]')))
    }
    // WEB-8: the note input clears the error state too (it shares the compose row)
    const noteInput = $('[data-ld-note-input]')
    if (noteInput && !noteInput.dataset.bound) {
      noteInput.dataset.bound = '1'
      noteInput.addEventListener('input', () => clearErr($('[data-ld-input]'), $('[data-ld-err]')))
    }
    // The delegated acts (delete / clear / hide / show) ride document — the rows
    // churn constantly and the section itself is swapped by htmx.
    if (!document.body.dataset.ldBound) {
      document.body.dataset.ldBound = '1'
      document.body.addEventListener('click', (e) => {
        const del = e.target.closest('[data-ld-del]')
        if (del) { void delOne(del.getAttribute('data-ld-del')); return }
        const clear = e.target.closest('[data-ld-clear]')
        if (clear && !clear.disabled) { void clearAll(); return }
        // WEB-6: the see-more fold — one tap unfolds the whole collection.
        const more = e.target.closest('[data-ld-see-more]')
        if (more) {
          const wrap = more.closest('[data-ld-rows-wrap]')
          if (wrap) {
            wrap.setAttribute('data-ld-open', '1')
            $$('.ld-row.is-folded', wrap).forEach((r) => r.classList.remove('is-folded'))
          }
          return
        }
        // WEB-11 (#5) → WEB-12 (#1): the view buttons left this section with the
        // head segment — the setting lives in the unified settings modal now
        // (notebook-settings.js owns its segment; window.hibanaLD below is the
        // one truth for the localStorage pref + the attr apply).
      })
    }
  }

  function mount() {
    // The dashboard's #notebook arrives AFTER DOMContentLoaded through the htmx
    // swap — the late-arrival hooks first (the scratchpaper.js lesson).
    document.body.addEventListener('htmx:afterSwap', () => bind())
    const target = document.getElementById('notebook') || document.body
    new MutationObserver(() => bind()).observe(target, { childList: true, subtree: true })
    bind()
  }

  // WEB-12 (#1): the view setting's one truth for the unified settings modal
  // (the segment moved out of this section's head): get = the stored pref,
  // set = store + apply (idempotent), apply = re-lay without storing.
  window.hibanaLD = { get: ldView, set: setView, apply: applyView }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', mount, { once: true })
  else mount()
})()
