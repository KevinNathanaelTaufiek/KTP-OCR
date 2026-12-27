// Package model holds the data passed between layers.
package model

import "net/http"

// MaxFile is the largest accepted image.
const MaxFile = 5 << 20

// OCRResponse is the OCR Service's reply, passed to the caller unchanged.
type OCRResponse struct {
	Status      int
	ContentType string
	Body        []byte
}

// Error is an API error from the contract.
type Error struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Code }

var (
	ErrMissingFile     = &Error{http.StatusBadRequest, "MISSING_FILE", "An image file is required in the 'image' field."}
	ErrFileTooLarge    = &Error{http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "The image must be 5 MB or smaller."}
	ErrUnsupportedType = &Error{http.StatusUnsupportedMediaType, "UNSUPPORTED_TYPE", "Only JPEG and PNG images are supported."}
	ErrOCRUnavailable  = &Error{http.StatusBadGateway, "OCR_UNAVAILABLE", "The OCR service is unavailable."}
)
