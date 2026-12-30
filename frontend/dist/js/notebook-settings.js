// notebook-settings.js — WEB-6 (the unified Quick Notebook round, the owner's
// order): the ONE settings modal for the whole module family. Everything the
// owner asked for lives here:
//   · VISIBILITY — the three module toggles (Scratch paper / Sticky notes / Read
//     later): a toggle PATCHes /api/settings immediately and applies the section's
//     hidden state CLIENT-SIDE (the section is display:none'd in place) — the
//     modal never closes, never re-renders under the cursor, and the server
//     re-render on the next swap/reload carries the same truth (the prefs ride
//     the users row — migration 0083).
//   · THE PAPER'S COLOR + PATTERN — PATCHed through the scratch paper's own row
//     (/api/scratchpaper — the same row the content saves through) via the
//     window.hibanaScratch API (scratchpaper.js); the pattern is lines | grid |
//     dots (the owner's three rulings).
//   · THE STICKY NOTES' DEFAULT COLOR — a users pref; the composer's hidden
//     color input + the modal state update WITHOUT a re-render (the NEXT note
//     create carries it through the form).
//   · WEB-8 #8 — THE WRITING FONT (Default | Handwriting): a users pref (nb_font)
//     applied LIVE through #notebook's font attr (the CSS owns the face —
//     Caveat writes the scratch paper + the sticky notes when set).
//   · WEB-8 #10 — THE STICKY TEXT SIZE (S | M | L): a users pref (sticky_font_size)
//     applied LIVE through #notebook's data-nb-sticky-size attr (the CSS scales
//     the sticky cards' text — the note bodies AND the list rows, WEB-10).
//   · WEB-10 #12 — THE WRITING FONT becomes a PICKER: Default + five faces
//     (Kalam, Patrick Hand, Indie Flower, Gloria Hallelujah, Shadows Into
//     Light), each chip previewing its own hand; the slug rides users.nb_font
//     through the same attr (the server normalizes the legacy
//     'handwriting' value to 'kalam' — the stored face never changes).
//   · WEB-12 — THE WRITING FONT becomes TWO DROPDOWNS (the owner's font pack):
//     a LATIN face + a PERSIAN face, chosen independently (migration 0088,
//     users.nb_font_latin + users.nb_font_fa). The chip row retired. The faces
//     ride #notebook[data-nb-font-latin] / [data-nb-font-fa] — attr PRESENCE is
//     the law (a 'default' pick REMOVES the attr, so the surfaces fall back to
//     the page's own stack exactly as before WEB-8).
//   · WEB-12 (#1) — THE READ LATER VIEW segment (List | Grid | Carousel) moved
//     INTO this modal from the read-later section's head ("must only be
//     accessible on the note primary setting page"). The pref stays the
//     localStorage key hibana-ld-view — linkdump.js owns the apply (one truth,
//     window.hibanaLD); the fallback writes it directly if that module is absent.
//   · WEB-10 #5 — THE WRITING WEIGHT (Regular | Bold): a users pref (nb_weight,
//     migration 0086) applied LIVE through #notebook's data-nb-weight attr
//     (600 on the scratch paper + the sticky bodies + the composer when bold).
// The modal ships hidden inside the dashboard's #notebook fragment (the last
// child); this controller binds late (the htmx swap lesson) and re-binds on
// every swap. The focus trap rides app.js's shared helper.
;(() => {
  const _t = (k, f) => (window.hibanaI18n && window.hibanaI18n.t(k)) || f
  const $ = (sel) => document.querySelector(sel)
  let releaseTrap = null
  let bound = false

  const SECTIONS = {
    scratch: () => document.getElementById('scratchpaper'),
    notes: () => document.querySelector('#notebook .sticky-notes-title') ? scopeNotes() : null,
    ld: () => document.querySelector('[data-ld-section]'),
  }
  // The Sticky notes module = the head row (the h3 + View all — WEB-7 wrapped
  // them) + the composer + the cards row (contiguous siblings inside the card)
  // — wrap-free below the head, toggle each node.
  function scopeNotes() {
    const h3 = document.querySelector('#notebook .sticky-notes-title')
    if (!h3) return null
    // WEB-7: the h3 rides the .dash-note-headrow (with View all at its inline-end)
    // — the module's first node is the HEADROW; the walk starts after it.
    const start = h3.closest('.dash-note-headrow') || h3
    const nodes = [start]
    let n = start.nextElementSibling
    while (n && !n.matches('.ld-wrap, .nb-settings-modal, [data-ld-hidden]')) {
      nodes.push(n)
      n = n.nextElementSibling
    }
    return { nodes }
  }

  function applyVisibility(kind, visible) {
    if (kind === 'notes') {
      const scoped = scopeNotes()
      if (scoped) scoped.nodes.forEach((n) => { n.hidden = !visible })
    } else {
      const el = SECTIONS[kind]?.()
      if (el) el.hidden = !visible
    }
    // The modal's own data-state mirror (the re-bind paint reads it after swaps).
    const modal = $('[data-nb-modal]')
    if (modal) {
      const key = { scratch: 'scratch', notes: 'notes', ld: 'ld' }[kind]
      modal.setAttribute('data-nb-state-' + key, visible ? '1' : '0')
    }
  }

  function patchPrefs(body) {
    return fetch('/api/settings', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    }).catch(() => {
      window.hibana?.toast(_t('nb.prefFailed', 'Could not save that — try again'), 'err')
    })
  }

  function paintToggles() {
    const modal = $('[data-nb-modal]')
    if (!modal) return
    modal.querySelectorAll('[data-nb-vis]').forEach((input) => {
      const kind = input.getAttribute('data-nb-vis')
      const state = modal.getAttribute('data-nb-state-' + kind)
      input.checked = state === '1'
    })
  }

  function paintSwatches() {
    const modal = $('[data-nb-modal]')
    const current = window.hibanaScratch?.getColor?.() || 'yellow'
    modal?.querySelectorAll('[data-nb-color-paper]').forEach((b) => {
      const on = b.getAttribute('data-nb-color-paper') === current
      b.setAttribute('aria-pressed', on ? 'true' : 'false')
      b.classList.toggle('active', on)
    })
    const sticky = modal?.getAttribute('data-nb-state-sticky-color') || 'yellow'
    modal?.querySelectorAll('[data-nb-color-sticky]').forEach((b) => {
      const on = b.getAttribute('data-nb-color-sticky') === sticky
      b.setAttribute('aria-pressed', on ? 'true' : 'false')
      b.classList.toggle('active', on)
    })
  }

  function paintPatterns() {
    const modal = $('[data-nb-modal]')
    const current = window.hibanaScratch?.getPattern?.() || 'lines'
    modal?.querySelectorAll('[data-nb-pattern]').forEach((b) => {
      const on = b.getAttribute('data-nb-pattern') === current
      b.setAttribute('aria-pressed', on ? 'true' : 'false')
    })
  }

  /** WEB-8: paint the segments from the modal's own state mirror (the server
   *  render carries the truth; a click updates both).
   *  WEB-9: the toolbar segment joins the same paint (On selection | Always show).
   *  WEB-10: the weight segment joins (Regular | Bold) — the paint is generic
   *  over the modal's data-nb-state-* mirrors.
   *  WEB-12: the font PAIR paints as two <select> values (synced ONLY when they
   *  differ — the idempotent write law) and the read-later view segment paints
   *  from the localStorage pref (the server cannot know it; list is its default). */
  function paintSegments() {
    const modal = $('[data-nb-modal]')
    if (!modal) return
    const size = modal.getAttribute('data-nb-state-sticky-size') || 'm'
    const paperSize = modal.getAttribute('data-nb-state-paper-size') || 'm'
    const toolbar = modal.getAttribute('data-nb-state-toolbar') || 'auto'
    const weight = modal.getAttribute('data-nb-state-weight') || 'regular'
    const height = modal.getAttribute('data-nb-state-sp-height') || 'm'
    // WEB-12: the two font dropdowns — value sync only on drift (a swap
    // re-renders the selects with the server's truth; a user pick already moved
    // both the attr and the state mirror).
    const latinSel = modal.querySelector('[data-nb-font-latin-select]')
    const latin = modal.getAttribute('data-nb-state-font-latin') || 'default'
    if (latinSel && latinSel.value !== latin) latinSel.value = latin
    const faSel = modal.querySelector('[data-nb-font-fa-select]')
    const fa = modal.getAttribute('data-nb-state-font-fa') || 'default'
    if (faSel && faSel.value !== fa) faSel.value = fa
    modal.querySelectorAll('[data-nb-sticky-size]').forEach((b) => {
      b.setAttribute('aria-pressed', b.getAttribute('data-nb-sticky-size') === size ? 'true' : 'false')
    })
    // WEB-13 (the owner's #1): the paper's OWN size rung (m | l | xl | xxl).
    modal.querySelectorAll('[data-nb-paper-size]').forEach((b) => {
      b.setAttribute('aria-pressed', b.getAttribute('data-nb-paper-size') === paperSize ? 'true' : 'false')
    })
    modal.querySelectorAll('[data-nb-toolbar]').forEach((b) => {
      b.setAttribute('aria-pressed', b.getAttribute('data-nb-toolbar') === toolbar ? 'true' : 'false')
    })
    modal.querySelectorAll('[data-nb-weight]').forEach((b) => {
      b.setAttribute('aria-pressed', b.getAttribute('data-nb-weight') === weight ? 'true' : 'false')
    })
    modal.querySelectorAll('[data-nb-sp-height]').forEach((b) => {
      b.setAttribute('aria-pressed', b.getAttribute('data-nb-sp-height') === height ? 'true' : 'false')
    })
    // WEB-12 (#1): the read-later view — the stored pref wins over the server's
    // default 'list' paint (idempotent: only the drifted aria flips).
    const view = window.hibanaLD?.get?.() || 'list'
    modal.querySelectorAll('[data-nb-ld-view]').forEach((b) => {
      const pressed = b.getAttribute('data-nb-ld-view') === view ? 'true' : 'false'
      if (b.getAttribute('aria-pressed') !== pressed) b.setAttribute('aria-pressed', pressed)
    })
  }

  /** WEB-13 (the font heartattack, item 4 — the fetch-ahead kick): the pack
   *  faces are LAZY (@font-face + unicode-range — nothing downloads until the
   *  glyphs are needed). The canvas menu has kicked its load since WEB-12; the
   *  modal's own flip never did — the woff2 fetch started only at paint. The
   *  kick starts it the moment the face is chosen, BEFORE the attr flip: the
   *  family rides the option's own inline style (the pack's truth — never a
   *  third dict), and the sample text spans BOTH scripts ('Ag' covers the
   *  Latin faces' range, 'ی' the Persian faces' Arabic range — the default
   *  'BESbswy' sample would load nothing for an FA-gated face). The .catch
   *  keeps a failed load from ever throwing; a late load swaps in
   *  (font-display: swap rides every face). */
  function kickFontLoad(which, slug) {
    if (!slug || slug === 'default' || !document.fonts) return
    const sel = document.querySelector(which === 'latin' ? '[data-nb-font-latin-select]' : '[data-nb-font-fa-select]')
    const opt = sel && sel.selectedOptions && sel.selectedOptions[0]
    const fam = opt && opt.style.fontFamily ? opt.style.fontFamily.split(',')[0].trim() : ''
    if (!fam) return
    document.fonts.load('400 16px ' + fam, 'Ag ی').catch(() => {})
  }

  /** WEB-12: the writing-font PAIR applies LIVE — the chosen face rides its own
   *  #notebook attr (the CSS composes the two-slot stack); a 'default' pick
   *  REMOVES the attr (presence = chosen — the pre-WEB-8 page stack returns).
   *  The PATCH rides /api/settings (users.nb_font_latin / nb_font_fa, 0088; an
   *  explicit 'default' also overrides the legacy nb_font fallback server-side). */
  function applyFontPref(which, slug) {
    kickFontLoad(which, slug)
    const attr = which === 'latin' ? 'data-nb-font-latin' : 'data-nb-font-fa'
    const stateKey = which === 'latin' ? 'data-nb-state-font-latin' : 'data-nb-state-font-fa'
    const modal = $('[data-nb-modal]')
    if (modal) modal.setAttribute(stateKey, slug)
    const notebook = document.getElementById('notebook')
    if (notebook) {
      if (slug === 'default') notebook.removeAttribute(attr)
      else notebook.setAttribute(attr, slug)
    }
    void patchPrefs(which === 'latin' ? { nb_font_latin: slug } : { nb_font_fa: slug })
  }

  /** WEB-12 (#1): the READ LATER VIEW (List | Grid | Carousel) — linkdump.js owns
   *  the pref + the apply (window.hibanaLD, one truth with its own bind/observer);
   *  the direct fallback covers a missing module (the modal still works, the
   *  section just re-lays on the next load). */
  function applyLdView(view) {
    const v = ['list', 'grid', 'carousel'].includes(view) ? view : 'list'
    if (window.hibanaLD && typeof window.hibanaLD.set === 'function') {
      window.hibanaLD.set(v)
    } else {
      try { localStorage.setItem('hibana-ld-view', v) } catch { /* private mode */ }
      const wrap = document.querySelector('[data-ld-section]')
      if (wrap && wrap.getAttribute('data-ld-view') !== v) wrap.setAttribute('data-ld-view', v)
    }
  }
  function applyStickySize(size) {
    const modal = $('[data-nb-modal]')
    if (modal) modal.setAttribute('data-nb-state-sticky-size', size)
    const notebook = document.getElementById('notebook')
    if (notebook) notebook.setAttribute('data-nb-sticky-size', size)
    void patchPrefs({ sticky_font_size: size })
  }

  /** WEB-13 (the owner's #1 — "scratch paper needs font sizing, only sticky
   *  has it"): the paper's OWN text size — the same live-attr law as the whole
   *  family: the click IS the apply (#notebook[data-nb-paper-size] is the CSS
   *  hook — scratchpaper.css scales the whole geometric system, font + pitch
   *  + calibration together, so the text stays ON the rules at every rung),
   *  the PATCH rides /api/settings (users.sp_font_size, migration 0089). */
  function applyPaperSize(size) {
    const modal = $('[data-nb-modal]')
    if (modal) modal.setAttribute('data-nb-state-paper-size', size)
    const notebook = document.getElementById('notebook')
    if (notebook) notebook.setAttribute('data-nb-paper-size', size)
    void patchPrefs({ sp_font_size: size })
  }

  /** WEB-10 #5: the writing weight (Regular | Bold) — the SAME live-attr law as
   *  the font + the size: the click IS the apply (#notebook[data-nb-weight] is
   *  the CSS hook), the PATCH rides /api/settings (users.nb_weight, 0086). */
  function applyWeightPref(weight) {
    const modal = $('[data-nb-modal]')
    if (modal) modal.setAttribute('data-nb-state-weight', weight)
    const notebook = document.getElementById('notebook')
    if (notebook) notebook.setAttribute('data-nb-weight', weight)
    void patchPrefs({ nb_weight: weight })
  }

  /** WEB-11 #3: the scratch paper's HEIGHT (Small | Normal | Tall) — the same
   *  live-attr law as the font/weight/size prefs: the click IS the apply
   *  (#notebook[data-nb-sp-height] is the CSS hook — scratchpaper.css maps
   *  s/m/l to 4/6/10 ruled rows), the PATCH rides /api/settings
   *  (users.sp_height, 0087). */
  function applyHeightPref(height) {
    const modal = $('[data-nb-modal]')
    if (modal) modal.setAttribute('data-nb-state-sp-height', height)
    const notebook = document.getElementById('notebook')
    if (notebook) notebook.setAttribute('data-nb-sp-height', height)
    void patchPrefs({ sp_height: height })
  }

  /** WEB-9: the scratch paper toolbar pref (On selection | Always show) — a users
   *  pref (sp_toolbar) whose APPLY is the dock itself: scratchpaper.js owns the
   *  DOM move + the PATCH (one truth with the head's tools toggle). */
  function applyToolbarPref(mode) {
    const modal = $('[data-nb-modal]')
    if (modal) modal.setAttribute('data-nb-state-toolbar', mode)
    const notebook = document.getElementById('notebook')
    if (notebook) notebook.setAttribute('data-nb-toolbar', mode)
    if (window.hibanaScratch && typeof window.hibanaScratch.applyToolbarPref === 'function') {
      window.hibanaScratch.applyToolbarPref(mode) // docks/undocks + PATCHes (scratchpaper.js)
    } else {
      void patchPrefs({ sp_toolbar: mode })
    }
  }

  function openModal() {
    const modal = $('[data-nb-modal]')
    if (!modal) return
    paintToggles()
    paintSwatches()
    paintPatterns()
    paintSegments()
    modal.hidden = false
    const opener = document.activeElement instanceof Element ? document.activeElement : null
    releaseTrap = window.hibana?.focusTrap?.(modal, { restoreTo: opener }) || null
    const first = modal.querySelector('[data-nb-vis]')
    if (first) first.focus()
  }

  function closeModal() {
    const modal = $('[data-nb-modal]')
    if (!modal) return
    modal.hidden = true
    if (releaseTrap) { releaseTrap(); releaseTrap = null }
  }

  function bind() {
    const modal = $('[data-nb-modal]')
    if (!modal || bound) return
    bound = true
    // The ⋯ on the Quick Notebook head (delegated — the head churns with swaps).
    document.body.addEventListener('click', (e) => {
      if (e.target.closest('[data-nb-settings]')) { openModal(); return }
      if (e.target.closest('[data-nb-close]') || e.target === modal) { closeModal(); return }
      // Visibility toggles: instant client apply + immediate PATCH.
      const vis = e.target.closest('[data-nb-vis]')
      if (vis) {
        const kind = vis.getAttribute('data-nb-vis')
        const visible = vis.checked ? 1 : 0
        applyVisibility(kind, vis.checked)
        const key = { scratch: 'scratch_visible', notes: 'notes_visible', ld: 'link_dump_visible' }[kind]
        if (key) void patchPrefs({ [key]: visible })
        return
      }
      // Paper color: through the scratch row (the same LWW cycle as content).
      const pc = e.target.closest('[data-nb-color-paper]')
      if (pc) {
        window.hibanaScratch?.applyColor?.(pc.getAttribute('data-nb-color-paper'))
        paintSwatches()
        return
      }
      // Sticky default color: a users pref + the composer's hidden input, live.
      const sc = e.target.closest('[data-nb-color-sticky]')
      if (sc) {
        const name = sc.getAttribute('data-nb-color-sticky')
        modal.setAttribute('data-nb-state-sticky-color', name)
        const input = document.querySelector('#notebook form[data-note-compose] input[name="color"]')
        if (input) input.value = name
        void patchPrefs({ sticky_default_color: name })
        paintSwatches()
        return
      }
      // Pattern: through the scratch row.
      const pt = e.target.closest('[data-nb-pattern]')
      if (pt) {
        window.hibanaScratch?.applyPattern?.(pt.getAttribute('data-nb-pattern'))
        paintPatterns()
        return
      }
      // WEB-8 #8 → WEB-12: the writing font is TWO DROPDOWNS now — the selects'
      // change events ride the delegated listener below bind(). The old chip
      // row's click path is retired with the chips.
      // WEB-8 #10: the sticky text size (S | M | L) — live through the attr (the
      // same button-scoping: #notebook carries data-nb-sticky-size too).
      const sz = e.target.closest('button[data-nb-sticky-size]')
      if (sz) {
        applyStickySize(sz.getAttribute('data-nb-sticky-size'))
        paintSegments()
        return
      }
      // WEB-13 (the owner's #1): the paper's own text size (m | l | xl | xxl).
      const ps = e.target.closest('button[data-nb-paper-size]')
      if (ps) {
        applyPaperSize(ps.getAttribute('data-nb-paper-size'))
        paintSegments()
        return
      }
      // WEB-9: the scratch paper toolbar (On selection | Always show) — the dock is
      // the apply (button-scoped: #notebook carries data-nb-toolbar as its mirror).
      const tb = e.target.closest('button[data-nb-toolbar]')
      if (tb) {
        applyToolbarPref(tb.getAttribute('data-nb-toolbar'))
        paintSegments()
        return
      }
      // WEB-10 #5: the writing weight (Regular | Bold) — live through the attr
      // (button-scoped: #notebook carries data-nb-weight as its mirror too).
      const wt = e.target.closest('button[data-nb-weight]')
      if (wt) {
        applyWeightPref(wt.getAttribute('data-nb-weight'))
        paintSegments()
        return
      }
      // WEB-11 #3: the scratch paper height (Small | Normal | Tall) — live through
      // the attr (button-scoped, the same law as the segments above).
      const ht = e.target.closest('button[data-nb-sp-height]')
      if (ht) {
        applyHeightPref(ht.getAttribute('data-nb-sp-height'))
        paintSegments()
        return
      }
      // WEB-12 (#1): the read-later view segment (List | Grid | Carousel) — the
      // setting's ONLY home is this modal now (the section head's own segment
      // retired). One tap stores the pref + re-lays the section.
      const lv = e.target.closest('button[data-nb-ld-view]')
      if (lv) {
        applyLdView(lv.getAttribute('data-nb-ld-view'))
        paintSegments()
        return
      }
      // WEB-11 #13 — the owner's "add a save button (I know it's realtime change
      // but still)": every change already landed the instant it was made; the
      // button is the CLOSING acknowledgment the owner asked for — it closes the
      // modal and speaks "saved".
      if (e.target.closest('[data-nb-save]')) {
        closeModal()
        window.hibana?.toast?.(_t('nb.saved', 'Settings saved'), 'ok')
        return
      }
    })
    // WEB-12: the two font DROPDOWNS — change events bubble to the delegated
    // body listener (the modal re-renders on swaps; delegation survives them).
    document.body.addEventListener('change', (e) => {
      const latinSel = e.target && e.target.closest ? e.target.closest('[data-nb-font-latin-select]') : null
      if (latinSel) {
        applyFontPref('latin', latinSel.value)
        return
      }
      const faSel = e.target && e.target.closest ? e.target.closest('[data-nb-font-fa-select]') : null
      if (faSel) {
        applyFontPref('fa', faSel.value)
      }
    })
    modal.addEventListener('keydown', (e) => { if (e.key === 'Escape') { e.preventDefault(); closeModal() } })
  }

  function mount() {
    document.body.addEventListener('htmx:afterSwap', () => { bound = false; bind(); repaintFromState() })
    new MutationObserver(() => { if (!$('[data-nb-modal]')) bound = false; bind() }).observe(document.getElementById('notebook') || document.body, { childList: true, subtree: true })
    document.addEventListener('keydown', (e) => {
      if (e.key === 'Escape' && $('[data-nb-modal]')?.hidden === false) closeModal()
    })
    bind()
  }

  /** After an htmx swap the server's fragment carries the CANONICAL prefs — re-apply
   *  them to the live sections (a swap may have restored a hidden section's DOM). */
  function repaintFromState() {
    const modal = $('[data-nb-modal]')
    if (!modal) return
    applyVisibility('scratch', modal.getAttribute('data-nb-state-scratch') === '1')
    applyVisibility('notes', modal.getAttribute('data-nb-state-notes') === '1')
    applyVisibility('ld', modal.getAttribute('data-nb-state-ld') === '1')
    const input = document.querySelector('#notebook form[data-note-compose] input[name="color"]')
    if (input) input.value = modal.getAttribute('data-nb-state-sticky-color') || 'yellow'
    // The paper's own state: the swap brings the server's EMPTY paper — the
    // scratchpaper.js binder re-hydrates it from its mirrors; only the attr re-applies.
    const paper = document.querySelector('[data-sp-paper]')
    const pattern = window.hibanaScratch?.getPattern?.() || 'lines'
    if (paper) paper.setAttribute('data-sp-pattern', pattern)
    // WEB-8: the font + the sticky size re-ride the section (the swap may have
    // restored the server's attrs — the modal's state is the truth the user set).
    // WEB-9: the toolbar pref re-rides too — and the DOCK re-applies when the
    // owner chose Always show (scratchpaper.js re-binds the fresh paper).
    const notebook = document.getElementById('notebook')
    if (notebook) {
      // WEB-12: the font PAIR re-rides the section — the attr-presence law (a
      // 'default' face REMOVES its attr so the surfaces return to the page stack).
      const latin = modal.getAttribute('data-nb-state-font-latin') || 'default'
      if (latin === 'default') notebook.removeAttribute('data-nb-font-latin')
      else notebook.setAttribute('data-nb-font-latin', latin)
      const fa = modal.getAttribute('data-nb-state-font-fa') || 'default'
      if (fa === 'default') notebook.removeAttribute('data-nb-font-fa')
      else notebook.setAttribute('data-nb-font-fa', fa)
      notebook.setAttribute('data-nb-sticky-size', modal.getAttribute('data-nb-state-sticky-size') || 'm')
      notebook.setAttribute('data-nb-paper-size', modal.getAttribute('data-nb-state-paper-size') || 'm')
      notebook.setAttribute('data-nb-toolbar', modal.getAttribute('data-nb-state-toolbar') || 'auto')
      notebook.setAttribute('data-nb-weight', modal.getAttribute('data-nb-state-weight') || 'regular')
      notebook.setAttribute('data-nb-sp-height', modal.getAttribute('data-nb-state-sp-height') || 'm')
    }
  }

  // scratchpaper.js calls these after ITS color/pattern applies so the modal's
  // pressed states stay truthful when the paper changes outside the modal.
  window.hibanaNotebook = { paintSwatches, paintPatterns }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', mount, { once: true })
  else mount()
})()
