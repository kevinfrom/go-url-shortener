package handlers

import (
	"encoding/json/v2"
	"net/http"

	"github.com/kevinfrom/go-url-shortener/internal/state"
)

func ShortUrlHandler(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodGet, http.MethodHead:
		redirectShortToLongUrl(w, req)
	case http.MethodDelete:
		deleteShortCode(w, req)
	default:
		http.NotFound(w, req)
	}
}

func redirectShortToLongUrl(w http.ResponseWriter, req *http.Request) {
	shortCode := state.ShortCode(req.PathValue("short_code"))
	redirect, err := state.GetState().GetRedirect(shortCode)
	if err != nil {
		http.NotFound(w, req)
		return
	}
	http.Redirect(w, req, string(redirect), 308)
}

func deleteShortCode(w http.ResponseWriter, req *http.Request) {
	shortCode := state.ShortCode(req.PathValue("short_code"))
	state.GetState().RemoveRedirect(shortCode)
	type SuccessResponse struct {
		Ok bool `json:"ok"`
	}
	w.Header().Set("content-type", "application/json")
	json.MarshalWrite(w, SuccessResponse{Ok: true})
}
