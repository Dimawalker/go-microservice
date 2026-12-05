package handlers

import (
    "io"
    "net/http"
    "strconv"

    "go-microservice/services"
)

type IntegrationHandler struct {
    svc *services.IntegrationService
}

func NewIntegrationHandler(svc *services.IntegrationService) *IntegrationHandler {
    return &IntegrationHandler{svc: svc}
}

// POST /api/files/{name} — тело запроса = содержимое файла
func (h *IntegrationHandler) Upload(w http.ResponseWriter, r *http.Request) {
    name := r.URL.Query().Get("name")
    if name == "" {
        http.Error(w, "missing name", http.StatusBadRequest)
        return
    }
    size, _ := strconv.ParseInt(r.Header.Get("Content-Length"), 10, 64)
    if err := h.svc.Put(r.Context(), name, r.Body, size, r.Header.Get("Content-Type")); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusCreated)
}

// GET /api/files?name=...
func (h *IntegrationHandler) Download(w http.ResponseWriter, r *http.Request) {
    name := r.URL.Query().Get("name")
    if name == "" {
        http.Error(w, "missing name", http.StatusBadRequest)
        return
    }
    rc, err := h.svc.Get(r.Context(), name)
    if err != nil {
        http.Error(w, "not found", http.StatusNotFound)
        return
    }
    defer rc.Close()
    _, _ = io.Copy(w, rc)
}