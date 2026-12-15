package localapi

// detail_modals.go — M22b: the detail fragment's FOUR DIALOGS
// (detail-helpers.ts:860-1132 — the shared editor modal, the task composer,
// the new-sprint dialog, the full-screen sprint editor). Byte-exact with
// the TS templates at the pin; the dir attr flips with the lang.

import "strings"

// detailModals renders the four <dialog> blocks.
func detailModals(c *detailRenderCtx, p *detailProject, dirAttr string) string {
	lang := c.lang
	var b strings.Builder

	// The sprint composer's live-sprint options (drafts included).
	sprintOpts := ""
	for _, s := range p.Sprints {
		if s.EndedAt != nil {
			continue
		}
		draft := ""
		if s.IsDraft != 0 {
			draft = " " + t(lang, "(draft)", "(پیش‌نویس)")
		}
		sprintOpts += `<option value="` + s.ID + `">` + esc(s.Name) + draft + `</option>`
	}

	b.WriteString(`
  <!-- Item 5 + 7 (user request 2026-09-09): a shared full-screen modal for the note editor
       (Expand) and the backlog-doc editor (Full screen). Opens with a large textarea that
       saves back to the same endpoints. Pure client-side — the JS in project.html wires it. -->
  <dialog id="pd-editor-modal" class="dialog pd-editor-modal">
    <form class="modal pd-editor-modal-inner" id="pd-editor-form" novalidate>
      <div class="row spread pd-editor-head">
        <h3 id="pd-editor-title">` + t(lang, "Editor", "ویرایشگر") + `</h3>
        <button type="button" class="ghost" id="pd-editor-close" aria-label="` + t(lang, "Close", "بستن") + `">` + icon("x") + `</button>
      </div>
      <input type="text" id="pd-editor-subtitle" class="pd-editor-subtitle" maxlength="200" hidden placeholder="` + t(lang, "Title…", "عنوان…") + `">
      <textarea id="pd-editor-textarea" rows="20" maxlength="50000" dir="` + dirAttr + `" autocomplete="off"></textarea>
      <div class="row pd-editor-footer">
        <span class="muted small" id="pd-editor-hint"></span>
        <span class="grow"></span>
        <button type="button" class="ghost" id="pd-editor-cancel">` + t(lang, "Cancel", "لغو") + `</button>
        <button type="submit" id="pd-editor-save">` + t(lang, "Save", "ذخیره") + `</button>
      </div>
    </form>
  </dialog>

  <!-- Modal task composer (user request 2026-09-15): the «افزودن» button in each progress
       column used to reveal a one-line inline input — long sentences only showed a few
       words while typing. It now opens THIS dialog: a wide multi-line textarea where the
       whole sentence stays visible. Session 22 (user request): the dialog now actually
       OPENS at 78rem (a CSS specificity bug had it stuck at 26rem — see app.css), the
       textarea is 18rem min + user-resizable, and the title is UNLIMITED — the "۰ / ۳۰۰"
       counter is gone (the 300 cap is lifted end-to-end). Enter adds, Esc / Cancel / ✕
       close. Session 23 (user request): (a) dir follows the UI locale — fa → rtl (an
       auto-detected LTR made Farsi writing read backwards; code blocks stay LTR islands
       at RENDER time), (b) a formatting toolbar (Code block / Bold / Bullet) inserts
       triple-backtick fences, **pairs** and "- " prefixes — newlines are now PRESERVED
       on submit (titles render multi-line; the problems-box composer still splits
       lines into separate tasks by design). Same POST + insertTaskChip path as before;
       project.html's delegated JS wires it (click-time lookups — the dialog re-renders
       with every htmx swap of #project-body). -->
  <dialog id="pd-taskadd-modal" class="dialog pd-taskadd-modal" aria-labelledby="pd-taskadd-title">
    <form class="modal pd-taskadd-inner" id="pd-taskadd-form" novalidate>
      <div class="row spread pd-editor-head">
        <h3 id="pd-taskadd-title">` + t(lang, "Create a new task", "ایجاد یک کار جدید") + `</h3>
        <button type="button" class="ghost" id="pd-taskadd-close" aria-label="` + t(lang, "Close", "بستن") + `">` + icon("x") + `</button>
      </div>
      <!-- S89 (owner item: the "Create a new task" modal's scroll fix): everything
           between the header and the footer lives in ONE scroll region
           (.pd-modal-body, overflow-y auto) — the header (title + ✕) and the footer
           (Add/Cancel) never scroll away, however long the content or how many files
           are staged. The dialog + form are overflow:hidden flex columns. -->
      <div class="pd-modal-body">
      <!-- S172 (owner round): the block-7 zero-enabled setup prompt is RETIRED from the
           composer — it interrupted the FIRST task creation with a 639px-tall block
           inside a 508px modal (no scroll cap, a skip that never persisted). Setup now
           lives exactly where it's managed: the board-header Categories dialog
           ([data-pd-cats]) + the picker's own inline Create (which auto-enables the new
           category server-side — POST /api/projects/:id/categories writes the
           project_categories row too). A zero-enabled project simply shows the picker's
           "No category" state like any other pick. -->
      <div class="pd-taskadd-col muted small">` + t(lang, "Lands in", "ثبت در") + ` <span class="chip" id="pd-taskadd-col-chip"></span></div>
      <div class="pd-tb" role="toolbar" aria-label="` + t(lang, "Formatting", "قالب‌بندی") + `">
        <button type="button" class="pd-tb-btn" data-tb="bold" title="` + t(lang, "Bold (**text**)", "پررنگ (**متن**)") + `" aria-label="` + t(lang, "Bold", "پررنگ") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M7 5h6a3.5 3.5 0 1 1 0 7H7zM7 12h7a3.5 3.5 0 1 1 0 7H7z"/></svg></button>
        <button type="button" class="pd-tb-btn" data-tb="underline" title="` + t(lang, "Underline (__text__)", "زیرخط (__متن__)") + `" aria-label="` + t(lang, "Underline", "زیرخط") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M7 4v5a5 5 0 0 0 10 0V4"/><path d="M5 19h14"/></svg></button>
        <button type="button" class="pd-tb-btn" data-tb="strikethrough" title="` + t(lang, "Strikethrough (~~text~~)", "خط‌خورده (~~متن~~)") + `" aria-label="` + t(lang, "Strikethrough", "خط‌خورده") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12h14"/><path d="M16 8a4 4 0 0 0-4-2c-2 0-3.5 1-3.5 2.5M8 16a4 4 0 0 0 4 2c2 0 3.5-1 3.5-2.5"/></svg></button>
        <span class="pd-tb-sep" aria-hidden="true"></span>
        <button type="button" class="pd-tb-btn" data-tb="list" title="` + t(lang, "Bullet list", "بولت") + `" aria-label="` + t(lang, "Bullet list", "بولت") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M9 6h12M9 12h12M9 18h12"/><circle cx="4.5" cy="6" r="1.3" fill="currentColor"/><circle cx="4.5" cy="12" r="1.3" fill="currentColor"/><circle cx="4.5" cy="18" r="1.3" fill="currentColor"/></svg></button>
        <button type="button" class="pd-tb-btn" data-tb="ordered-list" title="` + t(lang, "Numbered list", "فهرست شماره‌دار") + `" aria-label="` + t(lang, "Numbered list", "فهرست شماره‌دار") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M9 6h12M9 12h12M9 18h12"/><path d="M3 5h.01M4 4.5v4M3.5 16h1a1 1 0 0 0 0-2h-.5a1 1 0 0 1 0-2H5" stroke-width="1.5" stroke-linecap="round"/></svg></button>
        <span class="pd-tb-sep" aria-hidden="true"></span>
        <button type="button" class="pd-tb-btn" data-tb="align-left" title="` + t(lang, "Align left", "چپ‌چین") + `" aria-label="` + t(lang, "Align left", "چپ‌چین") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 6h16M4 10h10M4 14h16M4 18h10"/></svg></button>
        <button type="button" class="pd-tb-btn" data-tb="align-center" title="` + t(lang, "Align center", "وسط‌چین") + `" aria-label="` + t(lang, "Align center", "وسط‌چین") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 6h16M6 10h12M6 14h12M4 18h16"/></svg></button>
        <button type="button" class="pd-tb-btn" data-tb="align-right" title="` + t(lang, "Align right", "راست‌چین") + `" aria-label="` + t(lang, "Align right", "راست‌چین") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 6h16M10 10h10M4 14h16M10 18h10"/></svg></button>
        <button type="button" class="pd-tb-btn" data-tb="align-justify" title="` + t(lang, "Justify", "هم‌تراز") + `" aria-label="` + t(lang, "Justify", "هم‌تراز") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 6h16M4 10h16M4 14h16M4 18h16"/></svg></button>
        <span class="pd-tb-sep" aria-hidden="true"></span>
        <button type="button" class="pd-tb-btn" data-tb="code" title="` + t(lang, "Code block (```…```)", "بلوک کد (```…```)") + `" aria-label="` + t(lang, "Code block", "بلوک کد") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m8 6-6 6 6 6M16 6l6 6-6 6"/></svg></button>
      </div>
      <label>` + t(lang, "Title", "عنوان") + ` <input type="text" id="pd-taskadd-title-input" class="pde-title-field" dir="auto" data-magic="" placeholder="` + t(lang, "e.g. UI/UX Tweaks", "مثلاً بهینه‌سازی رابط کاربری") + `" /></label>
      <div class="pde-field"><span class="pde-field-label">` + t(lang, "Content", "محتوا") + `</span><div id="pd-taskadd-textarea" contenteditable="true" role="textbox" aria-multiline="true" dir="` + dirAttr + `" aria-label="` + t(lang, "Task content", "محتوای کار") + `" data-magic="" data-placeholder="` + t(lang, "Write the task — long sentences and code blocks are welcome…", "کار را بنویس — جمله‌های بلند و بلوک‌های کد جای دارند…") + `" class="pde-edit-area"></div></div>
      <!-- S31b: the RTL dir stays the FA typing default (caret/empty line), while
           polish-batch.css sets unicode-bidi: plaintext on this textarea — each
           RENDERED line resolves its own direction (English lines LTR, Farsi lines
           RTL), the GitHub-textarea recipe. The old whole-value dir="auto" flip is
           gone; the mangled-Latin-display class is gone too. -->
      <!-- S29 follow-up (user request 2026-09-12): Priority dropdown + Labels on the task
           composer — the task lands in its box ALREADY prioritized (color-coded, options
           ordered urgent → low) and labeled; the boxes then auto-sort by the chosen
           priority. The chip mirrors the select (a live color preview) — plain <option>
           styling varies by browser, the chip is the guaranteed color signal. -->
      <div class="row pd-taskadd-opts">
        <label class="pd-opt">` + t(lang, "Status", "وضعیت") + `
          <select id="pd-taskadd-status" class="pd-prio-select">
            <option value="idea">` + t(lang, "New Ideas", "ایده‌های جدید") + `</option>
            <option value="bug">` + t(lang, "Problems", "مشکلات") + `</option>
            <option value="planned">` + t(lang, "Plans", "برنامه‌ها") + `</option>
            <option value="in_progress">` + t(lang, "In Progress", "در حال انجام") + `</option>
            <option value="done">` + t(lang, "Done", "انجام‌شده") + `</option>
          </select>
        </label>
        <label class="pd-opt">` + t(lang, "Priority", "اولویت") + `
          <span class="pd-prio-row">
            <select id="pd-taskadd-priority" class="pd-prio-select">
              <option value="urgent" class="prio-urgent">` + t(lang, "Urgent", "فوری") + `</option>
              <option value="high" class="prio-high">` + t(lang, "High Priority", "اولویت بالا") + `</option>
              <option value="medium" class="prio-medium" selected>` + t(lang, "Medium Priority", "اولویت متوسط") + `</option>
              <option value="low" class="prio-low">` + t(lang, "Low Priority", "اولویت کم") + `</option>
            </select>
            <span class="pd-prio-chip" id="pd-taskadd-prio-chip" aria-hidden="true"><span class="prio-dot prio-medium"></span><span class="pd-prio-chip-label">` + t(lang, "Medium Priority", "اولویت متوسط") + `</span></span>
          </span>
        </label>
        <label class="pd-opt">` + t(lang, "Labels", "برچسب‌ها") + `
          <input id="pd-taskadd-tags" dir="` + dirAttr + `" autocomplete="off" maxlength="480" aria-label="` + t(lang, "Labels", "برچسب‌ها") + `" placeholder="` + t(lang, "e.g. UI/UX, Security", "مثلاً UI/UX، امنیت") + `" />
          <span class="muted small">` + t(lang, "Comma-separated — a chip per label", "با کاما جدا کن — یک چیپ برای هر برچسب") + `</span>
        </label>
        <label class="pd-opt">` + t(lang, "Sprint", "اسپرینت") + `
          <select id="pd-taskadd-sprint" class="pd-prio-select">
            <option value="">` + t(lang, "Auto (active sprint)", "خودکار (اسپرینت فعال)") + `</option>
            ` + sprintOpts + `
            <option value="none">` + t(lang, "No sprint", "بدون اسپرینت") + `</option>
          </select>
        </label>
        <!-- S152 (block 3+4): the single-select CATEGORY field — an autocomplete over
             the project's enabled categories (case/whitespace-insensitive matching),
             with an inline Create-'name' quick-add that opens the 16-tile swatch grid
             and saves to the global library without leaving the composer. The hidden
             input carries the selected id; project-page.js owns the picker. -->
        <div class="pd-opt pd-cat-field" id="pd-taskadd-cat-field">
          <span class="pde-field-label">` + t(lang, "Category", "دسته") + `</span>
          <span class="pd-cat-row">
            <input id="pd-taskadd-cat" dir="` + dirAttr + `" autocomplete="off" maxlength="80" role="combobox" aria-expanded="false" aria-controls="pd-taskadd-cat-pop" aria-autocomplete="list" placeholder="` + t(lang, "None — type to pick or create", "بدون — برای انتخاب یا ساخت بنویس") + `" />
            <button type="button" class="ghost small pd-cat-clear" id="pd-taskadd-cat-clear" hidden aria-label="` + t(lang, "Clear category", "پاک کردن دسته") + `">✕</button>
          </span>
          <div class="pd-cat-pop" id="pd-taskadd-cat-pop" hidden></div>
          <input type="hidden" id="pd-taskadd-cat-id" value="" />
        </div>
      </div>
      <!-- S46.3 (owner mockup: "Screenshots Uploaded and shown in the same page. ability to
           delete screenshot, or edit it's note"): screenshots now upload IMMEDIATELY on
           pick (POST, no task_id yet) + render as inline thumbnails in #pd-taskadd-shots-grid
           (each with a delete ✕ + a note-edit button). On submit they're pinned to the new
           task (PATCH taskId); on cancel they're deleted (cleanup). project-page.js owns the
           stagedShots[] state + the render/delete/edit-note/pin/cleanup lifecycle. -->
      <div class="pd-taskadd-shots">
        <input type="file" id="pd-taskadd-shots" accept=".pdf,.csv,.xlsx,.docx,.md,.txt,image/png,image/jpeg,image/webp,image/gif,video/webm" multiple hidden>
        <div class="row" style="gap:.4rem;align-items:center;margin-top:.5rem">
          <button type="button" class="ghost small" onclick="document.getElementById('pd-taskadd-shots').click()" title="` + t(lang, "Upload a file — images, video (webm), PDF, Excel, Word, Markdown, text — pinned to this item", "فایل آپلود کن — تصویر، ویدیو (وب‌ام)، PDF، اکسل، ورد، مارک‌داون، متن — سنجاق‌شده به این قلم") + `">` + icon("attach") + ` ` + t(lang, "Upload File", "آپلود فایل") + `</button>
          <!-- S61: the old «در حال اپلود تصویر …» span is gone — project-page.js mounts a
               .shots-upload-strip with per-file progress bars right above the grid. -->
          <span class="muted small" id="pd-taskadd-shots-count"></span>
        </div>
        <div class="pd-taskadd-shots-grid" id="pd-taskadd-shots-grid"></div>
      </div>
      <div class="row spread">
        <span class="muted small">` + t(lang, "Unlimited length · newlines kept", "بدون محدودیت طول · خطوط حفظ می‌شوند") + `</span>
        <span class="muted small">` + t(lang, "Enter adds · Shift+Enter new line · Esc closes", "Enter برای افزودن · Shift+Enter خط جدید · Esc برای بستن") + `</span>
      </div>
      <p class="error" id="pd-taskadd-error" role="alert" hidden></p>
      </div>
      <div class="row pd-taskadd-actions">
        <button type="button" class="ghost" id="pd-taskadd-cancel">` + t(lang, "Cancel", "لغو") + `</button>
        <button type="submit" id="pd-taskadd-save">` + icon("plus") + ` ` + t(lang, "Add", "افزودن") + `</button>
      </div>
    </form>
  </dialog>

  <!-- S33 (user request 2026-09-13): the «اسپرینت جدید» flow. The CTA in the board head
       opens THIS dialog: sprint name + version number + a description box. Create POSTs
       /api/projects/:id/sprints (a DRAFT, 0034) — then the dialog flips to the "created"
       view whose big button ENTERS the sprint (the full-screen editor below). When a
       draft already exists (409 draft_exists) project-page.js prefills THIS SAME form and
       the save button PATCHes the existing draft instead. All lookups at click time —
       the dialog re-renders with every htmx swap of #project-body. -->
  <dialog id="pd-sprintnew-modal" class="dialog pd-sprintnew-modal" aria-labelledby="pd-sprintnew-title">
    <form class="modal pd-sprintnew-inner" id="pd-sprintnew-form" novalidate>
      <div class="row spread pd-editor-head">
        <h3 id="pd-sprintnew-title">` + t(lang, "New sprint", "اسپرینت جدید") + `</h3>
        <button type="button" class="ghost" id="pd-sprintnew-close" aria-label="` + t(lang, "Close", "بستن") + `">` + icon("x") + `</button>
      </div>
      <div id="pd-sprintnew-fields" class="pd-sprintnew-fields">
        <label class="pd-opt">` + t(lang, "Sprint name", "نام اسپرینت") + `
          <input id="pd-sprintnew-name" dir="auto" autocomplete="off" maxlength="80" placeholder="` + t(lang, "e.g. Payments flow", "مثلاً فرآیند پرداخت") + `" aria-label="` + t(lang, "Sprint name", "نام اسپرینت") + `">
        </label>
        <label class="pd-opt">` + t(lang, "Version number", "شمارهٔ نسخه") + `
          <!-- data-no-fa-digits (hib-init's opt-out): a version label is a code-like token
               ("12.1.0" — monospace chip, semantic-versioning conventions) — it stays
               Latin-form even while typing Farsi around it. -->
          <input id="pd-sprintnew-version" dir="auto" autocomplete="off" inputmode="text" maxlength="40" data-no-fa-digits placeholder="` + t(lang, "e.g. 12.1", "مثلاً 12.1") + `" aria-label="` + t(lang, "Version number", "شمارهٔ نسخه") + `">
        </label>
        <label class="pd-opt">` + t(lang, "Description", "توضیح") + `
          <textarea id="pd-sprintnew-desc" rows="6" maxlength="100000" dir="` + dirAttr + `" placeholder="` + t(lang, "What is this sprint about? A sentence now — the full plan lives in the editor.", "این اسپرینت دربارهٔ چیست؟ الان یک جمله — برنامهٔ کامل در ویرایشگر.") + `" aria-label="` + t(lang, "Description", "توضیح") + `"></textarea>
        </label>
        <p class="muted small" id="pd-sprintnew-hint">` + t(lang, "Born as a draft — start it later from the sprint timeline.", "به‌صورت پیش‌نویس ساخته می‌شود — بعداً از تایم‌لاین اسپرینت شروعش کن.") + `</p>
      </div>
      <p class="error" id="pd-sprintnew-error" role="alert" hidden></p>
      <div class="row pd-sprintnew-actions" id="pd-sprintnew-actions">
        <button type="button" class="ghost" id="pd-sprintnew-cancel">` + t(lang, "Cancel", "لغو") + `</button>
        <button type="submit" id="pd-sprintnew-save">` + icon("diamond") + ` <span id="pd-sprintnew-save-label">` + t(lang, "Create sprint", "ساخت اسپرینت") + `</span></button>
      </div>
      <div id="pd-sprintnew-done" class="pd-sprintnew-done" hidden>
        <p class="pd-sprintnew-done-title"><span class="pd-sprintnew-check" aria-hidden="true">✓</span> ` + t(lang, "Sprint created", "اسپرینت ساخته شد") + `</p>
        <p class="pd-sprintnew-done-name" id="pd-sprintnew-done-name" dir="auto"></p>
        <p class="muted small">` + t(lang, "Now write its plan — tasks, decisions, code. Everything is saved as you type.", "حالا برنامه‌اش را بنویس — کارها، تصمیم‌ها، کد. همه‌چیز هم‌زمان با نوشتن ذخیره می‌شود.") + `</p>
        <div class="row pd-sprintnew-actions">
          <button type="button" class="pd-sprintnew-enter" id="pd-sprintnew-enter">` + icon("expand") + ` ` + t(lang, "Enter sprint", "ورود به اسپرینت") + `</button>
          <button type="button" class="ghost" id="pd-sprintnew-done-close">` + t(lang, "Close", "بستن") + `</button>
        </div>
      </div>
    </form>
  </dialog>

  <!-- S33: the FULL-SCREEN sprint editor («ورود به اسپرینت» lands here). A true
       full-bleed dialog (100vw × 100dvh) with a rich-text toolbar (headings, bold,
       italic, strike, bullet/numbered/TASK lists, quote, inline code, LINKS, IMAGES,
       TABLES, dividers, and CODE BLOCKS — the special ask), a live Markdown preview,
       and AUTOSAVE (debounced PATCH /api/sprints/:id {description}). S34 (user request
       2026-09-13): PRIVATE COMMENTS — the «==text== %%note%%» toolbar button + Ctrl+M
       wrap any span of the doc with an author-only note (rationale reminders); the
       preview renders the anchor amber with a hover/tap popover, and the foot toggle
       hides them for a clean read. The task list's checkboxes TOGGLE from the preview
       (each click writes [x]/[ ] back into the source + autosaves). The textarea
       follows the S32 bidi law (locale dir as typing default + unicode-bidi:
       plaintext per line); the preview's fenced blocks render as LTR .t-code islands
       with data-lang labels, identical to task-title code.
       state: which sprint, its name/version chip, and the project title all live in
       project-page.js (openSprintDoc). -->
  <dialog id="pd-sprintdoc-modal" class="dialog pd-sd-full" aria-labelledby="pd-sd-title">
    <div class="pd-sd" id="pd-sd">
      <header class="pd-sd-head">
        <div class="pd-sd-titlewrap">
          <span class="pd-sd-diamond" aria-hidden="true">` + icon("diamond") + `</span>
          <h3 id="pd-sd-title" dir="auto">` + t(lang, "Sprint plan", "برنامهٔ اسپرینت") + `</h3>
          <span class="chip pd-sd-ver" id="pd-sd-ver" dir="auto" hidden></span>
          <span class="muted small pd-sd-project" id="pd-sd-project"></span>
        </div>
        <div class="row pd-sd-headactions">
          <span class="muted small pd-sd-status" id="pd-sd-status" role="status" aria-live="polite"></span>
          <div class="pd-tb pd-sd-tabs" role="group" aria-label="` + t(lang, "Editor view", "نمای ویرایشگر") + `">
            <button type="button" class="pd-tb-btn" id="pd-sd-tab-write" aria-pressed="true">` + t(lang, "Write", "نوشتن") + `</button>
            <button type="button" class="pd-tb-btn" id="pd-sd-tab-preview" aria-pressed="false">` + t(lang, "Preview", "پیش‌نمایش") + `</button>
          </div>
          <button type="button" class="btn small" id="pd-sd-done">` + t(lang, "Done", "تمام") + `</button>
          <button type="button" class="ghost" id="pd-sd-close" aria-label="` + t(lang, "Close", "بستن") + `">` + icon("x") + `</button>
        </div>
      </header>
      <div class="pd-tb pd-sd-tb" role="toolbar" aria-label="` + t(lang, "Formatting", "قالب‌بندی") + `">
        <button type="button" class="pd-tb-btn" data-sb="h2" title="` + t(lang, "Heading (##)", "تیتر (##)") + `" aria-label="` + t(lang, "Heading", "تیتر") + `">H2</button>
        <button type="button" class="pd-tb-btn" data-sb="h3" title="` + t(lang, "Subheading (###)", "تیتر فرعی (###)") + `" aria-label="` + t(lang, "Subheading", "تیتر فرعی") + `">H3</button>
        <button type="button" class="pd-tb-btn" data-sb="bold" title="` + t(lang, "Bold (**text**)", "پررنگ (**متن**)") + `" aria-label="` + t(lang, "Bold", "پررنگ") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M7 5h6a3.5 3.5 0 1 1 0 7H7zM7 12h7a3.5 3.5 0 1 1 0 7H7z"/></svg></button>
        <button type="button" class="pd-tb-btn" data-sb="italic" title="` + t(lang, "Italic (*text*)", "کج (*متن*)") + `" aria-label="` + t(lang, "Italic", "کج") + `"><span class="pd-sd-ital" aria-hidden="true">I</span></button>
        <button type="button" class="pd-tb-btn" data-sb="strike" title="` + t(lang, "Strikethrough (~~text~~)", "خط‌خورده (~~متن~~)") + `" aria-label="` + t(lang, "Strikethrough", "خط‌خورده") + `"><span class="pd-sd-strike" aria-hidden="true">S</span></button>
        <button type="button" class="pd-tb-btn" data-sb="list" title="` + t(lang, "Bullet list", "بولت") + `" aria-label="` + t(lang, "Bullet list", "بولت") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M9 6h12M9 12h12M9 18h12"/><circle cx="4.5" cy="6" r="1.3" fill="currentColor"/><circle cx="4.5" cy="12" r="1.3" fill="currentColor"/><circle cx="4.5" cy="18" r="1.3" fill="currentColor"/></svg></button>
        <button type="button" class="pd-tb-btn" data-sb="num" title="` + t(lang, "Numbered list", "لیست شماره‌دار") + `" aria-label="` + t(lang, "Numbered list", "لیست شماره‌دار") + `"><span aria-hidden="true">1.</span></button>
        <button type="button" class="pd-tb-btn" data-sb="task" title="` + t(lang, "Task list (- [ ] task — clickable in preview)", "لیست کار (- [ ] کار — در پیش‌نمایش تیک‌خورده)") + `" aria-label="` + t(lang, "Task list", "لیست کار") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="4.5" y="4.5" width="15" height="15" rx="3"/><path d="m7.6 12.3 3 3 5.6-6.2"/></svg></button>
        <button type="button" class="pd-tb-btn" data-sb="quote" title="` + t(lang, "Quote (&gt; text)", "نقل‌قول (&gt; متن)") + `" aria-label="` + t(lang, "Quote", "نقل‌قول") + `"><span class="pd-sd-quote" aria-hidden="true">❝</span></button>
        <button type="button" class="pd-tb-btn" data-sb="inline" title="` + t(lang, "Inline code (`code`)", "کد درون‌خطی (`کد`)") + `" aria-label="` + t(lang, "Inline code", "کد درون‌خطی") + `"><code class="pd-sd-inlineg" aria-hidden="true">&lt;/&gt;</code></button>
        <button type="button" class="pd-tb-btn pd-sd-codebtn" data-sb="code" title="` + t(lang, "Code block (```…```) — the special place for code", "بلوک کد (```…```) — جای مخصوص کد") + `" aria-label="` + t(lang, "Code block", "بلوک کد") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="m8 6-6 6 6 6M16 6l6 6-6 6"/></svg> ` + t(lang, "Code", "کد") + `</button>
        <button type="button" class="pd-tb-btn" data-sb="link" title="` + t(lang, "Link [text](https://…)", "پیوند [متن](https://…)") + `" aria-label="` + t(lang, "Link", "پیوند") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M10 14a5 5 0 0 0 7 0l3-3a5 5 0 0 0-7-7l-1.2 1.2"/><path d="M14 10a5 5 0 0 0-7 0l-3 3a5 5 0 0 0 7 7l1.2-1.2"/></svg></button>
        <button type="button" class="pd-tb-btn" data-sb="img" title="` + t(lang, "Image ![alt](https://…)", "تصویر ![توضیح](https://…)") + `" aria-label="` + t(lang, "Image", "تصویر") + `">` + icon("image") + `</button>
        <button type="button" class="pd-tb-btn" data-sb="table" title="` + t(lang, "Table (| col | col |)", "جدول (| ستون | ستون |)") + `" aria-label="` + t(lang, "Table", "جدول") + `"><svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="3.5" y="5" width="17" height="14" rx="2"/><path d="M3.5 9.5h17M9.5 9.5V19M15 9.5V19"/></svg></button>
        <button type="button" class="pd-tb-btn" data-sb="hr" title="` + t(lang, "Divider (---)", "جداکننده (---)") + `" aria-label="` + t(lang, "Divider", "جداکننده") + `"><span aria-hidden="true">—</span></button>
        <!-- S34 (user request 2026-09-13): PRIVATE COMMENTS — «==text== %%note%%» wraps any
             part of the doc with a note only the author reads in preview (hover/tap the
             amber anchor). The toggle in the foot hides them for a clean read. -->
        <button type="button" class="pd-tb-btn pd-sd-notebtn" data-sb="note" title="` + t(lang, "Comment (==text== %%note%%) — visible only to you", "دیدگاه (==متن== %%یادداشت%%) — فقط خودت می‌بینی") + `" aria-label="` + t(lang, "Comment", "دیدگاه") + `">` + icon("message") + ` ` + t(lang, "Comment", "دیدگاه") + `</button>
      </div>
      <div class="pd-sd-main" id="pd-sd-main" data-view="write">
        <textarea id="pd-sd-text" dir="` + dirAttr + `" autocomplete="off" spellcheck="true" aria-label="` + t(lang, "Sprint plan text", "متن برنامهٔ اسپرینت") + `" placeholder="` + t(lang, "Write the sprint plan… headings, lists, decisions — and code blocks for the code.", "برنامهٔ اسپرینت را بنویس… تیتر، لیست، تصمیم — و بلوک کد برای کد.") + `"></textarea>
        <div class="pd-sd-preview" id="pd-sd-preview" dir="auto" aria-label="` + t(lang, "Preview", "پیش‌نمایش") + `"></div>
      </div>
      <footer class="pd-sd-foot">
        <span class="muted small pd-sd-kbd">` + t(lang, "Ctrl+B bold · Ctrl+I italic · Ctrl+M comment · Tab indents inside code", "Ctrl+B پررنگ · Ctrl+I کج · Ctrl+M دیدگاه · Tab تورفتگی داخل کد") + `</span>
        <span class="grow"></span>
        <!-- S34: show/hide the doc's private comments (==…== %%…%%) + their count. Toggling
             off gives the clean read — anchors render as plain text, notes vanish. -->
        <button type="button" class="pd-tb-btn pd-sd-notesbtn" id="pd-sd-notes" aria-pressed="true" title="` + t(lang, "Show or hide your private comments", "نمایش/پنهان‌کردن دیدگاه‌های خصوصی") + `" aria-label="` + t(lang, "Toggle comments", "دیدگاه‌ها") + `">` + icon("eye") + ` <span id="pd-sd-notes-label">` + t(lang, "Comments", "دیدگاه‌ها") + `</span></button>
        <span class="muted small" id="pd-sd-count"></span>
      </footer>
    </div>
  </dialog>`)
	return b.String()
}
