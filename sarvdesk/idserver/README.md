# Sarvdesk ID server and relay

The official [rustdesk-server](https://github.com/rustdesk/rustdesk-server) (AGPL-3.0) at the commit in
`build.sh`, with two small patches:

- `idserver.patch`: with `SARVDESK_SIGN_IN_URL` set, a session starts only when the API confirms the
  technician's sign-in and access to that computer, asked anew for each session. It also tells the API the address
  that the computer is connected from, so the API can refuse computers that are blocked, not approved, or outside
  the allowed networks. If the API does not answer, nobody gets in. It also adds
  the encrypted handshake that signed-in apps use, sends sessions within one network over the relay when
  `ALWAYS_USE_RELAY=Y`, and no longer calls RustDesk's update server.
  With `SARVDESK_RELAY_PERMITS` set for both programs, the relay carries only sessions that the ID server allowed.
  Our apps register by HTTPS through Caddy (`/ws/id`, and `/ws/relay` for sessions), because some networks drop
  what they do not know. The connection stays open. An encrypted TCP connection to port 21116 works the same way.
- `protocol.patch`: the message fields that this handshake needs.

`test_idserver.py` runs both programs and checks this.
