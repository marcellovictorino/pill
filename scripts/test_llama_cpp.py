"""Offline tests for llama_cpp.py: python3 -m unittest scripts/test_llama_cpp.py"""

import io
import sys
import tarfile
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent))
import llama_cpp as L  # noqa: E402


def tarball(path: Path, entries: dict[str, str | tuple[str, str]]) -> None:
    with tarfile.open(path, "w:gz") as tar:
        for name, body in entries.items():
            if isinstance(body, tuple):  # ("symlink", target)
                info = tarfile.TarInfo(name)
                info.type, info.linkname = tarfile.SYMTYPE, body[1]
                tar.addfile(info)
            else:
                info = tarfile.TarInfo(name)
                info.size = len(body)
                tar.addfile(info, io.BytesIO(body.encode()))


class LoadedModel(unittest.TestCase):
    # `use` and `try` refuse while a model is loaded; an idle router must not look busy.
    def test_idle_router_reports_no_model(self):
        saved = L.live_status
        L.live_status = lambda: {"router": "up", "loaded": "none"}
        try:
            self.assertIsNone(L.loaded_model())
        finally:
            L.live_status = saved

    def test_loaded_model_is_named(self):
        saved = L.live_status
        L.live_status = lambda: {"loaded": "gemma4-26b-q3kxl-64k"}
        try:
            self.assertEqual(L.loaded_model(), "gemma4-26b-q3kxl-64k")
        finally:
            L.live_status = saved


class ExtractFlat(unittest.TestCase):
    # The official tarball nests everything in llama-<tag>/; the server must end
    # up at <build>/llama-server so one path works for every build.
    def test_removes_top_folder_and_keeps_inner_symlinks(self):
        with tempfile.TemporaryDirectory() as d:
            d = Path(d)
            tarball(d / "a.tgz", {"llama-b1/llama-server": "x", "llama-b1/lib.dylib": "y", "llama-b1/lib.1.dylib": ("s", "lib.dylib")})
            (d / "out").mkdir()
            L.extract_flat(d / "a.tgz", d / "out")
            self.assertTrue((d / "out" / "llama-server").is_file())
            link = d / "out" / "lib.1.dylib"
            self.assertTrue(link.is_symlink())
            self.assertEqual(link.resolve(), (d / "out" / "lib.dylib").resolve())

    # A downloaded archive is untrusted: nothing may land or link outside the build folder.
    def test_refuses_path_escape_and_outside_symlink(self):
        for entries in ({"llama-b1/../../evil": "x"}, {"llama-b1/l": ("s", "../../etc/passwd")}):
            with tempfile.TemporaryDirectory() as d:
                d = Path(d)
                tarball(d / "a.tgz", entries)
                (d / "out").mkdir()
                with self.assertRaises(L.Fail):
                    L.extract_flat(d / "a.tgz", d / "out")


class InstallFailure(unittest.TestCase):
    # A failed check must remove only what this run downloaded, never an earlier build.
    def test_digest_mismatch_leaves_existing_builds_alone(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            (root / "b1").mkdir()
            (root / "b1" / "llama-server").write_text("old")
            data = root / "src.tgz"
            tarball(data, {"llama-b2/llama-server": "new"})

            def fake_download(url, dest):
                dest.write_bytes(data.read_bytes())
                return "f" * 64

            saved = (L.ROOT, L.asset_digest, L.download)
            L.ROOT, L.asset_digest, L.download = root, lambda t, n: "0" * 64, fake_download
            try:
                with self.assertRaises(L.Fail):
                    L.install("b2")
            finally:
                L.ROOT, L.asset_digest, L.download = saved
            self.assertEqual(sorted(p.name for p in root.iterdir()), ["b1", "src.tgz"])
            self.assertEqual((root / "b1" / "llama-server").read_text(), "old")


if __name__ == "__main__":
    unittest.main()
