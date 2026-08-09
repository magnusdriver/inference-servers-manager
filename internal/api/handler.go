package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"inference-servers-manager/internal/llm"
)

type Handler struct {
	manager *llm.Manager
	port    int
}

func NewHandler(mgr *llm.Manager, port int) *Handler {
	return &Handler{manager: mgr, port: port}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/models", h.listModels)
	mux.HandleFunc("POST /api/start", h.startServer)
	mux.HandleFunc("POST /api/stop", h.stopServer)
	mux.HandleFunc("GET /api/status", h.status)
	mux.HandleFunc("POST /api/shutdown", h.shutdown)
	return mux
}

type ModelsResponse struct {
	Models []string `json:"models"`
}

func (h *Handler) listModels(w http.ResponseWriter, r *http.Request) {
	models, err := h.manager.ListModels()
	if err != nil {
		writeError(w, fmt.Sprintf("failed to list models: %v", err), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(ModelsResponse{Models: models})
}

type StartRequest struct {
	Model string `json:"model"`
	Port  int    `json:"port,omitempty"`
}

func (h *Handler) startServer(w http.ResponseWriter, r *http.Request) {
	var req StartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Model == "" {
		writeError(w, "model is required", http.StatusBadRequest)
		return
	}
	port := h.port
	if req.Port > 0 {
		port = req.Port
	}
	log.Printf("starting llama-server for model %s on port %d", req.Model, port)
	if err := h.manager.Start(req.Model, port); err != nil {
		writeError(w, fmt.Sprintf("failed to start: %v", err), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) stopServer(w http.ResponseWriter, r *http.Request) {
	if err := h.manager.Stop(); err != nil {
		writeError(w, fmt.Sprintf("failed to stop: %v", err), http.StatusInternalServerError)
		return
	}
	log.Println("llama-server stopped")
	w.WriteHeader(http.StatusNoContent)
}

type StatusResponse struct {
	Running bool `json:"running"`
	Model   string `json:"model,omitempty"`
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(StatusResponse{
		Running: h.manager.IsRunning(),
	})
}

func (h *Handler) shutdown(w http.ResponseWriter, r *http.Request) {
	if err := llm.ShutdownMachine(); err != nil {
		writeError(w, fmt.Sprintf("shutdown failed: %v", err), http.StatusInternalServerError)
		return
	}
	log.Println("machine shutting down")
	w.WriteHeader(http.StatusNoContent)
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(ErrorResponse{Error: msg})
}
