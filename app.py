from fastapi import FastAPI

app = FastAPI(title="ApiA-vatar")


@app.get("/health")
def health():
    return {"status": "ok"}


@app.get("/avatars")
def list_avatars():
    return [
        {"id": 1, "name": "Aang"},
        {"id": 2, "name": "Korra"},
    ]
