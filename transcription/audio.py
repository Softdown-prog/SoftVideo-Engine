"""Bounded extraction for a trusted local operator, not an API endpoint."""
import subprocess
import wave


def extract_audio(source, output, start_ms, duration_ms):
    if not 0 <= start_ms <= 3600000 or not 100 <= duration_ms <= 60000:
        raise ValueError("invalid excerpt")
    subprocess.run(
        ["ffmpeg", "-nostdin", "-v", "error", "-threads", "2",
         "-protocol_whitelist", "file",
         "-format_whitelist", "mov,mp4,m4a,3gp,3g2,mj2,matroska,webm,avi,wav,mp3,flac,ogg",
         "-ss", f"{start_ms / 1000:.3f}", "-i", str(source),
         "-t", f"{duration_ms / 1000:.3f}", "-map", "0:a:0",
         "-vn", "-sn", "-dn", "-ac", "1", "-ar", "16000",
         "-c:a", "pcm_s16le", "-f", "wav", str(output)],
        check=True, timeout=45,
    )
    with wave.open(str(output), "rb") as wav:
        actual = wav.getnframes() * 1000 // wav.getframerate()
        if wav.getnchannels() != 1 or wav.getframerate() != 16000 or wav.getsampwidth() != 2 or not 1 <= actual <= duration_ms:
            raise ValueError("invalid extracted audio")
    if output.stat().st_size > 2 * 1024 * 1024:
        raise ValueError("audio excerpt exceeds size limit")
    return actual
