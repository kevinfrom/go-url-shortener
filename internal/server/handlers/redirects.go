package handlers

import (
	"encoding/json/v2"
	"net/http"

	"github.com/kevinfrom/go-url-shortener/internal/state"
)

func RedirectsHandler(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodGet, http.MethodHead:
		listRedirects(w)
	case http.MethodPost:
		createShortUrl(w, req)
	}
}

func listRedirects(w http.ResponseWriter) {
	type Response struct {
		Redirects map[state.ShortCode]state.LongURL `json:"redirects"`
	}
	response := Response{
		Redirects: state.GetState().Redirects,
	}
	w.Header().Set("content-type", "application/json")
	json.MarshalWrite(w, response)
}

func createShortUrl(w http.ResponseWriter, req *http.Request) {
	type PostBody struct {
		URL state.LongURL `json:"url"`
	}
	var postBody PostBody

	type ErrorResponse struct {
		Error string `json:"error"`
	}
	if err := json.UnmarshalRead(req.Body, &postBody); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.MarshalWrite(w, ErrorResponse{Error: "bad request"})
		return
	}
	shortCode, err := state.GetState().AddRedirect(postBody.URL)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.MarshalWrite(w, ErrorResponse{Error: "failed to create short URL"})
		return
	}
	type SuccessResponse struct {
		ShortCode state.ShortCode `json:"short_code"`
	}
	w.Header().Set("content-type", "application/json")
	json.MarshalWrite(w, SuccessResponse{ShortCode: shortCode})
}
