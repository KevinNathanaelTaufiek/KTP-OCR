import json, pathlib, sys, urllib.error, urllib.request, uuid

url, folder = sys.argv[1], pathlib.Path(sys.argv[2])
expected = json.loads((folder / "expected.json").read_text(encoding="utf-8"))
wrong, total, nik_ok = [], 0, 0

for name, want in expected.items():
    b = uuid.uuid4().hex
    body = (f'--{b}\r\nContent-Disposition: form-data; name="image"; filename="{name}"\r\n'
            f"Content-Type: image/png\r\n\r\n").encode() + (folder / name).read_bytes() + f"\r\n--{b}--\r\n".encode()
    req = urllib.request.Request(url, body, {"Content-Type": f"multipart/form-data; boundary={b}"})
    try:
        got = json.load(urllib.request.urlopen(req, timeout=60))["data"]
    except urllib.error.HTTPError as e:
        print(name, "HTTP", e.code)
        got = {}
    for field, value in want.items():
        if field == "nik":
            nik_ok += got.get(field) == value
        else:
            total += 1
            if got.get(field) != value:
                wrong.append((name, field, value, got.get(field)))

for w in wrong:
    print("%s %s: want %r got %r" % w)
rate = (total - len(wrong)) / total
print(f"nik {nik_ok}/{len(expected)}, other fields {rate:.1%}")
sys.exit(0 if nik_ok == len(expected) and rate >= 0.95 else 1)
