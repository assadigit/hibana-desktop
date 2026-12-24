// mcp-settings.js — MCP v2 Phase 4 (HIBANA-MCP-TOKENS-SPEC §13): the verb-matrix
// token editor + the merged Activity timeline with undo.
//
// ONE Alpine component (the settings-page.js __hibanaPage registration pattern:
// alpine:init for the hard load + the mount callback for soft nav — last-wins
// double registration is safe). Talks ONLY to the session-authed
// /api/mcp-settings/* admin API (the §12 endpoints: grants accept/return the
// normalized verb matrix, /activity is the merged journal+audit timeline with
// cursor pagination, /activity/:id/undo rides the 200/409/410 contract);
// never holds or logs a token secret beyond the once-only creation/rotation
// reveal view.
(() => {
  // §7.1/§7.3: the eight areas with per-area verb availability (mirrors the
  // engine's WRITABLE_AREAS/HARD_DELETABLE_AREAS — the server re-normalizes,
  // the UI just renders what can exist).
  const AREAS = [
    { key: 'projects', labelKey: 'mcp.areaProjects', global: false, writable: true, hardDeletable: false, statusFlag: true },
    { key: 'tasks', labelKey: 'mcp.areaTasks', global: false, writable: true, hardDeletable: true },
    { key: 'todo', labelKey: 'mcp.areaTodo', global: true, writable: true, hardDeletable: true },
    { key: 'ideas', labelKey: 'mcp.areaIdeas', global: true, writable: true, hardDeletable: true },
    { key: 'notes', labelKey: 'mcp.areaNotes', global: true, writable: true, hardDeletable: true },
    { key: 'sticky', labelKey: 'mcp.areaSticky', global: true, writable: true, hardDeletable: true },
    { key: 'calendar', labelKey: 'mcp.areaCalendar', global: true, writable: false, hardDeletable: false },
    { key: 'tags', labelKey: 'mcp.areaTags', global: true, writable: false, hardDeletable: false },
  ]
  const KINDS = ['create', 'update', 'move', 'soft_delete', 'hard_delete', 'status_change', 'undo']
  const EXPIRIES = [
    { days: 7, key: 'mcp.exp7' },
    { days: 30, key: 'mcp.exp30' },
    { days: 90, key: 'mcp.exp90' },
    { days: 365, key: 'mcp.exp365' },
    { days: 0, key: 'mcp.expNever' },
  ]

  // T9 preset shapes (the server's PRESET_VERBS, mirrored client-side so the
  // editor can fill the grid instantly; the grant service re-normalizes on save).
  const PRESET_VERBS = {
    nothing: {},
    readonly: {
      projects: { read: true }, tasks: { read: true }, todo: { read: true }, ideas: { read: true },
      notes: { read: true }, sticky: { read: true }, calendar: { read: true }, tags: { read: true },
    },
    kanban: {
      projects: { read: true, write: true }, tasks: { read: true, write: true },
    },
    full: {
      projects: { read: true, write: true },
      tasks: { read: true, write: true, soft_delete: true },
      todo: { read: true, write: true, soft_delete: true },
      ideas: { read: true, write: true, soft_delete: true },
      notes: { read: true, write: true, soft_delete: true },
      sticky: { read: true, write: true, soft_delete: true },
      calendar: { read: true }, tags: { read: true },
    },
  }

  const t = (key, fallback) => {
    const s = window.hibanaI18n ? window.hibanaI18n.t(key) : null
    return s && s !== key ? s : fallback
  }
  const esc = (s) => String(s == null ? '' : s).replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c])
  // Persian→Latin digits (the FA date inputs accept both spellings).
  const faDig = (s) => String(s == null ? '' : s).replace(/[۰-۹]/g, (d) => '۰۱۲۳۴۵۶۷۸۹'.indexOf(d))

  async function api(path, opts) {
    const r = await fetch('/api/mcp-settings' + path, {
      ...opts,
      headers: { 'Content-Type': 'application/json', ...(opts && opts.headers ? opts.headers : {}) },
    })
    // The body parses on EVERY status — the undo sheet reads the 409/410 bodies
    // (detail + what changed); null only when there is no JSON to read.
    const body = await r.json().catch(() => ({}))
    return { ok: r.ok, status: r.status, body }
  }

  /** A full all-false matrix (8 areas × 5 verbs). */
  function blankMatrix() {
    const m = {}
    for (const a of AREAS) m[a.key] = { read: false, write: false, soft_delete: false, hard_delete: false, status_change: false }
    return m
  }
  /** Overlay a preset's sparse shape onto a fresh full matrix. */
  function matrixFromPreset(preset) {
    const m = blankMatrix()
    const shape = PRESET_VERBS[preset] || {}
    for (const area of Object.keys(shape)) {
      if (!m[area]) continue
      for (const verb of Object.keys(shape[area])) m[area][verb] = !!shape[area][verb]
    }
    return m
  }
  /** The §12 wire shape: sparse { area: { verb: true } } — only what is on. */
  function sparseVerbs(matrix) {
    const out = {}
    for (const area of Object.keys(matrix)) {
      const on = {}
      for (const verb of Object.keys(matrix[area])) if (matrix[area][verb]) on[verb] = true
      if (Object.keys(on).length) out[area] = on
    }
    return out
  }
  /** The detail endpoint's normalized matrix → the editor's full matrix. */
  function matrixFromApi(verbs) {
    const m = blankMatrix()
    if (!verbs || typeof verbs !== 'object') return m
    for (const area of Object.keys(verbs)) {
      if (!m[area] || !verbs[area] || typeof verbs[area] !== 'object') continue
      for (const verb of Object.keys(m[area])) {
        if (typeof verbs[area][verb] === 'boolean') m[area][verb] = verbs[area][verb]
      }
    }
    return m
  }

  /** The dialog labels ride data-i18n but Alpine renders them AFTER i18n's static
   *  pass — walk the open modal's [data-i18n] once it exists (setTimeout 0 lands
   *  after Alpine's microtask render). Missing keys keep the inline EN fallback,
   *  elements with children (labels wrapping inputs) are never wiped — the same
   *  guards i18n.js's localize loop uses. */
  function localizeDialog() {
    window.setTimeout(() => {
      const trans = window.hibanaI18n ? window.hibanaI18n.t : null
      if (!trans) return
      document.querySelectorAll('.mcp-modal [data-i18n]').forEach((el) => {
        const key = el.dataset.i18n
        const s = trans(key)
        if (s && s !== key && !el.children.length) el.textContent = s
      })
    }, 0)
  }

  function blankEditor() {
    return {
      id: null, name: '', preset: 'readonly',
      verbs: matrixFromPreset('readonly'),
      scope: 'all', projectIds: [],
      approval: 'direct', expiryDays: 90,
    }
  }

  // $t(key, fallback) — the same dictionary the data-i18n attributes read, for
  // strings Alpine builds at runtime (badge labels, dates). Registered with the
  // component on both load paths (last-wins, same source — harmless if another
  // page registers it too).
  function register(alpine) {
    if (alpine && alpine.magic) alpine.magic('t', () => (key, fallback) => t(key, fallback))
    if (alpine && alpine.data) alpine.data('mcpSettings', mcpComponent)
  }

  const mcpComponent = () => ({
      loaded: false,
      overview: null,
      grants: [],
      apps: [],
      pending: [],
      decided: {},
      projects: [],
      editing: null,        // the editor model (null = closed)
      reveal: null,         // { secret, name, url } — the ONCE view
      testing: null,        // { name, checks, running }
      working: false,
      flash: {},            // the T1 cascade animation marks (area:verb → true)

      // ---- the Activity tab state (§13) --------------------------------------
      showActivity: false,
      activity: [],
      activityLoaded: false,
      actBusy: false,
      actSeq: 0,            // the stale-response guard: the latest issued request wins (v10)
      actCursor: null,
      actMore: false,
      filters: { actor: '', grantId: '', area: '', kind: '', result: '', from: '', to: '' },
      actCal: 'gregorian',   // the dual-calendar date filter's active face
      undoSheet: null,       // { entry, conflict, working }

      i18n: 0, // M44/I04: bumped when the language resolves — the $t bindings
      // that evaluate at Alpine init (before the lazy FA dict lands) re-render on it.
      // tL reads the tick (the void-this.i18n idiom — the house pattern): a plain
      // $t call has NO reactive dep, so its binding never re-evaluates once the
      // dictionary lands; tL's read of the tick gives every label its re-render.
      tL(k, f) { void this.i18n; return t(k, f) },
      async init() {
        document.addEventListener('hibana:i18n', () => { this.i18n++ })
        try { await window.hibanaI18n?.ready; this.i18n++ } catch { /* keep EN fallback */ }
        await this.refresh()
      },

      async refresh() {
        const [ov, gs, pd] = await Promise.all([api('/overview'), api('/grants'), api('/pending')])
        if (ov.ok) {
          this.overview = ov.body
          this.apps = ov.body.apps || []
        }
        if (gs.ok) {
          this.grants = gs.body.grants || []
          // M44/I02 (D-220): each grant's token rows ride the load — the delete
          // target (the trash button per ACTIVE token; revoked rows list muted).
          // The masked list endpoint is cheap (prefix/last4 only, no secrets).
          await Promise.all(this.grants.map(async (g) => {
            const toks = await api('/grants/' + g.id + '/tokens')
            g._tokens = toks.ok ? (toks.body.tokens || []) : []
          }))
        }
        if (pd.ok) this.pending = pd.body.pending || []
        this.loaded = true
        this.updateTabBadge()
      },

      /** M44/I02 (D-220): delete ONE token — the owner's order. The revoke
       *  endpoint is the delete (the row's hash lookup misses on the very next
       *  request; the row then lists with its Revoked badge, count drops). */
      async deleteToken(tk) {
        if (!window.confirm(t('mcp.tokenDeleteConfirm', 'Delete this token? It stops working immediately.'))) return
        const res = await api('/tokens/' + tk.id + '/revoke', { method: 'POST' })
        if (res.ok) {
          window.hibana?.toast(t('mcp.tokenDeleted', 'Token deleted'), 'ok')
          await this.refresh()
        } else {
          window.hibana?.toast(t('mcp.errGeneric', 'Something went wrong — try again'), 'err')
        }
      },

      /** §13: the reversibleNow badge on the AI Access tab (imperative — the
       *  tab bar sits outside the component's x-data scope). */
      updateTabBadge() {
        const el = document.getElementById('mcp-tab-badge')
        if (!el) return
        const n = this.overview && this.overview.reversibleNow ? this.overview.reversibleNow : 0
        el.textContent = String(n)
        el.hidden = !(n > 0)
      },

      grantNameOf(grantId) {
        const g = this.grants.find((x) => x.id === grantId)
        return g ? g.name : 'an agent'
      },
      pendingFromGrant(grantId) {
        return this.pending.filter((p) => p.grantId === grantId)
      },
      async decidePending(id, approve) {
        const res = await api('/pending/' + id + '/' + (approve ? 'approve' : 'reject'), { method: 'POST' })
        if (res.ok) {
          this.decided[id] = res.body.detail || (approve ? 'Applied.' : 'Rejected.')
          if (res.body.state === 'conflict') window.hibana?.toast(t('mcp.conflictPending', 'This item changed since the agent proposed it — review, then approve again or reject.'), 'err')
          else window.hibana?.toast(approve ? t('mcp.approved', 'Approved and applied') : t('mcp.rejected', 'Rejected'), 'ok')
          await this.refresh()
        }
      },
      async decideGrant(grantId, approve) {
        const res = await api('/pending/grant/' + grantId + '/bulk', { method: 'POST', body: JSON.stringify({ approve }) })
        if (res.ok) {
          window.hibana?.toast(t('mcp.bulkDone', 'Done') + ' (' + (res.body.count ?? 0) + ')', 'ok')
          await this.refresh()
        }
      },

      async revokeApp(grantId) {
        if (!window.confirm(t('mcp.revokeAppConfirm', 'Disconnect this app? It stops working immediately.'))) return
        this.working = true
        const res = await api('/apps/' + grantId + '/revoke', { method: 'POST' })
        this.working = false
        if (res.ok) {
          window.hibana?.toast(t('mcp.appDisconnected', 'App disconnected'), 'ok')
          await this.refresh()
        }
      },

      async toggleEnabled() {
        if (!this.overview) return
        this.working = true
        const res = await api('/enabled', { method: 'PUT', body: JSON.stringify({ enabled: !this.overview.enabled }) })
        this.working = false
        if (res.ok) {
          this.overview.enabled = res.body.enabled
          window.hibana?.toast(t('mcp.savedSwitch', 'Saved'), 'ok')
        } else {
          window.hibana?.toast(t('mcp.errGeneric', 'Something went wrong — try again'), 'err')
        }
      },

      // ---- token editor (§13: the verb matrix) --------------------------------
      async newToken() {
        const pr = await api('/projects')
        this.projects = pr.ok ? pr.body.projects || [] : []
        this.reveal = null
        this.editing = blankEditor()
        localizeDialog()
      },

      async editToken(id) {
        const g = this.grants.find((x) => x.id === id)
        if (!g) return
        const pr = await api('/projects')
        this.projects = pr.ok ? pr.body.projects || [] : []
        const toks = await api('/grants/' + id + '/tokens')
        const token = toks.ok && toks.body.tokens && toks.body.tokens[0] ? toks.body.tokens[0] : null
        this.reveal = null
        this.editing = {
          id: g.id,
          name: g.name,
          preset: 'custom',
          verbs: blankMatrix(),
          scope: 'all', projectIds: [],
          approval: g.mode === 'approval' ? 'approval' : 'direct',
          expiryDays: 90,
          _token: token, _summary: g.summary, _status: g.status, _expiresAt: g.expiresAt,
        }
        localizeDialog()
        // The precise matrix + scope come from the detail endpoint (§12: the
        // normalized matrix + the v1 view for display).
        const detail = await api('/grants/' + id + '/detail')
        if (detail.ok) {
          this.editing.verbs = matrixFromApi(detail.body.verbs)
          this.editing.scope = detail.body.scope || 'all'
          this.editing.projectIds = detail.body.projectIds || []
          // Keep the grant's horizon on edit: never-expiring stays never, a
          // live expiry re-anchors to today at its remaining length.
          const iso = g.expiresAt
          this.editing.expiryDays = iso ? Math.max(1, Math.ceil((new Date(iso).getTime() - Date.now()) / 86400000)) : 0
          if (detail.body.approval) this.editing.approval = detail.body.approval
          if (detail.body.name) this.editing.name = detail.body.name
        }
      },

      /** T1 in the UI: checking a box auto-checks its prerequisites; unchecking
       *  removes dependents. The row cells that flip get the pulse animation. */
      setVerb(area, verb, val) {
        const m = this.editing.verbs[area]
        if (!m) return
        m[verb] = val
        const flipped = [area + ':' + verb]
        if (val) {
          if (verb === 'write' && !m.read) { m.read = true; flipped.push(area + ':read') }
          if ((verb === 'soft_delete' || verb === 'hard_delete')) {
            if (!m.write) { m.write = true; flipped.push(area + ':write') }
            if (!m.read) { m.read = true; flipped.push(area + ':read') }
          }
        } else {
          if (verb === 'read') {
            if (m.write) { m.write = false; flipped.push(area + ':write') }
            if (m.soft_delete) { m.soft_delete = false; flipped.push(area + ':soft_delete') }
            if (m.hard_delete) { m.hard_delete = false; flipped.push(area + ':hard_delete') }
          }
          if (verb === 'write') {
            if (m.soft_delete) { m.soft_delete = false; flipped.push(area + ':soft_delete') }
            if (m.hard_delete) { m.hard_delete = false; flipped.push(area + ':hard_delete') }
          }
        }
        this.editing.preset = 'custom'
        for (const f of flipped) this.flash[f] = true
        setTimeout(() => { this.flash = {} }, 700)
      },

      applyPreset() {
        this.editing.verbs = matrixFromPreset(this.editing.preset)
        this.flash = {}
      },

      /** The GitHub-style effective-permission sentence (§13), plus the amber
       *  hard-delete warning line whenever any hard-delete box is checked. */
      summaryParts() {
        if (!this.editing) return { areas: [], hard: [], sentence: '', warn: false, anyOn: false, status: false, offAreas: [] }
        const e = this.editing
        const label = (k) => t('mcp.area' + k.charAt(0).toUpperCase() + k.slice(1), k)
        const reads = [], writes = [], softs = []
        for (const a of AREAS) {
          const m = e.verbs[a.key]
          if (!m) continue
          if (m.read) reads.push(a.key)
          if (m.write) writes.push(a.key)
          if (m.soft_delete) softs.push(a.key)
        }
        const hard = Object.keys(e.verbs).filter((k) => e.verbs[k].hard_delete)
        const status = !!e.verbs.projects.status_change
        const on = reads.length + writes.length + hard.length + (status ? 1 : 0) > 0
        const off = Object.keys(e.verbs).filter((k) => !reads.includes(k)).map(label)
        return { reads, writes, softs, hard, status, on, off,
          sentence: this.sentenceOf(reads, writes, softs, hard, status, on),
          warn: hard.length > 0 }
      },
      /** The GitHub-style effective-permission sentence (§13). The negative
       *  status line only reads when the token reaches projects at all. */
      sentenceOf(reads, writes, softs, hard, status, on) {
        if (!on) return t('mcp.sumNone', 'This token cannot do anything yet — check a box below.')
        const label = (k) => t('mcp.area' + k.charAt(0).toUpperCase() + k.slice(1), k)
        const list = (keys) => keys.map(label).join(t('mcp.sumComma', ', '))
        const parts = []
        if (reads.length) parts.push(t('mcp.sumRead', 'read') + ' ' + list(reads))
        if (writes.length) parts.push(t('mcp.sumWrite', 'change') + ' ' + list(writes))
        if (softs.length) parts.push(t('mcp.sumSoft', 'delete') + ' ' + list(softs) + ' (' + t('mcp.sumSoftRec', 'recoverable') + ')')
        if (hard.length) parts.push(t('mcp.sumHard', 'permanently delete') + ' ' + list(hard))
        if (status) parts.push(t('mcp.sumStatus', 'change project status'))
        let s = t('mcp.sumPrefix', 'This token can') + ' ' + parts.join(t('mcp.sumAnd', ' and '))
        if (!status && (this.editing.verbs.projects.read || this.editing.verbs.projects.write)) {
          s += '. ' + t('mcp.sumCantStatus', 'It cannot change project status.')
        }
        return s
      },

      async saveEditor() {
        const e = this.editing
        if (!e || !e.name.trim()) {
          window.hibana?.toast(t('mcp.errName', 'Give the token a name first'), 'err')
          return
        }
        if (e.scope === 'selected' && e.projectIds.length === 0) {
          window.hibana?.toast(t('mcp.errProjects', 'Pick at least one project'), 'err')
          return
        }
        // Keep the v1 columns honest (T2): the legacy flags mirror the matrix.
        let anyDelete = false
        for (const k of Object.keys(e.verbs)) { if (e.verbs[k].soft_delete || e.verbs[k].hard_delete) anyDelete = true }
        this.working = true
        const body = JSON.stringify({
          name: e.name.trim(), preset: e.preset, verbs: sparseVerbs(e.verbs),
          scope: e.scope, projectIds: e.projectIds,
          allowDelete: anyDelete, allowStatusChange: !!e.verbs.projects.status_change,
          approval: e.approval, expiryDays: e.expiryDays,
        })
        const res = e.id ? await api('/grants/' + e.id, { method: 'PATCH', body }) : await api('/grants', { method: 'POST', body })
        this.working = false
        if (!res.ok) {
          window.hibana?.toast(t('mcp.errGeneric', 'Something went wrong — try again'), 'err')
          return
        }
        const grantId = e.id || res.body.id
        if (!e.id || !e._token) {
          // fresh grant → mint the first token and reveal the secret ONCE
          const tok = await api('/grants/' + grantId + '/tokens', { method: 'POST' })
          if (tok.ok) {
            this.reveal = { secret: tok.body.secret, name: e.name.trim(), url: this.overview ? this.overview.url : '' }
          }
        } else {
          window.hibana?.toast(t('mcp.savedToken', 'Access updated — it applies immediately'), 'ok')
          this.editing = null
        }
        await this.refresh()
      },

      async rotateGrant(grantId) {
        if (!window.confirm(t('mcp.rotateConfirm', 'Replace the secret? The old one stops working immediately.'))) return
        const toks = await api('/grants/' + grantId + '/tokens')
        const token = toks.ok && toks.body.tokens && toks.body.tokens[0] ? toks.body.tokens[0] : null
        if (!token) {
          window.hibana?.toast(t('mcp.errNoToken', 'Create a token first'), 'err')
          return
        }
        this.working = true
        const res = await api('/tokens/' + token.id + '/rotate', { method: 'POST' })
        this.working = false
        if (res.ok) {
          const g = this.grants.find((x) => x.id === grantId)
          this.reveal = { secret: res.body.secret, name: g ? g.name : '', url: this.overview ? this.overview.url : '' }
          await this.refresh()
        } else {
          window.hibana?.toast(t('mcp.errGeneric', 'Something went wrong — try again'), 'err')
        }
      },

      async revokeGrant(id) {
        if (!window.confirm(t('mcp.revokeConfirm', 'Revoke this access? Its tokens stop working immediately.'))) return
        this.working = true
        const res = await api('/grants/' + id + '/revoke', { method: 'POST' })
        this.working = false
        if (res.ok) {
          window.hibana?.toast(t('mcp.revoked', 'Access revoked'), 'ok')
          await this.refresh()
        }
      },

      /** M45/B (D-227): the hard delete — the owner's order ("a delete button for each
       *  token created, completely visible"). Distinct from revoke: the grant AND its
       *  tokens leave the account entirely (the card disappears from the list); the
       *  button rides EVERY status — an expired/revoked card finally has its way out.
       *  api() prefixes /api/mcp-settings. */
      async deleteGrant(id) {
        if (!window.confirm(t('mcp.deleteConfirm', 'Delete this access permanently? Its tokens stop working immediately and it leaves the list.'))) return
        this.working = true
        const res = await api('/grants/' + id, { method: 'DELETE' })
        this.working = false
        if (res.ok) {
          window.hibana?.toast(t('mcp.deleted', 'Access deleted'), 'ok')
          await this.refresh()
        }
      },

      closeEditor() {
        this.editing = null
        this.reveal = null
      },

      // ---- test connectivity (§7.7) -------------------------------------------
      async runTest(id) {
        const g = this.grants.find((x) => x.id === id)
        if (!g || !g.activeTokens) {
          window.hibana?.toast(t('mcp.errNoToken', 'Create a token first'), 'err')
          return
        }
        const toks = await api('/grants/' + id + '/tokens')
        const token = toks.ok && toks.body.tokens && toks.body.tokens[0] ? toks.body.tokens[0] : null
        if (!token) return
        this.testing = { name: g.name, checks: [], running: true }
        const res = await api('/test/' + token.id, { method: 'POST' })
        this.testing = { name: g.name, checks: res.ok ? res.body.checks : [], running: false }
      },

      checkClass(state) {
        return state === 'pass' ? 'is-pass' : state === 'fail' ? 'is-fail' : 'is-skip'
      },
      checkMark(state) {
        return state === 'pass' ? '✓' : state === 'fail' ? '✕' : '–'
      },

      // ---- the Activity tab (§13, riding the §12 merged timeline) ---------------
      async openActivity() {
        this.showActivity = true
        await this.loadActivity(true)
      },
      closeActivity() {
        this.showActivity = false
      },
      /** The §12 query: actor/grantId/area/kind/result/from/to + cursor. */
      activityQuery(reset) {
        const f = this.filters
        const q = []
        const push = (k, v) => { if (v) q.push(k + '=' + encodeURIComponent(v)) }
        push('actor', f.actor); push('grantId', f.grantId); push('area', f.area)
        push('kind', f.kind); push('result', f.result)
        const from = this.filterIso(f.from, false), to = this.filterIso(f.to, true)
        if (from) q.push('from=' + encodeURIComponent(from))
        if (to) q.push('to=' + encodeURIComponent(to))
        if (!reset && this.actCursor) q.push('cursor=' + encodeURIComponent(this.actCursor))
        q.push('limit=50')
        return q.join('&')
      },
      /** The dual-calendar date filter → ISO (Shamsi inputs convert through the
       *  jalaali lib; a bare date is read in the ACTIVE calendar's face).
       *  `end` stamps the to-side at 23:59 so the day is inclusive. */
      filterIso(raw, end) {
        if (!raw) return null
        const norm = faDig(String(raw)).replace(/[.\/\s]+/g, '-').replace(/-+$/, '')
        let y = '', m = '1', d = '1'
        if (/^\d{4}-\d{1,2}-\d{1,2}$/.test(norm)) { const p = norm.split('-'); y = p[0]; m = p[1]; d = p[2] }
        else if (/^\d{4}-\d{1,2}$/.test(norm)) { const p = norm.split('-'); y = p[0]; m = p[1] }
        else if (/^\d{4}$/.test(norm)) { y = norm }
        else return null
        if (this.actCal === 'shamsi') {
          const j = window.__hibJalali ? window.__hibJalali.toGregorian(+y, +m, +d) : null
          if (!j) return null
          return new Date(Date.UTC(j.gy, j.gm - 1, j.gd, end ? 20 : 0, end ? 59 : 0)).toISOString()
        }
        const parsed = new Date(Date.UTC(+y, +m - 1, +d, end ? 20 : 0, end ? 59 : 0))
        return Number.isNaN(parsed.getTime()) ? null : parsed.toISOString()
      },
      async loadActivity(reset) {
        const seq = ++this.actSeq
        this.actBusy = true
        const res = await api('/activity?' + this.activityQuery(reset))
        // The stale-response guard (v10 — the dev ride 8e8poc5ko → dff6nlb9d race class):
        // two overlapping filter changes (the token select's @change + the who chip's
        // @click) fire two loadActivity(true) calls ~200ms apart; on worker latency the
        // EARLIER response can land LAST, and a last-write-wins overwrite re-rendered
        // agent rows onto the freshly-filtered user-only list. A superseded response is
        // dropped, never rendered.
        if (seq !== this.actSeq) return
        this.actBusy = false
        if (!res.ok) {
          window.hibana?.toast(t('mcp.errGeneric', 'Something went wrong — try again'), 'err')
          return
        }
        const entries = res.body.entries || []
        this.activity = reset ? entries : this.activity.concat(entries)
        this.activityLoaded = true
        this.actCursor = res.body.nextCursor || null
        this.actMore = !!this.actCursor
      },
      async applyFilters() {
        await this.loadActivity(true)
      },
      clearFilters() {
        this.filters = { actor: '', grantId: '', area: '', kind: '', result: '', from: '', to: '' }
        this.loadActivity(true)
      },
      async loadMoreActivity() {
        if (this.actCursor) await this.loadActivity(false)
      },
      activeFilterCount() {
        const f = this.filters
        return (f.actor ? 1 : 0) + (f.grantId ? 1 : 0) + (f.area ? 1 : 0) + (f.kind ? 1 : 0) + (f.result ? 1 : 0) + (f.from ? 1 : 0) + (f.to ? 1 : 0)
      },

      // the timeline row grammar (§12 entry shape → the §13 row)
      kindIcon(kind) {
        const paths = {
          create: 'M12 5v14M5 12h14',
          update: 'M17 3a2.8 2.8 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z',
          move: 'M8 7l-4 5 4 5M16 7l4 5-4 5',
          soft_delete: 'M3 6h18M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2M6 6l1 14a1 1 0 0 0 1 1h8a1 1 0 0 0 1-1l1-14',
          hard_delete: 'M3 6h18M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2M6 6l1 14a1 1 0 0 0 1 1h8a1 1 0 0 0 1-1l1-14M10 11v6M14 11v6',
          status_change: 'M12 8V4H8M4 4l4 4M12 16v4h4M20 20l-4-4',
          undo: 'M3 12a9 9 0 1 0 3-6.7M3 4v5h5',
          read: 'M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7Z M12 12a2.5 2.5 0 1 0 0 .01',
        }
        return paths[kind] || 'M12 8v4M12 15h.01M5 19h14a2 2 0 0 0 1.8-2.9l-7-12a2 2 0 0 0-3.6 0l-7 12A2 2 0 0 0 5 19Z'
      },
      actorBadge(e) {
        // §13's badge shapes: "agent · <grant name>" or "you · web/desktop" — the
        // user surface translates (the stored actor_label is the EN snapshot).
        if (e.actorType === 'user') {
          const l = e.actorLabel || ''
          const surface = /desktop/i.test(l) ? t('mcp.actDesktop', 'desktop') : t('mcp.actWeb', 'web')
          return { cls: 'is-user', text: t('mcp.actYou', 'you') + ' \u00b7 ' + surface }
        }
        const name = e.grantName || e.actorLabel || ''
        return { cls: 'is-agent', text: t('mcp.badgeAgent', 'agent') + (name ? ' \u00b7 ' + name : '') }
      },
      undoable(e) {
        if (e.source !== 'journal' || e.actorType !== 'agent') return false
        if (e.undoState !== 'open' && e.undoState !== 'conflicted') return false
        if (e.undoExpiresAt && new Date(e.undoExpiresAt).getTime() <= Date.now()) return false
        return true
      },
      undoStateLabel(e) {
        // agent rows only — user rows are not undoable BY DESIGN (T7: their trash
        // views cover recovery); a state label on every user row is noise.
        if (e.source !== 'journal' || e.actorType !== 'agent') return ''
        const s = e.undoState
        if (s === 'done') return t('mcp.undoDone', 'undone')
        if (s === 'expired') return t('mcp.undoExpired', 'undo window passed')
        if (s === 'not_undoable') return t('mcp.undoNA', 'not undoable')
        if (s === 'conflicted') return t('mcp.undoConflicted', 'changed since')
        return ''
      },
      /** Relative + absolute (Shamsi/Gregorian — T8's dual calendar). */
      dualTime(iso) {
        if (!iso) return { rel: '', abs: '', alt: '' }
        const d = new Date(iso)
        const fa = (document.documentElement.lang === 'fa')
        const primary = new Intl.DateTimeFormat(fa ? 'fa-IR-u-ca-persian' : undefined, { dateStyle: 'medium', timeStyle: 'short' }).format(d)
        const alt = new Intl.DateTimeFormat(fa ? 'en-US' : 'fa-IR-u-ca-persian', { dateStyle: 'medium', timeStyle: 'short' }).format(d)
        return { rel: this.timeAgo(iso), abs: primary, alt }
      },
      resultClass(e) {
        return e.result === 'ok' ? 'is-on' : e.result === 'denied' ? 'is-warn' : e.result === 'error' ? 'is-bad' : 'is-pend'
      },

      // ---- the undo confirm sheet (§13) ---------------------------------------
      openUndo(e) {
        // Null first so the template x-if TEARDOWN lands before the fresh object
        // (Alpine batches reactive effects — a plain object->object swap would not
        // re-create the subtree and the sheet's `s` alias would go stale).
        this.undoSheet = null
        setTimeout(() => {
          this.undoSheet = { entry: e, conflict: null, working: false }
          localizeDialog()
        }, 0)
      },
      closeUndo() {
        this.undoSheet = null
      },
      /** The sheet's provenance line per kind (§13: hard-deleted rows tell
       *  their story; soft deletes name the approval they rode on). */
      undoProvenance(e) {
        if (!e || e.source !== 'journal') return ''
        if (e.kind === 'hard_delete') return t('mcp.undoProvHard', 'Deleted immediately — the hard-delete permission skips approval; this log is the only recovery, for 7 days.')
        if (e.kind === 'soft_delete') return t('mcp.undoProvSoft', 'This delete went to trash after your approval — the trash keeps its own recovery window too.')
        return ''
      },
      /** before → after, plain: the changed fields with truncated values. */
      diffPairs(obj) {
        if (!obj || typeof obj !== 'object') return []
        const out = []
        for (const k of Object.keys(obj).slice(0, 12)) {
          let v = obj[k]
          if (v == null) v = '—'
          else if (typeof v === 'object') v = JSON.stringify(v)
          else v = String(v)
          if (v.length > 160) v = v.slice(0, 157) + '…'
          out.push({ k, v })
        }
        return out
      },
      async confirmUndo(force) {
        const sheet = this.undoSheet
        if (!sheet || sheet.working) return
        sheet.working = true
        const res = await api('/activity/' + sheet.entry.id + '/undo', { method: 'POST', body: JSON.stringify({ force: !!force }) })
        sheet.working = false
        if (res.ok) {
          window.hibana?.toast(res.body.detail || t('mcp.undoRestored', 'Restored'), 'ok')
          this.undoSheet = null
          await this.refresh()
          await this.loadActivity(true)
          return
        }
        const b = res.body || {}
        if (res.status === 409) {
          // the conflict flow: what changed + the force option (T4)
          sheet.conflict = { detail: b.detail || t('mcp.undoConflict', 'This item changed after the action.'), currentVersion: b.currentVersion || null, changed: b.changed || null }
          return
        }
        if (res.status === 410 || res.status === 404) {
          window.hibana?.toast(b.detail || t('mcp.undoGone', 'This entry can no longer be undone.'), 'err')
          this.undoSheet = null
          await this.loadActivity(true)
          return
        }
        window.hibana?.toast(t('mcp.errGeneric', 'Something went wrong — try again'), 'err')
      },

      // ---- helpers ----------------------------------------------------------------
      areasList: AREAS,
      kindsList: KINDS,
      expiryList: EXPIRIES,
      esc,
      fmtDate(iso) {
        if (!iso) return '—'
        try {
          const d = new Date(iso)
          const locale = (document.documentElement.lang === 'fa') ? 'fa-IR-u-ca-persian' : undefined
          return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' }).format(d)
        } catch {
          return iso
        }
      },
      timeAgo(iso) {
        if (!iso) return t('mcp.never', 'never')
        const ms = Date.now() - new Date(iso).getTime()
        if (ms < 60_000) return t('mcp.justNow', 'just now')
        if (ms < 3_600_000) return Math.floor(ms / 60_000) + ' ' + t('mcp.minAgo', 'min ago')
        if (ms < 86_400_000) return Math.floor(ms / 3_600_000) + ' ' + t('mcp.hAgo', 'h ago')
        return Math.floor(ms / 86_400_000) + ' ' + t('mcp.dAgo', 'd ago')
      },
      copyText(text) {
        const done = () => window.hibana?.toast(t('mcp.copied', 'Copied'), 'ok')
        if (navigator.clipboard && navigator.clipboard.writeText) {
          navigator.clipboard.writeText(text).then(done, done)
        } else {
          const ta = document.createElement('textarea')
          ta.value = text
          document.body.appendChild(ta)
          ta.select()
          try { document.execCommand('copy') } catch { /* best effort */ }
          document.body.removeChild(ta)
          done()
        }
      },
      // The ready-to-paste connection snippets (§7.2 step 8) — verified syntaxes
      // (Claude Code docs · Cursor docs · Codex CLI docs; see docs/mcp/CONNECT.md).
      snippets() {
        const url = this.reveal ? this.reveal.url : (this.overview ? this.overview.url : '')
        const s = this.reveal ? this.reveal.secret : ''
        return [
          {
            title: 'Claude Code',
            code: 'claude mcp add --transport http hibana ' + url + ' \\\n  --header "Authorization: Bearer ' + s + '"',
          },
          {
            title: 'Cursor / mcp.json',
            code: '{\n  "mcpServers": {\n    "hibana": {\n      "url": "' + url + '",\n      "headers": { "Authorization": "Bearer ' + s + '" }\n    }\n  }\n}',
          },
          {
            title: 'Codex (terminal)',
            code: 'export HIBANA_TOKEN=' + s + '\ncodex mcp add hibana --url ' + url + ' \\\n  --bearer-token-env-var HIBANA_TOKEN',
          },
        ]
      },
    })

  // Hard load: alpine:init fires before the DOM walk (this file loads before
  // alpine.min.js — the settings-page.js script-order contract).
  document.addEventListener('alpine:init', () => register(window.Alpine))
  // Soft nav: the page-def queue boot.js drains re-registers on the fresh shell
  // (alpine:init fired long ago on the dashboard — the invites precedent).
  const def = {
    name: 'mcp-settings',
    mount() {
      register(window.Alpine)
      return () => {}
    },
  }
  if (typeof window.__hibanaPage === 'function') window.__hibanaPage(def)
  else (window.__hibanaPageQueue = window.__hibanaPageQueue || []).push(def)
})()
