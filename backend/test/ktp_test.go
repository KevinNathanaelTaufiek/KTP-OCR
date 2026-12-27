package test

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ktp-backend/internal/config"
	"ktp-backend/internal/gateway/ocr"
	"ktp-backend/internal/model"
)

func testPNG(t *testing.T) []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func upload(h http.Handler, field string, data []byte) *httptest.ResponseRecorder {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, _ := form.CreateFormFile(field, "card.png")
	part.Write(data)
	form.Close()
	req := httptest.NewRequest("POST", "/api/v1/ktp", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

// fakeOCR replies with status and body, after checking the forwarded upload.
func fakeOCR(t *testing.T, want []byte, status int, body string) *httptest.Server {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/ktp" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		f, _, err := r.FormFile("image")
		if err != nil {
			t.Error(err)
			return
		}
		if got, _ := io.ReadAll(f); !bytes.Equal(got, want) {
			t.Error("forwarded bytes differ from the upload")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(s.Close)
	return s
}

func wantError(t *testing.T, w *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if w.Code != status || !strings.Contains(w.Body.String(), `"code":"`+code+`"`) {
		t.Errorf("got %d %s, want %d %s", w.Code, w.Body, status, code)
	}
}

func TestHealthz(t *testing.T) {
	w := httptest.NewRecorder()
	config.Bootstrap("", nil).ServeHTTP(w, httptest.NewRequest("GET", "/healthz", nil))
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"status":"ok"}` {
		t.Errorf("got %d %s", w.Code, w.Body)
	}
}

func TestPassThrough(t *testing.T) {
	img := testPNG(t)
	for status, body := range map[int]string{
		200: `{"data":{"nik":null},"processing_ms":1}`,
		422: `{"error":{"code":"KTP_UNREADABLE","message":"KTP tidak terbaca"}}`,
	} {
		s := fakeOCR(t, img, status, body)
		w := upload(config.Bootstrap(s.URL, ocr.NewClient()), "image", img)
		if w.Code != status || w.Body.String() != body || w.Header().Get("Content-Type") != "application/json" {
			t.Errorf("got %d %s", w.Code, w.Body)
		}
	}
}

func TestRejected(t *testing.T) {
	h := config.Bootstrap("http://unused.invalid", ocr.NewClient())
	wantError(t, upload(h, "photo", testPNG(t)), 400, "MISSING_FILE")
	wantError(t, upload(h, "image", []byte("GIF89a")), 415, "UNSUPPORTED_TYPE")
	// Over the file limit but under the body limit, then over the body limit.
	wantError(t, upload(h, "image", make([]byte, model.MaxFile+1)), 413, "FILE_TOO_LARGE")
	wantError(t, upload(h, "image", make([]byte, model.MaxFile+128<<10)), 413, "FILE_TOO_LARGE")

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/ktp", strings.NewReader("x")))
	wantError(t, w, 400, "MISSING_FILE")
}

// "localhost" may resolve to an address nothing listens on (::1); every request must still connect.
func TestClientLocalhost(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	defer s.Close()
	c := ocr.NewClient()
	for range 20 {
		res, err := c.Get(strings.Replace(s.URL, "127.0.0.1", "localhost", 1))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
	}
}

func TestOCRUnavailable(t *testing.T) {
	img := testPNG(t)
	s := fakeOCR(t, img, 500, "boom")
	wantError(t, upload(config.Bootstrap(s.URL, ocr.NewClient()), "image", img), 502, "OCR_UNAVAILABLE")
	s.Close()
	wantError(t, upload(config.Bootstrap(s.URL, ocr.NewClient()), "image", img), 502, "OCR_UNAVAILABLE")
}
