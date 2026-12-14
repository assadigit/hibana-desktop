# Hibana desktop — Owner acceptance (ACCEPTANCE.md)

**v3 — the certification round (M20, 2026-12-15).** The steps Ali can do on his
own Windows PC (spec §14.7 + offline-1to1 §3.5-2 — optional, ~15 minutes,
**not blocking**: everything below is already proven by the automated suites;
this is the human round that closes the D2 interactive arm of the parity audit).
No terminal, no technical steps — if your installed app is already running,
let it update first (the ✕ button hides it to the tray; quit it fully from the
tray's right-click → Quit before installing).

v3 keeps all twelve v2 steps and adds the arms the closed ladder shipped after
v2: **the two boards offline** (Canvas and the whiteboard: open, place a
sticky with Wi-Fi off, watch it converge after), **the reports + client-work
pages offline**, and **the Gallery offline story** (the cached tiles render,
the uncached tile shows the bilingual connect-to-sync card, the delete works,
the fill happens on reconnect). The new/changed steps are marked **[new]** /
**[changed]**.

## Before you start

- You are on Windows 10/11 with internet, signed into your hibana.ir
  account (the installer from the latest release: `hibana-amd64-installer.exe`
  from <https://github.com/assadigit/hibana-desktop/releases/latest> — it also
  installs over the old Kanban-only app in place, same login, same data).
- Know how to turn Wi-Fi off and back on (the Wi-Fi quick tile in the
  notification area, or airplane mode).
- The left rail inside the app has the areas as buttons: **To-do (کارها)**,
  **Kanban (کانبان)**, **Ideas (ایده‌ها)**, **Notes (یادداشت‌ها)** — plus
  **Dashboard (پیشخوان)** and **Settings (تنظیمات)**. The newer areas ride the
  same rail: **Canvas (بوم)**, **Notebook (برگه یادداشت — the whiteboard)**,
  **Clients (مشتری‌ها)**, **Reports (گزارش‌ها)** and **Gallery (نگارخانه)**
  (some sit under the "More" menu depending on window height). The app opens
  in EN or FA exactly like the website; switch any time from Settings.
- The **⊕** button is the round floating button at the bottom edge of the
  to-do, notes and ideas pages — it opens the quick-capture menu (a quick
  note, an idea, a project).

## The fifteen steps

1. **Open the app and sign in.** The sign-in card appears; use your
   hibana.ir email + password. The Kanban board loads immediately — that
   board is embedded in the app itself. Then open **Dashboard** from the
   board toolbar (or the rail) and click two or three other pages
   (Projects, Calendar, Gallery) to confirm the whole website works inside
   the same window.

2. **[new] The offline boot — straight into the board.** Quit the app fully
   (tray right-click → Quit). Turn Wi-Fi OFF. Now open the app again:
   it opens straight into your Kanban board — no login card, no error
   page — and your recent tasks, to-dos, notes and ideas are all there to
   read and edit. That is the point of the whole program: your data lives
   on this computer too, and a signed-in copy of you is already on it.
   (If the app ever can't prove who you are AND the internet is gone, it
   says so honestly — it never pretends.)

3. **Kanban offline.** With Wi-Fi still off, open **Kanban** and add a
   simple task to any lane (type in the composer, press Enter). Drag it to
   another lane. Mark it complete with its checkbox. Notice the little
   pending pill on the card and the count on the **Sync** button — the app
   is holding your edits until the internet returns. Nothing is lost.

4. **To-do offline.** Open **To-do** (the four quadrants) and add one
   to-do in any quadrant — a title, maybe a due date. It saves instantly;
   the page is fully usable with no internet.

5. **Notes and Ideas offline.** Open **Notes** and add a quick note (any
   text). Then open **Ideas** and add one idea (a title and a line of
   text). Both save instantly offline.

6. **[new] The keyboard chrome.** On any page: press **Ctrl+K** — a search
   palette opens ("Type to search…"); type a few letters of anything you
   own (a project, a note) to see it filter; press **Esc** to close. Press
   **Ctrl+.** (period) — the page dims into **zen mode** with a small exit
   pill; press **Esc** to leave it. Press **g**, then quickly **k** — you
   jump to the Kanban. The other g-keys: **g t** To-do, **g o** Notes,
   **g s** Ideas, **g e** Settings (press **g** and watch the little "g…"
   hint pill; the letter after it decides where you go — a page a second,
   then it cancels by itself). None of these fire while you are typing in
   a box.

7. **[new] The ⊕ quick-capture button (the FAB), offline.** With Wi-Fi
   still off, open **To-do** and press the **⊕** button at the bottom
   edge. From its menu add: one **quick note** (a line of text → it
   saves), one **idea** (a title + a line → it saves), and one **project**
   (a name → it saves). All three land offline — the little pending
   counters note them, and they sync in step 11 like everything else.

8. **[new] The two boards offline — Canvas and the whiteboard.** Wi-Fi
   still off. Open **Canvas (بوم)**: your board opens as a full offline
   page — every element you know renders from the copy of the board on
   this computer. Place a sticky note (or drag any element) and give it a
   moment — it saves offline and the pending pill marks it, exactly like
   the areas above. Then open **Notebook (برگه یادداشت — the
   whiteboard)**: the same story — the sheet renders offline and an edit
   (a sticky, a move) commits and saves with no internet.

9. **[new] Reports and Clients offline.** Wi-Fi still off. Open
   **Reports (گزارش‌ها)**: the snapshot cards (task analytics, sprint
   velocity), the activity chart, the 91-day heatmap and the timeline feed
   all render from your local copy — your real data, no internet. Then
   open **Clients (مشتری‌ها)**: the client cards with their tasks and
   payments render offline from the same local copy, and toggling a
   task/payment or quick-adding queues like every other offline write
   (the pending pill again).

10. **[new] The Gallery offline story.** Wi-Fi still off. Open
    **Gallery (نگارخانه)**: the page itself loads offline and lists your
    pictures from the local copy. Tiles this computer has already served
    render as pictures (the on-demand cache); a picture this computer has
    never loaded shows the honest placeholder card that asks you to
    connect to the internet and sync (it is bilingual — it speaks your
    app's language). Deleting a picture offline works — it queues like
    every other write. Nothing here pretends: uncached is uncached, said
    plainly.

11. **[changed] Turn Wi-Fi back ON — and do nothing.** Watch for a few
    seconds: without pressing anything, the pending pills fade, the Sync
    count drops to zero, and the quiet status line says everything is
    synced — the app noticed the internet came back by itself. (This is
    the hands-off convergence; the **Sync** button still works if you ever
    want it.) Then check the **2-second ship**: with Wi-Fi on, add one more
    task in Kanban and watch its pending pill clear on its own within a
    couple of seconds. While online, open **Gallery** once more and click
    through a few tiles — each viewed picture fills into the local cache,
    so it renders offline next time. Finally, open
    <https://hibana.ir> on your phone or another browser, sign in, and see
    today's edits there — the task, to-do, note, idea, project, the board
    edits, the client toggle and the deleted picture: the sync worked
    everywhere at once.

12. **Press the Idea hotkey: `Ctrl+Alt+H`.** From anywhere in Windows (the
    desktop, a browser, another app), press `Ctrl+Alt+H`. A small capture
    window pops up over everything (always on top). Type a one-line idea,
    press **Enter** — it is saved into Ideas with no clicks. The window is
    gone the moment it saves.

13. **Press the Sticky-note hotkey: `Ctrl+Alt+N`.** The same window opens
    on the sticky-note surface. Type a short note, press **Enter** — saved
    into Notes. (Tip: inside the capture window, **Tab** flips between the
    idea and the sticky-note surfaces.)

14. **Open Settings → the Desktop card.** In the app, open **Settings**
    (the gear in the rail). At the very top sits the app's own Desktop
    section. Look at **Hotkeys**: it shows both combos; press the **Test**
    button on one of them — the capture window opens again (that same
    hotkey, fired by hand). Change a combo by clicking the chip and pressing
    a different key combination (e.g. add Shift), then **Reset** it back.
    Nothing here needs the internet.

15. **Finish with a round-trip.** Sign out (Settings → Account, or the
    rail's sign-out), sign back in — your data returns from the mirror and
    the server. Then close the app with ✕ (it hides to the tray), reopen
    it from the tray icon, and confirm you land straight back on the board,
    still signed in.

## If anything misbehaves

Nothing in these steps should fail — every step's behavior is already
covered by the automated batteries in CI (`docs/desktop/PROGRESS.md` has the
full record; `docs/desktop/PARITY.md` maps each feature to its test; the
post-ladder certification statement — addendum v2 — and its ruled-out
register live in `docs/desktop/FINAL-REPORT.md`). If a step does misbehave,
it is a finding, not user error: note what step number, what you did, and
what you saw, and paste it to the next agent session —
`HIBANA-DESKTOP-START-PROMPT.md` at the repo root starts one.
