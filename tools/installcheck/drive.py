"""Drive one installed MeshBench the way a first evening with it would go.

    MBVER=3.0.0-alpha.1 drive.py <checkout>/pkg/client-python

MeshBench has to be open already. BOARDS picks the emulated boards to boot.
"""
import json, os, sys, time
sys.path.insert(0, sys.argv[1])
from meshbench._socket import Connection  # noqa: E402
import meshbench._socket as wire  # noqa: E402
wire.release = lambda: os.environ['MBVER'].lstrip('v')

BOARDS = [b for b in os.environ.get("BOARDS", "Heltec_v3,RAK_4631").split(",") if b]
bad = []
s = None
for _ in range(60):
    try:
        s = Connection(timeout=90); break
    except (OSError, ConnectionError) as e:
        why = e; time.sleep(1)
if s is None: sys.exit(f"FAIL never answered: {why}")

def ask(verb, **p):
    try:
        r = s.call(verb, p or None)
        return {"error": str(r["error"])} if r.get("error") else (r.get("result") if isinstance(r.get("result"), dict) else {"value": r.get("result")})
    except Exception as e: return {"error": f"{type(e).__name__}: {e}"}

def check(name, ok, detail=""):
    print(("ok    " if ok else "FAIL  ") + name + (f"  [{detail}]" if detail != "" else ""), flush=True)
    if not ok: bad.append(name)

def until(f, secs, every=1.0):
    end = time.time() + secs
    while time.time() < end:
        got = f()
        if got: return got
        time.sleep(every)
    return None

def jobs_done(): return ask("job.list").get("running", 0) == 0

setup = ask("setup.check"); check("setup page answers", "error" not in setup, {k: setup.get(k) for k in ("ready", "needed", "undecided", "missing", "blocked")})
for g in setup.get("groups") or []:
    for r in g.get("rows") or g.get("items") or []:
        if r.get("state") in ("missing", "blocked"): print("      ", r.get("name"), r.get("state"), str(r.get("what"))[:140])
print("terrain", ask("terrain.allow", on=True))
ask("project.new"); time.sleep(1)
for n, k, la, lo in (("Ana", "companion", 56.20, -3.10), ("Hill", "simple-repeater", 56.215, -3.10), ("Ben", "companion", 56.23, -3.10)):
    r = ask("nodes.place", name=n, kind=k, lat=la, lon=lo); check(f"place {n}", "error" not in r, r.get("error", ""))
for role in ("companion_radio", "simple_repeater"):
    v = {"companion_radio": "companion-v1.17.1", "simple_repeater": "repeater-v1.17.1"}[role]
    r = ask("firmware.download", role=role, version=v); print("download", role, r)
def have():
    b = ask("firmware.library").get("builds") or []
    return len([x for x in b if not x.get("board") and x.get("on_disk")]) >= 2 or None
check("firmware downloaded", bool(until(have, 90)), len(ask("firmware.library").get("builds") or []))
for n, v, role in (("Ana", "companion-v1.17.1", "companion_radio"), ("Ben", "companion-v1.17.1", "companion_radio"), ("Hill", "repeater-v1.17.1", "simple_repeater")):
    r = ask("node.set_firmware_only", node=n, version=v, role=role)
    if "error" in r: check(f"firmware for {n}", False, r["error"])

def play(want, secs):
    def go():
        st = ask("firmware.state")
        if st.get("running", 0) >= want:
            if ask("sim.state").get("playing"): return True
            ask("sim.play"); return None
        if not st.get("starting"): ask("sim.start")
        return None
    return bool(until(go, secs))
check("network starts", play(3, 90), ask("firmware.state"))
ask("console.cli", node="Ana", command="floodadv"); 
check("time and traffic move", bool(until(lambda: ask("sim.state").get("events", 0) > 0, 60)), {k: ask("sim.state").get(k) for k in ("now_ms", "events", "ground")})
BV = "v1.19.0"
for b in BOARDS:
    t = time.time(); name = "Unit " + b[:4]; err = []
    def step(v, **p):
        r = ask(v, **p)
        if r.get("error"): err.append(f"{v}: {r['error']}")
        return r
    here = lambda: any(x.get("board") == b and x.get("version") == BV and x.get("on_disk") for x in ask("firmware.library").get("builds") or [])
    if not here():
        step("firmware.download", role="simple_repeater", version=BV, board=b)
        check(f"{b} build downloads", bool(until(here, 60)), next((j["what"] for j in ask("job.list", all=True).get("jobs") or [] if j.get("failed")), ""))
    if b.startswith("RAK"):
        got = lambda: any(x.get("kind") == "softdevice" and x.get("version") == "6.1.1" and x.get("path") for x in ask("resource.list").get("resources") or [])
        if not got(): step("resource.fetch", kind="softdevice", name="s140", version="6.1.1"); check("SoftDevice downloads", bool(until(got, 60)))
    ask("sim.pause"); ask("firmware.stop")
    step("nodes.place", name=name, kind="simple-repeater", lat=56.21, lon=-3.11, board=b)
    step("node.set_firmware", node=name, version=BV, board=b, role="simple_repeater")
    ok = play(4, 100)
    row = lambda: next((x for x in ask("nodes.stats").get("stats") or [] if x.get("name") == name), {})
    def up():
        ask("console.type", node=name, command="ver"); time.sleep(3)
        return next((l for l in (ask("console.read", node=name).get("tail") or []) if "1.19" in l), None)
    ver = until(up, 90); r = row()
    check(f"{b} boots in its emulator and answers", bool(ver) and r.get("backend") not in ("", None, "native"), f"{time.time()-t:.0f}s {r.get('backend')} {r.get('state')} {ver} " + "; ".join(err) + str(ask("firmware.state").get("failed") or ""))
    if not ver: print("      ", (ask("node.output", node=name, lines=12).get("tail") or [])[-8:])
    if "eltec" in b:
        sh = ask("board.screenshot", node=name); check(f"{b} screen", bool(sh.get("on")), {k: sh.get(k) for k in ("width", "height", "error")})
    det = ask("firmware.details", role="simple_repeater", version=BV, board=b)
    check(f"{b} firmware page", "error" not in det, {k: det.get(k) for k in ("kind", "bootable", "flash_mb", "error")})
    ask("sim.pause"); ask("nodes.delete", name=name)
r = ask("project.save", name="Release check"); check("save", "error" not in r, r.get("path") or r.get("error"))
print("\n%s: %d failed %s" % ("ALL OK" if not bad else "PROBLEMS", len(bad), bad)); sys.exit(1 if bad else 0)
