"""Optional local faster-whisper adapter. No model download by the engine."""
import os


def transcribe_local(model_path, audio_path):
    if not model_path.is_dir():
        raise ValueError("model must be an existing local directory")
    for filename in ("model.bin", "config.json", "tokenizer.json"):
        if not (model_path / filename).is_file():
            raise ValueError("incomplete local model: " + filename)
    os.environ["HF_HUB_OFFLINE"] = "1"
    os.environ["TRANSFORMERS_OFFLINE"] = "1"
    from faster_whisper import WhisperModel
    model = WhisperModel(str(model_path), device="cpu", compute_type="int8",
                         cpu_threads=2, num_workers=1, local_files_only=True)
    segments, _ = model.transcribe(str(audio_path), beam_size=1,
                                   condition_on_previous_text=False)
    return segments
