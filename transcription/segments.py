"""Convert backend segments into the existing clip-local caption contract."""
import math
import unicodedata


def to_captions(segments, duration_ms):
    if not isinstance(duration_ms, int) or not 1 <= duration_ms <= 60000:
        raise ValueError("invalid audio duration")
    cues = []
    previous_end = 0
    for segment in segments:
        if not math.isfinite(segment.start) or not math.isfinite(segment.end):
            raise ValueError("invalid segment time")
        start = round(segment.start * 1000)
        end = min(duration_ms, round(segment.end * 1000))
        text = " ".join(segment.text.split())
        if not text:
            continue
        if len(text) > 200 or any(c in "<>" or unicodedata.category(c) == "Cc" for c in text):
            raise ValueError("segment needs manual splitting or cleanup")
        if start < previous_end or end <= start or len(cues) >= 16:
            raise ValueError("segments exceed clip caption contract; use a shorter excerpt")
        cues.append({"text": text, "start_ms": start, "end_ms": end, "position": "bottom"})
        previous_end = end
    return cues
