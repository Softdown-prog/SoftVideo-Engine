from pathlib import Path
import subprocess
import tempfile
import unittest

from audio import extract_audio


class AudioTests(unittest.TestCase):
    def test_excerpt(self):
        with tempfile.TemporaryDirectory() as tmp:
            source = Path(tmp) / "source.wav"
            output = Path(tmp) / "excerpt.wav"
            subprocess.run(["ffmpeg", "-v", "error", "-f", "lavfi", "-i",
                            "sine=frequency=440:sample_rate=48000:duration=2",
                            str(source)], check=True, timeout=10)
            self.assertEqual(extract_audio(source, output, 200, 1000), 1000)
            with self.assertRaises(ValueError):
                extract_audio(source, output, 0, 60001)
