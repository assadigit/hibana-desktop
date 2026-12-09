# Hibana desktop — Owner acceptance (ACCEPTANCE.md)

The ten numbered steps Ali can do on his own Windows PC (spec §14.7 —
optional, ~5 minutes, **not blocking**: everything below is already proven by
the automated suites; this is the human round that closes the D2 interactive
arm of the parity audit, S30). No terminal, no technical steps — if your
installed app is already running, let it update first (the ✕ button hides it
to the tray; quit it fully from the tray's right-click → Quit before
installing).

## Before you start

- You are on Windows 10/11 with internet, signed into your hibana.ir
  account (the installer from the latest release: `hibana-amd64-installer.exe`
  from <https://github.com/assadigit/hibana-desktop/releases/latest> — it also
  installs over the old Kanban-only app in place, same login, same data).
- Know how to turn Wi-Fi off and back on (the Wi-Fi quick tile in the
  notification area, or airplane mode).
- The left rail inside the app has the areas as buttons: **To-do (کارها)**,
  **Kanban (کانبان)**, **Ideas (ایده‌ها)**, **Notes (یادداشت‌ها)** — plus
  **Dashboard (پیشخوان)** and **Settings (تنظیمات)**. The app opens in EN or
  FA exactly like the website; switch any time from Settings.

## The ten steps

1. **Open the app and sign in.** The sign-in card appears; use your
   hibana.ir email + password. The Kanban board loads immediately — that
   board is embedded in the app itself. Then open **Dashboard** from the
   board toolbar (or the rail) and click two or three other pages
   (Projects, Calendar, Gallery) to confirm the whole website works inside
   the same window.

2. **Turn Wi-Fi OFF** (or unplug the network cable). Stay in the app.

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

6. **Turn Wi-Fi back ON.** Wait a few seconds (or click the **Sync**
   button once) and watch: the pending pills clear, the Sync count drops to
   zero, the quiet status line says everything is synced. Open
   <https://hibana.ir> in your phone or another browser, sign in, and see
   the same task, to-do, note and idea there — the sync worked.

7. **Press the Idea hotkey: `Ctrl+Alt+H`.** From anywhere in Windows (the
   desktop, a browser, another app), press `Ctrl+Alt+H`. A small capture
   window pops up over everything (always on top). Type a one-line idea,
   press **Enter** — it is saved into Ideas with no clicks. The window is
   gone the moment it saves.

8. **Press the Sticky-note hotkey: `Ctrl+Alt+N`.** The same window opens
   on the sticky-note surface. Type a short note, press **Enter** — saved
   into Notes. (Tip: inside the capture window, **Tab** flips between the
   idea and the sticky-note surfaces.)

9. **Open Settings → the Desktop card.** In the app, open **Settings**
   (the gear in the rail). At the very top sits the app's own Desktop
   section. Look at **Hotkeys**: it shows both combos; press the **Test**
   button on one of them — the capture window opens again (that same
   hotkey, fired by hand). Change a combo by clicking the chip and pressing
   a different key combination (e.g. add Shift), then **Reset** it back.
   Nothing here needs the internet.

10. **Finish with a round-trip.** Sign out (Settings → Account, or the
    rail's sign-out), sign back in — your data returns from the mirror and
    the server. Then close the app with ✕ (it hides to the tray), reopen
    it from the tray icon, and confirm you land straight back on the board,
    still signed in.

## If anything misbehaves

Nothing in these steps should fail — every step's behavior is already
covered by the automated batteries in CI (`docs/desktop/PROGRESS.md` has the
full record; `docs/desktop/PARITY.md` maps each feature to its test). If a
step does misbehave, it is a finding, not user error: note what step number,
what you did, and what you saw, and paste it to the next agent session —
`HIBANA-DESKTOP-START-PROMPT.md` at the repo root starts one.
