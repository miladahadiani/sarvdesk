"""Runs the built server inside the original image, on a database the original server made.

    python3 test_e2e.py ./apimain
"""
import base64, concurrent.futures, hashlib, hmac, json, os, shutil, socketserver, struct, subprocess, sys, tempfile, threading, time
import email, email.header
import urllib.error, urllib.request

IMAGE = os.environ.get("API_IMAGE", "lejianwen/rustdesk-api:latest")
BINARY = os.path.abspath(sys.argv[1])
BASE = "http://127.0.0.1:21114"
PASSWORD, TECH_PASSWORD = "e2e-admin-pass", "e2e-tech-pass"
passed = 0


def check(name, ok, detail=""):
    global passed
    if not ok:
        print(f"FAIL  {name}  {detail}")
        subprocess.run(["docker", "logs", "--tail", "40", "api"])
        sys.exit(1)
    passed += 1
    print(f"ok    {name}")


def call(path, body=None, token=None, app=False, ip=None):
    headers = {"content-type": "application/json", "accept-language": "en"}
    if token:
        headers["authorization" if app else "api-token"] = f"Bearer {token}" if app else token
    if ip:
        headers["x-forwarded-for"] = ip
    req = urllib.request.Request(BASE + path, None if body is None else json.dumps(body).encode(), headers)
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            return r.status, json.loads(r.read() or b"{}")
    except urllib.error.HTTPError as e:
        raw = e.read()
        try:
            return e.code, json.loads(raw)
        except ValueError:
            return e.code, {"raw": raw.decode(errors="replace")}


def docker(*args):
    return subprocess.run(["docker", *args], check=True, capture_output=True, text=True).stdout


def start(data, ours, *env):
    subprocess.run(["docker", "rm", "-f", "api"], capture_output=True)
    args = ["run", "-d", "--name", "api", "--network", "host", "-v", f"{data}:/app/data", "-e", "RUSTDESK_API_LANG=en",
            "-e", "RUSTDESK_API_GIN_TRUST_PROXY=127.0.0.1"]
    for e in env:
        args += ["-e", e]
    if ours:
        args += ["-v", f"{BINARY}:/app/apimain:ro"]
    docker(*args, IMAGE)
    for _ in range(60):
        try:
            call("/api/version")
            return
        except OSError:
            time.sleep(0.5)
    check("server starts", False)


def totp(secret, steps=0):
    key = base64.b32decode(secret + "=" * (-len(secret) % 8))
    mac = hmac.new(key, struct.pack(">Q", int(time.time()) // 30 + steps), hashlib.sha1).digest()
    o = mac[-1] & 15
    return f"{(struct.unpack('>I', mac[o:o + 4])[0] & 0x7fffffff) % 10**6:06d}"


def fresh_step():
    """Waits for the next code, because each one works once."""
    now = int(time.time()) // 30
    while int(time.time()) // 30 == now:
        time.sleep(0.5)
    time.sleep(1)


def login(user, password, **kw):
    return call("/api/admin/login", {"username": user, "password": password, "platform": "linux"}, **kw)[1]


def second(challenge, code, **kw):
    return call("/api/admin/login/2fa", {"challenge": challenge, "code": code, "platform": "linux"}, **kw)[1]


def app_login(user, password, device="123456789", **extra):
    return call("/api/login", {"username": user, "password": password, "id": device, "uuid": "dXVpZA==", "type": "account",
                               "deviceInfo": {"os": "windows", "type": "client", "name": "PC"}, **extra})


def app_second(secret, code, device="123456789", user="tech"):
    return call("/api/login", {"username": user, "secret": secret, "tfaCode": code, "verificationCode": code, "id": device,
                               "uuid": "dXVpZA==", "type": "email_code", "deviceInfo": {"os": "windows", "type": "client", "name": "PC"}})


class Mailbox(socketserver.StreamRequestHandler):
    mails = []

    def handle(self):
        say = lambda t: self.wfile.write(t.encode() + b"\r\n")
        say("220 test")
        to = []
        for raw in self.rfile:
            line = raw.decode().strip()
            if line.upper().startswith("RCPT"):
                to.append(line.split("<")[1].split(">")[0])
            if line.upper() == "DATA":
                say("354 go")
                lines = []
                while (l := self.rfile.readline()) != b".\r\n":
                    lines.append(l)
                m = email.message_from_bytes(b"".join(lines))
                self.mails.append((to, str(email.header.make_header(email.header.decode_header(m["subject"]))), m.get_payload(decode=True).decode()))
            if line.upper() == "QUIT":
                say("221 bye")
                return
            say("250 ok")


def mail(subject, seconds=8):
    """The first new mail with this in its subject."""
    for _ in range(seconds * 5):
        for m in list(Mailbox.mails):
            if subject in m[1]:
                Mailbox.mails.remove(m)
                return m
        time.sleep(0.2)


data = tempfile.mkdtemp()
try:
    # The original server creates the database, with an admin, a technician and open sessions.
    start(data, False)
    docker("exec", "api", "./apimain", "reset-admin-pwd", PASSWORD)
    old = login("admin", PASSWORD)["data"]["token"]
    r = call("/api/admin/user/create", {"username": "tech", "password": TECH_PASSWORD, "group_id": 1, "is_admin": False, "status": 1}, old)[1]
    tech_id = next(u["id"] for u in call("/api/admin/user/list?page=1&page_size=10", token=old)[1]["data"]["list"] if u["username"] == "tech")
    call("/api/admin/user/changePwd", {"id": tech_id, "password": TECH_PASSWORD}, old)
    app_old = app_login("tech", TECH_PASSWORD)[1]["access_token"]
    check("original: password alone signs in", bool(old and app_old))

    # Upgrade.
    start(data, True)
    check("upgrade: users are kept", login("admin", PASSWORD)["code"] == 0)
    check("upgrade: password-only panel session ends", call("/api/admin/user/current", token=old)[1].get("code") == 403)
    check("upgrade: password-only app session ends", call("/api/currentUser", {}, app_old, app=True)[0] == 401)

    # First sign-in adds an authenticator app.
    d = login("admin", PASSWORD)["data"]
    check("password alone gives no token", "token" not in d and d["two_factor"] == "setup", d.keys())
    check("setup link names the product", d["url"].startswith("otpauth://totp/Sarvdesk:admin?"))
    check("app cannot sign in before setup", app_login("admin", PASSWORD)[0] == 400)
    check("setup refuses a wrong code", second(d["challenge"], "000000")["code"] == 101)
    check("setup refuses an unknown challenge", second("0" * 64, totp(d["secret"]))["code"] == 121)
    other = login("admin", PASSWORD)["data"]
    r = second(d["challenge"], totp(d["secret"]))
    check("setup finishes", r["code"] == 0 and r["data"]["token"] and len(r["data"]["recovery_codes"]) == 8, r)
    secret, token, recovery = d["secret"], r["data"]["token"], r["data"]["recovery_codes"]
    check("a second setup cannot replace the first", second(other["challenge"], totp(other["secret"]))["code"] == 121)
    check("a finished challenge is gone", second(d["challenge"], totp(secret, 1))["code"] == 121)
    check("session works", call("/api/admin/user/current", token=token)[1]["code"] == 0)
    check("tokens are long and random", len(token) == 64)

    # Later sign-ins.
    d = login("admin", PASSWORD)["data"]
    check("later sign-in asks for a code only", d["two_factor"] == "verify" and not d["secret"] and not d["url"], d)
    check("a used code is refused", second(d["challenge"], totp(secret))["code"] == 101)
    check("app cannot finish a panel challenge", app_second(d["challenge"], totp(secret, 1))[0] == 400)
    fresh_step()
    challenges = [login("admin", PASSWORD)["data"]["challenge"] for _ in range(6)]
    code = totp(secret)
    with concurrent.futures.ThreadPoolExecutor(6) as pool:
        wins = [r for r in pool.map(lambda ch: second(ch, code), challenges[:4]) if r["code"] == 0]
    check("one code signs in once, even in parallel", len(wins) == 1, len(wins))
    check("recovery codes are not sent again", "recovery_codes" not in wins[0]["data"])
    r = second(challenges[4], recovery[0].upper())
    check("a recovery code works", r["code"] == 0, r)
    token = r["data"]["token"]
    check("a recovery code works once", second(challenges[5], recovery[0])["code"] == 101)
    s = call("/api/admin/user/2fa", token=token)[1]["data"]
    check("status counts recovery codes", s == {"enabled": True, "required": True, "recovery_left": 7}, s)

    # Nothing secret leaves through ordinary pages.
    pages = json.dumps([call(p, token=token)[1] for p in ("/api/admin/user/list?page=1&page_size=10", "/api/admin/user/current", f"/api/admin/user/detail/{tech_id}")])
    check("secrets stay on the server", secret not in pages and "recovery" not in pages and "$2" not in pages)

    # The technician, in the panel and then in the app.
    d = login("tech", TECH_PASSWORD)["data"]
    r = second(d["challenge"], totp(d["secret"]))
    tech_secret, tech_token = d["secret"], r["data"]["token"]
    check("technician sets up", r["code"] == 0)
    for path, body in (("/api/admin/user/2fa/users", None), ("/api/admin/user/2fa/resetUser", {"id": 1, "code": "000000"}), ("/api/admin/user/list", None)):
        check(f"technician has no access to {path}", call(path, body, tech_token)[1]["code"] == 403)
    for path in ("/api/admin/user/2fa", "/api/admin/user/2fa/users"):
        check(f"signed out has no access to {path}", call(path)[1]["code"] == 403)
    fresh_step()
    st, r = app_login("tech", TECH_PASSWORD)
    check("app is asked for a code the way the app expects", st == 200 and r["type"] == "email_check" and r["tfa_type"] == "tfa_check"
          and r["secret"] and not r["access_token"] and r["user"]["name"] == "tech", r)
    check("another device cannot finish it", app_second(r["secret"], totp(tech_secret), device="999999999")[0] == 400)
    check("app refuses a wrong code", app_second(r["secret"], "000000")[0] == 400)
    st, r2 = app_second(r["secret"], totp(tech_secret))
    check("app signs in", st == 200 and r2["type"] == "access_token" and r2["access_token"], r2)
    check("app session works", call("/api/currentUser", {}, r2["access_token"], app=True)[0] == 200)

    # Changes ask for a code again.
    check("reset needs a right code", call("/api/admin/user/2fa/resetUser", {"id": tech_id, "code": "000000"}, token)[1]["code"] == 101)
    check("nobody was reset", tech_id in call("/api/admin/user/2fa/users", token=token)[1]["data"])
    r = call("/api/admin/user/2fa/recovery", {"code": totp(secret)}, token)[1]
    check("new recovery codes", r["code"] == 0 and len(r["data"]["recovery_codes"]) == 8, r)
    ch = login("admin", PASSWORD)["data"]["challenge"]
    check("old recovery codes stop working", second(ch, recovery[1])["code"] == 101)
    recovery = r["data"]["recovery_codes"]
    check("admin resets a technician", call("/api/admin/user/2fa/resetUser", {"id": tech_id, "code": recovery[0]}, token)[1]["code"] == 0)
    check("reset ends the technician's sessions", call("/api/currentUser", {}, r2["access_token"], app=True)[0] == 401
          and call("/api/admin/user/current", token=tech_token)[1].get("code") == 403)
    check("technician sets up again", login("tech", TECH_PASSWORD)["data"]["two_factor"] == "setup")

    # Guessing, each try from another address so that only the account's own limit applies.
    start(data, True)
    d = login("admin", PASSWORD, ip="10.1.0.1")["data"]
    last = [second(d["challenge"], "000000", ip=f"10.1.1.{i}") for i in range(5)][-1]
    check("five wrong codes lock the account's codes", "15 minutes" in last["message"], last)
    check("the challenge is spent", second(d["challenge"], totp(secret), ip="10.1.2.1")["code"] == 121)
    d = login("admin", PASSWORD, ip="10.1.0.2")["data"]
    check("a right code waits for the lock", "15 minutes" in second(d["challenge"], totp(secret), ip="10.1.2.2")["message"])
    check("so does a recovery code", "15 minutes" in second(d["challenge"], recovery[1], ip="10.1.2.3")["message"])

    # Blocked addresses.
    start(data, True, "RUSTDESK_API_APP_BAN_THRESHOLD=5", "RUSTDESK_API_APP_CAPTCHA_THRESHOLD=100")
    for _ in range(5):
        login("admin", "wrong-password", ip="10.2.0.1")
    check("a blocked address cannot use the right password", login("admin", PASSWORD, ip="10.2.0.1")["code"] == 423)
    check("other addresses still can", login("admin", PASSWORD, ip="10.2.0.2")["code"] == 0)
    d = login("admin", PASSWORD, ip="10.2.0.3")["data"]
    for _ in range(5):
        second(d["challenge"], "000000", ip="10.2.0.3")
    check("wrong codes block an address too", login("admin", PASSWORD, ip="10.2.0.3")["code"] == 423)
    for _ in range(5):
        app_login("tech", "wrong-password")
    check("the app's sign-in blocks too", app_login("tech", TECH_PASSWORD)[1].get("code") == 423)

    # Email alerts.
    start(data, True, "RUSTDESK_API_APP_BAN_THRESHOLD=5", "RUSTDESK_API_APP_CAPTCHA_THRESHOLD=100")
    check("the image has root certificates for mail encryption", docker("exec", "api", "sh", "-c", "wc -c < /etc/ssl/cert.pem").strip() > "1")
    server = socketserver.ThreadingTCPServer(("127.0.0.1", 0), Mailbox)
    server.daemon_threads = True
    threading.Thread(target=server.serve_forever, daemon=True).start()
    docker("exec", "api", "./apimain", "reset-2fa", "admin")
    d = login("admin", PASSWORD)["data"]
    r = second(d["challenge"], totp(d["secret"]))["data"]
    token, recovery = r["token"], r["recovery_codes"]
    form = {"enabled": True, "host": "127.0.0.1", "port": server.server_address[1], "security": "none", "username": "", "password": "", "from": "alerts@example.com", "to": "owner@example.com"}
    save = lambda **k: call("/api/admin/alert", {**form, **k}, token)[1]
    check("alerts start switched off", call("/api/admin/alert", token=token)[1]["data"]["enabled"] is False)
    check("alert settings need a sign-in", call("/api/admin/alert")[1]["code"] == 403 and call("/api/admin/alert/test", form)[1]["code"] == 403)
    d = login("tech", TECH_PASSWORD)["data"]
    tech_token = second(d["challenge"], totp(d["secret"]))["data"]["token"]
    check("alert settings need an admin", call("/api/admin/alert", token=tech_token)[1]["code"] == 403 and call("/api/admin/alert", form, tech_token)[1]["code"] == 403)
    check("a password needs encryption", "without encryption" in save(username="u", password="hidden-word")["message"])
    check("bad addresses are refused", save(to="nonsense")["code"] == 101)
    r = call("/api/admin/alert/test", form, token)[1]
    m = mail("test alert")
    check("the test arrives", r["code"] == 0 and m and m[0] == ["owner@example.com"], (r, m))
    check("a dead mail server is reported", "could not connect" in call("/api/admin/alert/test", {**form, "port": 1}, token)[1]["message"])
    check("secure settings are saved", save(enabled=False, host="mail.example.com", port=587, security="starttls", username="u", password="hidden-word")["code"] == 0)
    s = call("/api/admin/alert", token=token)[1]["data"]
    check("the mail password never comes back", s["has_password"] and "hidden-word" not in json.dumps(s), s)
    check("a stored password is not sent to another server", "password again" in call("/api/admin/alert/test", {**form, "host": "127.0.0.1", "security": "starttls", "username": "u"}, token)[1]["message"])
    check("settings are saved", save()["code"] == 0)
    ch = login("admin", PASSWORD, ip="10.3.0.1")["data"]["challenge"]
    check("sign-in with a recovery code", second(ch, recovery[0], ip="10.3.0.1")["code"] == 0)
    check("alert: recovery code", mail("recovery code used by admin"))
    m = mail("new sign-in by admin")
    check("alert: new address", m and "10.3.0.1" in m[2], m)
    for _ in range(6):
        login("admin", "wrong-password", ip="10.3.0.2")
    check("alert: blocked address", mail("10.3.0.2 blocked"))
    d = login("admin", PASSWORD, ip="10.3.0.3")["data"]
    for i in range(5):
        second(d["challenge"], "000000", ip=f"10.3.1.{i}")
    check("alert: right password, wrong codes", mail("wrong codes for admin"))
    call("/api/admin/user/update", {"id": tech_id, "username": "tech", "group_id": 1, "is_admin": True, "status": 1}, token)
    check("alert: new admin", mail("tech is now an admin"))
    save(to="someone@example.com")
    m = mail("settings changed")
    check("the previous recipient hears about new settings", m and m[0] == ["owner@example.com"], m)
    ch = login("admin", PASSWORD, ip="10.3.0.1")["data"]
    check("a known address is quiet", mail("new sign-in", 2) is None)
    save(port=1, to="someone@example.com")
    t = time.time()
    login("admin", PASSWORD, ip="10.3.0.9")
    check("a dead mail server does not slow sign-in", time.time() - t < 2)

    # Lost phone and lost recovery codes.
    out = docker("exec", "api", "./apimain", "reset-2fa", "admin")
    check("reset from the server", "Done. admin" in out, out)
    check("an unknown name is refused", subprocess.run(["docker", "exec", "api", "./apimain", "reset-2fa", "nobody"], capture_output=True).returncode != 0)
    start(data, True)
    check("admin sets up again", login("admin", PASSWORD)["data"]["two_factor"] == "setup")

    # Optional mode, and going back to the original server.
    start(data, True, "RUSTDESK_API_APP_REQUIRE_2FA=false")
    check("the setting makes it optional", bool(login("admin", PASSWORD)["data"].get("token")))
    start(data, False)
    check("the original server still opens the database", bool(login("admin", PASSWORD)["data"].get("token")))
    print(f"\nAll {passed} checks passed.")
finally:
    subprocess.run(["docker", "rm", "-f", "api"], capture_output=True)
    subprocess.run(["docker", "run", "--rm", "-v", f"{data}:/d", "alpine", "sh", "-c", "rm -rf /d/*"], capture_output=True)
    shutil.rmtree(data, ignore_errors=True)
