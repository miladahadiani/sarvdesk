# Sarvdesk API server

A modified copy of [rustdesk-api](https://github.com/lejianwen/rustdesk-api) (MIT, see `LICENSE`), from commit `c5687e1`.
The original documentation is in `README_EN.md`.

Changes:

- Two-factor sign-in with an authenticator app for local users, in the panel and in the app.
  Required by default. `RUSTDESK_API_APP_REQUIRE_2FA=false` makes it optional.
- An address that is blocked after too many failures can no longer sign in. The original marked it but let it continue.
- Session tokens come from a secure random source instead of the user name and the time.
- `apimain reset-2fa <username>` removes a lost authenticator app.

`../../.github/workflows/sarvdesk-api.yml` builds the server and runs `test_e2e.py`
against the original server's image, including an upgrade of its database.
