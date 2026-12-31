"""Answers setup.sh's questions like a person, then installs Sarvdesk and looks at the result. Changes this machine."""
import json, os, re, ssl, subprocess, sys, time, urllib.request
sys.path[:0] = ["/home/runner/.local/lib/python3.12/site-packages"]
import pexpect

HERE = os.path.dirname(os.path.abspath(__file__))
NAME, IP = "desk.sarvdesk.test", "203.0.113.7"
sh = lambda c: subprocess.run(c, shell=True, capture_output=True, text=True).stdout


def check(name, ok, more=""):
    print("ok   " if ok else "WRONG", name, "" if ok else more, flush=True)
    if not ok:
        raise SystemExit(1)


def run(answers, env={}, timeout=1200):
    p = pexpect.spawn("bash", [HERE + "/setup.sh"], env={**os.environ, "TLS_INTERNAL": "1", **env}, encoding="utf-8", timeout=timeout)
    p.logfile_read = sys.stdout
    for question, answer in answers:
        p.expect_exact(question)
        p.sendline(answer)
    p.expect(pexpect.EOF)
    p.close()
    return p.exitstatus, p.before


# A name without a DNS record stops before anything is changed.
start = [("Name of your server", "not a name"), ("does not look right", NAME), ("Public IP", IP), ("Choose 1 or 2", ""), ("Time zone", "Mars/Base"), ("Write it like", "Asia/Tehran")]
code, text = run(start + [("Is this right", ""), ("Continue anyway", "")])
check("a missing DNS record stops it", code == 1 and "Nothing was changed" in text and not os.path.exists("/docker/sarvdesk"), text)

with open("/etc/hosts", "a") as f:
    f.write(f"{IP} {NAME}\n")
# The second answer about HTTPS is wrong first, and corrected.
code, text = run([("Name of your server", "https://" + NAME + "/"), ("Public IP", IP), ("Choose 1 or 2", "2"), ("Private IP", "10.0.0.5"),
                  ("Name for the remote", ""), ("Time zone", "Asia/Tehran"), ("Is this right", "n")] + [("Name of your server", NAME)] + start[2:] + [("Is this right", "y")])
check("the setup finishes", code == 0 and "All done." in text and "MISSING" not in text)
check("the containers hold only our programs", sorted(sh("docker images --format '{{.Repository}}'").split()) == ["sarvdesk/api", "sarvdesk/server"], sh("docker images"))
check("the time zone is kept", "TIMEZONE=Asia/Tehran" in open("/docker/sarvdesk/.env").read())
firewall = sh("ufw status")
check("the panel's own port is closed", "21114" not in firewall and "443" in firewall and "21116/udp" in firewall, firewall)

time.sleep(3)
check("browsers start with a small step", "initrwnd 1" in sh("ip -4 route show default"), sh("ip -4 route show default"))
sh("ip route change $(ip -4 route show default | head -1 | sed 's/ initrwnd [0-9]*//')")
gone = "initrwnd" not in sh("ip -4 route show default")
time.sleep(75)
check("also after the network was renewed", gone and "initrwnd 1" in sh("ip -4 route show default"), sh("ip -4 route show default; systemctl status sarvdesk-net.timer sarvdesk-net.service"))
check("Sarvdesk is installed", "Technicians now have to sign in" in text and os.path.exists("/docker/sarvdesk/app/apimain"))

ctx = ssl._create_unverified_context()
class ToMe(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *a):
        return None
sh(f"sed -i 's/^{IP} /127.0.0.1 /' /etc/hosts")
opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), urllib.request.HTTPSHandler(context=ctx), ToMe)
def page(path, data=None):
    q = urllib.request.Request(f"https://{NAME}{path}", data and json.dumps(data).encode(), {"content-type": "application/json"})
    try:
        with opener.open(q, timeout=10) as a:
            return a.status, a.read().decode()
    except urllib.error.HTTPError as e:
        return e.code, e.headers.get("location") or e.read().decode()
check("the panel answers over HTTPS", page("/_admin/")[0] == 200)
check("the download page answers", "Sarvdesk" in page("/download?lang=en")[1] and "سرودسک" in page("/download")[1])
check("the bare name leads to the download page", page("/") == (302, "/download"), page("/"))
password = open("/docker/sarvdesk/admin-password.txt").read().strip()
r = page("/api/admin/login", {"username": "admin", "password": password})
check("the first password works", r[0] == 200 and "error" not in r[1].lower(), r[1][:300])
web = lambda path: sh(f"curl -sk --http1.1 -m 3 -o /dev/null -w '%{{http_code}}' -H 'Connection: Upgrade' -H 'Upgrade: websocket' -H 'Sec-WebSocket-Version: 13' -H 'Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==' https://{NAME}{path}")
check("the apps get through by HTTPS", web("/ws/id") == web("/ws/relay") == "101", web("/ws/id") + web("/ws/relay"))
# A server from before that gets it with its next update.
caddy = "/etc/caddy/Caddyfile"
full = open(caddy).read()
with open(caddy, "w") as f:
    f.write(re.sub(r"\treverse_proxy /ws/\w+ .*?\n\t}\n", "", full, flags=re.S))
sh("systemctl restart caddy")
check("it is gone for the test", "/ws/" not in open(caddy).read() and web("/ws/id") != "101")
update = subprocess.run(["bash", HERE + "/install-server.sh"], capture_output=True, text=True, env={**os.environ, "BASE": "/docker/sarvdesk"})
time.sleep(2)
check("an update adds it", update.returncode == 0 and open(caddy).read() == full and web("/ws/id") == web("/ws/relay") == "101" and page("/_admin/")[0] == 200, update.stdout[-2000:] + update.stderr[-2000:] + open(caddy).read())
check("the list of places is there for the map", int(sh("stat -Lc %s /docker/sarvdesk/data/places/places.bin")) > 30_000_000 and "/app/places" in sh("docker inspect sarvdesk-api"))
check("connecting needs a sign-in", page("/api/connect?id=1")[0] == 401)
check("the ID server checks it", "Technicians have to sign in: true" in sh("docker logs sarvdesk-hbbs 2>&1"))

key = sh("grep ^PUBLIC_KEY= /docker/sarvdesk/.env")
code, text = run([])
check("a second run asks nothing and keeps the key", code == 0 and "questions" not in text and key and key == sh("grep ^PUBLIC_KEY= /docker/sarvdesk/.env"))
check("and keeps our version", "Technicians have to sign in: true" in sh("docker logs sarvdesk-hbbs 2>&1"))
old = "/docker/sarvdesk/backups/"
for name in ("api-20200101-000000", "api-20200102-000000", "api-20200103-000000", "mine"):
    os.makedirs(old + name)
code, text = run([], {"PROXY_IP": "10.0.0.5"})
firewall = sh("ufw status")
check("it can move behind a proxy", code == 0 and "21114/tcp                  ALLOW       10.0.0.5" in firewall and "443" not in firewall and "inactive" in sh("systemctl is-active caddy"), firewall)
left = sorted(os.listdir(old))
copies = [n for n in left if n.startswith("api-")]
check("the newest three copies stay, and nothing else is removed", len(copies) == 3 and copies[-1] > "api-2026" and "api-20200101-000000" not in copies and "mine" in left, left)
check("and only that proxy is trusted", "10.0.0.5" in sh("docker inspect sarvdesk-api"))
print("The setup works.")
