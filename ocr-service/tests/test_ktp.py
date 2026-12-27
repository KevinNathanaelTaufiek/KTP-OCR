from app.ktp import FIELDS, parse

LINES = [
    ("PROVINSI BENGKULU", 244, 23, 516, 48),
    ("KOTA CURUP", 295, 48, 464, 73),
    ("NIK", 14, 101, 76, 131),
    (":1234567890123456", 153, 99, 474, 130),
    ("Nama", 14, 138, 69, 160),
    (": NAMA CONTOH", 176, 141, 293, 160),
    ("Tempat/Tgl Lahir", 15, 161, 164, 184),
    (": MUKO MUKO, 06-09-1966", 175, 164, 384, 183),
    ("Jenis Kelamin", 15, 184, 140, 204),
    (":PEREMPUAN", 176, 186, 297, 206),
    ("Gol. Darah : A", 356, 184, 477, 205),
    ("Alamat", 14, 204, 81, 228),
    (": JL. CONTOH NO. 1", 176, 207, 353, 227),
    ("RT/RW", 54, 227, 119, 249),
    (": 024/032", 176, 230, 251, 249),
    ("Kel/Desa", 54, 250, 136, 271),
    (": SUMBER", 175, 252, 263, 272),
    ("Kecamatan", 54, 274, 156, 293),
    (": MUKO MUKO", 175, 274, 294, 294),
    ("Agama", 14, 294, 81, 319),
    (": ISLAM", 176, 296, 243, 315),
    ("Status Perkawinan: KAWIN", 14, 316, 247, 338),
    ("Pekerjaan", 14, 338, 105, 362),
    (": JURNALIS", 177, 342, 274, 361),
    ("KOTA CURUP", 562, 337, 659, 352),
    ("Kewarganegaraan : WNI", 14, 361, 225, 386),
    ("12-05-2026", 571, 357, 649, 372),
    ("Berlaku Hingga", 16, 385, 152, 406),
    (": SEUMUR HIDUP", 175, 387, 316, 404),
]

EXPECTED = {
    "provinsi": "BENGKULU",
    "kabupaten_kota": "KOTA CURUP",
    "nik": "1234567890123456",
    "nama": "NAMA CONTOH",
    "tempat_lahir": "MUKO MUKO",
    "tanggal_lahir": "06-09-1966",
    "jenis_kelamin": "PEREMPUAN",
    "golongan_darah": "A",
    "alamat": "JL. CONTOH NO. 1",
    "rt_rw": "024/032",
    "kel_desa": "SUMBER",
    "kecamatan": "MUKO MUKO",
    "agama": "ISLAM",
    "status_perkawinan": "KAWIN",
    "pekerjaan": "JURNALIS",
    "kewarganegaraan": "WNI",
    "berlaku_hingga": "SEUMUR HIDUP",
    "tempat_terbit": "KOTA CURUP",
    "tanggal_terbit": "12-05-2026",
}


def test_sample_lines():
    assert parse(LINES) == EXPECTED


def test_missing_value_is_not_taken_from_issue_block():
    lines = [line for line in LINES if line[0] != ": JURNALIS"]
    assert parse(lines)["pekerjaan"] is None


def test_no_lines():
    data = parse([])
    assert len(data) == 19
    assert data == dict.fromkeys(FIELDS)


def test_short_nik_is_rejected():
    lines = [(":123456789012345", *line[1:]) if line[0] == ":1234567890123456" else line for line in LINES]
    assert parse(lines)["nik"] is None
