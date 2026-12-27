package route

import (
	"net/http"

	deliveryhttp "ktp-backend/internal/delivery/http"
)

func New(ktp *deliveryhttp.KTPController) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", deliveryhttp.Health)
	mux.HandleFunc("POST /api/v1/ktp", ktp.Read)
	return mux
}
