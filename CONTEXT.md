# KTP OCR

Reads an image of an Indonesian identity card and returns its data as JSON.

## Language

**KTP**:
Indonesian identity card. Only the front side is in scope.

**KTP Field**:
One printed value on the KTP, such as `nik` or `nama`. A field that cannot be read is `null`; it is never guessed.
_Avoid_: attribute, entity

**OCR Engine**:
The library that reads text from an image inside the OCR Service: RapidOCR (default), Tesseract, or PaddleOCR. The user picks one per request. Only RapidOCR is implemented today.

**OCR Line**:
One piece of text detected by an OCR Engine, with its bounding box and score. A label and its value may be one line or two.
_Avoid_: token, word

**Label**:
The printed caption that identifies a KTP Field, such as "Nama" or "Kel/Desa".

**Parser**:
Turns the OCR Lines of one document type into fields. Lives in the OCR Service.

**Document Type**:
A kind of card or document with its own endpoint and Parser. KTP is the only one today.

**OCR Service**:
Runs an OCR Engine and the Parser, and returns fields. Stateless.
_Avoid_: model, engine (an OCR Engine is only one part of it)

**Backend**:
The public API. Validates uploads and owns pre- and post-processing. Does not parse.

**Sample**:
A synthetic KTP image in `sample/` used to measure accuracy. Not committed.
