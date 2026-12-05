import importlib.util
from pathlib import Path
import unittest
from unittest.mock import patch
import urllib.error

spec = importlib.util.spec_from_file_location("updater", Path(__file__).with_name("update-vps-engine.py"))
updater = importlib.util.module_from_spec(spec)
spec.loader.exec_module(updater)


class DeployTest(unittest.TestCase):
    def test_ci_must_include_packaging(self):
        rev = "a" * 40
        run = {"id": 100, "head_sha": rev, "head_branch": "main", "status": "completed",
               "head_repository": {"full_name": updater.REPO}, "path": ".github/workflows/ci.yml",
               "event": "push", "conclusion": "success"}
        for names, want in [(("go", "docker", "capture"), None),
                            (("go", "docker", "capture", "publish-engine"), rev)]:
            jobs = [{"name": name, "conclusion": "success"} for name in names]
            with patch.object(updater, "github", side_effect=[{"commit": {"sha": rev}},
                              {"workflow_runs": [run]}, {"jobs": jobs}]):
                self.assertEqual(updater.assembled_release(), want)

    def test_busy_and_legacy_handlers_defer(self):
        for status in (404, 409):
            with patch.object(updater.urllib.request, "build_opener") as client:
                client.return_value.open.side_effect = urllib.error.HTTPError(updater.LOCAL, status, "", {}, None)
                self.assertFalse(updater.acquire_drain("a" * 64))

    def test_expired_drain_never_stops_container(self):
        with patch.object(updater.time, "monotonic", return_value=20), patch.object(updater, "docker") as docker:
            with self.assertRaisesRegex(RuntimeError, "expired"):
                updater.replace_with("old", "new", "old-image", 10)
            docker.assert_not_called()

    def test_failed_candidate_restores_overlay_and_old_image(self):
        stopped = {"State": {"Running": False}}
        restored = {"Image": "old-image", "State": {"Health": {"Status": "healthy"}}}
        with patch.object(updater.time, "monotonic", return_value=0), \
             patch.object(updater, "state", side_effect=[stopped, restored]), \
             patch.object(updater, "docker") as docker, \
             patch.object(updater, "write_overlay") as overlay, \
             patch.object(updater, "compose_up", side_effect=[RuntimeError("failed health"), None]):
            with self.assertRaisesRegex(RuntimeError, "failed health"):
                updater.replace_with("old", "new", "old-image", 10)
            self.assertEqual(overlay.call_args_list[-1].args, ("old",))
            self.assertEqual(docker.call_args.args[-1], updater.CONTAINER)


if __name__ == "__main__":
    unittest.main()
