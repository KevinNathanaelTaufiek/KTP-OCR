// Package ocr calls the OCR Service.
package ocr

import (
	"bytes"
	"context"
	"io"
	"math/rand/v2"
	"mime/multipart"
	"net"
	"net/http"
	"time"

	"ktp-backend/internal/model"
)

type KTPGateway struct {
	URL    string
	Client *http.Client
}

func (g *KTPGateway) Read(ctx context.Context, data []byte) (*model.OCRResponse, error) {
	// Writes to a bytes.Buffer cannot fail.
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, _ := form.CreateFormFile("image", "image")
	part.Write(data)
	form.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.URL+"/v1/ktp", &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	res, err := g.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	// Read it all first, so a cut-off response is an error and not a partial 200.
	reply, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	return &model.OCRResponse{Status: res.StatusCode, ContentType: res.Header.Get("Content-Type"), Body: reply}, nil
}

// NewClient opens a new connection per request to a random OCR replica.
func NewClient() *http.Client {
	var d net.Dialer
	return &http.Client{
		Timeout: 60 * time.Second,
		Transport: &http.Transport{
			DisableKeepAlives: true,
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				host, port, err := net.SplitHostPort(addr)
				if err != nil {
					return nil, err
				}
				ips, err := net.DefaultResolver.LookupHost(ctx, host)
				if err != nil {
					return nil, err
				}
				// Try the others too: "localhost" also resolves to ::1, where uvicorn does not listen.
				var conn net.Conn
				for _, i := range rand.Perm(len(ips)) {
					if conn, err = d.DialContext(ctx, network, net.JoinHostPort(ips[i], port)); err == nil {
						break
					}
				}
				return conn, err
			},
		},
	}
}
