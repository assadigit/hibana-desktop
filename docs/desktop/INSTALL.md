# Hibana desktop — Install & first run (updated at R4)

> The finished app (Release **R4**) is the **full Hibana on Windows**: every
> page of hibana.ir works inside the window through the built-in gateway, and
> the four areas — **Kanban, To-do, Notes, Ideas** — work **fully offline,
> edits included**, syncing automatically when the internet returns. Two
> global hotkeys (Idea + sticky note) capture from anywhere in Windows.

## 1. Pick an artifact and install

Every GitHub release carries **two ways to install** plus a checksums file
(the lane always ships both, so either choice is supported):

| Artifact | What it is | Best for |
|---|---|---|
| `hibana-amd64-installer.exe` (NSIS) | the classic Windows installer — installs to `%LOCALAPPDATA%\hibana\`, Start Menu shortcut, uninstaller included | the normal choice |
| `hibana-portable-<version>.zip` | a plain zip — extract anywhere, run `hibana.exe`; data lives **next to the exe** in `data\` | USB sticks, no-installer machines, trying it out |

**Verify the download first** if you like: `checksums.txt` in the release
lists the SHA-256 of every artifact — `Get-FileHash .\hibana-amd64-installer.exe`
in PowerShell should match the line for your file.

**If you are on the old Kanban-only app (v0.1.64 / v0.1.66 from the
`hibana-kanban` line):** those installs watch the old repo for updates by
design (the maintenance line). To move to the full app, simply download and
run the **installer above — it installs over the same app identity in
place** (same data folder, same login: nothing to migrate, nothing to
re-enter). The old copy updates itself no further.

## 2. First run — sign in

- **Portable zip only:** if Windows SmartScreen warns on first launch
  (unsigned binary), choose *More info → Run anyway*.
- The window opens on the **sign-in card**. Sign in with your **hibana.ir
  account** (the same email + password as the website). Creating an account
  (invite code) and forgot-password both work from links **on the card
  itself** — they open the site's own signup/reset pages inside the window.
- Once signed in, the **Kanban board loads immediately** (it is embedded in
  the app). To reach the rest of Hibana, click **Dashboard** — the first
  button in the board's toolbar. It opens the site's dashboard inside the
  same window through the app's own secure gateway, and from there the
  site's left rail takes you to every other page — Projects, Calendar,
  Canvas, Whiteboard, Gallery, Archive, Reports, Notifications, Clients,
  Tasks, Settings — all live from the site. The rail's Kanban entry brings
  you back to the board.
- Your session is remembered: close and reopen the app and you land
  straight on the board, no re-login (until you sign out, or the server
  session expires after 30 days of inactivity — then the sign-in card
  returns; signing back in takes one step).

## 3. What works offline, and what needs the internet

- **Fully offline (edits included):** the four areas — **Kanban** (tasks,
  labels, sprints, strategies, screenshots), **To-do** (recurrence, journal,
  archive), **Notes** (quick/sticky notes + the notebook/vault) and **Ideas**
  (sparks, folders, images). Everything you change offline is saved locally
  first, shows a small waiting-to-send badge, and syncs by itself the moment
  the internet returns (the **Sync** button forces it immediately). If the
  cloud changed the same thing while you were offline, the item lands in the
  Sync sheet's **Needs your attention** list — your edit is never silently
  lost.
- **Two capture hotkeys:** **Ctrl+Alt+H** (an instant Idea) and
  **Ctrl+Alt+N** (an instant sticky note) work from anywhere in Windows,
  online or offline; both can be changed in Settings → Desktop → Hotkeys.
- **Needs the internet:** every other page (Dashboard, Projects, Calendar,
  Canvas, Whiteboard, Gallery, Archive, Reports, Notifications, Clients,
  Tasks, Settings) loads live from the site through the gateway. If the
  connection drops while you're on one, the page shows the **offline
  banner** ("this page needs the internet"); if you navigate to such a page
  with no connection, the app shows its bundled **offline page** with
  buttons to the offline areas. The connection coming back is enough — the
  pages recover on the next click or reload.
- **Nothing is lost** by going offline mid-session — nothing local is
  deleted; the next online round picks up where the site left off.

## 4. Day-to-day bits worth knowing

- **The ✕ button hides the window to the tray** (the Hibana icon by the
  clock) — the app keeps running. Left-click the tray icon to bring it
  back; right-click offers Open, the close-to-tray toggle, Start with
  Windows, and **Quit** (the real exit).
- **Start Menu + Start with Windows** are set up automatically on first
  launch (per-user, no admin prompt); the toggle lives in the tray menu
  and the Settings sheet.
- **Updates:** the app checks GitHub on launch and every 2 hours. When a
  new release appears, the **Update button shows on the toolbar** — click
  it, the app downloads the portable zip, verifies its checksum, replaces
  itself and restarts — **your data and login survive the update** (that
  whole path is what the R1 release gate proved end-to-end). A manual
  *Check for updates* also lives in Settings → Desktop → *Update app*.
- **Settings → Desktop** (the desktop-only card at the top of the site's
  Settings page inside the app) holds the desktop's own rows: Sync, Update
  app, optional GitHub access token (for a private-repo future), login
  state, language (EN/FA), and theme.
- **Language & theme:** switch EN/FA and light/dark from Settings (or the
  tray) — the choice persists and applies to the whole app, web pages
  included.
- **Sign out** wipes the local account data (the app's own rows) — use it
  before lending the machine; the website account itself is untouched.

## 5. Where things live

| Mode | Data folder | What's in it |
|---|---|---|
| Installed | `%LOCALAPPDATA%\hibana\` | session, the local mirror, logs, staged updates |
| Portable | `data\` next to `hibana.exe` | same contents, travels with the folder |

The two modes **never mix** (the choice locks on first launch). Uninstalling
the installed build removes the program; the data folder can be deleted
manually afterwards if you want a clean slate.
