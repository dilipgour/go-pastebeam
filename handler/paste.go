package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/dilipgour/model"
	"github.com/dilipgour/store"
	"github.com/google/uuid"
)

type Handler struct {
	Store *store.Store
}

func NewHandler(s *store.Store) *Handler {
	return &Handler{Store: s}
}

func (h *Handler) GelAllPastes(w http.ResponseWriter, r *http.Request) {
	allPastes := h.Store.GetAll()
	jsonPastes, _ := json.Marshal(allPastes)
	w.WriteHeader(http.StatusOK)
	w.Write(jsonPastes)
}

func (h *Handler) GetById(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	exists, paste := h.Store.Get(id)

	if !exists {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte{})
		return
	}
	jsonPaste, _ := json.Marshal(paste)
	w.WriteHeader(http.StatusOK)
	w.Write(jsonPaste)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var paste model.Paste

	decoder := json.NewDecoder(r.Body)

	err := decoder.Decode(&paste)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	id := uuid.New().String()
	paste.Id = id

	paste.CreatedAt = time.Now()
	h.Store.Save(paste)

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("created successfully"))
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	exist := h.Store.Delete(id)

	if !exist {
		http.Error(w, "paste not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("deleted successfully"))
}
