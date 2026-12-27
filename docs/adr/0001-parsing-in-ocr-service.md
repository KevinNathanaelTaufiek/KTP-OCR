# Field parsing lives in the OCR Service

The OCR Service returns structured fields, with one endpoint and one Parser per Document Type (`POST /v1/ktp`). The Go Backend only validates uploads and handles pre- and post-processing. We considered a generic OCR Service that returns raw OCR Lines with parsing in the Backend; we rejected it so that everything about reading a document type is in one place. The cost: a parsing fix means redeploying the model pods.
