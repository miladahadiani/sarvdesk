# Sarvdesk API server

A modified copy of [rustdesk-api](https://github.com/lejianwen/rustdesk-api) (MIT, see `LICENSE`), from commit `c5687e1`.
The original documentation is in `README_EN.md`.

Changes:

- Two-factor sign-in with an authenticator app for local users, in the panel and in the app.
  Required by default. `RUSTDESK_API_APP_REQUIRE_2FA=false` makes it optional.
- Alerts in the panel and by email over SMTP.
- Encrypted backups, on a schedule and by email, with `apimain open-backup` to read them.
- A public page at `/download` with the newest support app, uploaded in the panel.
- Messages from the download page and help requests from the app (`/api/help`), in one inbox.
- Ubuntu updates, carried out by `sarvdesk/server/sarvdesk-host.py` outside the container.
- The state of the server: processor, memory, disk and services.
- Session tokens come from a secure random source instead of the user name and the time.
- `apimain reset-2fa <username>` removes a lost authenticator app.

`../../.github/workflows/sarvdesk-api.yml` builds the server and runs `test_e2e.py`
against the original server's image, including an upgrade of its database.
