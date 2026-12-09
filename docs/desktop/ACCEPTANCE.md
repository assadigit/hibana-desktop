# Hibana desktop — the owner acceptance round (ACCEPTANCE.md)

> Spec §14.7: **optional, 5 minutes, not blocking.** Everything in this list is
> already proven by the automated suites (the parity walk of session S30 walked
> every `PARITY.md` row against its evidence). This page exists so Ali can
> *see* the finished app with his own eyes, on his own Windows PC, in five
> minutes. If any step behaves differently than described, nothing needs to be
> reinstalled and nothing is lost — just tell the agent what you saw.

**Before you start:** let the app update itself to the R4 release
(v0.1.78-desktop or newer). Open the app, click the **Update** button on the
toolbar if it shows one (or Settings → Desktop → *Update app* → *Check for
updates*), and let it restart. Then sign in as usual and keep the app open.

## The ten steps

1. **Turn off your internet** (Wi-Fi off, or unplug the cable). Click anywhere
   in the app — it keeps working. You are now on the app's offline copy.

2. **Kanban:** open the Kanban board and add a task — click the board's add
   spot, type a title like `offline test`, press Enter. The card appears with
   a small **waiting-to-send** badge on it.

3. **To-do:** open To-do from the left rail. Add one task, for example
   `offline to-do test`. It appears in its quadrant with the same badge.

4. **Notes:** open Notes. Add one **quick note** (a couple of words) and one
   **notebook note** (New note inside a folder, a couple of words). Both save
   instantly.

5. **Ideas:** open Ideas. Add a spark — one line, `offline idea test`. It
   lands in the list.

6. While still offline, look at the **toolbar**: the count badge shows the
   waiting items and the quiet status line says they are **waiting to send**.
   No error, no lost edit, everything visible.

7. **The Idea hotkey:** press **Ctrl+Alt+H** (the default) from anywhere in
   Windows — the small quick-capture window opens on top. Type a line, press
   **Enter** — it saves (to your offline Ideas) and the window closes by
   itself.

8. **The sticky-note hotkey:** press **Ctrl+Alt+N** (the default). The sticky
   capture opens. Type a line, press **Enter** — saved to your offline Notes.

9. **Turn your internet back on.** Within a few seconds the badges count down
   to zero and the quiet line says everything is saved (the **Sync** button
   forces it immediately if you are impatient). Then open **hibana.ir** in a
   browser: every task, to-do, note and idea you just made is there.

10. **Settings and the rest:** open **Settings** (the gear, or Ctrl+,) — the
    **Desktop** card sits at the top (Sync, Update app, Hotkeys, account,
    language, theme); the **Hotkeys** section shows both shortcuts and lets
    you change them. Then open **Dashboard** from the left rail — the live
    widgets load through the built-in gateway.

## What each step proves

| Steps | What they prove |
|---|---|
| 1–6 | The four offline areas (Kanban, To-do, Notes, Ideas) really work with no internet, edits included — the whole point of the port |
| 7–8 | The two global capture hotkeys work from outside the app |
| 9 | The automatic sync: offline edits drain to the cloud the moment the internet returns, nothing lost, nothing duplicated |
| 10 | The desktop-only settings, the hotkeys editor, and every online page (Dashboard and the rest) inside the same window |

*(Optional bonus: switch language to Farsi in Settings — the whole app flips
to RTL, offline pages included; and dark mode follows your Windows theme.)*
