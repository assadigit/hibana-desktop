// desktop-tour.js — the first-run tour's DESKTOP VARIANT (M11 / M9b, decision 140).
// The web tour's walk (the rail + panels + FAB + account + theme — every anchor
// live on the island dashboard) + the desktop's own two steps (the tray + the
// global capture hotkeys). Zero deps, zero DB, progressive enhancement.

;(() => {
  const _t = (k, f) => window.hibanaI18n?.t(k) || f
  // The desktop steps' own pair helper (the desktop-owned files' law — the
  // web dictionaries never grew desktop keys; a web-side tour key bump rides
  // the shared-feature law + a re-pin, never a hand-edit here).
  const _lang = () => (window.hibanaI18n?.lang?.() || 'en')
  const _dt = (en, fa) => (_lang() === 'fa' ? fa : en)
  const TOUR_KEY = 'hibana-tour-done'

  // ---- Dashboard counter animation (the web round's own, verbatim) ------------
  function animateCounters() {
    const lang = _lang()
    const faDig = (s) => String(s).replace(/\d/g, (d) => '۰۱۲۳۴۵۶۷۸۹'[+d])
    document.querySelectorAll('.stat-count').forEach((el) => {
      const raw = el.textContent.trim()
      const target = parseInt(String(raw).replace(/[^\d۰-۹]/g, ''), 10)
      if (isNaN(target) || target === 0) return
      const duration = 600
      const start = performance.now()
      const isFa = lang === 'fa'
      el.classList.add('counting')
      function tick(now) {
        const t = Math.min(1, (now - start) / duration)
        const eased = 1 - Math.pow(1 - t, 3)
        const val = Math.round(target * eased)
        el.textContent = isFa ? faDig(String(val)) : String(val)
        if (t < 1) requestAnimationFrame(tick)
        else el.classList.remove('counting')
      }
      requestAnimationFrame(tick)
    })
  }

  document.addEventListener('htmx:afterSwap', (e) => {
    if (e.target?.id === 'dash' || e.detail?.target?.id === 'dash') {
      setTimeout(animateCounters, 50)
    }
  })
  document.addEventListener('DOMContentLoaded', () => {
    setTimeout(() => { if (document.querySelector('.stat-count')) animateCounters() }, 800)
  })

  // ---- Onboarding tour: the desktop variant ---------------------------------
  function shouldShowTour() {
    try { return !localStorage.getItem(TOUR_KEY) } catch { return false }
  }
  function markTourDone() {
    try { localStorage.setItem(TOUR_KEY, '1') } catch {}
  }

  const railIcon = (panel) => () => {
    const el = document.querySelector('.rail .rail-btn[data-rail-panel="' + panel + '"]')
    return el && el.getBoundingClientRect().width > 0 ? el : null
  }
  const STEPS = [
    {
      target: () => null,
      title: () => _t('tour.welcome', 'Welcome to Hibana'),
      body: () => _t('tour.welcomeBody', 'A two-minute walk through the places you\u2019ll live in \u2014 the rail on the left, the panel each icon opens, and capture everywhere. Skip anytime.'),
    },
    {
      target: () => {
        const el = document.querySelector('nav.rail')
        return el && el.getBoundingClientRect().width > 0 ? el : null
      },
      title: () => _t('tour.rail', 'The navigation rail'),
      body: () => _t('tour.railBody', 'Every section sits on this rail \u2014 one icon and label per destination. The filled square marks where you are; clicking an icon opens its list panel beside the rail.'),
    },
    {
      target: () => {
        const el = document.querySelector('.rail-search')
        return el && el.getBoundingClientRect().width > 0 ? el : null
      },
      title: () => _t('tour.search', 'Search & commands'),
      body: () => _t('tour.searchBody', 'Click here \u2014 or press Ctrl+K (\u2318K) anywhere \u2014 to search every project, note and task, and jump straight to it.'),
    },
    {
      target: railIcon('dashboard'),
      title: () => _t('tour.dash', 'Dashboard'),
      body: () => _t('tour.dashBody', 'Your day at a glance: continue where you left off, today\u2019s to-dos, and live stats for every active project.'),
    },
    {
      target: railIcon('todo'),
      title: () => _t('tour.todo', 'To-do list'),
      body: () => _t('tour.todoBody', 'A four-box board for your life areas \u2014 rename the boxes (Personal Life, Finance\u2026). The panel beside this icon lists every task under its box.'),
    },
    {
      target: railIcon('projects'),
      title: () => _t('tour.projects', 'Projects'),
      body: () => _t('tour.projectsBody', 'Each project carries a progress board, sprints, files and history. Open one from this icon\u2019s panel.'),
    },
    {
      target: railIcon('sparks'),
      title: () => _t('tour.ideas', 'Ideas'),
      body: () => _t('tour.ideasBody', 'The spark shelf: capture first, file into folders later. The panel groups your ideas under their folders.'),
    },
    {
      target: railIcon('notes'),
      title: () => _t('tour.notes', 'Notes'),
      body: () => _t('tour.notesBody', 'The long-form vault \u2014 folders, markdown, checklists, code blocks and the AI wand.'),
    },
    {
      target: railIcon('calendar'),
      title: () => _t('tour.calendar', 'Calendar'),
      body: () => _t('tour.calendarBody', 'Deadlines from projects and to-dos in one month view. Farsi users get the Jalali calendar throughout.'),
    },
    {
      target: () => document.querySelector('.fab[data-fab-toggle]') || document.querySelector('.fab-stack'),
      title: () => _t('tour.fab', 'Quick capture'),
      body: () => _t('tour.fabBody', 'The + button captures a new task, idea or note in seconds \u2014 from any page. Ctrl+N works too.'),
    },
    // ---- THE DESKTOP'S OWN STEPS (decision 140's ask: the desktop's surfaces) --
    // No DOM anchor can exist for either (the tray + the OS-level hotkeys live
    // OUTSIDE the WebView) — both ride the centered-card branch.
    {
      target: () => null,
      title: () => _dt('Hibana lives in your tray', 'هیبانا در سینی ویندوز'),
      body: () => _dt('The tray icon keeps Hibana one click away: quick capture, Sync now, and quit \u2014 even when the window is closed.',
                      'آیکن سینی، هیبانا را همیشه در دسترس نگه می‌دارد: ثبت سریع، همگام‌سازی و خروج \u2014 حتی وقتی پنجره بسته است.'),
    },
    {
      target: () => null,
      title: () => _dt('Capture from anywhere', 'ثبت از هر جای ویندوز'),
      body: () => _dt('Ctrl+Alt+H captures a new idea and Ctrl+Alt+N a sticky note \u2014 from ANY app in Windows, offline first. Both hotkeys are editable in Settings \u2192 Hotkeys.',
                      'با Ctrl+Alt+H ایدهٔ جدید و با Ctrl+Alt+N یادداشت چسبان ثبت کنید \u2014 از هر برنامه‌ای در ویندوز، اول آفلاین. هر دو کلید در تنظیمات \u2192 کلیدهای میان‌بر قابل تغییرند.'),
    },
    {
      target: () => {
        const el = document.querySelector('.rail-user-chip') || document.querySelector('[data-user]')
        return el && el.getBoundingClientRect().width > 0 ? el : null
      },
      title: () => _t('tour.account', 'Your account'),
      body: () => _t('tour.accountBody', 'Hover your avatar for notifications, reports, the gallery, Notebook, and Settings \u2014 language and theme live in Settings.'),
    },
    {
      target: () => {
        const t = document.querySelector('[data-theme-toggle]')
        return t && t.getBoundingClientRect().width > 0 ? t : null
      },
      title: () => _t('tour.theme', 'Light / dark'),
      body: () => _t('tour.themeBody', 'One click switches between light and Claude dark. On mobile the toggle lives in the More (\u22EF) menu.'),
    },
    {
      target: () => null,
      title: () => _t('tour.done', 'You\u2019re all set'),
      body: () => _t('tour.doneBody', 'Press ? anytime for every keyboard shortcut \u2014 and replay this tour from the Help icon at the bottom of the rail.'),
    },
  ]

  let tourEl = null
  let stepIdx = 0
  let tourRaf = 0

  const placeCardBeside = (cardEl, target) => {
    const M = 12
    const vw = window.innerWidth
    const vh = window.innerHeight
    const r = target.getBoundingClientRect()
    cardEl.style.transform = ''
    cardEl.style.maxWidth = Math.min(340, vw - 2 * M) + 'px'
    cardEl.style.maxHeight = (vh - 2 * M) + 'px'
    cardEl.style.overflowY = 'auto'
    const cw = cardEl.offsetWidth
    const ch = cardEl.offsetHeight
    let left
    if (r.width <= 96 && r.right < vw * 0.35 && r.right + 14 + cw <= vw - M) {
      left = r.right + 14
    } else {
      left = Math.min(Math.max(r.left + r.width / 2 - cw / 2, M), Math.max(M, vw - cw - M))
    }
    let top
    if (r.bottom + 12 + ch <= vh - M) top = r.bottom + 12
    else if (r.top - 12 - ch >= M) top = r.top - 12 - ch
    else top = Math.max(M, Math.min(r.bottom + 12, vh - ch - M))
    cardEl.style.left = left + 'px'
    cardEl.style.top = top + 'px'
    cardEl.style.bottom = 'auto'
    cardEl.style.width = ''
  }

  const placeCardCentered = (cardEl) => {
    cardEl.style.left = '50%'
    cardEl.style.top = '50%'
    cardEl.style.bottom = 'auto'
    cardEl.style.transform = 'translate(-50%, -50%)'
    cardEl.style.width = Math.min(360, window.innerWidth - 24) + 'px'
    cardEl.style.maxWidth = Math.min(380, window.innerWidth - 24) + 'px'
    cardEl.style.maxHeight = (window.innerHeight - 24) + 'px'
    cardEl.style.overflowY = 'auto'
  }

  const scheduleTourRender = () => {
    if (tourRaf || !tourEl) return
    tourRaf = requestAnimationFrame(() => { tourRaf = 0; if (tourEl) renderStep() })
  }

  function startTour() {
    if (tourEl) return
    stepIdx = 0
    tourEl = document.createElement('div')
    tourEl.className = 'tour-overlay'
    tourEl.innerHTML =
      '<div class="tour-card" role="dialog" aria-labelledby="tour-title">' +
        '<h3 id="tour-title" class="tour-title"></h3>' +
        '<p class="tour-body"></p>' +
        '<div class="tour-progress"></div>' +
        '<div class="tour-actions">' +
          '<button type="button" class="ghost small tour-skip">' + _t('tour.skip', 'Skip') + '</button>' +
          '<span class="tour-spacer"></span>' +
          '<button type="button" class="ghost small tour-prev" hidden>' + _t('tour.prev', 'Back') + '</button>' +
          '<button type="button" class="tour-next"></button>' +
        '</div>' +
      '</div>'
    document.body.appendChild(tourEl)
    tourEl.querySelector('.tour-skip').addEventListener('click', endTour)
    tourEl.querySelector('.tour-prev').addEventListener('click', () => { if (stepIdx > 0) { stepIdx--; renderStep() } })
    tourEl.querySelector('.tour-next').addEventListener('click', nextStep)
    tourEl.addEventListener('click', (e) => { if (e.target === tourEl) endTour() })
    tourEl.querySelector('.tour-card').addEventListener('click', (e) => {
      const dot = e.target.closest('.tour-dot')
      if (!dot || !tourEl) return
      const i = Number(dot.dataset.step)
      if (Number.isInteger(i) && i >= 0 && i < STEPS.length && i !== stepIdx) { stepIdx = i; renderStep() }
    })
    document.addEventListener('keydown', tourKeyHandler)
    window.addEventListener('resize', scheduleTourRender)
    window.addEventListener('scroll', scheduleTourRender, { passive: true, capture: true })
    renderStep()
  }

  function tourKeyHandler(e) {
    if (e.key === 'Escape') { e.preventDefault(); endTour() }
    else if (e.key === 'ArrowRight') { e.preventDefault(); nextStep() }
    else if (e.key === 'ArrowLeft') { e.preventDefault(); if (stepIdx > 0) { stepIdx--; renderStep() } }
  }

  function nextStep() {
    if (stepIdx < STEPS.length - 1) { stepIdx++; renderStep() }
    else endTour()
  }

  function renderStep() {
    if (!tourEl) return
    const step = STEPS[stepIdx]
    const card = tourEl.querySelector('.tour-card')
    card.querySelector('.tour-title').textContent = step.title()
    card.querySelector('.tour-body').textContent = step.body()
    const next = card.querySelector('.tour-next')
    next.textContent = stepIdx < STEPS.length - 1 ? _t('tour.next', 'Next') : _t('tour.done', 'Done')
    card.querySelector('.tour-prev').hidden = stepIdx === 0
    card.querySelector('.tour-progress').innerHTML = STEPS.map((_, i) =>
      '<button type="button" class="tour-dot ' + (i === stepIdx ? 'active' : '') + '" data-step="' + i + '" ' +
      (i === stepIdx ? 'aria-current="step"' : '') + ' aria-label="' + _t('tour.step', 'Step') + ' ' + (i + 1) + '"></button>').join('')
    const target = step.target()
    if (target && target.getBoundingClientRect && target.getBoundingClientRect().width > 0 && target.getBoundingClientRect().height > 0) {
      const r = target.getBoundingClientRect()
      tourEl.style.setProperty('--tour-highlight', 'inset 0 0 0 9999px rgb(0 0 0 / 0.55)')
      const cardEl = tourEl.querySelector('.tour-card')
      placeCardBeside(cardEl, target)
      target.classList.add('tour-target')
      STEPS.forEach((s) => { const t = s.target(); if (t && t !== target) t.classList.remove('tour-target') })
      void r
    } else {
      const cardEl = tourEl.querySelector('.tour-card')
      placeCardCentered(cardEl)
      STEPS.forEach((s) => { const t = s.target(); if (t) t.classList.remove('tour-target') })
    }
  }

  function endTour() {
    if (!tourEl) return
    markTourDone()
    STEPS.forEach((s) => { const t = s.target(); if (t) t.classList.remove('tour-target') })
    document.removeEventListener('keydown', tourKeyHandler)
    window.removeEventListener('resize', scheduleTourRender)
    window.removeEventListener('scroll', scheduleTourRender, true)
    if (tourRaf) { cancelAnimationFrame(tourRaf); tourRaf = 0 }
    tourEl.remove()
    tourEl = null
  }

  // Trigger on dashboard load (first time only). The island serves the page at
  // /dashboard.html — one of the web gate's own arms. THE M31/S3 HOME FLIP:
  // the app's own boot is "/" now (laneA.go's dispatch points the root at the
  // dashboard doc), so the path gate gains it — the first-run walk fires at
  // the app's boot exactly like the web's own home fires it.
  document.addEventListener('DOMContentLoaded', () => {
    if (!shouldShowTour()) return
    const p = location.pathname
    if (p !== '/' && p !== '/app' && p !== '/dashboard.html' && p !== '/dashboard') return
    // The AUTHED gate (the M11 refinement): the tour is the AUTHED first-run
    // walk — an unauthed boot's subject is the login gate (the overlay would
    // paint over the card at +1200ms, the wrong first impression). The stamp
    // is the serve-time truth (InjectShellState — one frame, zero JS).
    if (document.documentElement.getAttribute('data-desktop-authed') !== 'true') return
    // The account-age gate rides the CHROME CACHE (the router's /api/auth/me
    // arm answers offline from the me row's cache — the desktop's own law).
    fetch('/api/auth/me', { credentials: 'same-origin' })
      .then((r) => (r.ok ? r.json() : null))
      .then((body) => {
        if (location.pathname !== p) return
        const created = body?.user?.created_at
        if (created && Date.now() - new Date(created).getTime() > 14 * 24 * 3600 * 1000) {
          markTourDone()
          return
        }
        armTour(p)
      })
      .catch(() => armTour(p))
  })

  function armTour(p) {
    setTimeout(() => {
      if (location.pathname !== p) return
      if (document.querySelector('[data-fab-toggle]') || document.querySelector('.fab-stack')) {
        startTour()
      }
    }, 1200)
  }

  window.hibanaTour = { start: startTour, reset: () => { try { localStorage.removeItem(TOUR_KEY) } catch {} } }
})()
