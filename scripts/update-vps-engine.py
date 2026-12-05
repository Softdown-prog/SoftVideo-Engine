#!/usr/bin/env python3
"""Deploy only a green SoftVideo main image, through an idle queue lease."""
import fcntl
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import time
import urllib.error
import urllib.request

REPO = "Softdown-prog/SoftVideo-Engine"
SOURCE = "https://github.com/" + REPO
REGISTRY = "ghcr.io/softdown-prog/softvideo-engine"
ROOT = Path("/opt/softvideo-engine")
CONFIG = ROOT / "engine.env"
OVERRIDE = ROOT / "initial.compose.yaml"
CONTAINER = "softvideo-vps-engine-1"
LOCAL = "http://127.0.0.1:18081"
SHA = re.compile(r"[0-9a-f]{40}")
DIGEST = re.compile(re.escape(REGISTRY) + r"@sha256:[0-9a-f]{64}")


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


def run(*args, capture=False, timeout=180):
    return subprocess.run(args, check=True, text=True, timeout=timeout,
                          stdout=subprocess.PIPE if capture else None).stdout


def docker(*args, capture=False, timeout=180):
    return run("/usr/bin/docker", *args, capture=capture, timeout=timeout)


def github(path):
    request = urllib.request.Request("https://api.github.com/repos/" + REPO + path,
                                     headers={"User-Agent": "softvideo-vps-update"})
    with urllib.request.urlopen(request, timeout=15) as response:
        return json.load(response)


def assembled_release():
    sha = github("/branches/main")["commit"]["sha"]
    if not SHA.fullmatch(sha):
        raise ValueError("invalid main revision")
    path = "/actions/workflows/ci.yml/runs?branch=main&head_sha=" + sha + "&per_page=10"
    for r in github(path)["workflow_runs"]:
        if (r["head_sha"] == sha and r["head_branch"] == "main" and r["status"] == "completed"
                and r["head_repository"]["full_name"].lower() == REPO.lower()
                and r["path"] == ".github/workflows/ci.yml"
                and r["event"] in ("push", "workflow_dispatch") and r["conclusion"] == "success"
                and type(r["id"]) is int and r["id"] > 0):
            jobs = github("/actions/runs/" + str(r["id"]) + "/jobs?per_page=30")["jobs"]
            passed = {j["name"] for j in jobs if j["conclusion"] == "success"}
            if {"go", "capture", "docker", "publish-engine"} <= passed:
                return sha
    return None


def trusted_file(path):
    st = path.lstat()
    if not path.is_file() or path.is_symlink() or st.st_uid != 0 or st.st_mode & 0o077:
        raise RuntimeError("deployment files must be root-owned and private")
    return path.read_text()


def settings_token():
    env = trusted_file(CONFIG)
    tokens = re.findall(r"^SOFTVIDEO_API_TOKEN=([a-f0-9]{64})$", env, re.MULTILINE)
    if len(tokens) != 1 or not re.search(r"^SOFTVIDEO_HOST_PORT=18081$", env, re.MULTILINE):
        raise RuntimeError("unexpected private engine settings")
    return tokens[0]


def acquire_drain(token):
    op = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())
    request = urllib.request.Request(LOCAL + "/v1/operations/deploy-drain", data=b"", method="POST",
                                    headers={"Authorization": "Bearer " + token})
    try:
        with op.open(request, timeout=8) as response:
            return response.status == 200 and json.load(response).get("hold_seconds") == 90
    except urllib.error.HTTPError as exc:
        if exc.code in (404, 409):
            return False
        raise


def state():
    return json.loads(docker("container", "inspect", CONTAINER, capture=True))[0]


def validate_service(service):
    h, c = service["HostConfig"], service["Config"]
    m = service["Mounts"]
    return (c["Labels"].get("com.docker.compose.project") == "softvideo-vps"
            and c["Labels"].get("com.docker.compose.service") == "engine"
            and c["User"] == "10001:10001" and h["ReadonlyRootfs"] and not h["Privileged"]
            and h["PortBindings"] == {"8080/tcp": [{"HostIp": "127.0.0.1", "HostPort": "18081"}]}
            and len(m) == 1 and m[0]["Type"] == "volume" and m[0]["Name"] == "softvideo-vps_engine-data"
            and m[0]["Destination"] == "/data" and m[0]["RW"])


def compose_up():
    docker("compose", "--env-file", str(CONFIG), "-p", "softvideo-vps",
           "-f", str(ROOT / "source/compose.yaml"), "-f", str(OVERRIDE),
           "up", "-d", "--no-build", "--wait", "--wait-timeout", "90", "engine", timeout=125)


def write_overlay(value):
    stage = OVERRIDE.with_suffix(".temp")
    fd = os.open(stage, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
    with os.fdopen(fd, "w") as f:
        f.write(value)
        f.flush()
        os.fsync(f.fileno())
    stage.replace(OVERRIDE)


def overlay_for(image):
    return ("services:\n  engine:\n    build: !reset null\n    image: " + image
            + "\n    memswap_limit: 1024m\n    environment:\n      SOFTVIDEO_DEPLOY_DRAIN: '1'\n")


def replace_with(old_config, digest, old_image_id, deadline):
    if time.monotonic() >= deadline:
        raise RuntimeError("queue reservation expired; no deployment")
    write_overlay(overlay_for(digest))
    try:
        if time.monotonic() >= deadline:
            raise RuntimeError("queue reservation expired")
        docker("container", "stop", "--time", "12", CONTAINER, timeout=28)
        if state()["State"]["Running"]:
            raise RuntimeError("old instance did not stop during the hold")
        compose_up()
        d = state()
        if not validate_service(d) or d["Config"]["Image"] != digest or d["State"]["Health"]["Status"] != "healthy":
            raise RuntimeError("candidate did not pass health and identity verification")
    except Exception:
        write_overlay(old_config)
        compose_up()
        restored = state()
        if restored["Image"] != old_image_id or restored["State"]["Health"]["Status"] != "healthy":
            raise RuntimeError("rollback requires attention")
        raise


def update():
    s = state()
    if not validate_service(s) or s["State"]["Health"]["Status"] != "healthy":
        raise RuntimeError("unexpected service configuration or health")
    old = trusted_file(OVERRIDE)
    token = settings_token()
    sha = assembled_release()
    if not sha:
        print("DEFERRED: no green main publication")
        return
    img = json.loads(docker("image", "inspect", s["Image"], capture=True))[0]
    if (img["Config"].get("Labels") or {}).get("org.opencontainers.image.revision") == sha:
        print("UP_TO_DATE:", sha)
        return
    if shutil.disk_usage(docker("info", "--format", "{{.DockerRootDir}}", capture=True).strip()).free < 8 * 1024**3:
        print("DEFERRED: insufficient disk")
        return
    tag = REGISTRY + ":sha-" + sha
    docker("pull", tag, timeout=360)
    img = json.loads(docker("image", "inspect", tag, capture=True))[0]
    labels = img["Config"].get("Labels") or {}
    digests = [d for d in img.get("RepoDigests", []) if DIGEST.fullmatch(d)]
    if (len(digests) != 1 or img["Architecture"] != "amd64" or img["Config"]["User"] != "10001:10001"
            or labels.get("org.opencontainers.image.source") != SOURCE
            or labels.get("org.opencontainers.image.revision") != sha or sha != assembled_release()):
        raise RuntimeError("publication metadata diverged")
    if state()["Image"] != s["Image"]:
        raise RuntimeError("service was changed by another operator")
    started = time.monotonic()
    if not acquire_drain(token):
        print("DEFERRED: render queue busy or drain not installed")
        return
    replace_with(old, digests[0], s["Image"], started + 15)
    print("DEPLOYED_HEALTHY:", sha, digests[0])


if __name__ == "__main__":
    with open("/run/lock/softvideo-engine-update.lock", "a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        update()
