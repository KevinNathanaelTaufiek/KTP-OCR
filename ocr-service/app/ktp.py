"""KTP Parser: turns OCR Lines (text, x0, y0, x1, y1) into KTP Fields."""

import re

FIELDS = (
    "provinsi", "kabupaten_kota", "nik", "nama", "tempat_lahir", "tanggal_lahir",
    "jenis_kelamin", "golongan_darah", "alamat", "rt_rw", "kel_desa", "kecamatan",
    "agama", "status_perkawinan", "pekerjaan", "kewarganegaraan", "berlaku_hingga",
    "tempat_terbit", "tanggal_terbit",
)

LABELS = {
    field: re.compile(pattern, re.IGNORECASE)
    for field, pattern in {
        "nik": r"NIK",
        "nama": r"Nama",
        "ttl": r"Tempat.{0,8}Lahir",
        "jenis_kelamin": r"Jenis\s*Kelamin",
        "golongan_darah": r"Gol\.?\s*Darah",
        "alamat": r"Alamat",
        "rt_rw": r"RT\s*/?\s*RW",
        "kel_desa": r"Kel\s*/?\s*Desa",
        "kecamatan": r"Kecamatan",
        "agama": r"Agama",
        "status_perkawinan": r"Status\s*Perkawinan",
        "pekerjaan": r"Pekerjaan",
        "kewarganegaraan": r"Kewarganegaraan",
        "berlaku_hingga": r"Berlaku\s*Hingga",
    }.items()
}

REGION = ("KOTA", "KABUPATEN")


def _center_y(line):
    return (line[2] + line[4]) / 2


def _clean(text):
    return text.strip(" :")


def _value(lines, pattern):
    """Value of the first line matching the Label, or None if the Label is absent."""
    for label in lines:
        match = pattern.match(label[0])
        if not match:
            continue
        inline = _clean(label[0][match.end():])
        if inline:
            return inline
        height = label[4] - label[2]
        right = [
            line for line in lines
            if line[1] > label[1]
            and abs(_center_y(label) - _center_y(line)) < 0.6 * height
            and not any(p.match(line[0]) for p in LABELS.values())
        ]
        return _clean(min(right, key=lambda line: line[1])[0]) if right else ""
    return None


def _nik(text):
    digits = text.replace(" ", "").translate(str.maketrans("OIlB", "0118"))
    return digits if re.fullmatch(r"\d{16}", digits) else None


def parse(lines) -> dict:
    data = dict.fromkeys(FIELDS)

    # Issue block: removed first so it cannot be read as the value of a lower Label.
    dates = [line for line in lines if re.fullmatch(r"\d{2}-\d{2}-\d{4}", line[0])]
    if dates:
        date = max(dates, key=_center_y)
        data["tanggal_terbit"] = date[0]
        above = [
            line for line in lines
            if line[0].startswith(REGION) and _center_y(line) < _center_y(date)
        ]
        place = max(above, key=_center_y) if above else None
        if place:
            data["tempat_terbit"] = place[0]
        lines = [line for line in lines if line is not date and line is not place]

    for line in lines:
        match = re.match(r"PROVINSI\s*(.*)", line[0])
        if match:
            data["provinsi"] = _clean(match[1])
            below = [
                other for other in lines
                if other[0].startswith(REGION) and _center_y(other) > _center_y(line)
            ]
            if below:
                data["kabupaten_kota"] = min(below, key=_center_y)[0]
            break

    values = {field: _value(lines, pattern) for field, pattern in LABELS.items()}

    nik = values.pop("nik")
    candidates = [_clean(line[0]) for line in lines] if nik is None else [nik]
    data["nik"] = next(filter(None, map(_nik, candidates)), None)

    ttl = values.pop("ttl") or ""
    match = re.match(r"^(.*?)[,\s]*(\d{2}-\d{2}-\d{4})$", ttl)
    data["tempat_lahir"], data["tanggal_lahir"] = match.groups() if match else (ttl, None)

    blood = (values.pop("golongan_darah") or "").replace("0", "O")
    data["golongan_darah"] = blood if re.fullmatch(r"(A|B|AB|O)[+-]?", blood) else None

    data.update(values)
    return {field: value or None for field, value in data.items()}
