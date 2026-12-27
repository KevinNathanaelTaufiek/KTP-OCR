"""HTTP layer of the OCR Service. Never log images, OCR text or field values."""

import threading
import time

import cv2
import numpy as np
from fastapi import FastAPI, File, UploadFile
from fastapi.responses import JSONResponse
from rapidocr import RapidOCR

from app.ktp import parse

app = FastAPI()
engine = RapidOCR()
engine_lock = threading.Lock()  # scale with more containers, not threads


def error(status, code, message):
    return JSONResponse({"error": {"code": code, "message": message}}, status)


@app.get("/healthz")
def healthz():
    return {"status": "ok"}


@app.post("/v1/ktp")
def read_ktp(image: UploadFile | None = File(None)):
    data = image.file.read() if image is not None else b""
    start = time.perf_counter()
    # imdecode raises on an empty buffer instead of returning None
    img = cv2.imdecode(np.frombuffer(data, np.uint8), cv2.IMREAD_COLOR) if data else None
    if img is None:
        return error(400, "INVALID_IMAGE", "A readable image is required in the 'image' field.")

    with engine_lock:
        result = engine(img)

    lines = []
    if result.txts is not None:
        for text, box in zip(result.txts, result.boxes):
            (x0, y0), (x1, y1) = box[0], box[2]
            lines.append((text, float(x0), float(y0), float(x1), float(y1)))
    fields = parse(lines)

    if fields["nik"] is None and fields["nama"] is None:
        return error(422, "KTP_UNREADABLE", "KTP tidak terbaca")
    return {"data": fields, "processing_ms": int((time.perf_counter() - start) * 1000)}
