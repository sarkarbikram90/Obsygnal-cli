from typing import Any, Dict


def analyze(input_data: Dict[str, Any]) -> Dict[str, Any]:
    # very small deterministic tool for demo purposes
    try:
        text = str(input_data)
    except Exception:
        text = repr(input_data)
    return {
        "echo": text,
        "length": len(text),
    }
