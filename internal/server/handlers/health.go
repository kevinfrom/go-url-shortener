package handlers

import (
	"encoding/json/v2"
	"net/http"
	"time"
)

func HealthHandler(w http.ResponseWriter, req *http.Request) {
	type Response struct {
		Ok        bool  `json:"ok"`
		Timestamp int64 `json:"timestamp"`
	}
	response := Response{
		Ok:        true,
		Timestamp: time.Now().Unix(),
	}
	w.Header().Set("content-type", "application/json")
	json.MarshalWrite(w, response)
}
