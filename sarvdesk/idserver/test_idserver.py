"""Runs the ID server and relay with a stand-in for the API: test_idserver.py HBBS HBBR RENDEZVOUS_PROTO"""
import hashlib, http.server, os, socket, struct, subprocess, sys, tempfile, threading, time
import nacl.bindings as sodium
from grpc_tools import protoc

HBBS, HBBR, PROTO = map(os.path.abspath, sys.argv[1:])
work = tempfile.mkdtemp()
assert protoc.main(["", "-I" + os.path.dirname(PROTO), "--python_out=" + work, PROTO]) == 0
sys.path.insert(0, work)
import rendezvous_pb2 as r

GOOD, SEEN, ANSWER, ASKED = "good-token", [], [None], []


class Api(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        SEEN.append(self.headers.get("Authorization"))
        ASKED.append(self.path)
        self.send_response(ANSWER[0] or (200 if SEEN[-1] == "Bearer " + GOOD else 401))
        self.send_header("Content-Length", "0")
        self.end_headers()

    def log_message(self, *a):
        pass


api = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Api)
threading.Thread(target=api.serve_forever, daemon=True).start()
PORT = 31116
# The relay takes connections from 127.0.0.1 as commands, so the test comes from outside.
with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as probe:
    probe.connect(("192.0.2.1", 9))
    ADDRESS = probe.getsockname()[0]


class Conn:
    def __init__(self, port=PORT, secure=None):
        self.s = socket.create_connection((ADDRESS, port), timeout=8)
        self.out = self.inn = None
        self.n = [0, 0]
        self.alive = True
        if secure is not None:
            self.handshake(secure)

    def handshake(self, version):
        offer = self.get().key_exchange
        pk = sodium.crypto_sign_open(offer.keys[0], server_pk)
        signed = sodium.crypto_sign_open(offer.signed_params, server_pk)
        params = r.KxParams.FromString(signed.removeprefix(b"rdkx-params"))
        assert signed.startswith(b"rdkx-params") and params.pk == pk and pk[31] & 0x80 and params.version == offer.version == 1
        mine, secret = sodium.crypto_box_keypair()
        key = os.urandom(32)
        m = r.RendezvousMessage()
        m.key_exchange.keys.extend([mine, sodium.crypto_box(key, bytes(24), pk, secret)])
        m.key_exchange.version = version
        self.send(m)
        sub = lambda d: hashlib.blake2b(b"rdkx-spl" + bytes([d]) + struct.pack("<II", 1, 1) + mine + pk, digest_size=32, key=key).digest()
        self.out, self.inn = (sub(1), sub(2)) if version else (key, key)

    def nonce(self, i):
        self.n[i] += 1
        return struct.pack("<Q", self.n[i]) + bytes(16)

    def send(self, m):
        b = m.SerializeToString()
        if self.out:
            b = sodium.crypto_secretbox(b, self.nonce(0), self.out)
        n = len(b)
        head = bytes([n << 2]) if n <= 0x3F else struct.pack("<H", n << 2 | 1) if n <= 0x3FFF else struct.pack("<I", n << 2 | 3)
        self.s.sendall(head + b)

    def read(self, n):
        b = b""
        while len(b) < n:
            part = self.s.recv(n - len(b))
            if not part:
                raise EOFError
            b += part
        return b

    def get(self):
        first = self.read(1)
        size = (first[0] & 3) + 1
        n = int.from_bytes(first + self.read(size - 1), "little") >> 2
        b = self.read(n)
        if not b:  # a sign of life, never encrypted
            if self.alive:
                self.s.sendall(b"\0")
            return r.RendezvousMessage()
        if self.inn:
            b = sodium.crypto_secretbox_open(b, self.nonce(1), self.inn)
        return r.RendezvousMessage.FromString(b)

    def answer(self):
        while True:
            m = self.get()
            if m.WhichOneof("union") not in ("key_exchange", None):
                return m


class Web(Conn):
    """The same by HTTPS: our web server takes the encryption off and says who it is for."""
    def __init__(self, port=PORT + 2, ip="198.51.100.7", host="127.0.0.1", forged=""):
        self.s = socket.create_connection((host, port), timeout=8)
        self.out = self.inn = None
        self.alive = True
        self.s.sendall((f"GET / HTTP/1.1\r\nHost: x\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\n"
                        f"Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\nX-Forwarded-For: {forged}\r\nX-Real-IP: {ip}\r\n\r\n").encode())
        head = b""
        while not head.endswith(b"\r\n\r\n"):
            head += self.read(1)
        assert b" 101 " in head, head

    def frame(self, b):
        n = len(b)
        size = bytes([0x80 | n]) if n < 126 else b"\xfe" + struct.pack(">H", n)
        self.s.sendall(b"\x82" + size + bytes(4) + b)

    def send(self, m):
        self.frame(m.SerializeToString())

    def frame_in(self):
        kind, n = self.read(2)
        if n == 126:
            n = struct.unpack(">H", self.read(2))[0]
        b = self.read(n)
        if kind & 15 == 8:
            raise EOFError
        return b

    def get(self):
        b = self.frame_in()
        if not b and self.alive:
            self.frame(b"")
        return r.RendezvousMessage.FromString(b)


def check(name, ok, more=""):
    print(("ok    " if ok else "WRONG ") + name, "" if ok else more, flush=True)
    if not ok:
        raise SystemExit(1)


def start(program, port, **env):
    log = open(work + "/" + os.path.basename(program) + ".log", "a")
    p = subprocess.Popen([program, "-p", str(port)], cwd=work, env={**os.environ, "RUST_LOG": "info", **env}, stdout=log, stderr=log)
    for _ in range(100):
        try:
            return socket.create_connection(("127.0.0.1", port), timeout=1).close() or p
        except OSError:
            time.sleep(0.1)
    raise SystemExit(open(log.name).read())


PERMITS = f"127.0.0.1:{PORT + 1}"
WEB = dict(IP_HEADER="X-Real-IP", TRUSTED_PROXY_CIDRS="127.0.0.1/32")
hbbr = start(HBBR, PORT + 1, SARVDESK_RELAY_PERMITS=PERMITS, **WEB)
hbbs = start(HBBS, PORT, SARVDESK_SIGN_IN_URL=f"http://127.0.0.1:{api.server_address[1]}/check", ALWAYS_USE_RELAY="Y", SARVDESK_RELAY_PERMITS=PERMITS, **WEB)
try:
    import base64
    KEY = open(work + "/id_ed25519.pub").read().strip()
    server_pk = base64.b64decode(KEY)

    # A customer's computer needs no sign-in to be reachable.
    pc = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    pc.connect((ADDRESS, PORT))
    pc.settimeout(5)

    def tell(m):
        pc.send(m.SerializeToString())
        return r.RendezvousMessage.FromString(pc.recv(2000))

    def silent(sock, seconds=1):
        sock.settimeout(seconds)
        try:
            return sock.recv(2000) and False
        except socket.timeout:
            return True
        finally:
            sock.settimeout(5)

    ID = "123456789"
    m = r.RendezvousMessage()
    m.register_pk.id, m.register_pk.uuid, m.register_pk.pk = ID, b"uuid", os.urandom(32)
    check("a customer's computer registers", tell(m).register_pk_response.result == r.RegisterPkResponse.OK)

    def online():
        m = r.RendezvousMessage()
        m.register_peer.id = ID
        return tell(m).WhichOneof("union") == "register_peer_response"

    check("it is online", online() and not SEEN)

    def punch(token, secure=None, key=None):
        c = Conn(secure=secure)
        m = r.RendezvousMessage()
        m.punch_hole_request.id, m.punch_hole_request.licence_key, m.punch_hole_request.token = ID, key or KEY, token
        c.send(m)
        return c

    refused = lambda c: c.answer().punch_hole_response.other_failure
    for name, token, secure in (("without a sign-in", "", None), ("with a made-up token", "x", None), ("with an old token", "old", 1), ("with a strange token", "a\r\nb", 1)):
        check(name + " a session is refused", refused(punch(token, secure)) == "Sign in first, then connect.")
    check("the customer's computer hears nothing of it", silent(pc))
    check("a wrong server key is refused before the sign-in is checked", punch(GOOD, 1, "x" * 44).answer().punch_hole_response.failure == r.PunchHoleResponse.LICENSE_MISMATCH and "Bearer " + GOOD not in SEEN)

    for name, secure in (("new", 1), ("older", 0)):
        c = punch(GOOD, secure)
        heard = r.RendezvousMessage.FromString(pc.recv(2000))
        # Both are on one machine here, so without the relay rule this would be fetch_local_addr.
        check(f"a signed-in technician gets through ({name} encryption), over the relay", heard.WhichOneof("union") == "punch_hole" and heard.punch_hole.nat_type == r.SYMMETRIC, heard)
        # The customer's computer answers with a relay session.
        b = Conn()
        m = r.RendezvousMessage()
        m.relay_response.socket_addr, m.relay_response.uuid, m.relay_response.relay_server = heard.punch_hole.socket_addr, "abc-" + name, "relay.example"
        m.relay_response.id, m.relay_response.version = ID, "1.5.5"
        b.send(m)
        got = c.answer().relay_response
        check("the technician hears the answer", got.uuid == "abc-" + name and got.relay_server == "relay.example" and sodium.crypto_sign_open(got.pk, server_pk), got)
        ends = []
        for _ in range(2):
            e = Conn(PORT + 1)
            m = r.RendezvousMessage()
            m.request_relay.uuid, m.request_relay.licence_key = got.uuid, KEY
            e.send(m)
            ends.append(e.s)
            time.sleep(0.3)
        ends[0].sendall(b"picture")
        check("the relay carries the session", ends[1].recv(100) == b"picture")

    # The key is in every app, so it must not be enough to use the relay.
    def leg(uuid):
        e = Conn(PORT + 1)
        m = r.RendezvousMessage()
        m.request_relay.uuid, m.request_relay.licence_key = uuid, KEY
        e.send(m)
        return e.s

    def dropped(s):
        try:
            return s.recv(1) == b""
        except ConnectionError:
            return True

    ends = [leg("strangers"), leg("strangers")]
    check("two strangers with the key cannot use the relay", all(dropped(e) for e in ends))
    b = Conn()
    m = r.RendezvousMessage()
    m.relay_response.uuid, m.relay_response.relay_server, m.relay_response.id = "forged", "relay.example", ID
    # An address in the ID server's own format, of somebody who is not waiting.
    m.relay_response.socket_addr = heard.punch_hole.socket_addr
    b.send(m)
    check("a made-up answer to the ID server gives no permit", dropped(leg("forged")))
    outside = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    outside.sendto(b"outside", (ADDRESS, PORT + 1))
    check("a permit from outside does not count", dropped(leg("outside")))

    def relay(token, secure):
        c = Conn(secure=secure)
        m = r.RendezvousMessage()
        m.request_relay.id, m.request_relay.uuid, m.request_relay.token, m.request_relay.relay_server = ID, "def", token, "relay.example"
        c.send(m)
        return c

    check("it is still online", online())
    check("asking for the relay directly needs the sign-in too", relay("", None).answer().relay_response.refuse_reason == relay("x", 1).answer().relay_response.refuse_reason == "Sign in first, then connect." and silent(pc))
    relay(GOOD, 1)
    heard = r.RendezvousMessage.FromString(pc.recv(2000))
    check("a signed-in technician can ask for the relay, and the token stays here", heard.request_relay.uuid == "def" and not heard.request_relay.token, heard)
    ends = [leg("def"), leg("def")]
    time.sleep(0.5)
    ends[0].sendall(b"direct")
    check("and the relay carries that session too", ends[1].recv(100) == b"direct")

    m = r.RendezvousMessage()
    m.punch_hole_request.id, m.punch_hole_request.licence_key, m.punch_hole_request.token = ID, KEY, ""
    pc.send(m.SerializeToString())
    check("there is no way around it by UDP", silent(pc))

    c = Conn(secure=1)
    c.s.sendall(bytes([20 << 2]) + os.urandom(20))
    try:
        c.get()
        check("a broken encrypted message ends the connection", False)
    except (EOFError, OSError):
        check("a broken encrypted message ends the connection", True)
    c = Conn()
    c.get()
    m = r.RendezvousMessage()
    m.key_exchange.keys.extend([b"short", b"x"])
    c.send(m)
    try:
        c.get()
        check("a broken handshake ends the connection", False)
    except (EOFError, OSError):
        check("a broken handshake ends the connection", True)

    GOOD = "nobody"
    # A computer in a network without UDP stays connected by TCP instead.
    def by_tcp(who, uuid=b"tcp", key=os.urandom(32), secure=1):
        c = Conn(secure=secure)
        m = r.RendezvousMessage()
        m.register_pk.id, m.register_pk.uuid, m.register_pk.pk = who, uuid, key
        c.send(m)
        return c, (c.answer().register_pk_response.result if secure else None)

    def is_online(*ids):
        c = Conn(PORT - 1)
        m = r.RendezvousMessage()
        m.online_request.id = "1"
        m.online_request.peers.extend(ids)
        c.send(m)
        b = c.answer().online_response.states
        return [bool(b[i // 8] >> (7 - i % 8) & 1) for i in range(len(ids))]

    def ask(who, token=GOOD):
        c = Conn(secure=1)
        m = r.RendezvousMessage()
        m.punch_hole_request.id, m.punch_hole_request.token, m.punch_hole_request.licence_key = who, token, KEY
        c.send(m)
        return c

    T, KEY_T = "222333444", os.urandom(32)
    far, res = by_tcp(T, key=KEY_T)
    check("a computer registers by TCP", res == r.RegisterPkResponse.OK and is_online(T, "999999999") == [True, False], res)
    check("not without encryption", by_tcp("222333445", secure=None)[1] is None and is_online("222333445") == [False])
    check("another computer cannot take its ID", by_tcp(T, uuid=b"thief")[1] == r.RegisterPkResponse.UUID_MISMATCH and is_online(T) == [True])
    check("it needs the sign-in too", refused(ask(T, "x")) == "Sign in first, then connect.")
    tech = ask(T)
    heard = far.answer()
    check("a technician reaches it, over the relay", heard.WhichOneof("union") == "punch_hole" and heard.punch_hole.nat_type == r.SYMMETRIC, heard)
    back = Conn(secure=1)
    m = r.RendezvousMessage()
    m.relay_response.socket_addr, m.relay_response.uuid, m.relay_response.relay_server, m.relay_response.id, m.relay_response.version = heard.punch_hole.socket_addr, "tcp-1", "relay.example", T, "1.5.5"
    back.send(m)
    check("and hears its answer", tech.answer().relay_response.uuid == "tcp-1")
    ends = [leg("tcp-1"), leg("tcp-1")]
    ends[0].sendall(b"by tcp")
    check("the relay carries that session", ends[1].recv(100) == b"by tcp")

    def ws_dropped(c):
        try:
            c.frame_in()
            return False
        except (EOFError, OSError):
            return True

    # The same for everything by HTTPS, which is how our apps work.
    def by_web(who, uuid=b"web", key=os.urandom(32), **more):
        c = Web(**more)
        m = r.RendezvousMessage()
        m.register_pk.id, m.register_pk.uuid, m.register_pk.pk = who, uuid, key
        c.send(m)
        return c, c.answer().register_pk_response.result

    def web_leg(uuid):
        c = Web(PORT + 3)
        m = r.RendezvousMessage()
        m.request_relay.uuid, m.request_relay.licence_key = uuid, KEY
        c.send(m)
        return c

    W, KEY_W = "333444555", os.urandom(32)
    web, res = by_web(W, key=KEY_W, forged="203.0.113.99")
    office, res2 = by_web("333444556")
    check("a computer registers by HTTPS, and a second one in the same office", res == res2 == r.RegisterPkResponse.OK and is_online(W, "333444556") == [True, True], (res, res2))
    check("nobody registers there from outside, without HTTPS", by_web("333444557", host=ADDRESS)[1] == r.RegisterPkResponse.NOT_SUPPORT and is_online("333444557") == [False])
    check("another computer cannot take its ID either", by_web(W, uuid=b"thief")[1] == r.RegisterPkResponse.UUID_MISMATCH and is_online(W) == [True])
    c = Web()
    m = r.RendezvousMessage()
    m.online_request.id = "1"
    m.online_request.peers.extend([W, "999999999"])
    c.send(m)
    check("a technician sees by HTTPS who is online", c.answer().online_response.states == b"\x80")

    def ask_web(token):
        c = Web(ip="198.51.100.8")
        m = r.RendezvousMessage()
        m.punch_hole_request.id, m.punch_hole_request.token, m.punch_hole_request.licence_key = W, token, KEY
        c.send(m)
        return c
    check("by HTTPS a session needs the sign-in too", refused(ask_web("x")) == "Sign in first, then connect.")
    ASKED.clear()
    tech = ask_web(GOOD)
    heard = web.answer()
    check("by HTTPS a technician reaches it", heard.WhichOneof("union") == "punch_hole", heard)
    check("the white list sees its real address, not a forged one", ASKED == [f"/check?id={W}&ip=198.51.100.7"], ASKED)
    back = Web()
    m = r.RendezvousMessage()
    m.relay_response.socket_addr, m.relay_response.uuid, m.relay_response.relay_server, m.relay_response.id, m.relay_response.version = heard.punch_hole.socket_addr, "web-1", "relay.example", W, "1.5.5"
    back.send(m)
    check("and hears its answer by HTTPS", tech.answer().relay_response.uuid == "web-1")
    ends = [web_leg("web-1"), web_leg("web-1")]
    time.sleep(0.3)
    ends[0].frame(b"p" * 60000)
    check("the relay carries the session by HTTPS", ends[1].frame_in() == b"p" * 60000)
    ends[1].frame(b"back")
    check("in both directions", ends[0].frame_in() == b"back")
    check("strangers get no relay by HTTPS", ws_dropped(web_leg("web-strangers")))
    relay_web = Web(ip="198.51.100.8")
    m = r.RendezvousMessage()
    m.request_relay.id, m.request_relay.uuid, m.request_relay.token, m.request_relay.relay_server = W, "web-2", GOOD, "relay.example"
    relay_web.send(m)
    check("a technician can ask for the relay by HTTPS", web.answer().request_relay.uuid == "web-2")
    ends = [web_leg("web-2"), leg("web-2")]
    time.sleep(0.3)
    ends[0].frame(b"mixed")
    check("one side by HTTPS and one by TCP work together", ends[1].recv(100) == b"\x14mixed")

    def stay(c):
        try:
            while True:
                c.get()
        except (EOFError, OSError):
            pass
    far.s.settimeout(60)
    threading.Thread(target=stay, args=(far,), daemon=True).start()
    for c in (web, office):
        c.s.settimeout(60)
        threading.Thread(target=stay, args=(c,), daemon=True).start()
    dead, _ = by_tcp("222333446")
    dead.alive = False
    time.sleep(34)
    check("it stays online by itself, one that stopped answering does not", is_online(T, "222333446") == [True, False], is_online(T, "222333446"))
    check("by HTTPS it stays online too", is_online(W, "333444556") == [True, True])
    office.s.close()
    time.sleep(1)
    check("and is offline at once when it leaves", is_online(W, "333444556") == [True, False])
    again, res = by_tcp(T, key=KEY_T)
    time.sleep(12)
    again.get()
    check("after a new connection it is still reachable", res == r.RegisterPkResponse.OK and ask(T) and again.answer().WhichOneof("union") == "punch_hole")
    again.s.close()
    time.sleep(1)
    asked = {a.split("&")[0] for a in ASKED}
    check("when it leaves it is offline at once", is_online(T) == [False] and ask(T).answer().punch_hole_response.failure == r.PunchHoleResponse.OFFLINE)
    check("the API is asked about that computer too", "/check?id=" + T in asked, asked)
    ASKED.clear()
    online()

    check("a blocked technician is refused at once", refused(punch("good-token", 1)) == "Sign in first, then connect.")
    GOOD = "good-token"
    check("the API is asked about this computer", set(ASKED) == {f"/check?id={ID}&ip={ADDRESS}"}, set(ASKED))
    ANSWER[0] = 403
    check("a technician without access to the computer is refused", refused(punch(GOOD, 1)) == relay(GOOD, 1).answer().relay_response.refuse_reason == "You do not have access to this computer." and silent(pc))
    for ANSWER[0], why in (423, "This computer is blocked."), (428, "This computer is not approved yet. Ask an administrator."), (451, "This computer is not in an allowed network."):
        check(why, refused(punch(GOOD, 1)) == relay(GOOD, 1).answer().relay_response.refuse_reason == why and silent(pc))
    ANSWER[0] = None
    c = Conn(secure=1)
    m = r.RendezvousMessage()
    m.punch_hole_request.id, m.punch_hole_request.licence_key, m.punch_hole_request.token = "555555555", KEY, GOOD
    c.send(m)
    check("a computer that is not connected has no address", c.answer().punch_hole_response.failure == r.PunchHoleResponse.ID_NOT_EXIST and ASKED[-1] == "/check?id=555555555&ip=offline", ASKED[-1])
    ANSWER[0] = 500
    check("a failing API lets nobody in", "could not check" in refused(punch(GOOD, 1)))
    api.shutdown()
    api.server_close()
    check("a missing API lets nobody in", "could not check" in refused(punch(GOOD, 1)))
    check("customers' computers stay online without it", online())
    check("both programs still run", hbbs.poll() is None and hbbr.poll() is None)
    text = open(work + "/hbbs.log").read()
    check("no token is in the log", "good-token" not in text and "Technicians have to sign in: true" in text, text)

    hbbs.terminate()
    hbbs.wait()
    hbbr.terminate()
    hbbr.wait()
    hbbs, hbbr = start(HBBS, PORT), start(HBBR, PORT + 1)
    ends = [leg("open"), leg("open")]
    time.sleep(0.5)
    ends[0].sendall(b"x")
    check("without the setting the relay works like the original", ends[1].recv(9) == b"x")
    m = r.RendezvousMessage()
    m.register_pk.id, m.register_pk.uuid, m.register_pk.pk = ID, b"uuid", os.urandom(32)
    tell(m), online()
    punch("")
    check("without the setting it works like the original", r.RendezvousMessage.FromString(pc.recv(2000)).WhichOneof("union") == "fetch_local_addr")
finally:
    hbbs.kill()
    hbbr.kill()
print("The ID server works.")
