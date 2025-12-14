package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-redis/redis/v8"
)

type Handler struct {
	Engine *Engine
	Redis  *redis.Client
}

func (h *Handler) IngestMetric(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	RequestsTotal.Inc()

	var m Metric
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.Engine.Submit(m)

	data, _ := json.Marshal(m)
	h.Redis.Set(Ctx, "last_metric", data, time.Minute)

	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("ok"))

	LatencyMs.Observe(float64(time.Since(start).Milliseconds()))
}

func (h *Handler) Analyze(w http.ResponseWriter, r *http.Request) {
	res := h.Engine.GetResult()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}