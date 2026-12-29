#!/usr/bin/python3 -I
"""Ubuntu updates for the Sarvdesk panel.

The panel runs in a container and cannot change the server. It leaves a request in host/ask, and
systemd starts this program as root, which knows only the actions below. Its answers go to
host/state, which the panel can read but not write.
"""
import datetime, json, os, re, stat, subprocess, sys, time

BASE = os.environ.get("SARVDESK_FOLDER", "/docker/sarvdesk") + "/data/host"
APT_CONF = os.environ.get("SARVDESK_APT_CONF", "/etc/apt/apt.conf.d/52sarvdesk-auto-updates")
RUN = os.environ.get("SARVDESK_RUN", "/run")
ASK, STATUS, LOG = BASE + "/ask/request", BASE + "/state/status.json", BASE + "/state/log.txt"
REQUEST = re.compile(r"(check|update|restart|settings) ([0-9a-f]{16})(?: (on|off) ((?:[01]\d|2[0-3]):[0-5]\d))?")
# A removal that touches one of these is left to a person.
PRECIOUS = re.compile(r"docker|containerd|openssh|systemd|ubuntu|linux-|netplan|networkd|cloud-|sudo|ufw|apt|dpkg|libc6|python3$|unattended|grub|shim|qemu")
ENV = {"PATH": os.environ["PATH"] if "SARVDESK_TEST" in os.environ else "/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL": "C.UTF-8", "DEBIAN_FRONTEND": "noninteractive", "NEEDRESTART_MODE": "a"}
APT = ["apt-get", "-q", "-y", "-o", "DPkg::Lock::Timeout=900", "-o", "Dpkg::Options::=--force-confdef", "-o", "Dpkg::Options::=--force-confold"]


def now():
    return int(time.time())


def output(*command):
    try:
        return subprocess.run(command, env=ENV, stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=120).stdout
    except (OSError, subprocess.TimeoutExpired):
        return ""


def logged(command):
    with open(LOG, "a") as f:
        f.write("\n$ " + " ".join(command) + "\n")
        f.flush()
        return subprocess.run(command, env=ENV, stdin=subprocess.DEVNULL, stdout=f, stderr=subprocess.STDOUT).returncode == 0


def write(path, text):
    with open(path + ".new", "w") as f:
        f.write(text)
        os.fchmod(f.fileno(), 0o644)
    os.replace(path + ".new", path)


def previous():
    try:
        with open(STATUS) as f:
            return json.load(f)
    except (OSError, ValueError):
        return {}


def waiting():
    found = []
    for line in output("apt", "list", "--upgradable").splitlines():
        m = re.match(r"([^/\s]+)/(\S+) (\S+) \S+ \[upgradable from: ([^\]]+)\]", line)
        if m:
            found.append({"name": m[1], "to": m[3], "from": m[4], "security": "-security" in m[2]})
    return sorted(found, key=lambda p: (not p["security"], p["name"]))


def finish_held():
    """Ubuntu holds an update back when it replaces another package. It goes ahead only when all
    that would go are packages nobody asked for, which Ubuntu had added by itself."""
    if not waiting():
        return True
    plan = output("apt-get", "-s", "dist-upgrade")
    gone = re.findall(r"^Remv (\S+)", plan, re.M)
    unasked = set(output("apt-mark", "showauto").split())
    if not re.search(r"^Inst ", plan, re.M) or any(p not in unasked or PRECIOUS.search(p) for p in gone):
        return True
    return logged(APT + ["dist-upgrade"])


def settings():
    try:
        with open(APT_CONF) as f:
            text = f.read()
    except OSError:
        text = ""
    on = re.search(r'^APT::Periodic::Unattended-Upgrade "1";', text, re.M)
    at = re.search(r'^Unattended-Upgrade::Automatic-Reboot-Time "([\d:]+)";', text, re.M)
    return {"auto": bool(on), "restart_at": at[1] if at else "04:00"}


def boot_time():
    with open("/proc/stat") as f:
        return int(re.search(r"^btime (\d+)", f.read(), re.M)[1])


def stamp(path):
    try:
        return int(os.stat(path).st_mtime)
    except OSError:
        return 0


def save(task):
    write(STATUS, json.dumps({
        "at": now(), "waiting": waiting(), **settings(), "task": task,
        "restart_needed": os.path.exists(RUN + "/reboot-required"),
        "checked": stamp("/var/lib/apt/periodic/update-success-stamp") or stamp("/var/lib/apt/lists/partial"),
        "auto_ran": stamp("/var/log/unattended-upgrades/unattended-upgrades.log"),
    }))


def read_request():
    """Returns the request and removes it. The panel's folder is not trusted, so links are refused."""
    try:
        fd = os.open(ASK, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    except OSError:
        fd = None
    text = ""
    if fd is not None:
        with os.fdopen(fd, "rb") as f:
            if stat.S_ISREG(os.fstat(f.fileno()).st_mode):
                text = f.read(200).decode("ascii", "replace")
    try:
        os.unlink(ASK)
    except IsADirectoryError:
        os.rename(ASK, ASK + ".refused-" + str(now()))
    except FileNotFoundError:
        pass
    return REQUEST.fullmatch(text.strip())


def change_settings(on, at):
    """Changes only these lines, so the rest of the file stays as the owner left it."""
    try:
        with open(APT_CONF) as f:
            text = f.read()
    except OSError:
        text = '// Written by Sarvdesk\nAPT::Periodic::Update-Package-Lists "1";\n'
    for name, value in (("APT::Periodic::Unattended-Upgrade", "1" if on == "on" else "0"),
                        ("Unattended-Upgrade::Automatic-Reboot", "true"),
                        ("Unattended-Upgrade::Automatic-Reboot-Time", at)):
        line = f'{name} "{value}";'
        text, found = re.subn(rf'^{re.escape(name)} "[^"]*";', line, text, flags=re.M)
        if not found:
            text = text.rstrip("\n") + "\n" + line + "\n"
    write(APT_CONF, text)
    return logged(["apt-config", "dump", "Unattended-Upgrade::Automatic-Reboot-Time"])


def main():
    os.umask(0o022)
    os.makedirs(BASE + "/state", exist_ok=True)
    os.makedirs(BASE + "/ask", exist_ok=True)
    task = previous().get("task")
    if task and task["phase"] == "running":
        restarted = boot_time() > task["started"] - 5
        done = task["action"] == "restart" and restarted
        if done or restarted or now() - task["started"] > 60:
            task.update(phase="done" if done else "failed", finished=now())
    request = read_request() if len(sys.argv) < 2 else None
    if not request:
        save(task)
        return
    action, number, on, at = request.groups()
    if (action == "settings") != (on is not None):
        save(task)
        return
    task = {"id": number, "action": action, "phase": "running", "started": now(), "finished": 0}
    write(LOG, datetime.datetime.now().strftime("%Y-%m-%d %H:%M:%S") + " " + action + "\n")
    save(task)
    if action == "settings":
        ok = change_settings(on, at)
    elif action == "check":
        ok = logged(APT + ["update"])
    elif action == "update":
        ok = logged(APT + ["update"]) and logged(APT + ["--with-new-pkgs", "upgrade"]) and finish_held()
    else:
        ok = logged(["systemctl", "reboot"])
        if ok:
            return
    task.update(phase="done" if ok else "failed", finished=now())
    save(task)


main()
