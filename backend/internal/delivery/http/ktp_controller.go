// Package http turns HTTP requests into use case calls.
package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"ktp-backend/internal/model"
	"ktp-backend/internal/usecase"
)

type KTPController struct {
	UseCase *usecase.KTPUseCase
}

func Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (c *KTPController) Read(w http.ResponseWriter, r *http.Request) {
	data, err := readImage(w, r)
	if err != nil {
		writeError(w, err)
		return
	}
	res, err := c.UseCase.Read(r.Context(), data)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", res.ContentType)
	w.WriteHeader(res.Status)
	w.Write(res.Body)
}

func readImage(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	const maxBody = model.MaxFile + 64<<10
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	// maxMemory covers the whole body limit, so the upload never spills to disk.
	if err := r.ParseMultipartForm(maxBody); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, model.ErrFileTooLarge
		}
		return nil, model.ErrMissingFile
	}
	file, header, err := r.FormFile("image")
	if err != nil {
		return nil, model.ErrMissingFile
	}
	defer file.Close()
	if header.Size > model.MaxFile {
		return nil, model.ErrFileTooLarge
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, model.ErrMissingFile
	}
	return data, nil
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

// writeError expects a *model.Error, which is all the controller and use case return.
func writeError(w http.ResponseWriter, err error) {
	var e *model.Error
	errors.As(err, &e)
	writeJSON(w, e.Status, map[string]*model.Error{"error": e})
}
