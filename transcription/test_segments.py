import unittest
from types import SimpleNamespace

from segments import to_captions


class SegmentTests(unittest.TestCase):
    def test_normalize(self):
        cues = to_captions([SimpleNamespace(start=0.1, end=1.2, text=" Olá  mundo ")], 1000)
        self.assertEqual(cues, [{"text": "Olá mundo", "start_ms": 100, "end_ms": 1000, "position": "bottom"}])

    def test_invalid(self):
        for segments in [
            [SimpleNamespace(start=-1, end=1, text="x")],
            [SimpleNamespace(start=0, end=1, text="x" * 201)],
            [SimpleNamespace(start=0, end=1, text="<b>x</b>")],
            [SimpleNamespace(start=float("nan"), end=1, text="x")],
            [SimpleNamespace(start=i, end=i+1, text="x") for i in range(17)],
            [SimpleNamespace(start=0, end=2, text="x"), SimpleNamespace(start=1, end=3, text="y")],
        ]:
            with self.assertRaises(ValueError):
                to_captions(segments, 60000)

    def test_empty(self):
        self.assertEqual(to_captions([], 1000), [])
