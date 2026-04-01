from fastapi.testclient import TestClient
from app.main import app

client = TestClient(app)

def test_health():
    r = client.get("/health")
    assert r.status_code == 200
    assert r.json()["status"] == "ok"

def test_run():
    payload = {"task_id": 1, "input": {"message": "hello"}}
    r = client.post("/run", json=payload)
    assert r.status_code == 200
    data = r.json()
    assert data.get("ok") is True
    assert "result" in data
