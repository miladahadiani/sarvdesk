"""Runs the built server inside the original image, on a database the original server made.

    python3 test_e2e.py ./apimain
"""
import base64, concurrent.futures, hashlib, hmac, io, json, os, re, shutil, socketserver, sqlite3, struct, subprocess, sys, tempfile, threading, time, zipfile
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
            raw = r.read()
            # A computer's report is answered in plain text.
            return r.status, json.loads(raw or b"{}") if raw != b"SYSINFO_UPDATED" else {}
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
        args += ["-v", f"{places}:/app/places:ro"]
        args += ["-v", f"{server_data}:/app/server-data:ro", "-v", f"{host}/ask:/app/host/ask", "-v", f"{host}/state:/app/host/state:ro"]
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


def every_route():
    """The program lists its commands when it starts in debug mode."""
    docker("run", "-d", "--name", "routes", "-e", "RUSTDESK_API_GIN_MODE=debug", "-v", f"{BINARY}:/app/apimain:ro", IMAGE)
    time.sleep(5)
    log = subprocess.run(["docker", "logs", "routes"], capture_output=True, text=True)
    docker("rm", "-f", "routes")
    return re.findall(r"\[GIN-debug\] (GET|POST|PUT|DELETE)\s+(\S+)", log.stdout + log.stderr)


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
                parts = m.get_payload() if m.is_multipart() else [m]
                self.mails.append((to, str(email.header.make_header(email.header.decode_header(m["subject"]))), parts[0].get_payload(decode=True).decode(), parts[1:]))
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


def make_due():
    docker("stop", "api")
    code = "import sqlite3,sys; d=sqlite3.connect(sys.argv[1]); d.execute('update backup_settings set last_try=0'); d.commit()"
    subprocess.run(["sudo", "python3", "-c", code, f"{data}/rustdeskapi.db"], check=True)


data = tempfile.mkdtemp()
server_data = tempfile.mkdtemp()
host = tempfile.mkdtemp()
places = tempfile.mkdtemp()
os.chmod(places, 0o755)
os.makedirs(f"{host}/ask")
os.makedirs(f"{host}/state")
# Stands in for the relay, so that one of the two services runs.
relay = socketserver.ThreadingTCPServer(("127.0.0.1", 21117), socketserver.BaseRequestHandler)
threading.Thread(target=relay.serve_forever, daemon=True).start()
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

    recent = lambda t: call("/api/admin/alert/recent", token=t)[1]
    subjects = [a["subject"] for a in recent(token)["data"]]
    check("the panel keeps the alerts", all(any(x in s for s in subjects) for x in ("recovery code used by admin", "new sign-in by admin", "10.3.0.2 blocked", "wrong codes for admin", "tech is now an admin", "settings changed")), subjects)
    check("the newest alert is announced", call("/api/admin/messages/open", token=token)[1]["data"]["alert"] == recent(token)["data"][0]["id"])

    # Backups, while the ID server is writing to its own database.
    for name, text in (("id_ed25519", "PRIVATE-KEY"), ("id_ed25519.pub", "PUBLIC-KEY")):
        with open(f"{server_data}/{name}", "w") as f:
            f.write(text)
    live = sqlite3.connect(f"{server_data}/db_v2.sqlite3")
    live.execute("pragma journal_mode=wal")
    live.execute("create table peer (id text)")
    live.execute("insert into peer values ('123456789')")
    live.commit()
    save(to="owner@example.com")
    docker("exec", "api", "./apimain", "reset-2fa", "admin")
    d = login("admin", PASSWORD)["data"]
    r = second(d["challenge"], totp(d["secret"]))["data"]
    token, recovery = r["token"], r["recovery_codes"]
    backup = lambda path="", body=None, t=None: call("/api/admin/backup" + path, body, t or token)[1]
    b = backup()["data"]
    check("backups start switched off", b["schedule"] == "off" and not b["has_key"] and b["list"] == [], b)
    paths = [("", {"schedule": "daily", "hour": 3}), ("/key", {"code": "000000"}), ("/run", {}), ("/download?name=x", None), ("/upload", {}), ("", None)]
    call("/api/admin/user/update", {"id": tech_id, "username": "tech", "group_id": 1, "is_admin": False, "status": 1}, token)
    check("backups need an admin", all(backup(p, x, tech_token)["code"] == 403 and call("/api/admin/backup" + p, x)[1]["code"] == 403 for p, x in paths))
    check("no backup without a key", backup("/run", {})["code"] == 101 and backup("", {"schedule": "daily", "hour": 3, "email": False})["code"] == 101)
    check("a key needs a right code", backup("/key", {"code": "000000"})["code"] == 101 and not backup()["data"]["has_key"])
    key = backup("/key", {"code": recovery[1]})["data"]["key"]
    check("a key is made", len(key) == 39 and key not in json.dumps(backup()), key)
    check("alert: new backup key", mail("new backup key"))
    r = backup("/run", {"email": True})
    check("a backup is made", r["code"] == 0, r)
    m = mail("backup sarvdesk-", 15)
    sealed = m[3][0].get_payload(decode=True) if m and m[3] else b""
    check("it arrives by email", sealed.startswith(b"SARVDESK-BACKUP"), m and m[:3])
    check("the mail says nothing secret", m and key not in m[2] and b"PRIVATE-KEY" not in sealed)
    listed = backup()["data"]["list"]
    with urllib.request.urlopen(urllib.request.Request(BASE + "/api/admin/backup/download?name=" + listed[0]["name"], headers={"api-token": token})) as f:
        check("the download is the same file", f.read() == sealed)
    check("other files cannot be downloaded", all(backup("/download?name=" + n)["code"] == 101 for n in ("../rustdeskapi.db", "/etc/passwd", "")))
    work = tempfile.mkdtemp()
    with open(f"{work}/b", "wb") as f:
        f.write(sealed)
    unpack = lambda k, out: subprocess.run([BINARY, "open-backup", "b", out], cwd=work, input=k, capture_output=True, text=True)
    r = unpack("WRONG-KEY", "no")
    check("a wrong key opens nothing", r.returncode == 1 and "key is wrong" in r.stderr and not os.path.exists(f"{work}/no"), r)
    r = unpack(key.lower() + "\n", "out")
    check("it opens on a server without Sarvdesk running", r.returncode == 0, r)
    check("it holds the server key", open(f"{work}/out/server/id_ed25519").read() == "PRIVATE-KEY")
    check("it holds the devices, also the newest", sqlite3.connect(f"{work}/out/server/db_v2.sqlite3").execute("select id from peer").fetchall() == [("123456789",)])
    copy = sqlite3.connect(f"{work}/out/api/rustdeskapi.db")
    check("it holds the accounts", {u for u, in copy.execute("select username from users")} >= {"admin", "tech"} and copy.execute("pragma integrity_check").fetchone() == ("ok",))
    check("it holds the two-factor secrets", copy.execute("select count(*) from two_factors").fetchone()[0] >= 1)

    def upload(k, content):
        form = b"--x\r\nContent-Disposition: form-data; name=\"key\"\r\n\r\n" + k.encode() + b"\r\n--x\r\nContent-Disposition: form-data; name=\"file\"; filename=\"b\"\r\n\r\n" + content + b"\r\n--x--\r\n"
        with urllib.request.urlopen(urllib.request.Request(BASE + "/api/admin/backup/upload", form, {"api-token": token, "content-type": "multipart/form-data; boundary=x"})) as f:
            return json.load(f)["code"]
    check("only a real backup is accepted for a restore", upload(key, b"junk") == 101 and upload("WRONG", sealed) == 101 and upload(key, sealed) == 0)
    check("a schedule is saved", backup("", {"schedule": "daily", "hour": 3, "email": True})["code"] == 0)
    start(data, True, "RUSTDESK_API_APP_BAN_THRESHOLD=5", "RUSTDESK_API_APP_CAPTCHA_THRESHOLD=100")
    before = len(backup()["data"]["list"])
    make_due()
    start(data, True, "RUSTDESK_API_APP_BAN_THRESHOLD=5", "RUSTDESK_API_APP_CAPTCHA_THRESHOLD=100")
    m = mail("backup sarvdesk-", 20)
    b = backup()["data"]
    check("a missed backup is made by itself and emailed", m and len(b["list"]) == before + 1, (m and m[1], before, b))
    os.rename(f"{server_data}/id_ed25519", f"{server_data}/gone")
    check("a missing server key is an error, not a bad backup", "server key" in backup("/run", {})["message"] and len(backup()["data"]["list"]) == before + 1 and backup()["data"]["last_error"])
    make_due()
    start(data, True, "RUSTDESK_API_APP_BAN_THRESHOLD=5", "RUSTDESK_API_APP_CAPTCHA_THRESHOLD=100")
    check("alert: a planned backup failed", mail("backup problem", 20))

    # Uploading the apps, and the public download page.
    def raw(path, t=None, **headers):
        with urllib.request.urlopen(urllib.request.Request(BASE + path, headers={**({"api-token": t} if t else {}), **headers})) as f:
            return f.status, dict(f.headers), f.read(), f.url

    def upload_app(t, code, content, edition="support", version="1.5.5"):
        fields = b"".join(b'--x\r\nContent-Disposition: form-data; name="%s"\r\n\r\n%s\r\n' % (k.encode(), v.encode()) for k, v in (("code", code), ("edition", edition), ("version", version)))
        form = fields + b'--x\r\nContent-Disposition: form-data; name="file"; filename="a.exe"\r\n\r\n' + content + b"\r\n--x--\r\n"
        with urllib.request.urlopen(urllib.request.Request(BASE + "/api/admin/apps", form, {"api-token": t, "content-type": "multipart/form-data; boundary=x"})) as f:
            return json.load(f)
    exe = b"MZ" + bytes(58) + struct.pack("<I", 64) + b"PE\0\0" + struct.pack("<HHIIIHH", 0x8664, 0, 0, 0, 0, 0, 2) + bytes(200)
    page = raw("/download?lang=en")
    check("the page opens before there is an app", b"not available yet" in page[2] and raw("/download/sarvdesk")[3].endswith("/download"))
    lic = raw("/license?lang=en")[2]
    check("the footer has no link, the license page says where the source is", b"<a" not in page[2].split(b"<footer")[1] and b"github.com" not in page[2] and b"github.com" not in lic and b"sarvdesk-source.tar.gz" in lic and b"AGPL-3.0" in lic and 'dir="rtl"' in raw("/license?lang=fa")[2].decode())
    check("the Persian font is served, and nothing else", raw("/download/fonts/vazirmatn-arabic.woff2")[2][:4] == b"wOF2" and call("/download/fonts/download.html")[0] == 404 and call("/download/fonts/..%2Fdownload.go")[0] == 404)
    check("technicians cannot upload", upload_app(tech_token, "000000", exe)["code"] == 403)
    check("an upload needs a right code", upload_app(token, "000000", exe)["code"] == 101)
    check("only Windows apps are accepted", ".exe" in upload_app(token, recovery[2], b"#!/bin/sh")["message"])
    check("strange versions are refused", "version" in upload_app(token, recovery[3], exe, version="../../x")["message"])
    r = upload_app(token, recovery[4], exe)
    check("an app is uploaded", r["code"] == 0 and r["data"]["sha256"] == hashlib.sha256(exe).hexdigest(), r)
    check("alert: new app", mail("new app uploaded"))
    def zipped(*names):
        b = io.BytesIO()
        with zipfile.ZipFile(b, "w", zipfile.ZIP_DEFLATED) as z:
            for n in names:
                z.writestr(n, exe)
        return b.getvalue()
    r = upload_app(token, recovery[6], zipped("Sarvdesk-1.5.5-lab.exe"))
    check("a zip file from GitHub works too", r["code"] == 0 and r["data"]["sha256"] == hashlib.sha256(exe).hexdigest(), r)
    check("a zip file without exactly one app is refused", "more than one" in upload_app(token, recovery[7], zipped("a.exe", "b.exe"))["message"])
    got = raw("/download/sarvdesk")
    check("anyone gets the newest support app", got[2] == exe and "Sarvdesk-1.5.5.exe" in got[1]["Content-Disposition"], got[1])
    check("the page shows the version", b"1.5.5" in raw("/download")[2] and 'dir="rtl"' in raw("/download", **{"accept-language": "en-US,en"})[2].decode() and 'dir="ltr"' in raw("/download?lang=en")[2].decode())
    check("the technician app is uploaded", upload_app(token, recovery[5], exe + b"t", "technician", "1.5.6")["code"] == 0)
    check("it needs a sign-in", call("/api/admin/apps/file?edition=technician")[1]["code"] == 403 and b"echnician-" not in raw("/download")[2])
    got = raw("/api/admin/apps/file?edition=technician", tech_token)
    check("technicians can download it", got[2] == exe + b"t" and "SarvdeskTechnician-1.5.6.exe" in got[1]["Content-Disposition"], got[1])
    check("downloads are counted", [a["downloads"] for a in call("/api/admin/apps", token=token)[1]["data"]["list"]] == [1, 1])
    check("technicians cannot remove apps", call("/api/admin/apps/delete", {"edition": "support"}, tech_token)[1]["code"] == 403)
    check("an app is removed", call("/api/admin/apps/delete", {"edition": "support"}, token)[1]["code"] == 0 and b"not available yet" in raw("/download?lang=en")[2])

    # Messages from customers.
    def write(ip, follow=True, **fields):
        import urllib.parse
        req = urllib.request.Request(BASE + "/download?lang=fa", urllib.parse.urlencode(fields).encode(), {"x-forwarded-for": ip})
        try:
            with urllib.request.urlopen(req) as f:
                return f.status, f.url, f.read().decode()
        except urllib.error.HTTPError as e:
            return e.code, e.url, e.read().decode()
    inbox = lambda t=None: call("/api/admin/messages", token=t or token)[1]
    r = write("10.4.0.1", name="Ali", contact="<b>0912</b>", message="Mac please\n<script>alert(1)</script>")
    check("a customer can send a message", r[0] == 200 and "sent=1" in r[1], r[:2])
    m = mail("message from a customer")
    check("alert: message", m and "Mac please" in m[2] and "0912" in m[2], m)
    r = write("10.4.0.1", contact='"><script>x', message="")
    check("an incomplete message is explained, and stays escaped", r[0] == 400 and "<script>" not in r[2] and "&lt;script&gt;" in r[2])
    check("a long message is refused", write("10.4.0.1", contact="a", message="x" * 2001)[0] == 400)
    write("10.4.0.1", contact="a", message="spam", website="x")
    check("a robot's message is dropped", len(inbox()["data"]["list"]) == 1)
    codes = [write("10.4.0.2", contact="a", message=f"m{i}")[0] for i in range(7)]
    check("one address cannot flood the inbox", codes == [200] * 5 + [429] * 2, codes)
    for i in range(20):
        write(f"10.4.1.{i}", contact="a", message="m")
    time.sleep(3)
    check("a flood does not flood the mailbox", sum("message from a customer" in m[1] for m in Mailbox.mails) == 9, [m[1] for m in Mailbox.mails])
    check("messages need a sign-in", call("/api/admin/messages")[1]["code"] == 403)
    first = next(x for x in inbox()["data"]["list"] if x["name"] == "Ali")
    check("messages from the download page are only for admins", inbox(tech_token)["data"]["list"] == [] and call("/api/admin/messages/open", token=tech_token)[1]["data"]["open"] == 0
          and call("/api/admin/messages/done", {"id": first["id"], "done": True}, tech_token)[1]["code"] == 403)
    check("an admin marks it done", call("/api/admin/messages/done", {"id": first["id"], "done": True}, token)[1]["code"] == 0 and call("/api/admin/messages/open", token=token)[1]["data"]["open"] == 25)
    check("done messages go last, with a name", inbox()["data"]["list"][-1]["done_by"] == "admin")
    check("only admins delete messages", call("/api/admin/messages/delete", {"id": first["id"]}, tech_token)[1]["code"] == 403 and call("/api/admin/messages/delete", {"id": first["id"]}, token)[1]["code"] == 0 and len(inbox()["data"]["list"]) == 25)

    check("alerts are only for admins", recent(tech_token)["code"] == 403 and call("/api/admin/alert/recent")[1]["code"] == 403 and call("/api/admin/messages/open", token=tech_token)[1]["data"]["alert"] == 0)
    check("all alerts can be seen", len(call("/api/admin/alert/recent?all=1", token=token)[1]["data"]) >= len(recent(token)["data"]) > 0 and call("/api/admin/alert/recent?all=1", token=tech_token)[1]["code"] == 403)
    check("customers' words are not among the alerts", not any("customer" in a["subject"] for a in recent(token)["data"]))

    # The state of the server.
    for _ in range(20):
        r = call("/api/admin/system", token=token)[1]["data"]
        if r["history"]:
            break
        time.sleep(0.5)
    with open("/proc/meminfo") as f:
        total = int(f.readline().split()[1]) * 1024
    check("the panel shows the server's state", r["cores"] == os.cpu_count() and r["memory"]["total"] == total and 0 < r["memory"]["used"] < total and 0 < r["disk_used"] < r["disk_total"] and 0 <= r["cpu"] <= 100 and r["uptime"] > 0 and r["history"], r)
    check("a service that runs is shown as running, one that is off as off", [p["up"] for p in r["parts"]] == [False, True], r)
    check("the state is only for admins", call("/api/admin/system")[1]["code"] == 403 and call("/api/admin/system", token=tech_token)[1]["code"] == 403)

    # Ubuntu updates: the panel only leaves a request.
    updates = lambda t=None: call("/api/admin/system/updates", token=t or token)[1]
    ask_host = lambda t=None, **k: call("/api/admin/system/updates", k, t or token)[1]
    check("no updates page without the host program", updates()["data"] is None and "not set up" in ask_host(action="check")["message"])
    status = {"at": 1, "waiting": [{"name": "zlib", "from": "1", "to": "2", "security": True}], "auto": True, "restart_at": "04:00", "restart_needed": True, "checked": 1, "auto_ran": 1, "task": None}

    def host_says(**k):
        with open(f"{host}/state/status.json", "w") as f:
            json.dump({**status, **k}, f)

    def request():
        return subprocess.run(["sudo", "sh", "-c", f"cat {host}/ask/request && rm {host}/ask/request"], capture_output=True, text=True).stdout.strip()
    host_says()
    check("waiting updates are shown", updates()["data"]["waiting"][0]["name"] == "zlib" and updates()["data"]["restart_needed"])
    check("looking for updates needs no code", ask_host(action="check")["code"] == 0 and updates()["data"]["queued"])
    check("one request at a time", "still busy" in ask_host(action="check")["message"])
    r = request()
    check("the request is a plain word and a number", r.startswith("check ") and len(r) == 22, r)
    check("updating needs a right code", all(ask_host(action=a, code="000000", auto=False, restart_at="04:00")["code"] == 101 for a in ("update", "restart")) and request() == "")
    check("it is only for admins", all(call("/api/admin/system/updates", b, t)[1]["code"] == 403 for t in (tech_token, None) for b in (None, {"action": "update"})))
    docker("exec", "api", "./apimain", "reset-2fa", "admin")
    d = login("admin", PASSWORD, ip="10.6.0.1")["data"]
    r = second(d["challenge"], totp(d["secret"]), ip="10.6.0.1")["data"]
    token, recovery = r["token"], r["recovery_codes"]
    check("updating with a code", ask_host(action="update", code=recovery[0])["code"] == 0 and request().startswith("update "))
    check("alert: updates started", mail("Ubuntu updates started"))
    check("settings are checked", ask_host(action="settings", code=recovery[1], auto=True, restart_at="4:00; reboot")["code"] == 101 and request() == "")
    r = (ask_host(action="settings", code=recovery[2], auto=False, restart_at="02:30"), request())
    check("settings are passed on", r[1].startswith("settings ") and r[1].endswith(" off 02:30"), r)
    check("unknown actions are refused", ask_host(action="shell", code=recovery[3])["code"] == 101 and request() == "")
    host_says(task={"id": "a" * 16, "action": "update", "phase": "running", "started": 1, "finished": 0})
    check("nothing starts while it is busy", "still busy" in ask_host(action="check")["message"])
    host_says(task={"id": "a" * 16, "action": "update", "phase": "failed", "started": 1, "finished": int(time.time())})
    check("alert: an update failed", mail("Ubuntu update problem", 15))

    # Help requests from the app.
    ask = lambda ip="10.5.0.1", **k: call("/api/help", {"id": "147726904", "name": "Sara", "contact": "0912", "message": "Printer", **k}, ip=ip)[1]
    state = lambda t: call("/api/help/state", {"token": t})[1]["data"]["state"]
    r = ask()
    help_token = r["data"]["token"]
    check("the app can ask for help, also after a flood of messages", r["code"] == 0 and len(help_token) == 48, r)
    m = mail("help request from 0912")
    check("alert: help request with the ID", m and "147726904" in m[2] and "Printer" in m[2] and help_token not in m[2], m)
    check("bad requests are refused", all(ask(**k)["code"] != 0 for k in ({"id": ""}, {"id": "../x"}, {"contact": ""}, {"message": " "}, {"message": "x" * 2001})))
    check("it waits", state(help_token) == "waiting")
    text = json.dumps(inbox())
    check("the panel never shows the app's token", help_token not in text and "147726904" in text)
    h = next(x["id"] for x in inbox()["data"]["list"] if x["device"])
    check("the panel sees the newest", call("/api/admin/messages/open", token=token)[1]["data"]["newest"] == h)
    check("taking needs a sign-in", call("/api/admin/messages/take", {"id": h, "take": True})[1]["code"] == 403)
    with concurrent.futures.ThreadPoolExecutor(8) as pool:
        won = list(pool.map(lambda i: call("/api/admin/messages/take", {"id": h, "take": True}, tech_token if i % 2 else token)[1]["code"] == 0, range(8)))
    check("only one technician can take it", won.count(True) == 1, won)
    check("the customer sees that", state(help_token) == "taken")
    check("it can be given back", call("/api/admin/messages/take", {"id": h, "take": False}, token)[1]["code"] == 0 and state(help_token) == "waiting")
    # The one-time password of the Support app.
    shown = lambda t=None: next((x["password"] for x in inbox()["data"]["list"] if x["id"] == h), None)
    share = lambda p, t=help_token: call("/api/help/state", {"token": t, "password": p})
    check("without a password there is none", shown() == "")
    share("ab12cd")
    check("the panel shows the one-time password", shown() == "ab12cd")
    share("ef34gh")
    check("a new password takes its place", shown() == "ef34gh")
    share("x y")
    share("zzzzzz", "wrong")
    check("wrong ones change nothing", shown() == "ef34gh")
    check("the app does not get it back", "ef34gh" not in json.dumps(call("/api/help/state", {"token": help_token})[1]))
    found = subprocess.run(["sudo", "grep", "-rl", "ef34gh", data], capture_output=True, text=True)
    check("it is in no database and no log", found.returncode == 1 and found.stdout == "", found)
    time.sleep(36)
    check("it is gone soon after the app is closed", shown() == "")
    share("ij56kl")
    call("/api/admin/messages/done", {"id": h, "done": True}, token)
    share("ij56kl")
    check("a closed ticket has no password", shown() == "")
    check("the customer sees the end", state(help_token) == "done" and state("wrong") == "done" and state("") == "done")
    check("a closed request cannot be taken", call("/api/admin/messages/take", {"id": h, "take": True}, token)[1]["code"] == 101)
    t = ask()["data"]["token"]
    call("/api/help/cancel", {"token": "wrong"})
    check("a stranger cannot cancel it", state(t) == "waiting")
    call("/api/help/cancel", {"token": t})
    check("the customer can cancel", state(t) == "done" and any(x["done_by"] == "the customer" for x in inbox()["data"]["list"]))

    # Which computers a technician can open. The ID server asks this before every session.
    may = lambda t, i: call(f"/api/connect?id={i}", token=t, app=True)[0]
    admin = lambda path, **k: call("/api/admin/" + path, k, token)[1]
    def group(name):
        admin("device_group/create", name=name)
        return next(g["id"] for g in call("/api/admin/device_group/list?page=1&page_size=99", token=token)[1]["data"]["list"] if g["name"] == name)
    def computer(i, g=0):
        admin("peer/create", id=i, uuid="u" + i, hostname="PC" + i, group_id=g)
        return next(p for p in call("/api/admin/peer/list?page=1&page_size=99", token=token)[1]["data"]["list"] if p["id"] == i)["row_id"]
    def access(**k):
        return admin("user/update", id=tech_id, username="tech", group_id=1, is_admin=False, status=1, **k)["code"] == 0
    g1, g2 = group("Bank"), group("Shop")
    rows = {i: computer(i, g) for i, g in (("800000001", g1), ("800000002", g2), ("800000003", 0))}
    opens = lambda t: [i for i in ("800000001", "800000002", "800000003", "899999999") if may(t, i) == 200]
    check("connecting needs a sign-in", may(None, "800000001") == 401 and may("wrong", "800000001") == 401)
    check("a technician starts with no computer, new ones included", opens(tech_token) == [] and may(tech_token, "800000003") == 403, opens(tech_token))
    check("a technician can be limited to a group", access(limited=True, access_groups=[g1]) and opens(tech_token) == ["800000001"], opens(tech_token))
    m = mail("refused connection by tech")
    check("alert: refused connection", m and "is not in their groups" in m[2] and "80000000" in m[2], m)
    check("an admin has every computer", len(opens(token)) == 4)
    check("other changes keep the limit", access() and opens(tech_token) == ["800000001"])
    check("the computers in no group can be given too", access(limited=True, access_groups=[0]) and opens(tech_token) == ["800000003", "899999999"], opens(tech_token))
    check("several groups work", access(limited=True, access_groups=[0, g1, g2]) and len(opens(tech_token)) == 4)
    access(limited=True, access_groups=[0, g1])
    check("a computer moves to a group", admin("peer/setGroup", row_ids=[rows["800000003"]], group_id=g2)["code"] == 0 and may(tech_token, "800000003") == 403)
    call("/api/sysinfo", {"id": "800000003", "uuid": "u800000003", "hostname": "x", "os": "y", "cpu": "", "memory": "", "version": "1", "username": "", "group_id": 0})
    check("a computer cannot leave its group by itself", may(tech_token, "800000003") == 403)
    check("a computer leaves its group", admin("peer/update", row_id=rows["800000003"], id="800000003", group_id=0)["code"] == 0 and may(tech_token, "800000003") == 200)
    check("only admins change this", call("/api/admin/peer/setGroup", {"row_ids": [rows["800000001"]], "group_id": 0}, tech_token)[1]["code"] == 403 and admin("peer/setGroup", row_ids=[1], group_id=9999)["code"] == 101)
    check("a group with computers stays", "still computers" in admin("device_group/delete", id=g1)["message"])
    admin("peer/setGroup", row_ids=[rows["800000001"]], group_id=g2)
    check("an empty group can go, also from the technicians", admin("device_group/delete", id=g1)["code"] == 0 and next(u for u in call("/api/admin/user/list?page=1&page_size=99", token=token)[1]["data"]["list"] if u["id"] == tech_id)["access_groups"] == [0])

    # A technician sees only the requests from those computers.
    g1 = group("Bank")
    admin("peer/setGroup", row_ids=[rows["800000001"]], group_id=g1)
    sent = {i: ask(ip="10.6.0.1", id=i, message="from " + i) for i in ("800000001", "800000002", "800000003", "800000009")}
    check("each computer asks for help", all(r["code"] == 0 for r in sent.values()), sent)
    ids = {x["device"]: x["id"] for x in inbox()["data"]["list"] if x["message"].startswith("from ")}
    seen = lambda: sorted(x["device"] for x in inbox(tech_token)["data"]["list"] if x["device"] in ids)
    news = lambda t=tech_token: call("/api/admin/messages/open", token=t)[1]["data"]
    act = lambda name, i, **k: call("/api/admin/messages/" + name, {"id": ids[i], **k}, tech_token)[1]["code"]
    check("only from the technician's group", access(limited=True, access_groups=[g1]) and seen() == ["800000001"], seen())
    check("the counter and the newest too", news()["open"] == 1 and news()["newest"] == ids["800000001"] and news(token)["open"] >= 4, news())
    for i in ("800000002", "800000003", "800000009"):
        check(f"nothing can be done with the others ({i})", act("take", i, take=True) == act("done", i, done=True) == act("reply", i, text="x") == 403)
    check("with the own ones it can", act("take", "800000001", take=True) == act("reply", "800000001", text="Hello") == 0)
    call("/api/help/reply", {"token": sent["800000002"]["data"]["token"], "text": "still broken"})
    check("an answer in another group is not announced", news()["answer"] == 0 and news(token)["answer"] > 0, news())
    check("two groups", access(limited=True, access_groups=[g1, g2]) and seen() == ["800000001", "800000002"], seen())
    check("new computers only with that access", access(limited=True, access_groups=[0]) and seen() == ["800000003", "800000009"], seen())
    check("without a group nothing", access(limited=True, access_groups=[]) and seen() == [] and news()["open"] == 0)
    check("access to all computers shows all of them, but no web messages", access(limited=False, access_groups=[]) and len(seen()) == 4 and all(x["device"] for x in inbox(tech_token)["data"]["list"]))
    for i in ids.values():
        call("/api/admin/messages/delete", {"id": i}, token)

    # The map: online computers, where their address or their group says they are.
    PLACES = [["", "", "", 0, 0], ["Shiraz", "Fars", "IR", 29.62, 52.53], ["", "Ontario", "CA", 44, -79]]
    def places_file(where):
        table, first = json.dumps(PLACES).encode(), [0, 5 << 24, (5 << 24) + 256, 70 << 24, 71 << 24]
        with open(where, "wb") as f:
            f.write(b"SDPLACE1" + struct.pack("<II", 5, len(table)) + struct.pack("<10I", *first, 0, 1, 0, 2, 0) + table)
    onmap = lambda t=token: {x["id"]: x for x in call("/api/admin/map", token=t)[1]["data"]["list"] if x["id"] in rows}
    beat = lambda i, ip: call("/api/heartbeat", {"id": i, "uuid": "u" + i, "ver": 1}, ip=ip)
    check("computers that are not online are not on the map", onmap() == {})
    beat("800000001", "5.0.0.77"), beat("800000002", "70.1.2.3"), beat("800000003", "5.0.1.0")
    check("without the file of places they are listed without one", len(onmap()) == 3 and {x["by"] for x in onmap().values()} == {""}, onmap())
    places_file(places + "/places.bin")
    seen_at = lambda t=token: {i: (x["place"], x["country"], x["by"]) for i, x in onmap(t).items()}
    check("the address tells the place", seen_at() == {"800000001": ("Shiraz", "IR", "address"), "800000002": ("Ontario", "CA", "address"), "800000003": ("", "", "")}, seen_at())
    check("a technician sees only their own groups there", access(limited=True, access_groups=[g1]) and list(seen_at(tech_token)) == ["800000001"], seen_at(tech_token))
    check("an admin can say where a group is", admin("map/group", id=g1, name="Yazd", lat=31.9, lon=54.37)["code"] == 0 and seen_at()["800000001"] == ("Yazd", "", "group") and onmap()["800000001"]["lat"] == 31.9, seen_at())
    check("renaming the group keeps that", admin("device_group/update", id=g1, name="Bank 2")["code"] == 0 and seen_at()["800000001"][0] == "Yazd")
    check("wrong places are refused", all(admin("map/group", **{"id": g1, "name": "x", "lat": 1, "lon": 1, **k})["code"] == 101 for k in ({"lat": 91}, {"lon": -181}, {"name": "x" * 61}, {"id": 0}, {"id": 9999})))
    check("without a name the address decides again", admin("map/group", id=g1, name="")["code"] == 0 and seen_at()["800000001"][0] == "Shiraz")
    # Technicians on the map, for admins only.
    team = lambda: {x["name"]: x for x in call("/api/admin/map", token=token, ip="70.1.2.4")[1]["data"]["technicians"]}
    call("/api/currentUser", {}, tech_token, app=True, ip="5.0.0.9")
    who = team()
    check("an admin sees the open Technician app and its place", "tech" in who and who["tech"]["app"] and who["tech"]["place"] == "Shiraz" and not who["tech"]["admin"], who)
    call("/api/connect?id=1", token=tech_token, app=True)
    check("the ID server's question does not move a technician", team()["tech"]["place"] == "Shiraz", team())
    check("a technician does not learn where others are", "technicians" not in call("/api/admin/map", token=tech_token)[1]["data"])
    with open(places + "/places.bin", "wb") as f:
        f.write(b"SDPLACE1 broken")
    os.utime(places + "/places.bin", (1, 1))
    check("a broken file does no harm", len(onmap()) == 3 and onmap()["800000001"]["by"] == "", onmap())

    # Nothing about other computers and people leaks another way.
    access(limited=True, access_groups=[g1])
    call("/api/admin/messages/toBook", {"book": 0, "computer": "800000002", "name": "x", "note": ""}, tech_token)
    mine = lambda i: next((x["hostname"] for x in call("/api/admin/my/address_book/list?page=1&page_size=99", token=tech_token)[1]["data"]["list"] if x["id"] == i), None)
    check("an address book does not tell the name of a computer in another group", mine("800000002") == "", mine("800000002"))
    known = call("/api/admin/peer/simpleData", {"ids": ["800000001", "800000002"]}, tech_token)[1]["data"]["list"]
    check("nor its version", [p["id"] for p in known] == ["800000001"], known)
    people = call("/api/admin/user/groupUsers", {}, tech_token)[1]["data"]
    check("colleagues are names only", all(set(u) == {"id", "username", "group_id"} for u in people["users"]) and all(set(g) == {"id", "name"} for g in people["groups"]), people)
    conf = lambda t: call("/api/admin/config/server", token=t)[1]["data"]
    check("the server's details are for admins", not conf(tech_token)["key"] and not conf(tech_token)["id_server"] and "key" in conf(token), conf(tech_token))

    # Every command of the server, tried by a technician. A new one is refused here until it is added on purpose.
    allowed = {"/api/admin/" + p for p in """map apps apps/file messages messages/open messages/done messages/take messages/reply messages/books messages/toBook report report/note
        config/admin config/server config/app login login/2fa login-options logout captcha oidc/auth oidc/auth-query user/register
        user/current user/changeCurPwd user/2fa user/2fa/recovery user/2fa/reset user/myOauth user/groupUsers address_book/shareByWebClient peer/simpleData
        oauth/confirm oauth/bind oauth/bindConfirm oauth/unbind oauth/info""".split()}
    routes = [(m, p) for m, p in every_route() if p.startswith("/api/admin/")]
    open_to = [p for m, p in routes if p not in allowed and not p.startswith("/api/admin/my/")
               and call(p.replace(":id", "1"), None if m == "GET" else {}, tech_token)[1].get("code") != 403]
    check(f"a technician is refused everywhere else ({len(routes)} commands)", len(routes) > 100 and open_to == [], open_to)
    open_to = [p for m, p in routes if p not in allowed - {"/api/admin/apps", "/api/admin/messages"} and call(p.replace(":id", "1"), None if m == "GET" else {})[1].get("code") != 403]
    check("without a sign-in everything is refused", open_to == [], open_to)

    check("the limit can be taken away", access(limited=False, access_groups=[]) and len(opens(tech_token)) == 4)

    # Which computers can be reached at all: blocked ones, unknown ones, and the list of networks.
    rules = lambda: call("/api/admin/access", token=token)[1]["data"]
    asks = lambda i, ip=None, t=None: call(f"/api/connect?id={i}" + (f"&ip={ip}" if ip else ""), token=t or token, app=True)[0]
    beat = lambda i, **k: call("/api/heartbeat", {"id": i, "uuid": "u" + i, "ver": 1, **k}, ip="198.51.100.9")[1]
    mark = lambda i: next(p for p in call("/api/admin/peer/list?page=1&page_size=99", token=token)[1]["data"]["list"] if p["id"] == i)["access"]
    A, B = "810000001", "810000002"
    computer(A, g2), computer(B)
    check("at first every computer can be reached from anywhere", asks(A, "198.51.100.1") == asks(B, "203.0.113.1") == asks(B, "offline") == asks(B) == 200)
    check("only admins change access", all(call("/api/admin/access" + p, d, tech_token)[1]["code"] == 403 for p, d in (("", None), ("/rules", {"list_on": False, "known_only": False}), ("/open", {"hours": 1}), ("/address", {"range": "203.0.113.1"}), ("/address/delete", {"id": 1}), ("/computers", {"ids": [A], "state": "allowed"}))))
    check("blocking one computer", admin("access/computers", ids=[B], state="blocked")["code"] == 0 and asks(B, "203.0.113.1") == 423 and asks(A, "203.0.113.1") == 200 and mark(B) == "blocked" and mark(A) == "")
    check("an open session with it ends, others stay", beat(B, conns=[7, 8]) == {"disconnect": [7, 8]} and beat(B) == {} and beat(A, conns=[7]) == {})
    row = next(p for p in call("/api/admin/peer/list?page=1&page_size=99", token=token)[1]["data"]["list"] if p["id"] == B)["row_id"]
    admin("peer/delete", row_id=row)
    check("deleting it from the list does not unblock it", asks(B, "203.0.113.1") == 423 and any(d["id"] == B and d["state"] == "blocked" for d in rules()["decided"]))
    computer(B)
    check("unblocking", admin("access/computers", ids=[B], state="")["code"] == 0 and asks(B, "203.0.113.1") == 200)
    check("a wrong decision is refused", admin("access/computers", ids=[B], state="x")["code"] == admin("access/computers", ids=[], state="blocked")["code"] == admin("access/computers", ids=["../x"], state="blocked")["code"] == 101)

    check("only approved computers", admin("access/rules", list_on=False, known_only=True)["code"] == 0 and asks(B, "203.0.113.1") == 428 and asks("899999999", "203.0.113.1") == 428 and mark(B) == "unknown")
    m = mail("customer access rules changed")
    check("alert: rules changed", m and "Only approved computers: on" in m[2], m)
    check("a computer in a group counts as approved", asks(A, "203.0.113.1") == 200)
    call("/api/sysinfo", {"id": "810000009", "uuid": "n", "hostname": "NEWPC", "os": "windows", "cpu": "", "memory": "", "version": "1", "username": ""})
    m = mail("new computer waits for approval")
    check("alert: a new computer waits", m and "NEWPC" in m[2], m)
    book = lambda who, i, **k: call("/api/admin/messages/toBook", {"book": 0, "computer": i, "name": "", "note": "", **k}, who)[1]["code"]
    check("a technician's own address book approves nothing", book(tech_token, B) == 0 and asks(B, "203.0.113.1") == 428)
    check("an admin's address book does", book(token, B) == 0 and asks(B, "203.0.113.1") == 200)
    check("approving with the button", asks("810000009", "203.0.113.1") == 428 and admin("access/computers", ids=["810000009"], state="allowed")["code"] == 0 and asks("810000009", "203.0.113.1") == 200)
    check("a technician without the group is still refused", access(limited=True, access_groups=[]) and asks("810000009", "203.0.113.1", tech_token) == 403)
    access(limited=False, access_groups=[])
    admin("access/rules", list_on=False, known_only=False)

    check("the list cannot be on and empty", "Add an address first" in admin("access/rules", list_on=True, known_only=False)["message"])
    wrong = ("", "abc", "203.0.113", "203.0.113.0/33", "0.0.0.0/0", "10.0.0.0/7", "fe80::1%eth0", "203.0.113.1 203.0.113.2")
    check("wrong addresses are refused", all(admin("access/address", name="x", range=r)["code"] == 101 for r in wrong))
    check("addresses and ranges are added", admin("access/address", name="Bank", range=" 203.0.113.7 ")["code"] == admin("access/address", name="Shop", range="198.51.100.77/28")["code"] == admin("access/address", name="Six", range="2001:db8::/32")["code"] == 0
          and [(a["name"], a["range"], a["by"]) for a in rules()["addresses"]] == [("Bank", "203.0.113.7", "admin"), ("Shop", "198.51.100.64/28", "admin"), ("Six", "2001:db8::/32", "admin")], rules()["addresses"])
    check("the same address twice is refused", "already" in admin("access/address", name="y", range="203.0.113.7/32")["message"])
    check("the list is not used before it is on", asks(A, "192.0.2.1") == 200)
    before = {c["id"]: c for c in rules()["computers"]}
    check("the panel sees beforehand who would be shut out", before[A]["listed"] is False and before[A]["ip"] == "198.51.100.9", before)
    check("only the list", admin("access/rules", list_on=True, known_only=False)["code"] == 0 and [asks(A, ip) for ip in ("203.0.113.7", "203.0.113.8", "198.51.100.79", "198.51.100.80", "2001:db8::5", "::ffff:203.0.113.7", "x")] == [200, 451, 200, 451, 200, 200, 451])
    check("without an address nobody gets in, and an offline computer is just offline", asks(A) == 451 and asks(A, "offline") == 200)
    check("technicians come from anywhere", asks(A, "203.0.113.7", tech_token) == 200 and mark(A) == "network")
    check("the last allowed address counts for an open session", beat(A, conns=[1]) == {})
    asks(A, "198.51.100.79")
    check("every network for some hours", admin("access/open", hours=2)["code"] == 0 and asks(A, "192.0.2.1") == 200 and 7000 < rules()["open_until"] - time.time() <= 7200 and beat(A, conns=[1]) == {})
    m = mail("every network allowed for a while")
    check("alert: every network allowed", m and "for 2 hours" in m[2], m)
    check("back to the list: a session from elsewhere ends", admin("access/open", hours=0)["code"] == 0 and asks(A, "192.0.2.1") == 451 and beat(A, conns=[1]) == {"disconnect": [1]} and admin("access/open", hours=169)["code"] == 101)
    ids = {a["name"]: a["id"] for a in rules()["addresses"]}
    check("an address can be changed", admin("access/address", id=ids["Bank"], name="Bank", range="192.0.2.0/24")["code"] == 0 and asks(A, "192.0.2.1") == 200 and asks(A, "203.0.113.7") == 451)
    admin("access/address/delete", id=ids["Shop"]), admin("access/address/delete", id=ids["Six"])
    check("the last address stays while the list is on", "last address" in admin("access/address/delete", id=ids["Bank"])["message"] and asks(A, "192.0.2.1") == 200)
    admin("access/rules", list_on=False, known_only=False)
    check("off again", asks(A, "203.0.113.99") == 200 and admin("access/address/delete", id=ids["Bank"])["code"] == 0 and rules()["addresses"] == [])

    # A customer's name and contact in an address book.
    entries = lambda: {(x["user_id"], x["collection_id"]): x for x in call("/api/admin/address_book/list?page=1&page_size=99", token=token)[1]["data"]["list"] if x["id"] == A}
    check("the contact goes into my address book", book(token, A, name="Sara", note="0912 000 0000") == 0 and (entries()[1, 0]["alias"], entries()[1, 0]["note"], entries()[1, 0]["hostname"]) == ("Sara", "0912 000 0000", "PC" + A), entries())
    check("a second contact is added, the same one is not", book(token, A, note="sara@example.com") == book(token, A, note="0912 000 0000") == 0 and (entries()[1, 0]["alias"], entries()[1, 0]["note"]) == ("Sara", "0912 000 0000\nsara@example.com"), entries())
    admin("address_book_collection/create", name="Customers", user_id=1)
    shared = next(b for b in call("/api/admin/messages/books", token=token)[1]["data"] if b["name"] == "Customers")
    check("a shared book needs the right to write", call("/api/admin/messages/books", token=tech_token)[1]["data"] == [] and book(tech_token, A, book=shared["id"]) == 101 and (1, shared["id"]) not in entries())
    admin("address_book_collection_rule/create", user_id=1, collection_id=shared["id"], rule=2, type=1, to_id=tech_id)
    check("with that right it works", book(tech_token, A, book=shared["id"], name="Ali", note="1") == 0 and entries()[1, shared["id"]]["alias"] == "Ali", entries())
    check("a wrong ID or a long note is refused", book(token, "x") == book(token, A, note="x" * 301) == book(token, A, name="x" * 101) == 101)

    def report_and_strangers():
        # The report: connections become supports, with a note.
        def web(method, path, body=None, tok=None):
            r = urllib.request.Request(BASE + path, json.dumps(body).encode() if body is not None else None, {"content-type": "application/json", **({"authorization": "Bearer " + tok, "api-token": tok, "accept-language": "en"} if tok else {})}, method=method)
            try:
                with urllib.request.urlopen(r) as x: return x.status, json.loads(x.read() or "null")
            except urllib.error.HTTPError as e: return e.code, None
        SID = 17446744073709551557  # larger than a float can hold exactly
        audit = lambda **k: web("POST", "/api/audit/conn", {"id": A, "uuid": "u" + A, "session_id": SID, **k})
        report = lambda t=token, back=3600: web("GET", f"/api/admin/report?from={int(time.time()) - back}&to={int(time.time()) + 60}", tok=t)[1]["data"]["list"]
        active = lambda t=tech_token, kind=0, sid=SID: web("GET", f"/api/audit/conn/active?id={A}&session_id={sid}&conn_type={kind}", tok=t)
        audit(action="new", conn_id=900, ip="198.51.100.1", session_id=0)
        check("a try that did not start is not in the report", report() == [], report())
        asks(A, "203.0.113.99", tech_token)
        audit(conn_id=900, peer=["999", "PC"], type=0)
        r = report()
        check("a running session is in the report", len(r) == 1 and (r[0]["computer"], r[0]["user"], r[0]["ended"], r[0]["kinds"]) == (A, "tech", False, [0]), r)
        guid = active()
        check("the app finds its own session", guid[0] == 200 and len(guid[1]) == 32 and active(sid=SID - 1)[1] == "" and active(kind=1)[1] == "" and active(token)[1] == "" and active(None)[0] == 401, guid)
        audit(action="new", conn_id=901, ip="198.51.100.1", session_id=0), audit(conn_id=901, peer=["999", "PC"], type=1, session_id=5)
        audit(action="close", conn_id=900), audit(action="close", conn_id=901)
        check("the note at the end is saved", web("PUT", "/api/audit", {"guid": guid[1], "note": " Printer driver \n"}, tech_token)[0] == 200 and web("PUT", "/api/audit", {"guid": guid[1], "note": "x"}, token)[0] == 404 and web("PUT", "/api/audit", {"guid": guid[1], "note": "x"})[0] == 401)
        r = report()
        check("two connections are one support", len(r) == 1 and (r[0]["note"], r[0]["ended"], r[0]["kinds"], len(r[0]["ids"])) == ("Printer driver", True, [0, 1], 2), r)
        note = lambda t, text, ids=None: web("POST", "/api/admin/report/note", {"ids": ids or r[0]["ids"], "note": text}, t)[1]["code"]
        check("the note can be changed", note(token, "Printer") == 0 and report()[0]["note"] == "Printer" and note(tech_token, "چاپگر") == 0 and report(tech_token)[0]["note"] == "چاپگر" and note(token, "x" * 501) == 101 and note(token, "x", [99999]) == 101)
        audit(note="From the toolbar")
        check("a note from the toolbar", "From the toolbar" in report()[0]["note"], report())
        call("/api/admin/user/create", {"username": "other", "group_id": 1, "is_admin": False, "status": 1}, token)
        other_id = next(u["id"] for u in call("/api/admin/user/list?page=1&page_size=99", token=token)[1]["data"]["list"] if u["username"] == "other")
        call("/api/admin/user/changePwd", {"id": other_id, "password": TECH_PASSWORD}, token)
        other = login("other", TECH_PASSWORD)["data"]
        if "token" not in other:
            other = second(other["challenge"], totp(other["secret"]))["data"]
        other = other["token"]
        def reach(who, name, **k):
            return admin("user/update", id=who, username=name, group_id=1, is_admin=False, status=1, **k)["code"] == 0
        check("a technician without a group sees no supports", report(other) == [] and note(other, "x") == 101)
        g8, g9 = group("Report A"), group("Report B")
        row = next(p for p in call("/api/admin/peer/list?page=1&page_size=99", token=token)[1]["data"]["list"] if p["id"] == A)
        admin("peer/setGroup", row_ids=[row["row_id"]], group_id=g8)
        check("nor the supports of another group", reach(other_id, "other", limited=True, access_groups=[g9]) and report(other) == [])
        check("but those of the own group, also by a colleague, to read only", reach(other_id, "other", limited=True, access_groups=[g8]) and [x["can_edit"] for x in report(other)] == [False] and note(other, "x") == 101, report(other))
        check("the one who helped can write the note", [x["can_edit"] for x in report(tech_token)] == [True] == [x["can_edit"] for x in report()])
        check("without the group the own supports are gone too", reach(tech_id, "tech", limited=True, access_groups=[g9]) and report(tech_token) == [] and note(tech_token, "x") == 101 and len(report()) == 1)
        reach(tech_id, "tech", limited=False, access_groups=[])
        admin("peer/setGroup", row_ids=[row["row_id"]], group_id=row["group_id"])
        check("wrong dates are refused", web("GET", "/api/admin/report?from=5&to=2", tok=token)[1]["code"] == 101)
        call("/api/admin/user/delete", {"id": other_id}, token)

        # A stranger or an ordinary technician must not get further than this.
        for path, body in (("rustdesk/cmdList", None), ("rustdesk/sendCmd", {"cmd": "h", "target": "21115"}), ("rustdesk/cmdCreate", {"cmd": "x"}), ("rustdesk/cmdDelete", {"id": 1}), ("access", None), ("system", None), ("system/updates", None),
                           ("backup", None), ("backup/run", {}), ("alert", None), ("peer/list", None), ("peer/delete", {"row_id": 1}), ("user/list", None), ("user/update", {"id": tech_id, "is_admin": True}), ("device_group/list", None),
                           ("audit_conn/list", None), ("audit_file/list", None), ("login_log/list", None), ("user_token/list", None), ("oauth/list", None), ("address_book/list", None), ("tag/list", None)):
            a, b = call("/api/admin/" + path, body, tech_token), call("/api/admin/" + path, body)
            check("only for admins: " + path, a[1].get("code") == 403 and b[1].get("code") == 403, (a, b))
        name = lambda: next(p for p in call("/api/admin/peer/list?page=1&page_size=99", token=token)[1]["data"]["list"] if p["id"] == A)["hostname"]
        was, supports = name(), len(report())
        call("/api/sysinfo", {"id": A, "uuid": "stranger", "hostname": "FAKE"})
        check("a stranger cannot rename a computer", name() == was and call("/api/sysinfo", {"id": A, "uuid": "u" + A, "hostname": was + "2"})[0] == 200 and name() == was + "2", (was, name()))
        for u in ("stranger", ""):
            web("POST", "/api/audit/conn", {"id": A, "uuid": u, "action": "new", "conn_id": 950}), web("POST", "/api/audit/conn", {"id": A, "uuid": u, "conn_id": 950, "peer": ["1", "x"]})
        check("a stranger cannot invent a session", len(report()) == supports)
        try:
            h = urllib.request.urlopen(urllib.request.Request(BASE + "/_admin/", headers={"x-forwarded-proto": "https"})).headers
        except urllib.error.HTTPError as e:
            h = e.headers  # the panel itself is not part of this test
        check("browsers get the rules", "frame-ancestors 'none'" in h["content-security-policy"] and h["x-frame-options"] == "DENY" and "max-age" in h["strict-transport-security"], dict(h))
        n = len(call("/api/admin/peer/list?page=1&page_size=99", token=token)[1]["data"]["list"])
        call("/api/sysinfo", {"id": "", "uuid": "x"}), call("/api/sysinfo", {"id": "<b>1</b>", "uuid": "x"})
        check("a wrong ID makes no computer", len(call("/api/admin/peer/list?page=1&page_size=99", token=token)[1]["data"]["list"]) == n)
        check("a huge message is refused", call("/api/login", {"username": "x" * (5 << 20), "password": "y"})[0] in (400, 413))

    report_and_strangers()

    # Tickets: both sides write, and a closed one can be opened again.
    ticket = lambda t: call("/api/help/state", {"token": t})[1]["data"]
    say = lambda text, who=None: call("/api/admin/messages/reply", {"id": h, "text": text}, who or tech_token)[1]
    answer = lambda t, text: call("/api/help/reply", {"token": t, "text": text})[1]
    entry = lambda: next(x for x in inbox()["data"]["list"] if x["id"] == h)
    t0 = help_token
    check("a ticket has a number", ticket(t0)["number"] == 1000 + h == entry()["number"] and ticket(t0)["message"] == "Printer")
    check("writing needs a sign-in and a text", call("/api/admin/messages/reply", {"id": h, "text": "x"})[1]["code"] == 403 and say(" ")["code"] == 101 and say("x" * 2001)["code"] == 101)
    r = answer(t0, "It is back <b>")
    check("the customer opens a closed ticket again by writing", r["code"] == 0 and r["data"]["state"] == "waiting" and entry()["done_at"] == 0 and entry()["replies"][-1]["text"] == "It is back <b>", r)
    m = mail(f"answer in ticket #{1000 + h}")
    check("alert: answer in a ticket", m and "It is back" in m[2] and t0 not in m[2], m)
    check("the panel hears of it", call("/api/admin/messages/open", token=token)[1]["data"]["answer"] == entry()["replies"][-1]["id"])
    check("the technician answers, and takes it by that", say("Turn it off and on")["code"] == 0 and entry()["taken_by"] == "tech")
    r = ticket(t0)
    check("the customer sees the answer, but no username", r["state"] == "taken" and [(x["by"], x["text"]) for x in r["replies"]] == [("", "It is back <b>"), ("technician", "Turn it off and on")] and '"tech"' not in json.dumps(r), r)
    check("a stranger cannot write or read", answer("wrong", "x")["code"] == 104 and answer("", "x")["code"] == 104 and ticket("wrong")["number"] == 0)
    check("an empty answer is refused", answer(t0, " ")["code"] == 101)
    r = call("/api/help/list", {"tokens": [t0, "wrong", "", t]})[1]["data"]
    check("the app can list its own tickets", [x["token"] for x in r] == [t0, t] and r[1]["state"] == "done", r)
    page = next(x["id"] for x in inbox()["data"]["list"] if not x["device"])
    check("a message from the web page cannot be answered in an app", call("/api/admin/messages/reply", {"id": page, "text": "x"}, token)[1]["code"] == 101)
    codes = [answer(t0, f"n{i}")["code"] for i in range(21)]
    check("a ticket cannot be flooded", codes == [0] * 19 + [102] * 2, codes)
    check("deleting takes the answers along", call("/api/admin/messages/delete", {"id": h}, token)[1]["code"] == 0 and ticket(t0) == {"state": "done", "number": 0, "message": "", "at": 0, "replies": []})
    codes = [ask()["code"] for _ in range(5)]
    check("one computer cannot flood", codes[:4] == [0] * 4 and codes[4] != 0, codes)
    check("a stranger cannot use up another computer's requests", ask(ip="10.5.0.2")["code"] == 0)
    check("others in the same office still can ask", ask(id="222333444")["code"] == 0)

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
    shutil.rmtree(server_data, ignore_errors=True)
    subprocess.run(["sudo", "rm", "-rf", "--", host])
