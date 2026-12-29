// Hibana client-side navigation ("everything ajax" — spec decision: single origin, no refresh).
// Intercepts internal links and swaps ONLY <main class="shell">. The topbar nav, theme,
// quick-add dialog, toasts and the offline badge stay mounted; pages register a
// mount/unmount pair through __hibanaPage so soft navigation never leaks listeners.
//
// Pages whose bootstrap lives in <head> scripts (Fabric boards) or that have no shell
// (auth pages) keep full-page loads.
(() => {
  const QUEUE_KEY = '__hibanaPageQueue'
  // S158: HARD_PAGES compares raw pathnames — normalize by stripping a trailing .html so
  // the extensionless live form (Workers 307s /canvas.html → /canvas) still takes the
  // full-load path instead of a doomed soft-nav that falls back via reload.
  const HARD_PAGES = new Set(['/canvas.html', '/canvas', '/login.html', '/login', '/reset.html', '/reset', '/sadhana.html', '/sadhana', '/to-do-list'])

  let active = null // { name, unmount } — the page currently mounted
  let navSeq = 0 // monotonically increasing — lets a newer nav win an in-flight one

  // --- mount registry -----------------------------------------------------------
  // Inline page scripts call window.__hibanaPage({ name, mount }). On initial full load
  // nav.js runs after them (deferred), so a queue stub collects defs until init drains them.
  const stub = (def) => (window[QUEUE_KEY] = window[QUEUE_KEY] || []).push(def)
  window.__hibanaPage = window.__hibanaPage || stub

  const applyDef = (def) => {
    if (!def || typeof def.mount !== 'function') return
    // A page mounted by boot.js on the hard load (before nav.js ran) must be unmounted
    // before the next page mounts — its document listeners would otherwise leak.
    if (window.__hibanaBoot) {
      window.__hibanaBoot.unmount()
      window.__hibanaBoot = null
    }
    if (active) active.unmount() // any previous page (incl. re-entering the same one)
    const listeners = []
    const ctx = {
      // Document-level listener that is auto-removed when the page unmounts.
      on(type, fn, opts) {
        document.addEventListener(type, fn, opts)
        listeners.push([type, fn, opts])
      },
    }
    const customUnmount = def.mount(ctx)
    active = {
      name: def.name,
      unmount() {
        for (const [t, f, o] of listeners) document.removeEventListener(t, f, o)
        listeners.length = 0
        if (typeof customUnmount === 'function') customUnmount()
        if (typeof def.unmount === 'function') def.unmount()
      },
    }
  }
  window.__hibanaPage = applyDef
  for (const def of window[QUEUE_KEY] || []) applyDef(def)
  window[QUEUE_KEY] = []

  // --- Alpine auto-init pause (P0, review round 2) ------------------------------
  // Depth-based wrapper around Alpine's mutation observer. nav.js pauses it across the
  // shell swap → page-script-load → initTree window (see the long comment in load());
  // depth counting keeps overlapping/superseded navigations from resuming the observer
  // while a newer navigation is still inside its own paused window.
  let alpinePauseDepth = 0
  const pauseAlpine = () => {
    if (++alpinePauseDepth === 1) window.Alpine?.stopObservingMutations()
  }
  const resumeAlpine = () => {
    if (alpinePauseDepth === 0) return
    if (--alpinePauseDepth === 0) window.Alpine?.startObservingMutations()
  }

  // --- navigation ---------------------------------------------------------------
  function go(path, opts = {}) {
    let url
    try { url = new URL(path, location.href) } catch { return }
    if (url.origin !== location.origin) { location.href = url.href; return }
    if (HARD_PAGES.has(url.pathname)) { location.href = url.href; return } // full load
    // S44: ?-only changes (projects.html?status=… from the glance strip, the language
    // toggle's reload()) are NOT skipped anymore — the same-page re-entry path below
    // re-mounts the page, so a query change is a real navigation. Only a byte-identical
    // URL is a no-op.
    // S64: hash-only changes count as real navigations too. go() previously compared
    // pathname+search only, so a palette deep link like /app#note-<id>&q=… fired FROM
    // /app was silently dropped — the click did nothing at all (the same drop hit the
    // vault's #n= deep link when the palette opened ON /notes.html, and canvas anchors
    // from the canvas page). A different hash now re-mounts the page, whose boot reads
    // the fresh hash — the universal fix, no per-page hashchange listeners needed.
    if (opts.sameSkip !== false && url.pathname === location.pathname && url.search === location.search && url.hash === location.hash) {
      // S190 (the tap-to-top re-orient): activating the CURRENT destination — the
      // mobile bar's active tab, the rail's active icon, a palette command for the
      // open page — used to be a silent no-op. It now answers with the standard
      // tab-bar contract: if the page is scrolled, smooth-scroll back to the top
      // (the fastest way back to the capture surfaces — the quick composer, the
      // head search — from deep inside a long list); already at the head, it stays
      // a quiet no-op. Reduced-motion users get the snap, not the glide. Code that
      // wants a genuine re-mount passes sameSkip:false (the S44 contract), so only
      // USER activations reach this branch.
      if (window.scrollY > 0) {
        const glide = !(window.matchMedia && matchMedia('(prefers-reduced-motion: reduce)').matches)
        window.scrollTo({ top: 0, behavior: glide ? 'smooth' : 'auto' })
      }
      return
    }
    load(url, opts.push !== false)
  }

  async function load(url, push) {
    const seq = ++navSeq
    // 2026-09-09 (user request): minimal + modern animated page-transition loader. Shows
    // a thin top progress bar the moment a soft-navigation fetch starts, hides it once the
    // new shell is swapped in. The bar is a fixed-position element at the very top of the
    // viewport (z above the topbar but below toasts/dialogs), a 2px teal line that grows
    // from 0→80% in 400ms then completes on swap. Pure CSS animation; no deps.
    showNavLoader()
    try {
      // Network-first page fetch (the service worker routes X-Hibana-Nav network-first so
      // shell HTML is never stale; htmx fragments inside are network-first already).
      const res = await fetch(url.href, { credentials: 'same-origin', headers: { 'X-Hibana-Nav': '1' } })
      if (!res.ok) throw new Error('HTTP ' + res.status)
      const html = await res.text()
      if (seq !== navSeq) return // a newer navigation superseded this one
      const doc = new DOMParser().parseFromString(html, 'text/html')
      const nextShell = doc.querySelector('main.shell')
      const shell = document.querySelector('main.shell')
      if (!nextShell || !shell) throw new Error('no main.shell')

      // S134 (owner, 2026-09-24: "the page renders as an unstyled single column with
      // no detail pane … only becomes the correct three-column layout after a manual
      // refresh"): bridge missing STYLESHEETS. The script twin of this diff has
      // existed below since day one, but a page's <link rel=stylesheet> set was
      // assumed universal — it is not: notes.css ships only in notes.html's head
      // (clip.css and dashboard's task-controls.css the same shape), so the S133
      // Notes-icon soft-nav swapped the three-pane vault in with NO layout CSS:
      // .vault computed display:block, every pane full-width stacked, the editor
      // pane present but collapsed flat below the fold. Diff the fetched head
      // against this document's and append every missing sheet BEFORE the swap —
      // awaited, so the fresh shell's first client-side paint already has its
      // layout rules (the nav loader covers the wait, exactly as it covers the
      // fetch). Exact-href dedupe: shared sheets match by URL (same deploy = same
      // name, hashed or ?v=); one this document never loaded is genuinely missing,
      // and a mid-session deploy's NEW hash lands too. Appending at the tail is
      // cascade-safe: everything that must beat a page sheet (theme/rtl/polish
      // overrides) wins on specificity, not order — verified against
      // notes.css vs claude-dark-theme/themes/rtl/polish-ui before shipping.
      const sheetHaves = new Set(
        Array.from(document.querySelectorAll('link[rel="stylesheet"]')).map((l) =>
          new URL(l.getAttribute('href') || '', location.href).href),
      )
      const missingSheets = []
      for (const l of doc.querySelectorAll('link[rel="stylesheet"]')) {
        const raw = l.getAttribute('href')
        if (!raw) continue
        const href = new URL(raw, location.href).href
        if (sheetHaves.has(href)) continue
        sheetHaves.add(href)
        missingSheets.push({ href, media: l.getAttribute('media') || '' })
      }
      if (missingSheets.length) {
        await Promise.all(missingSheets.map((sheet) => new Promise((resolve) => {
          const el = document.createElement('link')
          let settled = false
          const done = () => { if (!settled) { settled = true; resolve() } }
          el.rel = 'stylesheet'
          el.href = sheet.href
          if (sheet.media) el.media = sheet.media
          el.onload = done
          el.onerror = () => { console.warn('hibana nav: stylesheet failed:', sheet.href); done() }
          setTimeout(done, 5000) // stall guard — a hanging sheet must not hold the swap
          document.head.appendChild(el)
        })))
        if (seq !== navSeq) return // a newer navigation superseded this one
      }

      if (active) { active.unmount(); active = null }
      // P0 fix (2026-09-12, review round 2) — Alpine auto-init race on the swapped shell:
      // Alpine's own MutationObserver initializes any x-data element the moment it lands in
      // the DOM. The fresh <main> below can contain x-data components (reports, settings)
      // whose Alpine.data registration happens when the page script loads — INSIDE the
      // await below. Without pausing the observer it walked the tree first, every x-data
      // expression died ("report is not defined" etc.), the x-if/x-show effects were never
      // registered, and nav.js's later initTree skipped the now-processed element — the
      // component stayed half-dead for the rest of the visit (soft-nav twin of the
      // hard-load defer-order bug; only literal x-data="{…}" pages were immune).
      // Pause observation for the whole swap → script-load → initTree window; restart after.
      pauseAlpine()
      // S70: close any open <dialog> before the swap. Page modals (quick-add, note
      // reader, task editor, the palette, …) are appended to <body> OUTSIDE <main>, so
      // the shell swap never touches them — navigating away with one open left it
      // floating over the new page, blocking clicks (verified live: quick-add open →
      // topbar Projects → projects page rendered UNDER the still-open dialog).
      // EXCEPTION — hash-only re-entries (same pathname + search, only the fragment
      // changed): the S64 design deliberately re-mounts the page so its boot can act on
      // the fresh hash, and the whole POINT of that flow is the deep-link handler itself
      // OPENING a dialog (e.g. /app#note-<id> beyond the widget cap → the archive).
      // The popstate-driven load() races that open — closing dialogs here would kill
      // the dialog the hash just opened (caught by the S65 archive e2e). A hash-only
      // re-entry is the SAME page: keep its live modal state, exactly as pre-S70.
      const samePage = location.pathname === url.pathname && location.search === url.search
      if (!samePage) {
        for (const dlg of document.querySelectorAll('dialog[open]')) {
          try { dlg.close() } catch { /* non-modal open() — remove the attribute directly */ dlg.removeAttribute('open') }
        }
      }
      // Replace the <main> element outright instead of reusing it: htmx skips already-processed
      // nodes, so reusing the old element means its hx-trigger="load" never re-fires and the
      // dashboard (hx-get on <main> itself) would strand on its loading state after any soft
      // navigation or reload. The fetched element is adopted into this document and swapped in.
      const fresh = document.adoptNode(nextShell)
      shell.replaceWith(fresh)
      document.title = doc.title || document.title
      if (push) history.pushState({ hibana: url.href }, '', url.href)
      else history.replaceState({ hibana: url.href }, '', url.href)
      // S95 (the rail tree's deep links): a soft navigation carrying a SECTION
      // anchor lands ON that section instead of the page top. Targets rendered
      // in the shell scroll on the next frame; targets swept in later by htmx
      // (the project page's #pd-board arrives with its #project-body fetch)
      // are watched for — a short-lived observer scrolls the moment the anchor
      // appears and is VISIBLE. Hashes naming no element (the S64 dialog
      // vocabulary #note-<id>, #n=<id> — each page's boot owns those) keep the
      // top-scroll; hidden targets (the project page's tab panels) are skipped
      // here — that page's own hash boot un-hides + scrolls them.
      if (url.hash) {
        const anchorId = decodeURIComponent(url.hash.slice(1))
        const el = document.getElementById(anchorId)
        if (el && !el.hidden) {
          requestAnimationFrame(() => { if (el.isConnected) el.scrollIntoView() })
        } else if (!el) {
          let mo = null
          const stop = () => { clearTimeout(timer); if (mo) mo.disconnect() }
          const timer = setTimeout(stop, 4000)
          mo = new MutationObserver(() => {
            const found = document.getElementById(anchorId)
            if (found && !found.hidden && found.isConnected) {
              stop()
              requestAnimationFrame(() => { if (found.isConnected) found.scrollIntoView() })
            }
          })
          mo.observe(document.body, { childList: true, subtree: true })
        } else {
          window.scrollTo({ top: 0 })
        }
      } else {
        window.scrollTo({ top: 0 })
      }

      window.hibanaI18n?.apply()

      // The target page may depend on external scripts this document doesn't carry yet
      // (e.g. board/sprint pages need /js/devboard.js + jalaali, which project.html
      // never loads). Bring over any missing <script src> in document order and WAIT
      // for them — the inline page scripts below reference those globals at boot
      // (window.HibanaBoard undefined otherwise left sprint.html stuck on "Loading…").
      const existing = new Set(
        Array.from(document.querySelectorAll('script[src]')).map((s) =>
          new URL(s.getAttribute('src') || s.src, location.href).href),
      )
      const missing = []
      // S44: SAME-PAGE RE-ENTRY — navigating projects.html → projects.html?status=…
      // (glance strip, language toggle, popstate) skipped the page's own script above
      // ("already present"), so the fresh shell never got a mount: the URL changed but
      // the content stayed the default grid. The page-def scripts follow the
      // /js/<name>-page.js convention — re-EXECUTE those even when present (a fresh
      // <script> element always runs) so the new shell mounts. Shared scripts (app.js,
      // alpine, nav.js itself…) stay missing-only — re-running those would be catastrophic.
      const reexec = []
      // Matches BOTH script shapes: source (/js/projects-page.js) and the content-hashed
      // dist build (/dist/projects-page.72191d7a.js). NOTE: no leading "/" — the marker
      // is the FILENAME's "-page" tail (…/projects-page.js), not a path segment.
      const pageScriptRe = /-page(\.[0-9a-f]+)?\.js$/
      for (const s of doc.querySelectorAll('script[src]')) {
        if (s.type && s.type !== 'text/javascript') continue
        const raw = s.getAttribute('src')
        if (!raw) continue
        const url = new URL(raw, location.href).href
        if (existing.has(url)) {
          if (pageScriptRe.test(new URL(url, location.href).pathname)) reexec.push(url)
          continue
        }
        existing.add(url)
        missing.push(url)
      }
      const loadScript = (url) => new Promise((resolve) => {
        const el = document.createElement('script')
        el.src = url
        el.async = false // preserve document order among the batch
        el.onload = resolve
        el.onerror = () => { console.warn('hibana nav: script failed:', url); resolve() }
        document.head.appendChild(el)
      })
      const batch = [...missing, ...reexec]
      if (batch.length) {
        await Promise.all(batch.map(loadScript))
        if (seq !== navSeq) { resumeAlpine(); return } // a newer navigation superseded this one
      }

      // Run the fetched page's inline scripts. adoptNode doesn't auto-execute inline
      // scripts (they were already "executed" in the source document's context during
      // DOMParser parse — but that context is detached and they didn't actually run).
      // M4 fix (2026-09-10): replaced `new Function(s.textContent)()` with the standard
      // script-element re-injection pattern — create a new <script> element, set its
      // textContent, and append it. This is functionally identical (the browser executes
      // it in the same global scope) but avoids the eval-equivalent `new Function` path,
      // so CSP 'unsafe-eval' is no longer required for THIS code path (Alpine still needs
      // it for x-data expressions). The scripts self-register through __hibanaPage →
      // applyDef above.
      for (const s of doc.querySelectorAll('script:not([src])')) {
        if (s.type && s.type !== 'text/javascript') continue
        try {
          const runner = document.createElement('script')
          runner.textContent = s.textContent
          document.head.appendChild(runner)
          runner.remove() // clean up the now-executed element
        } catch (err) { console.error('hibana page script:', err) }
      }

      // htmx + Alpine take over the fresh subtree. Alpine's own tree walk initializes
      // x-data components NOW (registration completed above); the auto-observer resumes
      // right after, so any mutation from here on (htmx swaps, x-if template inserts)
      // behaves exactly as on a hard load.
      if (window.htmx?.process) window.htmx.process(fresh)
      if (window.Alpine?.initTree) window.Alpine.initTree(fresh)
      resumeAlpine()
      markNav(url.pathname)
      // S95 r2 (owner item 9): a panel remembered by an icon-rail navigation (e.g.
      // Projects clicked from the Notes module) opens now that the destination has
      // landed — unless the destination is itself an icon-rail page.
      if (pendingPanelOnNav) {
        const section = pendingPanelOnNav
        pendingPanelOnNav = null
        if (!RAIL_ICON_PAGES.has(url.pathname)) openRailPanel(section)
      }
      hideNavLoader()
    } catch (err) {
      // Any parse/fetch failure → standard full navigation. The observer restart is
      // belt-and-suspenders: the reload tears this document down anyway.
      console.warn('soft navigation failed, reloading:', err)
      hideNavLoader()
      resumeAlpine()
      location.href = url.href
    }
  }

  // --- page-transition loader (2026-09-09) -----------------------------------
  // A thin top progress bar: shows the moment a soft-nav fetch starts, completes + fades
  // once the new shell is swapped in. Two states: .is-loading (bar grows 0→80% over 400ms)
  // and .is-done (bar completes to 100% + fades out over 300ms). The element is reused
  // across navigations; a fast back-to-back nav just re-triggers .is-loading.
  let navLoaderEl = null
  let navLoaderTimer = null
  const showNavLoader = () => {
    if (!navLoaderEl) {
      navLoaderEl = document.createElement('div')
      navLoaderEl.id = 'hibana-nav-loader'
      navLoaderEl.setAttribute('aria-hidden', 'true')
      document.body.appendChild(navLoaderEl)
    }
    clearTimeout(navLoaderTimer)
    navLoaderEl.className = 'is-loading'
    // Force a reflow so the transition restarts on a rapid re-trigger.
    void navLoaderEl.offsetWidth
  }
  const hideNavLoader = () => {
    if (!navLoaderEl) return
    navLoaderEl.className = 'is-done'
    // Remove the done state after the fade so the next nav can re-trigger cleanly.
    clearTimeout(navLoaderTimer)
    navLoaderTimer = setTimeout(() => { if (navLoaderEl) navLoaderEl.className = '' }, 400)
  }

  // S95 r2 (owner item 9): ICON-RAIL pages — a page that either carries its own
  // list-sidebar (the Notes vault's 3-pane tree|list|editor) or owns the FULL viewport
  // width (the fullscreen Kanban board, board.html — S136 owner request: the labeled
  // rail ate width the five board columns need) collapses the PRIMARY rail to an
  // icon-only rail, so the same navigation hierarchy is never rendered at full width
  // beside content that needs the room (the Notion/Obsidian/VS Code pattern: exactly
  // ONE sidebar shows labels at a time). Navigating to a page without its own
  // sidebar/full-width board restores the labeled rail. The class drives layout.css
  // (labels hidden, --rail-w 4rem — the same anatomy the short-viewport collapse uses)
  // and suppresses the rail PANEL on these pages (no second column beside the module's
  // own sidebars or the flush board).
  // S136: the [data-rail-collapse-toggle] button (partials/nav.html) stays reachable
  // in BOTH states — a manual toggle flips the class for the current page visit; the
  // next navigation re-syncs to the page default (auto-collapsed on the board, labels
  // restored everywhere else).
  const RAIL_ICON_PAGES = new Set(['/notes.html', '/notes', '/board.html', '/board']) // S158: '/board' — live serves it extensionless (307), the icons-only rail never engaged there. S205: '/kanban' (+ its .html spelling) — the fullscreen board's own entry point gets the same full-width treatment. S206: the kanban paths MOVED to RAIL_EDGE_PAGES (the edge-auto rail supersedes icons-only there); /board keeps the icons contract (it's the project-page context with its Back link).
  // S206 (owner ask 2026-10-18): EDGE-AUTO pages — the kanban entry hides the rail
  // ENTIRELY (even the collapsed icon strip) and reveals it only when the pointer
  // approaches the start edge (the #rail-edge-zone tripwire) or keyboard focus
  // enters it. layout.css owns the geometry (body.rail-edge / rail-edge-open).
  const RAIL_EDGE_PAGES = new Set(['/kanban', '/kanban.html'])
  function syncRailIconMode(pathname) {
    const edge = RAIL_EDGE_PAGES.has(pathname)
    const on = !edge && RAIL_ICON_PAGES.has(pathname)
    document.body.classList.toggle('rail-icons-only', on)
    document.body.classList.toggle('rail-edge', edge)
    document.body.classList.remove('rail-edge-open') // a fresh page starts hidden
    if ((on || edge) && railSection) closeRailPanel()
    syncRailCollapseToggles()
    syncEdgeZone()
  }

  // --- the edge zone (S206) ------------------------------------------------------
  // One element, mounted while (and only while) an edge page is open. CSS gates its
  // visibility (desktop + hover-capable pointer); the listeners below are inert the
  // rest of the time. The rail itself mounts async (the /api/nav partial), so every
  // rail lookup happens at EVENT time, never at mount time.
  let edgeZoneEl = null
  let edgeHideTimer = null
  const edgeMode = () => document.body.classList.contains('rail-edge')
  const revealEdgeRail = () => {
    if (!edgeMode()) return
    clearTimeout(edgeHideTimer)
    document.body.classList.add('rail-edge-open')
  }
  const scheduleEdgeHide = () => {
    if (!edgeMode()) return
    clearTimeout(edgeHideTimer)
    edgeHideTimer = setTimeout(() => document.body.classList.remove('rail-edge-open'), 300)
  }
  const railOf = (e) => (e.target && e.target.closest ? e.target.closest('nav.rail') : null)
  function syncEdgeZone() {
    if (edgeMode() && !edgeZoneEl) {
      edgeZoneEl = document.createElement('div')
      edgeZoneEl.id = 'rail-edge-zone'
      edgeZoneEl.setAttribute('aria-hidden', 'true')
      document.body.appendChild(edgeZoneEl)
      edgeZoneEl.addEventListener('mouseenter', revealEdgeRail)
      edgeZoneEl.addEventListener('mouseleave', () => { // moved off the strip: hide UNLESS the pointer landed on the rail itself (the rail overlaps the zone's x-range when revealed)
        if (document.querySelector('nav.rail:hover')) return
        scheduleEdgeHide()
      })
      // the rail (async-mounted): delegate — enter clears the hide, leave schedules it
      document.addEventListener('mouseover', edgeRailOver)
      document.addEventListener('mouseout', edgeRailOut)
      // keyboard: tabbing into the rail reveals it (focus never triggers mouse*); focus
      // leaving the rail hides it again — same 300ms grace
      document.addEventListener('focusin', edgeRailFocusIn)
      document.addEventListener('focusout', edgeRailFocusOut)
    } else if (!edgeMode() && edgeZoneEl) {
      clearTimeout(edgeHideTimer)
      document.body.classList.remove('rail-edge-open')
      document.removeEventListener('mouseover', edgeRailOver)
      document.removeEventListener('mouseout', edgeRailOut)
      document.removeEventListener('focusin', edgeRailFocusIn)
      document.removeEventListener('focusout', edgeRailFocusOut)
      edgeZoneEl.remove()
      edgeZoneEl = null
    }
  }
  const edgeRailOver = (e) => { if (edgeMode() && railOf(e)) revealEdgeRail() }
  const edgeRailOut = (e) => {
    if (!edgeMode() || !railOf(e)) return
    // a real leave: the new target is outside the rail AND outside the zone
    const next = e.relatedTarget
    if (next && next.closest && (next.closest('nav.rail') || next.closest('#rail-edge-zone'))) return
    scheduleEdgeHide()
  }
  const edgeRailFocusIn = (e) => { if (edgeMode() && railOf(e)) revealEdgeRail() }
  const edgeRailFocusOut = (e) => {
    if (!edgeMode() || !railOf(e)) return
    const next = e.relatedTarget
    if (next && next.closest && next.closest('nav.rail')) return
    scheduleEdgeHide()
  }

  // S136: keep every collapse toggle's aria-expanded honest with the body class
  // (the button controls the rail's EXPANDED state: true = labeled rail visible).
  function syncRailCollapseToggles() {
    const expanded = !document.body.classList.contains('rail-icons-only')
    document.querySelectorAll('[data-rail-collapse-toggle]').forEach((b) => {
      b.setAttribute('aria-expanded', String(expanded))
    })
  }

  function markNav(pathname) {
    // S88: the RAIL's primary icons are the desktop nav (the old .topbar .nav-links
    // is retired — the selector stays for any straggler surface). /app IS the
    // dashboard; a project detail page lights the Projects icon (the section you're
    // inside), sadhana.html lights To-do. The filled rounded-square indicator rides
    // aria-current (layout.css).
    const railNorm = (p) => {
      // S158: strip .html on BOTH sides — live serves pages extensionless, so href
      // '/sparks.html' vs pathname '/sparks' never matched and no rail icon lit after
      // a hard load (verified live). hib-init's norm is the lockstep twin.
      const b = p.endsWith('.html') ? p.slice(0, -5) : p
      if (b === '/app' || b === '/dashboard') return '/dashboard'
      if (b === '/project') return '/projects'
      if (b === '/sadhana') return '/to-do-list'
      return b
    }
    document.querySelectorAll('.rail .rail-primary a').forEach((a) => {
      const href = a.getAttribute('href') || ''
      if (railNorm(href) === railNorm(pathname)) a.setAttribute('aria-current', 'page')
      else a.removeAttribute('aria-current')
    })
    document.querySelectorAll('.topbar .nav-links a').forEach((a) => {
      const href = a.getAttribute('href') || ''
      if (href === pathname) a.setAttribute('aria-current', 'page')
      else a.removeAttribute('aria-current')
    })
    // S59: the mobile bottom bar goes stale without this — it was built once at page
    // load and never re-marked on soft navigation (the bug: notes → projects kept
    // "Notes" lit). Secondary pages also light up the More tab via the same call.
    window.hibanaMobileNav?.mark(pathname)
    syncRailIconMode(pathname) // S95 r2 item 9: the icon-rail follows the page
    markRailRows()
  }

  // S95 (the "never lose your place" job): rows in the open rail panel carry a
  // current-location marker. The panel DOM persists across soft navigations (the
  // e2e contract: a row click navigates and the panel stays open), so this runs
  // from markNav on EVERY navigation + after each panel render. Rule: a row
  // WITHOUT a hash (the project/spark/note identity row) lights while you're on
  // that page; a row WITH a hash (a tree leaf deep-linked to a section) lights
  // only when the current hash is exactly that section — landing via «Problems»
  // lights the project row AND its problems leaf, landing at the page top lights
  // only the project row.
  // S177 (owner, block 2): the active row also carries aria-current="true" —
  // the programmatic twin of the accent wash, so the selection never rides on
  // color alone (the head's accent bar + the attribute both speak "you are here").
  function markRailRows() {
    const box = railBox()
    if (!box) return
    let here
    try { here = new URL(location.href) } catch { return }
    const idOf = (u) => u.searchParams.get('id')
    // S158: rail rows carry /project.html?id=… hrefs while live runs the page at
    // /project (extensionless — the assets binding 307s every .html) — strip a
    // trailing .html from both sides or the current-location row/branch markers
    // never light after a hard load. Function scope: BOTH loops below use it.
    const pageOf = (u) => (u.pathname.endsWith('.html') ? u.pathname.slice(0, -5) : u.pathname)
    box.querySelectorAll('.rail-item[href]').forEach((a) => {
      let row
      try { row = new URL(a.href) } catch { return }
      const sameDoc = pageOf(row) === pageOf(here) &&
        (idOf(row) || null) === (idOf(here) || null)
      const active = sameDoc && (!row.hash || row.hash === here.hash)
      a.classList.toggle('is-row-active', active)
      if (active) a.setAttribute('aria-current', 'true')
      else a.removeAttribute('aria-current') // S177: no stale marks on soft navigation
    })
    // S115 r2: a project BRANCH carries the current-location mark too — its identity
    // is the goto chip's href (the head is a toggle, not a link), so markRailRows
    // walks the branch's chip and tints the headrow (.is-here in layout.css) while
    // the owner sits on that project's page.
    box.querySelectorAll('.rail-project-group[data-project-branch]').forEach((g) => {
      const chip = g.querySelector('.rail-group-goto')
      if (!chip) return
      let row
      try { row = new URL(chip.href) } catch { return }
      const onIt = pageOf(row) === pageOf(here) &&
        (idOf(row) || null) === (idOf(here) || null)
      g.classList.toggle('is-here', onIt)
      // S177 (owner, block 2): the branch's OWN link (the goto chip — the head is
      // a toggle, not a link) carries aria-current while the owner sits on that
      // project's page.
      if (onIt) chip.setAttribute('aria-current', 'true')
      else chip.removeAttribute('aria-current')
    })
  }

  // --- S88: the navigation rail's SECONDARY PANEL (VS Code Activity Bar + Side Bar) --
  // Selecting a rail icon opens a panel DIRECTLY to its right: a list of that
  // section's items under labeled, COLLAPSIBLE group headers. The rail stays visible
  // (switching icons swaps the panel's section, never hiding the rail), and the panel
  // is PERSISTENT — body padding pushes the main content (rail-panel-open), never an
  // overlay. Clicking the open section's icon again (or the panel's ✕, or Escape)
  // closes it. The open section survives page loads (localStorage) — "persistent".
  // Data: ONE GET /api/rail (projects/sparks/folders/notes/todos, user-scoped,
  // no-store) feeds every section; the Dashboard section reads the resume store
  // (hibana-resume, client-side) instead.
  const RAIL_PANEL_KEY = 'hibana-rail-panel'
  const railBox = () => document.querySelector('[data-rail-panel-box]')
  const railT = (k, fb) => { const v = window.hibanaI18n?.t(k); return v && v !== k ? v : fb }
  const escHtml = (str) => String(str ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c] ?? c))
  // S90 (owner request): the group-head COUNT digits follow the UI script — Farsi
  // digits when the interface is fa (the same "digits match the script" rule the
  // reports page + whiteboard already follow; Latin digits in a Farsi panel read
  // as noise). Evaluates per render, so a language toggle re-renders honestly.
  const railFaDig = (s) => ((window.hibanaI18n?.lang?.() || 'en') === 'fa'
    ? String(s).replace(/\d/g, (x) => '۰۱۲۳۴۵۶۷۸۹'[+x])
    : String(s))
  // S188 (owner, CHANGE 4 — the count badges): the number circles at each row's
  // inline-end edge carry an ACCESSIBLE NAME ("11 ideas"), built from the same
  // i18n dictionaries every other panel string speaks (the {n} placeholder is
  // the sadhana-page addTaskTo recipe). One noun per node kind: stages count
  // projects, project rows count sections, sections count items, folders count
  // ideas/notes, quadrants count tasks.
  const RAIL_COUNT_KEYS = {
    projects: 'rail.a11yCount.projects',
    sections: 'rail.a11yCount.sections',
    items: 'rail.a11yCount.items',
    ideas: 'rail.a11yCount.ideas',
    notes: 'rail.a11yCount.notes',
    tasks: 'rail.a11yCount.tasks',
  }
  const railCountLabel = (kind, n) =>
    railT(RAIL_COUNT_KEYS[kind] || RAIL_COUNT_KEYS.items, '{n} items')
      .replace('{n}', railFaDig(n))

  const RAIL_SECTIONS = {
    todo: { href: '/to-do-list', i18n: 'nav.sadhana', label: 'To-do list' },
    projects: { href: '/projects.html', i18n: 'nav.projects', label: 'Projects' },
    sparks: { href: '/sparks.html', i18n: 'nav.sparks', label: 'Ideas' },
    notes: { href: '/notes.html', i18n: 'nav.notes', label: 'Notes' },
    calendar: { href: '/calendar.html', i18n: 'nav.calendar', label: 'Calendar' },
    // S93 (owner round, items 2 + 14): the DASHBOARD panel section is RETIRED — its rail
    // icon is pure navigation now (clicking Dashboard must SHOW the dashboard), and the
    // "Jump to" link list the owner rejected went with it. A stale persisted
    // 'hibana-rail-panel' = 'dashboard' simply fails this lookup and is ignored.
    // S89: canvas + notebook LEFT THE RAIL (redundant beside Notes — the account
    // menu links them now). Their panel sections are retired too.
  }
  const RAIL_DONE = new Set(['operational'])
  // S93 (owner round, item 14): the projects panel lists projects UNDER THEIR STAGE —
  // the owner's sketch ("-planning / item one / item two / -queued / …"). The 0060
  // taxonomy: planning → queued → developing → awaiting_dev, operational collapsed at
  // the end. Empty stages stay hidden (nothing to show, nothing to tap).
  const RAIL_STAGE_GROUPS = [
    { key: 'planning', i18n: 'status.planning', label: 'Planning', collapsed: false },
    { key: 'queued', i18n: 'status.queued', label: 'Up Next', collapsed: false },
    { key: 'developing', i18n: 'status.developing', label: 'Developing', collapsed: false },
    { key: 'awaiting_dev', i18n: 'status.awaiting_dev', label: 'On Hold', collapsed: false },
    { key: 'operational', i18n: 'status.operational', label: 'Operational', collapsed: true },
  ]

  let railSection = null
  let railData = null
  let railFetch = null
  let railGen = 0 // S143: bumped on every invalidation — an in-flight read from an older generation never poisons the cache

  const loadRailData = () => {
    if (railData) return Promise.resolve(railData)
    if (!railFetch) {
      const gen = railGen
      railFetch = fetch('/api/rail', { credentials: 'same-origin' }).then((r) => {
        if (!r.ok) throw new Error('HTTP ' + r.status)
        return r.json()
      }).then((d) => { if (gen === railGen) railData = d; railFetch = null; return d })
        .catch((e) => { railFetch = null; throw e })
    }
    return railFetch
  }

  // --- S143 (owner: "currently the sidebar data is not updated when the page data
  // changes … can't we make it same-time no refresh update?"): railData was a
  // boot-time snapshot — completing a task on the board page (or the dashboard rows,
  // or the FAB quick-add) left the panel stale until a physical reload. Page modules
  // now ANNOUNCE mutations via the 'hibana:tasks-changed' event (detail.source:
  // 'board' = a page surface; 'rail-panel' = this file's own checkbox handler, which
  // syncs itself and is ignored here). The cache invalidates and the OPEN section
  // re-renders in place — the S116 harvest/restore keeps the owner's folded tree,
  // markRailRows keeps the location marks. A CLOSED panel only invalidates: its next
  // open re-fetches anyway. Debounced so a burst (drag-reorder fires one reorder POST
  // per quadrant) coalesces into ONE /api/rail read.
  let railRefreshTimer = 0
  const refreshRailData = () => {
    railGen++
    railData = null
    if (railRefreshTimer) window.clearTimeout(railRefreshTimer)
    railRefreshTimer = window.setTimeout(async () => {
      railRefreshTimer = 0
      const box = railBox()
      if (!railSection || !box || box.hidden) return // closed — the next open re-fetches
      try { await loadRailData() } catch { return } // offline — keep the stale panel quietly
      if (!railSection || railBox() !== box) return // superseded meanwhile
      const body = box.querySelector('.rail-panel-body')
      if (body) body.innerHTML = railBodyFor(railSection, railData)
      railFoldsApply() // S188: the remembered tree re-applies after every re-render
      markRailRows() // S95: the re-render re-marks current-location rows
      syncRailTreeBtn() // S97: the fold button mirrors the fresh tree
    }, 250)
  }
  document.addEventListener('hibana:tasks-changed', (e) => {
    if (e.detail && e.detail.source === 'rail-panel') return // our own checkbox handler already synced itself
    refreshRailData()
  })
  // The direct hook for modules that prefer a call over the event (the
  // window.hibanaSadhanaRefresh pattern, 2026-09-02).
  window.hibana = window.hibana || {}
  window.hibana.rail = { refresh: refreshRailData }

  // --- S188 (owner, CHANGE 2 — the remembered tree) --------------------------------
  // The collapse states used to live only for the document's lifetime (S116:
  // interaction state, not a preference — a hard reload reset the tree). The
  // owner now wants the open/closed state of every group, project and section
  // SAVED in the browser and RESTORED on load. Every .rail-group renders a
  // STABLE fold key (data-fold-key: stage status key / project id / project id +
  // box key / folder id / quadrant — identity-based, so a language switch keeps
  // the tree) and the states persist to localStorage after every toggle (single
  // + bulk), merged over the stored map so other panels' nodes never wipe.
  const RAIL_FOLD_KEY = 'hibana-rail-fold-v1'
  const railFoldsRead = () => {
    try {
      const raw = localStorage.getItem(RAIL_FOLD_KEY)
      const v = raw ? JSON.parse(raw) : null
      return v && typeof v === 'object' ? v : null
    } catch { return null } // storage unavailable or corrupt — fall back to defaults
  }
  const railFoldsApply = () => {
    const box = railBox()
    if (!box) return
    const folds = railFoldsRead()
    if (!folds) return
    box.querySelectorAll('.rail-group[data-fold-key]').forEach((g) => {
      const k = g.getAttribute('data-fold-key') || ''
      if (!k || !(k in folds)) return // unseen nodes keep their shipped default
      const collapsed = !!folds[k]
      g.classList.toggle('is-collapsed', collapsed)
      const h = g.querySelector('.rail-group-head')
      if (h) h.setAttribute('aria-expanded', String(!collapsed))
    })
  }
  const railFoldsPersist = () => {
    const box = railBox()
    if (!box) return
    const folds = railFoldsRead() || {}
    box.querySelectorAll('.rail-group[data-fold-key]').forEach((g) => {
      const k = g.getAttribute('data-fold-key') || ''
      if (k) folds[k] = g.classList.contains('is-collapsed')
    })
    try { localStorage.setItem(RAIL_FOLD_KEY, JSON.stringify(folds)) } catch { /* storage unavailable */ }
  }

  // one grouped list section: label + count + collapsible body of .rail-item rows.
  // S93 (item 6): opts.accent tints the head with the quadrant's picked pastel (a
  // 12% wash + a colored lead dot — the same token the board quadrant renders).
  // S95 r2 (owner item 2) — SUPERSEDED by S177 (the owner's design round): the
  // disclosure chevron now follows the PLATFORM convention — it points toward the
  // INLINE-END when the row is collapsed (the content lives "over there"), and
  // rotates DOWNWARD when expanded ("the content lives below" — Jakob's Law: right
  // = collapsed, down = expanded). The glyph itself is a right-pointing chevron;
  // layout.css rotates the SAME icon 90° on expand (a short transition) and mirrors
  // it with scaleX(-1) under [dir='rtl'] so the collapsed tip always points at the
  // inline-end in BOTH directions (the expanded down is direction-neutral).
  const railGroup = (label, items, opts = {}) => {
    const count = Array.isArray(items) ? items.length : 0
    if (!count && opts.hideWhenEmpty !== false) return ''
    const open = opts.collapsed ? '' : ' open-group'
    const accentAttr = opts.accent ? ' style="--ga: var(--' + escHtml(opts.accent) + ')"' : ''
    const dot = opts.accent ? '<span class="rail-group-dot" style="--sw: var(--' + escHtml(opts.accent) + ')" aria-hidden="true"></span>' : ''
    // S188 (CHANGE 4): the count rides as a BADGE at the row's inline-end edge —
    // a neutral circle (pill at 2+ digits) with an accessible name; zero hides it
    // (a 0 adds no information — the row already says "empty" by being bare).
    const badge = count > 0
      ? '<span class="rail-group-count" aria-label="' + escHtml(railCountLabel(opts.countKind, count)) + '"><span class="rgc-n">' + railFaDig(count) + '</span></span>'
      : ''
    // S188 (CHANGE 2): every group carries its STABLE fold key so the tree's
    // open/closed state survives reloads (railFoldsApply/Persist below).
    const foldAttr = opts.foldKey ? ' data-fold-key="' + escHtml(opts.foldKey) + '"' : ''
    const head =
      '<button type="button" class="rail-group-head" data-rail-group aria-expanded="' + (opts.collapsed ? 'false' : 'true') + '">' +
      '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m9 6 6 6-6 6"/></svg>' +
      dot +
      '<span class="rail-group-label">' + escHtml(label) + '</span>' +
      badge +
      '</button>'
    // S98 (the goto chips): a group carrying opts.href rides its head inside a
    // FLEX ROW — the toggle button (flex:1, its contract untouched) + the chip
    // as its SIBLING <a> (an anchor can never nest inside a <button>). The chip
    // is the .rail-panel-close recipe's quiet-icon grammar (muted ink, bg-soft
    // hover, brand focus ring — the chip itself stays 2rem, the row's own height)
    // and lands the deep link on the exact target via
    // the S97 arrival system. href-less groups keep the exact FLAT markup —
    // the other panels' DOM is untouched (zero churn).
    const inner = opts.href
      ? '<div class="rail-group-headrow">' + head +
        '<a class="rail-group-goto" href="' + escHtml(opts.href) + '"' +
        ' aria-label="' + escHtml(railT('rail.openOnBoard', 'Open on the board')) + '"' +
        ' title="' + escHtml(railT('rail.openOnBoard', 'Open on the board')) + '">' +
        '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M7 17 17 7M7 7h10v10"/></svg></a></div>'
      : head
    return '<div class="rail-group' + (opts.collapsed ? ' is-collapsed' : '') + '"' + accentAttr + foldAttr + '>' +
      inner + '<div class="rail-group-body">' + (Array.isArray(items) ? items.join('') : items) + '</div></div>'
  }
  // S106 r2 (owner: "I still see regular font for project names in sidebar"): the
  // optional cls param lets a caller tag its rows — projectBranch marks the
  // tree's PROJECT rows .rail-project-row so layout.css can give them the 700
  // bold register WITHOUT touching the other panels' items (sparks, notes,
  // calendar, todos) or the sub-group's idea/bug leaves (content stays 400,
  // the S106 hierarchy contract).
  const railItem = (href, label, dotStatus, extra, badge, cls) =>
    '<a class="rail-item' + (cls ? ' ' + cls : '') + '" href="' + href + '">' +
    (dotStatus ? '<span class="rail-dot" data-status="' + escHtml(dotStatus) + '"></span>' : '') +
    (extra || '') +
    '<span class="rail-item-label" dir="auto">' + escHtml(label) + '</span>' +
    (badge || '') + '</a>'

  // S93 (owner round, item 1 — "so user can directly tick them"): a to-do row is a
  // CHECKBOX + title, not a link. Ticking POSTs /complete (un-ticking /uncomplete) —
  // the same endpoints the dashboard's rows use — and the row strikes through + sinks
  // to its group's end without a panel re-render (collapse states survive).
  const railTodoItem = (t) =>
    '<label class="rail-item rail-todo-item' + (t.done ? ' is-done' : '') + '">' +
    '<input type="checkbox" class="rail-check" data-rail-todo="' + escHtml(t.id) + '"' + (t.done ? ' checked' : '') +
    ' aria-label="' + escHtml(t.title) + '">' +
    '<span class="rail-item-label" dir="auto">' + escHtml(t.title) + '</span></label>'

  // S113 (owner, URGENT): the all-clear state — the panel's finish line when every
  // task on the list is done. A quiet brand-accent check in a soft ring + one line
  // of muted copy (role=status so screen readers announce the milestone; the
  // generic rail.empty stays for a list that has no tasks at all).
  const railTodoAllClear = () =>
    '<div class="rail-todo-clear" role="status">' +
    '<span class="rail-todo-clear-badge" aria-hidden="true">' +
    '<svg class="icon" viewBox="0 0 24 24"><path d="M20 6 9 17l-5-5"/></svg></span>' +
    '<p>' + escHtml(railT('rail.todoAllDone', 'All clear — every task here is done.')) + '</p>' +
    '</div>'

  // S130 (owner request): the S114 quick-add row (picker + input + submit) is
  // RETIRED from the to-do panel — capture happens on the board itself.
  const RAIL_TODO_DEF = {
    1: ['rail.q1', 'Today'],
    3: ['rail.q3', 'Urgent & High Value'],
    2: ['rail.q2', 'Strategic'],
    4: ['rail.q4', 'Personal & Sentimental'],
  }
  let railTodoCtx = { order: [1, 3, 2, 4], custom: new Map() }
  const railTodoLabel = (q) => {
    const meta = railTodoCtx.custom.get(q)
    return meta && meta.name ? meta.name : railT(RAIL_TODO_DEF[q][0], RAIL_TODO_DEF[q][1])
  }
  const renderRailTodos = (d) => {
    // S93 (owner round, item 1): the to-do panel IS the quadrant board in miniature —
    // each quadrant's name heads its group (the user's renamed sadhana_quadrant_names
    // or localized defaults, in the user's saved order), and every item carries a
    // tickable checkbox.
    // S113 (owner, URGENT): the sidebar is the OPEN-WORK glance — DONE tasks never
    // show here. The board page keeps its full done-sinking history; this panel only
    // ever lists what's left to do. A quadrant whose tasks are all done folds away
    // with them (the group contract hides empty groups), and the last group out
    // flips the panel to the all-clear state.
    const todos = d.todos || []
    const open = todos.filter((t) => !t.done)
    railTodoCtx.custom = new Map((d.todoNames || []).map((r) => [r.quadrant, r]))
    let order = [1, 3, 2, 4]
    if (Array.isArray(d.todoOrder) && d.todoOrder.length) {
      order = d.todoOrder.filter((q) => [1, 2, 3, 4].includes(q))
    }
    railTodoCtx.order = order
    const parts = []
    for (const q of order) {
      const meta = railTodoCtx.custom.get(q)
      const items = open.filter((t) => t.quadrant === q).map((t) => railTodoItem(t))
      // S98: every quadrant group head carries a goto chip → its own board
      // quadrant (/to-do-list#Q<id>), landing ON that exact box via the S97
      // arrival system (.q-arrived + scroll/carousel).
      // S188: fold key + the tasks count badge noun.
      parts.push(railGroup(railTodoLabel(q), items, { accent: meta && meta.accent_color ? meta.accent_color : null, href: '/to-do-list#Q' + q, foldKey: 'q:' + q, countKind: 'tasks' }))
    }
    const html = parts.join('')
    if (html) return html
    // nothing open — distinguish "the list has no tasks yet" from "every task is done"
    if (todos.length) return railTodoAllClear()
    return '<div class="rail-panel-empty">' + escHtml(railT('rail.empty', 'Nothing here yet — open something and it will appear.')) + '</div>'
  }

  const renderRailProjects = (d) => {
    // S93 (owner round, item 14): the projects panel groups projects under their
    // STAGE (0060 taxonomy) — the owner's sketch: "-planning / item one / item two /
    // -queued / …". Operational rides collapsed at the end.
    // S115 r2 (owner, the sidebar sketch): every project's ASPECT groups (New ideas /
    // Problems / Plans / In Progress / Done — the board's column order) used to ride
    // under its row permanently visible; the owner wants them COLLAPSED until the
    // project title itself is clicked — "then the collapsible menu expands to show
    // different aspects of project". So a project carrying board dev-tasks grows a
    // per-project collapsible branch (the .rail-group contract — [data-rail-group]
    // toggles the CLOSEST group, so the nesting toggles honestly): the branch ships
    // .is-collapsed, the TITLE is the toggle, and a quiet ↗ goto chip (the S98
    // recipe) keeps the S89 deep-link to the project's page — expansion and
    // navigation no longer fight over one click. The branch's body holds the S95
    // sub-groups (each collapsed in turn; their leaves deep-link to the EXACT box —
    // #pd-col-<status> / #detail-problems). A project with no board tasks stays a
    // plain link row — nothing to expand, so the click opens the project itself.
    // S188 (owner, CHANGE 1): every section lists ALL of its items — no cap, no
    // "show more" row (the server's projectTasks window is gone with it); CHANGE 3:
    // the nested levels carry GUIDE LINES + rounded elbows (one per child, rendered
    // as a .rail-elbow span — never a pseudo-element, so it can never collide with
    // the selected-row accent bar); CHANGE 4: the branch head counts its SECTIONS
    // in a badge while collapsed (expanded → the sections are visible, the badge
    // would only repeat them — layout.css hides it).
    const projects = d.projects || []
    const ptasks = d.projectTasks || []
    // The board's column order + vocabulary (detail-helpers COLS) — one source of
    // truth mirrored here for the tree heads.
    const SUB_GROUPS = [
      { key: 'idea', i18n: 'rail.g.newIdeas', label: 'New ideas' },
      { key: 'bug', i18n: 'rail.g.problems', label: 'Problems' },
      { key: 'planned', i18n: 'rail.g.plans', label: 'Plans' },
      { key: 'in_progress', i18n: 'rail.g.inProgress', label: 'In Progress' },
      { key: 'done', i18n: 'rail.g.done', label: 'Done' },
    ]
    // S95 (candidate 3 + r2): the tree's leaf rows land ON the exact BOX where that
    // work lives — every board column carries its own anchor (#pd-col-<status>), so a
    // box's items deep-link to the column itself; problems keep their dedicated tab
    // panel (#detail-problems — the page's hash boot opens that tab).
    const SUB_TARGET = {
      idea: '#pd-col-idea',
      bug: '#detail-problems',
      planned: '#pd-col-planned',
      in_progress: '#pd-col-in_progress',
      done: '#pd-col-done',
    }
    const projectBranch = (p) => {
      const href = '/project.html?id=' + encodeURIComponent(p.id)
      const mine = ptasks.filter((t) => t.project_id === p.id)
      if (!mine.length) {
        // No board tasks → no aspects to reveal: a plain bold row, click = open.
        // S177 (owner, block 4): no status dot before the name — the STAGE group
        // already encodes the status, so the dot carried no extra information.
        // S178 (owner, block 9): the row reserves the CHEVRON'S FIXED-WIDTH SLOT
        // (an empty span, .rail-chev-slot) so this childless name sits at the
        // exact inline-start edge the expandable branch heads put theirs at —
        // every project name in the tree starts on one line.
        return railItem(href, p.title, null, '<span class="rail-chev-slot" aria-hidden="true"></span>', null, 'rail-project-row')
      }
      // The branch head is a TOGGLE (not a link): chevron + the bold name
      // (.rail-project-row). S125 (owner): the problems count pill left the rows —
      // the glance reads names only; the branch's own Problems sub-group still
      // lists the work. S177 (owner, block 4): the status DOT left the row too —
      // the stage grouping already carries the status, so the dot was noise; the
      // name sits at the head's inline-start edge.
      // S188 (CHANGE 4): the COLLAPSED branch counts its direct children — the
      // rendered sections — in the same badge grammar every group head speaks
      // (layout.css hides it while the branch is expanded: the children are
      // already on screen, the number would only repeat them).
      const sectionCount = SUB_GROUPS.filter((g) => mine.some((t) => t.status === g.key)).length
      const branchBadge = sectionCount > 0
        ? '<span class="rail-group-count" aria-label="' + escHtml(railCountLabel('sections', sectionCount)) + '"><span class="rgc-n">' + railFaDig(sectionCount) + '</span></span>'
        : ''
      const head =
        '<button type="button" class="rail-group-head rail-project-head" data-rail-group aria-expanded="false">' +
        '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m9 6 6 6-6 6"/></svg>' +
        '<span class="rail-project-row" dir="auto">' + escHtml(p.title) + '</span>' +
        branchBadge +
        '</button>'
      const goto =
        '<a class="rail-group-goto" href="' + escHtml(href) + '"' +
        ' aria-label="' + escHtml(railT('rail.openProject', 'Open project')) + '"' +
        ' title="' + escHtml(railT('rail.openProject', 'Open project')) + '">' +
        '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M7 17 17 7M7 7h10v10"/></svg></a>'
      const subs = SUB_GROUPS.map((g) => {
        const items = mine.filter((t) => t.status === g.key)
        if (!items.length) return ''
        // S188 (CHANGE 3): the section head carries its rounded ELBOW — the short
        // connector from the parent's guide line to this row (absolutely
        // positioned by layout.css, so the label edge never moves); (CHANGE 4):
        // the section's own badge counts its ITEMS.
        const elbow = '<span class="rail-elbow" aria-hidden="true"></span>'
        const subBadge = '<span class="rail-group-count" aria-label="' + escHtml(railCountLabel('items', items.length)) + '"><span class="rgc-n">' + railFaDig(items.length) + '</span></span>'
        return '<div class="rail-group rail-sub-group is-collapsed" data-fold-key="pj:' + escHtml(p.id) + '/sg:' + escHtml(g.key) + '">' +
          '<button type="button" class="rail-group-head" data-rail-group aria-expanded="false">' +
          elbow +
          '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m9 6 6 6-6 6"/></svg>' +
          '<span class="rail-group-label">' + escHtml(railT(g.i18n, g.label)) + '</span>' +
          subBadge +
          '</button><div class="rail-group-body">' +
          items.map((t) => railItem(href + (SUB_TARGET[g.key] || ''), t.title, null, elbow)).join('') +
          '</div></div>'
      }).join('')
      return '<div class="rail-group rail-project-group is-collapsed" data-project-branch="' + escHtml(p.id) + '" data-fold-key="pj:' + escHtml(p.id) + '">' +
        '<div class="rail-group-headrow">' + head + goto + '</div>' +
        '<div class="rail-group-body">' + subs + '</div>' +
        '</div>'
    }
    const rows = (s) => projects.filter((p) => p.status === s).map(projectBranch)
    return RAIL_STAGE_GROUPS.map((g) =>
      railGroup(railT(g.i18n, g.label), rows(g.key), { collapsed: g.collapsed, foldKey: 'st:' + g.key, countKind: 'projects' })).join('') ||
      '<div class="rail-panel-empty">' + escHtml(railT('rail.empty', 'Nothing here yet — open something and it will appear.')) + '</div>'
  }

  const renderRailSparks = (d) => {
    // S89 (owner request): ideas are shown UNDER THEIR FOLDERS — the same shelf
    // anatomy as the Notes panel. Unfiled sparks first, then one group per spark
    // folder (emoji icon when the folder has one), items inside.
    // S92 (owner report: "clicking an idea item must show the idea itself, not
    // its folder"): every idea row now deep-links to THE SPARK'S OWN PAGE —
    // S161: that page is the LEAN /spark.html (the heavy project template renders
    // projects only; the old /project.html hop now redirects sparks onward).
    const sparks = d.sparks || []
    const folders = d.sparkFolders || []
    const sparkEmoji = (fid) => {
      const f = folders.find((x) => x.id === fid)
      return f && f.icon ? '<span class="rail-item-emoji" aria-hidden="true">' + escHtml(f.icon) + '</span>' : ''
    }
    const sparkHref = (sp) => '/spark.html?id=' + encodeURIComponent(sp.id)
    const inFolder = (fid) => sparks.filter((sp) => sp.folder_id === fid).map((sp) =>
      railItem(sparkHref(sp), sp.title, 'spark', sparkEmoji(fid)))
    const unfiled = sparks.filter((sp) => !sp.folder_id).map((sp) =>
      railItem(sparkHref(sp), sp.title, 'spark'))
    // S115 r2 (owner, "the folders must be collapsed until user clicks on them"):
    // each spark folder ships FOLDED — the panel opens as a quiet shelf of folder
    // names (+ the unfiled inbox, which stays open: it is the capture surface, not
    // a folder); a click on the folder head reveals its ideas. The [data-rail-group]
    // toggle + the S97 tree-fold button keep working unchanged.
    // S131 (owner: "clicking the Ideas icon must show all ideas folders"): EVERY
    // folder rides now — hideWhenEmpty:false — so a fresh (or emptied) folder can no
    // longer vanish from the shelf the way it did while the group default dropped
    // zero-item groups silently (the Ideas PAGE lists every folder with its count;
    // the panel now matches, the count pill honest at 0). The /api/rail window
    // raise (60 → 400, same round) keeps the folders' CONTENTS honest too.
    // S188: fold keys + the ideas count noun; a ZERO-count folder renders NO badge
    // (CHANGE 4 — the row itself already reads "empty").
    return [
      railGroup(railT('rail.g.unfiled', 'Unfiled'), unfiled, { foldKey: 'sf:unfiled', countKind: 'ideas' }),
      folders.map((f) => railGroup(f.name, inFolder(f.id), { collapsed: true, hideWhenEmpty: false, foldKey: 'sf:' + f.id, countKind: 'ideas' })).join(''),
    ].join('') || '<div class="rail-panel-empty">' + escHtml(railT('rail.sparksEmpty', 'No ideas captured yet — the Ideas shelf fills as you spark.')) + '</div>'
  }

  const renderRailNotes = (d) => {
    const folders = d.folders || []
    const notes = d.notes || []
    const inFolder = (fid) => notes.filter((n) => n.folder_id === fid).map((n) =>
      railItem('/notes.html#n=' + encodeURIComponent(n.id), n.title || 'Untitled', null,
        n.icon ? '<span class="rail-item-emoji" aria-hidden="true">' + escHtml(n.icon) + '</span>' : ''))
    const folderGroups = folders.map((f) =>
      railGroup(f.name, inFolder(f.id), { collapsed: false, foldKey: 'nf:' + f.id, countKind: 'notes' })).join('')
    const unfiled = notes.filter((n) => !n.folder_id).map((n) =>
      railItem('/notes.html#n=' + encodeURIComponent(n.id), n.title || 'Untitled', null,
        n.icon ? '<span class="rail-item-emoji" aria-hidden="true">' + escHtml(n.icon) + '</span>' : ''))
    return [
      railGroup(railT('rail.g.unfiled', 'Unfiled'), unfiled, { foldKey: 'nf:unfiled', countKind: 'notes' }),
      folderGroups,
    ].join('') || '<div class="rail-panel-empty">' + escHtml(railT('rail.notesEmpty', 'No notes yet — the vault fills as you write.')) + '</div>'
  }

  // --- S89: the CALENDAR section renders a REAL mini month grid -----------------
  // The owner's report: clicking the Calendar rail icon opened an EMPTY sidebar.
  // The panel now carries a compact month — Gregorian when the UI is English,
  // Jalali when Farsi (the math inlined from calendar-page.js: the standard
  // jalaali-js algorithm, zero deps, no vendor race), a weekday header, today's
  // ring, per-day due dots off the SAME /api/rail deadlines, and ‹ › stepping.
  // Day cells soft-navigate to /calendar.html; the due-next-7-days list follows.
  const JC_BREAKS = [-61, 9, 38, 199, 426, 686, 756, 818, 1111, 1181, 1210, 1635, 2060, 2097, 2192, 2262, 2324, 2394, 2456, 3178]
  const jcDiv = (a, b) => ~~(a / b)
  const jcMod = (a, b) => a - ~~(a / b) * b
  function jcJalCal(jy) {
    const bl = JC_BREAKS.length
    const gy = jy + 621
    let leapJ = -14, jp = JC_BREAKS[0], jm = 0, jump = 0
    for (let i = 1; i < bl; i++) { jm = JC_BREAKS[i]; jump = jm - jp; if (jy < jm) break; leapJ += jcDiv(jump, 33) * 8 + jcDiv(jcMod(jump, 33), 4); jp = jm }
    let n = jy - jp
    leapJ += jcDiv(n, 33) * 8 + jcDiv(jcMod(n, 33) + 3, 4)
    if (jcMod(jump, 33) === 4 && jump - n === 4) leapJ += 1
    const leapG = jcDiv(gy, 4) - jcDiv((jcDiv(gy, 100) + 1) * 3, 4) - 150
    const march = 20 + leapJ - leapG
    if (jump - n < 6) n = n - jump + jcDiv(jump + 4, 33) * 33
    let leap = jcMod(jcMod(n + 1, 33) - 1, 4)
    if (leap === -1) leap = 4
    return { leap, gy, march }
  }
  function jcG2D(gy, gm, gd) {
    let d = jcDiv((gy + jcDiv(gm - 8, 6) + 100100) * 1461, 4) + jcDiv(153 * jcMod(gm + 9, 12) + 2, 5) + gd - 34840408
    d = d - jcDiv(jcDiv(gy + 100100 + jcDiv(gm - 8, 6), 100) * 3, 4) + 752
    return d
  }
  function jcD2G(jdn) {
    let j = 4 * jdn + 139361631
    j = j + jcDiv(jcDiv(4 * jdn + 183187720, 146097) * 3, 4) * 4 - 3908
    const i = jcDiv(jcMod(j, 1461), 4) * 5 + 308
    // M43/H06 (D-217, the «22 دی» fix — the owner's v0.1.109 report: "the calender
    // in sidebar, looks wrong it shows 22 دی while it is 23 december and 2 دی"):
    // the gd term's two calls were TRANSPOSED (jcMod(jcDiv(i, 153), 5) — div-then-
    // mod instead of the canonical mod-then-div that the vendored jalaali,
    // calendar-page.js's inline, jalali-holidays.js, and src/lib/jalali.ts all
    // carry). The drift only bites Jalali→Gregorian: toG(1405,10,1) answered
    // Dec 2 instead of Dec 22, so the fa rail grid started 20 days early and
    // today landed on cell #22 under the «دی» title — the owner's exact report.
    return { gy: jcDiv(j, 1461) - 100100 + jcDiv(7 - jcMod(jcDiv(i, 153), 12), 6), gm: jcMod(jcDiv(i, 153), 12) + 1, gd: jcDiv(jcMod(i, 153), 5) + 1 }
  }
  function jcD2J(jdn) {
    let gy = jcD2G(jdn).gy, jy = gy - 621
    const r = jcJalCal(jy), jdn1f = jcG2D(gy, 3, r.march)
    let k = jdn - jdn1f
    if (k >= 0) { if (k <= 185) return { jy, jm: 1 + jcDiv(k, 31), jd: jcMod(k, 31) + 1 }; k -= 186 }
    else { jy -= 1; k += 179; if (r.leap === 1) k += 1 }
    return { jy, jm: 7 + jcDiv(k, 30), jd: jcMod(k, 30) + 1 }
  }
  function jcJ2D(jy, jm, jd) { const r = jcJalCal(jy); return jcG2D(r.gy, 3, r.march) + (jm - 1) * 31 - jcDiv(jm, 7) * (jm - 7) + jd - 1 }
  const jcToJ = (gy, gm, gd) => jcD2J(jcG2D(gy, gm, gd))
  const jcToG = (jy, jm, jd) => jcD2G(jcJ2D(jy, jm, jd))
  const JC_MONTHS_FA = ['فروردین', 'اردیبهشت', 'خرداد', 'تیر', 'مرداد', 'شهریور', 'مهر', 'آبان', 'آذر', 'دی', 'بهمن', 'اسفند']
  const EN_MONTHS = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December']
  const DOW_FA = ['ش', 'ی', 'د', 'س', 'چ', 'پ', 'ج'] // Saturday-first
  const DOW_EN = ['S', 'M', 'T', 'W', 'T', 'F', 'S'] // Sunday-first
  let railCalMonth = null // Gregorian { y, m } anchor of the displayed month

  // M46/J1+J2 (D-232/D-233): the rail calendar joins the SHARED calendar-system
  // state — localStorage 'hibana.calSys' (null = follow language), the same key
  // the main grid's switcher owns. The rail's own compact switcher writes it
  // + dispatches hibana:calsys (the main grid re-renders in the same beat when
  // the calendar page is open); the rail re-renders on the event too (a flip on
  // the calendar page moves the rail the same way — the owner's sync law).
  const railCalSys = () => {
    try {
      const s = localStorage.getItem('hibana.calSys')
      if (s === 'jalali' || s === 'gregorian') return s
    } catch { /* private mode */ }
    return (window.hibanaI18n?.lang?.() || 'en') === 'fa' ? 'jalali' : 'gregorian'
  }

  const railCalDueMap = (d) => {
    const map = new Map() // ISO → [{ kind }]
    for (const p of d.projects || []) {
      if (!p.due_date) continue
      const list = map.get(p.due_date) || []
      list.push({ kind: p.status })
      map.set(p.due_date, list)
    }
    for (const t of d.tasks || []) {
      // S93 (item 15): project TASKS join the due map — the mini-cal dots now cover
      // every scheduled thing the upcoming list shows.
      if (!t.due_date) continue
      const list = map.get(t.due_date) || []
      list.push({ kind: 'todo' })
      map.set(t.due_date, list)
    }
    for (const t of d.todos || []) {
      if (!t.due_date) continue
      const list = map.get(t.due_date) || []
      list.push({ kind: t.done ? 'done' : 'todo' })
      map.set(t.due_date, list)
    }
    return map
  }

  const renderRailCalendar = (d) => {
    const lang = window.hibanaI18n?.lang?.() || 'en'
    // M46 (D-232): the displayed system follows the SHARED pinned state (the
    // main grid's switcher + this rail's own switcher + the Settings row all
    // write it), not the UI language — a Persian user pinned to Gregorian, or
    // an EN user pinned to Jalali, sees the rail follow their CHOICE.
    const sys = railCalSys()
    const fa = sys === 'jalali'
    const faDig = (s) => (fa ? String(s).replace(/\d/g, (x) => '۰۱۲۳۴۵۶۷۸۹'[+x]) : String(s))
    const pad = (n) => String(n).padStart(2, '0')
    const isoOf = (y, m, dd) => y + '-' + pad(m + 1) + '-' + pad(dd)
    if (!railCalMonth) {
      const t = new Date()
      railCalMonth = { y: t.getFullYear(), m: t.getMonth() }
    }
    // The DISPLAYED month. Gregorian anchor {y,m} → the month of that system
    // containing the anchor's 15th (mid-month keeps conversion off month edges).
    // M41/F16: when the anchor month IS the current one, the fa display anchors on
    // TODAY's own Jalali month — the old fixed 15th-of-month anchor showed the
    // PREVIOUS Jalali month for the last ~week+ of each Gregorian month (Dec 22
    // = Dey 1 anchored on Dec 15 = Azar 24 → the rail displayed Azar), leaving
    // today outside its own mini calendar. Navigated months keep the 15th.
    const now0 = new Date()
    const anchorDay = (railCalMonth.y === now0.getFullYear() && railCalMonth.m === now0.getMonth()) ? now0.getDate() : 15
    const mid = new Date(railCalMonth.y, railCalMonth.m, anchorDay)
    let title, gridStart, days, dayNum
    if (fa) {
      const j = jcToJ(mid.getFullYear(), mid.getMonth() + 1, mid.getDate())
      const start = jcToG(j.jy, j.jm, 1)
      gridStart = new Date(start.gy, start.gm - 1, start.gd)
      days = j.jm <= 6 ? 31 : j.jm <= 11 ? 30 : (jcJalCal(j.jy).leap === 0 ? 30 : 29)
      title = JC_MONTHS_FA[j.jm - 1] + ' ' + faDig(j.jy)
      dayNum = (i) => faDig(i)
    } else {
      gridStart = new Date(railCalMonth.y, railCalMonth.m, 1)
      days = new Date(railCalMonth.y, railCalMonth.m + 1, 0).getDate()
      title = EN_MONTHS[railCalMonth.m] + ' ' + railCalMonth.y
      dayNum = (i) => String(i)
    }
    const due = railCalDueMap(d)
    // M41/F16: the today key derives from the LOCAL calendar components (the
    // UTC slice marks the wrong day outside 00:00–24:00 UTC — Iran's +3:30
    // evenings missed the highlight entirely; the same local-day grammar the
    // app's todayIn family uses server-side).
    const nowLocal = new Date()
    const todayISO = nowLocal.getFullYear() + '-' + String(nowLocal.getMonth() + 1).padStart(2, '0') + '-' + String(nowLocal.getDate()).padStart(2, '0')
    // Weekday offset: fa weeks start Saturday ((getDay()+1)%7), en Sunday.
    const firstDow = fa ? (gridStart.getDay() + 1) % 7 : gridStart.getDay()
    const dows = (fa ? DOW_FA : DOW_EN).map((w) => '<span class="rail-cal-dow" aria-hidden="true">' + w + '</span>').join('')
    const cells = []
    for (let i = 0; i < firstDow; i++) cells.push('<span class="rail-cal-day" aria-hidden="true"></span>')
    for (let i = 1; i <= days; i++) {
      // M41/F16: the cell's iso derives from the month's own day-walk (gridStart
      // + i−1) — the old keying (isoOf(gridStart.y, gridStart.m, i)) mapped the
      // FA calendar's JALALI days onto the first `days` of gridStart's GREGORIAN
      // month (Azar 1 = Nov 22 keyed the month as Nov 1..30) — today could never
      // mark in fa outside a coincident month boundary, and the due dots keyed
      // off-date. The walk fixes BOTH languages by construction.
      const dayDate = new Date(gridStart.getFullYear(), gridStart.getMonth(), gridStart.getDate() + i - 1)
      const iso = isoOf(dayDate.getFullYear(), dayDate.getMonth(), dayDate.getDate())
      const list = due.get(iso) || []
      const dots = list.slice(0, 3).map((x) => '<i data-kind="' + escHtml(x.kind) + '" aria-hidden="true"></i>').join('')
      const dotsEl = list.length ? '<span class="rail-cal-dots" aria-hidden="true">' + dots + '</span>' : ''
      const dueTitle = list.length ? ' title="' + escHtml(railT('rail.calDue', '{n} due').split('{n}').join(faDig(list.length))) + '"' : ''
      cells.push(
        '<button type="button" class="rail-cal-day' + (iso === todayISO ? ' is-today' : '') + '" data-rail-cal-day="' + iso + '"' + dueTitle + '>' +
        dayNum(i) + dotsEl + '</button>')
    }
    const grid = '<div class="rail-cal-grid" dir="' + (fa ? 'rtl' : 'ltr') + '">' + dows + cells.join('') + '</div>'
    // M46/J1 (D-232): the rail's own Jalali/Gregorian switcher — the compact
    // twin of the main grid's .cal-sys (the same quiet segmented register,
    // the rail's own sizing; aria-pressed honest on both chips). Labels follow
    // the UI language; the SYSTEM follows the shared pinned state.
    const sysRow =
      '<div class="rail-cal-sys" role="group" aria-label="' + escHtml(railT('calendar.sysLabel', 'Calendar system')) + '">' +
      '<button type="button" class="rail-cal-sys-btn' + (sys === 'jalali' ? ' on' : '') + '" data-rail-cal-sys="jalali" aria-pressed="' + (sys === 'jalali') + '">' + escHtml(railT('calendar.jalali', 'Jalali')) + '</button>' +
      '<button type="button" class="rail-cal-sys-btn' + (sys === 'gregorian' ? ' on' : '') + '" data-rail-cal-sys="gregorian" aria-pressed="' + (sys === 'gregorian') + '">' + escHtml(railT('calendar.gregorian', 'Gregorian')) + '</button>' +
      '</div>'
    const head =
      '<div class="rail-cal-head">' +
      '<button type="button" class="rail-cal-nav" data-rail-cal-nav="-1" aria-label="' + escHtml(railT('rail.calPrev', 'Previous month')) + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m15 6-6 6 6 6"/></svg></button>' +
      '<span class="rail-cal-title" aria-live="polite">' + escHtml(title) + '</span>' +
      '<button type="button" class="rail-cal-nav" data-rail-cal-nav="1" aria-label="' + escHtml(railT('rail.calNext', 'Next month')) + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m9 6 6 6-6 6"/></svg></button>' +
      '</div>'
    // S93 (owner round, item 15): the UPCOMING list — everything the user scheduled
    // for the next 14 days (project deadlines, project TASKS, to-do deadlines),
    // sorted by date, each row labeled with a localized date (Jalali + Farsi digits
    // when the UI is fa — the same calendar system the mini grid above renders).
    const in14 = new Date(Date.now() + 14 * 86400000).toISOString().slice(0, 10)
    const dueItems = []
    for (const p of d.projects || []) {
      if (p.due_date && p.due_date >= todayISO && p.due_date <= in14) dueItems.push({ date: p.due_date, href: '/project.html?id=' + encodeURIComponent(p.id), label: p.title, dot: p.status })
    }
    for (const t of d.tasks || []) {
      // S100 (the client-task deep links): a dated CLIENT-CHECKLIST task (the
      // tasks table's only writer is the clients UI — rail.ts scopes the query
      // to type='client') lands ON its own checklist item. The old project-page
      // href pointed at a page that NEVER renders these rows — the checklist
      // lives on /clients.html only (module.ts); a genuine never-lose-your-place
      // violation, now closed.
      if (t.due_date && t.due_date >= todayISO && t.due_date <= in14) dueItems.push({ date: t.due_date, href: '/clients.html#task-' + encodeURIComponent(t.id), label: t.title, dot: 'todo' })
    }
    for (const t of d.todos || []) {
      // S99 (the Coming-up deep links): a dated to-do lands ON ITS QUADRANT
      // (/to-do-list#Q<id>, the S97 arrival system) instead of the board top —
      // a pure client-side join (quadrant already rides the /api/rail todos
      // payload, schema-CHECKed 1–4).
      if (!t.done && t.due_date && t.due_date >= todayISO && t.due_date <= in14) dueItems.push({ date: t.due_date, href: '/to-do-list#Q' + t.quadrant, label: t.title, dot: 'todo' })
    }
    dueItems.sort((a, b) => a.date.localeCompare(b.date) || a.label.localeCompare(b.label))
    const dateLabel = (iso) => {
      const parts = iso.split('-').map(Number)
      if (fa) {
        const j = jcToJ(parts[0], parts[1], parts[2])
        return faDig(j.jd) + ' ' + JC_MONTHS_FA[j.jm - 1]
      }
      return EN_MONTHS[parts[1] - 1].slice(0, 3) + ' ' + parts[2]
    }
    const dueRows = dueItems.slice(0, 18).map((x) => railItem(x.href, x.label + ' · ' + dateLabel(x.date), x.dot))
    return '<div class="rail-cal">' + head + sysRow + grid + '</div>' +
      railGroup(railT('rail.g.upcoming', 'Coming up'), dueRows, { foldKey: 'cal:upcoming', countKind: 'items' }) +
      '<div class="rail-panel-empty">' + escHtml(railT('rail.calendarHint', 'Deadlines from your projects, tasks and to-dos land here as they approach.')) + '</div>'
  }

  // Month stepping: ± one month of the DISPLAYED system — the anchor moves by
  // that system's month so the title never desyncs from the grid. M46 (D-232):
  // the system is the SHARED pinned state (a Gregorian rail under an fa UI
  // steps by Gregorian months now), never the language guess.
  const railCalStep = (dir) => {
    if (!railCalMonth) return null
    if (railCalSys() !== 'jalali') {
      const d = new Date(railCalMonth.y, railCalMonth.m + dir, 1)
      return { y: d.getFullYear(), m: d.getMonth() }
    }
    const mid = new Date(railCalMonth.y, railCalMonth.m, 15)
    const j = jcToJ(mid.getFullYear(), mid.getMonth() + 1, mid.getDate())
    let jm = j.jm + dir, jy = j.jy
    if (jm > 12) { jm = 1; jy++ }
    if (jm < 1) { jm = 12; jy-- }
    const g = jcToG(jy, jm, 1)
    return { y: g.gy, m: g.gm - 1 }
  }

  // The section→body switch, shared by the async panel render AND the calendar's
  // in-place month stepping (which re-renders from the CACHED payload).
  const railBodyFor = (section, data) => {
    if (section === 'todo') return renderRailTodos(data)
    if (section === 'projects') return renderRailProjects(data)
    if (section === 'sparks') return renderRailSparks(data)
    if (section === 'notes') return renderRailNotes(data)
    if (section === 'calendar') return renderRailCalendar(data)
    return ''
  }

  async function renderRailPanel() {
    const box = railBox()
    if (!box || !railSection) return
    const meta = RAIL_SECTIONS[railSection]
    if (!meta) { closeRailPanel(); return }
    const head =
      '<div class="rail-panel-head">' +
      '<span class="rail-panel-title">' + escHtml(railT(meta.i18n, meta.label)) + '</span>' +
      '<a class="rail-panel-open-link" href="' + meta.href + '">' + escHtml(railT('rail.open', 'Open')) +
      '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12h14m0 0-6-6m6 6-6 6"/></svg></a>' +
      // S97 (the tree fold): one button collapses/expands EVERY group in the
      // panel (incl. nested sub-groups) — the .rail-panel-close recipe (quiet
      // 2.25rem icon, muted ink, bg-soft hover, brand focus ring). syncRailTreeBtn
      // mirrors the tree's state (label/icon/aria/title flip together).
      '<button type="button" class="rail-panel-tree" data-rail-tree' +
      ' aria-label="' + escHtml(railT('rail.collapseAll', 'Collapse all')) + '" data-i18n-aria-label="rail.collapseAll">' +
      '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg></button>' +
      '<button type="button" class="rail-panel-close" data-rail-close aria-label="' + escHtml(railT('rail.close', 'Close panel')) + '" data-i18n-aria-label="rail.close">' +
      '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path stroke-width="2" d="M6 6l12 12M18 6L6 18"/></svg></button>' +
      '</div>'
    // S93: every panel section reads /api/rail (the dashboard panel is retired —
    // its icon navigates; see RAIL_SECTIONS).
    box.innerHTML = head + '<div class="rail-panel-body"><div class="rail-panel-loading">' + escHtml(railT('rail.loading', 'Loading…')) + '</div></div>'
    let data
    try { data = await loadRailData() } catch {
      const box2 = railBox()
      if (box2 && railSection) box2.innerHTML = head + '<div class="rail-panel-body"><div class="rail-panel-empty">' + escHtml(railT('rail.failed', 'Could not reach the server — reopen the panel to retry.')) + '</div></div>'
      return
    }
    // a section switch (or close) superseded this render
    if (!railSection || railBox() !== box) return
    box.innerHTML = head + '<div class="rail-panel-body">' + railBodyFor(railSection, data) + '</div>'
    railFoldsApply() // S188 (CHANGE 2): the remembered tree restores on EVERY render — reloads included
    markRailRows() // S95: freshly rendered rows get their current-location marks
    syncRailTreeBtn() // S97: the fold button mirrors the freshly rendered tree
  }

  function markRailIcons() {
    document.querySelectorAll('.rail-btn[data-rail-panel]').forEach((b) => {
      const open = !!railSection && b.getAttribute('data-rail-panel') === railSection
      b.classList.toggle('is-panel-open', open)
      // S179 (advisor block 11 — active-state language): the panel toggle carries
      // aria-expanded so "my panel is open" is ANNOUNCED, not just tinted — the
      // page state (aria-current) and the panel-open state now differ in both
      // visuals (bar vs brand icon) and semantics.
      b.setAttribute('aria-expanded', String(open))
    })
  }

  // S97 (the tree fold): the button mirrors the tree's state — every group
  // collapsed → offers Expand all (chevron-up); anything open → offers
  // Collapse all (chevron-down). Label/icon/aria/title flip together so EN,
  // FA and screen readers all read the CURRENT offer.
  function railTreeAllCollapsed(box) {
    if (!box) return false
    const groups = box.querySelectorAll('.rail-group')
    return groups.length > 0 && box.querySelectorAll('.rail-group:not(.is-collapsed)').length === 0
  }
  function syncRailTreeBtn() {
    const box = railBox()
    const btn = box ? box.querySelector('[data-rail-tree]') : null
    if (!btn) return
    const expand = railTreeAllCollapsed(box)
    const key = expand ? 'rail.expandAll' : 'rail.collapseAll'
    const label = railT(key, expand ? 'Expand all' : 'Collapse all')
    btn.setAttribute('aria-label', label)
    btn.setAttribute('title', label)
    btn.setAttribute('data-i18n-aria-label', key)
    btn.innerHTML = '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="' + (expand ? 'm6 9 6-6 6 6' : 'm6 15 6 6 6-6') + '"/></svg>'
  }

  function openRailPanel(section) {
    const box = railBox()
    if (!box || !RAIL_SECTIONS[section]) return
    // S95 r2 (owner item 9): the panel never mounts on a module-sidebar page —
    // the module's own sidebars own the real estate beside the icon rail.
    // S206: likewise on the edge-auto pages (the hidden rail + full-bleed board).
    if (document.body.classList.contains('rail-icons-only')) return
    if (document.body.classList.contains('rail-edge')) return
    railSection = section
    box.hidden = false
    document.body.classList.add('rail-panel-open')
    try { localStorage.setItem(RAIL_PANEL_KEY, section) } catch { /* storage unavailable */ }
    markRailIcons()
    renderRailPanel()
  }

  function closeRailPanel() {
    const box = railBox()
    railSection = null
    document.body.classList.remove('rail-panel-open')
    if (box) box.hidden = true
    try { localStorage.removeItem(RAIL_PANEL_KEY) } catch { /* storage unavailable */ }
    markRailIcons()
  }

  // The rail icons: click OPENS the panel — and since S93/S95/S105/S115/S133 EVERY
  // section ALSO NAVIGATES (data-rail-nav: Projects, To-do, Calendar, Ideas, and
  // now Notes — the owner's "It must open the notebooks, currently it only opens
  // the sidebar"; the click lands on the icon's own page with the panel riding
  // along, so the ✕ + Escape own the close contract — the re-click toggle below
  // keeps no remaining non-nav rider). S95 r2 (owner items 3 + 9): on a
  // MODULE-SIDEBAR page (the icon rail) every icon is a plain link — the panel
  // never opens there; a navigating icon remembers its panel for the destination
  // (it opens once the module class lifts, so Projects-from-Notes still arrives
  // with its tree).
  // Registered BEFORE the generic link interceptor below so stopPropagation keeps
  // the navigator out.
  let pendingPanelOnNav = null // a panel section to open after the NEXT load() lands
  document.addEventListener('click', (e) => {
    const icon = e.target.closest ? e.target.closest('.rail-btn[data-rail-panel]') : null
    if (!icon) return
    if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return
    // S95 r2 item 9 — the icon rail: no panel HERE. Nav icons navigate and remember
    // their panel for the destination; the rest navigate as plain links (the module
    // page is where their panel would live — the destination owns it).
    if (document.body.classList.contains('rail-icons-only')) {
      const section = icon.getAttribute('data-rail-panel') || ''
      if (icon.hasAttribute('data-rail-nav') && RAIL_SECTIONS[section]) {
        e.preventDefault()
        e.stopPropagation()
        pendingPanelOnNav = section
        // A HARD destination (e.g. To-do → /to-do-list) full-reloads — the persisted
        // key is what its boot restore reads (soft destinations use the pending flag).
        try { localStorage.setItem(RAIL_PANEL_KEY, section) } catch { /* storage unavailable */ }
        go(icon.getAttribute('href') || '')
      }
      return // no data-rail-nav → the plain anchor navigates via the generic interceptor
    }
    e.preventDefault()
    e.stopPropagation()
    const section = icon.getAttribute('data-rail-panel') || ''
    const alsoNav = icon.hasAttribute('data-rail-nav')
    if (!alsoNav && railSection === section) { closeRailPanel(); return } // S133: no non-nav section remains — defensive
    if (RAIL_SECTIONS[section]) openRailPanel(section)
    if (alsoNav) go(icon.getAttribute('href') || '')
  }, true)

  // S113 (owner, URGENT): a ticked task LEAVES the sidebar — done work never shows
  // here (the S93 strike-and-sink register lives on on the board page only). The row
  // folds itself away (a measured max-height collapse + fade, pinned from JS so the
  // transition has a real start value), the group's count follows, an emptied group
  // folds with its last row, and the last group out flips the panel to the all-clear
  // state. Reduced motion skips the fold entirely.
  const retireRailTodoRow = (row) => {
    const body = row.closest('.rail-group-body')
    const group = row.closest('.rail-group')
    const finish = () => {
      row.remove()
      const box = railBox()
      const panel = box ? box.querySelector('.rail-panel-body') : null
      if (!panel) return
      if (group) {
        const left = body ? body.querySelectorAll('.rail-todo-item').length : 0
        const count = group.querySelector('.rail-group-count')
        if (count) {
          count.textContent = railFaDig(left)
          // S188: the badge's accessible name follows its digits (the stale
          // "2 tasks" label on a 1-task group would lie to screen readers).
          if (left > 0) count.setAttribute('aria-label', railCountLabel('tasks', left))
        }
        if (!left) group.remove()
      }
      if (!panel.querySelector('.rail-group')) {
        panel.innerHTML = railTodoAllClear() // S130: the finish line no longer carries a capture row
      } else {
        syncRailTreeBtn() // S97: the removal can complete/clear a full fold — keep the button honest
      }
    }
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) { finish(); return }
    row.style.maxHeight = row.scrollHeight + 'px'
    requestAnimationFrame(() => row.classList.add('is-leaving'))
    window.setTimeout(finish, 360)
  }

  // S93 (owner round, item 1): the to-do panel's CHECKBOXES — a delegated change
  // handler POSTs /complete|/uncomplete (the same endpoints the dashboard rows use).
  // S113 (owner, URGENT): completing a task now REMOVES the row from the panel (done
  // work never shows in the sidebar). The toast's UNDO reopens the task and
  // re-renders the panel from the updated cache — an accidental tick is one tap
  // from recovery, no board trip (never lose your place).
  document.addEventListener('change', (e) => {
    const input = e.target.closest ? e.target.closest('[data-rail-todo]') : null
    if (!input || !(input instanceof HTMLInputElement)) return
    const id = input.getAttribute('data-rail-todo') || ''
    const row = input.closest('.rail-todo-item')
    if (!id || !row) return
    const next = input.checked
    input.disabled = true
    fetch('/api/sadhana/tasks/' + encodeURIComponent(id) + (next ? '/complete' : '/uncomplete'), { method: 'POST', credentials: 'same-origin' })
      .then((r) => {
        if (!r.ok) { if (r.status === 401) window.hibana?.handle401?.(r); throw new Error('HTTP ' + r.status) }
        const t = (railData && railData.todos ? railData.todos : []).find((x) => x.id === id)
        if (t) t.done = next ? 1 : 0
        input.disabled = false
        row.classList.toggle('is-done', next)
        // S143: announce to the PAGE surfaces — the to-do board (and any other
        // listener) follows the panel tick in the same beat. Our own refresh
        // listener skips 'rail-panel' events: the retirement below already synced us.
        try { document.dispatchEvent(new CustomEvent('hibana:tasks-changed', { detail: { source: 'rail-panel', id, done: next } })) } catch { /* older engines */ }
        if (next) {
          retireRailTodoRow(row)
          window.hibana?.toast?.(railT('rail.todoDone', 'Task completed'), 'ok', 6000, [
            {
              label: railT('common.undo', 'Undo'),
              onClick: () => {
                fetch('/api/sadhana/tasks/' + encodeURIComponent(id) + '/uncomplete', { method: 'POST', credentials: 'same-origin' })
                  .then((r2) => {
                    if (!r2.ok) { if (r2.status === 401) window.hibana?.handle401?.(r2); throw new Error('HTTP ' + r2.status) }
                    if (t) t.done = 0
                    // S143: the Undo reopens the task — the board re-shows its card too.
                    try { document.dispatchEvent(new CustomEvent('hibana:tasks-changed', { detail: { source: 'rail-panel', id, done: false } })) } catch { /* older engines */ }
                    const box = railBox()
                    if (box && railSection === 'todo') {
                      const body = box.querySelector('.rail-panel-body')
                      if (body) body.innerHTML = railBodyFor('todo', railData)
                      railFoldsApply() // S188: the remembered tree re-applies
                      markRailRows() // S95: fresh rows re-mark their current location
                      syncRailTreeBtn() // S97: the re-render rebuilt the tree
                    }
                  })
                  .catch(() => window.hibana?.toast?.(railT('rail.todoFailed', "Couldn't update the task — try again"), 'err'))
              },
            },
          ])
        } else {
          // stale-panel un-tick: reopen at the group's top (near-dead path — done
          // rows no longer render, but the panel can outlive a fast double toggle).
          const body = row.closest('.rail-group-body')
          if (body) body.insertBefore(row, body.firstChild)
        }
      })
      .catch(() => {
        input.disabled = false
        input.checked = !next
        row.classList.toggle('is-done', !next)
        window.hibana?.toast?.(railT('rail.todoFailed', "Couldn't update the task — try again"), 'err')
      })
  })


  // Panel-internal controls (delegated — the panel re-renders constantly):
  // ✕ closes; a group head collapses/expands; the calendar's ‹ › steps the month
  // (re-rendered from the CACHED /api/rail payload — zero extra requests); a day
  // cell opens the full Calendar page; the Help icon replays the tour.
  document.addEventListener('click', (e) => {
    if (e.target.closest ? e.target.closest('[data-rail-close]') : null) { closeRailPanel(); return }
    // S136: the rail collapse toggle — the re-expand control while the rail sits
    // collapsed (board.html auto-collapses via RAIL_ICON_PAGES; the button renders
    // ONLY in the collapsed state — layout.css — so it costs the labeled rail zero
    // height). Clicking expands the rail for the visit; the next navigation
    // re-syncs to the page default (auto-collapsed on the board, labels restored
    // everywhere else).
    const collapseBtn = e.target.closest ? e.target.closest('[data-rail-collapse-toggle]') : null
    if (collapseBtn) {
      const willCollapse = !document.body.classList.contains('rail-icons-only')
      document.body.classList.toggle('rail-icons-only', willCollapse)
      if (willCollapse && railSection) closeRailPanel()
      syncRailCollapseToggles()
      return
    }
    // S97 (the tree fold): collapse/expand EVERY group in one tap (incl. the
    // nested project → box sub-groups). When the whole tree sits collapsed the
    // button expands it; otherwise it collapses everything. Each group head's
    // aria-expanded follows, and the button re-syncs to the new state.
    const treeBtn = e.target.closest ? e.target.closest('[data-rail-tree]') : null
    if (treeBtn) {
      const box = railBox()
      if (box) {
        const expand = railTreeAllCollapsed(box)
        box.querySelectorAll('.rail-group').forEach((g) => {
          g.classList.toggle('is-collapsed', !expand)
          const h = g.querySelector('.rail-group-head')
          if (h) h.setAttribute('aria-expanded', String(expand))
        })
        railFoldsPersist() // S188 (CHANGE 2): the bulk fold is a choice — it remembers
        syncRailTreeBtn()
      }
      return
    }
    const calNav = e.target.closest ? e.target.closest('[data-rail-cal-nav]') : null
    if (calNav) {
      const next = railCalStep(Number(calNav.getAttribute('data-rail-cal-nav')) || 0)
      if (next && railData) {
        railCalMonth = next
        const box = railBox()
        if (box && railSection) {
          const body = box.querySelector('.rail-panel-body')
          if (body) body.innerHTML = railBodyFor(railSection, railData)
          railFoldsApply() // S188: the remembered tree re-applies
        }
        syncRailTreeBtn() // S97: the month step re-rendered the tree (Coming up rides a group)
      }
      return
    }
    // M46/J1+J2 (D-232/D-233): the rail's system switcher — a WRITER of the
    // shared state. Writes hibana.calSys, dispatches hibana:calsys (the main
    // grid follows in the same beat), then re-renders the rail body from the
    // cached payload (the same re-render path the month stepping owns).
    const calSysBtn = e.target.closest ? e.target.closest('[data-rail-cal-sys]') : null
    if (calSysBtn) {
      const sys = calSysBtn.getAttribute('data-rail-cal-sys')
      if (sys === 'jalali' || sys === 'gregorian') {
        try { localStorage.setItem('hibana.calSys', sys) } catch { /* private mode */ }
        document.dispatchEvent(new CustomEvent('hibana:calsys', { detail: { sys } }))
        if (railData) {
          const box = railBox()
          if (box && railSection) {
            const body = box.querySelector('.rail-panel-body')
            if (body) body.innerHTML = railBodyFor(railSection, railData)
            railFoldsApply()
          }
          syncRailTreeBtn()
        }
      }
      return
    }
    const calDay = e.target.closest ? e.target.closest('[data-rail-cal-day]') : null
    if (calDay) {
      e.preventDefault()
      e.stopPropagation()
      go('/calendar.html')
      return
    }
    const groupHead = e.target.closest ? e.target.closest('[data-rail-group]') : null
    if (groupHead) {
      const group = groupHead.closest('.rail-group')
      if (group) {
        const collapsed = group.classList.toggle('is-collapsed')
        groupHead.setAttribute('aria-expanded', String(!collapsed))
        railFoldsPersist() // S188 (CHANGE 2): every open/closed choice survives the reload
        syncRailTreeBtn() // S97: a manual toggle can complete/clear a full fold — the button stays honest
      }
      return
    }
    const help = e.target.closest ? e.target.closest('[data-rail-help]') : null
    if (help) {
      e.preventDefault()
      if (window.hibanaTour?.start) window.hibanaTour.start()
      else if (window.hibanaCmdK?.open) window.hibanaCmdK.open()
      return
    }
  })

  // Escape closes the panel (dialogs own their Escape first — the open-dialog guard).
  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && railSection && !document.querySelector('dialog[open]')) closeRailPanel()
  })

  // M46/J2 (D-233): the sync law's READ side — a flip on the MAIN grid's
  // switcher (or the Settings row) re-renders the open rail panel from the
  // cached payload; the rail's own flips ride its click handler above.
  // Registered once at nav boot; only acts when the calendar section is open.
  document.addEventListener('hibana:calsys', () => {
    if (!railSection || railSection !== 'calendar' || !railData) return
    const box = railBox()
    if (!box) return
    const body = box.querySelector('.rail-panel-body')
    if (body) body.innerHTML = railBodyFor(railSection, railData)
    railFoldsApply()
    syncRailTreeBtn()
  })

  // Restore the persisted panel on boot (desktop only — the panel is hidden ≤1024
  // and the fetch would be wasted). The section re-opens with fresh /api/rail data.
  // S95 r2 (owner item 9): boot sets the icon-rail class FIRST (a module-sidebar
  // page collapses the rail + never restores its panel — the module's own sidebar
  // owns the space beside the rail).
  syncRailIconMode(location.pathname)
  if (window.matchMedia('(min-width: 1025px)').matches) {
    let saved = null
    try { saved = localStorage.getItem(RAIL_PANEL_KEY) } catch { saved = null }
    if (saved && RAIL_SECTIONS[saved] && !document.body.classList.contains('rail-icons-only') && !document.body.classList.contains('rail-edge')) {
      // wait for the partial to mount the panel host (async /api/nav injection)
      const t0 = Date.now()
      const iv = setInterval(() => {
        if (railBox()) { clearInterval(iv); openRailPanel(saved) }
        else if (Date.now() - t0 > 4000) clearInterval(iv)
      }, 120)
    }
  }

  // htmx-fetched fragments can contain Alpine components (dashboard notebook, reports, …).
  // htmx dispatches both the legacy `htmx:`-prefixed and the new unprefixed event names.
  for (const name of ['htmx:afterSwap', 'afterSwap']) {
    document.addEventListener(name, (e) => {
      if (!window.Alpine?.initTree) return
      const root = e.detail?.elt || e.detail?.target || e.target || document.body
      if (root && root.nodeType === 1) window.Alpine.initTree(root) // skips already-inited trees
    })
  }

  // Back/forward: refetch and swap without pushing history.
  window.addEventListener('popstate', () => {
    const url = new URL(location.href)
    if (HARD_PAGES.has(url.pathname)) { location.reload(); return }
    load(url, false)
  })

  // --- interception -------------------------------------------------------------
  // Boards (canvas/notebook) keep their full-page lifecycle — no soft-nav from them.
  // data-nav-local (S44): a page-owned control — the navigator stands down and lets the
  // page's own click handler run (projects.html's glance strip filters the list in
  // place; sparks' kanban/sticky ⋯ menus open instead of navigating the card).
  const isBoardOrigin = /^\/canvas\.html/.test(location.pathname) // WEB-11: the whiteboard page is retired — the canvas is the one board origin
  document.addEventListener(
    'click',
    (e) => {
      if (e.target.closest?.('[data-nav-local]')) return
      const a = e.target.closest('a[href]')
      if (!a || a.href?.startsWith('javascript:')) return
      if (a.target === '_blank' || a.hasAttribute('download') || a.hasAttribute('data-ajax-off')) return
      // htmx-bound anchors are handled by htmx, not the navigator.
      if (['hx-get', 'hx-post', 'hx-patch', 'hx-delete', 'hx-put'].some((h) => a.hasAttribute(h))) return
      if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.defaultPrevented) return
      const href = a.getAttribute('href') || ''
      if (!href.startsWith('/')) return
      if (isBoardOrigin) return
      e.preventDefault()
      e.stopPropagation()
      go(href)
    },
    true,
  )

  // Server-rendered clickable cards (kanban / sticky notes) with navigation semantics.
  // The data-nav-local check comes FIRST: a page-owned control (a ⋯ menu button) inside
  // a navigable card must not drag the card into navigation.
  document.addEventListener(
    'click',
    (e) => {
      if (e.target.closest?.('[data-nav-local]')) return
      const card = e.target.closest('[data-nav-url]')
      if (!card || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return
      e.preventDefault()
      e.stopPropagation()
      go(card.getAttribute('data-nav-url'))
    },
    true,
  )

  window.hibanaNav = {
    go,
    // Re-fetch the current URL in place (used by the language toggle: server fragments
    // re-render in the new language without a hard reload).
    reload: () => load(new URL(location.href), false),
  }
})()