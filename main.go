package main

import (
	"log"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

func main() {
	redisClient := NewRedisClient()

	engine := NewEngine(50)
	engine.Start()

	prometheus.MustRegister(RequestsTotal)
	prometheus.MustRegister(AnomaliesTotal)
	prometheus.MustRegister(LatencyMs)

	handler := &Handler{
		Engine: engine,
		Redis:  redisClient,
	}

	r := NewRouter(handler)

	log.Println("Service started on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}