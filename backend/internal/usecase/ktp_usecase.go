// Package usecase holds the Backend's rules, including future pre- and post-processing.
package usecase

import (
	"context"
	"net/http"

	"ktp-backend/internal/gateway/ocr"
	"ktp-backend/internal/model"
)

type KTPUseCase struct {
	Gateway *ocr.KTPGateway
}

// Read accepts JPEG or PNG bytes and returns the OCR Service's reply.
func (u *KTPUseCase) Read(ctx context.Context, data []byte) (*model.OCRResponse, error) {
	if t := http.DetectContentType(data); t != "image/jpeg" && t != "image/png" {
		return nil, model.ErrUnsupportedType
	}
	res, err := u.Gateway.Read(ctx, data)
	if err != nil || res.Status >= 500 {
		return nil, model.ErrOCRUnavailable
	}
	return res, nil
}
