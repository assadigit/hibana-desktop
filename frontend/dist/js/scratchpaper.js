// scratchpaper.js — WEB-8 (the editor polish round) + WEB-9 (the owner's second
// polish round) + WEB-10 (the third polish round): the Scratch Paper's rich-text
// surface. The WEB-1/2/5/6/7
// persistence architecture is UNTOUCHED (the localStorage-first hydration, the
// ~800ms debounced PUT of the whole row through /api/scratchpaper, the LWW stamp
// + saveGen/undoGen guards, the queue fallback); what changed is the TOOLBAR +
// the editor's own laws (the owner's lists):
//   · THE STACKED PILL (WEB-8 #3): B/I/U ride ONE stack, the three list kinds
//     ride ONE stack (checklist FIRST — the default), the heading rungs ride ONE
//     stack. A stack opens a compact menu under its button. NO native <select>
//     survives in the pill (the WEB-7 #6 lesson).
//   · THE PINNED TOOLBAR GOES FLAT (WEB-9): docked = full width = ONE BUTTON PER
//     COMMAND — no stacks (the owner: "when it's full-width you dont need to
//     stack items, show them one by one"). The new settings segment (users.sp_toolbar,
//     migration 0085) docks the toolbar on every load: On selection | Always show.
//   · THE LINK EDITOR TELLS THE TRUTH (WEB-9 #7): selecting text that is ALREADY
//     a link opens the popover PRE-FILLED with its URL, the button says Update,
//     and a Remove link button unwraps it. The link button wears its pressed
//     state while the selection sits inside a link.
//   · THE STAMP SPEAKS THE USER'S CALENDAR (WEB-9 #9): fmtStamp rides i18n.js's
//     fmtDayTime (the hibana.calSys choice — Jalali/Gregorian — not just the
//     browser locale); re-painted on every hibana:i18n apply.
//   · THE SHOW-ON-SELECTION BELT (WEB-9 #10): a mouseup-driven positionToolbar
//     pass backs the selectionchange listener (engines where the event lags or
//     never fires for contenteditable still get the floating pill).
//   · THE WARM PAPER COLOR (WEB-9): 'paper' joins the palette (PAPER_COLOR_HEX's
//     warm white + blue rules via data-sp-color — scratchpaper.css owns the inks).
//   · THE BIDI-SAFE HIGHLIGHT (WEB-10 #7+#10): wrapSelectionMark no longer rides
//     Range.extractContents — a selection crossing a line break ripped PARTIAL
//     <div>s into the mark (an inline wrapping blocks: every line below re-flowed,
//     "the text moved almost one line down"), and mixed-script selections could
//     die silently in Chromium's bidi splitting ("highlighted the Farsi but unable
//     to highlight the Latin"). The new path wraps each intersecting TEXT SLICE in
//     its own mark via splitText — in-place surgery, no extraction, no reordering.
// The WEB-8 laws all stand: highlight toggles, the eraser clears EVERYTHING
// (item-precise list surgery), links open on click with title=href, the
// checkbox square-only tick, per-line direction (CSS), the full emoji pack with
// the 33-glyph fallback, and the sanitizer wall (sanitizeRich below — the saved
// row is the allowlisted innerHTML; PASTE lands as plain text).
// The ruled-paper GEOMETRY lives in scratchpaper.css + scratchpaper-helpers.ts
// (SP_TOKENS) — this file only reads the tokens it must not invent.

const SP_DEBOUNCE_MS = 800

;(() => {
  const LS_TEXT = 'hibana-scratchpaper-text'
  const LS_COLOR = 'hibana-scratchpaper-color'
  const LS_PATTERN = 'hibana-scratchpaper-pattern'
  const LS_SAVED_AT = 'hibana-scratchpaper-saved-at'
  const LS_DIRTY = 'hibana-scratchpaper-dirty'
  const LS_EDITED_AT = 'hibana-scratchpaper-edited-at'
  const PALETTE = { paper: '#FBF8F0', yellow: '#FFF59D', green: '#BBF7D0', pink: '#FBCFE8', blue: '#BFDBFE' } // WEB-9: 'paper' = the warm paper white (PAPER_COLOR_HEX's twin)
  const PATTERNS = ['lines', 'grid', 'dots']
  const _t = (k, f) => (window.hibanaI18n && window.hibanaI18n.t(k)) || f

  const $ = (sel, root) => (root || document).querySelector(sel)
  let paper = null
  let clearBtn = null
  let stamp = null
  let saveEl = null
  let saveTimer = null
  let saveGen = 0
  let undoGen = 0
  let lastEditAt = null
  let hydrated = false
  // The floating toolbar + its popovers (lazily built once, re-shown per selection;
  // all live inside .scratch-wrap so their absolute positioning shares the paper's
  // coordinate space).
  let toolbar = null
  let emojiPop = null // the fallback mini grid (only when emoji-picker.js is absent)
  let linkPop = null
  let menuPop = null // WEB-8 #3: the ONE shared stack menu (populated per stack)
  let popWrap = null
  let savedRangeForPopover = null // the paper's live selection, kept across the popover's click
  let pinned = false // WEB-7 #9: the head's tools-toggle dock state

  const lsGet = (k) => { try { return localStorage.getItem(k) } catch { return null } }
  const lsSet = (k, v) => { try { localStorage.setItem(k, v) } catch { /* storage blocked — the paper stays usable, just not persisted */ } }
  const lsDel = (k) => { try { localStorage.removeItem(k) } catch { /* same guard */ } }

  // ── THE SANITIZER (the wall — the saved row is allowlisted innerHTML) ───────
  // Walks a parsed DOM; keeps ONLY the toolbar's own vocabulary. Everything else
  // collapses to its text. WEB-8 adds the link's hover TITLE (the owner's "see the
  // URL" ask — the tooltip is the sanitizer's own derived literal, never a
  // passthrough attribute):
  //   · H2–H5 (the stacked headings) — bare, zero attributes ever;
  //   · A (the link ask) — href is RE-DERIVED through SAFE_URL (http/https/mailto
  //     only; a scheme-less input gets https:// prepended; javascript:/data:/vbscript:
  //     DIE), and target/rel/title are FORCED literals written by the sanitizer
  //     itself — a user-supplied href never round-trips, it is re-validated every
  //     save;
  //   · UL class="sp-chk" + LI class="on" (the checklist) — the ONLY two class
  //     literals the wall knows; any other class dies (exact string match).
  const RICH_ALLOW = new Set(['B', 'STRONG', 'I', 'EM', 'U', 'MARK', 'UL', 'OL', 'LI', 'BR', 'DIV', 'P', 'SPAN', 'H2', 'H3', 'H4', 'H5', 'A'])
  function safeUrl(raw) {
    let u = String(raw || '').trim()
    if (!u) return null
    if (!/^[a-z][a-z0-9+.-]*:/i.test(u)) u = 'https://' + u // scheme-less → assume the web
    try {
      const p = new URL(u)
      if (p.protocol === 'http:' || p.protocol === 'https:' || p.protocol === 'mailto:') return p.href
    } catch { /* unparseable — dies */ }
    return null
  }
  function sanitizeNode(node, out) {
    for (const child of Array.from(node.childNodes)) {
      if (child.nodeType === Node.TEXT_NODE) { out.appendChild(document.createTextNode(child.nodeValue)); continue }
      if (child.nodeType !== Node.ELEMENT_NODE) continue // comments/PIs die
      const tag = child.tagName
      if (!RICH_ALLOW.has(tag)) {
        // An unknown element collapses to its TEXT content (the words survive,
        // the markup never does) — <script>/<style> are empty by then (their
        // .textContent is dropped wholesale: scripts never carry words).
        if (tag === 'SCRIPT' || tag === 'STYLE' || tag === 'TEMPLATE' || tag === 'IFRAME' || tag === 'OBJECT' || tag === 'SVG') continue
        sanitizeNode(child, out)
        continue
      }
      const clone = document.createElement(tag)
      // the ONLY guarded attributes the wall ever writes (never passthrough):
      if (tag === 'A') {
        const href = safeUrl(child.getAttribute('href'))
        if (href) {
          clone.setAttribute('href', href)
          clone.setAttribute('target', '_blank')
          clone.setAttribute('rel', 'noopener noreferrer')
          clone.setAttribute('title', href) // WEB-8 #1: the hover tooltip IS the URL
        }
      } else if (tag === 'UL' && child.getAttribute('class') === 'sp-chk') {
        clone.setAttribute('class', 'sp-chk')
      } else if (tag === 'LI' && child.getAttribute('class') === 'on') {
        clone.setAttribute('class', 'on')
      }
      // WEB-10 (#8): the list's DIRECTION is a sanitizer-DERIVED literal (never a
      // passthrough) — an English list rides dir="ltr" (numbers LEFT with the
      // words), a Farsi list dir="rtl" (numbers RIGHT), whatever the paper's own
      // direction is. CSS unicode-bidi:plaintext cannot move a list's markers or
      // its inline-start padding (those follow the computed `direction`, which
      // only the dir attribute re-derives from content) — the owner's 2.png.
      if (tag === 'UL' || tag === 'OL') {
        const d = firstStrongDir(child.textContent || '')
        if (d) clone.setAttribute('dir', d)
      }
      sanitizeNode(child, clone) // every other attribute is simply never copied
      out.appendChild(clone)
    }
  }
  function sanitizeRich(html) {
    const parse = document.createElement('div')
    parse.innerHTML = html // parsed in a detached tree — scripts never execute here
    const out = document.createElement('div')
    sanitizeNode(parse, out)
    return out.innerHTML
  }
  // The plain-text read for the "is the paper empty" checks + the honest Clear
  // guard (a lone <br> from a blank contenteditable is NOT content).
  function textOf(el) { return (el.innerText || el.textContent || '').replace(/\u200b/g, '') }

  // ── WEB-10 (#8): THE LIST'S OWN DIRECTION ───────────────────────────────
  // A list's markers (and its inline-start padding) follow the element's
  // COMPUTED direction — inherited from the paper, so an English numbered list
  // in a Farsi paper parked its numbers on the RIGHT while the li's own
  // plaintext law pulled the words LEFT (the owner's 2.png). unicode-bidi:
  // plaintext cannot fix it (it re-resolves INLINE content, never the box's
  // direction) — only the dir attribute derives direction from content. The
  // first STRONG character of the list's text decides (the paper's own per-line
  // law, applied at the list level): Farsi/Arabic/Hebrew → rtl, Latin → ltr,
  // neutral-only → inherit (no attribute).
  function firstStrongDir(text) {
    for (const ch of String(text || '')) {
      const c = ch.codePointAt(0)
      if ((c >= 0x0590 && c <= 0x05FF) || (c >= 0x0600 && c <= 0x06FF) || (c >= 0x0700 && c <= 0x074F) || (c >= 0xFB50 && c <= 0xFDFF) || (c >= 0xFE70 && c <= 0xFEFF)) return 'rtl'
      if ((c >= 0x41 && c <= 0x5A) || (c >= 0x61 && c <= 0x7A)) return 'ltr'
    }
    return null
  }
  /** Set the derived dir on every list IN THE LIVE DOM (setAttribute — the
   *  caret + selection survive; an innerHTML rebuild would not). Runs inside
   *  afterEdit BEFORE the sanitize pass, so the saved row and the live tree
   *  agree and the sanitizer's re-derivation is a no-op (no DOM rebuild). */
  function normalizeLists() {
    if (!paper) return
    for (const list of Array.from(paper.querySelectorAll('ul, ol'))) {
      const d = firstStrongDir(list.textContent || '')
      if (d && list.getAttribute('dir') !== d) list.setAttribute('dir', d)
      else if (!d && list.hasAttribute('dir')) list.removeAttribute('dir')
    }
  }

  // ── WEB-7 (the owner's #2): EMOJI NEVER WEARS A TEXT STYLE ─────────────────
  // "emojis should not be able to pick any text styles, because they're not
  // text" — every style the toolbar applies (b/strong/i/em/u/mark) is split at
  // emoji boundaries: the words keep the wrap, every emoji run (ZWJ families and
  // variation selectors included) moves OUT to the parent, in order. Runs after
  // every styling command + the emoji insertion + the paste — never on plain
  // typing (a mid-word caret must not be disturbed).
  const EMOJI_SEQ = /\p{Extended_Pictographic}(?:[\uFE0E\uFE0F])?(?:\u200D\p{Extended_Pictographic}(?:[\uFE0E\uFE0F])?)*/gu
  function liberateEmoji() {
    if (!paper) return
    for (let pass = 0; pass < 3; pass++) {
      let touched = false
      for (const el of Array.from(paper.querySelectorAll('b, strong, i, em, u, mark'))) {
        // partition this element's OWN childNodes into ordered segments:
        // [true, emoji] / [false, words] / [null, child element — stays wrapped]
        const segs = []
        for (const n of Array.from(el.childNodes)) {
          if (n.nodeType === Node.TEXT_NODE && n.nodeValue) {
            let last = 0
            EMOJI_SEQ.lastIndex = 0
            let m
            while ((m = EMOJI_SEQ.exec(n.nodeValue))) {
              if (m.index > last) segs.push([false, n.nodeValue.slice(last, m.index)])
              segs.push([true, m[0]])
              last = m.index + m[0].length
            }
            if (last === 0) segs.push([null, n]) // no emoji — keep the node as-is
            else if (last < n.nodeValue.length) segs.push([false, n.nodeValue.slice(last)])
          } else {
            segs.push([null, n])
          }
        }
        if (!segs.some((s) => s[0] === true)) continue // no emoji inside — untouched
        const frag = document.createDocumentFragment()
        let cur = el.cloneNode(false) // the same tag, empty — the words re-wrap here
        const flush = () => { if (cur.childNodes.length) { frag.appendChild(cur); cur = el.cloneNode(false) } }
        for (const [isEmoji, val] of segs) {
          if (isEmoji === true) { flush(); frag.appendChild(document.createTextNode(val)) } // FREE
          else if (isEmoji === false) { cur.appendChild(document.createTextNode(val)) }
          else { cur.appendChild(val) }
        }
        flush()
        el.replaceWith(frag)
        touched = true
      }
      if (!touched) break // nested wraps resolved (mark-in-b etc.) or none found
    }
  }

  function fmtStamp(iso) {
    // WEB-9 (#9): the stamp speaks the USER'S calendar — i18n.js's fmtDayTime reads
    // the hibana.calSys choice (Jalali even under an English UI) and the language;
    // the local fallback below is the old locale-only behavior.
    const f = window.hibanaI18n && typeof window.hibanaI18n.fmtDayTime === 'function' ? window.hibanaI18n.fmtDayTime(iso) : null
    if (f) return f
    const lang = document.documentElement.lang === 'fa' ? 'fa-IR' : 'en-GB'
    const d = new Date(iso)
    const day = d.toLocaleDateString(lang, { weekday: 'long', day: 'numeric', month: 'short' })
    const time = d.toLocaleTimeString(lang, { hour: '2-digit', minute: '2-digit', hour12: false })
    return `${day} ${time}`
  }

  function setSaveState(state) {
    if (!saveEl) return
    saveEl.classList.toggle('is-saving', state === 'saving')
    if (state === 'saving') {
      saveEl.textContent = _t('queue.saving', 'Saving…')
      saveEl.hidden = false
    } else if (state === 'saved') {
      saveEl.textContent = _t('queue.saved', 'Saved')
      saveEl.hidden = false
    } else {
      saveEl.hidden = true
    }
  }

  function paintStamp(savedAtIso) {
    if (!stamp) return
    stamp.textContent = savedAtIso ? fmtStamp(savedAtIso) : _t('sp.notSaved', 'Not saved yet')
  }

  function applyColor(name) {
    if (!paper) return
    const n = PALETTE[name] ? name : 'yellow'
    paper.style.setProperty('--sp-paper', PALETTE[n])
    paper.setAttribute('data-sp-color', n) // WEB-9: the CSS keys the warm paper's BLUE rule ink off this attr
    lsSet(LS_COLOR, n)
    window.hibanaNotebook?.paintSwatches?.()
  }

  function applyPattern(pattern) {
    if (!paper) return
    const p = PATTERNS.includes(pattern) ? pattern : 'lines'
    paper.setAttribute('data-sp-pattern', p)
    lsSet(LS_PATTERN, p)
    window.hibanaNotebook?.paintPatterns?.()
  }

  /** Paint + mirror the SERVER's row (a clean boot's GET, a lost LWW race, or the
   *  queue's drained confirmation). */
  function adopt(row) {
    if (!paper || !row || typeof row.updated_at !== 'string') return
    paintRow(typeof row.content === 'string' ? row.content : '', row.color || 'yellow', row.pattern || 'lines')
    lsSet(LS_SAVED_AT, row.updated_at)
    lsDel(LS_DIRTY)
    lsDel(LS_EDITED_AT)
    setSaveState('saved')
    paintStamp(row.updated_at)
    syncClearDisabled()
  }

  /** The ONE paint path: sanitized content in, pattern+color applied, local mirror. */
  function paintRow(html, color, pattern) {
    paper.innerHTML = sanitizeRich(html || '')
    applyColor(color)
    applyPattern(pattern)
    lsSet(LS_TEXT, paper.innerHTML)
  }

  function confirmSave(row, localAt, html) {
    const savedAt = row && typeof row.updated_at === 'string' ? row.updated_at : localAt
    lsSet(LS_TEXT, row && typeof row.content === 'string' ? row.content : html)
    lsSet(LS_SAVED_AT, savedAt)
    lsDel(LS_DIRTY)
    lsDel(LS_EDITED_AT)
    setSaveState('saved')
    paintStamp(savedAt)
    syncClearDisabled()
  }

  function enqueueOp(data) {
    try {
      if (window.hibanaQueue && typeof window.hibanaQueue.enqueue === 'function') {
        window.hibanaQueue.enqueue({ kind: 'scratchpaper', data })
      }
    } catch { /* queue unavailable — localStorage + the dirty-flag boot re-save carry it */ }
  }

  function scheduleSave(preserveAt) {
    if (saveTimer) clearTimeout(saveTimer)
    const gen = ++saveGen
    lastEditAt = preserveAt || new Date().toISOString()
    lsSet(LS_DIRTY, '1')
    lsSet(LS_EDITED_AT, lastEditAt)
    setSaveState('saving')
    saveTimer = setTimeout(() => { void doSave(gen) }, SP_DEBOUNCE_MS)
  }

  async function doSave(gen) {
    if (!paper || gen !== saveGen) return
    const html = sanitizeRich(paper.innerHTML)
    const color = lsGet(LS_COLOR) || 'yellow'
    const pattern = lsGet(LS_PATTERN) || 'lines'
    const data = { content: html, color, pattern, updated_at: lastEditAt }
    lsSet(LS_TEXT, html)
    if (typeof navigator !== 'undefined' && navigator.onLine === false) { enqueueOp(data); return }
    try {
      const res = await fetch('/api/scratchpaper', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data),
      })
      if (!res.ok) throw new Error('sp-save-' + res.status)
      const row = await res.json()
      if (gen !== saveGen) return
      if (row && row.applied === false) { adopt(row); return }
      confirmSave(row, lastEditAt, html)
    } catch {
      enqueueOp(data)
    }
  }

  async function hydrateFromServer() {
    try {
      const res = await fetch('/api/scratchpaper', { headers: { Accept: 'application/json' } })
      if (!res.ok) return
      const row = await res.json()
      if (!row || typeof row.updated_at !== 'string') return
      if (lsGet(LS_DIRTY) === '1') return
      adopt(row)
    } catch { /* offline — localStorage stands */ }
  }

  function onSpSynced(ev) {
    const row = ev && ev.detail
    if (!paper || !row || typeof row.updated_at !== 'string') return
    if (lastEditAt && row.updated_at < lastEditAt) return
    if (row.applied === false) { adopt(row); return }
    lsSet(LS_SAVED_AT, row.updated_at)
    lsDel(LS_DIRTY)
    lsDel(LS_EDITED_AT)
    setSaveState('saved')
    paintStamp(row.updated_at)
  }

  function syncClearDisabled() {
    if (clearBtn) clearBtn.disabled = paper ? textOf(paper).trim() === '' : true
  }

  function onClear() {
    if (!paper || textOf(paper).trim() === '') return
    const before = paper.innerHTML
    const gen = ++undoGen
    paper.innerHTML = ''
    syncClearDisabled()
    scheduleSave()
    const undo = () => {
      if (gen !== undoGen || !paper) return
      paper.innerHTML = before
      syncClearDisabled()
      scheduleSave()
    }
    window.hibana?.toast(
      _t('sp.cleared', 'Scratch paper cleared'),
      'info',
      6000,
      [{ label: _t('sp.undo', 'Undo'), onClick: undo }],
    )
  }

  // ── WEB-8: THE ICON SET (one family — the app's own lucide-style strokes) ──
  // Every glyph is the same grammar as src/lib/html.ts's icon() bodies (24 box,
  // 1.8 stroke, round caps) so the pill reads as ONE designed toolbar, not a mix
  // of letter-glyphs and strokes (the owner's #7: "basic and ugly").
  const IC = {
    type: '<path d="M4 7V5h16v2"/><path d="M12 5v14"/><path d="M9 19h6"/>',
    chevron: '<path d="m6 9 6 6 6-6"/>',
    bold: '<path d="M7 4.5h6a3.5 3.5 0 0 1 0 7H7v-7Zm0 7h7a3.5 3.5 0 0 1 0 7H7v-7Z"/>',
    italic: '<path d="M10 4.5h8M6 19.5h8M14.5 4.5l-5 15"/>',
    underline: '<path d="M7 4.5v6.5a5 5 0 0 0 10 0V4.5M5.5 20.5h13"/>',
    highlighter: '<path d="m12 3.5 5 5L9 16.5H6.5L4 14l8-10.5Z"/><path d="M4.5 20.5h15"/>',
    link: '<path d="M10 14a5 5 0 0 0 7 0l3-3a5 5 0 0 0-7-7l-1.2 1.2"/><path d="M14 10a5 5 0 0 0-7 0l-3 3a5 5 0 0 0 7 7l1.2-1.2"/>',
    eraser: '<path d="M8.5 19.5H5l-2-2a1.4 1.4 0 0 1 0-2l9-9a1.4 1.4 0 0 1 2 0l6 6a1.4 1.4 0 0 1 0 2l-7 7a1.4 1.4 0 0 1-1 .4H8.5Z"/><path d="m9.5 8.5 6 6"/>',
    list: '<path d="M9 6.5h11M9 12h11M9 17.5h11"/><path d="M4 6.5h.01M4 12h.01M4 17.5h.01"/>',
    // WEB-11 (#6 — "the numbered list icon is not properly rendered"): the hand-drawn
    // 1/2/3 glyph at 0.95rem collapsed into an unreadable smudge. This is lucide's own
    // ListOrdered body (the app-wide icon grammar — the same 24-box/1.8-stroke family as
    // every other pill glyph), which stays legible at the pill's icon size.
    listOrdered: '<path d="M10 12h11"/><path d="M10 18h11"/><path d="M10 6h11"/><path d="M4 10h2"/><path d="M4 6h1v4"/><path d="M6 18H4c0-1 2-2 2-3s-1-1.5-2-1"/>',
    listChecks: '<path d="m3.5 6.5 1.6 1.6L8 5.2"/><path d="m3.5 12.5 1.6 1.6L8 11.2"/><path d="m3.5 18.5 1.6 1.6L8 17.2"/><path d="M11 6.5h9M11 12.5h9M11 18.5h9"/>',
    smile: '<circle cx="12" cy="12" r="8.5"/><path d="M8.5 14.5s1.2 1.8 3.5 1.8 3.5-1.8 3.5-1.8"/><path d="M9 9.5h.01M15 9.5h.01"/>',
  }
  const svg = (body, cls) => `<svg class="icon${cls ? ' ' + cls : ''}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${body}</svg>`

  // ── WEB-8 (#3): THE STACKED TOOLBAR ────────────────────────────────────────
  // One compact pill: [Aa▾ headings] [☑▾ lists] [smile emoji] [B▾ styles]
  // [highlighter] [link] | [eraser]. The three stacks share ONE popover element
  // (menuPop) populated on open; every member is a plain button — the pill's
  // mousedown guard (keep the selection alive) composes with them, where a native
  // <select> could never open (the WEB-7 #6 lesson: Chromium refuses the select
  // popup when mousedown is default-prevented).
  function ensureToolbar() {
    if (!toolbar && !popWrap) return
    if (toolbar) {
      // WEB-9 #10 (THE FLOATING PILL'S SWAP DEATH — the owner's "previously when
      // you select a text the floating rich editor was shown, but currently it
      // doesnt even"): an htmx morph swap of #notebook rebuilds the scratch wrap,
      // orphaning the pill AND its three popovers in the detached old tree — a
      // detached toolbar never shows again until a full reload (every sticky-note
      // create/toggle/recolor killed it). Re-home the family into the LIVE wrap on
      // every bind; the pinned pill is re-docked by the caller's applyPinned pass.
      if (popWrap) {
        if (!pinned && !popWrap.contains(toolbar)) popWrap.appendChild(toolbar)
        if (menuPop && !popWrap.contains(menuPop)) popWrap.appendChild(menuPop)
        if (emojiPop && !popWrap.contains(emojiPop)) popWrap.appendChild(emojiPop)
        if (linkPop && !popWrap.contains(linkPop)) popWrap.appendChild(linkPop)
      }
      return
    }
    toolbar = document.createElement('div')
    toolbar.className = 'sp-toolbar'
    toolbar.hidden = true
    toolbar.setAttribute('role', 'toolbar')
    toolbar.setAttribute('aria-label', _t('sp.textTools', 'Text tools'))
    const stackBtn = (cls, body, titleKey, titleFallback) => {
      const b = document.createElement('button')
      b.type = 'button'
      b.className = 'ghost icon-btn sp-tb-stack ' + cls
      b.setAttribute('aria-haspopup', 'menu')
      b.setAttribute('aria-expanded', 'false')
      b.setAttribute('aria-label', _t(titleKey, titleFallback))
      b.setAttribute('title', _t(titleKey, titleFallback))
      b.innerHTML = body
      return b
    }
    const sep = () => { const s = document.createElement('span'); s.className = 'sp-tb-sep'; return s }

    // the heading stack — the five rungs (label previews at their real sizes)
    const headBtn = stackBtn('sp-tb-head', svg(IC.type) + svg(IC.chevron, 'sp-tb-caret'), 'sp.heading', 'Heading')
    // the list stack — checklist FIRST (the owner's default)
    const listBtn = stackBtn('sp-tb-lists', svg(IC.listChecks) + svg(IC.chevron, 'sp-tb-caret'), 'sp.listTypes', 'Lists')
    // the emoji button — the full picker (the smile face)
    const emojiBtn = document.createElement('button')
    emojiBtn.type = 'button'
    emojiBtn.className = 'ghost icon-btn sp-tb-emoji'
    emojiBtn.setAttribute('aria-label', _t('sp.emoji', 'Add emoji'))
    emojiBtn.setAttribute('title', _t('sp.emoji', 'Add emoji'))
    emojiBtn.innerHTML = svg(IC.smile)
    // the style stack — B/I/U under one roof
    const styleBtn = stackBtn('sp-tb-styles', svg(IC.bold) + svg(IC.chevron, 'sp-tb-caret'), 'sp.textStyles', 'Bold, italic, underline')
    // the highlight — ONE toggle button (a highlighted selection un-highlights)
    const hiliteBtn = document.createElement('button')
    hiliteBtn.type = 'button'
    hiliteBtn.className = 'ghost icon-btn sp-tb-hilite'
    hiliteBtn.setAttribute('aria-label', _t('sp.highlight', 'Highlight'))
    hiliteBtn.setAttribute('title', _t('sp.highlight', 'Highlight'))
    hiliteBtn.innerHTML = svg(IC.highlighter)
    // the link
    const linkBtn = document.createElement('button')
    linkBtn.type = 'button'
    linkBtn.className = 'ghost icon-btn sp-tb-link'
    linkBtn.setAttribute('aria-label', _t('sp.link', 'Link'))
    linkBtn.setAttribute('title', _t('sp.link', 'Link'))
    linkBtn.innerHTML = svg(IC.link)
    // the eraser — clear EVERY formatting (the owner's #5)
    const clearBtn2 = document.createElement('button')
    clearBtn2.type = 'button'
    clearBtn2.className = 'ghost icon-btn sp-tb-clearfmt'
    clearBtn2.setAttribute('aria-label', _t('sp.clearFormat', 'Clear formatting'))
    clearBtn2.setAttribute('title', _t('sp.clearFormat', 'Clear formatting'))
    clearBtn2.innerHTML = svg(IC.eraser)

    toolbar.append(headBtn, listBtn, emojiBtn, styleBtn, hiliteBtn, linkBtn, sep(), clearBtn2)

    // ── WEB-9: the FLAT group — the docked (full-width) toolbar's one-button-per-
    // command face. Hidden while floating (CSS: .sp-toolbar:not(.is-pinned)); the
    // stacked members hide while pinned. Every button carries data-flat-cmd and
    // runs the SAME command paths the stacks' menus do.
    const flatBtn = (cmd, body, titleKey, titleFallback, val) => {
      const b = document.createElement('button')
      b.type = 'button'
      b.className = 'ghost icon-btn'
      b.setAttribute('data-flat-cmd', cmd)
      if (val) b.setAttribute('data-flat-val', val)
      b.setAttribute('aria-label', _t(titleKey, titleFallback))
      b.setAttribute('title', _t(titleKey, titleFallback))
      b.innerHTML = body
      return b
    }
    const flatSep = () => { const s = document.createElement('span'); s.className = 'sp-tb-sep'; return s }
    const headGlyph = (cls) => `<span class="sp-flat-ic ${cls}" aria-hidden="true">Aa</span>`
    const flat = document.createElement('span')
    flat.className = 'sp-tb-flat'
    flat.append(
      flatBtn('bold', svg(IC.bold), 'sp.bold', 'Bold'),
      flatBtn('italic', svg(IC.italic), 'sp.italic', 'Italic'),
      flatBtn('underline', svg(IC.underline), 'sp.underline', 'Underline'),
      flatSep(),
      flatBtn('hilite', svg(IC.highlighter), 'sp.highlight', 'Highlight'),
      flatBtn('link', svg(IC.link), 'sp.link', 'Link'),
      flatBtn('emoji', svg(IC.smile), 'sp.emoji', 'Add emoji'),
      flatSep(),
      flatBtn('formatBlock', headGlyph('is-body'), 'sp.bodyText', 'Body text', 'div'),
      flatBtn('formatBlock', headGlyph('is-h2'), 'sp.hXL', 'Very large', 'h2'),
      flatBtn('formatBlock', headGlyph('is-h3'), 'sp.hL', 'Large', 'h3'),
      flatBtn('formatBlock', headGlyph('is-h4'), 'sp.hM', 'Medium', 'h4'),
      flatBtn('formatBlock', headGlyph('is-h5'), 'sp.hS', 'Small', 'h5'),
      flatSep(),
      flatBtn('checklist', svg(IC.listChecks), 'sp.checklist', 'Checklist'),
      flatBtn('insertUnorderedList', svg(IC.list), 'sp.bullets', 'Bullet list'),
      flatBtn('insertOrderedList', svg(IC.listOrdered), 'sp.numbered', 'Numbered list'),
      flatSep(),
      flatBtn('clearfmt', svg(IC.eraser), 'sp.clearFormat', 'Clear formatting'),
    )
    // WEB-11 (#6): the eraser is the pill's ONE destructive verb — both faces (the
    // docked flat group here + the floating stack) carry the faint-red class so the
    // hint reads the same whichever toolbar the owner uses.
    toolbar.querySelector('[data-flat-cmd="clearfmt"]')?.classList.add('sp-tb-clearfmt')
    toolbar.appendChild(flat)

    toolbar.addEventListener('mousedown', (e) => e.preventDefault()) // keep the selection alive
    toolbar.addEventListener('click', (e) => {
      const b = e.target.closest('button')
      if (!b) return
      // WEB-9: the flat group's direct commands (the docked face).
      const fl = e.target.closest('[data-flat-cmd]')
      if (fl) { runFlatCmd(fl.getAttribute('data-flat-cmd'), fl.getAttribute('data-flat-val'), fl); return }
      if (b === headBtn) { toggleMenu(headBtn, HEADING_ITEMS); return }
      if (b === listBtn) { toggleMenu(listBtn, LIST_ITEMS); return }
      if (b === styleBtn) { toggleMenu(styleBtn, STYLE_ITEMS); return }
      if (b === emojiBtn) { openEmoji(emojiBtn); return }
      if (b === hiliteBtn) { toggleHighlight(); return }
      if (b === linkBtn) { toggleLinkPop(); return }
      if (b === clearBtn2) { clearFormatting(); return }
    })
    popWrap.appendChild(toolbar)

    // the shared stack menu (one element, repopulated per open)
    menuPop = document.createElement('div')
    menuPop.className = 'sp-menu'
    menuPop.hidden = true
    menuPop.setAttribute('role', 'menu')
    menuPop.addEventListener('mousedown', (e) => e.preventDefault()) // the selection stays alive
    menuPop.addEventListener('click', (e) => {
      const item = e.target.closest('[data-menu-cmd]')
      if (!item) return
      closeMenus()
      runMenuCmd(item.getAttribute('data-menu-cmd'), item.getAttribute('data-menu-val'))
    })
    menuPop.addEventListener('keydown', (e) => {
      if (e.key === 'Escape') { e.stopPropagation(); closeMenus(); menuPop?._anchor?.focus?.() }
    })
    popWrap.appendChild(menuPop)

    // the emoji fallback (the 33-glyph mini grid — only when the full picker is
    // absent; the app's pages load emoji-picker.js, so this is the belt)
    emojiPop = document.createElement('div')
    emojiPop.className = 'sp-emoji-pop'
    emojiPop.hidden = true
    emojiPop.setAttribute('role', 'menu')
    emojiPop.setAttribute('aria-label', _t('sp.emoji', 'Add emoji'))
    emojiPop.addEventListener('mousedown', (e) => e.preventDefault())
    for (const em of EMOJIS) {
      const b = document.createElement('button')
      b.type = 'button'
      b.textContent = em
      b.setAttribute('aria-label', em)
      b.addEventListener('click', () => { insertEmoji(em); emojiPop.hidden = true })
      emojiPop.appendChild(b)
    }
    popWrap.appendChild(emojiPop)

    // the LINK popover — one input + Apply + (WEB-9 #7) Remove, the same grammar
    // as the stack menus (the saved selection restored on apply, mousedown-guarded).
    // THE EDIT STATE: opening it over text that is ALREADY a link pre-fills the
    // field with that URL, the primary button says Update, and the Remove button
    // unwraps the anchor — the field tells the truth about the selection.
    linkPop = document.createElement('div')
    linkPop.className = 'sp-link-pop'
    linkPop.hidden = true
    linkPop.setAttribute('role', 'dialog')
    linkPop.setAttribute('aria-label', _t('sp.link', 'Link'))
    const linkInput = document.createElement('input')
    linkInput.type = 'text'
    linkInput.setAttribute('placeholder', _t('sp.linkUrl', 'Web address (https://…)'))
    linkInput.setAttribute('aria-label', _t('sp.linkUrl', 'Web address (https://…)'))
    linkInput.maxLength = 2048
    const linkApply = document.createElement('button')
    linkApply.type = 'button'
    linkApply.textContent = _t('sp.linkApply', 'Apply')
    const linkRemove = document.createElement('button')
    linkRemove.type = 'button'
    linkRemove.className = 'sp-link-remove'
    linkRemove.textContent = _t('sp.linkRemove', 'Remove link')
    linkRemove.hidden = true
    const applyLink = () => {
      const url = safeUrl(linkInput.value)
      linkPop.hidden = true
      if (!url) { window.hibana?.toast?.(_t('sp.linkInvalid', 'Enter a valid web address (https://…)'), 'info', 4000); return }
      restoreSavedRange()
      const sel = window.getSelection()
      const existing = selAnchorLink(sel)
      if (sel && !sel.isCollapsed && paper?.contains(sel.anchorNode)) {
        try { document.execCommand('createLink', false, url) } catch { /* fall through */ }
      } else if (existing) {
        // a collapsed caret inside a link: the words stay, the href moves
        existing.setAttribute('href', url)
      } else if (paper) {
        // collapsed caret → insert the URL itself as the link's label
        try { document.execCommand('insertHTML', false, '<a href="' + url.replace(/"/g, '%22') + '">' + url.replace(/[<>&"]/g, (c) => ({ '<': '&lt;', '>': '&gt;', '&': '&amp;', '"': '&quot;' })[c]) + '</a>') } catch { /* the words stay */ }
      }
      normalizeLinks()
      afterEdit()
    }
    const removeLink = () => {
      linkPop.hidden = true
      restoreSavedRange()
      const a = selAnchorLink(window.getSelection())
      if (a && paper?.contains(a)) { a.replaceWith(...a.childNodes); afterEdit() }
    }
    linkApply.addEventListener('click', applyLink)
    linkRemove.addEventListener('click', removeLink)
    linkInput.addEventListener('keydown', (e) => {
      if (e.key === 'Enter') { e.preventDefault(); applyLink() }
      if (e.key === 'Escape') linkPop.hidden = true
    })
    linkPop.addEventListener('mousedown', (e) => e.preventDefault()) // keep the selection alive
    linkPop.append(linkInput, linkApply, linkRemove)
    popWrap.appendChild(linkPop)
  }

  /** WEB-9 (#7): the anchor the selection sits inside (null when the selection is
   *  not on a link) — the link editor's truth source for its EDIT state. */
  function selAnchorLink(sel) {
    if (!sel || sel.rangeCount === 0 || !paper) return null
    const node = sel.anchorNode
    if (!node) return null
    const el = node.nodeType === Node.TEXT_NODE ? node.parentElement : node.nodeType === Node.ELEMENT_NODE ? node : null
    const a = el && el.closest ? el.closest('a') : null
    return a && paper.contains(a) ? a : null
  }

  /** WEB-9: the FLAT group's direct commands (the docked face) — the same paths
   *  the stacks' menus ride, one button per command. WEB-11 (#4): the clicked button
   *  rides through as the emoji picker's anchor (the docked face's emoji button is a
   *  flat command, NOT the hidden floating .sp-tb-emoji — anchoring on that hidden
   *  node measured an all-zero rect and parked the picker in the page's top-left
   *  corner, the owner's 2.png). */
  function runFlatCmd(cmd, val, anchor) {
    if (!paper) return
    if (cmd === 'checklist') { toggleChecklist(); return }
    if (cmd === 'hilite') { toggleHighlight(); return }
    if (cmd === 'link') { toggleLinkPop(); return }
    if (cmd === 'emoji') { openEmoji(anchor); return }
    if (cmd === 'clearfmt') { clearFormatting(); return }
    runCmd(cmd, val ? '<' + val + '>' : null)
  }

  // The mini-grid fallback set (the full picker carries the whole library)
  const EMOJIS = ['😀','😄','😊','🥰','😎','🤔','😴','😅','👍','🙏','👏','💪','❤️','🔥','✨','⭐','📌','💡','✅','❌','⚠️','📝','📎','🔗','📅','⏰','🎯','🚀','🌱','🍀','🌙','☀️']

  // ── the stack menus' item tables ────────────────────────────────────────────
  const HEADING_ITEMS = [
    { cmd: 'formatBlock', val: 'div', key: 'sp.bodyText', fb: 'Body text', ic: 'Aa', cls: 'is-body' },
    { cmd: 'formatBlock', val: 'h2', key: 'sp.hXL', fb: 'Very large', ic: 'Aa', cls: 'is-h2' },
    { cmd: 'formatBlock', val: 'h3', key: 'sp.hL', fb: 'Large', ic: 'Aa', cls: 'is-h3' },
    { cmd: 'formatBlock', val: 'h4', key: 'sp.hM', fb: 'Medium', ic: 'Aa', cls: 'is-h4' },
    { cmd: 'formatBlock', val: 'h5', key: 'sp.hS', fb: 'Small', ic: 'Aa', cls: 'is-h5' },
  ]
  const LIST_ITEMS = [
    { cmd: 'checklist', val: '', key: 'sp.checklist', fb: 'Checklist', ic: IC.listChecks },
    { cmd: 'insertUnorderedList', val: '', key: 'sp.bullets', fb: 'Bullet list', ic: IC.list },
    { cmd: 'insertOrderedList', val: '', key: 'sp.numbered', fb: 'Numbered list', ic: IC.listOrdered },
  ]
  const STYLE_ITEMS = [
    { cmd: 'bold', val: '', key: 'sp.bold', fb: 'Bold', ic: IC.bold },
    { cmd: 'italic', val: '', key: 'sp.italic', fb: 'Italic', ic: IC.italic },
    { cmd: 'underline', val: '', key: 'sp.underline', fb: 'Underline', ic: IC.underline },
  ]

  /** Open/close the shared stack menu under its anchor button. */
  function toggleMenu(anchor, items) {
    if (!menuPop) return
    if (!menuPop.hidden && menuPop._anchor === anchor) { closeMenus(); return }
    closeMenus()
    // the paper's live selection is kept across the menu's whole life
    const sel = window.getSelection()
    if (sel && sel.rangeCount > 0) savedRangeForPopover = sel.getRangeAt(0).cloneRange()
    menuPop.innerHTML = ''
    for (const it of items) {
      const b = document.createElement('button')
      b.type = 'button'
      b.className = 'sp-menu-item'
      b.setAttribute('role', 'menuitem')
      b.setAttribute('data-menu-cmd', it.cmd)
      if (it.val) b.setAttribute('data-menu-val', it.val)
      b.setAttribute('aria-label', _t(it.key, it.fb))
      const ic = it.cmd === 'formatBlock'
        ? `<span class="sp-menu-ic ${it.cls}" aria-hidden="true">${it.ic}</span>`
        : `<span class="sp-menu-ic" aria-hidden="true">${svg(it.ic)}</span>`
      b.innerHTML = ic + `<span class="sp-menu-tx">${_t(it.key, it.fb)}</span>`
      menuPop.appendChild(b)
    }
    menuPop._anchor = anchor
    anchor.setAttribute('aria-expanded', 'true')
    menuPop.hidden = false
    // fixed coordinates under the anchor, clamped inside the viewport
    const r = anchor.getBoundingClientRect()
    const vw = document.documentElement.clientWidth
    const vh = document.documentElement.clientHeight
    menuPop.style.left = Math.max(4, Math.min(r.left, vw - menuPop.offsetWidth - 4)) + 'px'
    menuPop.style.top = Math.min(r.bottom + 6, vh - menuPop.offsetHeight - 4) + 'px'
    // THE FOCUS TIMING RACE (the probe's own find): focusing the first item fires
    // the paper's blur, and DURING that blur event document.activeElement is still
    // the body (the focus has not landed) — the guard would read "not the menu"
    // and close the menu the same instant it opened. The microtask defers the
    // focus until the blur storm of the OPEN itself has passed; the paper's blur
    // handler keys on relatedTarget (the menu button) so the menu's own focus
    // move never reads as a dismissal.
    setTimeout(() => { if (!menuPop.hidden) menuPop.querySelector('button')?.focus?.() }, 0)
  }

  function closeMenus() {
    if (!menuPop) return
    if (menuPop._anchor) menuPop._anchor.setAttribute('aria-expanded', 'false')
    menuPop._anchor = null
    menuPop.hidden = true
  }

  /** A stack menu's picked command (the saved selection restored first — the
   *  menu's own focus collapsed it). */
  function runMenuCmd(cmd, val) {
    if (!paper) return
    restoreSavedRange()
    if (cmd === 'checklist') { toggleChecklist(); return }
    runCmd(cmd, val ? '<' + val + '>' : null)
  }

  /** Restore the saved paper selection (idempotent: only when the live one left). */
  function restoreSavedRange() {
    if (!savedRangeForPopover) return
    const sel = window.getSelection()
    if (sel && (!sel.rangeCount || sel.isCollapsed || !paper?.contains(sel.anchorNode))) {
      sel?.removeAllRanges()
      sel?.addRange(savedRangeForPopover)
    }
    savedRangeForPopover = null
  }

  function runCmd(cmd, val) {
    if (!paper) return
    paper.focus()
    try {
      if (cmd === 'hiliteColor') {
        // The highlight NEVER rides execCommand — Chromium's hiliteColor wraps a
        // <span style>, and the sanitizer (rightly) strips span attributes. The
        // manual <mark> wrap IS the sanitizer's own vocabulary.
        void val
        wrapSelectionMark()
      } else {
        document.execCommand(cmd, false, val)
      }
    } catch { /* execCommand unavailable — the paper still saves the raw edit */ }
    // an inline STYLE command never wraps an emoji — the words keep the wrap,
    // every emoji run moves out (in order).
    if (cmd === 'bold' || cmd === 'italic' || cmd === 'underline' || cmd === 'hiliteColor') liberateEmoji()
    afterEdit(true) // keep=true: the selection survived the command — the pill stays for the next pick
  }

  /** WEB-10 (#7+#10): the manual <mark> wrap — BIDI-SAFE by construction.
   *  The old path (range.extractContents + one big mark) had two measured
   *  failure modes on the owner's own paper: (a) a selection crossing a line
   *  break extracted PARTIAL divs into the mark — an inline element wrapping
   *  blocks re-flowed everything below ("the text moved almost one line down");
   *  (b) mixed Farsi/Latin selections could die inside Chromium's bidi-aware
   *  extraction and the silent catch swallowed the whole highlight ("unable to
   *  highlight latin"). The new path never extracts: it walks the range's text
   *  nodes, splits each intersecting slice in place (splitText keeps every
   *  surrounding node alive — the caret, the selection, the grid), and wraps the
   *  slice in its OWN mark. Adjacent slices read as one continuous highlight;
   *  a selection crossing ten lines gets ten flat marks, never a block-wrapping
   *  one. Partially-intersecting existing marks unwrap first (marks stay flat —
   *  the toggle's fully-marked test keeps its meaning). */
  function wrapSelectionMark() {
    const sel = window.getSelection()
    if (!sel || sel.rangeCount === 0 || sel.isCollapsed) return
    const range = sel.getRangeAt(0)
    if (!paper.contains(range.commonAncestorContainer)) return
    // 1. flatten: any existing mark the selection touches unwraps now (its
    //    children MOVE — node identity survives, so the live range stays put).
    for (const m of Array.from(paper.querySelectorAll('mark'))) {
      if (range.intersectsNode(m)) m.replaceWith(...m.childNodes)
    }
    // 2. walk every text node under the common ancestor, snapshotting the
    //    intersecting slices BEFORE any split (splitText re-shapes the tree).
    //    THE TEXT-NODE COMMON ANCESTOR (the probe's find): a selection inside
    //    ONE text node has the text node ITSELF as its common ancestor, and a
    //    TreeWalker rooted there walks NOTHING (the root is never returned) —
    //    the walker must root at the text node's PARENT for that case.
    const live = sel.rangeCount ? sel.getRangeAt(0) : range
    const anc = live.commonAncestorContainer
    const root = anc.nodeType === Node.TEXT_NODE ? anc.parentNode : anc
    if (!root || !paper.contains(root)) return
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT)
    const bases = [] // (node, start, end) triples, in document order
    let n
    while ((n = walker.nextNode())) {
      if (!n.nodeValue || !live.intersectsNode(n) || !paper.contains(n)) continue
      let s = 0
      let e = n.nodeValue.length
      if (n === live.startContainer) s = live.startOffset
      if (n === live.endContainer) e = live.endOffset
      if (e > s) bases.push([n, s, e])
    }
    // 3. wrap each slice in its own mark (in-place splits, never an extraction).
    const marked = []
    for (const [node, s, e] of bases) {
      let target = node
      let len = e
      if (s > 0) { target = target.splitText(s); len -= s }
      if (len < target.nodeValue.length) target.splitText(len)
      const mark = document.createElement('mark')
      target.parentNode.insertBefore(mark, target)
      mark.appendChild(target)
      marked.push(mark)
    }
    if (!marked.length) return
    // 4. re-select the union (first mark's start → last mark's end) so the
    //    toggle state + the floating pill both read the fresh truth.
    const after = document.createRange()
    after.setStartBefore(marked[0])
    after.setEndAfter(marked[marked.length - 1])
    sel.removeAllRanges()
    sel.addRange(after)
  }

  function insertEmoji(em) {
    if (!paper) return
    restoreSavedRange() // the picker's search field took the focus — the caret returns
    paper.focus()
    try { document.execCommand('insertText', false, em) } catch { /* same guard */ }
    // an emoji inserted at a caret inside a styled run is FREE the moment it
    // lands — it never inherits the wrap around the caret.
    liberateEmoji()
    afterEdit()
  }

  // ── WEB-8 (#3): HIGHLIGHT TOGGLES — one button, both directions ─────────────
  /** A highlighted selection un-highlights; an unhighlighted one highlights. A
   *  collapsed caret unwraps the mark it sits in. */
  const EMOJI_SEQ_GLOBAL = /\p{Extended_Pictographic}(?:[\uFE0E\uFE0F])?(?:\u200D\p{Extended_Pictographic}(?:[\uFE0E\uFE0F])?)*/gu
  /** A node's WORDS: its text with emoji runs + whitespace stripped — an
   *  emoji-only node ("they're not text", the owner's #2 law) never decides
   *  whether a selection is highlighted (the freed emoji between two marked
   *  words must not read as an unhighlighted gap). */
  function wordsOfNode(n) {
    return (n.nodeValue || '').replace(EMOJI_SEQ_GLOBAL, '').replace(/\s+/g, '')
  }
  function selectionFullyMarked(range) {
    let sawText = false
    const walker = document.createTreeWalker(range.commonAncestorContainer, NodeFilter.SHOW_TEXT)
    let n
    while ((n = walker.nextNode())) {
      if (!n.nodeValue || !range.intersectsNode(n)) continue
      if (!paper.contains(n)) continue
      if (!wordsOfNode(n)) continue // emoji-only / whitespace-only — never a vote
      sawText = true
      if (!(n.parentElement && n.parentElement.closest('mark') && paper.contains(n.parentElement.closest('mark')))) return false
    }
    return sawText
  }
  function toggleHighlight() {
    if (!paper) return
    paper.focus()
    const sel = window.getSelection()
    if (!sel || sel.rangeCount === 0) return
    const range = sel.getRangeAt(0)
    if (!paper.contains(range.commonAncestorContainer)) return
    if (sel.isCollapsed || selectionFullyMarked(range)) {
      unmarkSelection() // take it off
    } else {
      wrapSelectionMark() // put it on
      liberateEmoji()
    }
    afterEdit(true)
  }

  // ── WEB-8 (#5): THE ERASER — clear EVERY formatting ────────────────────────
  /** Clear formatting, the owner's law: "clear ANY-kind of formatting". The
   *  selection's (or the caret's line's) b/i/u, marks, links, headings AND
   *  lists/checklists all go — the words always survive. Lists are cut
   *  ITEM-precisely: only the touched items leave their list, the untouched
   *  siblings keep their own shape. */
  function clearFormatting() {
    if (!paper) return
    paper.focus()
    const sel = window.getSelection()
    if (sel && sel.rangeCount > 0 && paper.contains(sel.getRangeAt(0).commonAncestorContainer)) {
      const range = sel.getRangeAt(0)
      const caretNode = sel.isCollapsed ? range.startContainer : null
      const hits = (node) => (caretNode ? (node.contains(caretNode) || node === caretNode) : range.intersectsNode(node))
      try { document.execCommand('removeFormat', false, null) } catch { /* the words stay */ }
      // marks + links unwrap (the words survive, the wrap dies)
      for (const m of Array.from(paper.querySelectorAll('mark'))) if (hits(m)) m.replaceWith(...m.childNodes)
      for (const a of Array.from(paper.querySelectorAll('a'))) if (hits(a)) a.replaceWith(...a.childNodes)
      // headings → plain divs
      for (const h of Array.from(paper.querySelectorAll('h2, h3, h4, h5'))) {
        if (!hits(h)) continue
        const div = document.createElement('div')
        while (h.firstChild) div.appendChild(h.firstChild)
        h.replaceWith(div)
      }
      // lists → plain lines (item-precise; nested lists ride their parent item)
      for (const list of Array.from(paper.querySelectorAll('ul, ol'))) {
        if (!hits(list)) continue
        unlistItems(list, hits)
      }
    }
    liberateEmoji()
    afterEdit()
  }

  /** Cut the HIT items out of a list as plain divs; the untouched runs stay
   *  list items (in one fresh list per contiguous run, the class preserved —
   *  their formatting is not the one being cleared). */
  function unlistItems(list, hits) {
    const parent = list.parentNode
    if (!parent) return
    const kids = Array.from(list.children)
    const anyHit = kids.some((k) => hits(k))
    if (!anyHit) return
    const toDiv = (li) => {
      const div = document.createElement('div')
      while (li.firstChild) div.appendChild(li.firstChild)
      return div
    }
    // partition into runs of [hit → divs] / [keep → a fresh UL/OL with the class]
    const runs = []
    for (const k of kids) {
      const kind = hits(k) ? 'out' : 'keep'
      if (runs.length && runs[runs.length - 1].kind === kind) runs[runs.length - 1].kids.push(k)
      else runs.push({ kind, kids: [k] })
    }
    if (runs.length === 1 && runs[0].kind === 'keep') return // nothing hit (a nested-list parent)
    if (runs.length === 1 && runs[0].kind === 'out') {
      // the whole list leaves
      const frag = document.createDocumentFragment()
      for (const k of runs[0].kids) frag.appendChild(k.tagName === 'LI' ? toDiv(k) : k)
      parent.insertBefore(frag, list.nextSibling)
      list.remove()
      return
    }
    // mixed: rebuild — [keep-run list] [out divs] [keep-run list] … in order
    const frag = document.createDocumentFragment()
    for (const run of runs) {
      if (run.kind === 'out') { for (const k of run.kids) frag.appendChild(k.tagName === 'LI' ? toDiv(k) : k) }
      else {
        const fresh = document.createElement(list.tagName)
        if (list.getAttribute('class') === 'sp-chk') fresh.setAttribute('class', 'sp-chk')
        for (const k of run.kids) fresh.appendChild(k)
        frag.appendChild(fresh)
      }
    }
    parent.insertBefore(frag, list.nextSibling)
    list.remove()
  }

  /** DE-HIGHLIGHT — unwrap every <mark> the selection touches (a collapsed
   *  caret unwraps the mark it sits in). */
  function unmarkSelection() {
    if (!paper) return
    const sel = window.getSelection()
    if (!sel || sel.rangeCount === 0) return
    const range = sel.getRangeAt(0)
    if (!paper.contains(range.commonAncestorContainer)) return
    if (sel.isCollapsed) {
      const host = (range.startContainer.nodeType === Node.TEXT_NODE ? range.startContainer.parentElement : range.startContainer)?.closest?.('mark')
      if (host && paper.contains(host)) host.replaceWith(...host.childNodes)
      return
    }
    for (const m of Array.from(paper.querySelectorAll('mark'))) {
      if (range.intersectsNode(m)) m.replaceWith(...m.childNodes)
    }
  }

  /** THE CHECKLIST — a three-state cycle per the caret's block: a plain
   *  paragraph → a checklist (ul.sp-chk); a bullet list → a checklist; a
   *  checklist → back to a plain bullet list (the UL button removes the list
   *  entirely — that stays its verb). A FRESH conversion never carries ticks
   *  (#4: the checkbox invariant — 'on' is written by the square click alone). */
  function toggleChecklist() {
    if (!paper) return
    paper.focus()
    const sel = window.getSelection()
    const anchor = sel && sel.rangeCount > 0 ? (sel.anchorNode.nodeType === Node.TEXT_NODE ? sel.anchorNode.parentElement : sel.anchorNode) : null
    const ul = anchor ? anchor.closest('ul') : null
    if (ul && paper.contains(ul)) {
      ul.classList.toggle('sp-chk')
      // leaving a checklist clears the tick states (a plain list has no boxes)
      if (!ul.classList.contains('sp-chk')) ul.querySelectorAll(':scope > li.on').forEach((li) => li.classList.remove('on'))
    } else {
      try { document.execCommand('insertUnorderedList', false, null) } catch { return }
      const fresh = (sel && sel.rangeCount > 0 ? (sel.anchorNode.nodeType === Node.TEXT_NODE ? sel.anchorNode.parentElement : sel.anchorNode) : null)?.closest?.('ul')
      if (fresh && paper.contains(fresh)) {
        fresh.classList.add('sp-chk')
        fresh.querySelectorAll(':scope > li.on').forEach((li) => li.classList.remove('on')) // never born ticked
      }
    }
    afterEdit(true)
  }

  /** LINKS — after any createLink/insertHTML pass, normalize what's on the
   *  paper: the href re-derived through safeUrl (the sanitizer re-derives it
   *  again on save — belt and suspenders), target/rel forced, the hover title
   *  written (the owner's "see the URL" ask). */
  function normalizeLinks() {
    if (!paper) return
    for (const a of Array.from(paper.querySelectorAll('a'))) {
      const href = safeUrl(a.getAttribute('href'))
      if (!href) { a.replaceWith(...a.childNodes); continue }
      a.setAttribute('href', href)
      a.setAttribute('target', '_blank')
      a.setAttribute('rel', 'noopener noreferrer')
      a.setAttribute('title', href)
    }
  }

  /** the link popover's open/close — anchored under the toolbar pill. WEB-9 (#7):
   *  opening over an EXISTING link pre-fills the input with its href, flips the
   *  primary button to Update, and reveals Remove — the field shows the truth. */
  function toggleLinkPop() {
    if (!linkPop) return
    if (linkPop.hidden) {
      const sel = window.getSelection()
      if (sel && sel.rangeCount > 0) savedRangeForPopover = sel.getRangeAt(0).cloneRange()
      const existing = selAnchorLink(sel)
      // the button's pressed state speaks at OPEN too (the popover may steal the
      // focus — the selectionchange painter keeps it while the popover is open)
      const lb0 = toolbar?.querySelector('.sp-tb-link')
      if (lb0) lb0.setAttribute('aria-pressed', existing ? 'true' : 'false')
      const input = linkPop.querySelector('input')
      if (input) { input.value = existing ? existing.getAttribute('href') || '' : ''; if (existing || (sel && !sel.isCollapsed)) input.focus?.() }
      const apply = linkPop.querySelector('button:not(.sp-link-remove)')
      if (apply) apply.textContent = _t(existing ? 'sp.linkUpdate' : 'sp.linkApply', existing ? 'Update' : 'Apply')
      const rm = linkPop.querySelector('.sp-link-remove')
      if (rm) rm.hidden = !existing
    }
    linkPop.hidden = !linkPop.hidden
    if (!linkPop.hidden && toolbar) {
      const tr = toolbar.getBoundingClientRect()
      const vw = document.documentElement.clientWidth
      linkPop.style.left = Math.max(4, Math.min(tr.left, vw - 420)) + 'px'
      linkPop.style.top = (tr.bottom + 6) + 'px'
      const input = linkPop.querySelector('input')
      if (input && document.activeElement !== input && savedRangeForPopover && savedRangeForPopover.collapsed === false) input.focus()
    }
  }

  /** WEB-8 (#9): the FULL emoji picker — the app's own library (every standard
   *  emoji + EN/FA search). Falls back to the mini grid when the picker script
   *  is absent (the pages load it; the belt stays).
   *  WEB-11 (#4 — the owner's "the emoji box must appear on the area of the emoji
   *  icon, currently it opens on top left corner"): the anchor is the CLICKED button
   *  (passed by the caller), never a looked-up selector — the docked toolbar's emoji
   *  button is a flat command node, and the old `toolbar.querySelector('.sp-tb-emoji')`
   *  matched only the HIDDEN floating-face button (an all-zero rect → the picker
   *  clamped to the viewport's top-left corner). The mini-grid fallback anchors the
   *  same way. */
  function openEmoji(anchor) {
    const sel = window.getSelection()
    if (sel && sel.rangeCount > 0) savedRangeForPopover = sel.getRangeAt(0).cloneRange()
    const anchorEl = anchor instanceof Element ? anchor : (toolbar?.querySelector('.sp-tb-emoji:not([hidden])') || null)
    if (window.hibanaEmojiPicker && typeof window.hibanaEmojiPicker.open === 'function') {
      window.hibanaEmojiPicker.open({
        anchor: anchorEl || undefined,
        onPick: (em) => { insertEmoji(em) },
      })
      return
    }
    if (!emojiPop) return
    emojiPop.hidden = !emojiPop.hidden
    if (!emojiPop.hidden && anchorEl) {
      const tr = anchorEl.getBoundingClientRect()
      const vw = document.documentElement.clientWidth
      emojiPop.style.left = Math.max(4, Math.min(tr.left, vw - 308)) + 'px'
      emojiPop.style.top = (tr.bottom + 6) + 'px'
    }
  }

  /** THE TOOLS TOGGLE — the head's type-glyph button docks the toolbar under
   *  the paper's head (pinned: static, always visible, never repositioned by a
   *  selection) so the tools are reachable BY CLICK, not only by selecting.
   *  WEB-9: the toggle now WRITES THE PREF TOO (users.sp_toolbar — one truth, two
   *  entry points: the settings segment and this button move the same column),
   *  and the docked face is the FLAT group (one button per command). */
  function applyPinned(on) {
    pinned = !!on
    if (!toolbar || !paper) return
    const toolsBtn = $('[data-sp-tools]')
    if (toolsBtn) toolsBtn.setAttribute('aria-pressed', pinned ? 'true' : 'false')
    if (pinned) {
      toolbar.classList.add('is-pinned')
      toolbar.hidden = false
      toolbar.style.left = ''
      toolbar.style.top = ''
      paper.parentElement.insertBefore(toolbar, paper) // docked: head row → pill → paper
    } else {
      toolbar.classList.remove('is-pinned')
      toolbar.hidden = true
      popWrap.appendChild(toolbar)
    }
  }

  /** The pref writer both entry points share: dock/undock + PATCH /api/settings
   *  + the #notebook attr (the state the next morph swap + repaint read). */
  function setToolbarPref(on) {
    applyPinned(on)
    const nb = document.getElementById('notebook')
    if (nb) nb.setAttribute('data-nb-toolbar', on ? 'always' : 'auto')
    const modal = document.querySelector('[data-nb-modal]')
    if (modal) modal.setAttribute('data-nb-state-toolbar', on ? 'always' : 'auto')
    window.hibanaNotebook?.paintSegments?.()
    fetch('/api/settings', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ sp_toolbar: on ? 'always' : 'auto' }),
    }).catch(() => { /* the local state stands; the next swap re-renders the server truth */ })
  }

  function afterEdit(keepToolbar) {
    // The lists carry their own DERIVED direction (WEB-10 #8) — set it on the
    // live DOM first (the caret survives; the sanitizer below then agrees with
    // the tree and never needs the innerHTML rebuild).
    normalizeLists()
    // Sanitize in place: strip anything the command may have smuggled in (a
    // paste-style span, an attribute), then save. The visual is unchanged for the
    // allowed vocabulary, so the caret never jumps.
    const clean = sanitizeRich(paper.innerHTML)
    if (clean !== paper.innerHTML) paper.innerHTML = clean
    undoGen++
    if (keepToolbar && toolbar && !pinned && !toolbar.hidden) positionToolbar() // re-evaluate only
    else hideToolbar()
    syncClearDisabled()
    scheduleSave()
  }

  function hideToolbar() {
    // a PINNED toolbar stays (the owner pinned it by click — a selection
    // change or blur never un-pins it; only the tools toggle does).
    if (toolbar && !pinned) toolbar.hidden = true
    if (emojiPop) emojiPop.hidden = true
    // THE STACK MENU SURVIVES when it holds the focus (the keyboard path — its
    // open focuses the first item); its own dismissal rules own it: a pick,
    // Escape, or an outside click.
    if (menuPop && !menuPop.hidden && document.activeElement && menuPop.contains(document.activeElement)) return
    closeMenus()
    // NOTE: the LINK popover is NOT here — focusing its input fires selectionchange
    // (the selection leaves the paper), which would close the popover mid-typing.
    // Its dismissal is its own: Apply, Escape, or a click outside it (mount()).
  }

  function positionToolbar() {
    if (!toolbar) return
    if (pinned) return // the docked pill ignores the selection
    const sel = window.getSelection()
    if (!sel || sel.rangeCount === 0 || sel.isCollapsed || !paper.contains(sel.anchorNode)) { hideToolbar(); return }
    const rect = sel.getRangeAt(0).getBoundingClientRect()
    if (!rect || (rect.width === 0 && rect.height === 0)) { hideToolbar(); return }
    toolbar.hidden = false
    // VIEWPORT coordinates (position:fixed): centered over the selection, clamped
    // inside the viewport — never the page's layout, never an overflow source.
    const vw = document.documentElement.clientWidth
    let left = rect.left + rect.width / 2 - toolbar.offsetWidth / 2
    left = Math.max(4, Math.min(left, vw - toolbar.offsetWidth - 4))
    toolbar.style.left = left + 'px'
    toolbar.style.top = Math.max(4, rect.top - toolbar.offsetHeight - 8) + 'px'
  }

  // ── WEB-13 (the owner's #6): THE BOUNDED PAPER ─────────────────────────────
  // "the scratch paper must have a limited text, meaning it doesnt scroll if
  // you write too much, the maximum allowed of writing text must be the
  // maximum allowed area you have no more." The AREA is the truth, never a
  // char count: a beforeinput gate probes every GROWTH edit on a hidden clone
  // of the paper (same class + attrs → same computed styles, the caret's node
  // path mirrored into the clone, the edit applied there, the clone's
  // scrollHeight measured against the fixed window). An edit that would
  // overflow is PREVENTED — typing simply STOPS at the paper's edge (the
  // caret refuses the next glyph) — and the quiet "full" hint shows.
  // Deletion ALWAYS works (the gate only ever blocks growth). PASTE trims to
  // the longest prefix that fits. The budget self-adapts: the height pref
  // (sp_height), the size rung (sp_font_size) and the script (FA glyphs are
  // wider) all change the area, and the probe measures the REAL render — no
  // per-locale char tables. The honest sync truth: a HUGE stored row (an
  // older client, or another device's taller paper) still SERVES whole — the
  // render clips it (overflow: hidden, the belt) and the gate blocks growth
  // only; the LWW record is never trimmed by the client.
  const SP_FULL_EPS = 1
  const SP_INSERT_TYPES = new Set([
    'insertText', 'insertComposition', 'insertFromPaste', 'insertReplacementText',
    'insertTranspose', 'insertParagraph', 'insertLineBreak', 'insertFromDrop',
  ])
  function paperOver() {
    if (!paper) return false
    return paper.scrollHeight > paper.clientHeight + SP_FULL_EPS
  }
  function toggleFullHint(force) {
    const hint = document.querySelector('[data-sp-full]')
    if (!hint) return
    const on = force === undefined ? paperOver() : force
    if (hint.hidden === on) hint.hidden = !on
  }
  /** The caret's node path from the paper (childIndex breadcrumbs, leaf-first). */
  function spPathTo(root, node) {
    const path = []
    let n = node
    while (n && n !== root) {
      const parent = n.parentNode
      if (!parent) return null
      const kids = Array.from(parent.childNodes)
      const idx = kids.indexOf(n)
      if (idx < 0) return null
      path.push(idx)
      n = parent
    }
    return n === root ? path : null
  }
  function spNodeAt(root, path) {
    let n = root
    for (let i = path.length - 1; i >= 0; i--) {
      const kids = n.childNodes
      const idx = path[i]
      if (idx === undefined || idx >= kids.length) return null
      n = kids[idx]
    }
    return n
  }
  /** Insert text (with \n → <br>) or a line break at (node, offset). */
  function spApplyInsert(node, offset, kind, data) {
    if (kind === 'break') {
      if (node.nodeType === Node.TEXT_NODE) {
        const after = node.splitText(offset)
        after.parentNode.insertBefore(document.createElement('br'), after)
      } else {
        node.insertBefore(document.createElement('br'), node.childNodes[offset] || null)
      }
      return
    }
    const parts = String(data ?? '').split('\n')
    parts.forEach((part, i) => {
      if (i > 0) {
        // a newline inside the payload draws a line break in the live editor
        if (node.nodeType === Node.TEXT_NODE) {
          const after = node.splitText(node.length)
          after.parentNode.insertBefore(document.createElement('br'), after)
          node = after
          offset = 0
        } else {
          const br = document.createElement('br')
          node.insertBefore(br, node.childNodes[offset] || null)
          node = br.parentNode
          offset = Array.from(node.childNodes).indexOf(br) + 1
        }
      }
      if (!part) return
      if (node.nodeType === Node.TEXT_NODE) {
        // THE ENGINE'S TRAILING-SPACE LAW (the measured find): a space landing
        // at the END of a text node becomes &nbsp; in the live editor (trailing
        // whitespace is preserved — a typed space AND the trailing run of a
        // pasted blob alike) — and an nbsp does NOT collapse at a line break,
        // so a raw-space probe under-wraps by a word and lets one line slip
        // past the gate. Mirror the engine: the part's TRAILING space run
        // probes as nbsp so the clone wraps EXACTLY like the live render.
        let payload = part
        if (offset >= node.length) payload = payload.replace(/ +$/, (m) => '\u00A0'.repeat(m.length))
        node.insertData(offset, payload)
      }
      else {
        // the same trailing-space law at the ELEMENT level (an empty paper, a
        // block's tail): a part landing as the LAST content keeps its trailing
        // run as nbsp in the live engine.
        let payload = part
        if (offset >= node.childNodes.length) payload = payload.replace(/ +$/, (m) => '\u00A0'.repeat(m.length))
        node.insertBefore(document.createTextNode(payload), node.childNodes[offset] || null)
      }
    })
  }
  /** THE PROBE: mirror the live selection into a hidden clone, apply the
   *  candidate edit there, measure. `kind` = 'text' | 'break'. A non-collapsed
   *  selection is deleted first (the honest replace semantics). */
  function spProbeFits(kind, data) {
    const sel = window.getSelection()
    if (!sel || !sel.rangeCount || !paper.contains(sel.rangeCount ? sel.getRangeAt(0).startContainer : null)) return true
    const range = sel.getRangeAt(0)
    const startPath = spPathTo(paper, range.startContainer)
    if (!startPath) return true
    const probe = paper.cloneNode(true)
    probe.style.position = 'absolute'
    probe.style.visibility = 'hidden'
    const cs = getComputedStyle(paper)
    probe.style.inlineSize = cs.width // the exact border-box width (box-sizing: border-box)
    const startNode = spNodeAt(probe, startPath)
    if (!startNode) return true
    let caretNode = startNode
    let caretOffset = range.startOffset
    if (!range.collapsed) {
      // mirror the replace: delete the selected span inside the probe
      const endPath = spPathTo(paper, range.endContainer)
      if (!endPath) return true
      const endNode = spNodeAt(probe, endPath)
      if (!endNode) return true
      try {
        const r = document.createRange()
        r.setStart(startNode, range.startOffset)
        r.setEnd(endNode, range.endOffset)
        r.deleteContents()
        if (startNode.nodeType === Node.TEXT_NODE) { caretNode = startNode; caretOffset = range.startOffset }
        else { caretNode = startNode; caretOffset = Math.min(range.startOffset, startNode.childNodes.length) }
      } catch { /* unmirrorable — let the edit through; the belt holds */ }
    }
    spApplyInsert(caretNode, caretOffset, kind, data)
    const host = paper.parentNode
    if (!host) return true
    host.appendChild(probe)
    const fits = probe.scrollHeight <= paper.clientHeight + SP_FULL_EPS
    host.removeChild(probe)
    return fits
  }
  /** The paste trim: the longest prefix (on \n boundaries first, then chars)
   *  that still fits — the honest "trimmed for the room you have". */
  function spMaxFittingPrefix(text) {
    const full = String(text ?? '')
    // pass 1: whole lines
    let acc = ''
    let lastFit = ''
    for (const line of full.split('\n')) {
      const candidate = acc ? acc + '\n' + line : line
      if (spProbeFits('text', candidate)) { lastFit = candidate; acc = candidate } else break
    }
    if (lastFit === full) return full
    // pass 2: binary-search the chars of the first unfittable line
    const rest = full.slice(lastFit.length)
    let best = lastFit
    let lo = 0
    let hi = rest.length
    while (lo <= hi) {
      const mid = (lo + hi) >> 1
      const candidate = lastFit + rest.slice(0, mid)
      if (spProbeFits('text', candidate)) { best = candidate; lo = mid + 1 } else { hi = mid - 1 }
    }
    return best
  }
  function bindAreaGate() {
    if (!paper) return
    paper.addEventListener('beforeinput', (e) => {
      if (!SP_INSERT_TYPES.has(e.inputType)) return // deletions + formatting always work
      if (paperOver()) { e.preventDefault(); toggleFullHint(true); return }
      let fits = true
      if (e.inputType === 'insertParagraph' || e.inputType === 'insertLineBreak') fits = spProbeFits('break')
      else fits = spProbeFits('text', e.data ?? (e.dataTransfer ? e.dataTransfer.getData('text/plain') : ''))
      if (!fits) { e.preventDefault(); toggleFullHint(true) }
      else toggleFullHint(false)
    })
    // the hint follows every accepted edit (a deletion un-fills the paper)
    paper.addEventListener('input', () => toggleFullHint(paperOver()))
    // a window resize / pref change (height rung, size rung) re-opens room
    if ('ResizeObserver' in window) {
      try { new ResizeObserver(() => toggleFullHint(paperOver())).observe(paper) } catch { /* belt-only */ }
    }
    // DROPS speak the paste law: words only, trimmed to the room the paper has,
    // probed through the same gate.
    paper.addEventListener('drop', (e) => {
      e.preventDefault()
      if (paperOver()) { toggleFullHint(true); return }
      let text = (e.dataTransfer || window.clipboardData)?.getData('text/plain') || ''
      if (text && !spProbeFits('text', text)) text = spMaxFittingPrefix(text)
      if (!text) return
      try { document.execCommand('insertText', false, text) } catch { /* the gate's belt holds */ }
    })
  }

  function mount() {
    document.body.addEventListener('htmx:afterSwap', () => bind(true))
    new MutationObserver(() => bind(true)).observe(document.getElementById('notebook') || document.body, { childList: true, subtree: true })
    window.addEventListener('hibana:sp-synced', onSpSynced)
    window.addEventListener('online', () => { if (lsGet(LS_DIRTY) === '1') scheduleSave() })
    // The toolbar follows the selection (document-level: the paper churns through
    // htmx swaps). The mousedown guard keeps clicks inside the paper from closing
    // then reopening the pill mid-gesture.
    document.addEventListener('selectionchange', () => {
      if (!paper) return
      const sel = window.getSelection()
      if (sel && !sel.isCollapsed && paper.contains(sel.anchorNode)) positionToolbar()
      else if (menuPop && !menuPop.hidden && document.activeElement && menuPop.contains(document.activeElement)) {
        // THE MENU HOLDS THE FOCUS (its open focuses the first item): the paper's
        // selection merely collapsed with the focus move — the saved range is kept
        // and restored on the pick, so the menu stays open until then.
      } else hideToolbar()
      // WEB-9 (#7): the link button wears its pressed state whenever the selection
      // sits inside a link — the pill itself says "this is already a link". While
      // the popover's input holds the focus (the live selection left the paper for
      // the field), the state set at OPEN stands — the popover is the truth source.
      const lb = toolbar?.querySelector('.sp-tb-link')
      if (lb) {
        if (sel && paper.contains(sel.anchorNode)) lb.setAttribute('aria-pressed', selAnchorLink(sel) ? 'true' : 'false')
        else if (!linkPop || linkPop.hidden) lb.setAttribute('aria-pressed', 'false')
      }
    })
    // the head's tools toggle pins/unpins the docked toolbar (WEB-9: it WRITES the
    // pref too — the settings segment and this button are one truth).
    document.addEventListener('click', (e) => {
      const t = e.target.closest?.('[data-sp-tools]')
      if (t) setToolbarPref(!pinned)
    })
    // the link popover + the stack menus close on an outside click (their inputs'
    // focus fires selectionchange, so the selection-driven hide path can't own it).
    document.addEventListener('mousedown', (e) => {
      if (linkPop && !linkPop.hidden && !e.target.closest?.('.sp-link-pop') && !e.target.closest?.('.sp-tb-link')) linkPop.hidden = true
      if (menuPop && !menuPop.hidden && !e.target.closest?.('.sp-menu') && !e.target.closest?.('.sp-tb-stack')) closeMenus()
    })
    // The language/calendar apply re-paints the stamp (WEB-9: the Jalali choice
    // changes its face — fmtStamp reads hibanaI18n.fmtDayTime).
    document.addEventListener('hibana:i18n', () => paintStamp(lsGet(LS_SAVED_AT)))
    bind(true)
  }

  function bind(initial) {
    const fresh = $('[data-sp-paper]')
    if (!fresh) return
    if (fresh === paper) {
      // The morph KEPT the paper node (idiomorph matches it) — but the wrap's
      // other children (the toolbar's popover family) may have been orphaned by
      // the swap anyway (WEB-9 #10's swap death). Re-home before the early return.
      ensureToolbar()
      return
    }
    paper = fresh
    popWrap = paper.closest('.scratch-wrap') || paper.parentElement // the toolbar's DOM parent (fixed-positioned — layout-free)
    clearBtn = $('[data-sp-clear]')
    stamp = $('[data-sp-updated]')
    saveEl = $('[data-sp-save]')
    // Hydrate: the localStorage mirrors paint first (the offline cache).
    paintRow(lsGet(LS_TEXT) || '', lsGet(LS_COLOR) || 'yellow', lsGet(LS_PATTERN) || 'lines')
    paintStamp(lsGet(LS_SAVED_AT))
    setSaveState('idle')
    syncClearDisabled()
    ensureToolbar()

    paper.addEventListener('input', () => { undoGen++; syncClearDisabled(); scheduleSave() })
    // PASTE AS TEXT (the sanitizer's front door): a paste is words, never markup.
    // WEB-13 (the owner's #6): a full paper accepts NO paste; a paste that
    // would overflow TRIMS to the longest prefix that fits.
    paper.addEventListener('paste', (e) => {
      e.preventDefault()
      if (paperOver()) { toggleFullHint(true); return }
      let text = (e.clipboardData || window.clipboardData)?.getData('text/plain') || ''
      if (text && !spProbeFits('text', text)) text = spMaxFittingPrefix(text)
      try { document.execCommand('insertText', false, text) } catch { paper.append(document.createTextNode(text)) }
      // a pasted emoji never inherits the wrap around the caret either.
      liberateEmoji()
      afterEdit()
    })
    // WEB-13 (the owner's #6): the area gate + the full hint + the drop law.
    bindAreaGate()
    toggleFullHint(paperOver())
    // THE CHECKBOX INVARIANT (#4): a box ticks ONLY on a click inside its own
    // square — the ::before box is 1em at the inline-start (the CSS draws it);
    // the hit zone is the box + 4px of slack, NOT the whole 26px gutter (the
    // WEB-7 zone swept text clicks into ticks). The tick state is the li's own
    // 'on' class (the sanitizer's one allowed class literal on li) — no toolbar
    // command ever writes it.
    paper.addEventListener('click', (e) => {
      const li = e.target.closest?.('ul.sp-chk > li')
      if (!li || !paper.contains(li)) return
      const cs = getComputedStyle(li)
      const box = parseFloat(cs.fontSize) || 16 // the box is 1em
      const rtl = cs.direction === 'rtl'
      const rect = li.getBoundingClientRect()
      const slack = 4
      const inSquare = rtl ? (e.clientX > rect.right - box - slack) : (e.clientX < rect.left + box + slack)
      if (inSquare) {
        e.preventDefault()
        li.classList.toggle('on')
        afterEdit()
      }
    })
    // LINKS OPEN ON CLICK (#1): a plain click on a link opens it in a new tab
    // (the hover title shows the URL — the sanitizer writes it). Drag-select
    // through the words + the keyboard still edit the label.
    paper.addEventListener('click', (e) => {
      const a = e.target.closest?.('a')
      if (!a || !paper.contains(a)) return
      const href = safeUrl(a.getAttribute('href'))
      if (href) { e.preventDefault(); window.open(href, '_blank', 'noopener') }
    })
    // Enter inside a list must NOT break out of the grid (the default div/br is
    // fine — line-height inherits); nothing else to do here, kept for clarity.
    // The blur keys on relatedTarget: the menu's own focus move (its open focuses
    // the first item) is NEVER a dismissal — the words above (the timing race).
    paper.addEventListener('blur', (e) => {
      if (menuPop && !menuPop.hidden && e.relatedTarget && menuPop.contains(e.relatedTarget)) return
      hideToolbar()
    })
    if (clearBtn && !clearBtn.dataset.bound) {
      clearBtn.dataset.bound = '1'
      clearBtn.addEventListener('click', onClear)
    }
    // a re-bound paper (an htmx morph swap) restores the pin state — and the
    // ACCOUNT pref (WEB-9: users.sp_toolbar via #notebook[data-nb-toolbar]) docks
    // the toolbar on every bind when the owner chose Always show.
    const nbWrap = paper.closest('#notebook')
    if (pinned && toolbar) applyPinned(true)
    else if (nbWrap && nbWrap.getAttribute('data-nb-toolbar') === 'always') applyPinned(true)
    // WEB-9 (#10) THE SHOW-ON-SELECTION BELT: a mouseup pass backs selectionchange —
    // engines where the event lags or never fires for a contenteditable drag still
    // get the floating pill (rAF: the selection is settled by the next frame).
    paper.addEventListener('mouseup', () => { if (!pinned) requestAnimationFrame(positionToolbar) })
    if (initial && !hydrated) {
      hydrated = true
      const pendingAt = lsGet(LS_EDITED_AT)
      if (lsGet(LS_DIRTY) === '1' && pendingAt) scheduleSave(pendingAt)
      void hydrateFromServer()
    }
  }

  // The UNIFIED settings modal (notebook-settings.js) drives the paper's
  // color + pattern through this API — the paper's own row saves them (the same
  // debounced LWW cycle as the content).
  window.hibanaScratch = {
    applyColor(name) { applyColor(name); scheduleSave() },
    applyPattern(p) { applyPattern(p); scheduleSave() },
    applyToolbarPref(mode) { setToolbarPref(mode === 'always') }, // WEB-9: the settings segment's entry point
    getColor: () => lsGet(LS_COLOR) || 'yellow',
    getPattern: () => lsGet(LS_PATTERN) || 'lines',
    isPinned: () => !!pinned,
    sanitizeRich, // exposed for the unit tests (the wall is directly testable)
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', mount, { once: true })
  else mount()
})()
