from typing import Any, Dict
from tools.echo_tool import analyze


def run_task(task_id: int, input_data: Dict[str, Any]) -> Dict[str, Any]:
    """Simple agent orchestration: call tools and return structured result."""
    # Example workflow: echo analysis -> generate a short summary
    echo = analyze(input_data)
    return {
        "task_id": task_id,
        "analysis": echo,
        "summary": f"Echoed keys: {list(input_data.keys())}"
    }
