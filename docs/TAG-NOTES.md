Desktop 0.1.68 — auto-release: every update to main ships a release.

Changes since v0.1.67-desktop:

- auth: 6-digit OTP password recovery — the desktop half of migration 0076 (house rule: every web change lands here too) — RecoverRequest/RecoverConfirm Go bindings (the Login contract at the OTP flow; confirm adopts the fresh session via the shared finalizeSignIn so the gate auto-login reloads), the login-gate recovery card (email → one-step code+new password, EN/FA pairs, back link) generated ONLY through sync-island.mjs (pin 53315f85 unchanged), + the five mirrored bindings tests

Embedded web island: hibana-source 53315f85 (v0.4.1.65). Sign in with your hibana.ir account; once you sign in, the kanban loads, and a live session boots straight to the board. See checksums.txt.
