"""Operator-only experimental transcription CLI; no server integration."""
import argparse
import json
from pathlib import Path
import tempfile

from audio import extract_audio
from backend import transcribe_local
from segments import to_captions


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("model", type=Path)
    parser.add_argument("--start-ms", type=int, default=0)
    parser.add_argument("--duration-ms", type=int, default=30000)
    args = parser.parse_args()
    source = args.source.resolve(strict=True)
    model = args.model.resolve(strict=True)
    if not source.is_file():
        parser.error("source must be a local file")
    with tempfile.TemporaryDirectory(prefix="softvideo-transcribe-") as tmp:
        audio = Path(tmp) / "excerpt.wav"
        duration = extract_audio(source, audio, args.start_ms, args.duration_ms)
        cues = to_captions(transcribe_local(model, audio), duration)
        print(json.dumps({"version": 1, "duration_ms": duration, "captions": cues},
                         ensure_ascii=False))


if __name__ == "__main__":
    main()
