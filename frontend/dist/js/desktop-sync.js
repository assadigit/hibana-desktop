// desktop-sync.js — the manual sync button + its proof modal (v0.1.6 — the
// owner ask: the physical, visible sync button whose modal proves the round:
// connecting to the Cloudflare server > upload > sync > the success panel —
// the user is 100% sure the boards are synced and will not vanish).
// v0.1.8 — the owner ask: "next to sprints and labels, but colored (fill
// colored)": the button is now the LABELED fill-colored CTA pill after Labels
// (this file also paints its visible label per language, like the aria).
// v0.1.12 — the refresh-round reflex (the owner ask: "deleted something from
// hibana, clicked sync on the app, but it didn't got deleted"): the round
// outcome now carries `pulled` (the boards whose pull was a live 200 — the
// mirror rows that MOVED), the ok panel names it, and closing the modal
// reloads the island so the pulled cloud truth — the deletion included —
// reaches the VISIBLE board. pulled=0 reloads NOTHING (the screen was already
// the truth); the toolbar's own Refresh button (desktop-refresh.js) is the
// same reflex as an always-there affordance.
// GENERATED FILE — do not hand-edit (guide §3.3.4): emitted by scripts/sync-island.mjs
// into frontend/dist/js/ and checksummed in frontend/island.checksums.json.
(function () {
  'use strict'

  // The desktop-owned strings. The island's dictionaries are pin-verbatim copies
  // (they carry no sync keys — verified @ the pin), so this EN/FA pair is the
  // modal's own; i18n.js owns html[lang], and localize() reads it live.
  var STR = {
    en: {
      btn: 'Sync now',
      btnLabel: 'Sync',
      title: 'Sync with Hibana cloud',
      connect: 'Connecting to Cloudflare server',
      upload: 'Uploading changes',
      sync: 'Syncing boards',
      okTitle: 'Everything synced',
      okBody: 'Your boards are saved on the Hibana cloud — they will not vanish.',
      uploaded: '{u} change(s) uploaded',
      noneWaiting: 'no changes were waiting — every edit saves live',
      updated: '{n} change(s) received from the cloud — the board shows them when you close this.',
      projectsNote: '{p} project(s) · {b} board(s) checked',
      okTime: 'last synced {t}',
      warnTitle: 'Synced — some changes still uploading',
      busyTitle: 'A sync is already running.',
      sessionTitle: 'Your session expired — sign in again.',
      unreachableTitle: 'Cannot reach hibana.ir — check your connection.',
      errTitle: 'Sync failed',
      notWired: 'The desktop bridge is not wired — restart the app.',
      retry: 'Try again',
      done: 'Done',
      close: 'Close',
      // S14 (spec §8.5) — the sheet's data sections + the quiet line.
      detailsTitle: 'Sync details',
      lastSync: 'Last synced {t}',
      neverSynced: 'Never synced yet',
      areaKanban: 'Kanban',
      areaTodo: 'To-do',
      areaNotes: 'Notes',
      areaIdeas: 'Ideas',
      cards: 'cards',
      todoItems: 'tasks',
      noteItems: 'notes',
      ideaItems: 'ideas',
      waiting: '{n} waiting',
      heldTitle: 'Waiting to send',
      heldNote: 'These changes are saved on this computer and upload automatically — they will not vanish.',
      deadTitle: "Couldn't sync",
      conflictsTitle: 'Needs your attention',
      conflictDeleted: 'Deleted on the server while edited here.',
      restore: 'Restore as new',
      discard: 'Discard',
      lineSaved: 'Everything is saved',
      lineWaiting: '{n} change(s) waiting to send',
      lineOffline: 'Offline — changes are saved on this computer',
      // M4/G11 — the sheet's pending-upload line (the media queue's own count).
      mediaWaiting: '{n} image upload(s) waiting to send'
    },
    fa: {
      btn: 'همگام‌سازی',
      btnLabel: 'همگام‌سازی',
      title: 'همگام‌سازی با ابر هیبانا',
      connect: 'اتصال به سرور Cloudflare',
      upload: 'بارگذاری تغییرات',
      sync: 'همگام‌سازی تخته‌ها',
      okTitle: 'همه‌چیز همگام شد',
      okBody: 'تخته‌های شما در ابر هیبانا ذخیره شده‌اند — از بین نمی‌روند.',
      uploaded: '{u} تغییر بارگذاری شد',
      noneWaiting: 'تغییر منتظری نبود — هر ویرایش زنده ذخیره می‌شود',
      updated: '{n} تغییر از ابر هیبانا دریافت شد — با بستن این پنجره نمایش به‌روز می‌شود.',
      projectsNote: '{p} پروژه · {b} تخته بررسی شد',
      okTime: 'آخرین همگام‌سازی {t}',
      warnTitle: 'همگام شد — چند تغییر هنوز در حال بارگذاری است',
      busyTitle: 'یک همگام‌سازی دیگر در جریان است.',
      sessionTitle: 'نشست شما منقضی شد — دوباره وارد شوید.',
      unreachableTitle: 'اتصال به hibana.ir ممکن نیست — اتصال خود را بررسی کنید.',
      errTitle: 'همگام‌سازی ناموفق بود',
      notWired: 'پل دسکتاپ وصل نیست — برنامه را دوباره باز کنید.',
      retry: 'تلاش دوباره',
      done: 'انجام شد',
      close: 'بستن',
      // S14 (spec §8.5) — the sheet's data sections + the quiet line.
      detailsTitle: 'جزئیات همگام‌سازی',
      lastSync: 'آخرین همگام‌سازی {t}',
      neverSynced: 'هنوز همگام‌سازی نشده',
      areaKanban: 'کانبان',
      areaTodo: 'کارهای روزانه',
      areaNotes: 'یادداشت‌ها',
      areaIdeas: 'ایده‌ها',
      cards: 'کارت',
      todoItems: 'کار',
      noteItems: 'یادداشت',
      ideaItems: 'ایده',
      waiting: '{n} در انتظار',
      heldTitle: 'در انتظار ارسال',
      heldNote: 'این تغییرات روی این رایانه ذخیره شده‌اند و به‌طور خودکار بارگذاری می‌شوند — از بین نمی‌روند.',
      deadTitle: 'همگام‌سازی انجام نشد',
      conflictsTitle: 'نیاز به توجه شما',
      conflictDeleted: 'روی سرور حذف شده در حالی که اینجا ویرایش شده بود.',
      restore: 'بازگردانی به‌عنوان جدید',
      discard: 'دور انداختن',
      lineSaved: 'همه‌چیز ذخیره شده',
      lineWaiting: '{n} تغییر در انتظار ارسال',
      lineOffline: 'آفلاین — تغییرات روی این رایانه ذخیره شدند',
      // M4/G11 — the sheet's pending-upload line (the media queue's own count).
      mediaWaiting: '{n} بارگذاری تصویر در انتظار ارسال'
    }
  }

  function lang() { return document.documentElement.lang === 'fa' ? 'fa' : 'en' }
  function t(key) { return (STR[lang()] && STR[lang()][key]) || STR.en[key] || key }
  function fmt(key, map) {
    var s = t(key)
    for (var k in map) s = s.split('{' + k + '}').join(String(map[k]))
    return s
  }

  // The step marks: the small ring while active, check/cross at the ends.
  // M32/S4 (item 6): EXCHANGE replaces the old REFRESH var — the sync modal's
  // warn/pending panel icon was the LAST desktop-sync.js use of the byte-
  // identical circular arrows (the toolbar Refresh pill's twin — the audit's
  // item-6 class); the panel's own metaphor is push+pull now, matching the
  // Sync CTA + the web's syncing badge. The hero step glyphs (connect cloud /
  // upload / orbit / ok / err) keep their own shapes, as they always did.
  var SPIN = '<span class="db-sync-spin" aria-hidden="true"></span>'
  var CHECK = '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M20 6L9 17l-5-5"/></svg>'
  var CROSS = '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M18 6L6 18M6 6l12 12"/></svg>'
  var EXCHANGE = '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M8 3v14"/><path d="M4.5 6.5 8 3l3.5 3.5"/><path d="M16 21V7"/><path d="M12.5 17.5 16 21l3.5-3.5"/></svg>'

  // The bridge resolver — the same defensive chain desktop-login.js/-theme.js
  // use (all generated + drift-controlled; the duplication is by design).
  function pick(root, keys) {
    let cur = root
    for (let i = 0; i < keys.length; i++) {
      if (cur == null || typeof cur !== 'object') return null
      cur = cur[keys[i]]
    }
    return typeof cur === 'function' ? cur : null
  }
  function resolveBoundMethod(name) {
    let fn = pick(window, ['go', 'desktop', 'API', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'api', name])
    if (fn) return fn
    fn = pick(window, ['gohibana', 'API', name])
    if (fn) return fn
    const go = window.go
    if (go && typeof go === 'object') {
      for (const pkg of Object.keys(go)) {
        fn = pick(go[pkg], ['API', name]) || pick(go[pkg], ['api', name])
        if (fn) return fn
      }
    }
    return null
  }

  function ready(fn) {
    if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', fn)
    else fn()
  }

  ready(function () {
    var btn = document.getElementById('db-sync-button')
    var dlg = document.getElementById('db-sync-dialog')
    if (!btn || !dlg || typeof dlg.showModal !== 'function') return

    var stepsEl = document.getElementById('db-sync-steps')
    var btnLabel = document.getElementById('db-sync-btn-label')
    var panel = document.getElementById('db-sync-panel')
    var panelIcon = panel ? panel.querySelector('.icon') : null
    var panelTitle = document.getElementById('db-sync-panel-title')
    var panelBody = document.getElementById('db-sync-panel-body')
    var closeBtn = document.getElementById('db-sync-close')
    var retryBtn = document.getElementById('db-sync-retry')
    var doneBtn = document.getElementById('db-sync-done')
    var syncing = false
    // v0.1.21 — THE COUNT BADGE (hibana-sync-status-spec §9): the toolbar Sync
    // button wears pending + failed cards, from the SAME tracker the cards'
    // badges paint from (the island's sync-state.js — ONE source: the button
    // and the cards can never disagree). Hidden at zero; the icon rotates while
    // the round runs OR any card is mid-sync.
    // M4 (offline-1to1 Phase 1, G14/D-05) — §9 IMPLEMENTED: pressing Sync now
    // moves every Pending and Failed card to Syncing TOGETHER, honestly. The
    // pending legs are already in flight (the mark only accelerates their
    // 500ms spin paint); the failed legs get their retry RE-RUN FIRST through
    // their own Retry pill — the tracker's own delegated click, exactly what
    // the pill's human click and the online-event resume drive — so every
    // card the mark paints "syncing" has a real write in flight and its own
    // settle coming: the ack the spinner promises is actually being sought
    // (spec §2's law kept). The v0.1.21 honest-deviation record is retired
    // by this implementation (markAllSyncingPerSpec9 below).
    var countEl = null
    var roundRunning = false
    var anyCardSyncing = false
    function paintCount(n) {
      if (!n && !countEl) return
      if (!countEl) {
        countEl = document.createElement('span')
        countEl.className = 'db-sync-count'
        countEl.setAttribute('aria-hidden', 'true')
        btn.appendChild(countEl)
      }
      countEl.textContent = String(n)
      countEl.hidden = !n
    }
    function paintSpin() {
      btn.classList.toggle('db-sync-running', roundRunning || anyCardSyncing)
    }
    var syncTracker = window.HibanaSyncState
    // v-S16 (decision 60 — THE TRACKER RE-BASE ONTO THE OUTBOX): with writes
    // flowing through the local API, the queued work lives in the outbox —
    // the count badge, the quiet line and the per-card badges read BOTH
    // sources (the tracker = the live legs; the outbox = the enqueued ops),
    // refreshed by the hibana:outbox event (every local write, every drain
    // round, every sheet action fires it).
    var outboxCounts = { waiting: 0, failed: 0, mediaWaiting: 0 }
    var outboxCards = {}
    function totalWaiting() {
      var n = syncTracker ? syncTracker.count() : 0
      // M4/G11 — the media lane's pending uploads count in the badge + the
      // quiet line (dead media already rides the failed count; the split
      // field keeps the whole-queue media count the S25 probe pins untouched).
      return n + outboxCounts.waiting + outboxCounts.failed + outboxCounts.mediaWaiting
    }
    function paintBadgeNodes(id, state) {
      var chips = window.HibanaChips
      if (!chips || !chips.syncBadgeHtml) return
      var sel = document.querySelectorAll('[data-sync-badge="' + id + '"]')
      for (var i = 0; i < sel.length; i++) sel[i].outerHTML = chips.syncBadgeHtml(id, state, false)
      var det = document.querySelectorAll('[data-sync-badge-detail="' + id + '"]')
      for (var j = 0; j < det.length; j++) det[j].outerHTML = chips.syncBadgeDetailHtml(id, state, false, null)
    }
    function applyOutbox(snap) {
      if (!snap) return
      outboxCounts.waiting = snap.waiting || 0
      outboxCounts.failed = snap.failed || 0
      outboxCounts.mediaWaiting = snap.mediaWaiting || 0
      outboxCards = {}
      var cards = snap.cards || []
      for (var i = 0; i < cards.length; i++) outboxCards[cards[i].id] = cards[i].state
      for (var id in outboxCards) paintBadgeNodes(id, outboxCards[id])
      paintCount(totalWaiting())
      updateLine()
    }
    var refreshOutbox = function () {
      var m = resolveBoundMethod('OutboxStatus')
      if (!m) return
      Promise.resolve(m()).then(applyOutbox, function () {})
    }
    if (syncTracker && typeof syncTracker.subscribe === 'function') {
      paintCount(totalWaiting())
      anyCardSyncing = !!(syncTracker.hasSyncing && syncTracker.hasSyncing())
      paintSpin()
      syncTracker.subscribe(function (n) {
        // A settle's own repaint may have overwritten an overlay badge —
        // the re-assert below repaints the outbox's cards after it.
        paintCount(totalWaiting())
        anyCardSyncing = !!(syncTracker.hasSyncing && syncTracker.hasSyncing())
        paintSpin()
        updateLine() // the S14 quiet line follows the SAME source (one truth)
        for (var id in outboxCards) paintBadgeNodes(id, outboxCards[id])
      })
    }
    if (window.runtime && typeof window.runtime.EventsOn === 'function') {
      window.runtime.EventsOn('hibana:outbox', function () { refreshOutbox() })
    }
    refreshOutbox()
    // The overlay's failed pills have no tracker retry closure (the dead
    // rows live in the OUTBOX) — clicking one opens the sheet where the
    // Retry affordance actually lives. Delegated AFTER sync-state's own
    // handler (a no-op for cards it does not know), the closest safe arm.
    document.addEventListener('click', function (e) {
      var pill = e.target && e.target.closest ? e.target.closest('[data-sync-retry]') : null
      if (pill && outboxCards[pill.getAttribute('data-sync-retry')] === 'failed') {
        e.preventDefault()
        e.stopPropagation()
        if (btn) btn.click()
      }
    })
    // v0.1.13 — the sound round's hero (the owner ask: "also in modal i want
    // syncing animation with icons and animation"): the living emblem above
    // the step rows. data-stage follows the round's ACTIVE step (connect /
    // upload / sync — morphing the central glyph + the choreography), and
    // data-kind settles it on the outcome (ok / warn / err — the ok pop, the
    // danger tint). setStage/setKind below own every flip; the CSS owns every
    // keyframe (prefers-reduced-motion respected).
    var hero = document.getElementById('db-sync-hero')
    function setStage(name) { if (hero) hero.setAttribute('data-stage', name) }
    function setKind(kind) { if (hero) hero.setAttribute('data-kind', kind) }
    // v0.1.12 — the pulled-boards reflex: set when an ok round MOVED mirror
    // rows (out.pulled > 0 — the cloud changed under the island's boot-time
    // render), consumed by the modal's close listener (Done or Esc) so the
    // reload lands AFTER the user reads the success panel, never under it.
    var needsReload = false

    function setText(id, text) { var el = document.getElementById(id); if (el) el.textContent = text }

    function localize() {
      btn.setAttribute('aria-label', t('btn'))
      btn.setAttribute('title', t('btn'))
      if (btnLabel) btnLabel.textContent = t('btnLabel')
      setText('db-sync-title', t('title'))
      var rows = stepsEl ? stepsEl.querySelectorAll('li[data-step]') : []
      for (var i = 0; i < rows.length; i++) {
        var label = rows[i].querySelector('.db-sync-label')
        var key = rows[i].getAttribute('data-step')
        if (label && key) label.textContent = t(key)
      }
      if (closeBtn) closeBtn.textContent = t('close')
      if (retryBtn) retryBtn.textContent = t('retry')
      if (doneBtn) doneBtn.textContent = t('done')
      setText('db-sync-details-title', t('detailsTitle'))
      setText('db-sync-held-title', t('heldTitle'))
      setText('db-sync-held-note', t('heldNote'))
      setText('db-sync-dead-title', t('deadTitle'))
      setText('db-sync-conflicts-title', t('conflictsTitle'))
      updateLine()
    }

    function setStep(name, state, note) {
      if (!stepsEl) return
      var li = stepsEl.querySelector('li[data-step="' + name + '"]')
      if (!li) return
      li.setAttribute('data-state', state)
      var mark = li.querySelector('.db-sync-mark')
      if (mark) {
        if (state === 'active') mark.innerHTML = SPIN
        else if (state === 'done') mark.innerHTML = CHECK
        else if (state === 'failed') mark.innerHTML = CROSS
        else mark.innerHTML = ''
      }
      // The server-minted detail lines ride under the step row (English by
      // nature — they are live facts, not UI chrome). An UNDEFINED note keeps
      // the existing one (the success belt only refreshes the states — it must
      // never wipe the details the events painted); an EMPTY string hides it
      // (an active step carries no fact yet).
      var noteEl = li.querySelector('.db-sync-note')
      if (!noteEl) {
        noteEl = document.createElement('span')
        noteEl.className = 'db-sync-note'
        li.appendChild(noteEl)
      }
      if (typeof note === 'undefined') {
        // keep the painted note (state-only refresh)
      } else if (note) { noteEl.textContent = note; noteEl.hidden = false }
      else noteEl.hidden = true
    }

    function showPanel(kind, title, body, retryable) {
      if (!panel) return
      if (kind === 'ok' && panelIcon) panelIcon.outerHTML = CHECK
      else if (kind === 'warn' && panelIcon) panelIcon.outerHTML = EXCHANGE
      else if (kind === 'err' && panelIcon) panelIcon.outerHTML = CROSS
      panelIcon = panel ? panel.querySelector('.icon') : null
      panel.setAttribute('data-kind', kind)
      if (panelTitle) panelTitle.textContent = title
      if (panelBody) panelBody.textContent = body || ''
      panel.hidden = false
      if (retryBtn) retryBtn.hidden = !retryable
      if (doneBtn) doneBtn.hidden = kind !== 'ok'
      if (closeBtn) closeBtn.hidden = kind === 'ok'
    }

    function timeStr(iso) {
      var d = iso ? new Date(iso) : new Date()
      if (isNaN(d.getTime())) d = new Date()
      try { return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }) } catch (e) { return d.toString() }
    }

    function onDone(out) {
      syncing = false
      roundRunning = false
      paintSpin()
      paintStatus()
      if (!out || typeof out !== 'object') out = {}
      if (out.ok) {
        // Belt: the events may lag the promise (the same IPC, different lanes) —
        // a success verdict paints ALL steps done.
        setStep('connect', 'done')
        setStep('upload', 'done')
        setStep('sync', 'done')
        var note = out.uploaded > 0 ? fmt('uploaded', { u: out.uploaded }) : t('noneWaiting')
        var counts = fmt('projectsNote', { p: out.projects, b: out.boards })
        var when = fmt('okTime', { t: timeStr(out.at) })
        // v0.1.12 — the boards the round PULLED (live 200s — the mirror rows
        // that moved, deletions included) are named in the ok body, and the
        // close listener re-renders the board so they reach the SCREEN
        // (pulled=0 means nothing changed server-side — no reload, no claim).
        var refreshed = out.pulled > 0 ? fmt('updated', { n: out.pulled }) : ''
        if (refreshed) refreshed = ' · ' + refreshed
        needsReload = out.pulled > 0
        // v0.1.13 — the hero settles into the green verdict (the ok pop) and
        // the all-clear chime plays (cue #5: "when syncing complete" — the
        // sonic twin of this very panel; desktop-audio.js owns the synth).
        setKind('ok')
        if (window.hibanaAudio && typeof window.hibanaAudio.play === 'function') {
          window.hibanaAudio.play('sync')
        }
        showPanel('ok', t('okTitle'), t('okBody') + ' ' + note + refreshed + ' · ' + counts + ' · ' + when, false)
        return
      }
      if (out.code === 'busy') { setKind('err'); showPanel('err', t('busyTitle'), '', false); return }
      if (out.code === 'session') { setKind('err'); showPanel('err', t('sessionTitle'), '', false); return }
      if (out.code === 'unreachable') { setKind('err'); showPanel('err', t('unreachableTitle'), '', true); return }
      if (out.code === 'pending') { setKind('warn'); showPanel('warn', t('warnTitle'), out.message || '', true); return }
      setKind('err')
      showPanel('err', t('errTitle'), out.message || '', true)
    }

    function onReject() {
      syncing = false
      roundRunning = false
      paintSpin()
      setKind('err')
      showPanel('err', t('errTitle'), t('notWired'), false)
    }

    // M4/G14 — sync-status spec §9, the honest implementation (see the badge
    // note above). Called at every fresh round's start (the Sync press + the
    // modal's Try again — both are "pressing Sync" in §9's vocabulary).
    function markAllSyncingPerSpec9() {
      if (!syncTracker || typeof syncTracker.markAllSyncing !== 'function') return
      // The failed legs re-run FIRST, through their own Retry pill: the
      // delegated click drives the tracker's own track(id, retry) — the
      // exact path a human click on the pill drives. Outbox-overlay failures
      // (the dead rows in the sheet's list) have no tracker closure and no
      // tracker state, so their pills fall through untouched — the sheet's
      // Retry stays their affordance.
      if (typeof syncTracker.stateOf === 'function') {
        var pills = document.querySelectorAll('[data-sync-retry]')
        for (var i = 0; i < pills.length; i++) {
          var id = pills[i].getAttribute('data-sync-retry')
          if (id && syncTracker.stateOf(id) === 'failed') pills[i].click()
        }
      }
      syncTracker.markAllSyncing()
      paintCount(totalWaiting())
      anyCardSyncing = !!(syncTracker.hasSyncing && syncTracker.hasSyncing())
      paintSpin()
    }

    function run() {
      syncing = true
      roundRunning = true
      paintSpin()
      markAllSyncingPerSpec9()
      var syncNow = resolveBoundMethod('SyncNow')
      if (!syncNow) { onReject(); return }
      try {
        Promise.resolve(syncNow()).then(onDone, onReject)
      } catch (e) { onReject() }
    }

    function openSync() {
      localize()
      if (syncing) { dlg.showModal(); return } // reopen mid-round: the steps are live
      syncing = true
      needsReload = false // every fresh round re-earns its own reload verdict
      // v0.1.13 — every fresh round re-boots the hero too: connect stage, no
      // verdict yet (the ok pop/err tint from the previous round must never
      // leak into a new one).
      setStage('connect')
      setKind('')
      if (panel) panel.hidden = true
      if (retryBtn) retryBtn.hidden = true
      if (doneBtn) doneBtn.hidden = true
      if (closeBtn) closeBtn.hidden = false
      setStep('connect', 'pending')
      setStep('upload', 'pending')
      setStep('sync', 'pending')
      dlg.showModal()
      paintStatus()
      run()
    }

    btn.addEventListener('click', openSync)
    if (closeBtn) closeBtn.addEventListener('click', function () { dlg.close() })
    if (doneBtn) doneBtn.addEventListener('click', function () { dlg.close() })
    // S233: the corner ✕ — the Close/Done buttons' twin (the round continues
    // Go-side if closed mid-flight; the close listener below still honors the
    // pulled-boards reload verdict).
    var xBtn = document.getElementById('db-sync-x')
    if (xBtn) xBtn.addEventListener('click', function () { dlg.close() })
    if (retryBtn) retryBtn.addEventListener('click', function () {
      if (panel) panel.hidden = true
      if (retryBtn) retryBtn.hidden = true
      if (doneBtn) doneBtn.hidden = true
      if (closeBtn) closeBtn.hidden = false
      setStage('connect')
      setKind('')
      setStep('connect', 'pending')
      setStep('upload', 'pending')
      setStep('sync', 'pending')
      run()
    })

    // The Go shell's live step relay (main.go SetSyncEmit → EventsEmit
    // hibana:sync-progress {step, state, detail} — round.go's choreography).
    if (window.runtime && typeof window.runtime.EventsOn === 'function') {
      window.runtime.EventsOn('hibana:sync-progress', function (payload) {
        if (!payload || typeof payload !== 'object') return
        if (!dlg.open) return // a stale event after the modal closed — the round still finishes Go-side
        setStep(payload.step, payload.state, payload.detail || '')
        // v0.1.13 — the hero follows the round's ACTIVE step (the glyph morph
        // + the choreography); a done/failed step leaves the stage where the
        // round stands until the next active step or the outcome takes it.
        if (payload.state === 'active' && payload.step) setStage(payload.step)
      })
    }

    // v0.1.12 — the pulled-boards reflex's trigger: the native close event
    // fires on EVERY exit (the Done button, the Esc cancel) — exactly when
    // the user has finished reading the success panel. An ok round that
    // moved mirror rows (needsReload — the ok body said so) reloads the
    // island, so the cloud's truth — the deletion made on hibana.ir —
    // reaches the VISIBLE board. The same re-boot the toolbar's Refresh
    // button owns, earned by the round's own pulled count; nothing reloads
    // when nothing changed server-side.
    dlg.addEventListener('close', function () {
      if (!needsReload) return
      needsReload = false
      location.reload()
    })

    // v-S14 (spec §8.5) — THE QUIET STATUS LINE: "Everything is saved" /
    // "N change(s) waiting to send" / "Offline — changes are saved on this
    // computer", from the SAME tracker the Sync button's count badge reads
    // (one source: the button and the line can never disagree) +
    // navigator.onLine. A fixed-height span (the CSS reserves the row slot),
    // so no layout shift when the text changes.
    var lineEl = document.getElementById('db-sync-line')
    function lineText() {
      if (typeof navigator !== 'undefined' && navigator.onLine === false) return t('lineOffline')
      var n = totalWaiting() // v-S16: the tracker + the outbox (one truth)
      return n > 0 ? fmt('lineWaiting', { n: n }) : t('lineSaved')
    }
    function updateLine() {
      if (!lineEl) return
      lineEl.textContent = lineText()
    }
    if (lineEl) {
      updateLine()
      window.addEventListener('online', updateLine)
      window.addEventListener('offline', updateLine)
    }

    // v-S14 (spec §8.5) — THE SYNC DETAILS: the sheet's data sections,
    // painted from the Go SyncStatus binding (the last sync time, the
    // per-area counts, the NAMED held operations, the dead operations with
    // their Retry, and the "Needs your attention" conflicts with Restore as
    // new / Discard). Painted on modal open, after every round, and after
    // every action below. The three bindings resolve at CALL time like
    // SyncNow (the v0.1.1 parse-time snapshot lesson).
    var statusMethod = null
    function paintStatus() {
      if (refreshOutbox) refreshOutbox() // v-S16: sheet actions change the queue — the overlay follows
      if (!statusMethod) statusMethod = resolveBoundMethod('SyncStatus')
      if (!statusMethod) return
      Promise.resolve(statusMethod()).then(function (st) {
        if (!st || typeof st !== 'object') return
        var details = document.getElementById('db-sync-details')
        if (details) details.hidden = false
        var last = document.getElementById('db-sync-last')
        if (last) last.textContent = st.lastSyncAt ? fmt('lastSync', { t: timeStr(st.lastSyncAt) }) : t('neverSynced')
        var areasEl = document.getElementById('db-sync-areas')
        if (areasEl) {
          var labels = { kanban: 'areaKanban', todo: 'areaTodo', notes: 'areaNotes', ideas: 'areaIdeas' }
          var nouns = { kanban: 'cards', todo: 'todoItems', notes: 'noteItems', ideas: 'ideaItems' }
          var rows = ''
          var list = st.areas || []
          for (var i = 0; i < list.length; i++) {
            var a = list[i]
            var text = a.rows + ' ' + t(nouns[a.area])
            if (a.pending > 0) text += ' · ' + fmt('waiting', { n: a.pending })
            rows += '<div class="db-sync-area"><span class="db-sync-area-name">' + esc(t(labels[a.area])) + '</span><span class="muted">' + esc(text) + '</span></div>'
          }
          areasEl.innerHTML = rows
        }
        // M4/G11 — the pending-uploads line: the media queue's own count,
        // named beside the areas (the sheet's visible arm of the badge +
        // quiet-line truth).
        var mediaEl = document.getElementById('db-sync-media')
        if (mediaEl) {
          var mediaN = st.media || 0
          mediaEl.hidden = !mediaN
          if (mediaN) mediaEl.textContent = fmt('mediaWaiting', { n: mediaN })
        }
        var heldEl = document.getElementById('db-sync-held')
        if (heldEl) {
          var held = st.pendingOps || []
          heldEl.hidden = held.length === 0
          listOps('db-sync-held-list', held, false)
        }
        var deadEl = document.getElementById('db-sync-dead')
        if (deadEl) {
          var dead = st.deadOps || []
          deadEl.hidden = dead.length === 0
          listOps('db-sync-dead-list', dead, true)
        }
        var confEl = document.getElementById('db-sync-conflicts')
        if (confEl) {
          var conflicts = st.conflicts || []
          confEl.hidden = conflicts.length === 0
          var ul = document.getElementById('db-sync-conflicts-list')
          if (ul) {
            var html = ''
            for (var j = 0; j < conflicts.length; j++) {
              var c = conflicts[j]
              var label = (c.title ? c.title : c.entity + ' ' + c.entityId)
              html += '<li class="db-sync-op"><span class="db-sync-op-name">' + esc(label) + '</span>' +
                '<span class="muted small">' + esc(t('conflictDeleted')) + '</span>' +
                '<span class="db-sync-op-actions">' +
                '<button type="button" class="btn small" data-sync-conflict="restore" data-sync-conflict-id="' + c.id + '">' + esc(t('restore')) + '</button> ' +
                '<button type="button" class="btn ghost small" data-sync-conflict="discard" data-sync-conflict-id="' + c.id + '">' + esc(t('discard')) + '</button>' +
                '</span></li>'
            }
            ul.innerHTML = html
          }
        }
      }, function () { /* the binding rejected (not wired) — the sections stay hidden */ })
    }
    // listOps paints one op list; withRetry adds the Retry button (the dead
    // list's affordance — the row revives and ships immediately Go-side).
    function listOps(id, ops, withRetry) {
      var ul = document.getElementById(id)
      if (!ul) return
      var html = ''
      for (var i = 0; i < ops.length; i++) {
        var o = ops[i]
        var label = o.entity + ' ' + o.entityId
        var note = o.lastError ? o.lastError : ''
        html += '<li class="db-sync-op"><span class="db-sync-op-name">' + esc(label) + '</span>' +
          (note ? '<span class="muted small">' + esc(note) + '</span>' : '') +
          (withRetry ? '<span class="db-sync-op-actions"><button type="button" class="btn small" data-sync-retry-op="' + o.seq + '">' + esc(t('retry')) + '</button></span>' : '') +
          '</li>'
      }
      ul.innerHTML = html
    }
    // esc keeps server-shaped strings (titles, errors) out of the markup.
    function esc(v) {
      return String(v == null ? '' : v).replace(/[&<>"']/g, function (ch) {
        return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[ch]
      })
    }
    // The sheet's actions (delegated): Retry revives a dead op (it ships
    // immediately Go-side — one drain round); Restore-as-new re-creates the
    // conflicted item from the local copy with a NEW id (the create enqueues
    // and ships — the visible round runs so the user sees it land); Discard
    // drops the local copy. Every action refreshes the sheet.
    document.addEventListener('click', function (e) {
      var btn = e.target && e.target.closest ? e.target.closest('[data-sync-retry-op], [data-sync-conflict]') : null
      if (!btn) return
      if (btn.hasAttribute('data-sync-retry-op')) {
        var seq = parseInt(btn.getAttribute('data-sync-retry-op'), 10)
        var m = resolveBoundMethod('RetryOutboxOp')
        if (m) Promise.resolve(m(seq)).then(paintStatus, paintStatus)
        return
      }
      var action = btn.getAttribute('data-sync-conflict')
      var cid = parseInt(btn.getAttribute('data-sync-conflict-id'), 10)
      var m2 = resolveBoundMethod('ResolveConflictAction')
      if (!m2) return
      btn.disabled = true
      Promise.resolve(m2(cid, action)).then(function () {
        paintStatus()
        if (action === 'restore') {
          // The restored item ships NOW: the visible round (the steps re-run
          // and the panel names the upload — the user sees the restore land).
          if (!syncing) {
            needsReload = true
            run()
          }
        }
      }, function () { btn.disabled = false; paintStatus() })
    })

    // Live language flips (i18n.js owns html[lang]) — relabel the surfaces.
    localize()
    try {
      new MutationObserver(localize).observe(document.documentElement, { attributes: true, attributeFilter: ['lang'] })
    } catch (e) { /* no observer — the labels stay at the open-time language */ }
  })
})()
