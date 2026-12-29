# Sarvdesk

Sarvdesk is a modified version of [RustDesk](https://github.com/rustdesk/rustdesk) 1.5.5, under the same AGPL-3.0 license.

| Path | What it holds |
|---|---|
| `sarvdesk/editions/` | One file per app: `support` (receives only, one-time password and a click), `unattended` (receives only, its own password) and `technician` (connects only) |
| `sarvdesk/servers/` | The server built into the app. The key here is the public one. |
| `sarvdesk/idserver/` | Our ID server and relay: the official ones, plus the sign-in rule |
| `sarvdesk/api/`, `sarvdesk/panel/`, `sarvdesk/server/` | The admin panel, its server and the installer |
| `sarvdesk/brand/icon.svg` | Source of every icon |
| `src/sarvdesk.rs` | Applies the edition and server chosen when the app is compiled |
| `.github/workflows/sarvdesk-windows.yml` | Builds the Windows apps on each push to `sarvdesk` |

Never commit `id_ed25519` (the server's private key), passwords or signing certificates. This repository is public.
