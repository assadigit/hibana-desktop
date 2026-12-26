    window.__hibanaPage = window.__hibanaPage || ((d) => (window.__hibanaPageQueue = window.__hibanaPageQueue || []).push(d))
    window.__hibanaPage({
      name: 'project',
      mount(ctx) {
        // The static page carries the id in the query (no build step — inline replace).
        const id = new URLSearchParams(location.search).get('id')
        // Guarded lookup — hibanaI18n.t returns the KEY itself when missing; never leak it.
        const _t = (k, f) => { const s = window.hibanaI18n?.t(k); return s && s !== k ? s : f }
        const body = document.getElementById('project-body')
        // S75 (QA sweep finding): a BARE /project.html (bookmarked without its ?id=)
        // used to fire hx-get /api/projects/__ID__ → a real 404 network request + console
        // error on every visit, handled only by the responseError path below. The mount
        // runs BEFORE htmx processes the load trigger (body-end page scripts execute via
        // nav.js's applyDef before DOMContentLoaded on hard loads; before htmx.process on
        // soft navs) — so stripping the hx-* attributes here prevents the request
        // outright. If a request ever raced through anyway, the 404 handler below still
        // catches it with the same message. NOTE: deliberately NOT htmx.remove() — that
        // removes the ELEMENT from the DOM (verified live), which would delete the
        // container this empty state renders into.
        if (body && !id) {
          body.removeAttribute('hx-get')
          body.removeAttribute('hx-trigger')
          body.classList.remove('htmx-request')
          const escS0 = (s) => String(s).replace(/[&<>]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;' })[c])
          body.innerHTML = '<div class="card" style="padding:2rem;text-align:center">' +
            '<p style="margin:0 0 1rem">' + escS0(_t('db.projectGone', "This project doesn't exist or was deleted")) + '</p>' +
            '<a class="btn small" href="/projects.html">' + escS0(_t('db.backToProjects', 'Back to projects')) + '</a></div>'
        }
        if (body && id) body.setAttribute('hx-get', `/api/projects/${id}`)

        // R4.2: Record this project visit for the command palette's "Recent" section.
        // Fires after the htmx swap renders the project HTML (title lives in the <h1>).
        if (id) {
          // P&T pack (Session 3): the check-in reset — ONE POST per page ENTRY, fired on
          // the FIRST successful swap of #project-body (the dedicated project page's own
          // load; a failed load never swaps, so it never stamps). The once-guard is the
          // pack's rule made mechanical: task edits, board moves, notes and the page's
          // later fragment refreshes land in OTHER requests (fetch flows or later
          // swaps) and can never re-fire this. The catch stays quiet by design — the
          // stamp is a non-critical reminder signal; the dashboard recomputes the due
          // list from the server on the next load either way.
          let checkInDone = false
          ctx.on('htmx:afterSwap', (e) => {
            if (e.target?.id !== 'project-body' && e.detail?.target?.id !== 'project-body') return
            if (!checkInDone) {
              checkInDone = true
              fetch('/api/projects/' + id + '/check-in', { method: 'POST' }).catch(() => {})
            }
            // P&T pack (Session 5): the task-preview deep link (?task=<id>) — the
            // board has landed with this swap, so the locate can run now.
            pdLocateDeepTask()
            const h1 = document.querySelector('#project-body header h1')
            const status = document.querySelector('#project-body [data-status]')?.dataset.status
            if (h1 && h1.textContent) {
              window.hibanaCmdK?.recordRecent?.(id, h1.textContent.trim(), status || '')
              // S105 (owner: "'Continue from where you left off' currently shows items
              // the user only VIEWED — the items must be ones the user actively
              // interacted with, like updating something; a view is not enough"): the
              // VIEW-based resume record here is REMOVED — recording now happens only
              // at mutation success points (resumeTouch below + the htmx hook). The
              // palette's Recent stays view-based (a different, deliberate feature).
              // S64: the tab title carries the project's OWN name (language-neutral user
              // content — the name is whatever the owner typed), not a generic "Project".
              // FA users previously kept the static English title for the whole visit.
              document.title = h1.textContent.trim() + ' — Hibana'
            }
          })
          // S105: the interaction-based recorder — called at every mutation success
          // point (fetch flows call it explicitly; htmx form posts/patches land in the
          // afterRequest hook below: notes, links, project PATCH…).
          const resumeTouch = () => {
            const h1 = document.querySelector('#project-body header h1')
            const status = document.querySelector('#project-body [data-status]')?.dataset.status
            if (h1 && h1.textContent) window.hibanaResume?.record?.('project', id, h1.textContent.trim(), status || '')
          }
          window.__hibanaProjectResumeTouch = resumeTouch // the sub-flows below reuse it
          ctx.on('htmx:afterRequest', (e) => {
            const xhr = e.detail?.xhr
            if (!xhr || xhr.status >= 300) return
            const method = (e.detail?.requestConfig?.method || 'GET').toUpperCase()
            if (method === 'GET' || method === 'HEAD') return
            const url = String(e.detail?.requestConfig?.url || '')
            if (!/\/api\/(projects|devtasks|backlog|screenshots)\//.test(url)) return
            resumeTouch()
          })
          // A deleted/missing project 404s — htmx would just leave the skeleton spinning
          // forever. Say what happened and offer the way back (same pattern as board/sprint).
          ctx.on('htmx:responseError', (e) => {
            if (e.target?.id !== 'project-body') return
            if (e.detail?.xhr?.status !== 404) return
            const escS = (s) => String(s).replace(/[&<>]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;' })[c])
            body.innerHTML = '<div class="card" style="padding:2rem;text-align:center">' +
              '<p style="margin:0 0 1rem">' + escS(_t('db.projectGone', "This project doesn't exist or was deleted")) + '</p>' +
              '<a class="btn small" href="/projects.html">' + escS(_t('db.backToProjects', 'Back to projects')) + '</a></div>'
          })
        }

        // Screenshot gallery upload (drag-drop/paste/file-picker — spec §4.6).
        // S35: shots upload IMMEDIATELY (no caption prompt) — each lands as an OPEN
        // problem card; the note ("what & where to work") is written on the card after.
        // S61: real upload progress. fetch() fires no upload-progress events, and the
        // base64-JSON bodies are big on mobile — so both upload surfaces (this grid +
        // the task composer's staged shots) share an XHR helper with live per-file bars.
        // S67 refinement: the helper exposes the live XHR via onXHR so each row's ✕ can
        // abort mid-flight (a stray giant file stops eating the uplink); an aborted
        // upload rejects with 'aborted' and drops its row NEUTRALLY (no red, no toast —
        // the user cancelled it, nothing failed).
        const faDig = (s) => (document.documentElement.lang === 'fa' ? String(s).replace(/\d/g, (d) => '۰۱۲۳۴۵۶۷۸۹'[+d]) : String(s))
        const fmtBytes = (bytes) => {
          // Compact KB/MB for the progress rows (language-neutral units + Persian digits).
          const n = Number(bytes) || 0
          if (n >= 1024 * 1024) return faDig((n / (1024 * 1024)).toFixed(1)) + ' MB'
          if (n >= 1024) return faDig(Math.round(n / 1024)) + ' KB'
          return faDig(n) + ' B'
        }
        // S86 (owner request — "Upload files"): the bucket takes PDF, CSV, XLSX, DOCX,
        // MD, TXT alongside the four image types. Browsers report doc mimes unreliably
        // (octet-stream, vendor variants), so the EXTENSION maps to the canonical
        // allowlist mime — the same allowlist the server validates against.
        const MIME_BY_EXT = {
          pdf: 'application/pdf',
          csv: 'text/csv',
          xlsx: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
          docx: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
          md: 'text/markdown',
          markdown: 'text/markdown',
          txt: 'text/plain',
          png: 'image/png',
          jpg: 'image/jpeg',
          jpeg: 'image/jpeg',
          webp: 'image/webp',
          gif: 'image/gif',
          webm: 'video/webm',
        }
        const fileExt = (f) => String(f && f.name ? f.name.split('.').pop() : '').toLowerCase()
        const canonicalMime = (f) => {
          const byExt = MIME_BY_EXT[fileExt(f)]
          // trust a REAL image type (canvas + server agree); docs take the extension's
          // word whenever the browser is vague (octet-stream / empty / vendor variants)
          if (f.type && f.type.startsWith('image/') && ['png', 'jpeg', 'webp', 'gif'].includes(f.type.slice(6))) return f.type
          if (f.type === 'video/webm') return f.type
          if (byExt && (!f.type || f.type === 'application/octet-stream' || f.type === 'text/plain' || f.type.startsWith('text/') || f.type === byExt)) return byExt
          return f.type || byExt || ''
        }
        const isAcceptedFile = (f) => {
          const mime = canonicalMime(f)
          if (['image/png', 'image/jpeg', 'image/webp', 'image/gif'].includes(mime)) return true
          return Object.values(MIME_BY_EXT).includes(mime)
        }
        const isImageMime = (m) => String(m || '').startsWith('image/')
        const fileExtLabel = (name) => {
          const ext = String(name || '').split('.').pop() || ''
          return ext.toUpperCase().slice(0, 5) || 'FILE'
        }
        // S86: the shared DOC tile for every client-rendered shot grid (the composer's
        // staged strip, the task editor's inline grid, the pinned-pictures dialog) —
        // the same .shot-file shape the server's shotsGridHtml renders. An <a download>
        // (the serving route adds Content-Disposition: attachment for non-images).
        const escX = (s) => String(s == null ? '' : s).replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c])
        const pdShotName = (s) => {
          const direct = String(s && (s.filename || s.fileName) ? (s.filename || s.fileName) : '').trim()
          if (direct) return direct
          return String(s && s.github_path ? s.github_path : '').split('/').pop().replace(/^[0-9a-f-]{36}-/i, '') || 'file'
        }
        const pdFileTileHtml = (s) => {
          const name = pdShotName(s)
          return '<a class="shot-file" href="/api/media/screenshots/' + encodeURIComponent(s.id) + '/file" download title="' + escX(_t('project.downloadFile', 'Download {f}').replace('{f}', name)) + '" aria-label="' + escX(_t('project.downloadFile', 'Download {f}').replace('{f}', name)) + '">' +
            '<span class="shot-file-ext" aria-hidden="true">' + escX(fileExtLabel(name)) + '</span>' +
            '<span class="shot-file-name" dir="auto">' + escX(name) + '</span>' +
            '<span class="shot-file-dl" aria-hidden="true"><svg class="icon" viewBox="0 0 24 24"><path d="M12 3v12m0 0l-4-4m4 4l4-4M5 21h14"/></svg></span>' +
          '</a>'
        }
        const uploadShotXHR = (file, onProgress, registerAbort) =>
          new Promise((resolve, reject) => {
            // registerAbort is called once per phase (reader, then xhr) with that
            // phase's abort function — the row's ✕ aborts whichever is live, so a
            // cancel during the base64 READ is as effective as one mid-transfer.
            // S69 (perf §10-F1): a PREPARE phase runs first — image-resize.js (loaded
            // by this page) bounds the screenshot to ≤1600px WebP before upload
            // (~100–300KB instead of multi-MB phone shots — same treatment logos and
            // avatars already get) and generates the ≤320px grid TILE the gallery
            // serves instead of the original. GIFs skip both (a canvas pass would
            // flatten the animation); tiny files skip the resize (never upscale) but
            // still get a tile. No helper (older cache) or a canvas failure → the raw
            // FileReader path, byte-for-byte the old behavior.
            let prepareAborted = false
            let pendingThumb = null // S69: tile generated during prepare rides the raw (small-file) path too
            const uploadMime = canonicalMime(file)
            if (registerAbort) registerAbort(() => { prepareAborted = true })
            const reader = new FileReader()
            if (registerAbort) registerAbort(() => { try { reader.abort() } catch { /* already done */ } })
            reader.onabort = () => reject(new Error('aborted'))
            reader.onload = () => {
              const b64 = String(reader.result).split(',')[1]
              const xhr = new XMLHttpRequest()
              if (registerAbort) registerAbort(() => { try { xhr.abort() } catch { /* already done */ } })
              xhr.open('POST', `/api/projects/${id}/screenshots`)
              xhr.setRequestHeader('Content-Type', 'application/json')
              xhr.upload.onprogress = (ev) => { if (ev.lengthComputable && onProgress) onProgress(ev.loaded / ev.total) }
              xhr.onload = () => {
                if (xhr.status >= 200 && xhr.status < 300) { try { resolve(JSON.parse(xhr.responseText)) } catch { resolve({}) } }
                else reject(new Error('status ' + xhr.status))
              }
              xhr.onerror = () => reject(new Error('network'))
              xhr.onabort = () => reject(new Error('aborted'))
              xhr.send(JSON.stringify({ fileName: file.name, mimeType: uploadMime, dataBase64: b64, caption: '', ...(pendingThumb ? { thumbBase64: pendingThumb } : {}) }))
            }
            reader.onerror = () => reject(new Error('read-failed'))
            const R = window.hibanaImageResize
            // S86: only IMAGE files take the canvas path — a PDF/XLSX has no decodable
            // image and would fall to the raw catch anyway; skip it up front.
            if (!R || !isImageMime(uploadMime) || file.type === 'image/gif' || file.type === 'image/svg+xml') { reader.readAsDataURL(file); return }
            // Resize + tile (both canvas passes; failures fall back to the raw path).
            ;(async () => {
              try {
                const img = await R.decodeImage(file)
                const maxSide = Math.max(img.width, img.height)
                const tooBig = maxSide > 1600 || file.size > 220 * 1024
                const main = tooBig ? await R.resizeAndEncode(file, { maxDim: 1600, quality: 0.85 }) : null
                let thumb = null
                try {
                  const t = await R.resizeAndEncode(file, { maxDim: 320, quality: 0.8 })
                  if (t.mimeType === 'image/webp' && t.dataBase64.length <= 120_000) thumb = t.dataBase64
                } catch { /* tile is optional */ }
                if (prepareAborted) return reject(new Error('aborted'))
                if (!main) { pendingThumb = thumb; reader.readAsDataURL(file); return } // small file — raw bytes + tile
                if (prepareAborted) return reject(new Error('aborted'))
                const xhr = new XMLHttpRequest()
                if (registerAbort) registerAbort(() => { try { xhr.abort() } catch { /* already done */ } })
                xhr.open('POST', `/api/projects/${id}/screenshots`)
                xhr.setRequestHeader('Content-Type', 'application/json')
                xhr.upload.onprogress = (ev) => { if (ev.lengthComputable && onProgress) onProgress(ev.loaded / ev.total) }
                xhr.onload = () => {
                  if (xhr.status >= 200 && xhr.status < 300) { try { resolve(JSON.parse(xhr.responseText)) } catch { resolve({}) } }
                  else reject(new Error('status ' + xhr.status))
                }
                xhr.onerror = () => reject(new Error('network'))
                xhr.onabort = () => reject(new Error('aborted'))
                xhr.send(JSON.stringify({ fileName: file.name, mimeType: main.mimeType, dataBase64: main.dataBase64, caption: '', ...(thumb ? { thumbBase64: thumb } : {}) }))
              } catch {
                if (prepareAborted) return reject(new Error('aborted'))
                reader.readAsDataURL(file) // canvas failed — the raw path still works
              }
            })()
          })
        // The strip: a small stack of per-file rows (name + size + bar + % + ✕). Mounted
        // once per surface; rows go reading → active → done/error/canceled. aria-live=
        // polite so SR users hear completion without the per-file toast spam. done rows
        // fade+remove, error rows linger 6s in red, canceled rows drop immediately
        // (neutral), and the strip itself drops when the last row leaves.
        // S67 refinement: the initial state is READING (a striped indeterminate bar —
        // the FileReader base64 pass is real work on big files and used to look like a
        // dead row); the file SIZE rides the row; a per-row ✕ cancels (abort → neutral
        // drop); done shows a ✓; aborted uploads never toast (nothing failed).
        const makeUploadStrip = (mount, insertBefore) => {
          if (!mount) return { addRow: () => ({ setProgress() {}, done() {}, failed() {}, cancel() {} }) } // fragment gone — upload still works, just no bar
          let strip = mount.querySelector(':scope > .shots-upload-strip')
          const ensure = () => {
            if (strip) return strip
            strip = document.createElement('div')
            strip.className = 'shots-upload-strip'
            strip.setAttribute('role', 'status')
            strip.setAttribute('aria-live', 'polite')
            strip.setAttribute('data-i18n-aria-label', 'project.uploading')
            strip.setAttribute('aria-label', _t('project.uploading', 'Uploading…'))
            mount.insertBefore(strip, insertBefore || null)
            return strip
          }
          return {
            addRow(fileName, fileSize) {
              ensure()
              const row = document.createElement('div')
              row.className = 'shots-upload-row'
              row.dataset.state = 'reading'
              row.innerHTML =
                '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="3.5" y="5" width="17" height="14" rx="2"/><circle cx="8" cy="10" r="1.5"/><path d="M21 16l-5-5L5 19"/></svg>' +
                '<span class="shots-upload-name"></span>' +
                (fileSize != null ? '<span class="shots-upload-size"></span>' : '') +
                '<div class="shots-upload-bar" aria-hidden="true"><div class="shots-upload-fill"></div></div>' +
                '<span class="shots-upload-pct"></span>' +
                '<button type="button" class="ghost icon-btn shots-upload-cancel" aria-label="' + _t('project.cancelUpload', 'Cancel upload') + '" title="' + _t('project.cancelUpload', 'Cancel upload') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18"/></svg></button>'
              row.querySelector('.shots-upload-name').textContent = fileName // textContent — never innerHTML for names
              const sizeEl = row.querySelector('.shots-upload-size')
              if (sizeEl && fileSize != null) sizeEl.textContent = fmtBytes(fileSize)
              strip.appendChild(row)
              const fill = row.querySelector('.shots-upload-fill')
              const pctEl = row.querySelector('.shots-upload-pct')
              const cancelBtn = row.querySelector('.shots-upload-cancel')
              let abortFn = null
              const drop = () => {
                row.remove()
                if (strip && !strip.querySelector('.shots-upload-row')) { strip.remove(); strip = null }
              }
              cancelBtn.addEventListener('click', () => {
                if (row.dataset.state === 'done' || row.dataset.state === 'error' || row.dataset.state === 'canceled') return
                // Abort the live phase (reader OR xhr) — the pending uploadShotXHR
                // rejects with 'aborted' and the caller counts it as neither ok nor
                // failed. The row drops NEUTRALLY: the user cancelled, nothing failed.
                if (abortFn) abortFn()
                row.dataset.state = 'canceled'
                setTimeout(drop, 260)
              })
              return {
                onAbortable(fn) { abortFn = fn },
                setProgress(frac) {
                  if (row.dataset.state === 'done' || row.dataset.state === 'error' || row.dataset.state === 'canceled') return
                  row.dataset.state = 'active'
                  const pct = Math.max(0, Math.min(100, Math.round((frac || 0) * 100)))
                  fill.style.inlineSize = pct + '%'
                  pctEl.textContent = pct > 0 ? faDig(pct + '%') : ''
                },
                done() {
                  if (row.dataset.state === 'canceled') return
                  row.dataset.state = 'done'
                  fill.style.inlineSize = '100%'
                  pctEl.textContent = '✓'
                  setTimeout(drop, 650)
                },
                failed() {
                  if (row.dataset.state === 'canceled') return
                  row.dataset.state = 'error'
                  pctEl.textContent = '✕'
                  setTimeout(drop, 6000)
                },
              }
            },
          }
        }
        // S67: one shared uploader for ALL surfaces — the media grid, the task composer,
        // AND the task EDIT dialog (the lone fetch()-era holdout). Tri-state result:
        // { ok: true, shot } landed · { ok: false, canceled: true } user-cancelled
        // (neutral row drop, no toast) · { ok: false } failed (red row). The row
        // already told the story — callers only aggregate for toasts/counts.
        const uploadOne = async (file, strip) => {
          const row = strip.addRow(file.name, file.size)
          try {
            const shot = await uploadShotXHR(file, (f) => row.setProgress(f), (fn) => row.onAbortable(fn))
            row.done()
            return { ok: true, shot }
          } catch (err) {
            if (err && err.message === 'aborted') return { ok: false, canceled: true }
            row.failed()
            return { ok: false }
          }
        }
        const upload = async (files) => {
          const grid = document.getElementById('shots')
          const strip = makeUploadStrip(grid ? grid.parentElement : null, grid)
          let ok = 0, fail = 0
          for (const file of files) {
            const r = await uploadOne(file, strip)
            if (r.ok) {
              ok++
              window.__hibanaProjectResumeTouch?.() // S105: an upload IS an interaction
              // 2026-09-05 repair: #shots carries no hx-get, so the old
              // `htmx.trigger('#shots','load')` was a no-op and fresh uploads never
              // showed. Pull the server-rendered grid fragment instead.
              if (window.htmx) window.htmx.ajax('GET', `/api/projects/${id}/screenshots`, { target: '#shots', swap: 'innerHTML' })
            } else if (!r.canceled) fail++
          }
          // S67: one aggregate toast (the aria-live strip carries per-file detail;
          // per-file toasts were spam on multi-select). Mixed wording is LOCALIZED with
          // Persian digits (the old 'N ok, N failed' was hardcoded English).
          if (ok && !fail) window.hibana?.toast(_t('project.shotUploaded', 'Screenshot uploaded'), 'info')
          else if (fail && !ok) window.hibana?.toast(_t('project.shotFailed', 'Upload failed'), 'err')
          else if (fail) window.hibana?.toast(_t('project.shotsMixed', '{ok} uploaded, {fail} failed').split('{ok}').join(faDig(ok)).split('{fail}').join(faDig(fail)), 'err')
        }
        // 2026-09-05 repair: #shot-input renders INSIDE the htmx project fragment, so the
        // old mount-time getElementById bound nothing (the fragment hadn't loaded yet) —
        // the picker opened but no change listener existed and nothing uploaded.
        // Delegated on ctx so it survives every re-render of #project-body; value resets
        // so picking the same file twice still fires change.
        ctx.on('change', (e) => {
          if (e.target?.id !== 'shot-input') return
          const files = [...e.target.files]
          e.target.value = ''
          if (files.length) upload(files)
        })
        // S46: live "N attached" count on the task composer's screenshot picker
        // S46.3: now uploads IMMEDIATELY on pick (POST, no task_id) + renders inline
        // thumbnails in #pd-taskadd-shots-grid (each with delete ✕ + edit-note). The
        // shots stay unattached until the task is saved (then PATCHed to pin) OR the
        // modal is cancelled (then DELETEd for cleanup).
        ctx.on('change', async (e) => {
          if (e.target?.id !== 'pd-taskadd-shots') return
          const files = [...(e.target.files || [])].filter(isAcceptedFile)
          e.target.value = ''
          if (!files.length) return
          // S61: per-file progress rows replace the bare «در حال اپلود تصویر …» text —
          // same strip factory as the media grid, mounted on the composer's shots row.
          // S67: shared uploadOne (size + reading shimmer + cancel ✕ + tri-state).
          const comp = document.getElementById('pd-taskadd-shots-grid')
          const strip = makeUploadStrip(comp ? comp.parentElement : null, comp)
          let ok = 0, fail = 0, sawDoc = false
          for (const file of files) {
            const r = await uploadOne(file, strip)
            if (r.ok && r.shot && r.shot.id) {
              const mime = r.shot.mimeType || canonicalMime(file)
              if (!isImageMime(mime)) sawDoc = true
              stagedShots.push({ id: r.shot.id, fileName: file.name, caption: '', mime })
              ok++
            }
            else if (!r.ok && !r.canceled) fail++
          }
          renderTaskAddShots()
          // S86: the toast speaks files when a doc landed, screenshots otherwise.
          if (ok && !fail) window.hibana?.toast(_t(sawDoc ? 'project.fileUploaded' : 'project.shotUploaded', sawDoc ? 'File uploaded' : 'Screenshot uploaded'), 'info')
          else if (fail && !ok) window.hibana?.toast(_t('project.shotFailed', 'Upload failed'), 'err')
          else if (fail) window.hibana?.toast(_t('project.shotsMixed', '{ok} uploaded, {fail} failed').split('{ok}').join(faDig(ok)).split('{fail}').join(faDig(fail)), 'err')
        })
        // S46.3: delegated handlers on the staged-shot grid — zoom / delete / edit-note
        ctx.on('click', async (e) => {
          const zoom = e.target.closest('[data-staged-zoom]')
          if (zoom) {
            const img = zoom.querySelector('img')
            if (img) openShotLightbox(img.getAttribute('src'), zoom, zoom.closest('.shot-card')?.parentElement)
            return
          }
          const del = e.target.closest('[data-staged-del]')
          if (del) {
            const sid = del.getAttribute('data-staged-del')
            // S46.8 (owner: "make sure the photo is deleted from database not just invisible"):
            // check res.ok + toast on success/failure — the DELETE removes the DB row +
            // the KV bytes (core.ts:468). If the DELETE fails, don't remove from stagedShots.
            try {
              const r = await fetch('/api/screenshots/' + sid, { method: 'DELETE' })
              if (!r.ok) throw new Error('status ' + r.status)
              stagedShots = stagedShots.filter((s) => s.id !== sid)
              renderTaskAddShots()
              window.hibana?.toast(_t('project.shotDeleted', 'File deleted'), 'info')
            } catch {
              window.hibana?.toast(_t('sparks.saveFailed', "Couldn't delete"), 'err')
            }
            return
          }
          const note = e.target.closest('[data-staged-note]')
          if (note) {
            const sid = note.getAttribute('data-staged-note')
            const s = stagedShots.find((x) => x.id === sid)
            // reuse makeDialog for a small note editor
            const { dlg, body } = makeDialog(_t('project.shotNoteTitle', 'Note — what & where to work'), 'pd-tashot-title')
            const escXml = (v) => String(v || '').replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
            body.innerHTML =
              '<textarea class="pd-shot-note-ta" rows="6" maxlength="1000" dir="auto" data-no-fa-digits="" placeholder="' + escXml(_t('project.shotNotePh', 'What is broken & where — the exact spot to work on…')) + '">' + escXml(s?.caption || '') + '</textarea>' +
              '<div class="pd-shot-note-actions"><button type="button" class="ghost small" data-tashot-cancel>' + _t('common.cancel', 'Cancel') + '</button><button type="button" class="btn small" data-tashot-save>' + _t('common.save', 'Save') + '</button></div>'
            const ta2 = body.querySelector('.pd-shot-note-ta')
            body.querySelector('[data-tashot-cancel]').addEventListener('click', () => dlg.close())
            body.querySelector('[data-tashot-save]').addEventListener('click', async () => {
              const cap = ta2.value.trim()
              try {
                await patchShot(sid, { caption: cap })
                if (s) s.caption = cap
                renderTaskAddShots()
                dlg.close()
              } catch { window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err') }
            })
            dlg.showModal()
            setTimeout(() => ta2.focus(), 0)
            return
          }
        })
        ctx.on('dragover', (e) => e.preventDefault())
        ctx.on('dragenter', (e) => e.preventDefault())
        ctx.on('drop', (e) => {
          e.preventDefault()
          if (e.target.closest('#project-body')) {
            const files = [...e.dataTransfer.files].filter(isAcceptedFile)
            if (files.length) upload(files)
          }
        })
        // S161: PASTE-to-upload — the Uploaded Files hint has PROMISED "paste it"
        // since S36 while the page only ever wired drop + picker (the hint that
        // lied). Files on the clipboard now ride the same pipeline; text pastes
        // land wherever the caret is (untouched).
        ctx.on('paste', (e) => {
          if (e.target.closest('input, textarea, [contenteditable="true"]')) return
          const files = [...(e.clipboardData?.files || [])].filter(isAcceptedFile)
          if (files.length) { e.preventDefault(); upload(files) }
        })

        // --- S35: the ARCHIVE — park an idea/project (not delete, not halted) ------
        // POST /:id/archive sets archived_state='offline': the row leaves the projects
        // list, the glance counts and the ideas shelf, and rests on /archive.html.
        // Restore flips it back ('online'). Both re-render the project fragment so the
        // head swaps between the Archive button and the archived banner honestly.
        const pdArchiveToggle = async (e) => {
          const btn = e.target.closest('[data-pd-archive],[data-pd-unarchive]')
          if (!btn) return
          e.preventDefault()
          const pid = btn.getAttribute('data-project-id') || id
          const archiving = !!btn.closest('[data-pd-archive]')
          if (archiving && !await window.hibana.confirm(_t('pd.archiveConfirm', 'Park this for later? It leaves your lists but stays safe under Archive — restorable any time.'), { title: _t('confirm.archive', 'Archive'), confirmLabel: _t('confirm.archive', 'Archive') })) return
          btn.disabled = true
          try {
            const res = await fetch('/api/projects/' + pid + (archiving ? '/archive' : '/unarchive'), { method: 'POST' })
            if (!res.ok) throw new Error('status ' + res.status)
            window.hibana?.toast(archiving
              ? _t('pd.archived', 'Archived — find it under Archive')
              : _t('pd.unarchived', 'Restored from archive'), 'info')
            if (window.htmx) window.htmx.ajax('GET', '/api/projects/' + pid, { target: '#project-body', swap: 'innerHTML' })
          } catch {
            window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err')
            btn.disabled = false
          }
        }
        ctx.on('click', pdArchiveToggle)

        // --- S35: the screenshot PROBLEM CARDS -------------------------------------
        // Each shot = a broken-UI/UX report: [image] + note + open/fixed. Delegated on
        // ctx (the grid re-renders after every change). Interactions: zoom (lightbox
        // overlay), note edit (the caption becomes a textarea + save/cancel), resolve
        // toggle, delete (confirm). Every mutation PATCHes then re-pulls the fragment.
        const shotsRefresh = () => { if (window.htmx) window.htmx.ajax('GET', `/api/projects/${id}/screenshots`, { target: '#shots', swap: 'innerHTML' }) }
        // S107: the per-card ⋮ kebab (the four inline action buttons folded into the
        // standard spark-menu popover). One open menu at a time; the button's
        // [data-open] mirrors the pop's visibility (the CSS hover-reveal convention).
        const closeShotMenus = () => {
          document.querySelectorAll('.shot-card .spark-menu-pop:not([hidden])').forEach((pop) => {
            pop.hidden = true
            const btn = pop.parentElement && pop.parentElement.querySelector('[data-menu-open]')
            if (btn) btn.removeAttribute('data-open')
          })
        }
        // S60: the project lightbox is a BROWSER now (same pattern as the gallery's,
        // S59b): prev/next walk the sibling figures of the SAME grid (main shots grid,
        // pinned-shots dialog, staged grid, task-edit dialog grid — the figure's parent
        // IS the grid in all four), wrap-around, live counter (Persian digits in FA) +
        // caption, reading-direction arrows, Esc closes AND focus returns to the trigger.
        // A zoom from a non-grid source degrades to single-picture mode.
        let shotLightbox = null // { el, idx, items, lastTrigger, host?, onCancel? }
        const closeShotLightbox = () => {
          if (!shotLightbox) return
          const t = shotLightbox.lastTrigger
          // S118: a recording left playing must not keep playing (or its audio keep
          // talking) after the lightbox is gone.
          const vid = shotLightbox.el.querySelector('video.lb-video')
          if (vid) { try { vid.pause() } catch {} }
          // S83: a dialog-hosted lightbox defused the host's native Esc — restore it
          if (shotLightbox.host && shotLightbox.onCancel) shotLightbox.host.removeEventListener('cancel', shotLightbox.onCancel)
          shotLightbox.el.remove()
          shotLightbox = null
          document.body.style.overflow = ''
          try { t?.focus?.() } catch {} // keyboard users never land in the void
        }
        const lbShotStep = (delta) => {
          if (!shotLightbox || !shotLightbox.items.length) return
          const it = shotLightbox.items
          shotLightbox.idx = (shotLightbox.idx + delta + it.length) % it.length
          const r = it[shotLightbox.idx]
          // S118: the browser speaks video — the current item picks the element;
          // the one walked AWAY from pauses (a hidden video keeps playing audio).
          const img = shotLightbox.el.querySelector('img')
          const vid = shotLightbox.el.querySelector('video.lb-video')
          if (vid && !vid.hidden && !r.video) { try { vid.pause() } catch {} }
          if (img) { img.hidden = !!r.video; if (!r.video) { img.src = r.src; img.alt = r.caption || _t('project.shotZoom', 'Screenshot') } }
          if (vid) {
            vid.hidden = !r.video
            if (r.video && vid.getAttribute('src') !== r.src) vid.setAttribute('src', r.src)
          }
          const count = shotLightbox.el.querySelector('.lb-count')
          if (count) count.textContent = pdBoxDig(shotLightbox.idx + 1) + ' / ' + pdBoxDig(it.length)
          const cap = shotLightbox.el.querySelector('.lb-cap')
          if (cap) cap.textContent = r.caption || ''
          // S60: the resolved state rides along (the cards show it — browsing must not lose it)
          const st = shotLightbox.el.querySelector('.lb-state')
          if (st) {
            st.textContent = r.resolved ? '✓ ' + _t('project.shotFixedLabel', 'fixed') : _t('project.shotOpenLabel', 'open problem')
            st.classList.toggle('is-fixed', !!r.resolved)
          }
        }
        // S118: the third openShotLightbox arg stays the scope grid; `video` marks a
        // video-sourced entry point (the dblclick path) so the opening paint shows the
        // player, not a broken <img> fed a webm.
        const openShotLightbox = (src, trigger, scopeGrid, video) => {
          closeShotLightbox()
          const figs = scopeGrid ? [...scopeGrid.querySelectorAll(':scope > .shot-card')] : []
          // S118: recordings join the browser — a figure whose tile is a <video> enters
          // the walk with video:true (previously only .shot-img-btn img existed, so the
          // walk silently SKIPPED every webm). Docs keep their download tile (no src).
          const items = figs.map((f) => {
            const vid = f.querySelector('video.shot-video')
            if (vid) return { src: vid.getAttribute('src') || '', caption: (f.querySelector('.shot-note')?.textContent || '').trim(), resolved: f.dataset.resolved === '1' || f.classList.contains('is-fixed'), video: true }
            return { src: f.querySelector('.shot-img-btn img')?.getAttribute('src') || '', caption: (f.querySelector('.shot-note')?.textContent || '').trim(), resolved: f.dataset.resolved === '1' || f.classList.contains('is-fixed'), video: false }
          }).filter((x) => x.src)
          let idx = items.findIndex((x) => x.src === src)
          if (idx < 0) { items.push({ src, caption: '', resolved: false, video: !!video }); idx = items.length - 1 } // non-grid source → single mode
          const el = document.createElement('div')
          el.className = 'shot-lightbox'
          el.setAttribute('role', 'dialog')
          el.setAttribute('aria-modal', 'true')
          el.setAttribute('data-lb', '')
          el.setAttribute('aria-label', _t('project.shotZoom', 'Screenshot'))
          el.innerHTML =
            '<button type="button" class="lb-nav lb-prev" aria-label="' + _t('gallery.lbPrev', 'Previous picture') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M15 5l-7 7 7 7"/></svg></button>' +
            '<img src="' + src + '" alt="' + _t('project.shotZoom', 'Screenshot') + '"' + (video ? ' hidden' : '') + '>' +
            '<video class="shot-video lb-video" controls playsinline preload="metadata"' + (video ? ' src="' + src + '"' : ' hidden') + '></video>' +
            '<button type="button" class="lb-nav lb-next" aria-label="' + _t('gallery.lbNext', 'Next picture') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M9 5l7 7-7 7"/></svg></button>' +
            '<button type="button" class="lb-close" aria-label="' + _t('gallery.lbClose', 'Close') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18"/></svg></button>' +
            '<div class="lb-meta"><span class="lb-count" aria-live="polite"></span><span class="lb-state" dir="auto"></span><span class="lb-cap" dir="auto"></span></div>'
          el.addEventListener('click', (ev) => {
            if (ev.target.closest('.lb-nav')) { lbShotStep(ev.target.closest('.lb-prev') ? -1 : 1); return }
            if (ev.target.closest('.lb-close')) { closeShotLightbox(); return }
            // S118: clicks on the recording (its surface OR its native controls) belong
            // to the player — only a true backdrop click zooms out (same as before).
            if (!ev.target.closest('img, video')) closeShotLightbox()
          })
          // S83 (owner: "when clicking to see screenshots in projects they don't enlarge
          // and open"): when the zoom trigger lives inside an OPEN <dialog> (the task
          // composer's staged grid, the task editor's shots grid) the lightbox must
          // join THAT dialog's top layer. Appended to <body> it renders behind the
          // top layer — the click looked dead. Mounting inside the dialog keeps the
          // compose/edit state intact (no close-then-reopen dance) and the lightbox
          // paints above the dialog's content (position:fixed escapes the dialog box;
          // empirically verified against the top-layer spec).
          const host = trigger instanceof Element ? trigger.closest('dialog[open]') : null
          ;(host || document.body).appendChild(el)
          if (!host) document.body.style.overflow = 'hidden'
          // Esc while the lightbox rides a dialog closes the LIGHTBOX first — the
          // host's own Esc-close (native cancel) is defused only while the lightbox
          // is up, so a second Esc still closes the dialog as before.
          let onCancel = null
          if (host) {
            onCancel = (ev) => { if (shotLightbox) { ev.preventDefault(); closeShotLightbox() } }
            host.addEventListener('cancel', onCancel)
          }
          shotLightbox = { el, idx, items, lastTrigger: trigger, host, onCancel }
          lbShotStep(0) // paint counter + caption for the opening shot
          el.querySelector('.lb-close')?.focus()
        }
        ctx.on('keydown', (e) => {
          if (!shotLightbox) return
          if (e.key === 'Escape') {
            // S83: swallow the key's DEFAULT action too — on a dialog-hosted lightbox the
            // Esc default is the host's native cancel, which would close the dialog in
            // the same keystroke that closes the lightbox (the lightbox must eat Esc
            // first; the host gets the NEXT Esc). e.preventDefault() on keydown cancels
            // the dialog cancel; the onCancel listener on the host is the belt for the
            // browsers that fire cancel without a preventDefault-able keydown.
            try { e.preventDefault() } catch {}
            closeShotLightbox()
            return
          }
          // arrows follow the READING direction (RTL: ArrowLeft = forward) — keys and
          // the logically-positioned buttons agree
          const rtl = document.documentElement.dir === 'rtl'
          if (e.key === (rtl ? 'ArrowLeft' : 'ArrowRight')) lbShotStep(1)
          else if (e.key === (rtl ? 'ArrowRight' : 'ArrowLeft')) lbShotStep(-1)
        })
        // S118: a recording tile zooms on DOUBLE-click — the single click stays the
        // video's native inline playback (S115), the double-click is the big view (the
        // same walk the pictures speak: scoped to the tile's grid, prev/next included,
        // Esc returns focus). Document-level via ctx so every surface rides it — the
        // detail grid, the staged strip, the pinned-pictures dialog, the task editor.
        ctx.on('dblclick', (e) => {
          const vid = e.target.closest && e.target.closest('video.shot-video')
          if (!vid) return
          const fig = vid.closest('.shot-card')
          if (!fig) return
          e.preventDefault()
          try { vid.pause() } catch {} // the tile player stops when the big one opens
          openShotLightbox(vid.getAttribute('src') || '', vid, fig.parentElement, true)
        })
        // S119 (keyboard parity with the dblclick): the tiles are focusable
        // (tabindex="0" + an aria-label in the markup) — Enter opens the big view;
        // Space stays the video's native play/pause. Same walk, Esc returns focus.
        ctx.on('keydown', (e) => {
          if (e.key !== 'Enter') return
          const vid = e.target instanceof Element && e.target.matches('video.shot-video') ? e.target : null
          if (!vid) return
          const fig = vid.closest('.shot-card')
          if (!fig) return
          e.preventDefault()
          try { vid.pause() } catch {}
          openShotLightbox(vid.getAttribute('src') || '', vid, fig.parentElement, true)
        })

        const shotNoteForm = (figure) => {
          const noteEl = figure.querySelector('.shot-note')
          if (!noteEl) return
          const current = figure.dataset.note || noteEl.textContent.trim() || ''
          const isPlaceholder = !!noteEl.querySelector('.shot-note-empty')
          const shotId = figure.dataset.shot
          // S46 (user request 2026-09-14): the note editor is now a MODAL (was a tiny
          // 2-row inline textarea — unusable for a real "what & where" note). Reuses
          // makeDialog (the same shell as the pin picker). Also adds a "create bug/idea
          // from this screenshot" path: the note text becomes a new dev_task title
          // (status bug|idea) AND the screenshot is pinned to it via the 0054
          // screenshots.task_id link — so it lands in the project progress box (مشکلات
          // or ایده‌های جدید) with a 📌 badge + proof.
          const { dlg, body } = makeDialog(_t('project.shotNoteTitle', 'Note — what & where to work'), 'pd-shotnote-title')
          const escXml = (s) => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
          body.innerHTML =
            '<textarea class="pd-shot-note-ta" rows="6" maxlength="1000" dir="auto" data-no-fa-digits="" placeholder="' + escXml(_t('project.shotNotePh', 'What is broken & where — the exact spot to work on…')) + '">' + (isPlaceholder ? '' : escXml(current)) + '</textarea>' +
            '<div class="pd-shot-note-actions">' +
              '<button type="button" class="ghost small" data-shot-note-cancel>' + escXml(_t('common.cancel', 'Cancel')) + '</button>' +
              '<button type="button" class="btn small" data-shot-note-save>' + escXml(_t('common.save', 'Save')) + '</button>' +
            '</div>' +
            '<div class="pd-shot-note-create">' +
              '<span class="muted small">' + escXml(_t('project.shotNoteCreateHint', 'Turn this into a tracked item:')) + '</span>' +
              '<span class="pd-shot-note-create-btns">' +
                '<button type="button" class="ghost small" data-shot-note-create="bug">' + escXml(_t('project.shotNoteCreateBug', 'Create problem')) + '</button>' +
                '<button type="button" class="ghost small" data-shot-note-create="idea">' + escXml(_t('project.shotNoteCreateIdea', 'Create idea')) + '</button>' +
              '</span>' +
            '</div>'
          const ta = body.querySelector('.pd-shot-note-ta')
          const saveNote = async () => {
            try {
              const res = await fetch('/api/screenshots/' + shotId, {
                method: 'PATCH',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ caption: ta.value.trim() }),
              })
              if (!res.ok) throw new Error('status ' + res.status)
              figure.dataset.note = ta.value.trim()
              dlg.close()
              shotsRefresh()
            } catch { window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err') }
          }
          const createFromShot = async (status) => {
            const title = ta.value.trim()
            if (!title) { window.hibana?.toast(_t('project.shotNoteNeedText', 'Write what & where first'), 'err'); ta.focus(); return }
            try {
              // 1. save the caption first (the screenshot carries the note regardless)
              await patchShot(shotId, { caption: title })
              // 2. create the dev_task (bug|idea) with the note as its title; bugs default
              //    to high priority (a UI/UX problem worth tracking), ideas to medium
              const res = await fetch('/api/projects/' + id + '/devtasks', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ title, status, priority: status === 'bug' ? 'high' : 'medium', tags: [] }),
              })
              if (!res.ok) throw new Error('add failed')
              window.__hibanaProjectResumeTouch?.() // S105: adding a task IS an interaction
              const data = await res.json()
              // 3. pin THIS screenshot to the new task (0054 screenshots.task_id)
              await patchShot(shotId, { taskId: data.id })
              window.hibana?.toast(_t(status === 'bug' ? 'project.shotBugCreated' : 'project.shotIdeaCreated', status === 'bug' ? 'Problem added' : 'Idea added'), 'info')
              dlg.close()
              bodyRefresh()
            } catch { window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err') }
          }
          body.querySelector('[data-shot-note-cancel]').addEventListener('click', () => dlg.close())
          body.querySelector('[data-shot-note-save]').addEventListener('click', saveNote)
          body.querySelectorAll('[data-shot-note-create]').forEach((b) => {
            b.addEventListener('click', () => createFromShot(b.dataset.shotNoteCreate))
          })
          dlg.showModal()
          setTimeout(() => ta.focus(), 0)
        }

        // --- S39: STICK a shot to a progress-box item (the user's exact ask: "a UI bug
        // screenshot, sticky to Problems box in project progress, so there is note +
        // picture proof, and how it's categorized in the project"). PATCH
        // /api/screenshots/:id {taskId} (0054) — the pin line on the card + the pin
        // badge on the task chip render server-side; every mutation re-renders the
        // whole #project-body so BOTH sides (shots grid + board badges) stay true. ---
        const bodyRefresh = () => { if (window.htmx) window.htmx.ajax('GET', '/api/projects/' + id, { target: '#project-body', swap: 'innerHTML' }) }
        const patchShot = async (shotId, payload) => {
          const res = await fetch('/api/screenshots/' + shotId, {
            method: 'PATCH',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload),
          })
          if (!res.ok) throw new Error('status ' + res.status)
        }
        // Box labels: lockstep with the server COLS map (detail-helpers.ts) — the five
        // boxes in the SAME order the board above shows them.
        const pinBoxLabel = (k) => {
          const map = { idea: ['New Ideas', 'ایده‌های جدید'], bug: ['Problems', 'مشکلات'], planned: ['Plans', 'برنامه‌ها'], in_progress: ['In Progress', 'در حال انجام'], done: ['Done', 'انجام‌شده'] }
          const p = map[k] || map.idea
          return document.documentElement.lang === 'fa' ? p[1] : p[0]
        }
        const PIN_BOX_ORDER = ['idea', 'bug', 'planned', 'in_progress', 'done']
        const makeDialog = (title, labelId) => {
          const dlg = document.createElement('dialog')
          dlg.className = 'dialog pd-pin-modal'
          if (labelId) dlg.setAttribute('aria-labelledby', labelId)
          dlg.innerHTML = '<div class="modal pd-pin-inner">' +
            '<div class="row spread pd-pin-head"><h3 id="' + (labelId || '') + '"></h3>' +
            '<button type="button" class="ghost" data-pin-close aria-label="' + _t('common.close', 'Close') + '">✕</button></div>' +
            '<div class="pd-pin-body"></div></div>'
          dlg.querySelector('h3').textContent = title
          document.body.appendChild(dlg)
          dlg.querySelector('[data-pin-close]').addEventListener('click', () => dlg.close())
          // self-cleaning: closed dialogs leave the DOM (no id duplication, no pile-up
          // across repeated picker opens)
          dlg.addEventListener('close', () => dlg.remove())
          return { dlg, body: dlg.querySelector('.pd-pin-body') }
        }
        const shotPinPicker = async (figure) => {
          const shotId = figure.dataset.shot
          const current = figure.dataset.task || ''
          // fresh task truth — tasks move between boxes while the page sits open
          let devTasks = []
          try {
            const res = await fetch('/api/projects/' + id)
            if (res.ok) {
              const data = await res.json()
              devTasks = (data.project ? data.project.devTasks : data.devTasks) || []
            }
          } catch { /* offline — the picker still opens with the DOM-only truth */ }
          for (const wrap of document.querySelectorAll('.pd-task-wrap')) {
            if (wrap.dataset.pdTask && !devTasks.some((t) => t.id === wrap.dataset.pdTask)) {
              const title = wrap.querySelector('.pd-task-title')
              devTasks.push({ id: wrap.dataset.pdTask, title: title ? title.textContent : '', status: wrap.dataset.pdStatus })
            }
          }
          const { dlg, body } = makeDialog(_t('project.shotPinPickerTitle', 'Stick this picture to a progress-box item'), 'pd-pin-title')
          if (!devTasks.length) {
            body.innerHTML = '<p class="muted">' + _t('project.shotPinNone', 'No tasks yet — add tasks in the progress boxes first.') + '</p>'
            dlg.showModal()
            return
          }
          const clamp = (s) => (s.length > 90 ? s.slice(0, 87) + '…' : s)
          const row = (t) => '<button type="button" class="pd-pin-row" dir="auto" data-pin-task="' + t.id + '"' + (t.id === current ? ' aria-current="true"' : '') + '>' +
            '<span class="chip pd-pin-box pd-pin-box-' + t.status + '">' + pinBoxLabel(t.status) + '</span>' +
            '<span class="pd-pin-title">' + clamp(String(t.title || '').replace(/\s+/g, ' ')) + '</span>' +
            (t.id === current ? ' <span class="pd-pin-cur">✓</span>' : '') +
            '</button>'
          const groups = () => PIN_BOX_ORDER
            .map((k) => {
              const items = devTasks.filter((t) => t.status === k)
              if (!items.length) return ''
              return '<div class="pd-pin-group"><span class="muted small pd-pin-grouplabel">' + pinBoxLabel(k) + '</span>' + items.map(row).join('') + '</div>'
            })
            .join('')
          body.innerHTML =
            (current ? '<button type="button" class="pd-pin-row pd-pin-unrow" data-pin-task=""><span class="chip pd-pin-box">✕</span><span class="pd-pin-title">' + _t('project.shotUnpin', 'Unpin — keep the picture, just detach it') + '</span></button>' : '') +
            '<input type="search" class="pd-pin-search" dir="auto" placeholder="' + _t('project.shotPinSearch', 'Search tasks…') + '" aria-label="' + _t('project.shotPinSearch', 'Search tasks…') + '">' +
            '<div class="pd-pin-list">' + groups() + '</div>'
          const search = body.querySelector('.pd-pin-search')
          search.addEventListener('input', () => {
            const q = search.value.trim().toLowerCase()
            body.querySelectorAll('.pd-pin-row').forEach((r) => {
              r.hidden = q && !r.textContent.toLowerCase().includes(q)
            })
          })
          dlg.showModal()
          search.focus()
          dlg.addEventListener('click', async (ev) => {
            const btn = ev.target.closest('[data-pin-task]')
            if (!btn) return
            const target = btn.getAttribute('data-pin-task')
            try {
              await patchShot(shotId, target ? { taskId: target } : { taskId: null })
              window.hibana?.toast(target ? _t('project.shotPinned', 'Pinned') : _t('project.shotUnpinned', 'Unpinned'), 'info')
              dlg.close()
              bodyRefresh()
            } catch { window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err') }
          })
        }
        const taskShotsDialog = async (taskId) => {
          let shots = []
          try {
            const res = await fetch('/api/projects/' + id + '/screenshots')
            if (res.ok) shots = ((await res.json()).screenshots) || []
          } catch { /* offline — the empty dialog explains itself */ }
          const pinned = shots.filter((s) => s.task_id === taskId)
          const { dlg, body } = makeDialog(_t('project.taskShotsTitle', 'Pinned pictures'), 'pd-tshots-title')
          if (!pinned.length) {
            body.innerHTML = '<p class="muted">' + _t('project.shotsNone', 'No pictures pinned to this item yet.') + '</p>'
            dlg.showModal()
            return
          }
          body.innerHTML = '<div class="pd-tshots-grid">' + pinned.map((s) =>
            '<figure class="shot shot-card' + (s.resolved ? ' is-fixed' : '') + (String(s.mime_type || '').startsWith('video/') ? ' is-video' : !isImageMime(s.mime_type) ? ' is-file' : '') + '" data-shot="' + s.id + '">' +
            (isImageMime(s.mime_type)
              ? '<button type="button" class="shot-img-btn" data-tshots-zoom="' + s.id + '"><img src="/api/media/screenshots/' + s.id + '/file" alt="" loading="lazy"></button>'
              : String(s.mime_type || '').startsWith('video/')
              ? '<video class="shot-video" src="/api/media/screenshots/' + s.id + '/file" controls preload="metadata" playsinline tabindex="0" aria-label="' + esc(_t('project.videoTileAria', 'Recording — press Enter to view full screen')) + '"></video>'
              : pdFileTileHtml(s)) +
            '<figcaption class="shot-body"><p class="shot-note muted small" dir="auto">' + (s.caption ? String(s.caption).replace(/[&<>]/g, (c2) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;' })[c2]) : '') + '</p>' +
            '<div class="row spread shot-actions"><span class="shot-state' + (s.resolved ? ' is-fixed' : '') + '">' + (s.resolved ? '✓ ' + _t('project.shotFixedLabel', 'fixed') : _t('project.shotOpenLabel', 'open problem')) + '</span>' +
            '<button type="button" class="ghost small danger" data-tshots-unpin="' + s.id + '" title="' + _t('project.shotUnpin', 'Unpin') + '">✕</button></div></figcaption></figure>',
          ).join('') + '</div>'
          dlg.showModal()
          dlg.addEventListener('click', async (ev) => {
            const zoomBtn = ev.target.closest('[data-tshots-zoom]')
            if (zoomBtn) {
              // stopPropagation: without it this click keeps bubbling to the document
              // handler, whose trailing "click outside the lightbox closes it" check
              // would kill the lightbox in the SAME event that opened it.
              // S83: no dlg.close() anymore — openShotLightbox mounts INSIDE the open
              // dialog (its top layer), so the pinned-pictures viewer stays open
              // underneath and the lightbox still paints above it.
              ev.stopPropagation()
              const img = zoomBtn.querySelector('img')
              if (img) openShotLightbox(img.getAttribute('src'), zoomBtn, zoomBtn.closest('.shot-card')?.parentElement)
              return
            }
            const un = ev.target.closest('[data-tshots-unpin]')
            if (!un) return
            try {
              await patchShot(un.getAttribute('data-tshots-unpin'), { taskId: null })
              window.hibana?.toast(_t('project.shotUnpinned', 'Unpinned'), 'info')
              dlg.close()
              bodyRefresh()
            } catch { window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err') }
          })
        }

        ctx.on('click', async (e) => {
          // S107: the ⋯ kebab toggle — open/close the per-card actions popover. Runs
          // FIRST so the toggle click never leaks into the action handlers below.
          const menuBtn = e.target.closest('[data-shot-menu]')
          if (menuBtn) {
            const pop = menuBtn.parentElement ? menuBtn.parentElement.querySelector('.spark-menu-pop') : null
            if (!pop) return
            const willOpen = pop.hidden
            closeShotMenus()
            pop.hidden = !willOpen
            if (willOpen) menuBtn.setAttribute('data-open', '')
            else menuBtn.removeAttribute('data-open')
            return
          }
          // A click on any popover ITEM is an action — the pop must be closed before
          // the action handlers run (the pin/note dialogs open above a dead pop
          // otherwise; toggle/delete refresh the grid and reset anyway).
          if (e.target.closest('.shot-card .spark-menu-pop')) closeShotMenus()
          const zoom = e.target.closest('[data-shot-zoom]')
          if (zoom) {
            const img = zoom.querySelector('img')
            if (img) openShotLightbox(img.getAttribute('src'), zoom, zoom.closest('.shot-card')?.parentElement)
            return
          }
          // S39: the note AREA itself is the edit trigger (role=button, tabindex=0 — the
          // tiny pencil alone was undiscoverable; the owner read it as "you can't add a
          // note"). Checked BEFORE the note button so both paths work.
          const noteArea = e.target.closest('[data-shot-note-edit]')
          if (noteArea) { shotNoteForm(noteArea.closest('.shot-card')); return }
          const noteBtn = e.target.closest('[data-shot-note]')
          if (noteBtn) { shotNoteForm(noteBtn.closest('.shot-card')); return }
          const pinBtn = e.target.closest('[data-shot-pin]')
          if (pinBtn) { const f = pinBtn.closest('.shot-card'); if (f) shotPinPicker(f); return }
          const unpin = e.target.closest('[data-shot-unpin]')
          if (unpin) {
            try {
              await patchShot(unpin.getAttribute('data-shot-unpin'), { taskId: null })
              window.hibana?.toast(_t('project.shotUnpinned', 'Unpinned'), 'info')
              bodyRefresh()
            } catch { window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err') }
            return
          }
          const taskShots = e.target.closest('[data-pd-shots]')
          if (taskShots) { e.preventDefault(); taskShotsDialog(taskShots.getAttribute('data-pd-shots')); return }
          const toggle = e.target.closest('[data-shot-toggle]')
          if (toggle) {
            const figure = toggle.closest('.shot-card')
            if (!figure) return
            const next = figure.dataset.resolved === '1' ? 0 : 1
            try {
              const res = await fetch('/api/screenshots/' + figure.dataset.shot, {
                method: 'PATCH',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ resolved: next }),
              })
              if (!res.ok) throw new Error('status ' + res.status)
              window.hibana?.toast(next ? _t('project.shotFixed', 'Marked fixed') : _t('project.shotReopened', 'Back to open'), 'info')
              shotsRefresh()
            } catch { window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err') }
            return
          }
          const del = e.target.closest('[data-shot-del]')
          if (del) {
            if (!await window.hibana.confirm(_t('project.shotDelConfirm', 'Delete this file?'), { title: _t('confirm.delFile', 'Delete file'), danger: true, confirmLabel: _t('confirm.delete', 'Delete') })) return
            try {
              const res = await fetch('/api/screenshots/' + del.getAttribute('data-shot-del'), { method: 'DELETE' })
              if (!res.ok) throw new Error('status ' + res.status)
              shotsRefresh()
            } catch { window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err') }
            return
          }
          // S83 (owner: "clicking to see screenshots in projects doesn't enlarge and
          // open"): this trailing guard used to fire on ANY click outside the lightbox —
          // including the click that just OPENED it from a dialog-hosted grid (the
          // grid's own listener opened it, then the event kept bubbling here and the
          // guard killed it in the same tick — the lightbox flashed and died). Zoom
          // triggers are exempt: their click means "open", never "close".
          if (shotLightbox && !e.target.closest('.shot-lightbox, [data-shot-zoom], [data-staged-zoom], [data-pde-shot-zoom], [data-tshots-zoom]')) closeShotLightbox()
          // S107: outside click closes any open ⋯ popover (the kebab itself and the
          // items are exempt — handled above).
          if (!e.target.closest('.shot-card .spark-menu')) closeShotMenus()
        })
        // S107: Esc closes the ⋯ popovers too (keyboard parity with the pd-task menus).
        ctx.on('keydown', (e) => { if (e.key === 'Escape') closeShotMenus() })
        // keyboard parity for the click-to-edit note (role="button" needs Enter/Space)
        ctx.on('keydown', (e) => {
          if (e.key !== 'Enter' && e.key !== ' ') return
          const noteArea = e.target.closest && e.target.closest('[data-shot-note-edit]')
          if (noteArea) { e.preventDefault(); shotNoteForm(noteArea.closest('.shot-card')) }
        })

        // --- batch q 2026-09-07: the STAGE select finally persists. The old htmx wiring
        // (hx-patch + js hx-vals) evaluated "this.value" in GLOBAL scope — the PATCH
        // shipped status=undefined, zod 400'd, and the stage silently never changed.
        // Now: change → PATCH → swap #pd-stage-badge in place (no full re-render, so an
        // in-progress description edit is never lost) + toast. The ذخیره button re-sends
        // the current value (idempotent — covers a failed change-save) and then navigates
        // back to the projects list, matching the user's mental model of "save".
        const patchStage = async (projectId, status) => {
          const escB = (s) => String(s ?? '').replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c])
          const res = await fetch(`/api/projects/${projectId}`, {
            method: 'PATCH',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ status }),
          })
          if (!res.ok) throw new Error(String(res.status))
          return res
        }
        ctx.on('change', (e) => {
          if (e.target?.id !== 'pd-stage') return
          const sel = e.target
          const projectId = sel.dataset.projectId || id
          const badge = document.getElementById('pd-stage-badge')
          patchStage(projectId, sel.value)
            .then(() => {
              // swap the badge with the freshly-rendered select's sibling? simplest robust:
              // re-render just the badge from the server's project payload (rule: server is
              // the authority for the label/icon pairing).
              return fetch(`/api/projects/${projectId}`).then((r) => r.json())
            })
            .then((body) => {
              const p = body?.project
              if (badge && p?.status) {
                // rebuild the badge span from the project row: same classes the server uses
                const ICONS = {
                  spark: '<path d="M9 18h6M10 22h4"/><path d="M12 2a7 7 0 0 0-4.2 12.6c.9.7 1.2 1.6 1.2 2.4h6c0-.8.3-1.7 1.2-2.4A7 7 0 0 0 12 2Z"/>',
                  planning: '<circle cx="12" cy="12" r="9"/><path d="M15.5 8.5l-1.9 5.1-5.1 1.9 1.9-5.1z"/>',
                  queued: '<path d="M7 3.5h10M7 20.5h10M8 3.5v2.6c0 1.9 1.6 3.1 4 5.9 2.4-2.8 4-4 4-5.9V3.5M8 20.5v-2.6c0-1.9 1.6-3.1 4-5.9 2.4 2.8 4 4 4 5.9v2.6"/>',
                  developing: '<circle cx="12" cy="12" r="9"/><path d="M10 8.5l5 3.5-5 3.5z" fill="currentColor" stroke="none"/>',
                  awaiting_dev: '<path d="M9 5.5v13M15 5.5v13"/>',
                  operational: '<path d="M12 2.5s4.5 3 4.5 8c0 2.6-1.6 4.6-1.6 6.5h-5.8c0-1.9-1.6-3.9-1.6-6.5 0-5 4.5-8 4.5-8Z"/><circle cx="12" cy="9.5" r="1.8"/><path d="M9.5 20.5h5"/>',
                  // S08/F4: the 6th stage's glyph — the ONE icon vocabulary's 'archive'
                  // path, verbatim from src/lib/html.ts (the S07 law: never a
                  // hand-drawn SVG; the m11 byte-compare is the twin's teeth).
                  archived: '<rect x="3.5" y="4.5" width="17" height="15" rx="1.5"/><path d="M3.5 9.5h17M10 9.5v3h4v-3"/>',
                }
                const label = sel.querySelector(`option[value="${p.status}"]`)?.textContent || p.status
                badge.innerHTML = `<span class="badge badge-${p.status}"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true">${ICONS[p.status] || ''}</svg>${escB(label)}</span>`
              }
              window.hibana?.toast(_t('project.stageSaved', 'Stage saved'), 'info', 3000)
            })
            .catch(() => {
              window.hibana?.toast(_t('dashboard.moveFailed', "Couldn't move it — try again"), 'err')
            })
        })
        ctx.on('click', (e) => {
          const save = e.target.closest('#pd-stage-save')
          if (!save) return
          e.preventDefault()
          const sel = document.getElementById('pd-stage')
          const projectId = save.dataset.projectId || id
          const finish = () => { window.hibanaNav ? window.hibanaNav.go('/projects.html') : (window.location.href = '/projects.html') }
          if (!sel) return finish()
          patchStage(projectId, sel.value).then(finish).catch(finish)
        })

        // --- S30 (user request 2026-09-12: "remove the whole thing"): the interactive
        // progress box (slider + milestone chips + Auto/Manual + note) is REMOVED, with
        // every handler. Progress is a read-only computed number: the header strip +
        // its sr-only % label, repainted by the task-board handlers through the shared
        // painter below (no more Auto/Manual split — there is only the computed value). ---
        const pdBoxDig = (n) => (document.documentElement.lang === 'fa' ? String(n).replace(/\d/g, (d) => '۰۱۲۳۴۵۶۷۸۹'[d]) : String(n))
        const paintProgress = (pct) => {
          const bar = document.querySelector('[data-pd-bar]')
          if (bar) bar.style.inlineSize = Math.max(0, Math.min(100, pct)) + '%'
          const sr = document.querySelector('[data-pd-pct-sr]')
          if (sr) sr.textContent = pdBoxDig(Math.max(0, Math.min(100, Math.round(pct)))) + '%'
        }
        // The shared repaint the task-board handlers call — now ALWAYS the computed pct.
        window.__pdPaintAutoProgress = (pct) => paintProgress(pct)

        // --- Hurdles drag-reorder (spec §4.3): delegated on the document so htmx fragment swaps
        // (toggle/add/delete re-render #hurdles) never need re-binding. ctx.on keeps the
        // listeners mounted — nav.js removes them when this page unmounts. ---
        let hurdleDrag = null
        let hurdleOver = null
        const clearHurdleOver = () => {
          if (hurdleOver) { hurdleOver.classList.remove('drag-over'); hurdleOver = null }
        }
        ctx.on('dragstart', (e) => {
          const h = e.target.closest('#hurdles [data-hurdle-id]')
          if (!h) return
          hurdleDrag = h
          e.dataTransfer.effectAllowed = 'move'
          h.classList.add('dragging')
        })
        ctx.on('dragover', (e) => {
          if (!hurdleDrag) return
          e.preventDefault()
          const h = e.target.closest('#hurdles [data-hurdle-id]')
          clearHurdleOver()
          if (!h || h === hurdleDrag) return
          const r = h.getBoundingClientRect()
          const after = e.clientY > r.top + r.height / 2
          h.parentElement.insertBefore(hurdleDrag, after ? h.nextSibling : h)
          hurdleOver = h
          h.classList.add('drag-over')
        })
        ctx.on('drop', async (e) => {
          if (!hurdleDrag) return
          e.preventDefault()
          const ids = [...document.querySelectorAll('#hurdles [data-hurdle-id]')].map((x) => x.dataset.hurdleId)
          try {
            if (ids.length > 1) {
              const res = await fetch(`/api/projects/${id}/hurdles/reorder`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ ids }),
              })
              if (!res.ok) throw new Error('reorder failed')
            }
          } catch (err) {
            window.hibana?.toast(_t('list.reorderFailed', 'Reorder failed — try again'), 'err')
          } finally {
            clearHurdleOver()
            if (hurdleDrag) hurdleDrag.classList.remove('dragging')
            hurdleDrag = null
          }
        })
        ctx.on('dragend', () => {
          clearHurdleOver()
          if (hurdleDrag) hurdleDrag.classList.remove('dragging')
          hurdleDrag = null
        })

        // --- Where-I-left-off AUTOSAVE (user request: typing saves itself, no button) -----
        // Debounced while typing, flushed on blur; delegated so htmx swaps of #project-body
        // (drag reorder, hurdle actions target only their lists, but the header status select
        // re-renders the body) never lose the behavior. ctx.on unmounts it on navigation.
        let noteBase = null // the value the field had when the user first touched it
        let noteValue = '' // the last value actually saved
        let noteTimer = null
        const noteStatus = (text) => {
          const el = document.getElementById('note-status')
          if (!el) return
          el.hidden = !text
          el.textContent = text || ''
        }
        const isNoteField = (el) => el instanceof HTMLTextAreaElement && el.matches('#project-body textarea[name="note"]')
        const saveNoteNow = async () => {
          noteTimer = null
          const ta = document.querySelector('#project-body textarea[name="note"]')
          if (!ta) return
          const value = ta.value
          if (value === noteValue) { noteStatus(''); return }
          if (noteValue === '' && value === noteBase) { noteStatus(''); return } // never modified
          try {
            const res = await fetch(`/api/projects/${id}/note`, {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ note: value }),
            })
            if (!res.ok) throw new Error('save failed')
            window.__hibanaProjectResumeTouch?.() // S105: a note save IS an interaction
            noteValue = value
            if (noteBase === null) noteBase = value
            noteStatus('✓ ' + _t('project.noteSaved', 'saved'))
            setTimeout(() => { if (ta.value === noteValue) noteStatus('') }, 1600)
          } catch {
            noteStatus('')
            window.hibana?.toast(_t('project.noteSaveFailed', "Couldn't auto-save — press Save note"), 'err')
          }
        }
        ctx.on('focusin', (e) => {
          if (!isNoteField(e.target)) return
          if (noteBase === null) noteBase = e.target.value
        })
        ctx.on('input', (e) => {
          if (!isNoteField(e.target)) return
          if (noteBase === null) noteBase = e.target.value
          clearTimeout(noteTimer)
          if (e.target.value !== noteValue) noteStatus('…')
          noteTimer = setTimeout(saveNoteNow, 800)
        })
        ctx.on('blur', (e) => {
          if (!isNoteField(e.target)) return
          clearTimeout(noteTimer)
          saveNoteNow()
        }, true) // blur doesn't bubble — capture phase

        // --- Hurdles composer (Quick-Notebook feel, user request) ---
        // Enter adds the current text (Shift+Enter = newline); the server splits pasted
        // multi-line blocks into one hurdle per line. Same htmx path as the ＋ button.
        ctx.on('keydown', (e) => {
          if (e.key !== 'Enter' || e.shiftKey || e.isComposing) return
          const ta = e.target
          if (!(ta instanceof HTMLTextAreaElement) || !ta.classList.contains('hurdle-compose-text')) return
          e.preventDefault()
          const text = ta.value.trim()
          if (!text || !window.htmx) return
          ta.value = ''
          window.htmx.ajax('POST', `/api/projects/${id}/hurdles`, {
            target: '#hurdles',
            swap: 'innerHTML',
            values: { text },
          })
        })

        // --- Hurdle hover-pen editing (user request 2026-09-05 — picked over dblclick) ---
        // Hover a hurdle → the pen appears (CSS); click it → the text becomes an input.
        // Enter/blur saves (PATCH /api/hurdles/:id {text}), Esc cancels; the list then
        // re-renders from the server so the markup stays single-sourced. Delegated so
        // htmx swaps of #hurdles (add/toggle/delete) never lose the behavior.
        ctx.on('click', (e) => {
          const pen = e.target.closest('[data-hurdle-edit]')
          if (!pen) return
          const li = pen.closest('[data-hurdle-id]')
          const span = li?.querySelector('.hurdle-text')
          if (!li || !span || li.querySelector('.hurdle-edit-input')) return
          const hurdleId = li.dataset.hurdleId
          const orig = span.textContent
          const refreshList = () => {
            if (window.htmx) window.htmx.ajax('GET', `/api/projects/${id}/hurdles`, { target: '#hurdles', swap: 'innerHTML' })
          }
          const input = document.createElement('input')
          input.className = 'hurdle-edit-input'
          input.maxLength = 500
          input.dir = 'auto'
          input.setAttribute('aria-label', _t('project.hurdleText', 'Hurdle text'))
          input.value = orig
          span.replaceWith(input)
          input.focus()
          input.select()
          let done = false
          const finish = async (save) => {
            if (done) return
            done = true
            const value = input.value.trim()
            input.remove()
            if (!save || !value || value === orig) { refreshList(); return }
            try {
              const res = await fetch(`/api/hurdles/${hurdleId}`, {
                method: 'PATCH',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ text: value }),
              })
              if (!res.ok) throw new Error('save failed')
              window.hibana?.toast(_t('sparks.saved', 'Saved'), 'ok')
            } catch {
              window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err')
            }
            refreshList()
          }
          input.addEventListener('keydown', (ev) => {
            if (ev.key === 'Enter') { ev.preventDefault(); finish(true) }
            if (ev.key === 'Escape') { ev.preventDefault(); finish(false) }
          })
          input.addEventListener('blur', () => finish(true))
        })

        // --- B3.3: Project detail tabs (Overview / Hurdles / Media / Links / Activity) ---
        // Delegated click handler so htmx swaps that re-render #project-body keep working.
        // Also supports keyboard arrow nav between tabs (WCAG tablist pattern).
        let pdActiveTab = 'notes' // batch (p): remember the open tab across htmx re-renders
        function switchTab(name) {
          pdActiveTab = name
          const root = document.getElementById('project-body')
          if (!root) return
          root.querySelectorAll('[data-detail-tab]').forEach((b) => {
            const on = b.dataset.detailTab === name
            b.classList.toggle('is-active', on)
            b.setAttribute('aria-selected', on ? 'true' : 'false')
            b.tabIndex = on ? 0 : -1
          })
          root.querySelectorAll('[data-detail-panel]').forEach((p) => {
            const on = p.dataset.detailPanel === name
            p.hidden = !on
            p.classList.toggle('is-active', on)
          })
        }
        ctx.on('click', (e) => {
          const tab = e.target.closest('[data-detail-tab]')
          if (tab && tab.closest('#project-body')) switchTab(tab.dataset.detailTab)
        })
        ctx.on('keydown', (e) => {
          const tab = e.target.closest('[data-detail-tab]')
          if (!tab || !e.target.closest('#project-body')) return
          if (e.key === 'ArrowRight' || e.key === 'ArrowLeft') {
            e.preventDefault()
            const tabs = [...document.querySelectorAll('[data-detail-tab]')]
            const idx = tabs.indexOf(tab)
            const next = e.key === 'ArrowRight' ? (idx + 1) % tabs.length : (idx - 1 + tabs.length) % tabs.length
            tabs[next].focus()
            switchTab(tabs[next].dataset.detailTab)
          }
        })
        // Re-select the tab that was OPEN before htmx swaps #project-body (status change
        // re-renders). The old code always forced Notes — a save from any other tab yanked
        // the user's view back. Default stays Notes (first tab in the (p) order).
        // S175: the board re-render also RE-FOLDS the collapsed boxes — the server always
        // ships them open, so the folded set is re-applied on every sweep (the same
        // remember-the-user's-place contract as pdActiveTab).
        for (const evt of ['htmx:afterSwap', 'afterSwap']) {
          ctx.on(evt, (e) => {
            if (e.target?.id === 'project-body' || e.detail?.target?.id === 'project-body') {
              switchTab(pdActiveTab)
              pdConsumeHash()
              pdConsumeColHash()
              pdApplyCollapsed()
            }
          })
        }
        // S95 (the rail tree's deep links): landing with a #detail-<tab> hash
        // (the rail's «Problems» leaf → #detail-problems) OPENS that tab — the
        // detail panels ship HIDDEN (Notes is the default) and arrive via the
        // #project-body htmx sweep, so the hash is consumed at the FIRST sweep
        // where the panel exists (pdConsumeHash runs at boot too, for any
        // future server-rendered body). Hard loads AND soft navigations both
        // land here (S64: the page's boot reads the fresh hash — the -page.js
        // reexec re-runs this closure with the fresh hash). ONCE by design: a
        // later re-render keeps the remembered tab (the contract above), never
        // re-forcing the hash tab mid-interaction. The progress board
        // (#pd-board, the «New ideas» leaf) is always visible — nav.js's
        // generic anchor scroll handles it. A hash naming no real panel is
        // ignored — never blank the detail area on a bogus fragment.
        let pdHashPending = /^#detail-([a-z]+)$/.test(location.hash)
        function pdConsumeHash() {
          if (!pdHashPending) return
          const m = /^#detail-([a-z]+)$/.exec(location.hash)
          const el = m ? document.getElementById('detail-' + m[1]) : null
          if (!el) return // panels not swept yet — stays pending for the next afterSwap
          pdHashPending = false
          switchTab(m[1])
          // S100 (the tab arrival flash): the tab STRIP pins WHICH section you
          // landed on — the button itself wears the mark (inset accent ring +
          // soft fill + the shared pdArrived flash, project-header.css), the
          // same arrival language the S99 board columns speak.
          const tabBtn = document.querySelector('[data-detail-tab="' + m[1] + '"]')
          if (tabBtn) tabBtn.classList.add('q-arrived')
          // rAF: the sweep's post-swap layout (htmx settling, the tab-fade) needs a
          // frame to settle — scrolling synchronously landed ~146px short in QA.
          requestAnimationFrame(() => { if (el.isConnected) el.scrollIntoView() })
        }
        pdConsumeHash()
        // S99 (the column arrival cue): a #pd-col-<status> landing (the rail tree's
        // leaf rows deep-link to the EXACT board column) marks THAT column — the
        // accent frame + the 3px inline-start lead edge joining the accent + a
        // 1.6s ring flash (.pd-col.q-arrived, project-header.css), the same
        // treatment the S97 board quadrants get. The columns arrive via the
        // #project-body htmx sweep, so the hash stays pending until the first
        // sweep that lands it (the pdConsumeHash cadence); ONCE per navigation.
        // A hash naming no real column stays quietly pending — never mark on a
        // bogus fragment. The SCROLL is nav.js's S95 section-anchor system.
        let pdColHashPending = /^#pd-col-([a-z_]+)$/.test(location.hash)
        // --- S175 (owner round): collapsible progress-board boxes -------------------
        // Every box header carries a [data-pd-col-collapse] chevron. Folding hides the
        // box's card list + Add button + action cluster (CSS via [data-collapsed] on the
        // column) and — the point — shrinks the box to fit-content so the REMAINING
        // boxes grow into the freed width (the board row is a flex track now).
        // PERSISTENCE (the owner's ask: "it must remain collapsed until the user
        // de-collapse them"): the folded set lives in the 'hibana-pd-cols-collapsed'
        // localStorage store — the dashboard's collapse contract (app.js
        // 'hibana-dash-collapsed'), so the pattern is one users already know. GLOBAL by
        // column key (not per project): the fold is a property of the BOARD UI ("I keep
        // Ideas folded"), and the phrase was about the section, not one project.
        // Re-applied on every #project-body sweep (the tab-remember contract above) and
        // unfolded by a #pd-col-<status> deep-link (pdConsumeColHash below). Declared
        // BEFORE pdConsumeColHash — the const must not sit in its TDZ when the initial
        // pdConsumeColHash() call runs against an already-swept board (soft-nav re-exec).
        const PD_COLLAPSE_KEY = 'hibana-pd-cols-collapsed'
        function pdCollapsedGet() { try { return JSON.parse(localStorage.getItem(PD_COLLAPSE_KEY) || '[]') } catch { return [] } }
        function pdCollapsedSet(arr) { try { localStorage.setItem(PD_COLLAPSE_KEY, JSON.stringify(arr)) } catch { /* storage blocked — session-only folding */ } }
        function pdApplyCollapsed() {
          const folded = pdCollapsedGet()
          document.querySelectorAll('#pd-board .pd-col[data-status]').forEach((col) => {
            const on = folded.includes(col.dataset.status)
            if (on) col.setAttribute('data-collapsed', '')
            else col.removeAttribute('data-collapsed')
            const btn = col.querySelector('[data-pd-col-collapse]')
            if (btn) btn.setAttribute('aria-expanded', on ? 'false' : 'true')
          })
        }
        ctx.on('click', (e) => {
          const btn = e.target.closest('[data-pd-col-collapse]')
          if (!btn || !btn.closest('#pd-board')) return
          e.preventDefault()
          const col = btn.closest('.pd-col')
          if (!col || !col.dataset.status) return
          const folded = pdCollapsedGet()
          const idx = folded.indexOf(col.dataset.status)
          if (idx === -1) folded.push(col.dataset.status)
          else folded.splice(idx, 1)
          pdCollapsedSet(folded)
          pdApplyCollapsed()
        })
        pdApplyCollapsed()
        function pdConsumeColHash() {
          if (!pdColHashPending) return
          const m = /^#pd-col-([a-z_]+)$/.exec(location.hash)
          const col = m ? document.getElementById('pd-col-' + m[1]) : null
          if (!col) return // the board hasn't been swept yet — stays pending
          pdColHashPending = false
          col.classList.add('q-arrived')
          // S175: a deep-link to a box means "show me its contents" — if that box was
          // left folded, unfold it (the fold is a layout preference, never a wall
          // between the rail tree and its leaf).
          const foldKey = col.dataset.status
          const folded = pdCollapsedGet()
          const fi = folded.indexOf(foldKey)
          if (foldKey && fi >= 0) {
            folded.splice(fi, 1)
            pdCollapsedSet(folded)
            pdApplyCollapsed()
          }
        }
        pdConsumeColHash()

        // --- P&T pack (Session 5): the task-preview deep link (?task=<id>) ------------
        // The dashboard's (and the tasks page's) task rows land here. The locate is
        // read-only: find the exact card by its STABLE ID (never the title), reveal
        // its column (unfold if folded — the pdConsumeColHash doctrine: the fold is a
        // layout preference, never a wall), bring it into view, and flash the
        // restrained temporary highlight (.pd-task-flash, project-header.css — the
        // .pd-col.q-arrived grammar one level down; reduced-motion keeps the tint,
        // drops the pulse). A card hidden beyond a column's 5-visible cap is reached
        // by expanding that column's own "more" reveal (driven through its button, the
        // sanctioned path). A task that never appears is gone (done/archived/deleted)
        // — the board still opened, so a quiet toast explains; nothing blocks.
        let pdTaskLocateDone = false
        let pdTaskLocateTries = 0
        function pdLocateDeepTask() {
          const wanted = new URLSearchParams(location.search).get('task')
          if (!wanted || pdTaskLocateDone) return
          const find = () => document.querySelector('.pd-task-wrap[data-pd-task="' + CSS.escape(wanted) + '"]')
          let card = find()
          if (!card) {
            // Beyond the 5-visible cap? Expand the unexpanded columns (the button's
            // own handler fetches + renders the hidden tail asynchronously).
            document.querySelectorAll('[data-pd-more]').forEach((btn) => {
              const list = btn.closest('[data-pd-tasks]')
              if (list && list.dataset.expanded !== '1') btn.click()
            })
            if (pdTaskLocateTries++ < 24) { setTimeout(pdLocateDeepTask, 130); return } // the async reveals settle
            window.hibana?.toast(_t('project.taskGone', "That task is no longer on this board — it may have been done, archived or deleted."), 'info')
            pdTaskLocateDone = true
            return
          }
          pdTaskLocateDone = true
          const col = card.closest('.pd-col')
          if (col && col.hasAttribute('data-collapsed')) {
            const foldKey = col.dataset.status
            const folded = pdCollapsedGet()
            const fi = folded.indexOf(foldKey)
            if (foldKey && fi >= 0) { folded.splice(fi, 1); pdCollapsedSet(folded); pdApplyCollapsed() }
          }
          const reduced = !!(window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches)
          requestAnimationFrame(() => {
            if (!card.isConnected) return
            card.scrollIntoView({ block: 'center', inline: 'nearest', behavior: reduced ? 'auto' : 'smooth' })
            card.classList.add('pd-task-flash')
            setTimeout(() => card && card.classList.remove('pd-task-flash'), reduced ? 2600 : 1900)
          })
        }

        // --- Redesigned header (user sketch 2026-08-29) ---------------------------------

        // Title: click the h1 (or its ✎ pen) → inline input; Enter/blur saves, Esc cancels.
        const refreshBody = () => {
          if (window.htmx) window.htmx.ajax('GET', `/api/projects/${id}`, { target: '#project-body', swap: 'innerHTML' })
        }
        const startTitleEdit = (h1) => {
          if (document.getElementById('pd-title-input')) return
          const input = document.createElement('input')
          input.id = 'pd-title-input'
          input.value = h1.textContent.trim()
          input.maxLength = 200
          input.dir = 'auto'
          h1.replaceChildren(input)
          input.focus()
          input.select()
          let done = false
          const finish = async (save) => {
            if (done) return
            done = true
            const value = input.value.trim()
            input.remove()
            if (!save || !value || value === h1.dataset.orig) { refreshBody(); return }
            try {
              const res = await fetch(`/api/projects/${id}`, {
                method: 'PATCH',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ title: value }),
              })
              if (!res.ok) throw new Error('save failed')
              window.hibana?.toast(_t('sparks.saved', 'Saved'), 'ok')
            } catch {
              window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err')
            }
            refreshBody()
          }
          h1.dataset.orig = input.value
          input.addEventListener('keydown', (ev) => {
            if (ev.key === 'Enter') { ev.preventDefault(); finish(true) }
            if (ev.key === 'Escape') { ev.preventDefault(); finish(false) }
          })
          input.addEventListener('blur', () => finish(true))
        }
        ctx.on('click', (e) => {
          const h1 = e.target.closest('#pd-title')
          if (!h1) return
          if (e.target.closest('[data-edit-title]') || e.target === h1) startTitleEdit(h1)
        })

        // Description: always-editable box, debounced autosave like the note field.
        let descTimer = null
        let descValue = null
        const descStatus = (txt) => {
          const el = document.getElementById('pd-desc-status')
          if (el) el.textContent = txt || ''
        }
        const saveDescNow = async () => {
          descTimer = null
          const ta = document.getElementById('pd-desc')
          if (!ta) return
          if (descValue === null) descValue = ta.value
          if (ta.value === descValue) { descStatus(''); return }
          try {
            const res = await fetch(`/api/projects/${id}`, {
              method: 'PATCH',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ description: ta.value }),
            })
            if (!res.ok) throw new Error('save failed')
            descValue = ta.value
            descStatus('✓ ' + _t('project.noteSaved', 'saved'))
            setTimeout(() => { if (ta.value === descValue) descStatus('') }, 1600)
          } catch {
            descStatus('')
            window.hibana?.toast(_t('project.noteSaveFailed', "Couldn't auto-save"), 'err')
          }
        }
        ctx.on('input', (e) => {
          if (e.target?.id !== 'pd-desc') return
          descStatus('…')
          clearTimeout(descTimer)
          descTimer = setTimeout(saveDescNow, 800)
        })
        ctx.on('blur', (e) => {
          if (e.target?.id !== 'pd-desc') return
          clearTimeout(descTimer)
          saveDescNow()
        }, true)

        // Tags: ＋ opens the popover; submit find-or-creates + attaches; × detaches.
        const tagPop = () => document.querySelector('[data-tag-pop]')
        ctx.on('click', (e) => {
          const pop = tagPop()
          if (!pop) return
          if (e.target.closest('[data-tag-add]')) {
            pop.hidden = false
            pop.querySelector('input[name=name]').focus()
            return
          }
          if (e.target.closest('[data-tag-cancel]') || !e.target.closest('[data-tag-pop]')) pop.hidden = true
        })
        ctx.on('submit', async (e) => {
          const pop = tagPop()
          if (!pop || e.target !== pop) return
          e.preventDefault()
          const name = pop.querySelector('input[name=name]').value.trim()
          if (!name) return
          try {
            const res = await fetch(`/api/projects/${id}/tags`, {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              // Phase 5 item 17: no color is sent — labels are the consistent grey now.
              body: JSON.stringify({ name }),
            })
            if (!res.ok) throw new Error('tag failed')
            const data = await res.json()
            pop.hidden = true
            pop.querySelector('input[name=name]').value = ''
            // local chip insert (no full reload — keeps the composer state). The chip
            // goes in BEFORE the ＋ برچسب button, so the add button keeps its fixed
            // position (Phase 5 item 5 — chips never push it around, whatever the user
            // does: adding, removing, re-adding).
            const holder = document.getElementById('pd-tags')
            const chip = document.createElement('span')
            chip.className = 'chip pd-tag-chip'
            chip.dir = 'auto' // S32: a Latin label chip reads LTR (dot/✕ order follows)
            chip.dataset.tagChip = data.id
            chip.textContent = name
            const x = document.createElement('button')
            x.type = 'button'
            x.className = 'ghost danger pd-tag-x'
            x.dataset.tagRemove = data.id
            x.setAttribute('aria-label', 'x')
            x.textContent = '✕'
            chip.appendChild(x)
            const addBtn = holder.querySelector('.pd-tag-add')
            if (addBtn) holder.insertBefore(chip, addBtn)
            else holder.appendChild(chip)
            window.hibana?.toast(_t('sparks.saved', 'Saved'), 'ok')
          } catch {
            window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err')
          }
        })
        ctx.on('click', async (e) => {
          const btn = e.target.closest('[data-tag-remove]')
          if (!btn) return
          const tagId = btn.dataset.tagRemove
          try {
            const res = await fetch(`/api/projects/${id}/tags/${tagId}`, { method: 'DELETE' })
            if (!res.ok) throw new Error('detach failed')
            const chip = document.querySelector(`[data-tag-chip="${tagId}"]`)
            if (chip) chip.remove()
          } catch {
            window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err')
          }
        })

        // --- Dev-task quick add (user request 2026-08-29, modal since 2026-09-15): adding
        // a task happens DIRECTLY in the project page's progress boxes — no trip to
        // board.html. Each column's «＋ Add task» opens the #pd-taskadd-modal dialog (see
        // the wiring below — wide textarea, long sentences fully visible); Enter creates
        // the task in that status and the chip/count/progress update in place. All
        // delegated so htmx re-renders of #project-body (status select etc.) keep working.
        // S256 (FE-13, audit remediation Phase 5): the byte-equal esc twin retires into
        // chip-render.js through the existing window.HibanaChips gating. project.html loads
        // chip-render.js?v=15 BEFORE this file, so the chip branch always resolves on the
        // real page; HibanaBoard (devboard.js, also loaded first) is the fallback root.
        // Output identical; one definition serves the whole island.
        const pdEsc = (s) => (window.HibanaChips ? window.HibanaChips.esc(s) : window.HibanaBoard.esc(s))
        const pdLang = () => (window.hibanaI18n && window.hibanaI18n.lang ? window.hibanaI18n.lang() : 'en')
        // S256 (FE-13): pdDig's byte-equal twin is devboard.js's faDig (the lang-gated
        // root — chip-render's internal faDig is unconditional, a different contract);
        // delegate to it. Output identical (both gate on hibanaI18n.lang() === 'fa').
        const pdDig = (s) => (window.HibanaBoard ? window.HibanaBoard.faDig(s) : String(s))
        const pdTasksLine = (done, total) => {
          let s = window.hibanaI18n?.t('pd.tasksDone')
          if (!s || s === 'pd.tasksDone') s = '{n} of {m} tasks done'
          return s.replace('{n}', pdDig(done)).replace('{m}', pdDig(total))
        }
        // Meta line under a task title (user request 2026-09-03): date + CLOCK — Jalali +
        // FA digits when fa (Intl persian calendar; project.html never loads the jalaali
        // vendor), Gregorian + 12h clock when en. UTC edge — twin of the server-side
        // taskMetaLabel() in routes/projects.ts.
        // S256 (FE-13): the client meta-line twin (PD_G_MONTHS + pdMetaLine) retired
        // into chip-render.js's metaLine/metaDateHtml — the SHARED home, pinned
        // byte-equal by e2e/s110-meta-parity.spec.ts. This is now the same gated
        // delegate board-page.js's metaDate has always used, so the two surfaces
        // share ONE implementation by construction. The fallback mirrors board-page's
        // (B().esc of the raw value — never fires on the real page; chip-render.js is
        // a static tag ahead of this file).
        const pdMetaDateHtml = (iso, done) => (window.HibanaChips
          ? window.HibanaChips.metaDateHtml(iso, done, pdLang())
          : (window.HibanaBoard ? window.HibanaBoard.esc(String(iso || '')) : String(iso || '')))

        // --- S29 follow-up (user request 2026-09-12): priorities + labels on tasks ----
        // The four priorities as the owner worded them (Urgent / High Priority /
        // Medium Priority / Low Priority), color-coded. The RANK drives the boxes'
        // AUTO-SORT (urgent first); the label rides the card meta + both modals' chips.
        // S256 (FE-13): the byte-equal long-label twin (PD_PRIO_LABEL + pdPrioLabel)
        // retired into chip-render.js's PRIO_LABEL/prioLabel (the shared home, already
        // exported). The fallback mirrors board-page.js's exact gate (B().prioLabel —
        // the SHORT names — never fires on the real page; chip-render.js is a static
        // tag ahead of this file).
        const pdPrioLabel = (p) => (window.HibanaChips ? window.HibanaChips.prioLabel(p, pdLang()) : window.HibanaBoard.prioLabel(p))
        const PD_PRIO_RANK = { urgent: 0, high: 1, medium: 2, low: 3 }
        const pdPrioRank = (p) => PD_PRIO_RANK[p] ?? 2
        // S144: keep the PRIORITY BANNER honest after any in-place priority change
        // (cycle, editor save, drop-adoption) — class swap + label + hint. Twin of the
        // banner markup in the card re-renderers.
        const pdSyncBanner = (wrap, prio) => {
          const banner = wrap && wrap.querySelector('.prio-banner')
          if (!banner) return
          const p = prio || 'medium'
          banner.className = 'prio-banner prio-' + p
          const lbl = banner.querySelector('.prio-banner-label')
          if (lbl) lbl.textContent = pdPrioLabel(p)
          const hint = _t('db.cyclePrio', 'Priority: {p} — click to change').replace('{p}', pdPrioLabel(p))
          banner.setAttribute('title', hint)
          banner.setAttribute('aria-label', hint)
        }
        // The banner button that PRECEDES the .pd-task inside every wrap (the old
        // prio-dot-btn lived INSIDE the title row; the banner fuses across the top).
        const pdBannerHtml = (prio) => {
          const p = prio || 'medium'
          const hint = pdEsc(_t('db.cyclePrio', 'Priority: {p} — click to change').replace('{p}', pdPrioLabel(p)))
          return `<button type="button" class="prio-banner prio-${pdEsc(p)}" data-pd-cycle-prio title="${hint}" aria-label="${hint}"><span class="prio-banner-label">${pdEsc(pdPrioLabel(p))}</span></button>`
        }
        // Label chips on a card — list = [{name, color}] (mirror of the server's
        // taskTagChips; the chip color is the tag's palette color).
        // S30 batch 5: the chip markup is the shared HibanaChips.tagChipsRow.
        const pdTagChipsHtml = (list, extra) => window.HibanaChips.tagChipsRow(list, extra)
        // Comma-separated labels input → names (Latin, Persian and Arabic separators).
        const pdParseTags = (raw) => (raw || '').split(/[,،؛]/).map((s) => s.trim()).filter(Boolean)
        // Live color preview chip next to a priority <select> (options styling varies
        // by browser; the chip is the guaranteed color signal).
        const pdSyncPrioChip = (chipId, prio) => {
          const chip = document.getElementById(chipId)
          if (!chip) return
          chip.className = 'pd-prio-chip prio-' + (prio || 'medium')
          const dot = chip.querySelector('.prio-dot')
          if (dot) dot.className = 'prio-dot prio-' + (prio || 'medium')
          const label = chip.querySelector('.pd-prio-chip-label')
          if (label) label.textContent = pdPrioLabel(prio)
        }
        // --- S30 batch 2 (user request): the board-preview FILTER BAR (priority × labels) ---
        // Twin of board.html's db-filter, adapted to the server-rendered preview: the
        // bar is client-built into [data-pd-filter] (the server mounts an empty div)
        // from the TRUTH payload (GET /api/projects/:id — the DOM renders only 5 per
        // column, so the label list cannot come from markup), and filtering HIDES wraps
        // in place instead of re-rendering — the htmx-swapped server markup survives.
        // Clicking a card's label chip toggles the same filter (GitHub behavior); the
        // priority DOT cycles priority without opening the editor.
        // S30 batch 4 (user request: "hover the project header strip → '3 urgent ·
        // 2 high · 5 medium'"): the computed bar carries a per-tier tooltip. The truth
        // rides pdTaskTruth (the full task list from the filter-bar fetch); every
        // add/move/delete/cycle keeps it in step and repaints the [data-pd-bar] title.
        // S33: sprint truth rides the SAME fetch (the project JSON carries the devboard
        // payload — sprints included). The «اسپرینت جدید» CTA + the deep-link
        // (?sprint=<id> from the sprint page's draft card) both read it from here.
        let pdSprintTruth = [] // [{id, name, version, description, is_draft, ended_at}]
        let pdSdDeepLinked = false
        let pdTaskTruth = [] // [{id, priority}]
        // S246 (spec pack Phase 7 — contract §12.3): the project's dep edges for
        // the embedded board's badge fold — the SAME flat {blocker_task_id,
        // blocked_task_id} join the board payload carries, read off the
        // /api/projects/:id detail pool (loadDetail's additive taskDeps key — the
        // recorded embedded-fold decision: the detail fetch it already makes
        // feeds the fold, ZERO new fetch sites). pdTruthWrap folds the badges
        // through the SHARED devboard.js stack with THIS pool + pdTaskTruth.
        let pdDepTruth = [] // [{blocker_task_id, blocked_task_id}]
        const pdTierLabel = (p) => {
          const map = { urgent: ['urgent', 'فوری'], high: ['high', 'اولویت بالا'], medium: ['medium', 'اولویت متوسط'], low: ['low', 'اولویت کم'] }
          const e = map[p] || map.medium
          return document.documentElement.lang === 'fa' ? e[1] : e[0]
        }
        const pdPaintBarTooltip = () => {
          const bar = document.querySelector('[data-pd-bar]')
          if (!bar) return
          const counts = { urgent: 0, high: 0, medium: 0, low: 0 }
          for (const t of pdTaskTruth) counts[t.priority || 'medium'] = (counts[t.priority || 'medium'] || 0) + 1
          const parts = ['urgent', 'high', 'medium', 'low'].filter((p) => counts[p] > 0)
            .map((p) => pdDig(counts[p]) + ' ' + pdTierLabel(p))
          bar.setAttribute('title', parts.join(' · '))
        }
        const pdTierTrack = (taskId, priority) => {
          const row = pdTaskTruth.find((t) => t.id === taskId)
          if (row) row.priority = priority || 'medium'
          else pdTaskTruth.push({ id: taskId, priority: priority || 'medium' })
          pdPaintBarTooltip()
        }
        const pdTierForget = (taskId) => {
          pdTaskTruth = pdTaskTruth.filter((t) => t.id !== taskId)
          pdPaintBarTooltip()
        }

        const pdFilterPrios = new Set()
        const pdFilterTags = new Set()
        let pdFilterKnown = [] // [{name, color}] — distinct labels across the project
        // S78: the third filter dimension — free-text search over the task's full raw
        // markdown (title + content, case-insensitive). Composes AND with priority ×
        // label (a search inside an active label filter narrows within it).
        let pdFilterQuery = ''
        // S242 (spec pack §7.5 — embedded-board parity decision): the embedded
        // progress board carries the SAME toolbar dimensions as /kanban (search →
        // sprint → priority → labels), so the SPRINT view filter ships here too —
        // the wraps already carry data-pd-sprint and the sprint truth rides the
        // same /api/projects/:id fetch. '' = All tasks; '__none' = No sprint; any
        // other value = a sprint id (any lifecycle state — a VIEW filter).
        let pdFilterSprint = ''
        const pdFilterSearchTimer = { t: null }
        const pdTaskTagNames = (wrap) => {
          try {
            return (JSON.parse(wrap.dataset.pdTags || '[]') || []).map((tg) => String((tg && tg.name) || '').toLowerCase()).filter(Boolean)
          } catch { return [] }
        }
        const pdFilterMatches = (wrap) => {
          if (pdFilterPrios.size && !pdFilterPrios.has(wrap.dataset.pdPriority || 'medium')) return false
          if (pdFilterTags.size) {
            const names = pdTaskTagNames(wrap)
            if (!names.some((n) => pdFilterTags.has(n))) return false
          }
          if (pdFilterQuery) {
            const title = wrap.querySelector('.pd-task-title')
            const hay = String((title && (title.getAttribute('data-raw-title') || title.textContent)) || wrap.textContent || '').toLowerCase()
            if (!hay.includes(pdFilterQuery)) return false
          }
          // S242: the sprint view filter — data-pd-sprint ('' = unassigned).
          if (pdFilterSprint) {
            const sid = String(wrap.dataset.pdSprint || '')
            if (pdFilterSprint === '__none' ? sid !== '' : sid !== pdFilterSprint) return false
          }
          return true
        }
        const pdFilterApply = () => {
          let shown = 0
          const wraps = document.querySelectorAll('.pd-task-wrap')
          wraps.forEach((w) => { const ok = pdFilterMatches(w); w.hidden = !ok; if (ok) shown++ })
          document.querySelectorAll('[data-pd-filter] [data-fp]').forEach((b) => {
            b.setAttribute('aria-pressed', pdFilterPrios.has(b.dataset.fp) ? 'true' : 'false')
            b.classList.toggle('is-on', pdFilterPrios.has(b.dataset.fp))
          })
          document.querySelectorAll('[data-pd-filter] [data-ft]').forEach((b) => {
            b.setAttribute('aria-pressed', pdFilterTags.has(b.dataset.ft) ? 'true' : 'false')
            b.classList.toggle('is-on', pdFilterTags.has(b.dataset.ft))
          })
          // S242: the sprint select re-syncs its value + is-on tint (a rebuild or a
          // clear can leave the DOM behind the state).
          const sprintSel = document.querySelector('[data-pd-filter-sprint]')
          if (sprintSel) {
            sprintSel.value = pdFilterSprint
            sprintSel.classList.toggle('is-on', !!pdFilterSprint)
          }
          const any = pdFilterPrios.size > 0 || pdFilterTags.size > 0 || pdFilterQuery !== '' || pdFilterSprint !== ''
          const clearBtn = document.querySelector('[data-pd-filter-clear]')
          if (clearBtn) clearBtn.hidden = !any
          const hint = document.querySelector('[data-pd-filter-shown]')
          if (hint) {
            hint.hidden = !any
            hint.textContent = _t('db.filterShown', '{n} of {m} shown').replace('{n}', pdDig(shown)).replace('{m}', pdDig(wraps.length))
          }
          // S78: an honest miss state — a filter that matches NOTHING must say so (the
          // columns would otherwise just look mysteriously empty). Same recipe as the
          // projects list's .pg-filter-empty: dimmed icon + title + a Clear-filters CTA.
          const emptyEl = document.querySelector('[data-pd-filter-empty]')
          if (emptyEl) {
            const miss = any && shown === 0 && wraps.length > 0
            emptyEl.hidden = !miss
            if (miss) {
              const btn = emptyEl.querySelector('[data-pd-filter-empty-clear]')
              if (btn) btn.textContent = _t('db.filterClear', 'Clear filter')
            }
          }
          // S243 (Screen G — the embedded-board parity decision, SHIPPED): the
          // compact overview refreshes with the filter state on EVERY apply (the
          // toggles, the search, the swap rebuilds all funnel here).
          pdRenderSprintOv()
        }
        // S243 (spec §7.4 + Screen G — the embedded board's compact overview twin):
        // selecting a NAMED sprint in the filter mounts the panel under the bar —
        // identity + lifecycle state, the five lane counts + total (the §12.5 client
        // fold — S243b: over the FETCHED truth with the DOM wraps' live statuses
        // overriding, via pdOvRows(); NEVER the capped DOM alone), and the lifecycle
        // actions the state permits through the SHARED devboard.js stack (spec §18:
        // one implementation, no forking) — the sprints pool + the fold rows + the
        // project id ride opts, since HibanaBoard.state is NOT loaded here.
        function pdRenderSprintOv() {
          const bar = document.querySelector('[data-pd-filter]')
          if (!bar) return
          let ov = document.querySelector('[data-pd-sprint-ov]')
          const s = pdFilterSprint && pdFilterSprint !== '__none'
            ? pdSprintTruth.find((x) => x && x.id === pdFilterSprint) || null
            : null
          if (!s) { if (ov) ov.hidden = true; return }
          if (!ov) {
            ov = document.createElement('div')
            ov.className = 'db-sprint-ov'
            ov.dataset.pdSprintOv = ''
            bar.insertAdjacentElement('afterend', ov)
          }
          const ovSt = window.HibanaBoard ? window.HibanaBoard.sprintStatusOf(s) : (s.status || (s.ended_at ? 'completed' : s.is_draft ? 'planned' : 'active'))
          // S243b: the fold's rows — the FETCHED truth (accurate: the DOM caps at
          // 5 wraps per column), with the DOM wraps' LIVE statuses overriding (a
          // cross-column drag patches the wrap in place without a refresh; the
          // fetched status lags until the next bodyRefresh/pdRepaintColumns).
          const fold = window.HibanaBoard ? window.HibanaBoard.sprintLaneCounts(s.id, pdOvRows()) : { counts: {}, total: 0 }
          const badgeMap = {
            active: ['sp-st-active', _t('db.sprintSt.active', 'Active')],
            planned: ['sp-st-planned', _t('db.sprintSt.planned', 'Planned')],
            paused: ['sp-st-paused', _t('db.sprintSt.paused', 'Paused')],
            completed: ['sp-st-completed', _t('db.sprintSt.completed', 'Completed')],
          }
          const bm = badgeMap[ovSt] || badgeMap.planned
          const dueTxt = s.due_at
            ? '<span class="db-sprint-ov-due muted small">' + pdEsc(_t('db.ov.due', 'Due {d}').replace('{d}', new Date(s.due_at).toLocaleDateString(document.documentElement.lang === 'fa' ? 'fa-IR' : 'en-US', { month: 'short', day: 'numeric', timeZone: 'UTC' }))) + '</span>'
            : ''
          const acts = []
          if (ovSt === 'planned') acts.push('<button type="button" class="btn small" data-pd-ov-start>▸ ' + pdEsc(_t('db.startSprint', 'Start sprint')) + '</button>')
          if (ovSt === 'paused') acts.push('<button type="button" class="btn small" data-pd-ov-resume>▸ ' + pdEsc(_t('db.resumeSprint', 'Resume')) + '</button>')
          if (ovSt === 'active') {
            acts.push('<button type="button" class="btn ghost small" data-pd-ov-pause>⏸ ' + pdEsc(_t('db.pauseSprint', 'Pause sprint')) + '</button>')
            acts.push('<button type="button" class="btn ghost small" data-pd-ov-finish>⏹ ' + pdEsc(_t('db.finishSprint', 'Finish sprint')) + '</button>')
          }
          // S245 (Screen J1 — the embedded twin): any NON-COMPLETED sprint with a
          // deadline gets the Extend action → the shared J1 dialog (the impact
          // fold rides pdOvRows — the fetched truth, never the capped DOM).
          if (ovSt !== 'completed' && s.due_at) {
            acts.push('<button type="button" class="btn ghost small" data-pd-ov-extend>⏱ ' + pdEsc(_t('db.extendSprint', 'Extend')) + '</button>')
          }
          acts.push('<a class="btn ghost small" data-pd-ov-settings href="/sprint.html?project=' + encodeURIComponent(id) + '&sprint=' + encodeURIComponent(s.id) + '">⚙ ' + pdEsc(_t('db.ov.settings', 'Settings')) + '</a>')
          const ST_LABELS = {
            idea: _t('db.st.idea', 'New Ideas'), bug: _t('db.st.bug', 'Problems'), planned: _t('db.st.planned', 'Plans'),
            in_progress: _t('db.st.inprog', 'In Progress'), done: _t('db.st.done', 'Implemented'),
          }
          ov.hidden = false
          ov.dataset.sprintId = s.id
          ov.innerHTML =
            '<div class="row db-sprint-ov-head">' +
              '<span class="db-sprint-ov-glyph" aria-hidden="true">' + pdEsc(s.emoji ? String(s.emoji) : '◆') + '</span>' +
              '<span class="db-sprint-ov-name" dir="auto">' + pdEsc(s.name || '') + '</span>' +
              '<span class="sp-list-badge ' + bm[0] + '">' + pdEsc(bm[1]) + '</span>' +
              dueTxt +
              '<span class="db-flex-gap"></span>' +
              '<div class="row db-sprint-ov-actions">' + acts.join('') + '</div>' +
            '</div>' +
            '<div class="db-sprint-ov-counts" role="table" aria-label="' + pdEsc(_t('db.ov.counts', 'Task counts by Kanban column')) + '">' +
              ['idea', 'bug', 'planned', 'in_progress', 'done'].map((st) =>
                '<span class="db-sprint-ov-count" role="row"><span class="db-sprint-ov-lane" role="cell">' + pdEsc(ST_LABELS[st]) + '</span><b role="cell">' + pdDig(String(fold.counts[st] || 0)) + '</b></span>').join('') +
              '<span class="db-sprint-ov-count db-sprint-ov-total" role="row"><span class="db-sprint-ov-lane" role="cell">' + pdEsc(_t('db.ov.total', 'Total')) + '</span><b role="cell">' + pdDig(String(fold.total)) + '</b></span>' +
            '</div>'
        }
        // S243b (the overview-accuracy fix): ONE rows-builder for the embedded
        // board's sprint folds — the fetched pdTaskTruth (accurate: the server
        // renders at most MAX_VISIBLE=5 wraps per column, so a DOM-only fold
        // undercounts lanes with 6+ tasks and can even OMIT a sprint's tasks when
        // other cards fill the column's 5 slots first) with the DOM wraps' live
        // statuses overriding (a cross-column drag patches data-pd-status in place;
        // the fetched status lags until the next refresh). Both the compact
        // overview and the shared H1/H2 dialogs consume THIS — the /kanban twin
        // folds state.tasks (the full payload) directly.
        const pdOvRows = () => {
          const domStatus = new Map()
          document.querySelectorAll('.pd-task-wrap').forEach((w) => {
            if (w.dataset.pdTask) domStatus.set(w.dataset.pdTask, w.dataset.pdStatus || 'idea')
          })
          // S245: due_at rides the fold rows too — the J1 impact preview (the
          // inheritors-vs-overrides counts) reads it on this surface.
          return pdTaskTruth.map((t) => ({ sprint_id: t.sprint_id ?? null, status: domStatus.get(t.id) || t.status || 'idea', due_at: t.due_at ?? null }))
        }
        // S243 (Screen G): the overview's lifecycle actions — delegated like the bar
        // (the panel is rebuilt inside the swap); the shared stack carries the
        // sprints pool + the accurate fold rows, and onDone = the IN-PLACE bodyRefresh
        // (the archive-done contract, never location.reload).
        ctx.on('click', (e) => {
          const ovBtn = e.target.closest('[data-pd-ov-start],[data-pd-ov-resume],[data-pd-ov-pause],[data-pd-ov-finish],[data-pd-ov-extend]')
          if (!ovBtn) return
          const ov = ovBtn.closest('[data-pd-sprint-ov]')
          const s = ov && ov.dataset.sprintId ? pdSprintTruth.find((x) => x && x.id === ov.dataset.sprintId) : null
          if (!s || !window.HibanaBoard) return
          const opts = { sprints: pdSprintTruth, taskRows: pdOvRows(), projectId: id, onDone: bodyRefresh }
          if (ovBtn.matches('[data-pd-ov-start],[data-pd-ov-resume]')) window.HibanaBoard.startSprintWithConflict(s.id, opts)
          else if (ovBtn.matches('[data-pd-ov-pause]')) window.HibanaBoard.confirmSprintPause(s, opts)
          else if (ovBtn.matches('[data-pd-ov-finish]')) window.HibanaBoard.openSprintFinish(s, opts)
          else if (ovBtn.matches('[data-pd-ov-extend]') && window.HibanaBoard.openSprintDeadlineExtend) window.HibanaBoard.openSprintDeadlineExtend(s, opts)
        })
        const pdFilterBuild = async () => {
          // S32 flake fix (caught by the FA-locale guard under full-suite load): the bar
          // builds on the FIRST htmx afterSwap, which can beat ensureFaDict — the prio
          // BUTTONS read pdLang() (immediate, server-set) but the group labels + clear
          // button read _t() (needs the fetched dict) — the mixed EN-labels/Farsi-buttons
          // state the guard flagged. Await the dict promise (resolved → instant no-op on
          // every later swap); a failed fetch falls through to the EN fallbacks.
          try { await window.hibanaI18n?.ready } catch { /* dict unavailable — EN fallbacks */ }
          const bar = document.querySelector('[data-pd-filter]')
          const grid = document.querySelector('.pd-board-grid')
          if (!bar || !grid) return
          if (bar.childElementCount) return // already built (idempotent)
          // label truth from the API (once — the bar re-renders from pdFilterKnown)
          try {
            const res = await fetch('/api/projects/' + id)
            if (res.ok) {
              const data = await res.json()
              // S30 batch 4: the tier-tooltip truth (every task's priority).
              // S243b (the overview-accuracy fix): the rows also carry sprint_id +
              // status — the §12.5 fold for the embedded compact overview + the
              // shared H1/H2 dialogs reads THIS fetched truth, never the capped DOM
              // (the server renders at most 5 wraps per column; a lane with 6+ of a
              // sprint's tasks — or a column whose 5 slots other cards fill first —
              // would undercount or omit them entirely).
              // S245 (spec pack Phase 6): the rows also carry title + due_at + the
              // additive effective_* triple (the detail pool's devTasks carry them
              // since S244) — the J1 impact fold (due_at) + the J2/J3 routing
              // (effective_due_source) + the §13.4 origin ride-along
              // (effective_due_origin_at) read the fetched truth on THIS surface.
              pdTaskTruth = ((data.project ? data.project.devTasks : data.devTasks) || []).map((t) => ({
                id: t.id, priority: t.priority || 'medium', sprint_id: t.sprint_id ?? null, status: t.status || 'idea',
                title: t.title || '', due_at: t.due_at ?? null,
                effective_due_at: t.effective_due_at ?? null,
                effective_due_source: t.effective_due_source ?? null,
                effective_due_origin_at: t.effective_due_origin_at ?? null,
              }))
              // S33: the sprint truth (draft detection + deep-link targets).
              pdSprintTruth = (data.project ? data.project.sprints : data.sprints) || []
              // S246: the dep edges ride the same detail fetch (the embedded-fold
              // decision — the badges' pool, never a second request).
              pdDepTruth = (data.project ? data.project.taskDeps : data.taskDeps) || []
              if (!pdSdDeepLinked) {
                const sp = new URLSearchParams(location.search).get('sprint')
                if (sp) { pdSdDeepLinked = true; pdSprintOpenDoc(sp) }
              }
              pdPaintBarTooltip()
              const rows = (data.project ? data.project.devTaskTags : data.devTaskTags) || []
              const seen = new Set()
              pdFilterKnown = []
              for (const r of rows) {
                const k = String(r.name || '').toLowerCase()
                if (k && !seen.has(k)) { seen.add(k); pdFilterKnown.push({ name: r.name, color: r.color }) }
              }
              pdFilterKnown.sort((a, b) => String(a.name).localeCompare(String(b.name)))
            }
          } catch { /* offline — the bar still renders with the priority toggles */ }
          const prioBtn = (p) => '<button type="button" class="chip db-filter-prio prio-' + p + '" data-fp="' + p + '" aria-pressed="false" title="' + pdEsc(_t('db.filterPrioHint', 'Show only {p} tasks').replace('{p}', pdPrioLabel(p))) + '"><span class="prio-dot prio-' + p + '"></span>' + pdEsc(pdPrioLabel(p)) + '</button>'
          // S242 (spec §7.5 — embedded parity): the compact SPRINT filter, the
          // /kanban bar's twin — All tasks (default) + No sprint + every project
          // sprint (any lifecycle state) with its emoji-or-default glyph + name.
          const sprintSel = '<select class="db-filter-sprint' + (pdFilterSprint ? ' is-on' : '') + '" data-pd-filter-sprint aria-label="' + pdEsc(_t('db.filterSprint', 'Sprint filter')) + '" title="' + pdEsc(_t('db.filterSprint', 'Sprint filter')) + '">' +
            '<option value="">' + pdEsc(_t('db.filterSprintAll', 'All tasks')) + '</option>' +
            '<option value="__none"' + (pdFilterSprint === '__none' ? ' selected' : '') + '>' + pdEsc(_t('db.noSprint', 'No sprint')) + '</option>' +
            pdSprintTruth.map((s) => '<option value="' + pdEsc(s.id) + '"' + (pdFilterSprint === s.id ? ' selected' : '') + '>' + pdEsc((s.emoji ? s.emoji + ' ' : '◆ ') + s.name) + '</option>').join('') +
          '</select>'
          bar.innerHTML =
            '<input type="search" class="db-filter-search" data-pd-filter-q placeholder="' + pdEsc(_t('db.filterSearchPh', 'Search tasks…')) + '" aria-label="' + pdEsc(_t('db.filterSearchPh', 'Search tasks…')) + '" autocomplete="off" spellcheck="false" dir="auto" value="' + pdEsc(pdFilterQuery) + '">' +
            sprintSel +
            '<span class="db-filter-label muted small">' + pdEsc(_t('db.filterPrio', 'Priority')) + '</span>' +
            ['urgent', 'high', 'medium', 'low'].map(prioBtn).join('') +
            (pdFilterKnown.length
              ? '<span class="db-filter-label muted small">' + pdEsc(_t('db.filterLabels', 'Labels')) + '</span>' +
                pdFilterKnown.map((tg) =>
                  '<button type="button" dir="auto" class="chip db-filter-tag" data-ft="' + pdEsc(String(tg.name).toLowerCase()) + '" style="color:' + pdEsc(tg.color || '#8AB8F0') + '" aria-pressed="false" title="' + pdEsc(_t('db.filterTagHint', 'Click to filter by this label')) + '"><span style="color:' + pdEsc(tg.color || '#8AB8F0') + '">●</span> ' + pdEsc(tg.name) + '</button>'
                ).join('')
              : '') +
            '<button type="button" class="chip db-filter-clear" data-pd-filter-clear hidden>✕ ' + pdEsc(_t('db.filterClear', 'Clear filter')) + '</button>' +
            '<span class="muted small db-filter-shown" data-pd-filter-shown hidden></span>'
          // S78: the search field's sibling miss state rides right under the bar —
          // SAME structure + classes as the projects list's S76 .pg-filter-empty
          // (empty-state skeleton + the scan-drift/hover/focus polish rides along).
          if (!bar.parentElement.querySelector('[data-pd-filter-empty]')) {
            bar.insertAdjacentHTML('afterend',
              '<div class="empty-state empty pg-filter-empty db-filter-empty" data-pd-filter-empty hidden>' +
                '<span class="empty-state-icon" aria-hidden="true"><svg class="icon" viewBox="0 0 24 24"><circle cx="11" cy="11" r="7"/><path d="M20 20l-4-4"/></svg></span>' +
                '<p class="empty-state-title">' + pdEsc(_t('db.filterEmpty', 'No tasks match your filters')) + '</p>' +
                '<p class="empty-state-text">' + pdEsc(_t('db.filterEmptyText', 'Try another word, or clear the filters to see every task.')) + '</p>' +
                '<button type="button" class="empty-state-cta btn ghost" data-pd-filter-empty-clear>' + pdEsc(_t('db.filterClear', 'Clear filter')) + '</button>' +
              '</div>')
          }
          bar.hidden = false
          // re-sync pressed states + the hidden wraps (a fresh server render came in)
          pdFilterApply()
        }
        // filter-bar toggles (delegated — the bar is rebuilt on every htmx swap of
        // #project-body, so no cached refs; the sets survive because they live here).
        ctx.on('click', (e) => {
          const fp = e.target.closest('[data-pd-filter] [data-fp]')
          if (fp) {
            e.preventDefault()
            const v = fp.dataset.fp
            if (pdFilterPrios.has(v)) pdFilterPrios.delete(v); else pdFilterPrios.add(v)
            pdFilterApply()
            return
          }
          const ft = e.target.closest('[data-pd-filter] [data-ft]')
          if (ft) {
            e.preventDefault()
            const v = ft.dataset.ft
            if (pdFilterTags.has(v)) pdFilterTags.delete(v); else pdFilterTags.add(v)
            pdFilterApply()
            return
          }
          if (e.target.closest('[data-pd-filter-clear]')) {
            e.preventDefault()
            pdFilterPrios.clear(); pdFilterTags.clear()
            pdFilterQuery = ''
            pdFilterSprint = '' // S242: the sprint dimension clears with the rest
            const q = document.querySelector('[data-pd-filter-q]')
            if (q) q.value = ''
            pdFilterApply()
            return
          }
          // S78: the miss state's own CTA clears everything (the bar's ✕ stays for
          // small refinements — this one is the recovery path from a dead end).
          if (e.target.closest('[data-pd-filter-empty-clear]')) {
            e.preventDefault()
            pdFilterPrios.clear(); pdFilterTags.clear()
            pdFilterQuery = ''
            pdFilterSprint = '' // S242: the sprint dimension clears with the rest
            const q = document.querySelector('[data-pd-filter-q]')
            if (q) { q.value = ''; q.focus() }
            pdFilterApply()
            return
          }
          // a card's label chip toggles the same label filter (GitHub behavior)
          const tagChip = e.target.closest('.pd-task .pd-tag[data-pd-tag-name]')
          if (tagChip) {
            e.preventDefault()
            const v = String(tagChip.dataset.pdTagName || '').toLowerCase()
            if (!v) return
            if (pdFilterTags.has(v)) pdFilterTags.delete(v); else pdFilterTags.add(v)
            pdFilterApply()
            return
          }
          // the prio-dot: cycle low → medium → high → urgent WITHOUT opening the editor
          const cycleDot = e.target.closest('[data-pd-cycle-prio]')
          if (cycleDot) {
            e.preventDefault()
            const wrap = cycleDot.closest('.pd-task-wrap')
            const tid = wrap && wrap.dataset.pdTask
            if (!wrap || !tid) return
            const order = ['low', 'medium', 'high', 'urgent']
            const cur = wrap.dataset.pdPriority || 'medium'
            const next = order[(order.indexOf(cur) + 1 + order.length) % order.length] || 'medium'
            wrap.dataset.pdPriority = next
            pdTierTrack(tid, next)
            // S144 (the priority banner): the BANNER is the indicator + the cycle button
            // now — pdSyncBanner swaps its class + label + hint in place. The old dot /
            // .pd-meta-prio updates are gone with those elements.
            pdSyncBanner(wrap, next)
            const col = wrap.closest('[data-pd-tasks]')
            if (col) pdSortWrap(col, wrap)
            fetch('/api/devtasks/' + tid, {
              method: 'PATCH',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ priority: next }),
            }).catch(() => {
              window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err')
              location.reload()
            })
          }
        })
        // Build the bar once the body is here — the page boots with an EMPTY
        // #project-body (hx-get on load), so the first build lands on htmx:afterSwap;
        // every later swap re-renders the server markup (the bar div comes back empty)
        // and the rebuild restores the toggles from the LIVE filter sets.
        ctx.on('htmx:afterSwap', () => { pdFilterBuild() })
        pdFilterBuild()
        // S78: the search field — debounced (120ms) free-text filter over the cards'
        // raw markdown; Esc clears (input-level; the page-level Esc handler stays
        // untouched). The bar is rebuilt on every swap, so the handler is delegated.
        ctx.on('input', (e) => {
          if (!e.target.closest || !e.target.closest('[data-pd-filter-q]')) return
          clearTimeout(pdFilterSearchTimer.t)
          pdFilterSearchTimer.t = setTimeout(() => {
            pdFilterQuery = String(e.target.value || '').trim().toLowerCase()
            pdFilterApply()
          }, 120)
        })
        // S242 (spec §7.5): the sprint filter select — delegated change, hide-in-place
        // (the same pdFilterApply the other dimensions ride).
        ctx.on('change', (e) => {
          if (!e.target.closest || !e.target.closest('[data-pd-filter-sprint]')) return
          pdFilterSprint = String(e.target.value || '')
          pdFilterApply()
        })
        ctx.on('keydown', (e) => {
          if (e.key !== 'Escape') return
          if (!e.target.closest || !e.target.closest('[data-pd-filter-q]')) return
          if (String(e.target.value || '') !== '') {
            e.stopPropagation() // don't bubble into dialog-close handlers
            e.preventDefault()
            e.target.value = ''
            pdFilterQuery = ''
            pdFilterApply()
          }
        })

        // --- S33 (user request 2026-09-13): «اسپرینت جدید» → modal → «ورود به اسپرینت»
        //     → the FULL-SCREEN sprint editor with code blocks -------------------------
        // Flow: the board head's [data-pd-new-sprint] CTA opens #pd-sprintnew-modal
        // (name + version + description). Create POSTs a DRAFT (0034); a 409
        // draft_exists flips the SAME form into edit-the-draft mode (prefill + PATCH).
        // The created view's big button ENTERS the sprint: #pd-sprintdoc-modal — a true
        // full-bleed editor (H2/H3 · bold · italic · bullet/numbered list · quote ·
        // inline code · CODE BLOCKS · link · divider) with live preview + AUTOSAVE
        // (debounced PATCH /api/sprints/:id {description}). ?sprint=<id> deep-links in
        // (the sprint page's draft card links here). The bidi law applies: the textarea
        // keeps the locale dir as the typing default while polish-batch.css gives it
        // per-line plaintext; fenced blocks render as LTR .t-code islands in preview.
        const pdSprintNewModal = () => document.getElementById('pd-sprintnew-modal')
        const pdSdModal = () => document.getElementById('pd-sprintdoc-modal')
        let pdSprintNewMode = 'create' // 'create' | 'edit' (an existing draft)
        let pdSprintEditId = '' // the draft being edited / the sprint just created
        let sdSprint = null // the open editor's subject {id, name, version}
        let sdTimer = null // autosave debounce
        let sdPreviewTimer = null
        let sdStatusTimer = null
        let sdDirty = false
        let sdSaving = false

        // -- new-sprint modal plumbing --------------------------------------------------
        const pdSprintShowView = (which) => { // 'fields' | 'done'
          const fields = document.getElementById('pd-sprintnew-fields')
          const actions = document.getElementById('pd-sprintnew-actions')
          const done = document.getElementById('pd-sprintnew-done')
          const err = document.getElementById('pd-sprintnew-error')
          if (fields) fields.hidden = which !== 'fields'
          if (actions) actions.hidden = which !== 'fields'
          if (done) done.hidden = which !== 'done'
          if (err) { err.hidden = true; err.textContent = '' }
        }
        const pdSprintSetMode = (mode, draft) => {
          pdSprintNewMode = mode
          pdSprintEditId = mode === 'edit' && draft ? draft.id : ''
          const nameIn = document.getElementById('pd-sprintnew-name')
          const verIn = document.getElementById('pd-sprintnew-version')
          const descIn = document.getElementById('pd-sprintnew-desc')
          const hint = document.getElementById('pd-sprintnew-hint')
          const label = document.getElementById('pd-sprintnew-save-label')
          if (nameIn) nameIn.value = mode === 'edit' && draft ? (draft.name || '') : ''
          if (verIn) verIn.value = mode === 'edit' && draft ? (draft.version || '') : ''
          if (descIn) descIn.value = mode === 'edit' && draft ? (draft.description || '') : ''
          if (hint) hint.textContent = mode === 'edit'
            ? _t('sprint.draftExists', 'A draft sprint is already open here — you are editing it.')
            : _t('sprint.draftHint', 'Born as a draft — start it later from the sprint timeline.')
          if (label) label.textContent = mode === 'edit'
            ? _t('sprint.update', 'Update draft')
            : _t('sprint.create', 'Create sprint')
        }
        const pdSprintPaintCount = () => {
          // keep the «اسپرینت‌ها n» badge honest after a create
          const link = document.querySelector('.pd-board-head a[href^="/sprint.html"]')
          if (!link) return
          let span = link.querySelector('.pd-sprint-count')
          if (!span) { span = document.createElement('span'); span.className = 'pd-sprint-count'; link.appendChild(span) }
          span.textContent = pdDig(String(pdSprintTruth.length))
        }
        const pdSprintTruthTrack = (s) => {
          const i = pdSprintTruth.findIndex((x) => x && x.id === s.id)
          if (i >= 0) pdSprintTruth[i] = { ...pdSprintTruth[i], ...s }
          else pdSprintTruth.push(s)
          pdSprintPaintCount()
        }
        const pdSprintDoneView = (name, version) => {
          pdSprintShowView('done')
          const nameEl = document.getElementById('pd-sprintnew-done-name')
          if (nameEl) nameEl.textContent = version ? name + ' · ' + version : (name || '')
          window.hibana?.toast(_t('sprint.created', 'Sprint created'))
        }
        // CTA click → open the modal (create mode, or prefill the existing draft)
        ctx.on('click', (e) => {
          const cta = e.target.closest('[data-pd-new-sprint]')
          if (!cta) return
          e.preventDefault()
          const m = pdSprintNewModal()
          if (!m) return
          pdSprintShowView('fields')
          const draft = pdSprintTruth.find((s) => s && s.is_draft)
          pdSprintSetMode(draft ? 'edit' : 'create', draft)
          m.showModal()
          setTimeout(() => { const n = document.getElementById('pd-sprintnew-name'); if (n) n.focus() }, 30)
        })
        // close paths + the ENTER button (the reason this modal exists)
        ctx.on('click', (e) => {
          if (e.target.closest('#pd-sprintnew-close') || e.target.closest('#pd-sprintnew-cancel') || e.target.closest('#pd-sprintnew-done-close')) {
            const m = pdSprintNewModal()
            if (m && m.open) m.close()
            return
          }
          const enter = e.target.closest('#pd-sprintnew-enter')
          if (enter) {
            e.preventDefault()
            const m = pdSprintNewModal()
            if (m && m.open) m.close()
            pdSprintOpenDoc(pdSprintEditId)
          }
        })
        // create / update-draft
        ctx.on('submit', async (e) => {
          const form = e.target.closest ? e.target.closest('#pd-sprintnew-form') : null
          if (!form) return
          e.preventDefault()
          const nameIn = document.getElementById('pd-sprintnew-name')
          const verIn = document.getElementById('pd-sprintnew-version')
          const descIn = document.getElementById('pd-sprintnew-desc')
          const err = document.getElementById('pd-sprintnew-error')
          const save = document.getElementById('pd-sprintnew-save')
          if (!nameIn || !verIn || !descIn) return
          const body = { description: descIn.value }
          const name = nameIn.value.trim()
          if (name) body.name = name
          const version = verIn.value.trim()
          if (version) body.version = version
          if (save) save.disabled = true
          const fail = () => { if (err) { err.hidden = false; err.textContent = _t('sparks.saveFailed', "Couldn't save") } }
          try {
            if (pdSprintNewMode === 'edit' && pdSprintEditId) {
              const res = await fetch('/api/sprints/' + pdSprintEditId, {
                method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body),
              })
              if (!res.ok) throw new Error('save failed')
              const row = pdSprintTruth.find((x) => x.id === pdSprintEditId)
              pdSprintTruthTrack({ ...body, id: pdSprintEditId, name: name || (row ? row.name : ''), version: version || (row ? row.version : '') })
              pdSprintDoneView(name || (row ? row.name : ''), version || (row ? row.version : ''))
            } else {
              let res = await fetch('/api/projects/' + id + '/sprints', {
                method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body),
              })
              if (res.status === 409) {
                // A draft already exists (truth was stale — another tab, or the page sat
                // open): flip into PATCH mode against the returned draft_id.
                const j = await res.json().catch(() => ({}))
                if (!j.draft_id) throw new Error('save failed')
                res = await fetch('/api/sprints/' + j.draft_id, {
                  method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body),
                })
                if (!res.ok) throw new Error('save failed')
                pdSprintNewMode = 'edit'
                pdSprintEditId = j.draft_id
                const row = pdSprintTruth.find((x) => x.id === j.draft_id)
                pdSprintTruthTrack({ ...body, id: j.draft_id, name: name || (row ? row.name : ''), version: version || (row ? row.version : '') })
                pdSprintDoneView(name || (row ? row.name : ''), version || (row ? row.version : ''))
              } else {
                if (!res.ok) throw new Error('save failed')
                const j = await res.json()
                pdSprintEditId = j.id
                pdSprintTruthTrack({ id: j.id, name: j.name, version: j.version ?? null, description: descIn.value, is_draft: 1 })
                pdSprintDoneView(j.name, j.version)
              }
            }
          } catch { fail() } finally { if (save) save.disabled = false }
        })

        // -- the full-screen editor -----------------------------------------------------
        // MARKDOWN → HTML for the live preview (a client twin of src/lib/markdown.ts's
        // renderMarkdown + the task-title .t-code treatment): escape FIRST, then
        // line-level blocks (fences → LTR .t-code islands with data-lang labels,
        // self-healing when unclosed; headings; grouped ul/ol/TASK lists; blockquote;
        // TABLES (S34); hr; paragraphs) and inline marks (S34 private comments
        // ==…== %%…%%, images, links http(s) only, bold, strike, italic, inline code).
        // S34: the task list's checkboxes carry data-sdl (the RAW line index) so the
        // preview click handler can toggle [ ]→[x] straight into the source.
        const pdSdInline = (t) => t
          // PRIVATE COMMENTS (user request 2026-09-13: "add comments to any part of text
          // i want which are only visible for myself — a reminder of rationale"):
          // ==anchor== %%note%% → an amber dashed-underline anchor with a hover/tap
          // popover. Runs FIRST so the anchor's + note's inner text still receives the
          // inline marks below. Only ever rendered in THIS author's preview.
          .replace(/==([^=\n]+)==\s*%%((?:[^%\n]|%(?!%))+)%%/g,
            '<span class="sd-note" tabindex="0">$1<span class="sd-note-pop" role="note"><svg class="icon sd-note-lock" viewBox="0 0 24 24" aria-hidden="true"><rect x="5" y="10.5" width="14" height="9.5" rx="2"/><path d="M8 10.5V7.5a4 4 0 0 1 8 0v3"/></svg><span class="sd-note-txt">$2</span></span></span>')
          // images before links — ![alt](url) would otherwise match the link pattern
          .replace(/!\[([^\]]*)\]\((https?:[^)\s]+)\)/g, '<img class="sd-img" src="$2" alt="$1" loading="lazy">')
          .replace(/\[([^\]]+)\]\((https?:[^)\s]+)\)/g, '<a href="$2" target="_blank" rel="noopener">$1</a>')
          .replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
          .replace(/~~([^~]+)~~/g, '<del>$1</del>')
          .replace(/(^|[^*])\*([^*\n]+)\*(?!\*)/g, '$1<em>$2</em>')
          .replace(/`([^`]+)`/g, '<code>$1</code>')
        // table rows: split on | (dropping the outer pipes), trim each cell
        const pdSdCells = (row) => {
          let t = row.trim()
          if (t.startsWith('|')) t = t.slice(1)
          if (t.endsWith('|')) t = t.slice(0, -1)
          return t.split('|').map((c) => c.trim())
        }
        // the | --- | --- | separator row (optional colons)
        const pdSdIsSep = (row) => {
          const cells = pdSdCells(row)
          return cells.length > 0 && cells.every((c) => /^:?-{3,}:?$/.test(c.replace(/\s/g, '')))
        }
        const pdSdTable = (rows) => {
          const grid = rows.map(pdSdCells)
          const hasSep = grid.length > 1 && pdSdIsSep(rows[1])
          const head = hasSep ? grid[0] : null
          const body = hasSep ? grid.slice(2) : grid
          let html = '<table>'
          if (head) html += '<thead><tr>' + head.map((c) => '<th>' + pdSdInline(c) + '</th>').join('') + '</tr></thead>'
          if (body.length) html += '<tbody>' + body.map((r) => '<tr>' + r.map((c) => '<td>' + pdSdInline(c) + '</td>').join('') + '</tr>').join('') + '</tbody>'
          return html + '</table>'
        }
        const pdSdRender = (raw) => {
          const lines = pdEsc(String(raw ?? '')).split('\n')
          const out = []
          let inCode = false
          let list = null // 'ul' | 'ol' | 'tasks'
          let quote = false
          let para = []
          const closeList = () => { if (list) { out.push(list === 'ol' ? '</ol>' : '</ul>'); list = null } }
          const closeQuote = () => { if (quote) { out.push('</blockquote>'); quote = false } }
          const flush = () => { closeList(); closeQuote(); if (para.length) { out.push('<p>' + para.join('<br>') + '</p>'); para = [] } }
          let i = 0
          while (i < lines.length) {
            const line = lines[i]
            if (!inCode && /^\s*```/.test(line)) {
              flush()
              inCode = true
              const codeLang = line.trim().slice(3).trim()
              out.push('<code class="t-code"' + (codeLang ? ' data-lang="' + pdEsc(codeLang) + '"' : '') + ' dir="ltr">')
              i++
              continue
            }
            if (inCode) {
              if (line.trim() === '```') { inCode = false; out.push('</code>') }
              else out.push(line) // verbatim (already escaped) — no inline transforms in code
              i++
              continue
            }
            const t = line.trim()
            if (t === '') { flush(); i++; continue }
            // S34 tables: a run of |-led lines renders as ONE table (header + separator
            // + body). Unclosed/separatorless runs degrade to all-body rows.
            if (/^\|/.test(t)) {
              flush()
              const tbl = []
              while (i < lines.length && lines[i].trim() !== '' && /^\|/.test(lines[i].trim())) { tbl.push(lines[i]); i++ }
              if (tbl.length) out.push(pdSdTable(tbl))
              continue
            }
            let m
            if ((m = t.match(/^(#{1,3})\s+(.*)$/))) { flush(); out.push('<h' + m[1].length + '>' + pdSdInline(m[2]) + '</h' + m[1].length + '>'); i++; continue }
            if (/^---+$/.test(t)) { flush(); out.push('<hr>'); i++; continue }
            if ((m = t.match(/^&gt;\s?(.*)$/))) {
              closeList()
              if (!quote) { out.push('<blockquote>'); quote = true }
              out.push('<p>' + pdSdInline(m[1]) + '</p>')
              i++
              continue
            }
            // S34 task items BEFORE the plain bullet match (- [ ] also starts with "- ").
            // data-sdl = the raw line index — the preview's checkbox toggle writes back.
            if ((m = t.match(/^[-*]\s+\[([ xX])\]\s*(.*)$/))) {
              closeQuote()
              if (list !== 'tasks') { closeList(); out.push('<ul class="sd-tasklist">'); list = 'tasks' }
              out.push('<li class="sd-task"><input type="checkbox" data-sdl="' + i + '"' + (m[1] === ' ' ? '' : ' checked') + ' aria-label="' + pdEsc(_t('sprint.toggleTask', 'Toggle task')) + '"><span class="sd-task-txt">' + pdSdInline(m[2]) + '</span></li>')
              i++
              continue
            }
            if ((m = t.match(/^[-*]\s+(.*)$/))) {
              closeQuote()
              if (list !== 'ul') { closeList(); out.push('<ul>'); list = 'ul' }
              out.push('<li>' + pdSdInline(m[1]) + '</li>')
              i++
              continue
            }
            if ((m = t.match(/^\d+\.\s+(.*)$/))) {
              closeQuote()
              if (list !== 'ol') { closeList(); out.push('<ol>'); list = 'ol' }
              out.push('<li>' + pdSdInline(m[1]) + '</li>')
              i++
              continue
            }
            closeList(); closeQuote()
            para.push(pdSdInline(line))
            i++
          }
          if (inCode) out.push('</code>') // self-healing: unclosed fence renders as code
          flush()
          return out.join('\n')
        }
        const pdSdPaintPreview = (v) => {
          const pv = document.getElementById('pd-sd-preview')
          if (!pv) return
          pv.innerHTML = v ? pdSdRender(v) : '<p class="muted">' + pdEsc(_t('sprint.emptyPreview', 'Nothing to preview yet.')) + '</p>'
          // S34: the foot's comments toggle carries the live count of ==…== %%…%% pairs
          const n = (String(v ?? '').match(/==[^=\n]+==\s*%%(?:[^%\n]|%(?!%))+%%/g) || []).length
          const lb = document.getElementById('pd-sd-notes-label')
          if (lb) {
            const base = _t('sprint.notesLabel', 'comments')
            lb.textContent = n > 0 ? base + ' (' + pdDig(String(n)) + ')' : base
          }
        }
        const pdSdPaintCount = () => {
          const ta = document.getElementById('pd-sd-text')
          const el = document.getElementById('pd-sd-count')
          if (ta && el) el.textContent = pdDig(String(ta.value.length)) + ' ' + _t('sprint.chars', 'chars')
        }
        const pdSdSetStatus = (kind) => {
          const st = document.getElementById('pd-sd-status')
          if (!st) return
          clearTimeout(sdStatusTimer)
          st.classList.remove('pd-sd-err')
          if (kind === 'saving') st.textContent = _t('sprint.saving', 'Saving…')
          else if (kind === 'saved') {
            st.textContent = '✓ ' + _t('sprint.saved', 'Saved')
            sdStatusTimer = setTimeout(() => { if (st) st.textContent = '' }, 2500)
          } else if (kind === 'error') {
            st.textContent = _t('sprint.saveFailed', "Couldn't save — will retry")
            st.classList.add('pd-sd-err')
          } else st.textContent = ''
        }
        const pdSdSave = async () => {
          if (!sdSprint || sdSaving) return
          const ta = document.getElementById('pd-sd-text')
          if (!ta) return
          sdSaving = true
          pdSdSetStatus('saving')
          try {
            const res = await fetch('/api/sprints/' + sdSprint.id, {
              method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ description: ta.value }),
            })
            if (!res.ok) throw new Error('save failed')
            sdDirty = false
            pdSdSetStatus('saved')
            const row = pdSprintTruth.find((x) => x && x.id === sdSprint.id)
            if (row) row.description = ta.value
          } catch {
            sdDirty = true
            pdSdSetStatus('error')
            sdTimer = setTimeout(pdSdSave, 6000) // retry — the doc must never silently lose edits
          } finally { sdSaving = false }
        }
        const pdSdSchedule = () => {
          sdDirty = true
          clearTimeout(sdTimer)
          sdTimer = setTimeout(pdSdSave, 1200)
        }
        const pdSdSetView = (v) => {
          const main = document.getElementById('pd-sd-main')
          if (main) main.dataset.view = v
          const w = document.getElementById('pd-sd-tab-write')
          const p = document.getElementById('pd-sd-tab-preview')
          if (w) w.setAttribute('aria-pressed', v === 'write' ? 'true' : 'false')
          if (p) p.setAttribute('aria-pressed', v === 'preview' ? 'true' : 'false')
        }
        const pdSprintOpenDoc = async (sid) => {
          const m = pdSdModal()
          if (!m || !sid) return
          let s = pdSprintTruth.find((x) => x && x.id === sid)
          if (!s) {
            // stale truth (created in another tab / old page state) — refresh once
            try {
              const res = await fetch('/api/projects/' + id)
              if (res.ok) {
                const data = await res.json()
                pdSprintTruth = (data.project ? data.project.sprints : data.sprints) || []
                pdSprintPaintCount()
                s = pdSprintTruth.find((x) => x && x.id === sid)
              }
            } catch { /* offline — fall through to the not-found toast */ }
          }
          if (!s) { window.hibana?.toast(_t('sprint.gone', "Couldn't open this sprint"), 'err'); return }
          sdSprint = { id: s.id, name: s.name, version: s.version || '' }
          const title = document.getElementById('pd-sd-title')
          if (title) title.textContent = s.name || ''
          const ver = document.getElementById('pd-sd-ver')
          if (ver) {
            if (s.version) { ver.hidden = false; ver.textContent = s.version }
            else { ver.hidden = true; ver.textContent = '' }
          }
          const proj = document.getElementById('pd-sd-project')
          if (proj) proj.textContent = (document.getElementById('pd-title')?.textContent || '').trim()
          const ta = document.getElementById('pd-sd-text')
          if (ta) { ta.value = s.description || ''; ta.dir = pdLang() === 'fa' ? 'rtl' : 'auto' }
          clearTimeout(sdTimer); clearTimeout(sdPreviewTimer)
          sdDirty = false
          pdSdSetView('write')
          pdSdPaintPreview(ta ? ta.value : '')
          pdSdPaintCount()
          pdSdSetStatus('')
          m.showModal()
          setTimeout(() => { const t = document.getElementById('pd-sd-text'); if (t) t.focus() }, 30)
        }
        const pdSdClose = async () => {
          const m = pdSdModal()
          if (!m || !m.open) return
          if (sdDirty) {
            await pdSdSave()
            if (sdDirty) { // the save failed — refuse to close, the edits still live here
              window.hibana?.toast(_t('sprint.saveFailed', "Couldn't save — check your connection"), 'err')
              return
            }
          }
          m.close()
        }
        ctx.on('click', (e) => {
          if (e.target.closest('#pd-sd-close') || e.target.closest('#pd-sd-done')) { e.preventDefault(); pdSdClose(); return }
          const w = e.target.closest('#pd-sd-tab-write')
          if (w) { e.preventDefault(); pdSdSetView('write'); const t = document.getElementById('pd-sd-text'); if (t) t.focus(); return }
          const p = e.target.closest('#pd-sd-tab-preview')
          if (p) {
            e.preventDefault()
            const t = document.getElementById('pd-sd-text')
            pdSdPaintPreview(t ? t.value : '')
            pdSdSetView('preview')
            return
          }
          // S34: the foot's comments show/hide — off = the clean read (anchors render
          // as plain text, popovers vanish); the state rides the #pd-sd.nonotes class.
          const nb = e.target.closest('#pd-sd-notes')
          if (nb) {
            e.preventDefault()
            const wrap = document.getElementById('pd-sd')
            if (!wrap) return
            const hidden = wrap.classList.toggle('nonotes')
            nb.setAttribute('aria-pressed', hidden ? 'false' : 'true')
            return
          }
          // S34: task checkboxes TOGGLE straight from the preview — data-sdl is the RAW
          // line index, so the click writes [x]/[ ] back into the source + autosaves.
          // (The browser toggles input.checked BEFORE dispatching this click.)
          const cb = e.target.closest ? e.target.closest('.sd-task input[type="checkbox"]') : null
          if (cb && pdSdModal()?.open) {
            const ta = document.getElementById('pd-sd-text')
            if (ta) {
              const li = Number(cb.dataset.sdl)
              const ls = ta.value.split('\n')
              if (ls[li] && /^(\s*[-*]\s+)\[[ xX]\]/.test(ls[li])) {
                ls[li] = ls[li].replace(/^(\s*[-*]\s+)\[[ xX]\]/, (m0, p1) => p1 + (cb.checked ? '[x]' : '[ ]'))
                ta.value = ls.join('\n')
                pdSdSchedule()
                pdSdPaintCount()
                pdSdPaintPreview(ta.value)
              }
            }
            return
          }
          // S34: tap/click on a comment anchor PINS its popover (touch has no hover);
          // a click anywhere else in the preview clears the pin.
          const note = e.target.closest ? e.target.closest('.sd-note') : null
          if (note) {
            const was = note.classList.contains('sd-note-open')
            const pv = document.getElementById('pd-sd-preview')
            if (pv) pv.querySelectorAll('.sd-note-open').forEach((n) => n.classList.remove('sd-note-open'))
            if (!was) note.classList.add('sd-note-open')
            return
          }
          if (e.target.closest && e.target.closest('#pd-sd-preview')) {
            const pv = document.getElementById('pd-sd-preview')
            if (pv) pv.querySelectorAll('.sd-note-open').forEach((n) => n.classList.remove('sd-note-open'))
          }
        })
        // Esc on the editor dialog: flush the pending autosave BEFORE closing (the
        // 'cancel' event bubbles — catch it at the document, target = the dialog).
        ctx.on('cancel', (e) => {
          const m = pdSdModal()
          if (e.target !== m || !m || !m.open) return
          e.preventDefault()
          pdSdClose()
        })
        // typing → autosave + live preview + count
        ctx.on('input', (e) => {
          if (e.target?.id !== 'pd-sd-text') return
          // CODE PROTECTION: hib-init's Session-19 converter (typed Latin digits →
          // Persian when the preceding char is Farsi/space/nothing) would corrupt CODE —
          // inside a ``` fence, "= 12" is a space before the digit → "۱۲". This listener
          // registers BEFORE hib-init's DOMContentLoaded one (defer order), so stopping
          // propagation here keeps fence digits Latin. Prose OUTSIDE fences keeps the
          // conversion — the app's FA-numeral policy applies to the plan's prose, not its code.
          if (pdSdInFence(e.target)) e.stopImmediatePropagation()
          pdSdSchedule()
          pdSdPaintCount()
          clearTimeout(sdPreviewTimer)
          sdPreviewTimer = setTimeout(() => pdSdPaintPreview(e.target.value), 250)
        })
        // -- the rich-text toolbar ------------------------------------------------------
        // Markdown-in-textarea (same philosophy as the task composer's [data-tb]): every
        // button edits the RAW text around the selection so the value round-trips
        // verbatim. Line-prefix kinds (h2/h3/list/num/quote) operate per line and
        // TOGGLE; wrap kinds (bold/italic/inline/code/link) wrap the selection; hr
        // drops a rule on its own line. Fences always land on their OWN lines (the
        // renderer + the API's round-trip contract).
        const pdSdApply = (ta, kind) => {
          if (!ta) return
          const s = ta.selectionStart == null ? ta.value.length : ta.selectionStart
          const e = ta.selectionEnd == null ? s : ta.selectionEnd
          const v = ta.value
          const sel = v.slice(s, e)
          const after = () => { ta.focus(); pdSdSchedule(); pdSdPaintCount() }
          if (kind === 'bold' || kind === 'italic' || kind === 'strike' || kind === 'inline') {
            const w = kind === 'bold' ? '**' : kind === 'italic' ? '*' : kind === 'strike' ? '~~' : '`'
            ta.setRangeText(w + sel + w, s, e, 'end')
            if (sel) ta.setSelectionRange(s + w.length, s + w.length + sel.length)
            else ta.setSelectionRange(s + w.length, s + w.length) // caret inside the pair
            after()
            return
          }
          // S34: PRIVATE COMMENT — ==selection== %%note%%; the note placeholder lands
          // SELECTED so the very next keystroke types the rationale over it.
          if (kind === 'note') {
            const anchor = sel || _t('sprint.noteText', 'text')
            const ph = _t('sprint.notePh', 'comment…')
            ta.setRangeText('==' + anchor + '== %%' + ph + '%%', s, e, 'end')
            const ns = s + anchor.length + 2 + 3 // first char of the note placeholder
            ta.setSelectionRange(ns, ns + ph.length)
            after()
            return
          }
          // S34: image — selection becomes the alt text, the URL placeholder selected
          if (kind === 'img') {
            const alt = sel || _t('sprint.imgAlt', 'image')
            ta.setRangeText('![' + alt + '](https://)', s, e, 'end')
            const us = s + 2 + alt.length + 3 // 'h' of the https:// placeholder
            ta.setSelectionRange(us, us + 8) // type to replace
            after()
            return
          }
          // S34: table skeleton — header + separator + one body row, first cell selected
          if (kind === 'table') {
            const pre = s === 0 || v[s - 1] === '\n' ? '' : '\n'
            const post = e === v.length || v[e] === '\n' ? '' : '\n'
            const cA = _t('sprint.tColA', 'Column A')
            const cB = _t('sprint.tColB', 'Column B')
            const row = _t('sprint.tRow', 'Row 1')
            ta.setRangeText(pre + '| ' + cA + ' | ' + cB + ' |\n| --- | --- |\n| ' + row + ' |  |' + post, s, e, 'end')
            const cs = s + pre.length + 2 // first header cell's text
            ta.setSelectionRange(cs, cs + cA.length)
            after()
            return
          }
          if (kind === 'code') {
            const pre = s === 0 || v[s - 1] === '\n' ? '' : '\n'
            const post = e === v.length || v[e] === '\n' ? '' : '\n'
            ta.setRangeText(pre + '```\n' + sel + '\n```' + post, s, e, 'end')
            const caret = s + pre.length + 4 // first code line — start typing code right away
            ta.setSelectionRange(caret, caret)
            after()
            return
          }
          if (kind === 'link') {
            const text = sel || _t('sprint.linkText', 'link')
            ta.setRangeText('[' + text + '](https://)', s, e, 'end')
            const us = s + 1 + text.length + 3 // 'h' of https://
            ta.setSelectionRange(us, us + 8) // the placeholder URL selected — type to replace
            after()
            return
          }
          if (kind === 'hr') {
            const pre = s === 0 || v[s - 1] === '\n' ? '' : '\n'
            const post = e === v.length || v[e] === '\n' ? '' : '\n'
            ta.setRangeText(pre + '---\n' + post, s, e, 'end')
            after()
            return
          }
          // line-prefix kinds: h2 / h3 / list / num / task / quote — operate on the whole
          // selected line block; toggling strips the same prefix, and list/num/task
          // conversions replace whichever block prefix was there.
          const ls = v.lastIndexOf('\n', s - 1) + 1
          let le = v.indexOf('\n', Math.max(e, s))
          if (le === -1) le = v.length
          const block = v.slice(ls, le)
          const lines = block.split('\n')
          // the task marker strips FIRST (a "- [ ] x" line would otherwise re-stack)
          const stripAny = (l) => l.replace(/^\s*(?:#{1,3}\s+|[-*]\s+\[[ xX]\]\s*|[-*]\s+|\d+\.\s+|>\s+)/, '')
          // A bare click on an EMPTY field must INSERT the prefix (the vacuous toggle
          // check would read "already prefixed" and do nothing); blank SEPARATOR lines
          // inside a multi-line block stay blank (only the line the caret is on — or
          // was last on — receives the prefix when the block is otherwise empty).
          const loneEmpty = lines.length === 1 && lines[0].trim() === ''
          let out
          if (kind === 'list' || kind === 'num' || kind === 'task') {
            out = lines.map((l, i) => {
              if (loneEmpty) return kind === 'list' ? '- ' : kind === 'task' ? '- [ ] ' : '1. '
              const bare = stripAny(l)
              if (bare.trim() === '') return l
              if (kind === 'list') return '- ' + bare
              if (kind === 'task') return '- [ ] ' + bare
              return (i + 1) + '. ' + bare
            }).join('\n')
          } else {
            const p = kind === 'h2' ? '## ' : kind === 'h3' ? '### ' : '> '
            const re = new RegExp('^(\\s*)' + p.replace(/[.*+?^${}()|[\]\\>]/g, '\\$&'))
            const nonEmpty = lines.filter((l) => l.trim() !== '')
            const has = nonEmpty.length > 0 && nonEmpty.every((l) => re.test(l))
            out = lines.map((l) => {
              if (loneEmpty) return p
              if (l.trim() === '') return l
              return has ? l.replace(re, '$1') : p + l
            }).join('\n')
          }
          ta.setRangeText(out, ls, le, 'end')
          after()
        }
        ctx.on('click', (e) => {
          const btn = e.target.closest('[data-sb]')
          if (!btn || !pdSdModal()?.open) return
          e.preventDefault()
          pdSdApply(document.getElementById('pd-sd-text'), btn.dataset.sb)
        })
        // keyboard: Ctrl/Cmd+B / Ctrl/Cmd+I shortcuts; Ctrl/Cmd+M drops a PRIVATE
        // COMMENT (the S34 ask); Tab indents (2 spaces) when the caret sits inside a
        // ``` fence — the code-block writing experience.
        const pdSdInFence = (ta) => {
          const upto = ta.value.slice(0, ta.selectionStart)
          const fences = upto.split('\n').filter((l) => /^\s*```/.test(l)).length
          return fences % 2 === 1
        }
        ctx.on('keydown', (e) => {
          const ta = e.target
          if (ta?.id !== 'pd-sd-text') return
          const mod = e.ctrlKey || e.metaKey
          if (mod && (e.key === 'b' || e.key === 'B')) { e.preventDefault(); pdSdApply(ta, 'bold'); return }
          if (mod && (e.key === 'i' || e.key === 'I')) { e.preventDefault(); pdSdApply(ta, 'italic'); return }
          if (mod && (e.key === 'm' || e.key === 'M')) { e.preventDefault(); pdSdApply(ta, 'note'); return }
          if (e.key === 'Tab' && !e.shiftKey && pdSdInFence(ta)) {
            e.preventDefault()
            ta.setRangeText('  ', ta.selectionStart, ta.selectionEnd, 'end')
            pdSdSchedule()
            pdSdPaintCount()
          }
        })

        // AUTO-SORT placement (user request): a wrap sits BEFORE the first card whose
        // priority ranks below it (equal ranks keep arrival/drag order).
        const pdSortWrap = (colTasks, wrap) => {
          const prio = wrap.dataset.pdPriority || 'medium'
          for (const w of colTasks.querySelectorAll('.pd-task-wrap')) {
            if (w === wrap) continue
            if (pdPrioRank(w.dataset.pdPriority || 'medium') > pdPrioRank(prio)) {
              colTasks.insertBefore(wrap, w)
              return
            }
          }
          colTasks.insertBefore(wrap, colTasks.querySelector('[data-pd-more]') || null)
        }

        // --- Session 22 (user request): unlimited task titles, clamped at 150 CHARS in
        // the progress boxes. The rest of the title lives in a hidden .pd-title-rest
        // span INSIDE the title element — textContent still reads the FULL title (the
        // magic wand, inline editors, copy/export, undo all consume textContent).
        // [data-task-read-more] toggles it; the delegated handler lives below.
        //
        // Session 23 (user request): titles may carry fenced ``` CODE blocks, **bold**
        // and manual line breaks — SAME renderer as the server (routes/projects.ts
        // renderTitle): fence lines open/close a <code class="t-code" dir="ltr"> mono
        // container with the fence LINES kept in <span hidden class="t-fence"> markers
        // INSIDE it, so textContent round-trips the RAW title exactly. Prose lines get
        // **pair** → <strong>. Unclosed fences render as code till end (self-healing).
        // S30 batch 5 (the W3 first slice): the title-clamp renderer is the SHARED
        // HibanaChips module (chip-render.js) — byte-identical twins of this code
        // lived in board-page.js too. Local names stay so the render call-sites are
        // untouched; the wand listener below uses HibanaChips.applyTitle.
        const PD_TITLE_CLAMP = window.HibanaChips.TITLE_CLAMP
        const pdRenderTitle = (raw) => window.HibanaChips.renderTitle(raw)
        const pdTitleHtml = (title) => window.HibanaChips.titleHtml(title)
        const pdEscTitleAttrs = (title) => window.HibanaChips.titleAttrs(title)
        const pdReadMoreBtnHtml = (title) => window.HibanaChips.readMoreBtn(title)
        const pdPreviewHtml = (title) => window.HibanaChips.previewHtml ? window.HibanaChips.previewHtml(title) : ''
        // Re-clamp an existing title element in place (after edits / wand writes) and
        // keep its read-more button in sync — the shared HibanaChips.applyTitle.
        const pdApplyTitle = (el, text) => window.HibanaChips.applyTitle(el, text)
        // read-more / read-less toggle (delegated — cards re-render on every swap).
        // NOTE: ctx.on handlers are separate document-level listeners, so
        // stopPropagation can't stop the card-click editor handler — the card-click
        // handler below also guards on [data-task-read-more] (belt + suspenders).
        ctx.on('click', (e) => {
          const btn = e.target.closest('[data-task-read-more]')
          if (!btn) return
          e.preventDefault()
          e.stopPropagation()
          const holder = btn.closest('.pd-task-body')
          const title = holder ? holder.querySelector('.pd-task-title') : null
          const rest = title ? title.querySelector('.pd-title-rest') : null
          if (!title || !rest) return
          if (rest.hidden) {
            rest.hidden = false
            title.removeAttribute('data-clamped')
            btn.textContent = _t('pd.readLess', 'read less')
            btn.setAttribute('aria-expanded', 'true')
          } else {
            rest.hidden = true
            title.setAttribute('data-clamped', '')
            btn.textContent = _t('pd.readMore', 'read more')
            btn.setAttribute('aria-expanded', 'false')
          }
        })
        // The magic wand writes plain textContent into titles (magic-wand.js) — that
        // wipes the hidden-rest structure. Re-clamp whenever it writes one.
        document.addEventListener('hibana:title-written', (e) => {
          const el = e.target
          if (el && (el.classList.contains('pd-task-title') || el.classList.contains('db-card-title'))) {
            pdApplyTitle(el, el.textContent || '')
          }
        })

        const insertTaskChip = (status, task) => {
          const colTasks = document.querySelector(`[data-pd-tasks="${status}"]`)
          const countEl = document.querySelector(`[data-pd-count="${status}"]`)
          if (!colTasks || !countEl) return
          const n = Number(countEl.dataset.n || '0') + 1
          countEl.dataset.n = String(n)
          countEl.textContent = pdDig(n)

          const wrap = document.createElement('div')
          wrap.className = 'pd-task-wrap'
          wrap.dataset.pdTask = String(task.id)
          wrap.dataset.pdStatus = status
          wrap.dataset.pdCreated = task.created_at || new Date().toISOString()
          // S29 follow-up: the card CARRIES its priority + labels (data-pd-tags) — the
          // inline editor pre-fills from these (the old editor always defaulted to
          // medium and silently reset an urgent task's priority on save).
          const prio = task.priority || 'medium'
          const tags = Array.isArray(task.tags) ? task.tags : []
          wrap.dataset.pdPriority = prio
          pdTierTrack(String(task.id), prio)
          wrap.dataset.pdTags = JSON.stringify(tags)
          wrap.dataset.pdCat = task.category_id || ''
          // Session 22: div + role=button (matches the server-rendered cards) — click
          // opens the inline editor everywhere; the old <a href="/board.html"> made
          // freshly-added tasks navigate instead. Title clamped at 150 chars with the
          // hidden rest + read-more button.
          wrap.innerHTML = pdBannerHtml(prio) + `<div class="pd-task st-${status}" draggable="true" role="button" tabindex="0" aria-label="${pdEsc(task.title)}"><span class="pd-task-body">${pdCatChipHtml(task.category_id)}<span class="pd-task-title-row" dir="auto"><span class="pd-task-title"${pdEscTitleAttrs(task.title)}>${pdTitleHtml(task.title)}</span></span>${pdPreviewHtml(task.title)}${pdReadMoreBtnHtml(task.title)}${pdTagChipsHtml(tags)}<span class="pd-task-meta">${pdMetaDateHtml(wrap.dataset.pdCreated, false)}</span></span></div>`

          // AUTO-SORT (user request 2026-09-12): the card lands BEFORE the first card
          // whose priority ranks below it — urgent tasks jump to the top of their box.
          // A full column only shows the newcomer when it OUTRANKS the last visible
          // card (exactly what a reload renders); otherwise it grows the more-count.
          const wraps = [...colTasks.querySelectorAll('.pd-task-wrap')]
          const shown = wraps.length
          const MAX_VISIBLE = 5 // Session 19 (user request): was 3
          if (shown < MAX_VISIBLE) {
            pdSortWrap(colTasks, wrap)
          } else {
            const last = wraps[wraps.length - 1]
            if (last && pdPrioRank(prio) < pdPrioRank(last.dataset.pdPriority || 'medium')) {
              pdSortWrap(colTasks, wrap)
              last.remove() // displaced below the visible five
            }
          }
          // The +N more link always reflects n − visible (stays correct through
          // displacements — the old text was only patched on the plain-append path).
          const visibleNow = colTasks.querySelectorAll('.pd-task-wrap').length
          const hidden = n - visibleNow
          if (hidden > 0) {
            const moreEl = colTasks.querySelector('[data-pd-more]')
            if (moreEl) {
              moreEl.textContent = '+' + pdDig(hidden) + ' ' + _t('pd.more', 'more')
            } else {
              const el = document.createElement('button')
              el.type = 'button'
              el.className = 'pd-more-link'
              el.dataset.pdMore = status
              el.textContent = '+' + pdDig(hidden) + ' ' + _t('pd.more', 'more')
              colTasks.appendChild(el)
            }
          }

          // S30 batch 2: an active filter applies to the newcomer too (a hidden card
          // beats a filter-breaking one).
          pdFilterApply()

          // Header meta + progress bar (data hooks come from detailHtml).
          const board = document.getElementById('pd-board')
          if (board) {
            board.dataset.total = String(Number(board.dataset.total || '0') + 1)
            if (status === 'done') board.dataset.done = String(Number(board.dataset.done || '0') + 1)
            const total = Number(board.dataset.total)
            const done = Number(board.dataset.done || '0')
            const pct = total ? Math.round((done / total) * 100) : 0
            const line = document.querySelector('[data-pd-tasks-line]')
            if (line) { line.hidden = false; line.textContent = ' · ' + pdTasksLine(done, total) }
            // S29: the task math drives the AUTO display only — in Manual mode the
            // progress_percent override stays (0002's contract), via the shared painter.
            window.__pdPaintAutoProgress?.(pct)
          }
          const empty = document.querySelector('[data-pd-empty]')
          if (empty) empty.remove()
          // S46 (user request 2026-09-14): inject the ⋯ menu + [data-magic] attrs
          // into the freshly-added card NOW. Before this, a newly-added task showed
          // NO ⋯ menu and NO magic-wand until a page refresh — injectPdTaskMenus was
          // only wired to htmx swap/load events, and insertTaskChip builds the DOM
          // directly (no swap fires). Idempotent: the :not([data-menu-ok]) guard in
          // injectPdTaskMenus means only the new card (which lacks data-menu-ok) is
          // touched; already-injected cards are skipped.
          injectPdTaskMenus()
        }

        // --- Dev-task composer modal (user request 2026-09-15): the «افزودن» button in
        // each progress box used to reveal a one-line inline input — a long sentence
        // only showed a few words while typing. It now opens the #pd-taskadd-modal
        // dialog (server-rendered with #project-body): a wide multi-row textarea with
        // the whole sentence visible. Session 22 (user request): the title is now
        // UNLIMITED — the old "۰ / ۳۰۰" char counter is gone (the 300 cap was lifted
        // end-to-end; the server keeps only a 100k sanity guard). Enter adds (the title
        // is single-line — Shift+Enter newlines are collapsed to spaces on submit), Esc
        // / Cancel / ✕ close. Same POST + insertTaskChip path as the old composer, so
        // chip/count/progress still update in place. All delegated through ctx with
        // click-time lookups — the dialog markup re-renders on every htmx swap of
        // #project-body, so nothing can be cached at mount time.
        const taskAddEl = () => document.getElementById('pd-taskadd-modal')
        let taskAddStatus = null
        // S46.3: staged screenshots — uploaded immediately on pick (POST, no task_id),
        // rendered as inline thumbnails in #pd-taskadd-shots-grid. Pinned to the new
        // task on submit (PATCH taskId); deleted on cancel/close (cleanup). Each entry:
        // { id, fileName, caption }.
        let stagedShots = []
        const renderTaskAddShots = () => {
          const grid = document.getElementById('pd-taskadd-shots-grid')
          const cnt = document.getElementById('pd-taskadd-shots-count')
          if (cnt) cnt.textContent = stagedShots.length ? _t('project.shotsAttached', '{n} attached').replace('{n}', String(stagedShots.length)) : ''
          if (!grid) return
          if (!stagedShots.length) { grid.innerHTML = ''; return }
          // S256 (FE-13): the third esc copy retires — the gated pdEsc delegate above
          // (byte-equal output; chip-render.js owns it on the real page).
          const esc = (s) => (window.HibanaChips ? window.HibanaChips.esc(s) : window.HibanaBoard.esc(s))
          // S46.6: IMG onerror retries up to 4× (KV read-after-write propagation delay)
          const retryAttr = ' onerror="(function(i){var n=+(i.dataset.r||0)+1;if(n<4){i.dataset.r=n;var s=i.src;i.onerror=null;setTimeout(function(){i.src=s},800*n)}})(this)"'
          grid.innerHTML = stagedShots.map((s) => {
            const isVideo = String(s.mime || '').startsWith('video/')
            return '<figure class="shot-card pd-staged-shot' + (isVideo ? ' is-video' : !isImageMime(s.mime) ? ' is-file' : '') + '" data-staged="' + esc(s.id) + '">' +
              (isImageMime(s.mime)
                ? '<button type="button" class="shot-img-btn" data-staged-zoom="' + esc(s.id) + '"><img src="/api/media/screenshots/' + esc(s.id) + '/file" alt="" loading="lazy"' + retryAttr + '></button>'
                : isVideo
                  ? '<video class="shot-video" src="/api/media/screenshots/' + esc(s.id) + '/file" controls preload="metadata" playsinline tabindex="0" aria-label="' + esc(_t('project.videoTileAria', 'Recording — press Enter to view full screen')) + '"></video>'
                  : pdFileTileHtml(s)) +
              '<figcaption class="shot-body">' +
                (s.caption ? '<p class="shot-note muted small" dir="auto">' + esc(s.caption) + '</p>' : '') +
                '<div class="row spread shot-actions">' +
                  '<button type="button" class="ghost small" data-staged-note="' + esc(s.id) + '" title="' + (s.caption ? _t('notes.editNote', 'Edit note') : _t('notes.addNote', 'Add note')) + '">' + (s.caption ? _t('notes.editNote', 'Edit note') : _t('notes.addNote', 'Add note')) + '</button>' +
                  '<button type="button" class="ghost small danger" data-staged-del="' + esc(s.id) + '" title="' + _t('common.delete', 'Delete') + '" aria-label="' + _t('common.delete', 'Delete') + '">✕</button>' +
                '</div>' +
              '</figcaption>' +
            '</figure>'
          }).join('')
        }
        const cleanupStagedShots = async () => {
          // S46.3: on cancel/close, delete every staged (unattached) screenshot so they
          // don't orphan in the project's gallery. Best-effort — silent on per-shot failure.
          for (const s of [...stagedShots]) {
            try { await fetch('/api/screenshots/' + s.id, { method: 'DELETE' }) } catch { /* leave it — gallery can clean later */ }
          }
          stagedShots = []
          renderTaskAddShots()
        }
        ctx.on('click', (e) => {
          const btn = e.target.closest('[data-pd-add]')
          if (!btn) return
          e.preventDefault()
          const m = taskAddEl()
          const ta = document.getElementById('pd-taskadd-textarea')
          if (!m || !ta) return
          taskAddStatus = btn.dataset.pdAdd || null
          ta.innerHTML = ''
          pdResetToolbarCode() // S176: the format toolbar starts clean every open
          const taskTitleInput = document.getElementById('pd-taskadd-title-input')
          if (taskTitleInput) taskTitleInput.value = ''
          stagedShots = []
          renderTaskAddShots()
          // S29 follow-up: reset the priority dropdown (+ its preview chip) and the
          // labels input — every open starts clean at Medium.
          const prioSel = document.getElementById('pd-taskadd-priority')
          if (prioSel) { prioSel.value = 'medium'; pdSyncPrioChip('pd-taskadd-prio-chip', 'medium') }
          const tagsIn = document.getElementById('pd-taskadd-tags')
          if (tagsIn) tagsIn.value = ''
          // S152/S172: reset the category picker + refresh the library (the picker
          // list + the card chips read from it). The block-7 setup prompt is retired —
          // zero-enabled projects simply open the composer clean.
          const composerPicker = pdEnsureComposerPicker()
          if (composerPicker) composerPicker.paint(null)
          pdEnsureCats()
          // S46.3: the Status dropdown defaults to the clicked column (taskAddStatus) +
          // the "Lands in" chip mirrors it. The user can change the dropdown to land the
          // task in a different column than the one whose + they clicked.
          const statusSel = document.getElementById('pd-taskadd-status')
          if (statusSel && taskAddStatus) statusSel.value = taskAddStatus
          const err = document.getElementById('pd-taskadd-error')
          if (err) { err.hidden = true; err.textContent = '' }
          const chip = document.getElementById('pd-taskadd-col-chip')
          if (chip) {
            const label = document.querySelector(`.pd-col[data-status="${taskAddStatus}"] .pd-col-title`)
            chip.textContent = label ? label.textContent.trim() : (taskAddStatus || '')
          }
          m.showModal()
          setTimeout(() => ta.focus(), 10)
        })
        // S46.3: the Status dropdown updates the "Lands in" chip live (so the user sees
        // which column the task will land in before they save).
        ctx.on('change', (e) => {
          if (e.target?.id !== 'pd-taskadd-status') return
          const chip = document.getElementById('pd-taskadd-col-chip')
          if (!chip) return
          const label = document.querySelector(`.pd-col[data-status="${e.target.value}"] .pd-col-title`)
          chip.textContent = label ? label.textContent.trim() : (e.target.value || '')
        })
        // ✕ / لغو — Esc is native dialog cancel, no handler needed
        ctx.on('click', async (e) => {
          if (e.target.closest('#pd-taskadd-close') || e.target.closest('#pd-taskadd-cancel')) {
            const m = taskAddEl()
            if (m && m.open) {
              // S46.3: cleanup any staged (unattached) screenshots so they don't orphan
              await cleanupStagedShots()
              m.close()
            }
          }
        })
        // S46.3: Esc (native dialog cancel) ALSO needs cleanup — listen for the 'close'
        // event so both the ✕/لغو click + the Esc key clean up staged shots.
        document.addEventListener('close', (e) => {
          const d = e.target
          if (!(d instanceof Element) || d.id !== 'pd-taskadd-modal') return
          if (stagedShots.length) cleanupStagedShots()
        })
        // S29 follow-up: the priority selects' live color chips (add composer + inline
        // editor) — delegated because both dialogs re-render with every htmx swap.
        ctx.on('change', (e) => {
          if (e.target?.id === 'pd-taskadd-priority') pdSyncPrioChip('pd-taskadd-prio-chip', e.target.value)
        })
        // S149 (owner): clicking a task card opens the DETAIL SLIDE-OVER — a panel
        // slides in from the inline end (right on LTR, LEFT on RTL) showing the FULL
        // title + full content, read-only (the owner: "I want a sliding sidebar to
        // appear from right on LTR, and LEFT on RTL, showing the title (full) and
        // content in full of that item"). The EDITOR is no longer the card-click
        // destination — the owner moved it behind the ⋯ menu: "the editing menu
        // (current only view that shows full content) will only be available by
        // clicking on '...' and selecting 'edit'". Skips if the click was on the ⋯
        // menu, the read-more toggle, the priority banner, the label chips, or the
        // pinned-shots button (that last guard is a free latent-defect fix — a pin
        // click used to open the editor ALONGSIDE the shots dialog, both listeners
        // ran).
        // S151: set by the touch-drag release — the synthetic click that follows an
        // active drag must not ALSO open the detail slide-over.
        let pdSuppressClickUntil = 0
        // S245 (spec pack Phase 6 — §13 + Screens J2/J3): the deadline row's Extend
        // affordance on the embedded board — the shared stack's ROUTER owns the
        // scope decision (personal → J2; sprint-sourced → J3's CHOICE modal —
        // never a silent sprint change). The task row comes from pdTaskTruth
        // (the fetched truth carrying due_at + the effective triple), and the
        // shared dialogs ride the sprints pool + the accurate fold rows, with
        // the IN-PLACE bodyRefresh as onDone (the archive-done contract).
        ctx.on('click', (e) => {
          const extBtn = e.target.closest('[data-db-extend]')
          if (!extBtn) return
          e.preventDefault(); e.stopPropagation()
          if (!window.HibanaBoard || !window.HibanaBoard.openTaskDeadlineExtend) return
          const task = pdTaskTruth.find((t) => t.id === extBtn.getAttribute('data-db-extend'))
          if (!task) return
          window.HibanaBoard.openTaskDeadlineExtend(task, { sprints: pdSprintTruth, taskRows: pdOvRows(), projectId: id, onDone: bodyRefresh })
        })
        ctx.on('click', (e) => {
          const task = e.target.closest('.pd-task[role="button"]')
          if (!task) return
          if (Date.now() < pdSuppressClickUntil) return
          // Don't hijack clicks on the ⋯ menu or its popover
          if (e.target.closest('.spark-menu, .spark-menu-pop, [data-menu-open]')) return
          // Don't hijack the read-more button (it expands the clamped title)
          if (e.target.closest('[data-task-read-more]')) return
          // The prio banner (cycle priority) + label chips (filter) are their own
          // actions — never open the detail panel from them.
          if (e.target.closest('[data-pd-cycle-prio], .pd-tag')) return
          // The pinned-shots button opens its own dialog (S46) — not the panel.
          if (e.target.closest('[data-pd-shots]')) return
          // S245: the deadline row's Extend affordance routes its own flow above.
          if (e.target.closest('[data-db-extend]')) return
          const wrap = task.closest('.pd-task-wrap')
          if (!wrap) return
          const tid = wrap.dataset.pdTask
          if (!tid) return
          e.preventDefault()
          openPdTaskDetail(wrap)
        })
        // S149: keyboard parity with board.html's cards (S136 recipe — Enter/Space
        // activate the role="button" card) — they open the same detail slide-over.
        ctx.on('keydown', (e) => {
          if (e.key !== 'Enter' && e.key !== ' ') return
          if (!(e.target instanceof Element) || !e.target.classList.contains('pd-task')) return
          const wrap = e.target.closest('.pd-task-wrap')
          if (!wrap || !wrap.dataset.pdTask) return
          e.preventDefault()
          openPdTaskDetail(wrap)
        })
        // --- S152: the GLOBAL category system (client side) -------------------------
        // One infra for the chips (every wrap builder), the composer/editor picker
        // (autocomplete + inline quick-add over the 16 curated swatches), the
        // zero-enabled setup prompt (block 7) and the per-project toggle dialog.
        let pdCats = [] // the payload rows: {id, name, color_fill, color_text, enabled}
        let pdCatsLoaded = false
        function pdCatRow(id) { return pdCats.find((x) => x.id === id) || null }
        function pdCatChipHtml(catId) {
          const cRow = catId ? pdCatRow(catId) : null
          if (!cRow) return ''
          return '<span class="cat-chip" style="background:' + pdEsc(cRow.color_fill) + ';color:' + pdEsc(cRow.color_text) + '" dir="auto">' + pdEsc(cRow.name) + '</span>'
        }
        const pdNormCat = (s) => (s || '').trim().toLowerCase()
        // The 16 curated pairs read from the CSS custom properties — the tokens' only
        // other home is src/lib/categories.ts (a unit test pins the two lists).
        function pdSwatches() {
          const cs = getComputedStyle(document.documentElement)
          const out = []
          for (let i = 1; i <= 16; i++) {
            const fill = cs.getPropertyValue('--cat-sw-' + i + '-fill').trim()
            const ink = cs.getPropertyValue('--cat-sw-' + i + '-ink').trim()
            if (fill && ink) out.push({ fill, ink })
          }
          return out
        }
        async function pdEnsureCats(force) {
          if (pdCatsLoaded && !force) return pdCats
          try {
            const res = await fetch('/api/projects/' + id + '/categories')
            if (res.ok) {
              const j = await res.json()
              pdCats = (j.categories || []).map((cRow) => ({ ...cRow, enabled: cRow.enabled ? 1 : 0 }))
              pdCatsLoaded = true
            }
          } catch { /* offline — the picker renders with whatever it has */ }
          return pdCats
        }
        // The swatch row — the 16 tiles, values from the tokens (block 5: a curated
        // set, never a free-form picker). S174: the buttons now wear the
        // .pd-cat-swatch-tile class too — the picker's grid used to render them
        // classless (no circle styling at all); one class, one look everywhere.
        function pdSwatchGridHtml() {
          return '<div class="pd-cat-swatches">' + pdSwatches().map((p, i) =>
            '<button type="button" class="pd-cat-swatch-tile" data-cat-swatch="' + i + '" style="background:' + p.fill + ';color:' + p.ink + '" aria-label="' + p.fill + '"><span aria-hidden="true">Aa</span></button>').join('') + '</div>'
        }
        // One picker for the composer AND the editor. cfg: { input, pop, clearBtn,
        // getCats, initial (row|null), onChange(row|null) } — selection lives with the
        // caller (it owns the hidden input + the save body).
        function pdWireCatPicker(cfg) {
          const st = { row: cfg.initial || null, swatchName: null }
          const close = () => { cfg.pop.hidden = true; cfg.input.setAttribute('aria-expanded', 'false') }
          const paint = (row) => {
            st.row = row
            cfg.input.value = row ? row.name : ''
            if (cfg.clearBtn) cfg.clearBtn.hidden = !row
            if (cfg.onChange) cfg.onChange(row)
          }
          const render = () => {
            const raw = cfg.input.value
            const q = pdNormCat(raw)
            const cats = cfg.getCats().filter((cRow) => cRow.enabled && !cRow.is_archived)
            if (st.swatchName !== null) {
              cfg.pop.innerHTML = '<div class="pd-cat-pop-head">' + pdEsc(_t('cat.pickColor', 'Pick a color for “{n}”').replace('{n}', st.swatchName)) + '</div>' + pdSwatchGridHtml() +
                '<button type="button" class="pd-cat-pop-row pd-cat-pop-back" data-cat-back>‹ ' + pdEsc(_t('common.back', 'Back')) + '</button>'
            } else {
              const exact = q ? cats.find((cRow) => pdNormCat(cRow.name) === q) : null
              const matches = q ? cats.filter((cRow) => pdNormCat(cRow.name).includes(q) && cRow !== exact) : cats
              const rows = []
              if (!raw.trim()) rows.push('<button type="button" class="pd-cat-pop-row" data-cat-none>' + pdEsc(_t('cat.none', 'No category')) + '</button>')
              if (exact) rows.push('<button type="button" class="pd-cat-pop-row is-exact" data-cat-pick="' + pdEsc(exact.id) + '"><span class="cat-chip cat-chip-sm" style="background:' + pdEsc(exact.color_fill) + ';color:' + pdEsc(exact.color_text) + '">' + pdEsc(exact.name) + '</span></button>')
              for (const cRow of matches.slice(0, 7)) {
                rows.push('<button type="button" class="pd-cat-pop-row" data-cat-pick="' + pdEsc(cRow.id) + '"><span class="cat-chip cat-chip-sm" style="background:' + pdEsc(cRow.color_fill) + ';color:' + pdEsc(cRow.color_text) + '">' + pdEsc(cRow.name) + '</span></button>')
              }
              if (raw.trim() && !exact) rows.push('<button type="button" class="pd-cat-pop-row pd-cat-create" data-cat-create>＋ ' + pdEsc(_t('cat.create', 'Create “{n}”').replace('{n}', raw.trim())) + '</button>')
              cfg.pop.innerHTML = rows.join('')
            }
            cfg.pop.hidden = false
            cfg.input.setAttribute('aria-expanded', 'true')
          }
          const createWith = async (pair) => {
            const name = (st.swatchName ?? cfg.input.value).trim()
            if (!name || !pair) return
            try {
              const res = await fetch('/api/projects/' + id + '/categories', {
                method: 'POST', headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ name, color_fill: pair.fill, color_text: pair.ink }),
              })
              if (!res.ok && res.status !== 200) throw new Error('create failed')
              const j = await res.json()
              await pdEnsureCats(true)
              st.swatchName = null
              paint(pdCatRow(j.id))
              close()
            } catch { window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err') }
          }
          cfg.input.addEventListener('focus', () => { st.swatchName = null; render() })
          cfg.input.addEventListener('input', () => { if (st.row && cfg.input.value !== st.row.name) paint(null); st.swatchName = null; render() })
          cfg.pop.addEventListener('click', async (e) => {
            const sw = e.target.closest('[data-cat-swatch]')
            if (sw) { const p = pdSwatches()[Number(sw.dataset.catSwatch)] || null; await createWith(p); return }
            if (e.target.closest('[data-cat-back]')) { st.swatchName = null; render(); return }
            const pick = e.target.closest('[data-cat-pick]')
            if (pick) { e.preventDefault(); paint(pdCatRow(pick.dataset.catPick)); close(); return }
            if (e.target.closest('[data-cat-none]')) { e.preventDefault(); paint(null); close(); return }
            const cr = e.target.closest('[data-cat-create]')
            if (cr) { e.preventDefault(); st.swatchName = cfg.input.value.trim(); render() }
          })
          if (cfg.clearBtn) cfg.clearBtn.addEventListener('click', (e) => { e.preventDefault(); paint(null); close() })
          // keyboard: ArrowDown/Up walk the rows, Enter takes the highlight, Escape closes
          let hi = -1
          cfg.input.addEventListener('keydown', (e) => {
            if (cfg.pop.hidden) return
            const rows = [...cfg.pop.querySelectorAll('.pd-cat-pop-row, [data-cat-swatch]')]
            if (e.key === 'Escape') { close(); return }
            if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
              e.preventDefault()
              hi = e.key === 'ArrowDown' ? Math.min(rows.length - 1, hi + 1) : Math.max(0, hi - 1)
              rows.forEach((r, i) => r.classList.toggle('is-hi', i === hi))
              return
            }
            if (e.key === 'Enter' && hi >= 0 && rows[hi]) { e.preventDefault(); rows[hi].click(); hi = -1 }
          })
          document.addEventListener('click', (e) => {
            if (cfg.pop.hidden) return
            if (!e.target.closest(cfg.pop) && e.target !== cfg.input) close()
          })
          return { paint, close, get row() { return st.row } }
        }
        // --- S152 (block 7): the per-project toggle dialog — one row renderer + one
        // save path (PUT the enable-set). S172: the composer's setup prompt is retired;
        // this dialog + the picker's inline Create ARE the setup surfaces now.
        let pdCatsDlg = null
        async function pdSaveEnabledCats(ids) {
          const res = await fetch('/api/projects/' + id + '/categories', {
            method: 'PUT', headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ ids }),
          })
          if (!res.ok) throw new Error('toggle failed')
          await pdEnsureCats(true)
        }
        function pdCatToggleRowsHtml(rows) {
          rows = rows.filter((cRow) => !cRow.is_archived) // block 8: archived leaves the toggles
          if (!rows.length) return '<p class="muted small pd-cat-empty">' + pdEsc(_t('cat.libraryEmpty', 'No categories in your library yet — create the first one below.')) + '</p>'
          return rows.map((cRow) =>
            '<label class="pd-cat-toggle"><input type="checkbox" data-cat-toggle-id="' + pdEsc(cRow.id) + '"' + (cRow.enabled ? ' checked' : '') + '>' +
            '<span class="cat-chip" style="background:' + pdEsc(cRow.color_fill) + ';color:' + pdEsc(cRow.color_text) + '" dir="auto">' + pdEsc(cRow.name) + '</span>' +
            '<span class="pd-cat-toggle-state">' + (cRow.enabled ? pdEsc(_t('cat.on', 'On')) : pdEsc(_t('cat.off', 'Off'))) + '</span></label>').join('')
        }
        async function pdOpenCatsDialog() {
          await pdEnsureCats()
          if (!pdCatsDlg) {
            pdCatsDlg = document.createElement('dialog')
            pdCatsDlg.id = 'pd-cats-dialog'
            pdCatsDlg.className = 'dialog pd-cats-modal'
            pdCatsDlg.innerHTML =
              '<div class="modal pd-cats-inner">' +
                '<div class="row spread pd-editor-head"><h3>' + pdEsc(_t('cat.dialogTitle', 'Categories for this project')) + '</h3>' +
                  '<button type="button" class="ghost" data-pd-cats-close aria-label="' + pdEsc(_t('common.close', 'Close')) + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18"/></svg></button></div>' +
                '<div class="pd-modal-body">' +
                  '<p class="muted small">' + pdEsc(_t('cat.dialogHint', 'Toggle which library categories this project uses — they appear in the task picker and as chips on the cards.')) + '</p>' +
                  '<div class="pd-cat-toggle-list" data-pd-cats-list></div>' +
                  '<div class="pd-cat-qa"><input data-pd-cats-qa maxlength="80" dir="auto" placeholder="' + pdEsc(_t('cat.newName', 'New category name (Feature Development…)')) + '">' +
                    '<button type="button" class="ghost small" data-pd-cats-qa-create>' + pdEsc(_t('cat.quickAdd', 'Create')) + '</button>' +
                    '<div data-pd-cats-qa-swatches hidden></div></div>' +
                '</div>' +
                '<div class="row spread pd-taskadd-actions"><a class="ghost small" href="/settings.html#settings-categories">' + pdEsc(_t('cat.manage', 'Manage in Settings')) + '</a>' +
                  '<button type="button" class="ghost" data-pd-cats-done>' + pdEsc(_t('common.done', 'Done')) + '</button></div>' +
              '</div>'
            document.body.appendChild(pdCatsDlg)
            pdCatsDlg.addEventListener('click', async (e) => {
              if (e.target.closest('[data-pd-cats-close]') || e.target.closest('[data-pd-cats-done]')) { pdCatsDlg.close(); return }
              const toggle = e.target.closest('[data-cat-toggle-id]')
              if (toggle) {
                const ids = [...pdCatsDlg.querySelectorAll('[data-cat-toggle-id]:checked')].map((x) => x.dataset.catToggleId)
                try {
                  await pdSaveEnabledCats(ids)
                  // S172: the row's On/Off label syncs IN PLACE (a full list repaint
                  // snapped the 40vh scroll back to the top — mid-list toggles felt
                  // broken); the 'ok' toast confirms the save landed.
                  const state = toggle.closest('.pd-cat-toggle')?.querySelector('.pd-cat-toggle-state')
                  if (state) state.textContent = toggle.checked ? pdEsc(_t('cat.on', 'On')) : pdEsc(_t('cat.off', 'Off'))
                  if (toggle.checked) window.hibana?.toast(_t('cat.enabledToast', 'Category enabled'), 'ok')
                } catch { window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err') }
                return
              }
              const sw = e.target.closest('[data-cat-swatch]')
              if (sw) {
                const p = pdSwatches()[Number(sw.dataset.catSwatch)] || null
                const name = (pdCatsDlg.querySelector('[data-pd-cats-qa]') || {}).value || ''
                if (!p || !name.trim()) return
                try {
                  const res = await fetch('/api/projects/' + id + '/categories', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name: name.trim(), color_fill: p.fill, color_text: p.ink }) })
                  if (!res.ok && res.status !== 200) throw new Error('create failed')
                  await pdEnsureCats(true)
                  pdCatsDlg.querySelector('[data-pd-cats-qa]').value = ''
                  const swWrap = pdCatsDlg.querySelector('[data-pd-cats-qa-swatches]')
                  if (swWrap) swWrap.hidden = true
                  await pdPaintCatsList()
                  // S172: the quick-add's 'ok' toast — the server auto-enables the new
                  // category for THIS project (POST writes project_categories too), so
                  // the picker + the task chips pick it up immediately.
                  window.hibana?.toast(_t('cat.created', 'Category created'), 'ok')
                } catch { window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err') }
              }
            })
            pdCatsDlg.addEventListener('click', (e) => {
              if (e.target.closest('[data-pd-cats-qa-create]')) {
                const swWrap = pdCatsDlg.querySelector('[data-pd-cats-qa-swatches]')
                if (swWrap) { swWrap.innerHTML = pdSwatchGridHtml(); swWrap.hidden = false }
              }
            })
          }
          await pdPaintCatsList()
          pdCatsDlg.showModal()
        }
        async function pdPaintCatsList() {
          if (!pdCatsDlg) return
          const list = pdCatsDlg.querySelector('[data-pd-cats-list]')
          if (list) list.innerHTML = pdCatToggleRowsHtml(pdCats)
        }
        // The composer's picker — created lazily on first open (the composer markup is
        // htmx-swapped in with the page body; the elements exist by open time).
        let pdComposerPicker = null
        function pdEnsureComposerPicker() {
          if (pdComposerPicker) return pdComposerPicker
          const input = document.getElementById('pd-taskadd-cat')
          const pop = document.getElementById('pd-taskadd-cat-pop')
          if (!input || !pop) return null
          pdComposerPicker = pdWireCatPicker({
            input, pop,
            clearBtn: document.getElementById('pd-taskadd-cat-clear'),
            getCats: () => pdCats,
            initial: null,
            onChange: (row) => { const hid = document.getElementById('pd-taskadd-cat-id'); if (hid) hid.value = row ? row.id : '' },
          })
          return pdComposerPicker
        }
        ctx.on('click', (e) => {
          if (!e.target.closest('[data-pd-cats]')) return
          e.preventDefault()
          pdOpenCatsDialog()
        })

        // --- S209 (kanban 1:1 parity): the LABEL MANAGER on the embedded board --------
        // The SAME shared devboard.js dialog the /kanban toolbar opens
        // (rename/merge/recolor/delete-unused with live usage counts).
        // window.HibanaBoard loads with the page now (project.html's script tag);
        // the lazy inject below is the belt for a soft-navigation from a stale shell
        // (the S205 self-heal doctrine — re-appending is idempotent). Every change
        // refreshes the fragment (labels ride the cards) — the board's onChanged →
        // reload() contract, via the page's own bodyRefresh().
        const ensureBoardLib = (cb) => {
          if (window.HibanaBoard) return cb()
          const s = document.createElement('script')
          s.src = '/js/devboard.js?v=43'
          s.onload = () => cb()
          s.onerror = () => window.hibana?.toast(_t('sparks.saveFailed', "Couldn't load"), 'err')
          document.head.appendChild(s)
        }
        ctx.on('click', (e) => {
          if (!e.target.closest('[data-pd-labels]')) return
          e.preventDefault()
          ensureBoardLib(() => {
            if (window.HibanaBoard && window.HibanaBoard.openLabels) {
              window.HibanaBoard.openLabels({ onChanged: bodyRefresh })
            }
          })
        })

        // --- S149: the ONE truth-sourced wrap builder -------------------------------
        // The ⋯-more expand and the post-mutation column repaint both render cards
        // from /api/projects/:id payloads with the EXACT server card anatomy (banner +
        // clamped title + preview + chips + meta), so a repainted column is the same
        // render a reload produces.
        // S209 (kanban 1:1 parity): the builder renders the PIN BADGE (.pd-task-shots,
        // fed by the payload's screenshots — pins counted per task_id, the server
        // fragment's pinsByTask recipe) and the SPRINT BADGE (◆ name, resolved from
        // the payload's sprints rows) — repainted/expanded cards read byte-identically
        // to the server's render AND to the /kanban cards (the S208 badge used to
        // silently VANISH on every AJAX repaint/expand — a real parity bug).
        const pdPinIcon = '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 17v4M8.5 3.5h7l-.8 7.2 2.8 2.8v1.5H6.5v-1.5l2.8-2.8-.8-7.2Z"/></svg>'
        const pdTruthWrap = (t, status, tt, pins, sprintName) => {
          const wrap = document.createElement('div')
          wrap.className = 'pd-task-wrap'
          wrap.dataset.pdTask = String(t.id)
          wrap.dataset.pdStatus = status
          wrap.dataset.pdCreated = t.created_at || ''
          wrap.dataset.pdCat = t.category_id || ''
          wrap.dataset.pdSprint = t.sprint_id || ''
          if (t.done_at) wrap.dataset.pdDone = t.done_at
          const tp = t.priority || 'medium'
          wrap.dataset.pdPriority = tp
          wrap.dataset.pdTags = JSON.stringify(tt || [])
          const pinsN = Number(pins || 0)
          const shotsBadgeHtml = pinsN
            ? ` · <button type="button" class="pd-task-shots" data-pd-shots="${t.id}" title="${pdEsc(_t('db.taskShotsHint', 'Pinned pictures — note + proof stuck to this item'))}" aria-label="${pdEsc(_t('db.taskShotsBadge', 'Pinned pictures ({n})').replace('{n}', String(pinsN)))}">${pdPinIcon} ${pdDig(pinsN)}</button>`
            : ''
          const sprintBadgeHtml = sprintName ? `<span class="db-sprint-badge">◆ ${pdEsc(sprintName)}</span>` : ''
          // S244 (spec pack Phase 5 — §12): the repaint twin of the server's card
          // deadline row — the SHARED devboard.js render stack over the payload's
          // additive effective_* triple (/api/projects/:id now carries it — the
          // loadDetail seam). Slot: below the description area, above the tags/meta
          // (Screen A); '' on the null triple.
          const pdLang = window.hibanaI18n && window.hibanaI18n.lang ? window.hibanaI18n.lang() : 'en'
          const deadlineHtml = window.HibanaBoard && window.HibanaBoard.deadlineRowHtml ? window.HibanaBoard.deadlineRowHtml(t, pdLang) : ''
          // S246 (spec pack Phase 7 — Screen L): the repaint twin of the server's
          // dep badge row — the SHARED devboard.js fold (depBadgeHtml) over the
          // detail pool's taskDeps edges + pdTaskTruth's statuses (the S243b
          // doctrine: the fetched truth, re-synced by this same repaint pass
          // BEFORE the render loop). Slot: right after the deadline row, before
          // the tags — byte-identical to the server fragment + the /kanban twin.
          const depHtml = window.HibanaBoard && window.HibanaBoard.depBadgeHtml ? window.HibanaBoard.depBadgeHtml(t, pdDepTruth, pdTaskTruth, pdLang) : ''
          wrap.innerHTML = pdBannerHtml(tp) + `<div class="pd-task st-${status}" draggable="true" role="button" tabindex="0" aria-label="${pdEsc(t.title)}"><span class="pd-task-body">${pdCatChipHtml(t.category_id)}<span class="pd-task-title-row" dir="auto"><span class="pd-task-title"${pdEscTitleAttrs(t.title)}>${pdTitleHtml(t.title)}</span></span>${pdPreviewHtml(t.title)}${pdReadMoreBtnHtml(t.title)}${deadlineHtml}${depHtml}${pdTagChipsHtml(tt, sprintBadgeHtml)}<span class="pd-task-meta">${pdMetaDateHtml(t.created_at, status === 'done')}${shotsBadgeHtml}</span></span></div>`
          return wrap
        }
        // S209 (kanban 1:1 parity): the pins-per-task + sprint-name maps derived from
        // ONE detail payload — the same fields the server fragment reads
        // (screenshots.task_id counts + sprints rows).
        const pdDetailMaps = (data) => {
          const shots = (data.project ? data.project.screenshots : data.screenshots) || []
          const pins = {}
          for (const s of shots) if (s.task_id) pins[s.task_id] = (pins[s.task_id] || 0) + 1
          const sprints = (data.project ? data.project.sprints : data.sprints) || []
          const sprintName = {}
          for (const sp of sprints) sprintName[sp.id] = sp.name
          return { pins, sprintName }
        }
        // S149 (owner: "I want the Kanban To work like ajax ... when a user drags a
        // plan item from its box to done, the other one, which was hidden behind a
        // 'See More' button due to the limit of maximum visibility of items shown in
        // the box, becomes visible without refresh. Currently the new items relocate
        // from read more, to main view only after refresh"): after a membership
        // mutation (cross-box drop, ⋯/editor delete, undo-restore) the TOUCHED columns
        // re-render from server truth — the server's priority-first ORDER BY, the
        // MAX_VISIBLE=5 window, the +N more link — exactly what a reload renders,
        // minus the reload. Expanded columns (the ⋯-more toggle) stay expanded. A seq
        // guard drops superseded repaints when two mutations land in the same beat.
        let pdRepaintSeq = 0
        async function pdRepaintColumns(statuses) {
          const seq = ++pdRepaintSeq
          let data
          try {
            // S255 (FE-4 — the audit's 13-query repaint): the touched columns
            // re-render from the LEAN BOARD payload, not the full project detail.
            // The old fetch pulled /api/projects/:id — hurdles, links, ALL
            // screenshots, history, notes, canvas backlinks, backlog… — to repaint
            // ≤2 kanban columns. The board payload carries every field the repaint
            // actually reads: tasks (same SELECT t.* + the same effective-deadline
            // triple + shot_count), task_tags (the same flat join), categories (the
            // same enabled-∪-referenced set), sprints (names), task_deps (the same
            // edge join). Field parity is by construction — both payloads fold
            // through the SAME server helpers (boardTaskRows / taskTagsForProject /
            // taskDepsForProject).
            const res = await fetch('/api/projects/' + id + '/devboard?lean=1')
            if (!res.ok) return
            data = await res.json()
          } catch { return } // network hiccup — the optimistic DOM stands
          if (seq !== pdRepaintSeq) return
          const all = data.tasks || []
          const tagRows = data.task_tags || []
          // S152: the payload now carries the project's category rows (enabled ∪
          // referenced) — the chip lookups + the picker read from here.
          const catRows = data.categories || []
          if (catRows.length) pdCats = catRows
          const tagsBy = {}
          for (const r of tagRows) (tagsBy[r.task_id] = tagsBy[r.task_id] || []).push({ name: r.name, color: r.color })
          // S209 (kanban 1:1 parity): pins + sprint names ride the same payload —
          // the board rows' shot_count IS the pin count (COUNT(screenshots WHERE
          // task_id = t.id), the server twin of the detail fold below).
          const pins = {}
          for (const t of all) pins[t.id] = Number(t.shot_count) || 0
          const sprintName = {}
          for (const sp of (data.sprints || [])) sprintName[sp.id] = sp.name
          // S246: the repaint's fresh payload re-folds the dep badges — the edge
          // pool graduates to fetched truth here (a raced dep change elsewhere
          // lands with the same repaint), exactly like the status/sprint sync
          // below.
          pdDepTruth = data.task_deps || []
          // The filter bar's tier counts ride pdTaskTruth — reconcile (track the
          // newcomers, forget the deletes). S243b: the repaint's fresh payload also
          // re-syncs each row's status + sprint assignment — the overview folds read
          // them (a drag's optimistic DOM state graduates to fetched truth here).
          const seen = new Set()
          for (const t of all) {
            pdTierTrack(String(t.id), t.priority || 'medium'); seen.add(String(t.id))
            const truth = pdTaskTruth.find((r) => r.id === String(t.id))
            // S245: the fresh payload also re-syncs the due fields (the J1 fold +
            // the J2/J3 routing read them; a raced extension graduates to truth
            // here, exactly like the status + sprint assignment do).
            if (truth) {
              truth.status = t.status || 'idea'; truth.sprint_id = t.sprint_id ?? null
              truth.title = t.title || ''
              truth.due_at = t.due_at ?? null
              truth.effective_due_at = t.effective_due_at ?? null
              truth.effective_due_source = t.effective_due_source ?? null
              truth.effective_due_origin_at = t.effective_due_origin_at ?? null
            }
          }
          for (const row of [...pdTaskTruth]) if (!seen.has(row.id)) pdTierForget(row.id)
          for (const status of statuses) {
            const tasksEl = document.querySelector(`[data-pd-tasks="${status}"]`)
            if (!tasksEl) continue
            const expanded = tasksEl.dataset.expanded === '1'
            const colTasks = all.filter((t) => t.status === status)
            const countEl = document.querySelector(`[data-pd-count="${status}"]`)
            if (countEl) { countEl.dataset.n = String(colTasks.length); countEl.textContent = pdDig(colTasks.length) }
            tasksEl.dataset.pdTotal = String(colTasks.length)
            tasksEl.textContent = ''
            const shown = expanded ? colTasks : colTasks.slice(0, 5) // MAX_VISIBLE — Session 19
            for (const t of shown) tasksEl.appendChild(pdTruthWrap(t, status, tagsBy[t.id] || [], pins[t.id] || 0, sprintName[t.sprint_id] || null))
            const hidden = colTasks.length - shown.length
            if (hidden > 0 || (expanded && colTasks.length > 0)) {
              const btn = document.createElement('button')
              btn.type = 'button'
              btn.className = 'pd-more-link'
              btn.dataset.pdMore = status
              btn.textContent = hidden > 0 ? '+' + pdDig(hidden) + ' ' + _t('pd.more', 'more') : _t('pd.showLess', 'show less')
              tasksEl.appendChild(btn)
            }
          }
          injectPdTaskMenus()
          pdFilterApply()
        }
        // Session 19 (user request): the "بیشتر" (more) button expands the full list inline
        // instead of navigating to board.html. Fetches all devtasks for the project,
        // renders the hidden ones (beyond the 5 visible), and toggles to "show less".
        ctx.on('click', async (e) => {
          const moreBtn = e.target.closest('[data-pd-more]')
          if (!moreBtn) return
          e.preventDefault()
          const status = moreBtn.dataset.pdMore
          const tasksEl = document.querySelector(`[data-pd-tasks="${status}"]`)
          if (!tasksEl) return
          const isExpanded = tasksEl.dataset.expanded === '1'
          if (isExpanded) {
            // Collapse: remove all items beyond the first 5 + restore the more button
            const all = [...tasksEl.querySelectorAll('.pd-task-wrap')]
            const MAX = 5
            all.slice(MAX).forEach((el) => el.remove())
            const total = Number(tasksEl.dataset.pdTotal || '0')
            const hidden = total - MAX
            if (hidden > 0) {
              moreBtn.textContent = '+' + pdDig(hidden) + ' ' + _t('pd.more', 'more')
              moreBtn.style.display = ''
            } else {
              moreBtn.remove()
            }
            tasksEl.dataset.expanded = '0'
          } else {
            // Expand: fetch all tasks for this project + render the ones not yet shown
            try {
              const res = await fetch('/api/projects/' + id)
              if (!res.ok) return
              const data = await res.json()
              // The JSON endpoint returns { project: { ...p, ...d } } — devTasks is nested
              const allTasks = ((data.project ? data.project.devTasks : data.devTasks) || []).filter((t) => t.status === status)
              // S29 follow-up: labels come down as a flat devTaskTags join — group once.
              const tagRows = (data.project ? data.project.devTaskTags : data.devTaskTags) || []
              const tagsBy = {}
              for (const r of tagRows) (tagsBy[r.task_id] = tagsBy[r.task_id] || []).push({ name: r.name, color: r.color })
              // S209 (kanban 1:1 parity): pins + sprint names ride the same payload.
              const { pins, sprintName } = pdDetailMaps(data)
              // S246: the dep edges ride the same fetch — the expanded wraps' badges
              // fold from the fresh pool.
              pdDepTruth = (data.project ? data.project.taskDeps : data.taskDeps) || []
              const shownIds = new Set([...tasksEl.querySelectorAll('.pd-task-wrap')].map((w) => w.dataset.pdTask))
              const hiddenTasks = allTasks.filter((t) => !shownIds.has(t.id))
              // S149: the wraps come from the ONE truth builder (pdTruthWrap) — the
              // expand and the post-mutation repaint render byte-identical cards.
              for (const t of hiddenTasks) tasksEl.insertBefore(pdTruthWrap(t, status, tagsBy[t.id] || [], pins[t.id] || 0, sprintName[t.sprint_id] || null), moreBtn)
              // Session 24 (root-cause fix): wire data-magic + ⋯ menu on the newly
              // inserted items (6+) so the magic wand + edit/delete actions work on
              // ALL items, not just the first 5 the server rendered. Idempotent —
              // :not([data-menu-ok]) skips already-processed cards.
              injectPdTaskMenus()
              moreBtn.textContent = _t('pd.showLess', 'show less')
              tasksEl.dataset.expanded = '1'
              // S30 batch 2: the expanded wraps respect the active filter.
              pdFilterApply()
            } catch { /* fetch failed — keep the more button as-is */ }
          }
        })
        ctx.on('submit', async (e) => {
          const form = e.target.closest ? e.target.closest('#pd-taskadd-form') : null
          if (!form) return
          e.preventDefault()
          const m = taskAddEl()
          const ta = document.getElementById('pd-taskadd-textarea')
          const save = document.getElementById('pd-taskadd-save')
          const err = document.getElementById('pd-taskadd-error')
          if (!m || !ta || !taskAddStatus) return
          // Session 22: the title is UNLIMITED — the old 300 maxlength + counter are
          // gone; the server's Zod schema keeps only a 100k sanity guard.
          // Session 23 (user request): newlines are PRESERVED now — titles render
          // multi-line (code blocks, bullet lists). Only \r\n is normalized (browsers
          // on Windows paste) + outer trim. The 100k server guard still applies.
          // S48f: #pd-taskadd-textarea is now contenteditable — read innerHTML +
          // convert to markdown via pdeHtmlToMd (the DB + renderer expect markdown).
          // S48g: combine the separate Title input + Content contenteditable into the
          // single DB title field (title + '\n' + content).
          const titleInputEl = document.getElementById('pd-taskadd-title-input')
          const titleVal = titleInputEl ? titleInputEl.value.trim() : ''
          const contentVal = pdeHtmlToMd(ta.innerHTML).replace(/\r\n/g, '\n').trim()
          const title = titleVal + (titleVal && contentVal ? '\n' : '') + contentVal
          if (!title) { m.close(); return }
          if (save) save.disabled = true
          if (err) { err.hidden = true; err.textContent = '' }
          try {
            // S29 follow-up: the composer's priority dropdown + labels ride the create
            // POST (find-or-create + link server-side) — the task lands in its box
            // already prioritized and labeled, then auto-sorts into place.
            // S46.3: the Status dropdown (#pd-taskadd-status) lets the user land the task
            // in a DIFFERENT column than the one whose + they clicked. Defaults to the
            // clicked column (taskAddStatus) but the user can change it in the modal.
            const prioSel = document.getElementById('pd-taskadd-priority')
            const priority = prioSel ? prioSel.value : 'medium'
            const statusSel = document.getElementById('pd-taskadd-status')
            const finalStatus = (statusSel && statusSel.value) || taskAddStatus
            const tagNames = pdParseTags((document.getElementById('pd-taskadd-tags') || {}).value || '')
            // S152: the picked category rides the create (nullable single-select)
            const catIdVal = (document.getElementById('pd-taskadd-cat-id') || {}).value || ''
            const catId = catIdVal || null
            // S48n: read the sprint selector. '' = auto (server picks draft/open), 'none' = no sprint, otherwise the sprint ID.
            const sprintSel = document.getElementById('pd-taskadd-sprint')
            const sprintVal = sprintSel ? sprintSel.value : ''
            const sprintId = sprintVal === 'none' ? null : (sprintVal || undefined)
            const res = await fetch(`/api/projects/${id}/devtasks`, {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ title, status: finalStatus, priority, tags: tagNames, sprint_id: sprintId, category_id: catId }),
            })
            if (!res.ok) throw new Error('add failed')
            const data = await res.json()
            // S46.3: the staged screenshots (already uploaded, unattached) are now PINNED
            // to the new task (PATCH taskId via the 0054 link). Clear stagedShots BEFORE
            // m.close() so the dialog's 'close' listener doesn't double-delete them.
            if (stagedShots.length) {
              for (const s of [...stagedShots]) {
                try { await patchShot(s.id, { taskId: data.id }) } catch { /* per-shot pin failure — the shot stays in the gallery unattached */ }
              }
              stagedShots = []
              renderTaskAddShots()
              bodyRefresh()
            } else {
              insertTaskChip(finalStatus, { id: data.id, title, priority, category_id: catId, tags: (data.tags || []).map((tg) => ({ name: tg.name, color: tg.color })) })
            }
            ta.innerHTML = ''
            const taskTitleClear = document.getElementById('pd-taskadd-title-input')
            if (taskTitleClear) taskTitleClear.value = ''
            const tagsClear = document.getElementById('pd-taskadd-tags')
            if (tagsClear) tagsClear.value = ''
            // S46.3: stagedShots already cleared + grid re-rendered above (pin path);
            // renderTaskAddShots keeps the count in sync. No separate file-input clear
            // (the change handler already resets e.target.value after each pick).
            m.close()
            window.hibana?.toast(_t('db.taskAdded', 'Task added'))
          } catch {
            // Inline error (NOT a toast): the dialog sits in the top layer, so a toast
            // fired while it is open would render behind the veil and never be seen.
            if (err) { err.hidden = false; err.textContent = _t('sparks.saveFailed', "Couldn't save") }
          } finally {
            if (save) save.disabled = false
          }
        })
        // ── S176 (owner round): the composer's CODE BLOCK runtime ────────────────────
        // The "<>" button's block is ONE container now — <pre class="t-code-pre">
        // wrapping a non-editable header bar (language dropdown + copy button) and the
        // editable <code class="t-code">. Requests covered: single container (no
        // box-in-a-box), the dark-panel surface + mono typography, the copy button with
        // icon-swap + "Copied" tooltip, plain-text paste + Tab=2-spaces + the format
        // toolbar disabling while the caret is inside, and highlight.js syntax
        // highlighting (5-token palette, auto-detect + dropdown, ~300ms debounce,
        // PLAIN-TEXT storage — the saved markdown fence never carries the span markup).
        const PD_CODE_COPY_ICON = '<svg class="icon i-copy" viewBox="0 0 24 24" aria-hidden="true"><rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15V5a2 2 0 0 1 2-2h8"/></svg>'
        const PD_CODE_CHECK_ICON = '<svg class="icon i-check" viewBox="0 0 24 24" aria-hidden="true"><path d="M20 6 9 17l-5-5"/></svg>'
        // The dropdown's curated set (highlight.js "common" bundle ids). '' = Auto —
        // re-detect on the next paste/keystroke; the detected language WRITES itself
        // into data-lang so the fence saves it and the reload keeps it.
        const PD_CODE_LANGS = [
          ['', 'pd.codeAuto', 'Auto'],
          ['plaintext', 'pd.codePlain', 'Plain text'],
          ['javascript', null, 'JavaScript'], ['typescript', null, 'TypeScript'], ['python', null, 'Python'],
          ['java', null, 'Java'], ['c', null, 'C'], ['cpp', null, 'C++'], ['csharp', null, 'C#'],
          ['go', null, 'Go'], ['rust', null, 'Rust'], ['php', null, 'PHP'], ['ruby', null, 'Ruby'],
          ['bash', null, 'Bash / Shell'], ['sql', null, 'SQL'], ['json', null, 'JSON'],
          ['yaml', null, 'YAML'], ['xml', null, 'HTML / XML'], ['css', null, 'CSS'],
          ['markdown', null, 'Markdown'], ['ini', null, 'INI / TOML'], ['diff', null, 'Diff'],
        ]
        const PD_CODE_LANG_IDS = PD_CODE_LANGS.map((l) => l[0]).filter(Boolean)
        const pdCodeEsc = (s) => String(s == null ? '' : s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
        const pdCodeAttr = (s) => pdCodeEsc(s).replace(/"/g, '&quot;').replace(/'/g, '&#39;')
        function pdCodeBarHtml(lang) {
          let opts = ''
          for (const [v, key, fb] of PD_CODE_LANGS) {
            opts += '<option value="' + v + '"' + (v === lang ? ' selected' : '') + '>' + (key ? pdCodeEsc(_t(key, fb)) : fb) + '</option>'
          }
          if (lang && !PD_CODE_LANG_IDS.includes(lang)) opts += '<option value="' + pdCodeAttr(lang) + '" selected>' + pdCodeEsc(lang) + '</option>'
          return '<span class="t-code-bar" contenteditable="false">' +
            '<select class="t-code-langsel" data-code-lang contenteditable="false" aria-label="' + pdCodeAttr(_t('pd.codeLangLabel', 'Code language')) + '" title="' + pdCodeAttr(_t('pd.codeLangLabel', 'Code language')) + '">' + opts + '</select>' +
            '<button type="button" class="t-code-copy" data-code-copy contenteditable="false" aria-label="' + pdCodeAttr(_t('md.copy', 'Copy code')) + '" title="' + pdCodeAttr(_t('md.copy', 'Copy code')) + '" data-tip="' + pdCodeAttr(_t('md.copied', 'Copied')) + '">' + PD_CODE_COPY_ICON + PD_CODE_CHECK_ICON + '</button>' +
            '</span>'
        }
        function pdCodeBlockHtml(text, lang) {
          return '<pre class="t-code-pre" dir="ltr" data-lang="' + pdCodeAttr(lang || '') + '">' + pdCodeBarHtml(lang || '') + '<code class="t-code" dir="ltr">' + pdCodeEsc(text) + '</code></pre>'
        }
        function pdCodeBuild(text, lang) {
          const tpl = document.createElement('div')
          tpl.innerHTML = pdCodeBlockHtml(text, lang)
          return tpl.firstElementChild
        }
        // The block's PLAIN TEXT — hljs spans are transparent, <br> is a newline, the
        // hidden fence markers + the non-editable bar never leak in. This is the copy
        // source AND the normalize source.
        function pdCodeText(el) {
          let out = ''
          for (const c of el.childNodes) {
            if (c.nodeType === 3) { out += c.textContent; continue }
            if (c.nodeType !== 1) continue
            if (c.classList && (c.classList.contains('t-fence') || c.classList.contains('t-code-bar'))) continue
            if (c.tagName === 'BR') { out += '\n'; continue }
            out += pdCodeText(c)
          }
          return out
        }
        // highlight.js — LAZY-loaded from /vendor on the first block that needs it
        // (pastes/typing in a block, or an edited task with fences). Progressive
        // enhancement: if the fetch fails (offline, first visit), the block stays a
        // fully-working plain-text container.
        let pdHljsPromise = null
        function pdHljsLoad() {
          if (window.hljs) return Promise.resolve(window.hljs)
          if (!pdHljsPromise) {
            pdHljsPromise = new Promise((resolve) => {
              const s = document.createElement('script')
              s.src = '/vendor/highlight.min.js'
              s.onload = () => resolve(window.hljs || null)
              s.onerror = () => { pdHljsPromise = null; resolve(null) }
              document.head.appendChild(s)
            })
          }
          return pdHljsPromise
        }
        // caret-as-plain-text-offset save/restore — survives the innerHTML swap the
        // re-highlight performs (typed characters never lose their place)
        function pdCaretTextOffset(el) {
          const sel = window.getSelection()
          if (!sel || !sel.rangeCount) return -1
          const r = sel.getRangeAt(0)
          if (!el.contains(r.startContainer)) return -1
          const probe = document.createRange()
          probe.selectNodeContents(el)
          probe.setEnd(r.startContainer, r.startOffset)
          return probe.toString().length
        }
        function pdCaretToOffset(el, off) {
          if (off < 0) return false
          let remaining = off
          let last = null
          const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT)
          let node
          while ((node = walker.nextNode())) {
            last = node
            const len = node.textContent.length
            if (remaining <= len) {
              const r = document.createRange()
              r.setStart(node, remaining)
              r.collapse(true)
              const sel = window.getSelection()
              sel.removeAllRanges()
              sel.addRange(r)
              savedRange = r.cloneRange()
              return true
            }
            remaining -= len
          }
          const r = document.createRange()
          if (last) { r.setStart(last, last.textContent.length) } else { r.selectNodeContents(el); r.collapse(false) }
          r.collapse(true)
          const sel = window.getSelection()
          sel.removeAllRanges()
          sel.addRange(r)
          savedRange = r.cloneRange()
          return true
        }
        function pdCodePaintLang(pre, lang) {
          const selEl = pre.querySelector('[data-code-lang]')
          if (!selEl) return
          const v = lang || ''
          if (v && !PD_CODE_LANG_IDS.includes(v) && !Array.from(selEl.options).some((o) => o.value === v)) {
            const o = document.createElement('option')
            o.value = v
            o.textContent = v
            selEl.appendChild(o)
          }
          selEl.value = v
        }
        function pdCodeHighlight(pre) {
          const codeEl = pre.querySelector(':scope > code')
          if (!codeEl || !pre.isConnected) return
          const text = pdCodeText(codeEl)
          if (!text.trim()) return // an empty fresh block: nothing to detect or paint
          const wanted = (pre.getAttribute('data-lang') || '').toLowerCase()
          pdHljsLoad().then((hljs) => {
            if (!hljs || !pre.isConnected) return
            let html = null
            let lang = ''
            if (wanted && hljs.getLanguage(wanted)) {
              try { html = hljs.highlight(text, { language: wanted, ignoreIllegals: true }).value; lang = wanted } catch { html = null }
            }
            if (html == null) {
              // auto-detect, restricted to the curated set for sane guesses; the
              // relevance floor (calibrated: prose = 0, real short code ≥ 2) keeps
              // prose snippets plain instead of guessing wrong — an explicit code
              // block just hasn't typed enough context yet
              const auto = hljs.highlightAuto(text, PD_CODE_LANG_IDS)
              if (auto.language && (auto.relevance || 0) >= 2) { html = auto.value; lang = auto.language }
            }
            if (html != null) {
              const off = pdCaretTextOffset(codeEl)
              codeEl.innerHTML = html // the SPANs are editor-only chrome — never saved (htmlToMd reads text)
              if (off >= 0) pdCaretToOffset(codeEl, off)
            }
            if (lang !== (pre.getAttribute('data-lang') || '')) pre.setAttribute('data-lang', lang)
            pdCodePaintLang(pre, pre.getAttribute('data-lang') || '')
          }).catch(() => { /* highlighting is optional — plain text stays functional */ })
        }
        // the debounce: re-run ~300ms after typing stops; immediately after paste,
        // after an explicit dropdown change, and after a block is inserted/normalized
        const pdCodeTimers = new WeakMap()
        function pdCodeSchedule(pre, immediate) {
          const t = pdCodeTimers.get(pre)
          if (t) clearTimeout(t)
          if (immediate) pdCodeHighlight(pre)
          else pdCodeTimers.set(pre, setTimeout(() => { pdCodeTimers.delete(pre); pdCodeHighlight(pre) }, 300))
        }
        // Upgrade whatever shape the editor holds into the ONE container:
        // (a) legacy toolbar blocks (<pre><code class="t-code">, possibly split into
        //     sibling code elements by Chromium's line handling),
        // (b) renderTitle-loaded bare .t-code islands (the stored-markdown prefill) —
        //     each sibling RUN merges into ONE container.
        function pdCodeNormalize(root) {
          if (!root) return
          root.querySelectorAll('pre').forEach((pre) => {
            if (pre.classList.contains('t-code-pre')) return
            const codes = pre.querySelectorAll('code')
            if (!codes.length) return // a rich-pasted bare <pre> — the fallback style covers it
            const text = Array.from(codes).map((c) => pdCodeText(c)).join('\n')
            const lang = (codes[0].getAttribute('data-lang') || '').toLowerCase()
            const fresh = pdCodeBuild(text, lang)
            pre.replaceWith(fresh)
            pdCodeSchedule(fresh)
          })
          const hosts = [root, ...root.querySelectorAll('div, p')]
          for (const host of hosts) {
            if (!host.isConnected) continue
            const kids = Array.from(host.childNodes)
            let i = 0
            while (i < kids.length) {
              const el = kids[i]
              if (!(el.nodeType === 1 && el.classList && el.classList.contains('t-code') && !el.closest('.t-code-pre'))) { i++; continue }
              let lang = (el.getAttribute('data-lang') || '').toLowerCase()
              const pieces = [pdCodeText(el)]
              let j = i + 1
              while (j < kids.length) {
                const nxt = kids[j]
                if (nxt.nodeType === 3 && nxt.textContent.trim() === '') { j++; continue }
                if (nxt.nodeType === 1 && nxt.classList && nxt.classList.contains('t-code')) {
                  const l2 = (nxt.getAttribute('data-lang') || '').toLowerCase()
                  if (l2 && !lang) lang = l2
                  pieces.push(pdCodeText(nxt))
                  j++
                  continue
                }
                break
              }
              const text = pieces.map((p) => p.replace(/^[\n]+|[\n]+$/g, '')).join('\n')
              const fresh = pdCodeBuild(text, lang)
              host.insertBefore(fresh, el)
              for (let k = i; k < j; k++) {
                const n = kids[k]
                if (n.nodeType === 1 || (n.nodeType === 3 && !n.textContent.trim())) n.remove()
              }
              i = j
              pdCodeSchedule(fresh) // wake the highlighter on the upgraded block
            }
          }
        }
        // R4: the formatting toolbar disables while the caret lives inside a code
        // block (bold/underline/strike/lists/alignment have no meaning there and
        // execCommand would break the block's plain-text contract). The "<>" toggle
        // itself stays active (it is the block's own control; a click inside a block
        // is the S48l no-nest no-op).
        let pdTbInCode = false
        function pdSyncToolbarCode() {
          const sel = window.getSelection()
          const node = sel && sel.anchorNode ? (sel.anchorNode.nodeType === 3 ? sel.anchorNode.parentElement : sel.anchorNode) : null
          const inCode = !!(node && node.closest && node.closest('.t-code-pre'))
          if (inCode === pdTbInCode) return
          pdTbInCode = inCode
          document.querySelectorAll('.pd-tb [data-tb]').forEach((b) => {
            if (b.dataset.tb === 'code') return
            const form = b.closest('form')
            b.disabled = inCode && !!(form && node && form.contains(node))
          })
        }
        function pdResetToolbarCode() {
          pdTbInCode = false
          document.querySelectorAll('.pd-tb [data-tb]').forEach((b) => { if (b.dataset.tb !== 'code') b.disabled = false })
        }
        ctx.on('selectionchange', pdSyncToolbarCode)
        // typing inside a block → the debounced re-highlight
        ctx.on('input', () => {
          const host = pdCodeHost(window.getSelection()?.anchorNode)
          if (host) pdCodeSchedule(host)
        })
        // R4: paste inside a block = PLAIN TEXT ONLY — every incoming font/color/bold
        // is stripped, line breaks + indentation survive exactly (the S77 data-loss
        // lesson's final form: nothing but text ever enters the block).
        // NB: Chromium's execCommand('insertText') DROPS embedded '\n' (measured:
        // 'A\nB' → 'AB') — multi-line text is inserted LINE BY LINE with
        // insertLineBreak between (the undo stack survives, <br> round-trips to '\n'
        // in the converter).
        ctx.on('paste', (e) => {
          const host = pdCodeHost(window.getSelection()?.anchorNode)
          if (!host) return
          e.preventDefault()
          const text = (e.clipboardData || window.clipboardData)?.getData('text/plain') || ''
          if (!text) return
          let ok = false
          try {
            const lines = text.split('\n')
            for (let i = 0; i < lines.length; i++) {
              if (i > 0) document.execCommand('insertLineBreak')
              if (lines[i]) document.execCommand('insertText', false, lines[i])
            }
            ok = true
          } catch { ok = false }
          if (!ok) {
            const sel = window.getSelection()
            if (sel && sel.rangeCount) {
              const r = sel.getRangeAt(0)
              r.deleteContents()
              // white-space:pre renders raw '\n' text nodes as real line breaks
              const tn = document.createTextNode(text)
              r.insertNode(tn)
              r.setStartAfter(tn)
              r.collapse(true)
              sel.removeAllRanges()
              sel.addRange(r)
            }
          }
          pdCodeSchedule(host, true) // R5: re-run right after the paste
        })
        // R3: the copy button — plain text only (the hljs spans never ride along),
        // icon swaps to the check + the "Copied" tooltip for ~2s
        ctx.on('click', async (e) => {
          const btn = e.target.closest('[data-code-copy]')
          if (!btn) return
          e.preventDefault()
          const pre = btn.closest('.t-code-pre')
          const codeEl = pre ? pre.querySelector(':scope > code') : null
          const raw = codeEl ? pdCodeText(codeEl) : ''
          if (!raw) return
          let ok = false
          try { await navigator.clipboard.writeText(raw); ok = true } catch { ok = false }
          if (!ok) {
            try {
              const ta = document.createElement('textarea')
              ta.value = raw
              ta.setAttribute('readonly', '')
              ta.style.cssText = 'position:fixed;inset-inline-start:-9999px;opacity:0'
              document.body.appendChild(ta)
              ta.select()
              document.execCommand('copy')
              ta.remove()
              ok = true
            } catch { ok = false }
          }
          if (!ok) { window.hibana?.toast(_t('sparks.saveFailed', "Couldn't copy"), 'err'); return }
          btn.classList.add('copied')
          clearTimeout(btn._copyT)
          btn._copyT = setTimeout(() => { btn.classList.remove('copied') }, 2000)
        })
        // R5: the language dropdown — an explicit choice re-highlights immediately
        // ('' = Auto: the next paste/keystroke re-detects)
        ctx.on('change', (e) => {
          const selEl = e.target.closest('[data-code-lang]')
          if (!selEl) return
          const pre = selEl.closest('.t-code-pre')
          if (!pre) return
          pre.setAttribute('data-lang', selEl.value || '')
          pdCodeSchedule(pre, true)
        })

        // Enter adds the task — the field is a textarea only so long sentences stay
        // visible; plain Enter must behave like the old composer's input.
        // S48g: also submit on Enter from the Title input (single-line field).
        // S82 (owner: "click < > to write code, then you can't get OUT of the code
        // container to type normal words"): plain Enter inside the content editor
        // SUBMITTED the form — the natural escape from a code block killed the dialog
        // mid-thought. Enter now behaves contextually inside .pde-edit-area:
        //   · inside a <pre>/<code.t-code> block → newline (never submits); on an EMPTY
        //     last line → EXITS the block (caret lands in the paragraph after)
        //   · ArrowDown at the code block's end / ArrowUp at its start → hops out
        //   · anywhere else → legacy submit (the quick-capture contract, S48g)
        const pdCodeHost = (node) => {
          const el = node && node.nodeType === 3 ? node.parentElement : node
          if (!el || !(el instanceof Element)) return null
          const pre = el.closest('pre')
          if (pre) return pre
          const island = el.closest('code.t-code')
          return island || null
        }
        const pdCodeBlockAt = (sel, host) => {
          // sel.anchorNode + a text-offset probe decides "caret is on the block's
          // first/last line": ranges from the host's start/end to the caret carry the
          // text before/after it, which also powers the empty-last-line exit test.
          // S176: the GEOMETRY anchors on the CODE element — the pre also carries the
          // non-editable header bar (dropdown + copy button) whose own text would
          // pollute the before/after probes and break the first/last-line exit tests.
          const surface = (host.querySelector && host.querySelector(':scope > code')) || host
          if (!sel || !sel.rangeCount || !host) return { first: false, last: false, before: '', after: '' }
          try {
            const r = sel.getRangeAt(0)
            const fromStart = document.createRange()
            fromStart.selectNodeContents(surface)
            fromStart.setEnd(r.startContainer, r.startOffset)
            const fromEnd = document.createRange()
            fromEnd.selectNodeContents(surface)
            fromEnd.setStart(r.startContainer, r.startOffset)
            // a stray "\n" text node at the block edge counts as the same line
            const strip = (s) => s.replace(/\n/g, '')
            return {
              first: strip(fromStart.toString()) === '',
              last: strip(fromEnd.toString()) === '',
              before: fromStart.toString(),
              after: fromEnd.toString(),
            }
          } catch { return { first: false, last: false, before: '', after: '' } }
        }
        const pdPlaceCaretAfter = (block) => {
          // Land the caret in the paragraph AFTER the code block; create one when the
          // block is the last child (the only way to keep typing normal words).
          const ta = block.closest('.pde-edit-area')
          if (!ta) return
          let p = block.nextElementSibling
          if (!p || p.tagName === 'PRE' || (p.tagName === 'CODE' && p.classList.contains('t-code'))) {
            p = document.createElement('p')
            p.innerHTML = '<br>'
            block.after(p)
          }
          const r = document.createRange()
          r.selectNodeContents(p)
          r.collapse(false)
          const s = window.getSelection()
          s.removeAllRanges()
          s.addRange(r)
          savedRange = r.cloneRange()
        }
        const pdCaretAfterBreak = (r, host) => {
          // Is the character/node immediately BEFORE the caret a line break (a <br>,
          // a '\n' text tail, or pure whitespace)? Chromium's editing inserts <br>
          // for newlines in contenteditable code blocks (insertText '\n' included),
          // and <br> is INVISIBLE to Range.toString() — so the text-based empty-line
          // test alone never fires. This walk makes the "caret sits on an empty line"
          // check DOM-aware: text node → look at the chars before the offset; element
          // → the child before the offset; start-of-node → climb until a previous
          // sibling; host start → true (the first line, empty iff no text precedes).
          const c = r.startContainer
          if (c.nodeType === 3) {
            const before = c.textContent.slice(0, r.startOffset)
            return before.trim() === '' || before.endsWith('\n')
          }
          if (c.nodeType === 1 && r.startOffset > 0) {
            const kid = c.childNodes[r.startOffset - 1]
            if (kid) {
              if (kid.nodeName === 'BR') return true
              if (kid.nodeType === 3) return kid.textContent.trim() === '' || kid.textContent.endsWith('\n')
              return false
            }
          }
          let p = c.nodeType === 1 ? c : c.parentElement
          while (p && p !== host) {
            const sib = p.previousSibling
            if (sib) {
              if (sib.nodeName === 'BR') return true
              if (sib.nodeType === 3) return sib.textContent.trim() === '' || sib.textContent.endsWith('\n')
              return false
            }
            p = p.parentElement
          }
          return true // caret leads the block — the (empty) first line
        }
        const pdCodeKeydown = (e) => {
          const host = pdCodeHost(window.getSelection()?.anchorNode)
          if (!host) return false
          // S176 R4: Tab inserts a 2-space indentation (white-space:pre keeps both
          // spaces) instead of moving focus — the code-editor contract.
          if (e.key === 'Tab') {
            e.preventDefault()
            let ok = false
            try { ok = document.execCommand('insertText', false, '  ') } catch { ok = false }
            if (!ok) {
              const sel = window.getSelection()
              if (sel && sel.rangeCount) {
                const r = sel.getRangeAt(0)
                r.deleteContents()
                const tn = document.createTextNode('  ')
                r.insertNode(tn)
                r.setStartAfter(tn)
                r.collapse(true)
                sel.removeAllRanges()
                sel.addRange(r)
              }
            }
            pdCodeSchedule(host)
            return true
          }
          // S176: Backspace at the block's START must never eat the non-editable
          // header bar (Chromium deletes contenteditable=false islands when
          // backspacing into them). An EMPTY block dies outright (the user's intent);
          // a block with text just sits there — the bar is chrome, not content.
          if (e.key === 'Backspace') {
            const at = pdCodeBlockAt(window.getSelection(), host)
            if (at.first) {
              e.preventDefault()
              const codeEl = host.querySelector(':scope > code')
              const text = codeEl ? pdCodeText(codeEl) : pdCodeText(host)
              if (!text.trim()) {
                const next = host.nextElementSibling
                host.remove()
                if (next && next.tagName === 'P') {
                  const r = document.createRange()
                  r.selectNodeContents(next)
                  r.collapse(true)
                  const s = window.getSelection()
                  s.removeAllRanges()
                  s.addRange(r)
                  savedRange = r.cloneRange()
                }
              }
              return true
            }
          }
          if (e.key === 'Enter') {
            e.preventDefault() // NEVER submit from inside a code block
            const sel = window.getSelection()
            const at = pdCodeBlockAt(sel, host)
            // Enter on an EMPTY last line (or in a still-empty fresh block) = the
            // slack-style EXIT gesture; otherwise a plain newline. The empty-line
            // test is <br>-aware (Chromium renders code newlines as <br>, invisible
            // to Range.toString()).
            const onEmptyLastLine = at.last && pdCaretAfterBreak(sel.getRangeAt(0), host)
            if (onEmptyLastLine) pdPlaceCaretAfter(host)
            else document.execCommand('insertLineBreak')
            return true
          }
          if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
            const at = pdCodeBlockAt(window.getSelection(), host)
            if ((e.key === 'ArrowDown' && at.last) || (e.key === 'ArrowUp' && at.first)) {
              e.preventDefault()
              if (e.key === 'ArrowDown') pdPlaceCaretAfter(host)
              else {
                // hop BEFORE the block: into the previous paragraph, or just focus
                // the editor start when the block leads the content
                const prev = host.previousElementSibling
                if (prev) {
                  const r = document.createRange()
                  r.selectNodeContents(prev)
                  r.collapse(false)
                  const s = window.getSelection()
                  s.removeAllRanges()
                  s.addRange(r)
                  savedRange = r.cloneRange()
                }
              }
            }
            return true
          }
          return false
        }
        ctx.on('keydown', (e) => {
          const id = e.target?.id
          if (id !== 'pd-taskadd-textarea' && id !== 'pd-taskadd-title-input' && id !== 'pde-input') return
          // S82: code-block navigation first — inside a block, Enter/arrows are the
          // block's (incl. the escape gestures); the submit contract only applies to
          // plain-text zones.
          if (pdCodeKeydown(e)) return
          if (e.key === 'Enter' && !e.shiftKey && id !== 'pde-input') {
            e.preventDefault()
            document.getElementById('pd-taskadd-form')?.requestSubmit()
          }
        })

        // --- Session 23 (user request): composer formatting toolbar (Code / Bold / Bullet) ---
        // ONE delegated handler serves BOTH composers: the server-rendered add dialog
        // (re-rendered on every htmx swap of #project-body) and the JS-built inline edit
        // dialog. S48f (owner: "the text editor is not actually working — Bold adds **
        // stars instead of bolding"): converted the #pde-input from a plain <textarea>
        // (which can ONLY show raw markdown markers) to a contenteditable WYSIWYG editor.
        // The toolbar buttons now use document.execCommand('bold'/'underline'/etc) so the
        // formatting appears VISUALLY in the editor as the user clicks. STORAGE stays
        // markdown (backward compatible): pdeHtmlToMd converts the contenteditable's HTML
        // → markdown on save; renderTitle converts markdown → HTML on load. The renderer
        // (chip-render.js + detail-helpers.ts) is UNCHANGED.
        // S49: the converter BODY moved to chip-render.js as HibanaChips.htmlToMd (its
        // md→HTML inverse renderTitle already lives there — one shared module now owns
        // both directions of the WYSIWYG round-trip). Local alias keeps every call site
        // and the closure scope untouched; chip-render.js loads before this file.
        // It walks the contenteditable's DOM + converts execCommand's browser-dependent
        // output (Chrome: <b>/<u>/<s>; others: <strong>/<span style>) back to the
        // markdown syntax the renderer + DB expect.
        const pdeHtmlToMd = (html) => window.HibanaChips.htmlToMd(html)
        // pdApplyTb: the toolbar button handler. Uses document.execCommand for WYSIWYG
        // formatting (bold/underline/strike/lists/alignment). For code blocks, execCommand
        // doesn't have a "code" command — we manually wrap the selection in a <pre><code>
        // block. The `ta` param is the contenteditable element (was a textarea).
        // S48l (owner: "bold and underline don't work, but strikethrough does"):
        // ROOT CAUSE — when the user clicks a toolbar button, the button steals focus
        // from the contenteditable → the selection (caret position) is LOST. execCommand
        // then runs on no selection → nothing happens. Fix: prevent the mousedown on
        // toolbar buttons from stealing focus (e.preventDefault), so the contenteditable
        // keeps its selection. Also save/restore the selection as a belt-and-suspenders.
        let savedRange = null
        // Listen for mousedown on toolbar buttons + prevent focus theft
        ctx.on('mousedown', (e) => {
          if (e.target.closest('.pd-tb-btn')) {
            e.preventDefault() // prevent the button from stealing focus from the contenteditable
          }
        })
        const pdApplyTb = (ta, kind) => {
          if (!ta) return
          ta.focus()
          // Restore the saved selection (in case focus was lost before ta.focus())
          if (savedRange && ta.contains(savedRange.commonAncestorContainer)) {
            const sel = window.getSelection()
            sel.removeAllRanges()
            sel.addRange(savedRange.cloneRange())
          }
          // execCommand-based formatting (WYSIWYG — the styling appears visually)
          const cmdMap = {
            'bold': 'bold',
            'underline': 'underline',
            'strikethrough': 'strikeThrough',
            'list': 'insertUnorderedList',
            'ordered-list': 'insertOrderedList',
            'align-left': 'justifyLeft',
            'align-center': 'justifyCenter',
            'align-right': 'justifyRight',
            'align-justify': 'justifyFull',
          }
          if (cmdMap[kind]) {
            document.execCommand(cmdMap[kind], false, null)
            // Save the selection after the command (for the next toolbar action)
            const sel = window.getSelection()
            if (sel.rangeCount > 0 && ta.contains(sel.anchorNode)) {
              savedRange = sel.getRangeAt(0).cloneRange()
            }
            return
          }
          // Code block: S176 — ONE <pre class="t-code-pre"> container (the dark panel)
          // wrapping the non-editable header bar (language dropdown + copy button) and
          // the editable <code class="t-code">. The trailing <p><br> stays the cursor's
          // escape hatch (the S48l lesson).
          if (kind === 'code') {
            const sel = window.getSelection()
            // S48l: check if already inside a <pre> — don't nest code blocks
            const anchor = sel.anchorNode
            if (anchor) {
              const el = anchor.nodeType === 3 ? anchor.parentElement : anchor
              if (el && (el.closest('pre') || el.closest('code.t-code'))) {
                return // already inside a code block — don't nest
              }
            }
            const range = sel && sel.rangeCount > 0 ? sel.getRangeAt(0) : null
            const text = range ? range.toString() : ''
            // S48l: use insertHTML instead of insertNode — it handles block-level
            // insertion more gracefully + the trailing <p> gives the cursor a place
            // to escape to after the code block (was: insertNode created a mess + the
            // cursor got stuck inside the <pre> → clicking Code again nested boxes).
            const html = pdCodeBlockHtml(String(text || ''), '') + '<p><br></p>'
            document.execCommand('insertHTML', false, html)
            // Place caret inside the code element (collapse to the END — after any
            // selection text that rode along) + wake the highlight pipeline
            setTimeout(() => {
              const pres = ta.querySelectorAll('pre.t-code-pre')
              const pre = pres[pres.length - 1]
              if (!pre) return
              const codeEl = pre.querySelector(':scope > code')
              if (codeEl) {
                const r = document.createRange()
                r.selectNodeContents(codeEl)
                r.collapse(false)
                const s = window.getSelection()
                s.removeAllRanges()
                s.addRange(r)
                savedRange = r.cloneRange()
              }
              pdCodeSchedule(pre) // empty block → no-op paint; hljs warms up on first text
            }, 0)
          }
        }
        ctx.on('click', (e) => {
          const btn = e.target.closest('[data-tb]')
          if (!btn) return
          e.preventDefault()
          const form = btn.closest('form')
          pdApplyTb(form ? form.querySelector('[contenteditable], #pde-input') : null, btn.dataset.tb)
        })

        // --- ⋯ hover menu on .pd-task items (Edit + Delete) — user request 2026-09 ----
        // Injects a 3-dot menu into each .pd-task card. Edit navigates to board.html (the
        // existing task editor); Delete calls DELETE /api/devtasks/:id + removes the card
        // with an Undo toast. Also marks .pd-task-title with [data-magic] so the magic wand
        // can polish/translate it. Re-runs on every htmx swap (cards are re-rendered).
        // S151: the delete flow is ONE function shared by the card's ⋯ menu and the
        // detail slide-over's Delete action (was inline in the menu wiring — two
        // implementations waiting to drift). Optimistic removal + count decrement +
        // the undo toast (full raw string) + the DELETE fetch + the same-beat repaint.
        function pdDeleteTaskFlow(card) {
          const tid = card.dataset.pdTask
          if (!tid) return
          const status = card.dataset.pdStatus || 'idea'
          // S149: the undo toast restores the FULL raw string (title + \n +
          // content) — the old textContent read only the first line, so an undone
          // task came back with its content silently dropped.
          const titleEl = card.querySelector('.pd-task-title')
          const titleText = (titleEl && titleEl.getAttribute('data-raw-title')) || (titleEl ? titleEl.textContent : '') || ''
          // Optimistic removal
          card.remove()
          // Decrement the column count
          const countEl = document.querySelector('[data-pd-count="' + status + '"]')
          if (countEl) {
            const n = Math.max(0, Number(countEl.dataset.n || '0') - 1)
            countEl.dataset.n = String(n)
            countEl.textContent = pdDig(n)
          }
          window.hibana?.toast(_t('db.taskDeleted', 'Task deleted'), 'info', 6000, [{
            label: _t('common.undo', 'Undo'),
            onClick: () => {
              fetch('/api/projects/' + id + '/devtasks', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ title: titleText, status: status }),
              }).then((r) => { if (r.ok) pdRepaintColumns([status]) }).catch(() => {}) // S149: the restore repaints — no reload
            },
          }])
          fetch('/api/devtasks/' + tid, { method: 'DELETE' })
            .then((r) => {
              if (!r.ok) return
              window.__hibanaProjectResumeTouch?.() // S105: a delete IS an interaction
              pdRepaintColumns([status]) // S149: a hidden item surfaces in the same beat
            })
            .catch(() => window.hibana?.toast(_t('notes.deleteFailed', "Couldn't delete"), 'err'))
        }
        function injectPdTaskMenus() {
          // Target .pd-task-wrap (the wrapper OUTSIDE the <a>) so menu clicks don't
          // bubble into the <a>'s navigation. Falls back to .pd-task for back-compat.
          const tasks = document.querySelectorAll('.pd-task-wrap:not([data-menu-ok]), .pd-task:not([data-menu-ok])')
          tasks.forEach((task) => {
            const tid = task.dataset.pdTask
            if (!tid) return
            // Mark the title for the magic wand (polish/translate). Session 22: the
            // 3-line line-clamp + ::after data-more hint is GONE — replaced by the
            // 150-char hidden-rest split (rendered server-side / by the client
            // renderers) + the [data-task-read-more] button; the delegated handler
            // above toggles it.
            const title = task.querySelector('.pd-task-title')
            if (title) {
              title.setAttribute('data-magic', '')
              title.setAttribute('data-magic-save', '/api/devtasks/' + tid)
              title.setAttribute('data-magic-field', 'title')
            }
            // Inject the ⋯ menu (spark-menu pattern, same as sparks/projects pages)
            const menu = document.createElement('div')
            menu.className = 'spark-menu pd-task-menu'
            menu.innerHTML =
              '<button type="button" data-menu-open aria-haspopup="true" aria-label="' + _t('sparks.more', 'More actions') + '">' +
                '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="5" cy="12" r="1.7" fill="currentColor"/><circle cx="12" cy="12" r="1.7" fill="currentColor"/><circle cx="19" cy="12" r="1.7" fill="currentColor"/></svg>' +
              '</button>' +
              '<div class="spark-menu-pop" hidden>' +
                '<button type="button" data-pd-task-edit="' + tid + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/></svg><span>' + _t('common.edit', 'Edit') + '</span></button>' +
                '<button type="button" data-pd-task-copy="' + tid + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg><span>' + _t('common.copy', 'Copy') + '</span></button>' +
                '<button type="button" class="danger" data-pd-task-delete="' + tid + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 6h18"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg><span>' + _t('common.delete', 'Delete') + '</span></button>' +
              '</div>'
            // S146: the menu lives INSIDE the .pd-task card (the board's S136 recipe) —
            // it used to be a WRAP child, which (a) anchored it ON the S144 priority
            // banner (owner: "the ... setting button is hidden behind the label of
            // priority"), (b) escaped .pd-task:hover so the hover-reveal never fired
            // (the ⋯ was permanently invisible on this page), and (c) dodged
            // closePdTaskMenus' '.pd-task .spark-menu-pop' selector (Escape/outside
            // click couldn't close it). The quicknotes.css S146 rule makes the CARD the
            // positioning anchor: the ⋯ docks at the card's top-right, one banner lower
            // — the owner's sketched placement. The wrap keeps data-menu-ok as the
            // idempotency mark; the card's click handler already skips .spark-menu, so
            // menu clicks never open the editor.
            const menuHost = task.querySelector('.pd-task') || task
            menuHost.appendChild(menu)
            task.setAttribute('data-menu-ok', '')
            // Direct click handlers on the menu buttons — preventDefault stops the parent <a>
            // from navigating. Document-level delegation was too late (the <a> navigated first).
            const openBtn = menu.querySelector('[data-menu-open]')
            openBtn.addEventListener('click', (ev) => {
              ev.preventDefault()
              ev.stopPropagation()
              const pop = menu.querySelector('.spark-menu-pop')
              if (!pop) return
              const willOpen = pop.hidden
              closePdTaskMenus()
              pop.hidden = !willOpen
              if (willOpen) openBtn.setAttribute('data-open', '')
              else openBtn.removeAttribute('data-open')
            })
            // S48p: copy full content (title + content from data-raw-title) to clipboard
            menu.querySelector('[data-pd-task-copy]').addEventListener('click', (ev) => {
              ev.preventDefault()
              ev.stopPropagation()
              closePdTaskMenus()
              const titleEl = task.querySelector('.pd-task-title')
              const rawTitle = titleEl ? titleEl.getAttribute('data-raw-title') : null
              const text = rawTitle || (titleEl ? titleEl.textContent : '')
              navigator.clipboard.writeText(text).then(() => {
                window.hibana?.toast(_t('common.copied', 'Copied to clipboard'))
              }).catch(() => {
                window.hibana?.toast(_t('sparks.saveFailed', "Couldn't copy"), 'err')
              })
            })
            menu.querySelector('[data-pd-task-edit]').addEventListener('click', (ev) => {
              ev.preventDefault()
              ev.stopPropagation()
              closePdTaskMenus()
              openPdTaskEditor(tid, task)
            })
            menu.querySelector('[data-pd-task-delete]').addEventListener('click', (ev) => {
              ev.preventDefault()
              ev.stopPropagation()
              closePdTaskMenus()
              pdDeleteTaskFlow(task) // S151: one shared delete flow (the slide-over uses it too)
            })
          })
        }
        function closePdTaskMenus() {
          document.querySelectorAll('.pd-task .spark-menu-pop:not([hidden])').forEach((pop) => {
            pop.hidden = true
            const btn = pop.parentElement && pop.parentElement.querySelector('[data-menu-open]')
            if (btn) btn.removeAttribute('data-open')
          })
        }
        // Outside click → close (kept as document-level for outside-click only)
        document.addEventListener('keydown', (e) => { if (e.key === 'Escape') closePdTaskMenus() })
        for (const evt of ['htmx:afterSwap', 'afterSwap', 'htmx:load', 'load']) {
          document.addEventListener(evt, injectPdTaskMenus)
        }
        if (document.readyState !== 'loading') injectPdTaskMenus()

        // --- S149 (owner): the task DETAIL slide-over — click a card and a panel
        // slides in from the INLINE END (right on LTR, LEFT on RTL — logical props +
        // the one [dir='rtl'] transform flip) showing the FULL title + full content.
        // ZERO fetch: data-raw-title on the card's title element carries the full raw
        // string (title + '\n' + content — the S48g split), so the panel renders from
        // the DOM the instant it opens; HibanaChips.renderTitle renders both blocks
        // exactly like the card/editor do (fences, bold, lists). READ-ONLY by
        // contract — editing stays behind the ⋯ → Edit (the owner's split: the card
        // click is the VIEW, the menu is the EDIT).
        let pdDetailRoot = null
        let pdDetailLastFocus = null
        // S151: the panel's own actions ride the CURRENT wrap (Edit/Delete need the
        // task id + the live card element; Copy needs the raw title+content string).
        let pdDetailCurrentWrap = null
        let pdDetailCurrentRaw = ''
        const PD_DETAIL_STATUS = {
          idea: ['db.st.idea', 'New Ideas'],
          planned: ['db.st.planned', 'Plans'],
          in_progress: ['db.st.inprog', 'In Progress'],
          done: ['db.st.done', 'Implemented'],
          bug: ['db.st.bug', 'Problems'],
        }
        function closePdTaskDetail() {
          if (!pdDetailRoot || !pdDetailRoot.classList.contains('open')) return
          pdDetailRoot.classList.remove('open')
          document.body.classList.remove('pd-detail-lock')
          const pop = pdDetailRoot.querySelector('.pd-detail-menu .spark-menu-pop')
          if (pop) pop.hidden = true
          if (pdDetailLastFocus && document.contains(pdDetailLastFocus) && pdDetailLastFocus.focus) pdDetailLastFocus.focus()
          pdDetailLastFocus = null
        }
        function openPdTaskDetail(wrap) {
          const titleEl = wrap.querySelector('.pd-task-title')
          const raw = (titleEl && titleEl.getAttribute('data-raw-title')) || (titleEl ? titleEl.textContent : '') || ''
          const nl = raw.indexOf('\n')
          const head = nl >= 0 ? raw.slice(0, nl) : raw
          const content = nl >= 0 ? raw.slice(nl + 1).replace(/^\n+/, '').trim() : ''
          pdDetailCurrentWrap = wrap
          pdDetailCurrentRaw = raw
          const prio = wrap.dataset.pdPriority || 'medium'
          const status = wrap.dataset.pdStatus || 'planned'
          const created = wrap.dataset.pdCreated || ''
          let tags = []
          try { tags = JSON.parse(wrap.dataset.pdTags || '[]') } catch { tags = [] }
          if (!pdDetailRoot) {
            pdDetailRoot = document.createElement('div')
            pdDetailRoot.id = 'pd-detail-root'
            pdDetailRoot.innerHTML =
              '<div class="pd-detail-scrim" data-pd-detail-close></div>' +
              '<aside class="pd-detail" role="dialog" aria-modal="true" aria-labelledby="pd-detail-title-el">' +
                '<div class="pd-detail-head">' +
                  '<span class="pd-detail-prio" data-pd-detail-prio></span>' +
                  '<span class="pd-detail-status" data-pd-detail-status></span>' +
                  // S151 (owner): the slide-over carries its own actions — an INSTANT
                  // copy button (title + content → clipboard, one tap) and the ⋯ menu
                  // (Edit / Delete) so the read view needs no detour back to the card.
                  '<div class="pd-detail-actions">' +
                    '<button type="button" class="ghost icon-btn" data-pd-detail-copy aria-label="' + pdEsc(_t('common.copy', 'Copy')) + '" title="' + pdEsc(_t('common.copy', 'Copy')) + '">' +
                      '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>' +
                    '</button>' +
                    '<div class="spark-menu pd-detail-menu">' +
                      '<button type="button" data-menu-open aria-haspopup="true" aria-label="' + pdEsc(_t('sparks.more', 'More actions')) + '">' +
                        '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="5" cy="12" r="1.7" fill="currentColor"/><circle cx="12" cy="12" r="1.7" fill="currentColor"/><circle cx="19" cy="12" r="1.7" fill="currentColor"/></svg>' +
                      '</button>' +
                      '<div class="spark-menu-pop" hidden>' +
                        '<button type="button" data-pd-detail-edit><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/></svg><span>' + _t('common.edit', 'Edit') + '</span></button>' +
                        '<button type="button" class="danger" data-pd-detail-delete><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 6h18"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg><span>' + _t('common.delete', 'Delete') + '</span></button>' +
                      '</div>' +
                    '</div>' +
                  '</div>' +
                  '<button type="button" class="ghost icon-btn pd-detail-x" data-pd-detail-close aria-label="' + pdEsc(_t('common.close', 'Close')) + '">' +
                    '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18"/></svg>' +
                  '</button>' +
                '</div>' +
                '<div class="pd-detail-body">' +
                  // S152 (block 6): the task's category chip rides the slide-over too
                  // — recognition at a glance without opening anything.
                  '<span class="cat-chip pd-detail-cat" data-pd-detail-cat hidden dir="auto"></span>' +
                  '<h2 class="pd-detail-title" id="pd-detail-title-el" data-pd-detail-title dir="auto"></h2>' +
                  '<div class="pd-detail-content" data-pd-detail-content dir="auto" hidden></div>' +
                '</div>' +
                '<div class="pd-detail-meta" data-pd-detail-meta></div>' +
              '</aside>'
            document.body.appendChild(pdDetailRoot)
            pdDetailRoot.addEventListener('click', (ev) => {
              if (ev.target.closest('[data-pd-detail-close]')) { ev.preventDefault(); closePdTaskDetail(); return }
              // S151: the panel's own action wiring (copy / ⋯ toggle / Edit / Delete)
              const copyBtn = ev.target.closest('[data-pd-detail-copy]')
              if (copyBtn) {
                ev.preventDefault()
                navigator.clipboard.writeText(pdDetailCurrentRaw || '').then(() => {
                  window.hibana?.toast(_t('common.copied', 'Copied to clipboard'))
                }).catch(() => {
                  window.hibana?.toast(_t('sparks.saveFailed', "Couldn't copy"), 'err')
                })
                return
              }
              if (ev.target.closest('[data-menu-open]')) {
                ev.preventDefault()
                ev.stopPropagation()
                const menu = ev.target.closest('.spark-menu')
                const pop = menu && menu.querySelector('.spark-menu-pop')
                if (!pop) return
                const willOpen = pop.hidden
                if (!willOpen) pop.hidden = true
                else {
                  pop.hidden = false
                  const b = menu.querySelector('[data-menu-open]')
                  if (b) b.setAttribute('data-open', '')
                }
                return
              }
              if (ev.target.closest('[data-pd-detail-edit]')) {
                ev.preventDefault()
                const wrap = pdDetailCurrentWrap
                const tid = wrap && wrap.dataset.pdTask
                closePdTaskDetail()
                if (tid && wrap && document.contains(wrap)) openPdTaskEditor(tid, wrap)
                return
              }
              if (ev.target.closest('[data-pd-detail-delete]')) {
                ev.preventDefault()
                const wrap = pdDetailCurrentWrap
                closePdTaskDetail()
                if (wrap && document.contains(wrap)) pdDeleteTaskFlow(wrap)
                return
              }
              // a click anywhere else in the panel closes the ⋯ pop (outside-click rule)
              if (!ev.target.closest('.pd-detail-menu')) {
                const pop = pdDetailRoot.querySelector('.pd-detail-menu .spark-menu-pop')
                if (pop && !pop.hidden) pop.hidden = true
              }
            })
            document.addEventListener('keydown', (ev) => {
              if (ev.key !== 'Escape' || !pdDetailRoot.classList.contains('open')) return
              // Escape closes the ⋯ pop FIRST (one layer per press, like the cards)
              const pop = pdDetailRoot.querySelector('.pd-detail-menu .spark-menu-pop')
              if (pop && !pop.hidden) { ev.preventDefault(); pop.hidden = true; return }
              ev.preventDefault()
              closePdTaskDetail()
            })
          }
          const chips = window.HibanaChips
          // S152: the slide-over's category chip — from the wrap's dataset (the client
          // builders) or the card's own server-rendered chip (unknown rows resolve
          // from it so a disabled-later category still reads correctly).
          const catEl = pdDetailRoot.querySelector('[data-pd-detail-cat]')
          if (catEl) {
            const catId = wrap.dataset.pdCat || ''
            let cRow = catId ? pdCatRow(catId) : null
            if (!cRow && catId) {
              const chipEl = wrap.querySelector('.pd-task-body > .cat-chip')
              if (chipEl) {
                const cs = getComputedStyle(chipEl)
                cRow = { id: catId, name: chipEl.textContent || '', color_fill: cs.backgroundColor, color_text: cs.color }
              }
            }
            if (cRow) {
              catEl.hidden = false
              catEl.textContent = cRow.name
              catEl.style.background = cRow.color_fill
              catEl.style.color = cRow.color_text
            } else {
              catEl.hidden = true
              catEl.textContent = ''
            }
          }
          const prioEl = pdDetailRoot.querySelector('[data-pd-detail-prio]')
          prioEl.className = 'pd-detail-prio prio-' + prio
          prioEl.textContent = chips.prioLabel(prio, pdLang())
          const statusEl = pdDetailRoot.querySelector('[data-pd-detail-status]')
          const stPair = PD_DETAIL_STATUS[status] || PD_DETAIL_STATUS.planned
          statusEl.textContent = _t(stPair[0], stPair[1])
          pdDetailRoot.querySelector('[data-pd-detail-title]').innerHTML = chips.renderTitle(head)
          const contentEl = pdDetailRoot.querySelector('[data-pd-detail-content]')
          if (content) { contentEl.hidden = false; contentEl.innerHTML = chips.renderTitle(content) }
          else contentEl.hidden = true
          const meta = pdDetailRoot.querySelector('[data-pd-detail-meta]')
          const dateTxt = created ? chips.metaLine(created, status === 'done', pdLang()) : ''
          meta.innerHTML =
            (dateTxt ? '<span class="pd-detail-date">' + pdEsc(dateTxt) + '</span>' : '') +
            tags.map((tg) => '<span class="pd-tag"><i class="pd-tag-dot" style="background:' + pdEsc(tg.color || '#8AB8F0') + '"></i>' + pdEsc(tg.name) + '</span>').join('')
          meta.hidden = !dateTxt && !tags.length
          pdDetailLastFocus = document.activeElement
          pdDetailRoot.classList.add('open')
          document.body.classList.add('pd-detail-lock')
          const x = pdDetailRoot.querySelector('.pd-detail-x')
          if (x) x.focus()
        }

        // --- Inline task editor modal (user request 2026-09) — no navigation, opens in-place ---
        // The Edit button on .pd-task cards opens this modal directly (no board.html redirect).
        // Fetches the task's current data via GET /api/projects/:id/devtasks (filtered by id),
        // then PATCHes /api/devtasks/:id on save. Fields: title, status, priority.
        // The card's data-pd-status + the title text are the initial values (no fetch needed
        // for those); priority isn't on the card, so we default to 'medium' if unknown.
        let pdTaskEditDlg = null
        let pdeCatPicker = null // S152: the editor's category picker (wired once)
        function openPdTaskEditor(tid, cardEl) {
          if (!pdTaskEditDlg) {
            pdTaskEditDlg = document.createElement('dialog')
            pdTaskEditDlg.id = 'pd-task-edit-modal'
            // Session 22 (user request): the big-editor recipe (78rem, was the 26rem
            // dialog.dialog cap) — the edit dialog now matches the add composer.
            pdTaskEditDlg.className = 'dialog pd-taskedit-modal'
            pdTaskEditDlg.innerHTML =
              '<form class="modal" id="pde-form" novalidate>' +
                '<div class="row spread pde-head"><h3 id="pde-title">' + _t(tid ? 'db.editTask' : 'pde.title', tid ? 'Edit task' : 'Create a new task') + '</h3>' +
                '<div class="row" style="gap:.25rem">' +
                  '<button type="button" class="ghost icon-btn" id="pde-fullscreen" aria-label="' + _t('pde.fullscreen', 'Full-screen writing') + '" title="' + _t('pde.fullscreen', 'Full-screen writing') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 4h6M4 4v6M14 4h6M20 4v6M4 20v-6M4 20h6M20 20h-6M20 20v-6"/></svg></button>' +
                  '<button type="button" class="ghost icon-btn" id="pde-close" aria-label="' + _t('common.close', 'Close') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18"/></svg></button>' +
                '</div></div>' +
                // S89 (owner item: the task modal's scroll fix): ONE scroll region
                // between the sticky header and the sticky footer — the toolbar,
                // fields, screenshots and error live in .pd-modal-body
                // (overflow-y auto); header (title/fullscreen/✕) + footer
                // (Delete/Cancel/Save) never scroll away. The form is an
                // overflow:hidden flex column capped at the dialog's height.
                '<div class="pd-modal-body">' +
                '<div class="pd-tb" role="toolbar" aria-label="' + _t('pd.fmtToolbar', 'Formatting') + '">' +
                  // Format group: Bold, Underline, Strikethrough
                  '<button type="button" class="pd-tb-btn" data-tb="bold" title="' + _t('pd.fmtBold', 'Bold') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M7 5h6a3.5 3.5 0 1 1 0 7H7zM7 12h7a3.5 3.5 0 1 1 0 7H7z"/></svg></button>' +
                  '<button type="button" class="pd-tb-btn" data-tb="underline" title="' + _t('pd.fmtUnderline', 'Underline') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M7 4v5a5 5 0 0 0 10 0V4"/><path d="M5 19h14"/></svg></button>' +
                  '<button type="button" class="pd-tb-btn" data-tb="strikethrough" title="' + _t('pd.fmtStrike', 'Strikethrough') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12h14"/><path d="M16 8a4 4 0 0 0-4-2c-2 0-3.5 1-3.5 2.5M8 16a4 4 0 0 0 4 2c2 0 3.5-1 3.5-2.5"/></svg></button>' +
                  '<span class="pd-tb-sep" aria-hidden="true"></span>' +
                  // List group: Bullet list, Ordered list
                  '<button type="button" class="pd-tb-btn" data-tb="list" title="' + _t('pd.fmtList', 'Bullet list') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M9 6h12M9 12h12M9 18h12"/><circle cx="4.5" cy="6" r="1.3" fill="currentColor"/><circle cx="4.5" cy="12" r="1.3" fill="currentColor"/><circle cx="4.5" cy="18" r="1.3" fill="currentColor"/></svg></button>' +
                  '<button type="button" class="pd-tb-btn" data-tb="ordered-list" title="' + _t('pd.fmtOrderedList', 'Numbered list') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M9 6h12M9 12h12M9 18h12"/><path d="M3 5h.01M4 4.5v4M3.5 16h1a1 1 0 0 0 0-2h-.5a1 1 0 0 1 0-2H5" stroke-width="1.5" stroke-linecap="round"/></svg></button>' +
                  '<span class="pd-tb-sep" aria-hidden="true"></span>' +
                  // Alignment group
                  '<button type="button" class="pd-tb-btn" data-tb="align-left" title="' + _t('pd.fmtAlignLeft', 'Align left') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 6h16M4 10h10M4 14h16M4 18h10"/></svg></button>' +
                  '<button type="button" class="pd-tb-btn" data-tb="align-center" title="' + _t('pd.fmtAlignCenter', 'Align center') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 6h16M6 10h12M6 14h12M4 18h16"/></svg></button>' +
                  '<button type="button" class="pd-tb-btn" data-tb="align-right" title="' + _t('pd.fmtAlignRight', 'Align right') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 6h16M10 10h10M4 14h16M10 18h10"/></svg></button>' +
                  '<button type="button" class="pd-tb-btn" data-tb="align-justify" title="' + _t('pd.fmtAlignJustify', 'Justify') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 6h16M4 10h16M4 14h16M4 18h16"/></svg></button>' +
                  '<span class="pd-tb-sep" aria-hidden="true"></span>' +
                  // Code block
                  '<button type="button" class="pd-tb-btn" data-tb="code" title="' + _t('pd.fmtCode', 'Code block') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m8 6-6 6 6 6M16 6l6 6-6 6"/></svg></button>' +
                '</div>' +
                // S48g (owner: "Add Title field for add a new task — e.g. Title: UI/UX Tweaks;
                //   full content written in the current content field"): a separate short
                //   Title input above the contenteditable. Stored as title + '\n' + content
                //   in the single DB title column (no migration needed — backward
                //   compatible: existing tasks with no \n split load the first line as
                //   the title, the rest as content).
                '<label>' + _t('db.title', 'Title') + ' <input type="text" id="pde-title-input" class="pde-title-field" dir="auto" data-magic="" placeholder="' + _t('pd.titlePh', 'e.g. UI/UX Tweaks') + '"></label>' +
                '<div class="pde-field"><span class="pde-field-label">' + _t('pd.content', 'Content') + '</span><div id="pde-input" contenteditable="true" role="textbox" aria-multiline="true" aria-label="' + _t('pd.content', 'Content') + '" dir="' + (pdLang() === 'fa' ? 'rtl' : 'auto') + '" class="pde-edit-area" data-magic="" data-placeholder="' + _t('pd.writeHere', 'Write here…') + '"></div></div>' +
                '<div class="row" style="gap:1rem;margin-top:.4rem">' +
                  '<label style="flex:1">' + _t('db.status', 'Status') + ' <select id="pde-status">' +
                    [['idea','db.st.idea'],['planned','db.st.planned'],['in_progress','db.st.inprog'],['done','db.st.done'],['bug','db.st.bug']].map(function(pair){return '<option value="'+pair[0]+'">'+_t(pair[1], pair[0])+'</option>'}).join('') +
                  '</select></label>' +
                  // S46.7 (owner: "remove the preview chip from defining task"): the
                  // .pd-prio-chip live-color preview is GONE — the select alone is the
                  // priority signal (the chip was redundant + crowded the row).
                  '<label style="flex:1">' + _t('db.priority', 'Priority') + ' <select id="pde-priority" class="pd-prio-select">' +
                    [['urgent','pd.pr.urgent','Urgent'],['high','pd.pr.high','High Priority'],['medium','pd.pr.medium','Medium Priority'],['low','pd.pr.low','Low Priority']].map(function(trio){return '<option value="'+trio[0]+'" class="prio-'+trio[0]+'">'+_t(trio[1], trio[2])+'</option>'}).join('') +
                  '</select></label>' +
                '</div>' +
                '<label class="pd-opt" style="margin-top:.5rem">' + _t('pd.labels', 'Labels') +
                  ' <input id="pde-tags" dir="' + (pdLang() === 'fa' ? 'rtl' : 'auto') + '" autocomplete="off" maxlength="480" placeholder="' + _t('pd.labelsPh', 'e.g. UI/UX, Security') + '" aria-label="' + _t('pd.labels', 'Labels') + '" />' +
                  '<span class="muted small">' + _t('pd.labelsHint', 'Comma-separated — a chip per label') + '</span>' +
                '</label>' +
                // S152 (block 3): the editor carries the SAME single-select category
                // picker as the composer — one wired implementation (pdWireCatPicker).
                '<div class="pd-opt pd-cat-field" id="pde-cat-field">' +
                  '<span class="pde-field-label">' + _t('cat.field', 'Category') + '</span>' +
                  '<span class="pd-cat-row"><input id="pde-cat" dir="' + (pdLang() === 'fa' ? 'rtl' : 'auto') + '" autocomplete="off" maxlength="80" role="combobox" aria-expanded="false" aria-controls="pde-cat-pop" aria-autocomplete="list" placeholder="' + _t('cat.ph', 'None — type to pick or create') + '">' +
                  '<button type="button" class="ghost small pd-cat-clear" id="pde-cat-clear" hidden aria-label="' + _t('cat.clear', 'Clear category') + '">✕</button></span>' +
                  '<div class="pd-cat-pop" id="pde-cat-pop" hidden></div>' +
                  '<input type="hidden" id="pde-cat-id" value="" />' +
                '</div>' +
                // S46.2 (owner: "add ability to upload a screenshot directly in this page,
                // and ability to see previously uploaded and attached screenshots"):
                // a screenshot row on the task editor — upload + pin to THIS task (reuses
                // the 0054 screenshots.task_id link) + a "view pinned" button that opens
                // S46.4 (owner: "Screenshot gallery must be visible on same page, not
                // hidden behind a button — like the wireframe, with thumbnails"). The
                // editor now shows pinned shots INLINE (a thumbnail grid with zoom /
                // edit-note / delete), not behind the «تصاویر سنجاق‌شده» button. The
                // upload button stays; S67 replaced the old bare «در حال اپلود تصویر ...»
                // text indicator with the SAME live progress strip as every other
                // surface (per-file rows: size + bar + % + cancel ✕).
                '<div class="pd-taskadd-shots" style="margin-top:.5rem">' +
                  '<input type="file" id="pde-shots" accept=".pdf,.csv,.xlsx,.docx,.md,.txt,image/png,image/jpeg,image/webp,image/gif,video/webm" multiple hidden>' +
                  '<div class="row" style="gap:.5rem;align-items:center">' +
                    '<button type="button" class="ghost" id="pde-shots-add" onclick="document.getElementById(\'pde-shots\').click()" title="' + _t('pde.shotsAttachTitle', 'Upload a file — images, video (webm), PDF, Excel, Word, Markdown, text — pinned to this item') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M21.2 11.2 12.6 19.8a5.4 5.4 0 0 1-7.6-7.6l8.5-8.5a3.6 3.6 0 0 1 5.1 5.1l-8.5 8.5a1.8 1.8 0 0 1-2.5-2.5l7.8-7.8"/></svg> ' + _t('pde.shotsAttach', 'Upload File') + '</button>' +
                  '</div>' +
                  '<div class="pd-taskadd-shots-grid" id="pde-shots-grid"></div>' +
                '</div>' +
                '<p class="error" id="pde-error" role="alert"></p>' +
                '</div>' +
                '<div class="row pde-foot" style="justify-content:space-between;gap:.5rem">' +
                  // Session 24 (user request): delete from inside the edit modal — no
                  // need to close + hunt the card's ⋯ menu. Red ghost on the opposite
                  // end from Cancel/Save; optimistic remove + Undo toast (same recipe
                  // as the card-menu delete).
                  '<button type="button" class="btn danger" id="pde-delete">' + _t('common.delete', 'Delete') + '</button>' +
                  '<div class="row" style="gap:.5rem">' +
                    '<button type="button" class="ghost" id="pde-cancel">' + _t('common.cancel', 'Cancel') + '</button>' +
                    // Session 23 (user request: "the ذخیره button must be green like other
                    // buttons"): plain <button> = the system's green CTA fill (was .btn,
                    // the neutral card-bg style).
                    '<button type="submit" id="pde-save">' + _t('common.save', 'Save') + '</button>' +
                  '</div>' +
                '</div>' +
              '</form>'
            document.body.appendChild(pdTaskEditDlg)
            const close = () => pdTaskEditDlg.close()
            // S46.7: in fullscreen mode, ✕/Cancel/Escape EXIT fullscreen first (not
            // close the modal) — so the user doesn't lose their task definition.
            const exitOrClose = () => {
              if (pdTaskEditDlg.classList.contains('pde-fullscreen')) pdTaskEditDlg.classList.remove('pde-fullscreen')
              else close()
            }
            pdTaskEditDlg.addEventListener('cancel', (e) => { e.preventDefault(); exitOrClose() })
            pdTaskEditDlg.addEventListener('click', (e) => { if (e.target === pdTaskEditDlg) exitOrClose() })
            pdTaskEditDlg.querySelector('#pde-close').addEventListener('click', exitOrClose)
            pdTaskEditDlg.querySelector('#pde-cancel').addEventListener('click', exitOrClose)
            // S46.7 (owner: "add a button for full screen writing to optimize focus"):
            // toggles a .pde-fullscreen class on the dialog — CSS expands the textarea
            // to fill the viewport + hides the other rows, so the user can focus on
            // writing the task definition. Click again (or the ✕) to exit.
            pdTaskEditDlg.querySelector('#pde-fullscreen').addEventListener('click', () => {
              pdTaskEditDlg.classList.toggle('pde-fullscreen')
            })
            // S46.4: screenshot upload + INLINE grid on the task editor. The file input
            // uploads each picked file + pins to this task (0054). S67: the lone
            // fetch()-era upload surface joins the shared uploader — live per-file
            // progress rows (size + bar + % + cancel ✕) mounted above the grid, the
            // bare «در حال اپلود تصویر ...» span is gone. The inline grid (#pde-shots-grid)
            // shows the task's pinned shots with zoom / edit-note / delete.
            pdTaskEditDlg.querySelector('#pde-shots').addEventListener('change', async (e) => {
              const tid = pdTaskEditDlg.dataset.tid
              if (!tid) return
              const files = [...(e.target.files || [])].filter(isAcceptedFile)
              e.target.value = ''
              if (!files.length) return
              const pgrid = pdTaskEditDlg.querySelector('#pde-shots-grid')
              const strip = makeUploadStrip(pgrid ? pgrid.parentElement : null, pgrid)
              let ok = 0, fail = 0
              for (const file of files) {
                const r = await uploadOne(file, strip)
                if (r.ok && r.shot && r.shot.id) {
                  try { await patchShot(r.shot.id, { taskId: tid }); ok++ }
                  catch { fail++ }
                } else if (!r.ok && !r.canceled) fail++
              }
              // S46.6: keep feedback continuous — the grid re-render IS the completion
              // signal now (the strip's rows fade on their own).
              await pdeRenderShotsGrid(tid)
              if (ok && !fail) window.hibana?.toast(_t('project.shotUploaded', 'Screenshot uploaded'), 'info')
              else if (fail && !ok) window.hibana?.toast(_t('project.shotFailed', 'Upload failed'), 'err')
              else if (fail) window.hibana?.toast(_t('project.shotsMixed', '{ok} uploaded, {fail} failed').split('{ok}').join(faDig(ok)).split('{fail}').join(faDig(fail)), 'err')
              bodyRefresh()
            })
            // S46.4: delegated handlers on the editor's inline shot grid — zoom / edit-note / delete
            pdTaskEditDlg.querySelector('#pde-shots-grid').addEventListener('click', async (e) => {
              const tid = pdTaskEditDlg.dataset.tid
              const zoom = e.target.closest('[data-pde-shot-zoom]')
              if (zoom) { const img = zoom.querySelector('img'); if (img) openShotLightbox(img.getAttribute('src'), zoom, zoom.closest('.shot-card')?.parentElement); return }
              const del = e.target.closest('[data-pde-shot-del]')
              if (del) {
                const sid = del.getAttribute('data-pde-shot-del')
                // S46.8 (owner: "make sure the photo is deleted from database not just invisible"):
                // check res.ok + toast — the DELETE removes the DB row + KV bytes (core.ts:468)
                try {
                  const r = await fetch('/api/screenshots/' + sid, { method: 'DELETE' })
                  if (!r.ok) throw new Error('status ' + r.status)
                  window.hibana?.toast(_t('project.shotDeleted', 'File deleted'), 'info')
                } catch {
                  window.hibana?.toast(_t('sparks.saveFailed', "Couldn't delete"), 'err')
                }
                pdeRenderShotsGrid(tid)
                bodyRefresh()
                return
              }
              const note = e.target.closest('[data-pde-shot-note]')
              if (note) {
                const sid = note.getAttribute('data-pde-shot-note')
                const { dlg, body } = makeDialog(_t('project.shotNoteTitle', 'Note — what & where to work'), 'pd-peshot-title')
                const escXml = (v) => String(v || '').replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
                body.innerHTML =
                  '<textarea class="pd-shot-note-ta" rows="6" maxlength="1000" dir="auto" data-no-fa-digits="" placeholder="' + escXml(_t('project.shotNotePh', 'What is broken & where — the exact spot to work on…')) + '"></textarea>' +
                  '<div class="pd-shot-note-actions"><button type="button" class="ghost small" data-peshot-cancel>' + _t('common.cancel', 'Cancel') + '</button><button type="button" class="btn small" data-peshot-save>' + _t('common.save', 'Save') + '</button></div>'
                const ta2 = body.querySelector('.pd-shot-note-ta')
                body.querySelector('[data-peshot-cancel]').addEventListener('click', () => dlg.close())
                body.querySelector('[data-peshot-save]').addEventListener('click', async () => {
                  try { await patchShot(sid, { caption: ta2.value.trim() }); dlg.close(); pdeRenderShotsGrid(tid) }
                  catch { window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err') }
                })
                dlg.showModal()
                setTimeout(() => ta2.focus(), 0)
              }
            })
            // Session 24 (user request): delete from inside the edit modal. Same recipe
            // as the card's ⋯ menu delete — optimistic remove + Undo toast + DELETE call.
            pdTaskEditDlg.querySelector('#pde-delete').addEventListener('click', () => {
              const tid = pdTaskEditDlg.dataset.tid
              if (!tid) return
              const card = document.querySelector('.pd-task-wrap[data-pd-task="' + tid + '"]')
              const status = card?.dataset.pdStatus || 'idea'
              // S149: undo restores the FULL raw string (title + \n + content), not
              // just the first line — same fix as the ⋯ menu delete path.
              const editorTitleEl = card?.querySelector('.pd-task-title')
              const titleText = (editorTitleEl && editorTitleEl.getAttribute('data-raw-title')) || (editorTitleEl ? editorTitleEl.textContent : '') || ''
              pdTaskEditDlg.close()
              if (card) {
                card.remove()
                const countEl = document.querySelector('[data-pd-count="' + status + '"]')
                if (countEl) {
                  const n = Math.max(0, Number(countEl.dataset.n || '0') - 1)
                  countEl.dataset.n = String(n)
                  countEl.textContent = pdDig(n)
                }
                // Keep data-pd-total in sync so "more" collapse/re-expand counts match
                const tasksEl = document.querySelector('[data-pd-tasks="' + status + '"]')
                if (tasksEl) {
                  const tot = Math.max(0, Number(tasksEl.dataset.pdTotal || '0') - 1)
                  tasksEl.dataset.pdTotal = String(tot)
                }
              }
              window.hibana?.toast(_t('db.taskDeleted', 'Task deleted'), 'info', 6000, [{
                label: _t('common.undo', 'Undo'),
                onClick: () => {
                  fetch('/api/projects/' + id + '/devtasks', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ title: titleText, status: status }),
                  }).then((r) => { if (r.ok) pdRepaintColumns([status]) }).catch(() => {}) // S149: the restore repaints — no reload
                },
              }])
              fetch('/api/devtasks/' + tid, { method: 'DELETE' })
                .then((r) => {
                  if (!r.ok) return
                  window.__hibanaProjectResumeTouch?.() // S105: a delete IS an interaction
                  pdRepaintColumns([status]) // S149: a hidden item surfaces in the same beat
                })
                .catch(() => window.hibana?.toast(_t('notes.deleteFailed', "Couldn't delete"), 'err'))
            })
            pdTaskEditDlg.querySelector('#pde-form').addEventListener('submit', async (e) => {
              e.preventDefault()
              const id = pdTaskEditDlg.dataset.tid
              if (!id) return
          // Task titles are multi-line since Session 23 (code blocks + bullet lists):
          // newlines PRESERVED (only \r\n normalized + outer trim) — was collapsed to
          // single spaces. Session 22: the title is UNLIMITED; server keeps a 100k guard.
          // S48f: #pde-input is now a contenteditable div — read innerHTML + convert to
          // markdown via pdeHtmlToMd (the DB + renderer expect markdown, not HTML).
          // S48g: combine the separate Title input + Content contenteditable into the
          // single DB title field (title + '\n' + content). No migration needed.
          const pdeEl = pdTaskEditDlg.querySelector('#pde-input')
          const titleInput = pdTaskEditDlg.querySelector('#pde-title-input')
          const titleVal = (titleInput ? titleInput.value.trim() : '')
          const contentVal = pdeHtmlToMd(pdeEl ? pdeEl.innerHTML : '').replace(/\r\n/g, '\n').trim()
          const title = titleVal + (titleVal && contentVal ? '\n' : '') + contentVal
              if (!title) { if (pdeEl) pdeEl.focus(); return }
              const status = pdTaskEditDlg.querySelector('#pde-status').value
              const priority = pdTaskEditDlg.querySelector('#pde-priority').value
              // S29 follow-up: labels — replace-set semantics (the input was pre-filled
              // with the task's labels; editing it re-sets them exactly).
              const tagNames = pdParseTags((pdTaskEditDlg.querySelector('#pde-tags') || {}).value || '')
              // S152: the editor's category rides the save (the server validates
              // enabled-on-project; null clears the selection).
              const catIdVal = (pdTaskEditDlg.querySelector('#pde-cat-id') || {}).value || ''
              const err = pdTaskEditDlg.querySelector('#pde-error')
              const save = pdTaskEditDlg.querySelector('#pde-save')
              err.textContent = ''
              save.disabled = true
              save.textContent = _t('common.saving', 'Saving…')
              try {
                const res = await fetch('/api/devtasks/' + id, {
                  method: 'PATCH',
                  headers: { 'Content-Type': 'application/json' },
                  body: JSON.stringify({ title, status, priority, tags: tagNames, category_id: catIdVal || null }),
                })
                if (!res.ok) throw new Error('save failed')
                window.__hibanaProjectResumeTouch?.() // S105: a task edit IS an interaction
                const data = await res.json().catch(() => ({}))
                window.hibana?.toast(_t('sparks.saved', 'Saved'), 'ok')
                pdTaskEditDlg.close()
                // Update the card in-place (no page reload). Session 22: the OLD
                // selector `.pd-task[data-pd-task=…]` matched NOTHING (data-pd-task
                // lives on the .pd-task-wrap wrapper) — the card silently stayed
                // stale after every edit. Query the wrap, update the inner card, and
                // re-clamp the title (pdApplyTitle).
                const wrap = document.querySelector('.pd-task-wrap[data-pd-task="' + id + '"]')
                if (wrap) {
                  const src = wrap.closest('.pd-tasks')
                  const from = src ? src.dataset.pdTasks : status
                  wrap.dataset.pdStatus = status
                  wrap.dataset.pdPriority = priority
                  // S152: the category changed in the editor — sync the wrap's dataset
                  // + the chip above the title (add / update / remove in place).
                  wrap.dataset.pdCat = catIdVal || ''
                  const oldChip = wrap.querySelector('.pd-task-body > .cat-chip')
                  if (oldChip) oldChip.remove()
                  if (catIdVal) {
                    const body = wrap.querySelector('.pd-task-body')
                    const titleRow = wrap.querySelector('.pd-task-title-row')
                    if (body && titleRow) titleRow.insertAdjacentHTML('beforebegin', pdCatChipHtml(catIdVal))
                  }
                  const serverTags = (data && Array.isArray(data.tags)) ? data.tags.map((tg) => ({ name: tg.name, color: tg.color })) : tagNames.map((name) => ({ name, color: null }))
                  wrap.dataset.pdTags = JSON.stringify(serverTags)
                  const card = wrap.querySelector('.pd-task')
                  if (card) {
                    card.className = 'pd-task st-' + status
                    card.setAttribute('aria-label', title)
                  }
                  pdSyncBanner(wrap, priority)
                  const titleSpan = wrap.querySelector('.pd-task-title')
                  if (titleSpan) pdApplyTitle(titleSpan, title)
                  // Rebuild the label chips (the priority label lives on the banner).
                  const oldTags = wrap.querySelector('.pd-task-tags')
                  if (oldTags) oldTags.remove()
                  const chips = pdTagChipsHtml(serverTags)
                  const metaEl = wrap.querySelector('.pd-task-meta')
                  if (chips && metaEl) metaEl.insertAdjacentHTML('beforebegin', chips)
                  // Status change = the card moves to the new box (counts + progress
                  // repaint, same contract as the drop handler); then AUTO-SORT snaps
                  // it into its priority slot.
                  const dest = document.querySelector('[data-pd-tasks="' + status + '"]')
                  if (dest && dest !== src) {
                    pdSetCount(from, Number(pdCountEl(from)?.dataset.n || '0') - 1)
                    pdSetCount(status, Number(pdCountEl(status)?.dataset.n || '0') + 1)
                    const tasksSrc = src
                    if (tasksSrc) tasksSrc.dataset.pdTotal = String(Math.max(0, Number(tasksSrc.dataset.pdTotal || '0') - 1))
                    dest.dataset.pdTotal = String(Number(dest.dataset.pdTotal || '0') + 1)
                    const board = document.getElementById('pd-board')
                    if (board) {
                      if (from === 'done') board.dataset.done = String(Math.max(0, Number(board.dataset.done || '0') - 1))
                      if (status === 'done') board.dataset.done = String(Number(board.dataset.done || '0') + 1)
                      pdRepaintProgress()
                    }
                    dest.appendChild(wrap)
                  }
                  const list = wrap.closest('.pd-tasks')
                  if (list) pdSortWrap(list, wrap)
                }
              } catch {
                err.textContent = _t('sparks.saveFailed', "Couldn't save")
                save.disabled = false
                save.textContent = _t('common.save', 'Save')
              }
            })
          }
          pdTaskEditDlg.dataset.tid = tid
          // S48j: the card now shows only the title (first line). The full title+content
          // is in the data-raw-title attribute (raw markdown). Read it directly (no need
          // to clone/reconstruct from the rendered HTML) → split on \n → title + content.
          const titleEl = cardEl.querySelector('.pd-task-title')
          const editArea = pdTaskEditDlg.querySelector('#pde-input')
          const titleInput = pdTaskEditDlg.querySelector('#pde-title-input')
          if (titleEl && editArea) {
            const rawMd = (titleEl.getAttribute('data-raw-title') || titleEl.textContent || '').replace(/\r\n/g, '\n').trim()
            const nlIdx = rawMd.indexOf('\n')
            if (nlIdx >= 0) {
              if (titleInput) titleInput.value = rawMd.slice(0, nlIdx).trim()
              const contentMd = rawMd.slice(nlIdx + 1).trim()
              editArea.innerHTML = (window.HibanaChips && window.HibanaChips.renderTitle) ? window.HibanaChips.renderTitle(contentMd) : contentMd
            } else {
              // No newline — single-line title: put it in the Title field, leave content empty
              if (titleInput) titleInput.value = rawMd
              editArea.innerHTML = ''
            }
          } else {
            if (editArea) editArea.innerHTML = ''
            if (titleInput) titleInput.value = ''
          }
          // S176: the prefilled fences (renderTitle's bare .t-code islands) upgrade
          // into the ONE-container code blocks — bar + dropdown + copy + highlighting;
          // the toolbar's disabled state starts clean every open.
          if (editArea) pdCodeNormalize(editArea)
          pdResetToolbarCode()
          const status = cardEl.dataset.pdStatus || 'idea'
          pdTaskEditDlg.querySelector('#pde-status').value = status
          // S29 follow-up: pre-fill the task's REAL priority + labels from the card's
          // datasets — the old editor always defaulted to medium, so SAVING silently
          // reset an urgent task's priority (and dropped nothing since tags had no UI;
          // now they'd be reset too if not pre-filled).
          const prio = cardEl.dataset.pdPriority || 'medium'
          pdTaskEditDlg.querySelector('#pde-priority').value = prio
          let tagsVal = ''
          try {
            tagsVal = (JSON.parse(cardEl.dataset.pdTags || '[]') || []).map((tg) => tg.name).join(', ')
          } catch { /* corrupt dataset — fall back to empty */ }
          const tagsInput = pdTaskEditDlg.querySelector('#pde-tags')
          if (tagsInput) tagsInput.value = tagsVal
          // S152: the editor's picker (created once with the dialog; the library is
          // refreshed so the suggestions carry the project's current enabled set).
          if (!pdeCatPicker) {
            const pdeInput = pdTaskEditDlg.querySelector('#pde-cat')
            const pdePop = pdTaskEditDlg.querySelector('#pde-cat-pop')
            if (pdeInput && pdePop) {
              pdeCatPicker = pdWireCatPicker({
                input: pdeInput, pop: pdePop,
                clearBtn: pdTaskEditDlg.querySelector('#pde-cat-clear'),
                getCats: () => pdCats,
                initial: null,
                onChange: (row) => { const hid = pdTaskEditDlg.querySelector('#pde-cat-id'); if (hid) hid.value = row ? row.id : '' },
              })
            }
            pdEnsureCats()
          }
          // S152: pre-fill the category picker from the card's data-pd-cat (+ the chip
          // the server may have rendered — the picker resolves unknown rows from it so
          // a DISABLED-later category still round-trips instead of being cleared).
          const catId = cardEl.dataset.pdCat || ''
          const pdeHid = pdTaskEditDlg.querySelector('#pde-cat-id')
          if (pdeHid) pdeHid.value = catId
          if (pdeCatPicker) {
            let row = pdCatRow(catId)
            if (!row && catId) {
              const chipEl = cardEl.querySelector('.cat-chip')
              if (chipEl) {
                const cs = getComputedStyle(chipEl)
                row = { id: catId, name: chipEl.textContent || '', color_fill: cs.backgroundColor, color_text: cs.color, enabled: 1 }
                if (!pdCats.some((x) => x.id === catId)) pdCats.push(row)
              }
            }
            pdeCatPicker.paint(row)
          }
          pdTaskEditDlg.querySelector('#pde-save').disabled = false
          pdTaskEditDlg.querySelector('#pde-save').textContent = _t('common.save', 'Save')
          pdTaskEditDlg.querySelector('#pde-error').textContent = ''
          // S46.2: refresh the pinned-shots count badge for THIS task on every open
          pdeRenderShotsGrid(tid)
          pdTaskEditDlg.showModal()
          setTimeout(() => pdTaskEditDlg.querySelector('#pde-input').focus(), 50)
        }
        // S46.4: fetch this task's pinned shots + render them as an INLINE thumbnail grid
        // in #pde-shots-grid (zoom / edit-note / delete). Replaces the old count-badge
        // approach (S46.2's pdeRefreshShotsCount) — the gallery is now visible directly
        // in the editor, not behind a button. Reuses GET /api/projects/:id/screenshots
        // (same one taskShotsDialog uses). Silent on failure (offline → empty grid).
        // S46.5 fix: this is a FUNCTION DECLARATION (hoisted) — not a const arrow — so
        // the open-time call at L2744 + the handler calls (L2561/2573/2588) all resolve
        // without a TDZ ReferenceError. The const-arrow form (S46.4) threw on every open
        // because the call site ran before the declaration line → showModal() never ran
        // → the editor modal never actually opened (the element was in the DOM but not
        // shown), so the upload AJAX flow + the inline grid never worked.
        async function pdeRenderShotsGrid(tid) {
          const grid = pdTaskEditDlg?.querySelector('#pde-shots-grid')
          if (!grid || !tid) return
          try {
            const res = await fetch('/api/projects/' + id + '/screenshots')
            if (!res.ok) return
            const shots = ((await res.json()).screenshots) || []
            const pinned = shots.filter((s) => s.task_id === tid)
            // S256 (FE-13): the third esc copy retires — the gated delegate (byte-equal
            // output; chip-render.js owns it on the real page).
            const esc = (s) => (window.HibanaChips ? window.HibanaChips.esc(s) : window.HibanaBoard.esc(s))
            // S46.6: the IMG onerror retries up to 4× with backoff (800ms, 1.6s, 2.4s, 3.2s)
            // — handles the KV read-after-write propagation delay (a freshly-uploaded
            // screenshot's file might 404/500 on a KV edge that hasn't seen the write yet;
            // the retry gives it time to propagate without a page refresh).
            const retryAttr = ' onerror="(function(i){var n=+(i.dataset.r||0)+1;if(n<4){i.dataset.r=n;var s=i.src;i.onerror=null;setTimeout(function(){i.src=s},800*n)}})(this)"'
            if (!pinned.length) { grid.innerHTML = ''; return }
            grid.innerHTML = pinned.map((s) =>
              '<figure class="shot-card' + (String(s.mime_type || '').startsWith('video/') ? ' is-video' : !isImageMime(s.mime_type) ? ' is-file' : '') + '" data-pde-shot="' + esc(s.id) + '">' +
                (isImageMime(s.mime_type)
                  ? '<button type="button" class="shot-img-btn" data-pde-shot-zoom="' + esc(s.id) + '"><img src="/api/media/screenshots/' + esc(s.id) + '/file" alt="" loading="lazy"' + retryAttr + '></button>'
                  : String(s.mime_type || '').startsWith('video/')
                  ? '<video class="shot-video" src="/api/media/screenshots/' + esc(s.id) + '/file" controls preload="metadata" playsinline tabindex="0" aria-label="' + esc(_t('project.videoTileAria', 'Recording — press Enter to view full screen')) + '"></video>'
                  : pdFileTileHtml(s)) +
                '<figcaption class="shot-body">' +
                  (s.caption ? '<p class="shot-note muted small" dir="auto">' + esc(s.caption) + '</p>' : '') +
                  '<div class="row spread shot-actions">' +
                    '<button type="button" class="ghost small" data-pde-shot-note="' + esc(s.id) + '">' + (s.caption ? _t('notes.editNote', 'Edit note') : _t('notes.addNote', 'Add note')) + '</button>' +
                    '<button type="button" class="ghost small danger" data-pde-shot-del="' + esc(s.id) + '" title="' + _t('common.delete', 'Delete') + '" aria-label="' + _t('common.delete', 'Delete') + '">✕</button>' +
                  '</div>' +
                '</figcaption>' +
              '</figure>'
            ).join('')
          } catch { /* offline — grid stays as-is */ }
        }

        // --- Project Archives (user request 2026-09): view + restore archived done tasks ----
        // The "Archive Done" button on board.html moves done tasks to project_archives.
        // This section (on project.html) lists them + lets the user restore or permanently
        // delete. Loaded lazily on first tab open (GET /api/projects/:id/archives).
        let archivesLoaded = false
        async function loadArchives() {
          const list = document.getElementById('pd-archives-list')
          if (!list) return
          list.hidden = false
          if (!archivesLoaded) {
            try {
              const res = await fetch('/api/projects/' + id + '/archives')
              const body = await res.json()
              const archives = body.archives || []
              list.innerHTML = archives.length
                ? archives.map((a) => {
                    const date = new Date(a.archived_at).toLocaleDateString(window.hibanaI18n?.lang === 'fa' ? 'fa-IR' : 'en-US')
                    return '<div class="pd-archive-item" data-archive-id="' + pdEsc(a.id) + '">' +
                      '<span class="pd-archive-title" title="' + pdEsc(a.title) + '">' + pdEsc(a.title) + '</span>' +
                      '<span class="pd-archive-date muted small">' + pdEsc(date) + '</span>' +
                      '<span class="pd-archive-actions">' +
                        '<button type="button" class="ghost small" data-archive-restore="' + pdEsc(a.id) + '" title="' + _t('pd.restore', 'Restore to board') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 12a9 9 0 1 0 3-6.7M3 4v4h4"/></svg></button>' +
                        '<button type="button" class="ghost small danger" data-archive-delete="' + pdEsc(a.id) + '" title="' + _t('common.delete', 'Delete') + '"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 6h18M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg></button>' +
                      '</span>' +
                    '</div>'
                  }).join('')
                : '<p class="muted small">' + _t('pd.archivesEmpty', 'No archived tasks yet. Archive done tasks from the board.') + '</p>'
              archivesLoaded = true
            } catch {
              list.innerHTML = '<p class="muted small">' + _t('pd.archivesEmpty', 'No archived tasks yet.') + '</p>'
            }
          }
        }
        document.addEventListener('click', async (e) => {
          // Toggle the archives section open/closed
          const toggle = e.target.closest('[data-pd-archives-toggle]')
          if (toggle) {
            const list = document.getElementById('pd-archives-list')
            if (!list) return
            if (list.hidden) {
              await loadArchives()
            } else {
              list.hidden = true
            }
            return
          }
          const restoreBtn = e.target.closest('[data-archive-restore]')
          if (restoreBtn) {
            const aid = restoreBtn.getAttribute('data-archive-restore')
            try {
              const res = await fetch('/api/projects/' + id + '/archives/' + aid + '/restore', { method: 'POST' })
              if (!res.ok) throw new Error('restore failed')
              window.hibana?.toast(_t('pd.restored', 'Task restored to Done'), 'info')
              archivesLoaded = false
              loadArchives()
            } catch {
              window.hibana?.toast(_t('pd.restoreFailed', "Couldn't restore"), 'err')
            }
            return
          }
          const delBtn = e.target.closest('[data-archive-delete]')
          if (delBtn) {
            const aid = delBtn.getAttribute('data-archive-delete')
            if (!await window.hibana.confirm(_t('pd.deleteArchiveConfirm', 'Permanently delete this archived task?'), { title: _t('confirm.delArchived', 'Delete archived task'), danger: true, confirmLabel: _t('confirm.delete', 'Delete') })) return
            try {
              const res = await fetch('/api/projects/' + id + '/archives/' + aid, { method: 'DELETE' })
              if (!res.ok) throw new Error('delete failed')
              window.hibana?.toast(_t('pd.deleted', 'Archived task deleted'), 'info')
              archivesLoaded = false
              loadArchives()
            } catch {
              window.hibana?.toast(_t('notes.deleteFailed', "Couldn't delete"), 'err')
            }
            return
          }
        })

        // --- مشکل‌ها tab (batch p): the tab and the board's Problems box are ONE list ----
        // (dev_tasks status='bug'). Composer lines → bug tasks (auto-added to the box);
        // solving moves the task to انجام‌شده (done_at stamped) and it leaves the open
        // list — exactly the box's contract. Edit is inline; delete removes it everywhere.
        const P_ICON = {
          check: '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="4.5" y="4.5" width="15" height="15" rx="3"/><path d="M7.4 12.4l3 3 6.2-6.2"/></svg>',
          pencil: '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 20l4.5-1L19.5 8a2 2 0 0 0-2.8-2.8L6.5 15.5 4 20Z"/><path d="M13.5 6.5l3.5 3.5"/></svg>',
          x: '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18"/></svg>',
          trash: '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 7h16M9 7V5.5A1.5 1.5 0 0 1 10.5 4h3A1.5 1.5 0 0 1 15 5.5V7M6.5 7l1 12.5A1.5 1.5 0 0 0 9 21h6a1.5 1.5 0 0 0 1.5-1.5L17.5 7"/><path d="M10 11v6M14 11v6"/></svg>',
        }
        const setTabCount = (name, delta) => {
          const el = document.querySelector('[data-tab-count="' + name + '"]')
          if (!el) return
          const n = Math.max(0, Number(el.dataset.n || '0') + delta)
          el.dataset.n = String(n)
          el.textContent = pdDig(n)
        }
        // Optimistic chip move between board columns (problem solve = bug → done), the
        // same repaint contract as the drop handler below.
        const pdMoveChip = (taskId, to) => {
          // S29 fix: the selector matched NOTHING since Session 22 (data-pd-task lives on
          // the .pd-task-wrap, not .pd-task — same stale-selector bug the edit dialog
          // had) — the optimistic move never fired. Query the wrap; st-* is on the inner
          // card. The move also AUTO-SORTS into the destination box.
          const chip = document.querySelector('#pd-board .pd-task-wrap[data-pd-task="' + taskId + '"]')
          if (!chip) return
          const from = chip.dataset.pdStatus
          if (from === to) return
          const dest = document.querySelector('[data-pd-tasks="' + to + '"]')
          chip.dataset.pdStatus = to
          const cardEl = chip.querySelector('.pd-task')
          if (cardEl) {
            cardEl.classList.remove('st-' + from)
            cardEl.classList.add('st-' + to)
          }
          const meta = chip.querySelector('.pd-task-meta')
          // S149 FIX (latent defect, broken since S144): this line still called the
          // RETIRED pdMetaHtml (the label-bearing meta) — ReferenceError on every
          // status change through this path. The S144 contract: the PRIORITY BANNER
          // carries the label; the meta line is the date only (pdMetaDateHtml).
          if (meta) meta.innerHTML = pdMetaDateHtml(to === 'done' ? new Date().toISOString() : (chip.dataset.pdCreated || new Date().toISOString()), to === 'done')
          if (dest) pdSortWrap(dest, chip)
          pdSetCount(from, Number(pdCountEl(from)?.dataset.n || '0') - 1)
          pdSetCount(to, Number(pdCountEl(to)?.dataset.n || '0') + 1)
          const board = document.getElementById('pd-board')
          if (board) {
            if (from === 'done') board.dataset.done = String(Math.max(0, Number(board.dataset.done || '0') - 1))
            if (to === 'done') board.dataset.done = String(Number(board.dataset.done || '0') + 1)
            pdRepaintProgress()
          }
          for (const status of [from, to]) {
            const list = document.querySelector('[data-pd-tasks="' + status + '"]')
            if (!list) continue
            const n = Number(pdCountEl(status)?.dataset.n || '0')
            const more = list.querySelector('[data-pd-more]')
            if (n > 5) {
              const label = '+' + pdDig(n - 5) + ' ' + _t('pd.more', 'more')
              if (more) more.textContent = label
            } else if (more) {
              more.remove()
            }
          }
        }
        const pdRemoveChip = (taskId) => {
          const chip = document.querySelector('#pd-board .pd-task-wrap[data-pd-task="' + taskId + '"]')
          if (!chip) return
          const from = chip.dataset.pdStatus
          pdTierForget(taskId)
          chip.remove()
          pdSetCount(from, Number(pdCountEl(from)?.dataset.n || '0') - 1)
          const list = document.querySelector('[data-pd-tasks="' + from + '"]')
          const more = list?.querySelector('[data-pd-more]')
          if (more) {
            const n = Number(pdCountEl(from)?.dataset.n || '0')
            if (n > 5) more.textContent = '+' + pdDig(n - 5) + ' ' + _t('pd.more', 'more')
            else more.remove()
          }
          const board = document.getElementById('pd-board')
          if (board) {
            board.dataset.total = String(Math.max(0, Number(board.dataset.total || '0') - 1))
            if (from === 'done') board.dataset.done = String(Math.max(0, Number(board.dataset.done || '0') - 1))
            pdRepaintProgress()
          }
        }
        const problemLi = (task) => {
          const li = document.createElement('li')
          li.className = 'hurdle'
          li.dataset.problem = task.id
          li.innerHTML =
            '<button type="button" class="ghost toggle" data-problem-solve="' + pdEsc(task.id) + '" aria-label="' + pdEsc(_t('pd.solve', 'Mark solved')) + '" title="' + pdEsc(_t('pd.problemSolved', 'Solved — moves to Implemented')) + '">' + P_ICON.check + '</button>' +
            '<span class="hurdle-text">' + pdEsc(task.title) + '</span>' +
            '<button type="button" class="ghost hurdle-edit" data-problem-edit="' + pdEsc(task.id) + '" aria-label="' + pdEsc(_t('pd.editProblem', 'Edit problem')) + '">' + P_ICON.pencil + '</button>' +
            '<button type="button" class="ghost danger" data-problem-del="' + pdEsc(task.id) + '" aria-label="' + pdEsc(_t('pd.deleteProblem', 'Delete problem')) + '">' + P_ICON.x + '</button>'
          return li
        }
        ctx.on('submit', async (e) => {
          const form = e.target.closest ? e.target.closest('[data-problem-add]') : null
          if (!form) return
          e.preventDefault()
          const ta = form.querySelector('textarea[name=text]')
          // S30 batch 2: the composer's priority picker rides the whole batch (was a
          // hard medium default — "the bulk bug-add flow still defaults everything to
          // medium", the owner's words).
          const problemPrio = form.querySelector('select[name=priority]')?.value || 'medium'
          const lines = ta.value.split(/\r?\n+/).map((s) => s.trim()).filter(Boolean).slice(0, 50)
          if (!lines.length) { ta.focus(); return }
          ta.disabled = true
          try {
            const list = document.getElementById('problems')
            for (const line of lines) {
              const res = await fetch(`/api/projects/${id}/devtasks`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ title: line, status: 'bug', priority: problemPrio }),
              })
              if (!res.ok) throw new Error('add failed')
              window.__hibanaProjectResumeTouch?.() // S105: adding a task IS an interaction
              const data = await res.json()
              insertTaskChip('bug', { id: data.id, title: line, priority: problemPrio })
              if (list) {
                const empty = list.querySelector('li.muted')
                if (empty) empty.remove()
                list.appendChild(problemLi({ id: data.id, title: line }))
              }
              setTabCount('problems', 1)
            }
            window.__hibanaProjectResumeTouch?.() // S105: adding a problem IS an interaction
            window.hibana?.toast(_t('db.taskAdded', 'Task added'))
            ta.value = ''
          } catch {
            window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err')
          } finally {
            ta.disabled = false
            ta.focus()
          }
        })
        ctx.on('click', async (e) => {
          const solve = e.target.closest('[data-problem-solve]')
          if (solve) {
            const taskId = solve.dataset.problemSolve
            try {
              const res = await fetch('/api/devtasks/' + taskId, {
                method: 'PATCH',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ status: 'done' }),
              })
              if (!res.ok) throw new Error('solve failed')
              const li = document.querySelector('[data-problem="' + taskId + '"]')
              if (li) li.remove()
              pdMoveChip(taskId, 'done')
              setTabCount('problems', -1)
              window.hibana?.toast(_t('pd.problemSolved', 'Solved — moved to Implemented'))
            } catch {
              window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err')
            }
            return
          }
          const del = e.target.closest('[data-problem-del]')
          if (del) {
            const taskId = del.dataset.problemDel
            try {
              const res = await fetch('/api/devtasks/' + taskId, { method: 'DELETE' })
              if (!res.ok) throw new Error('delete failed')
              window.__hibanaProjectResumeTouch?.() // S105: a delete IS an interaction
              const li = document.querySelector('[data-problem="' + taskId + '"]')
              if (li) li.remove()
              pdRemoveChip(taskId)
              setTabCount('problems', -1)
            } catch {
              window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err')
            }
            return
          }
          const editBtn = e.target.closest('[data-problem-edit]')
          if (editBtn) {
            const li = editBtn.closest('[data-problem]')
            const span = li?.querySelector('.hurdle-text')
            if (!li || !span || li.querySelector('[data-problem-input]')) return
            const original = span.textContent.trim()
            const input = document.createElement('input')
            input.className = 'pd-inline-edit'
            input.dataset.problemInput = ''
            input.value = original
            input.dir = 'auto'
            span.replaceWith(input)
            input.focus()
            input.select()
            let done = false
            const finish = async (save) => {
              if (done) return
              done = true
              const value = input.value.trim()
              const restored = document.createElement('span')
              restored.className = 'hurdle-text'
              restored.textContent = save && value ? value : original
              input.replaceWith(restored)
              if (!save || !value || value === original) return
              try {
                const res = await fetch('/api/devtasks/' + li.dataset.problem, {
                  method: 'PATCH',
                  headers: { 'Content-Type': 'application/json' },
                  body: JSON.stringify({ title: value }),
                })
                if (!res.ok) throw new Error('edit failed')
                // Session 22: query the WRAP (data-pd-task lives there, not on .pd-task)
                // and re-clamp so the 150-char split + read-more stay in sync.
                const chipTitle = document.querySelector('#pd-board .pd-task-wrap[data-pd-task="' + li.dataset.problem + '"] .pd-task-title')
                if (chipTitle) pdApplyTitle(chipTitle, value)
              } catch {
                restored.textContent = original
                window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err')
              }
            }
            input.addEventListener('keydown', (ev) => {
              if (ev.key === 'Enter') { ev.preventDefault(); finish(true) }
              if (ev.key === 'Escape') { ev.preventDefault(); finish(false) }
            })
            input.addEventListener('blur', () => finish(true))
          }
        })

        // --- برنامه آتی tab (batch p): mode A quick items + mode B documents + history ---
        const pdTimeAgo = (iso) => {
          const fa = pdLang() === 'fa'
          const m = Math.floor((Date.now() - new Date(iso).getTime()) / 60000)
          if (m < 1) return fa ? 'همین حالا' : 'just now'
          const u = m < 60 ? ['m', m] : m < 1440 ? ['h', Math.floor(m / 60)] : m < 43200 ? ['d', Math.floor(m / 1440)] : m < 525600 ? ['mo', Math.floor(m / 43200)] : ['y', Math.floor(m / 525600)]
          const faU = { m: 'دقیقه پیش', h: 'ساعت پیش', d: 'روز پیش', mo: 'ماه پیش', y: 'سال پیش' }
          const enU = { m: 'm ago', h: 'h ago', d: 'd ago', mo: 'mo ago', y: 'y ago' }
          return (fa ? pdDig(String(u[1])) : String(u[1])) + ' ' + (fa ? faU[u[0]] : enU[u[0]])
        }
        let blDocsCache = null
        const blRenderDocs = (docs) => {
          const holder = document.querySelector('[data-bl-docs]')
          if (!holder) return
          holder.innerHTML = docs.length ? docs.map((doc) =>
            '<article class="bl-doc" data-bl-doc="' + pdEsc(doc.id) + '">' +
              '<div class="row spread bl-doc-head">' +
                '<strong class="bl-doc-title">' + pdEsc(doc.title) + '</strong>' +
                '<span class="muted small">' + pdEsc(_t('bl.docUpdated', 'updated')) + ' ' + pdEsc(pdTimeAgo(doc.updated_at)) + '</span>' +
              '</div>' +
              '<div class="bl-doc-body">' + pdEsc(doc.content) + '</div>' +
              '<div class="row bl-doc-actions">' +
                '<button type="button" class="ghost small" data-bl-edit="' + pdEsc(doc.id) + '">' + P_ICON.pencil + ' ' + pdEsc(_t('common.edit', 'Edit')) + '</button>' +
                '<button type="button" class="ghost danger small" data-bl-del="' + pdEsc(doc.id) + '">' + P_ICON.trash + ' ' + pdEsc(_t('common.delete', 'Delete')) + '</button>' +
              '</div>' +
            '</article>'
          ).join('') : '<p class="muted bl-docs-empty">' + pdEsc(_t('bl.noDocs', 'No plan documents yet — write the first full plan here.')) + '</p>'
        }
        const blRenderHistory = (data) => {
          const head = document.querySelector('[data-bl-history-head]')
          if (head) {
            head.innerHTML = pdEsc(_t('bl.historyTitle', 'Latest changes')) +
              (data.latestAt ? ' <span class="muted small">· ' + pdEsc(_t('bl.latest', 'last change')) + ' ' + pdEsc(pdTimeAgo(data.latestAt)) + '</span>' : '')
          }
          const list = document.querySelector('[data-bl-history]')
          if (!list) return
          const events = data.history || []
          list.innerHTML = events.length ? events.map((ev) => {
            const phrase = ev.kind === 'doc_created'
              ? _t('bl.docCreated', 'Document “{t}” created').replace('{t}', ev.label)
              : ev.kind === 'doc_updated'
                ? _t('bl.docUpdatedH', 'Document “{t}” updated').replace('{t}', ev.label)
                : _t('bl.itemAdded', 'New item: {t}').replace('{t}', ev.label)
            return '<li><span class="muted small">' + pdEsc(pdTimeAgo(ev.at)) + '</span> — ' + pdEsc(phrase) + '</li>'
          }).join('') : '<li class="muted">' + pdEsc(_t('bl.noHistory', 'No backlog changes yet.')) + '</li>'
        }
        const blRefresh = async () => {
          try {
            const res = await fetch(`/api/projects/${id}/backlog`)
            if (!res.ok) return
            const data = await res.json()
            blDocsCache = data.docs || []
            blRenderDocs(blDocsCache)
            blRenderHistory(data)
            blRenderPlans(data.plans || [])
          } catch { /* transient — the next action retries */ }
        }
        // S105: the plan ITEMS list (planned dev_tasks) — re-rendered from the
        // backlog payload so the tab's list always matches its badge. Rendering uses
        // the same HibanaChips renderer as the board cards (bullets, bold, preview).
        const blPlanRowHtml = (t) =>
          '<div class="bl-plan" data-bl-plan="' + pdEsc(t.id) + '" data-raw-title="' + pdEsc(t.title) + '">' +
            '<span class="prio-dot prio-' + (t.priority || 'medium') + '"></span>' +
            '<span class="bl-plan-main">' +
              '<span class="bl-plan-title" dir="auto">' + (window.HibanaChips ? window.HibanaChips.titleHtml(t.title) : pdEsc(String(t.title || '').split('\n')[0])) + '</span>' +
              (window.HibanaChips ? window.HibanaChips.previewHtml(t.title) : '') +
            '</span>' +
            '<span class="muted small bl-plan-date">' + pdEsc(pdTimeAgo(t.created_at)) + '</span>' +
          '</div>'
        const blRenderPlans = (plans) => {
          const box = document.querySelector('[data-bl-plans]')
          if (!box) return
          const countEl = document.querySelector('[data-bl-plans-count]')
          if (countEl) countEl.textContent = pdDig(plans.length)
          if (!plans.length) {
            box.innerHTML = '<p class="muted small bl-plans-empty">' + pdEsc(_t('bl.noPlans', 'No plans yet — add one above; it lands in the Plans box of the progress board.')) + '</p>'
            return
          }
          box.innerHTML = plans.map(blPlanRowHtml).join('')
        }
        const blForm = () => document.querySelector('[data-bl-docform]')
        const blOpenForm = (doc) => {
          const form = blForm()
          if (!form) return
          form.dataset.blDocid = doc ? doc.id : ''
          form.querySelector('input[name=title]').value = doc ? doc.title : ''
          form.querySelector('textarea[name=content]').value = doc ? doc.content : ''
          form.hidden = false
          form.scrollIntoView({ block: 'nearest' })
          form.querySelector('input[name=title]').focus()
        }
        const blCloseForm = () => {
          const form = blForm()
          if (form) { form.hidden = true; form.dataset.blDocid = '' }
        }
        ctx.on('submit', async (e) => {
          const form = e.target.closest ? e.target.closest('[data-bl-item]') : null
          if (!form) return
          e.preventDefault()
          const inp = form.querySelector('input[name=title]')
          const title = inp.value.trim()
          if (!title) { form.hidden = true; return }
          inp.disabled = true
          try {
            const res = await fetch(`/api/projects/${id}/devtasks`, {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ title, status: 'planned' }),
            })
            if (!res.ok) throw new Error('add failed')
            const data = await res.json()
            insertTaskChip('planned', { id: data.id, title, priority: 'medium' })
            setTabCount('backlog', 1)
            window.hibana?.toast(_t('db.taskAdded', 'Task added'), 'ok')
            inp.value = ''
            inp.focus()
            blRefresh()
          } catch {
            window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err')
          } finally {
            inp.disabled = false
          }
        })
        ctx.on('click', async (e) => {
          const newDoc = e.target.closest('[data-bl-newdoc]')
          if (newDoc) { blOpenForm(null); return }
          const cancel = e.target.closest('[data-bl-cancel]')
          if (cancel) { blCloseForm(); return }
          const editDoc = e.target.closest('[data-bl-edit]')
          if (editDoc) {
            const docId = editDoc.dataset.blEdit
            let doc = (blDocsCache || []).find((d) => d.id === docId)
            if (!doc) {
              try {
                const res = await fetch(`/api/projects/${id}/backlog`)
                if (res.ok) {
                  const data = await res.json()
                  blDocsCache = data.docs || []
                  doc = blDocsCache.find((d) => d.id === docId)
                }
              } catch { /* fallthrough */ }
            }
            if (doc) blOpenForm(doc)
            return
          }
          const delDoc = e.target.closest('[data-bl-del]')
          if (delDoc) {
            const docId = delDoc.dataset.blDel
            if (!await window.hibana.confirm(_t('bl.delDocConfirm', 'Delete this plan document and its history?'), { title: _t('confirm.delPlan', 'Delete plan'), danger: true, confirmLabel: _t('confirm.delete', 'Delete') })) return
            try {
              const res = await fetch('/api/backlog/docs/' + docId, { method: 'DELETE' })
              if (!res.ok) throw new Error('delete failed')
              window.hibana?.toast(_t('bl.docDeleted', 'Document deleted'))
              blRefresh()
            } catch {
              window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err')
            }
          }
        })
        ctx.on('submit', async (e) => {
          const form = e.target.closest ? e.target.closest('[data-bl-docform]') : null
          if (!form) return
          e.preventDefault()
          const titleIn = form.querySelector('input[name=title]')
          const contentIn = form.querySelector('textarea[name=content]')
          const title = titleIn.value.trim()
          const content = contentIn.value
          if (!title) { titleIn.focus(); return }
          const docId = form.dataset.blDocid || ''
          try {
            const res = await fetch(docId ? '/api/backlog/docs/' + docId : `/api/projects/${id}/backlog/docs`, {
              method: docId ? 'PATCH' : 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ title, content }),
            })
            if (!res.ok) throw new Error('save failed')
            window.hibana?.toast(_t('bl.docSaved', 'Document saved'))
            blCloseForm()
            blRefresh()
          } catch {
            window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err')
          }
        })

        // --- Cross-box drag & drop (user request 2026-09-03): move tasks between the four
        // progress boxes RIGHT HERE, same contract as board.html — cross-box drop PATCHes
        // /api/devtasks/:id {status}, same-box drop persists the new order through the
        // reorder endpoint. The DOM move + counts/meta/progress repaint are optimistic;
        // a failed PATCH toasts and reloads server truth. All delegated + ctx.on so htmx
        // re-renders of #project-body never need re-binding, and click-to-open survives
        // (browsers don't fire click after a real drag; touch-drag.js covers mobile and
        // blocks the stray post-drag click itself).
        let pdDrag = null
        let pdOver = null
        const pdClearOver = () => { if (pdOver) { pdOver.classList.remove('drag-over'); pdOver = null } }
        const pdCountEl = (status) => document.querySelector(`[data-pd-count="${status}"]`)
        const pdSetCount = (status, n) => { const el = pdCountEl(status); if (el) { el.dataset.n = String(n); el.textContent = pdDig(n) } }
        const pdRepaintProgress = () => {
          const board = document.getElementById('pd-board')
          if (!board) return
          const total = Number(board.dataset.total || '0')
          const done = Number(board.dataset.done || '0')
          const pct = total ? Math.round((done / total) * 100) : 0
          const line = document.querySelector('[data-pd-tasks-line]')
          if (line) { line.hidden = false; line.textContent = ' · ' + pdTasksLine(done, total) }
          // S29: auto-only repaint — the manual override stays displayed when set.
          window.__pdPaintAutoProgress?.(pct)
        }
        ctx.on('dragstart', (e) => {
          const task = e.target.closest ? e.target.closest('#pd-board .pd-task') : null
          if (!task) return
          // data-pd-task + data-pd-status live on the .pd-task-wrap (the wrapper outside
          // the <a>), so the drag carries the wrapper — not just the <a>.
          const wrap = task.closest('.pd-task-wrap') || task
          pdDrag = wrap
          pdDndRects = null // a fresh drag invalidates any prior cache
          window.addEventListener('scroll', pdDndOnScroll, true)
          e.dataTransfer.effectAllowed = 'move'
          try { e.dataTransfer.setData('text/plain', wrap.dataset.pdTask || '') } catch {}
          wrap.classList.add('dragging')
        })
        // S151: the live column-placement shared by the mouse dragover and the touch
        // drag — the wrap physically repositions (the pointer never loses the card),
        // landing before the +N more link like the server render would.
        // S254 (FE-2, the board's twin): the placement work is rAF-BATCHED with a
        // cached target-rect lookup — dragover/touchmove fire at pointer frequency
        // and the old unbatched handler ran elementFromPoint + getBoundingClientRect
        // + insertBefore per event (layout thrash). One frame does the work with the
        // LATEST sample; hover-in-place costs zero layout reads. The cache rebuilds
        // when the column changes, an insert shifts siblings, or the viewport scrolls
        // (capture listener — scroll doesn't bubble).
        let pdDndFrame = 0
        let pdDndPending = null // { col?, x, y } — col pre-resolved on the mouse path
        let pdDndRects = null // { col, list, wraps: [{el, top, mid, bottom}], stale }
        const pdDndOnScroll = () => { if (pdDndRects) pdDndRects.stale = true }
        const pdDndBuildRects = (col, list) => {
          const wraps = []
          for (const el of list.querySelectorAll('.pd-task-wrap')) {
            if (el === pdDrag) continue
            const r = el.getBoundingClientRect()
            wraps.push({ el, top: r.top, mid: r.top + r.height / 2, bottom: r.bottom })
          }
          return { col, list, wraps, stale: false }
        }
        const pdPlaceInList = (col, p) => {
          const list = col.querySelector('.pd-tasks')
          if (!list) return
          if (pdOver !== col) { pdClearOver(); pdOver = col; col.classList.add('drag-over') }
          // S175: a FOLDED box is a drop TARGET but not a placement preview — the card
          // stays visible in its source list while the narrow chip highlights; the DROP
          // itself unfolds the box and lands the card (pdCompleteDrop's hint).
          if (col.hasAttribute('data-collapsed')) return
          if (!pdDndRects || pdDndRects.col !== col || pdDndRects.stale) pdDndRects = pdDndBuildRects(col, list)
          const y = p.y
          const wraps = pdDndRects.wraps
          // targets are .pd-task-wrap elements (the wrapper, not the <a> inside) —
          // the cache's pure-math twin of the old elementFromPoint + closest chain
          let desired = null
          for (let i = 0; i < wraps.length; i++) {
            const w = wraps[i]
            if (y < w.top) { desired = w.el; break }
            if (y <= w.bottom) { desired = y > w.mid ? w.el.nextSibling : w.el; break }
          }
          if (!desired && wraps.length) {
            const more = list.querySelector('[data-pd-more]')
            desired = more && more !== pdDrag ? more : null // below the last wrap → before +N more
          }
          const anchorEl = desired === pdDrag ? null : desired
          if (anchorEl === null) {
            if (pdDrag !== list.lastElementChild) { list.appendChild(pdDrag); pdDndRects.stale = true }
          } else if (pdDrag.nextSibling !== anchorEl) {
            list.insertBefore(pdDrag, anchorEl)
            pdDndRects.stale = true
          }
        }
        const pdDndSchedule = (p) => {
          pdDndPending = p
          if (pdDndFrame) return
          pdDndFrame = requestAnimationFrame(() => {
            pdDndFrame = 0
            if (!pdDrag || !pdDndPending) return
            let p2 = pdDndPending
            if (!p2.col) {
              // the touch path carries raw coordinates — resolve the column here
              // (in the frame, not per move)
              const under = (Number.isFinite(p2.x) && Number.isFinite(p2.y)) ? document.elementFromPoint(p2.x, p2.y) : null
              const colEl = under && under.closest ? under.closest('#pd-board .pd-col') : null
              if (!colEl) return
              p2 = { col: colEl, x: p2.x, y: p2.y }
            }
            pdPlaceInList(p2.col, p2)
          })
        }
        // the drop/touchend contract: the LAST sample's placement must land BEFORE
        // pdCompleteDrop reads the live DOM for the reorder ids (the e2e suite fires
        // dragover→drop synchronously — the pending frame would still be queued)
        const pdDndFlush = () => {
          if (pdDndFrame) { cancelAnimationFrame(pdDndFrame); pdDndFrame = 0 }
          if (pdDrag && pdDndPending) {
            let p2 = pdDndPending
            if (!p2.col) {
              const under = (Number.isFinite(p2.x) && Number.isFinite(p2.y)) ? document.elementFromPoint(p2.x, p2.y) : null
              const colEl = under && under.closest ? under.closest('#pd-board .pd-col') : null
              if (colEl) p2 = { col: colEl, x: p2.x, y: p2.y }
            }
            if (p2.col) pdPlaceInList(p2.col, p2)
          }
          pdDndPending = null
        }
        ctx.on('dragover', (e) => {
          if (!pdDrag) return
          const col = e.target.closest ? e.target.closest('#pd-board .pd-col') : null
          if (!col) return
          e.preventDefault()
          // the cue + placement ride the rAF batch now (preventDefault stays
          // synchronous — this page allows the drop only over a .pd-col)
          pdDndSchedule({ col, x: e.clientX, y: e.clientY })
        })
        // S151: the drop CONTRACT is a named function so the touch path (below) can
        // land through the exact same PATCH + same-beat repaint flow — one drop
        // implementation for the mouse and the finger, nothing to drift.
        async function pdCompleteDrop(el, hintCol) {
          // S175: the pointer names the destination FIRST — a drop onto a FOLDED box
          // unfolds it (the fold is a layout preference, not a wall) and pre-parents
          // the card into its list so the destination read below finds the fold's
          // column, not the card's source. Mouse drops pass e.target's column; touch
          // drops pass the tracked pdOver. Null/gone hints fall back to the card's
          // current parent (the unchanged pre-S175 contract).
          const hint = hintCol && hintCol.isConnected && hintCol.dataset.status ? hintCol : null
          if (hint && hint !== el.closest('.pd-col') && hint.hasAttribute('data-collapsed')) {
            const foldKey = hint.dataset.status
            const folded = pdCollapsedGet()
            const fi = folded.indexOf(foldKey)
            if (fi >= 0) { folded.splice(fi, 1); pdCollapsedSet(folded) }
            pdApplyCollapsed()
            const hintList = hint.querySelector('.pd-tasks')
            if (hintList) hintList.appendChild(el)
          }
          const col = (hint && hint.contains(el)) ? hint : el.closest('.pd-col')
          const from = el.dataset.pdStatus
          const to = col ? col.dataset.status : from
          pdClearOver()
          el.classList.remove('dragging', 'touch-lift')
          if (!col || !el.dataset.pdTask) return
          if (from === to) {
            // same box — only the order changed (board.html contract). S29 follow-up:
            // AUTO-SORT then snaps the card back to its PRIORITY slot — manual drag
            // re-orders within a tier (what the server renders on reload), never across.
            // S30 batch 4 (user request: "drop into the urgent zone of the column"):
            // a same-column drop ADOPTS the priority of the card it landed next to —
            // the wraps are priority-sorted, so the neighbor IS the tier zone. The wrap
            // below the drop point (or the one above at the end) defines it.
            let pdAdopted = null
            const isWrap = (n) => n && n.classList && n.classList.contains('pd-task-wrap')
            const next = isWrap(el.nextElementSibling) ? el.nextElementSibling : null
            const prev = isWrap(el.previousElementSibling) ? el.previousElementSibling : null
            const zoneWrap = next || prev
            if (zoneWrap) {
              const zonePrio = zoneWrap.dataset.pdPriority || 'medium'
              if (zonePrio !== (el.dataset.pdPriority || 'medium')) pdAdopted = zonePrio
            }
            if (pdAdopted) {
              el.dataset.pdPriority = pdAdopted
              pdSyncBanner(el, pdAdopted)
              fetch('/api/devtasks/' + el.dataset.pdTask, {
                method: 'PATCH',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ priority: pdAdopted }),
              }).catch(() => window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err'))
              pdTierTrack(el.dataset.pdTask, pdAdopted)
            }
            const ids = [...col.querySelectorAll('.pd-task-wrap')].map((x) => x.dataset.pdTask)
            pdSortWrap(el.closest('.pd-tasks') || col, el)
            if (ids.length > 1) {
              try {
                const res = await fetch(`/api/projects/${id}/devtasks/reorder`, {
                  method: 'POST',
                  headers: { 'Content-Type': 'application/json' },
                  body: JSON.stringify({ ids }),
                })
                if (!res.ok) throw new Error('reorder failed')
              } catch {
                window.hibana?.toast(_t('list.reorderFailed', 'Reorder failed — try again'), 'err')
              }
            }
            return
          }
          window.__hibanaProjectResumeTouch?.() // S105: a status drag IS an interaction
          // cross-box: repaint optimistically, PATCH behind it
          el.dataset.pdStatus = to
          // S105: a drag into/out of the Plans box updates the Plans tab's item list
          if (from === 'planned' || to === 'planned') blRefresh()
          // the st-* class is on the <a> inside the wrapper, not on the wrapper itself
          const taskEl = el.querySelector('.pd-task')
          if (taskEl) {
            taskEl.classList.remove('st-' + from)
            taskEl.classList.add('st-' + to)
          }
          const meta = el.querySelector('.pd-task-meta')
          if (meta) {
            // S29 follow-up + S149 FIX (latent defect, broken since S144): this was
            // the meta rebuild with the priority label — but the label-bearing
            // pdMetaHtml was RETIRED in S144, so EVERY cross-box drop threw
            // ReferenceError right here — the optimistic move rendered, then the
            // handler died BEFORE the PATCH (the move never saved) and before any
            // count/more-link update. Rebuilt on the S144 contract: date-only meta
            // (the banner carries the priority label now).
            meta.innerHTML = pdMetaDateHtml(to === 'done' ? new Date().toISOString() : (el.dataset.pdCreated || new Date().toISOString()), to === 'done')
          }
          // S29 follow-up: cross-box drop lands in its priority slot, not the pointer's.
          const destList = document.querySelector('[data-pd-tasks="' + to + '"]')
          if (destList && destList.contains(el)) pdSortWrap(destList, el)
          pdSetCount(from, Number(pdCountEl(from)?.dataset.n || '0') - 1)
          pdSetCount(to, Number(pdCountEl(to)?.dataset.n || '0') + 1)
          const board = document.getElementById('pd-board')
          if (board) {
            if (from === 'done') board.dataset.done = String(Math.max(0, Number(board.dataset.done || '0') - 1))
            if (to === 'done') board.dataset.done = String(Number(board.dataset.done || '0') + 1)
            pdRepaintProgress()
          }
          // the +N more links follow the new counts
          for (const status of [from, to]) {
            const list = document.querySelector(`[data-pd-tasks="${status}"]`)
            if (!list) continue
            const n = Number(pdCountEl(status)?.dataset.n || '0')
            const more = list.querySelector('[data-pd-more]')
            if (n > 5) {
              const label = '+' + pdDig(n - 5) + ' ' + _t('pd.more', 'more')
              if (more) more.textContent = label
              else {
                const btn = document.createElement('button')
                btn.type = 'button'
                btn.className = 'pd-more-link'
                btn.dataset.pdMore = status
                btn.textContent = label
                list.appendChild(btn)
              }
            } else if (more) {
              more.remove()
            }
          }
          try {
            const res = await fetch('/api/devtasks/' + el.dataset.pdTask, {
              method: 'PATCH',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ status: to }),
            })
            if (!res.ok) throw new Error('move failed')
            // S149 (owner's AJAX ask): both boxes repaint from truth — the origin's
            // hidden item surfaces behind the moved card, the destination's overflow
            // re-windows, all without a refresh (the optimistic block above gave the
            // instant feedback; this reconciles it with the server's render).
            // S246 (spec pack §16.1): a DONE transition (either direction) repaints
            // ALL five lanes — completing the moved task RESOLVES its blocking
            // effect on every task it blocks (Blocked → Ready) and un-completing
            // re-opens them, and those dependents can live in any lane; the dep
            // badges fold at wrap-render time, so their columns must re-render.
            // Non-done moves keep the S149 two-column repaint (badges only read
            // completion).
            const laneEls = [...document.querySelectorAll('[data-pd-tasks]')]
            const repaintAll = from === 'done' || to === 'done'
            pdRepaintColumns(repaintAll ? laneEls.map((x) => x.dataset.pdTasks) : [from, to])
          } catch {
            window.hibana?.toast(_t('pd.moveFailed', "Couldn't move the task"), 'err')
            refreshBody() // restore server truth
          }
        }
        ctx.on('drop', (e) => {
          if (!pdDrag) return
          e.preventDefault()
          // FE-2: the LAST sample's placement lands NOW — pdCompleteDrop reads the
          // live DOM for the reorder ids (sync dragover→drop pairs, e2e included)
          pdDndFlush()
          const el = pdDrag
          pdDrag = null
          // S175: the pointer's column rides along as the drop hint (a folded box can
          // be the destination without ever having hosted the placement preview).
          const hint = e.target instanceof Element ? e.target.closest('#pd-board .pd-col') : null
          return pdCompleteDrop(el, hint)
        })
        ctx.on('dragend', () => {
          pdDndFlush() // the pending placement (if any) lands before the teardown
          window.removeEventListener('scroll', pdDndOnScroll, true)
          pdDndRects = null
          pdDndPending = null
          pdClearOver()
          if (pdDrag) { pdDrag.classList.remove('dragging'); pdDrag = null }
        })

        // --- S151: TOUCH DRAG for the board -----------------------------------------
        // The kanban's drag-and-drop rode HTML5 DnD alone (draggable + dragstart) —
        // which NEVER fires on touch devices (iOS Safari, Android, the PWA): the
        // owner's "the drag and drop ajax ability of kanban is gone fix it". This
        // pointer path gives touch the SAME contract: long-press (~260ms) lifts the
        // card, moving repositions it through the shared pdPlaceInList, releasing
        // drops through the SAME pdCompleteDrop (PATCH + the same-beat See More
        // reveal). A >12px early move cancels the press (the finger meant to scroll,
        // not drag); the synthetic click after an active drag is suppressed so the
        // release tap doesn't ALSO open the detail slide-over. The listeners live on
        // DOCUMENT with #pd-board filtering — the board is server-rendered inside
        // #project-body, which htmx swaps in AFTER mount (getElementById at mount
        // time is null; the ctx.on delegation the mouse path uses is document-level
        // for the same reason).
        if (typeof document.elementFromPoint === 'function') {
          let pdTouch = null
          const pdTouchReset = () => {
            if (!pdTouch) return
            if (pdTouch.timer) clearTimeout(pdTouch.timer)
            if (pdTouch.active) {
              pdTouch.wrap.classList.remove('dragging', 'touch-lift')
              pdClearOver()
              if (pdDrag === pdTouch.wrap) {
                pdDrag = null
                window.removeEventListener('scroll', pdDndOnScroll, true)
                pdDndRects = null
                pdDndPending = null
              }
            }
            pdTouch = null
          }
          document.addEventListener('touchstart', (e) => {
            if (pdTouch || !e.touches || e.touches.length !== 1) return
            if (!(e.target instanceof Element) || !e.target.closest('#pd-board')) return
            // the ⋯ menu, banner cycle, read-more, tags and pins carry their own actions
            if (e.target.closest('.spark-menu, .spark-menu-pop, [data-menu-open], [data-pd-cycle-prio], [data-task-read-more], .pd-tag, [data-pd-shots], a, button')) return
            const card = e.target.closest('#pd-board .pd-task')
            if (!card || !card.hasAttribute('draggable')) return
            const wrap = card.closest('.pd-task-wrap')
            if (!wrap || !wrap.dataset.pdTask) return
            const t0 = e.touches[0]
            pdTouch = { wrap, x0: t0.clientX, y0: t0.clientY, active: false, timer: 0 }
            pdTouch.timer = setTimeout(() => {
              if (!pdTouch || pdTouch.wrap !== wrap) return
              pdTouch.active = true
              pdDrag = wrap // the shared drag state stays coherent for both paths
              pdDndRects = null // a fresh drag invalidates any prior cache
              window.addEventListener('scroll', pdDndOnScroll, true)
              wrap.classList.add('dragging', 'touch-lift')
              try { if (navigator.vibrate) navigator.vibrate(12) } catch { /* no haptics — fine */ }
            }, 260)
          }, { passive: true })
          document.addEventListener('touchmove', (e) => {
            if (!pdTouch) return
            const t = e.touches && e.touches[0]
            if (!t) return
            const dx = t.clientX - pdTouch.x0
            const dy = t.clientY - pdTouch.y0
            if (!pdTouch.active) {
              if (dx * dx + dy * dy > 144) pdTouchReset() // the finger meant to scroll
              return
            }
            e.preventDefault() // the active drag owns the gesture (non-passive listener)
            // S254 (FE-2): the per-move elementFromPoint + placement ride the rAF
            // batch (the frame resolves the column + applies the cached-rect
            // placement); touchend FLUSHES before the drop reads the DOM.
            pdDndSchedule({ x: t.clientX, y: t.clientY })
          }, { passive: false })
          document.addEventListener('touchend', () => {
            if (!pdTouch) return
            const wasActive = pdTouch.active
            const wrap = pdTouch.wrap
            // FE-2: the LAST touchmove sample lands NOW — pdCompleteDrop reads the
            // live DOM for the reorder ids, and the hint (pdOver) is captured after
            const hint = wasActive ? (pdDndFlush(), pdOver) : null
            pdTouchReset()
            if (!wasActive) return
            pdSuppressClickUntil = Date.now() + 450
            pdCompleteDrop(wrap, hint)
          })
          document.addEventListener('touchcancel', () => pdTouchReset())
          // an active drag must not pop the OS context menu (Android long-press)
          document.addEventListener('contextmenu', (e) => {
            if (pdTouch && pdTouch.active && e.target instanceof Element && e.target.closest('#pd-board')) e.preventDefault()
          })
        }

        // --- Item 5 + 7 (user request 2026-09-09): shared full-screen modal editor -------
        // The note textarea (Expand) and the backlog-doc editor (Full screen) both open
        // this modal with a large textarea. The save target depends on the context:
        //   - note:  POST /api/projects/:id/note  { note: text }
        //   - bl-doc: POST/PATCH /api/backlog/docs/:id or /api/projects/:id/backlog/docs
        //     { title, content }
        // The modal is server-rendered inside #project-body (loaded via htmx AFTER mount),
        // so all element lookups happen at click time, not at mount time (the elements don't
        // exist when mount runs). Looked up via getter functions each time.
        const editorEl = () => document.getElementById('pd-editor-modal')
        let editorMode = null // 'note' | 'bldoc'
        let editorDocId = ''
        const openEditor = (mode, opts) => {
          const m = editorEl()
          if (!m) return
          editorMode = mode
          editorDocId = opts.docId || ''
          const ta = document.getElementById('pd-editor-textarea')
          const title = document.getElementById('pd-editor-title')
          const subtitle = document.getElementById('pd-editor-subtitle')
          const hint = document.getElementById('pd-editor-hint')
          if (title) title.textContent = opts.title || _t('pd.editor', 'Editor')
          if (ta) {
            ta.value = opts.content || ''
            ta.maxLength = opts.maxlen || 50000
            ta.dir = opts.rtl ? 'rtl' : 'auto'
            ta.placeholder = opts.placeholder || ''
          }
          if (hint) hint.textContent = opts.hint || ''
          if (subtitle) {
            if (opts.subtitle !== undefined) {
              subtitle.hidden = false
              subtitle.value = opts.subtitle
            } else {
              subtitle.hidden = true
              subtitle.value = ''
            }
          }
          m.showModal()
          setTimeout(() => ta?.focus(), 10)
        }
        const closeEditor = () => { const m = editorEl(); if (m && m.open) m.close() }
        // Wire the modal's close/cancel/submit buttons once — they're inside #project-body
        // so they reload with each htmx swap; use a MutationObserver-free approach: check on
        // every relevant click whether the target is one of these buttons.
        ctx.on('click', (e) => {
          if (e.target.closest('#pd-editor-close') || e.target.closest('#pd-editor-cancel')) { closeEditor(); return }
        })
        ctx.on('submit', async (e) => {
          const form = e.target.closest ? e.target.closest('#pd-editor-form') : null
          if (!form) return
          e.preventDefault()
          const ta = document.getElementById('pd-editor-textarea')
          if (!ta) return
          if (editorMode === 'note') {
            const text = ta.value
            try {
              const res = await fetch(`/api/projects/${id}/note`, {
                method: 'POST', headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ note: text }),
              })
              if (!res.ok) throw new Error('save failed')
              window.__hibanaProjectResumeTouch?.() // S105: a note save IS an interaction
              const noteTa = document.getElementById('pd-note-textarea')
              if (noteTa) noteTa.value = text
              window.hibana?.toast(_t('pd.noteSaved', 'Note saved'), 'ok')
              closeEditor()
            } catch { window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err') }
          } else if (editorMode === 'bldoc') {
            const subtitle = document.getElementById('pd-editor-subtitle')
            const title = subtitle ? subtitle.value.trim() : ''
            const content = ta.value
            if (!title) { subtitle?.focus(); return }
            try {
              const res = await fetch(editorDocId ? '/api/backlog/docs/' + editorDocId : `/api/projects/${id}/backlog/docs`, {
                method: editorDocId ? 'PATCH' : 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ title, content }),
              })
              if (!res.ok) throw new Error('save failed')
              window.__hibanaProjectResumeTouch?.() // S105: a doc save IS an interaction
              window.hibana?.toast(_t('bl.docSaved', 'Document saved'), 'ok')
              closeEditor()
              blRefresh()
            } catch { window.hibana?.toast(_t('sparks.saveFailed', "Couldn't save"), 'err') }
          }
        })

        // Wire the note "Expand" button (Item 5) + "Clear" button (user request 2026-09)
        ctx.on('click', (e) => {
          const clear = e.target.closest('[data-note-clear]')
          if (clear) {
            const ta = document.getElementById('pd-note-textarea')
            if (ta) {
              ta.value = ''
              ta.focus()
              // Also save the empty note to the server (so it persists)
              fetch('/api/projects/' + id + '/note', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ note: '' }),
              }).then(() => {
                const st = document.getElementById('note-status')
                if (st) { st.textContent = '✓ ' + _t('project.noteSaved', 'saved'); st.hidden = false; setTimeout(() => { st.hidden = true }, 1600) }
              }).catch(() => window.hibana?.toast(_t('project.noteSaveFailed', "Couldn't clear"), 'err'))
            }
            return
          }
          const expand = e.target.closest('[data-note-expand]')
          if (expand) {
            const ta = document.getElementById('pd-note-textarea')
            openEditor('note', {
              title: _t('pd.noteEditor', 'Note editor'),
              content: ta?.value || '',
              maxlen: 5000,
              rtl: pdLang() === 'fa',
              placeholder: ta?.placeholder || '',
              hint: _t('pd.noteHint', 'Write your progress update — it saves to the Notes tab.'),
            })
          }
        })

        // Wire the backlog-doc "Full screen" button (Item 7)
        ctx.on('click', (e) => {
          const fs = e.target.closest('[data-bl-fullscreen]')
          if (fs) {
            const form = fs.closest('[data-bl-docform]')
            if (!form) return
            const titleIn = form.querySelector('input[name=title]')
            const contentIn = form.querySelector('textarea[name=content]')
            openEditor('bldoc', {
              title: _t('pd.docEditor', 'Plan document editor'),
              content: contentIn?.value || '',
              subtitle: titleIn?.value || '',
              maxlen: 50000,
              placeholder: contentIn?.placeholder || '',
              hint: _t('pd.docHint', 'Write the full plan — it saves as a document in the Plans tab.'),
              docId: form.dataset.blDocid || '',
            })
          }
        })

        // --- Item 8 (user request 2026-09-09): Markdown export + Quick Copy per column ---
        // Each pd-col header has a clipboard (Quick Copy) + download (Export Markdown)
        // button. Quick Copy copies the column's task titles as bullet points.
        // Export Markdown generates a clean .md file with the column name as the heading
        // and the task titles as a bullet list — no HTML, dates, styling, or internal data.
        const pdColLabel = (status) => {
          const el = document.querySelector(`.pd-col[data-status="${status}"] .pd-col-title`)
          return el ? el.textContent.trim() : status
        }
        // Session 24 (root-cause fix, revised): ALWAYS fetch the full task list from
        // /api/projects/:id — the server renders only 5 items per column (MAX_VISIBLE)
        // and each card's title is clamped at 150 chars with a hidden .pd-title-rest
        // span. Reading from the DOM (even textContent) was unreliable for users seeing
        // truncation at the "read more" boundary. The API returns t.title = the FULL
        // untruncated title from the database. No DOM paths — bulletproof.
        // S30 batch 2: the items are now RICH ({title, priority, tagNames}) — the export
        // carries priority + labels ("- [URGENT] Fix auth leak #UI/UX #Security", the
        // owner's own format); the devTaskTags flat join resolves the names.
        const pdColItems = async (status) => {
          const res = await fetch('/api/projects/' + id)
          if (!res.ok) return []
          const data = await res.json()
          const allTasks = ((data.project ? data.project.devTasks : data.devTasks) || [])
            .filter((t) => t.status === status)
          const tagRows = (data.project ? data.project.devTaskTags : data.devTaskTags) || []
          const tagsBy = {}
          for (const r of tagRows) (tagsBy[r.task_id] = tagsBy[r.task_id] || []).push(r.name)
          return allTasks
            .map((t) => ({ title: (t.title || '').trim(), priority: t.priority || 'medium', tagNames: tagsBy[t.id] || [] }))
            .filter((x) => x.title)
        }
        const pdMdLine = (item) => {
          const tags = (item.tagNames || [])
            .map((n) => '#' + String(n || '').trim().replace(/\s+/g, '-'))
            .filter((n) => n.length > 1)
          return '- [' + String(item.priority || 'medium').toUpperCase() + '] ' + item.title.replace(/\s+/g, ' ') + (tags.length ? ' ' + tags.join(' ') : '')
        }
        const pdColToMarkdown = async (status) => {
          const label = pdColLabel(status)
          const items = await pdColItems(status)
          const heading = '# ' + label + '\n'
          if (!items.length) return heading + '\n_(No items)_\n'
          return heading + '\n' + items.map(pdMdLine).join('\n') + '\n'
        }
        const pdColToBullets = async (status) => {
          const items = await pdColItems(status)
          return items.length ? items.map(pdMdLine).join('\n') : ''
        }
        ctx.on('click', async (e) => {
          const copy = e.target.closest('[data-pd-copy]')
          if (copy) {
            const status = copy.dataset.pdCopy
            const text = await pdColToBullets(status)
            try {
              await navigator.clipboard.writeText(text)
              window.hibana?.toast(_t('pd.copied', 'Copied to clipboard'))
            } catch {
              // fallback for non-secure contexts
              const ta = document.createElement('textarea')
              ta.value = text; document.body.appendChild(ta); ta.select()
              try { document.execCommand('copy'); window.hibana?.toast(_t('pd.copied', 'Copied to clipboard')) } catch {}
              ta.remove()
            }
            return
          }
          const exp = e.target.closest('[data-pd-export]')
          if (exp) {
            const status = exp.dataset.pdExport
            const md = await pdColToMarkdown(status)
            const label = pdColLabel(status)
            const blob = new Blob([md], { type: 'text/markdown;charset=utf-8' })
            const url = URL.createObjectURL(blob)
            const a = document.createElement('a')
            a.href = url
            a.download = label.replace(/[^a-zA-Z0-9\u0600-\u06FF_-]+/g, '_') + '.md'
            document.body.appendChild(a); a.click(); a.remove()
            URL.revokeObjectURL(url)
            window.hibana?.toast(_t('pd.exported', 'Exported as Markdown'))
          }
          // Archive Done (project page — same as board.html)
          const archiveBtn = e.target.closest('[data-pd-archive-done]')
          if (archiveBtn) {
            const col = document.querySelector('.pd-col[data-status="done"], .pd-col[data-status="operational"]')
            const count = col ? col.querySelectorAll('.pd-task').length : 0
            if (count === 0) return
            const msg = _t('pd.archiveDoneConfirm', 'Archive all {n} done tasks? They move to the project archives (restorable).').replace('{n}', pdDig(count))
            if (!await window.hibana.confirm(msg, { title: _t('confirm.archive', 'Archive'), confirmLabel: _t('confirm.archive', 'Archive') })) return
            fetch('/api/projects/' + id + '/devtasks/archive-done', { method: 'POST' })
              .then((r) => r.ok ? r.json() : null)
              .then((body) => {
                const n = body && typeof body.archived === 'number' ? body.archived : count
                window.hibana?.toast(_t('pd.archivedDone', '{n} tasks archived').replace('{n}', pdDig(n)), 'info')
                // S209 (kanban 1:1 parity): the in-place refresh — the /kanban board's
                // contract (POST → toast → reload the board), not a location.reload()
                // that throws away the page's scroll + tab context.
                bodyRefresh()
              })
              .catch(() => window.hibana?.toast(_t('notes.deleteFailed', "Couldn't archive"), 'err'))
            return
          }
          // S48j: removed the data-pd-clear-done handler — done tasks are archived
          // (data-pd-archive-done), not hard-deleted. The button is gone from the UI.
          // Project logo upload (user request 2026-09)
          // Image-resize.js: client-side resize to 512×512 max + WebP conversion (3.5MB→~100KB)
          const logoPlaceholder = e.target.closest('[data-pd-logo-upload]')
          if (logoPlaceholder) {
            const input = document.createElement('input')
            input.type = 'file'
            input.accept = 'image/png,image/jpeg,image/webp'
            input.onchange = async () => {
              const file = input.files?.[0]
              if (!file) return
              try {
                // Resize + convert to WebP (falls back to PNG if WebP unsupported)
                const { dataBase64, mimeType } = await window.hibanaImageResize.resizeAndEncode(file, { maxDim: 512, quality: 0.85 })
                const res = await fetch('/api/projects/' + id + '/logo', {
                  method: 'PUT',
                  headers: { 'Content-Type': 'application/json' },
                  body: JSON.stringify({ dataBase64, mimeType }),
                })
                if (!res.ok) throw new Error('upload failed')
                window.hibana?.toast(_t('pd.logoSaved', 'Logo saved'), 'info')
                location.reload()
              } catch {
                window.hibana?.toast(_t('pd.logoFailed', "Couldn't upload logo"), 'err')
              }
            }
            input.click()
            return
          }
          // Session 19 (user request): remove an existing logo. The trash button on
          // .pd-logo-wrap calls DELETE /api/projects/:id/logo, then reloads so the
          // placeholder reappears.
          const removeBtn = e.target.closest('[data-pd-logo-remove]')
          if (removeBtn) {
            const pid = removeBtn.dataset.pdLogoRemove
            if (!pid) return
            if (!await window.hibana.confirm(_t('pd.logoRemoveConfirm', 'Remove the logo?'), { title: _t('confirm.removeLogo', 'Remove logo'), danger: true, confirmLabel: _t('confirm.remove', 'Remove') })) return
            try {
              const res = await fetch('/api/projects/' + pid + '/logo', { method: 'DELETE' })
              if (!res.ok) throw new Error('remove failed')
              window.hibana?.toast(_t('pd.logoRemoved', 'Logo removed'), 'info')
              location.reload()
            } catch {
              window.hibana?.toast(_t('pd.logoRemoveFailed', "Couldn't remove logo"), 'err')
            }
            return
          }
        })
      },
    })
