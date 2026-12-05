"""CI-only smoke check for the isolated Compose instance."""
import json
import os
import sys
import time
import urllib.error
import urllib.request

BASE = "http://127.0.0.1:" + os.environ.get("SOFTVIDEO_HOST_PORT", "8080")
TOKEN = os.environ["SOFTVIDEO_API_TOKEN"]

def request(path, method="GET", data=None, token=TOKEN, expected=200):
    headers = {"Authorization": "Bearer " + token} if token else {}
    if data is not None:
        headers["Content-Type"] = "application/json" if path == "/v1/jobs" else "video/mp4"
    req = urllib.request.Request(BASE + path, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=20) as res:
            assert res.status == expected, res.status
            body = res.read(10 * 1024 * 1024 + 1)
            assert len(body) <= 10 * 1024 * 1024
            return body
    except urllib.error.HTTPError as err:
        if err.code != expected:
            raise
        return err.read()

def check_output(job_id):
    result = request("/v1/jobs/" + job_id + "/output")
    assert len(result) > 12 and result[4:8] == b"ftyp"

def render_job(p):
    job = json.loads(request("/v1/jobs", "POST", json.dumps(p).encode(), expected=202))
    job_id = job["id"]
    deadline = time.monotonic() + 30
    while time.monotonic() < deadline:
        job = json.loads(request("/v1/jobs/" + job_id))
        if job["status"] == "succeeded":
            break
        assert job["status"] not in ("failed", "cancelled"), job
        time.sleep(0.2)
    assert job["status"] == "succeeded", job
    return job_id

def main():
    request("/health", token="", expected=401)
    assert json.loads(request("/health"))["rendering"] is True
    if sys.argv[1] == "verify":
        with open(sys.argv[2], encoding="utf-8") as f:
            job_id = f.read().strip()
        assert json.loads(request("/v1/jobs/" + job_id))["status"] == "succeeded"
        check_output(job_id)
        return
    with open(sys.argv[2], "rb") as f:
        asset = json.loads(request("/v1/media", "POST", f.read(), expected=201))
    p = {"version": 1, "width": 90, "height": 160, "fps": 30,
         "clips": [{"media_id": asset["id"], "start_ms": 0, "duration_ms": 1000,
                    "caption": "Docker smoke", "caption_size": 10}]}
    job_id = render_job(p)
    check_output(job_id)
    image = request("/v1/jobs/" + job_id + "/frame?at_ms=500&max_edge=160")
    assert image.startswith(b"\xff\xd8")
    preview = request("/v1/jobs/" + job_id + "/preview?at_ms=0&duration_ms=500&max_edge=160")
    assert preview[4:8] == b"ftyp"
    # Exercise every new effect in the actual engine image before publication.
    for kind in ("radial", "circleopen", "circleclose", "zoomin", "hblur"):
        transition = {
            "version": 1, "width": 90, "height": 160, "fps": 30,
            "clips": [
                {"media_id": asset["id"], "start_ms": 0, "duration_ms": 1000},
                {"media_id": asset["id"], "start_ms": 1000, "duration_ms": 1000,
                 "crossfade_ms": 400, "transition_kind": kind, "caption": kind,
                 "caption_size": 10},
            ],
        }
        check_output(render_job(transition))
    with open(sys.argv[3], "w", encoding="utf-8") as f:
        f.write(job_id)

if __name__ == "__main__":
    main()
