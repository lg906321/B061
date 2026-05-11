package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type Event struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	StartTime int64  `json:"startTime"`
	EndTime   int64  `json:"endTime"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/time/now", func(w http.ResponseWriter, r *http.Request) {
		setCorsHeaders(w)
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		
		now := time.Now().UnixMilli()
		response := map[string]int64{"timestamp": now}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	mux.HandleFunc("/api/events", func(w http.ResponseWriter, r *http.Request) {
		setCorsHeaders(w)
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		now := time.Now()
		events := []Event{
			{
				ID:        "1",
				Name:      "限时促销活动",
				StartTime: now.Add(-1 * time.Hour).UnixMilli(),
				EndTime:   now.Add(1 * time.Hour).UnixMilli(),
			},
			{
				ID:        "2",
				Name:      "新品发布会",
				StartTime: now.Add(30 * time.Minute).UnixMilli(),
				EndTime:   now.Add(2 * time.Hour).UnixMilli(),
			},
			{
				ID:        "3",
				Name:      "年终大促",
				StartTime: now.Add(2 * time.Hour).UnixMilli(),
				EndTime:   now.Add(24 * time.Hour).UnixMilli(),
			},
			{
				ID:        "4",
				Name:      "即将结束的活动",
				StartTime: now.Add(-2 * time.Hour).UnixMilli(),
				EndTime:   now.Add(5 * time.Second).UnixMilli(),
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(events)
	})

	log.Println("服务器已启动，监听端口 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func setCorsHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}
