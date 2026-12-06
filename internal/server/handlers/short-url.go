package handlers

import (
	"net/http"

	"github.com/kevinfrom/go-url-shortener/internal/state"
)

func ShortUrlHandler(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodGet, http.MethodHead:
		redirectShortToLongUrl(w, req)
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
