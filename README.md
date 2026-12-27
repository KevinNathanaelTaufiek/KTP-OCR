# KTP OCR

Paste or upload a photo of an Indonesian KTP and get its data as JSON.

> **Status:** the services are not implemented yet. See the [GitHub issues](https://github.com/KevinNathanaelTaufiek/KTP-OCP/issues). The steps below describe how they will run.

```
Browser -> frontend (Preact, nginx) -> backend (Go) -> ocr (Python, RapidOCR)
```

MVP limits: upright JPG or PNG, up to 5 MB, front side only. No login, so keep it on your own machine. Images and results are not stored.

## With Podman

### 1. Install (Windows)

```powershell
winget install -e --id RedHat.Podman
winget install -e --id Docker.DockerCompose   # used by "podman compose"
```

Open a new terminal, then create the VM once:

```powershell
podman machine init
podman machine start
```

### 2. Run

From the repository root:

```powershell
podman compose up -d --build
```

Open http://localhost:3000, then press Ctrl+V with an image in the clipboard, or choose a file.

API:

```powershell
curl.exe -F "image=@sample/ktp_001.png" http://localhost:3000/api/v1/ktp
```

### 3. Scale the OCR Service

```powershell
podman compose up -d --scale ocr=3
```

Each replica processes one image at a time. Check memory with `podman stats` before adding more.

### 4. Stop

```powershell
podman compose down
```

### Troubleshooting

| Problem | Fix |
|---|---|
| `Cannot connect to Podman` | `podman machine start` |
| `looking up compose provider failed` | Install Docker Compose (step 1) and open a new terminal |
| 502 `OCR_UNAVAILABLE` right after start | The OCR Service is still loading; check `podman compose logs ocr` |
| Containers are killed or slow | Give the VM more memory: `podman machine stop`, `podman machine set --memory 4096`, `podman machine start` |

## Manual (without Podman)

Requires Python 3.11 to 3.14 (3.13 recommended; `onnxruntime` has no package for 3.15), Go 1.27+, and Node 22.12+.

> The OCR Service steps have not been tested on Windows.

Use three terminals, each starting at the repository root.

**OCR Service** (port 8000):

```powershell
cd ocr-service
py -3.13 -m venv .venv
.venv\Scripts\python -m pip install -r requirements.txt
.venv\Scripts\python -m uvicorn app.main:app --port 8000
```

**Backend** (port 8080, expects the OCR Service on `http://localhost:8000`; override with `OCR_URL`):

```powershell
cd backend
go run ./cmd/web
```

**Frontend** (port 5173, proxies `/api` to the backend):

```powershell
cd frontend
npm ci
npm run dev
```

Open http://localhost:5173.

## Accuracy check

Put images and their `expected.json` in `sample/` (not committed), start the app, then:

```powershell
podman run --rm --network host -v "${PWD}/scripts:/scripts:ro" -v "${PWD}/sample:/sample:ro" docker.io/library/python:3.13-slim python /scripts/evaluate.py http://localhost:3000/api/v1/ktp /sample
```

Without Podman: `python scripts/evaluate.py http://localhost:8000/v1/ktp sample`

The bundled samples are synthetic, so their score says little about real camera photos.
