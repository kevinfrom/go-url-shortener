package handlers

import (
	"encoding/json/v2"
	"net/http"
	"time"
)

func HandleHealth(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodGet, http.MethodHead:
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
		return
	default:
		http.NotFound(w, req)
	}
}
