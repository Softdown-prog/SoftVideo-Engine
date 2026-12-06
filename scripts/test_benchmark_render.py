import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

from benchmark_render import probe, sample_bytes, sample_rss


class BenchmarkTests(unittest.TestCase):
    def test_measurement_helpers(self):
        self.assertGreater(sample_rss(os.getpgrp()), 0)
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / 'data').write_bytes(b'abc')
            (root / 'link').symlink_to(root / 'data')
            self.assertEqual(sample_bytes(root), 3)

    def test_child_group_is_counted(self):
        # A parent and child live in a separate process group. The child
        # touches 32 MiB before signalling readiness.
        child = "import time; b=bytearray(32*1024*1024); print('ready',flush=True); time.sleep(10)"
        parent = "import subprocess,sys; p=subprocess.Popen([sys.executable,'-c',sys.argv[1]]); p.wait()"
        proc = subprocess.Popen([sys.executable, '-c', parent, child], stdout=subprocess.PIPE, start_new_session=True)
        try:
            self.assertEqual(proc.stdout.readline().strip(), b'ready')
            self.assertGreater(sample_rss(proc.pid), 32 * 1024 * 1024)
        finally:
            import signal
            try:
                os.killpg(proc.pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            proc.wait(timeout=5)
            proc.stdout.close()

    def test_real_output(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / 'test.mp4'
            subprocess.run(['ffmpeg', '-nostdin', '-v', 'error',
                            '-f', 'lavfi', '-i', 'color=blue:s=160x96:r=30:d=1',
                            '-f', 'lavfi', '-i', 'sine=frequency=440:sample_rate=48000:duration=1',
                            '-c:v', 'libx264', '-threads', '1', '-c:a', 'aac',
                            '-shortest', str(path)], check=True, timeout=20)
            p = {'width': 160, 'height': 96, 'fps': 30, 'audio_mode': 'original',
                 'clips': [{'duration_ms': 1000}]}
            report = probe(path, p)
            self.assertEqual(report['frames'], 30)
            self.assertAlmostEqual(report['video_seconds'], 1, places=2)
            self.assertAlmostEqual(report['audio_seconds'], 1, places=2)
            with self.assertRaises(ValueError):
                probe(path, dict(p, width=180))
            with self.assertRaises(ValueError):
                probe(path, dict(p, audio_mode='mute'))
            with self.assertRaises(ValueError):
                probe(path, dict(p, clips=[{'duration_ms': 900}]))
