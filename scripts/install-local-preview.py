"""Opt in to snapTrans local previews on Windows. Use python -I to run."""
import hashlib
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import urllib.request

ROOT = Path(os.environ["LOCALAPPDATA"]) / "snapTrans/local-translation/v1"
MODELS = {
    "en-zh": ("c0e4249e268c25d78771f0e9784665c7f03c94f3", {
        "model.bin": "327584c20bb83c7e89d595bcfa30b6ef3771c10816f707e892c4bbb1f808a8fb",
        "source.spm": "5775ddc9e3ff2fae91554da56468ad35ff56edaba870fea74447bc7234bfdaa8",
        "target.spm": "81dc94efa84e4025ef38d25d5d07429fe41e3eb29d44003f1db6fe98487b0052",
        "config.json": "8aea4e5df7a25e824bdeb73b97f969c56ef13e1cd6ff74cd64f886311099daa8",
        "shared_vocabulary.json": "37314a6abb25ed8f8497498aeeb31fcea98de892bf00ff7c2e8c966b26fe0b82",
    }),
    "zh-en": ("f3fc5a7b4c5c4775ae881b32a89642e765ff591f", {
        "model.bin": "e4955858cae9542bef37424a9b79720e3db2f32501fe62264c0cd3eac6319777",
        "source.spm": "e27a3a1b539f4959ec72ea60e453f49156289f95d4e6000b29332efc45616203",
        "target.spm": "6a881f4717cd7265f53fea54fd3dc689c767c05338fac7a4590f3088cb2d7855",
        "config.json": "8aea4e5df7a25e824bdeb73b97f969c56ef13e1cd6ff74cd64f886311099daa8",
        "shared_vocabulary.json": "acbf13516c56af2bb78ebdb770c2e4648fd8232ddd17af75298119cbfa7ee33d",
    }),
}
PACKAGES = ["ctranslate2==4.6.3", "sentencepiece==0.2.1", "numpy==2.2.6",
            "PyYAML==6.0.3", "setuptools==78.1.1"]


def fetch(pair, revision, filename, digest):
    path = ROOT / pair / filename
    if path.is_file() and hashlib.sha256(path.read_bytes()).hexdigest() == digest:
        return
    path.parent.mkdir(parents=True, exist_ok=True)
    url = f"https://huggingface.co/sankity/opus-mt-{pair}-ct2-int8/resolve/{revision}/{filename}"
    print("Downloading", pair, filename, flush=True)
    temp = path.with_suffix(path.suffix + ".part")
    with urllib.request.urlopen(url, timeout=90) as src, temp.open("wb") as dest:
        shutil.copyfileobj(src, dest)
    if hashlib.sha256(temp.read_bytes()).hexdigest() != digest:
        raise ValueError(f"Checksum mismatch for {pair}/{filename}")
    temp.replace(path)


def main():
    if Path(sys.executable).name.lower() != "python.exe":
        raise SystemExit("Run this installer with python.exe on Windows.")
    ROOT.mkdir(parents=True, exist_ok=True)
    for pair, (revision, hashes) in MODELS.items():
        for name, digest in hashes.items():
            fetch(pair, revision, name, digest)

    if not (ROOT / "lib").exists():
        with tempfile.TemporaryDirectory(dir=ROOT) as tmp:
            target = Path(tmp) / "lib"
            subprocess.run([sys.executable, "-I", "-m", "pip", "install",
                            "--only-binary=:all:", "--target", str(target), *PACKAGES], check=True)
            target.rename(ROOT / "lib")
    worker = Path(__file__).resolve().parents[1] / "internal/localmt/worker.py"
    subprocess.run([sys.executable, "-I", "-S", "-B", str(worker)], cwd=ROOT,
                   input=b"", check=True, timeout=30)
    marker = ROOT / "python.tmp"
    marker.write_text(sys.executable, encoding="utf-8")
    marker.replace(ROOT / "python.txt")
    print("Local preview enabled in", ROOT)


if __name__ == "__main__":
    main()
