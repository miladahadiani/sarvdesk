"""Checks sarvdesk-host.py with harmless stand-ins for apt and systemctl."""
import json, os, stat, subprocess, sys, tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
root = tempfile.mkdtemp()
base, tools, run, conf = root + "/base", root + "/bin", root + "/run", root + "/52sarvdesk"
for d in (tools, run, base + "/data/host/ask"):
    os.makedirs(d)
ask, state = base + "/data/host/ask/request", base + "/data/host/state/"
for name, text in {
    "apt": 'echo "Listing..."; echo "zlib/noble-updates 2.0 amd64 [upgradable from: 1.0]"; echo "openssl/noble-updates,noble-security 3.1 amd64 [upgradable from: 3.0]"',
    "apt-get": f'[ "$1" = -s ] && {{ cat {root}/plan; exit; }}; echo "apt-get $*" >> {root}/calls; [ ! -f {root}/broken ]',
    "apt-mark": "echo libglapi-mesa; echo docker-ce",
    "apt-config": "true",
    "systemctl": f'echo "systemctl $*" >> {root}/calls',
}.items():
    with open(f"{tools}/{name}", "w") as f:
        f.write("#!/bin/sh\n" + text + "\n")
    os.chmod(f"{tools}/{name}", 0o755)
with open(conf, "w") as f:
    f.write('// mine\nAPT::Periodic::Unattended-Upgrade "1";\nUnattended-Upgrade::Allowed-Origins { "x"; };\nUnattended-Upgrade::Automatic-Reboot-Time "04:00";\n')


def go(request=None):
    if request is not None:
        with open(ask, "w") as f:
            f.write(request)
    env = {**os.environ, "PATH": tools + ":" + os.environ["PATH"], "SARVDESK_TEST": "1", "SARVDESK_FOLDER": base, "SARVDESK_APT_CONF": conf, "SARVDESK_RUN": run}
    r = subprocess.run([sys.executable, "-I", HERE + "/sarvdesk-host.py"], env=env, capture_output=True, text=True)
    assert r.returncode == 0, r.stderr
    assert not os.path.lexists(ask), "the request has to be gone"
    with open(state + "status.json") as f:
        return json.load(f)


def calls():
    try:
        with open(root + "/calls") as f:
            return f.read()
    except OSError:
        return ""


ID = "0123456789abcdef"
s = go()
assert [p["name"] for p in s["waiting"]] == ["openssl", "zlib"] and s["waiting"][0]["security"] and not s["waiting"][1]["security"], s
assert s["auto"] and s["restart_at"] == "04:00" and not s["restart_needed"] and s["task"] is None, s
assert calls() == "", "looking must change nothing"

for bad in ("", "update", "rm -rf / " + ID, f"update {ID}; reboot", f"update {ID}\nrestart {ID}", f"settings {ID}", f"update {ID} on 04:00", f"settings {ID} on 25:00", f"settings {ID} on 04:00\"; x", "A" * 5000):
    assert go(bad)["task"] is None and calls() == "", bad

secret = root + "/secret"
with open(secret, "w") as f:
    f.write(f"update {ID}")
os.symlink(secret, ask)
assert go()["task"] is None and calls() == "" and os.path.exists(secret), "links are refused"

s = go(f"check {ID}\n")
assert s["task"]["id"] == ID and s["task"]["phase"] == "done" and "update" in calls() and "upgrade" not in calls(), s
s = go(f"update {ID}")
assert s["task"]["phase"] == "done" and "--with-new-pkgs upgrade" in calls(), s
with open(state + "log.txt") as f:
    assert "$ apt-get" in f.read()

for plan, goes in (("Remv libglapi-mesa [24.0]\nInst libgl1-amber-dri [21.3]", True), ("Inst zlib [1.0]", True), ("", False),
                   ("Remv docker-ce [5]\nInst zlib [1.0]", False), ("Remv nginx [1]\nInst zlib [1.0]", False)):
    with open(root + "/plan", "w") as f:
        f.write(plan + "\n")
    before = calls().count(" dist-upgrade")
    assert go(f"update {ID}")["task"]["phase"] == "done" and calls().count(" dist-upgrade") - before == goes, plan

open(root + "/broken", "w").close()
assert go(f"update {ID}")["task"]["phase"] == "failed"
os.unlink(root + "/broken")

s = go(f"settings {ID} off 02:30")
with open(conf) as f:
    text = f.read()
assert not s["auto"] and s["restart_at"] == "02:30" and "// mine" in text and "Allowed-Origins" in text and text.count("Reboot-Time") == 1, text
assert go(f"settings {ID} on 04:15")["auto"]

open(run + "/reboot-required", "w").close()
s = go(f"restart {ID}")
assert s["restart_needed"] and "systemctl reboot" in calls() and s["task"]["phase"] == "running", s
s["task"]["started"] = 1000
with open(state + "status.json", "w") as f:
    json.dump(s, f)
assert go()["task"]["phase"] == "done", "after the restart it is done"

s["task"].update(action="update", phase="running", started=1000)
with open(state + "status.json", "w") as f:
    json.dump(s, f)
assert go()["task"]["phase"] == "failed", "an interrupted update is not shown as running for ever"
assert stat.S_IMODE(os.stat(state + "status.json").st_mode) == 0o644
print("The host program works.")
