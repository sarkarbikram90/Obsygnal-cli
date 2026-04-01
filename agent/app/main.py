from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
from agent_core.agent import run_task
import os
from prometheus_client import make_asgi_app, Counter

metrics_app = make_asgi_app()

app = FastAPI(title="Obsygnal Agent")

class RunRequest(BaseModel):
    task_id: int
    input: dict

REQUESTS = Counter('agent_requests_total', 'Total run requests')

@app.get("/health")
async def health():
    return {"status": "ok"}

@app.post("/run")
async def run(req: RunRequest):
    REQUESTS.inc()
    try:
        result = run_task(req.task_id, req.input)
        return {"ok": True, "result": result}
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))

# Mount prometheus metrics on /metrics
app.mount('/metrics', metrics_app)
