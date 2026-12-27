// Backend: the public API. Never log file names, bodies or field values.
package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math/rand/v2"
	"mime/multipart"
	"net"
	"net/http"
	"os"
	"time"
)

const maxFile = 5 << 20

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func newHandler(ocrURL string, client *http.Client) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/v1/ktp", func(w http.ResponseWriter, r *http.Request) {
		tooLarge := func() {
			writeError(w, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "The image must be 5 MB or smaller.")
		}
		missing := func() {
			writeError(w, http.StatusBadRequest, "MISSING_FILE", "An image file is required in the 'image' field.")
		}
		unavailable := func() {
			writeError(w, http.StatusBadGateway, "OCR_UNAVAILABLE", "The OCR service is unavailable.")
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxFile+64<<10)
		// maxMemory covers the whole body limit, so the upload never spills to disk.
		if err := r.ParseMultipartForm(maxFile + 64<<10); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				tooLarge()
			} else {
				missing()
			}
			return
		}
		file, header, err := r.FormFile("image")
		if err != nil {
			missing()
			return
		}
		defer file.Close()
		if header.Size > maxFile {
			tooLarge()
			return
		}
		data, err := io.ReadAll(file)
		if err != nil {
			missing()
			return
		}
		if t := http.DetectContentType(data); t != "image/jpeg" && t != "image/png" {
			writeError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_TYPE", "Only JPEG and PNG images are supported.")
			return
		}

		// Writes to a bytes.Buffer cannot fail.
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		part, _ := form.CreateFormFile("image", "image")
		part.Write(data)
		form.Close()

		req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, ocrURL+"/v1/ktp", &body)
		if err != nil {
			unavailable()
			return
		}
		req.Header.Set("Content-Type", form.FormDataContentType())
		res, err := client.Do(req)
		if err != nil {
			unavailable()
			return
		}
		defer res.Body.Close()
		// Read it all first, so a cut-off response is a 502 and not a partial 200.
		reply, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode >= 500 {
			unavailable()
			return
		}
		w.Header().Set("Content-Type", res.Header.Get("Content-Type"))
		w.WriteHeader(res.StatusCode)
		w.Write(reply)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		mux.ServeHTTP(rec, r)
		log.Printf("%s %q %d %s", r.Method, r.URL.Path, rec.status, time.Since(start))
	})
}

// newClient opens a new connection per request to a random OCR replica.
func newClient() *http.Client {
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

func main() {
	server := &http.Server{
		Addr:         ":" + cmp.Or(os.Getenv("PORT"), "8080"),
		Handler:      newHandler(cmp.Or(os.Getenv("OCR_URL"), "http://localhost:8000"), newClient()),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 90 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
