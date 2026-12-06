"""Linux operator benchmark: compare encoding profiles without altering source assets."""
import argparse
import json
import math
import os
from pathlib import Path
import resource
import shutil
import signal
import subprocess
import tempfile
import time


def sample_rss(pid):
    seen, pending, total = set(), [pid], 0
    while pending:
        current = pending.pop()
        if current in seen:
            continue
        seen.add(current)
        root = Path('/proc') / str(current)
        try:
            for line in (root / 'status').read_text().splitlines():
                if line.startswith('VmRSS:'):
                    total += int(line.split()[1]) * 1024
                    break
            for task in (root / 'task').iterdir():
                try:
                    pending.extend(map(int, (task / 'children').read_text().split()))
                except FileNotFoundError:
                    pass
        except FileNotFoundError:
            pass
    return total


def sample_bytes(root):
    total = 0
    for path in root.rglob('*'):
        try:
            if path.is_file() and not path.is_symlink():
                total += path.stat().st_size
        except FileNotFoundError:
            pass
    return total


def probe(path, p):
    info = json.loads(subprocess.check_output([
        'ffprobe', '-v', 'error', '-protocol_whitelist', 'file',
        '-show_entries', 'stream=codec_type,codec_name,width,height,nb_frames,start_time,duration',
        '-of', 'json', str(path)], timeout=20))
    tracks = {s['codec_type']: s for s in info['streams']}
    v = tracks['video']
    ms = sum(c['duration_ms'] - c.get('crossfade_ms', 0) for c in p['clips'])
    frames, remainder = divmod(ms * p['fps'], 1000)
    if remainder or int(v['nb_frames']) != frames:
        raise ValueError('unexpected frame count')
    if (v['width'], v['height'], v['codec_name']) != (p['width'], p['height'], 'h264'):
        raise ValueError('unexpected video format')
    vd, vs = float(v['duration']), float(v['start_time'])
    if not all(map(math.isfinite, (vd, vs))) or abs(vd - ms / 1000) > 1 / p['fps']:
        raise ValueError('unexpected video timing')
    expected_audio = p.get('audio_mode') == 'original' or bool(p.get('soundtrack_id')) or bool(p.get('sound_effects'))
    if ('audio' in tracks) != expected_audio:
        raise ValueError('unexpected audio presence')
    ad = None
    if expected_audio:
        a = tracks['audio']
        ad, start = float(a['duration']), float(a['start_time'])
        tol = max(1 / p['fps'], 2048 / 48000)
        if a['codec_name'] != 'aac' or not all(map(math.isfinite, (ad, start))) or abs(start - vs) > tol or abs(start + ad - vs - vd) > tol:
            raise ValueError('audio/video timing mismatch')
    return dict(frames=frames, video_seconds=vd, audio_seconds=ad, output_bytes=path.stat().st_size)


def benchmark(binary, media, project, work, timeout):
    project_path, output = work / 'project.json', work / 'output.mp4'
    project_path.write_text(json.dumps(project), encoding='utf-8')
    env = dict(os.environ, SOFTVIDEO_MEDIA_DIR=str(media))
    before = resource.getrusage(resource.RUSAGE_CHILDREN)
    start = time.monotonic()
    rss = disk = 0
    with (work / 'render.log').open('wb') as log:
        proc = subprocess.Popen([str(binary), str(project_path), str(output)], env=env, stdout=log, stderr=log, start_new_session=True)
        try:
            while proc.poll() is None:
                if time.monotonic() - start > timeout:
                    raise TimeoutError('render timed out')
                rss = max(rss, sample_rss(proc.pid))
                disk = max(disk, sample_bytes(work))
                time.sleep(0.2)
            if proc.returncode != 0:
                raise RuntimeError('render failed: ' + (work / 'render.log').read_text(errors='replace')[-1000:])
        finally:
            if proc.poll() is None:
                try:
                    os.killpg(proc.pid, signal.SIGKILL)
                except ProcessLookupError:
                    pass
                proc.wait()
    wall = time.monotonic() - start
    after = resource.getrusage(resource.RUSAGE_CHILDREN)
    cpu = after.ru_utime - before.ru_utime + after.ru_stime - before.ru_stime
    report = probe(output, project)
    report.update(profile=project['encoding_profile'], wall_seconds=round(wall, 3), cpu_seconds=round(cpu, 3), average_cpu_cores=round(cpu / wall, 3), sampled_tree_rss_bytes=rss, sampled_work_bytes=max(disk, sample_bytes(work)), real_time_factor=round(wall / report['video_seconds'], 3))
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for option in ('binary', 'media', 'project', 'work-dir'):
        parser.add_argument('--' + option, required=True, type=Path)
    parser.add_argument('--timeout', type=int, default=180, choices=range(1, 601), metavar='1..600')
    args = parser.parse_args()
    binary, media, work = (p.resolve(strict=True) for p in (args.binary, args.media, args.work_dir))
    if not binary.is_file() or not media.is_dir() or not work.is_dir() or not Path('/proc/self/status').is_file():
        parser.error('trusted Linux binary, media and work directory required')
    if shutil.disk_usage(work).free < 512 * 1024 * 1024:
        parser.error('at least 512 MiB free space required; not a quota')
    if args.project.stat().st_size > 1 << 20:
        parser.error('project too large')
    project = json.loads(args.project.read_text(encoding='utf-8'))
    if not 1 <= len(project['clips']) <= 8 or sum(c['duration_ms'] for c in project['clips']) > 120000 or project['width'] * project['height'] > 2073600:
        parser.error('benchmark limited to 8 clips, 120 seconds and Full HD pixels')
    results = []
    for profile in ('standard', 'high'):
        with tempfile.TemporaryDirectory(prefix='softvideo-bench-', dir=work) as tmp:
            results.append(benchmark(binary, media, dict(project, encoding_profile=profile), Path(tmp), args.timeout))
    print(json.dumps(dict(version=1, width=project['width'], height=project['height'], fps=project['fps'], sample_interval_ms=200, runs=results), indent=2))


if __name__ == '__main__':
    main()
