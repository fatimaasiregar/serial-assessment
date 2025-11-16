package handlers

import (
    "encoding/json"
    "net/http"
    "serial-reader/serialsdk/sdk"
)

type APIHandler struct {
    SDK *sdk.SDK
}

func NewAPIHandler(s *sdk.SDK) *APIHandler {
    return &APIHandler{SDK: s}
}

func (h *APIHandler) Status(w http.ResponseWriter, r *http.Request) {
    json.NewEncoder(w).Encode(map[string]string{
        "status": "running",
        "port":   h.SDK.PortName,
    })
}

func (h *APIHandler) GetLastData(w http.ResponseWriter, r *http.Request) {
    data := h.SDK.GetLastData()
    json.NewEncoder(w).Encode(map[string]string{
        "last_data": data,
    })
}

func (h *APIHandler) StartReader(w http.ResponseWriter, r *http.Request) {
    go h.SDK.Start()
    json.NewEncoder(w).Encode(map[string]string{
        "message": "Serial reading started",
    })
}

func (h *APIHandler) StopReader(w http.ResponseWriter, r *http.Request) {
    h.SDK.Stop()
    json.NewEncoder(w).Encode(map[string]string{
        "message": "Serial reading stopped",
    })
}
