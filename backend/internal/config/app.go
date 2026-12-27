// Package config wires the layers together.
package config

import (
	"net/http"

	deliveryhttp "ktp-backend/internal/delivery/http"
	"ktp-backend/internal/delivery/http/middleware"
	"ktp-backend/internal/delivery/http/route"
	"ktp-backend/internal/gateway/ocr"
	"ktp-backend/internal/usecase"
)

func Bootstrap(ocrURL string, client *http.Client) http.Handler {
	gateway := &ocr.KTPGateway{URL: ocrURL, Client: client}
	controller := &deliveryhttp.KTPController{UseCase: &usecase.KTPUseCase{Gateway: gateway}}
	return middleware.Log(route.New(controller))
}
