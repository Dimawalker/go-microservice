package handlers

import (
    "encoding/json"
    "errors"
    "net/http"
    "strconv"

    "github.com/gorilla/mux"

    "go-microservice/models"
    "go-microservice/services"
    "go-microservice/utils"
)

type UserHandler struct {
    svc   *services.UserService
    audit *utils.AuditLog
}

func NewUserHandler(svc *services.UserService, audit *utils.AuditLog) *UserHandler {
    return &UserHandler{svc: svc, audit: audit}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    _ = json.NewEncoder(w).Encode(v)
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
    writeJSON(w, http.StatusOK, h.svc.List())
}

func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.Atoi(mux.Vars(r)["id"])
    if err != nil {
        http.Error(w, "invalid id", http.StatusBadRequest)
        return
    }
    u, err := h.svc.Get(id)
    if errors.Is(err, services.ErrNotFound) {
        http.Error(w, "not found", http.StatusNotFound)
        return
    }
    writeJSON(w, http.StatusOK, u)
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
    var u models.User
    if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    saved := h.svc.Create(u)
    h.audit.Log("CREATE", saved.ID) // ID уже присвоен — не 0
    writeJSON(w, http.StatusCreated, saved)
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.Atoi(mux.Vars(r)["id"])
    if err != nil {
        http.Error(w, "invalid id", http.StatusBadRequest)
        return
    }
    var u models.User
    if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    updated, err := h.svc.Update(id, u)
    if errors.Is(err, services.ErrNotFound) {
        http.Error(w, "not found", http.StatusNotFound)
        return
    }
    h.audit.Log("UPDATE", id)
    writeJSON(w, http.StatusOK, updated)
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.Atoi(mux.Vars(r)["id"])
    if err != nil {
        http.Error(w, "invalid id", http.StatusBadRequest)
        return
    }
    if err := h.svc.Delete(id); errors.Is(err, services.ErrNotFound) {
        http.Error(w, "not found", http.StatusNotFound)
        return
    }
    h.audit.Log("DELETE", id)
    w.WriteHeader(http.StatusNoContent)
}