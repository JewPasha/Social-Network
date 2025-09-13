package utils

import (
	"encoding/json"
	"net/http"
)

func WriteResponse(w http.ResponseWriter, data interface{}) {
	json, err := json.Marshal(data)
	if err != nil {
		http.Error(w, "Failed to marshal data into json", 500)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	w.Write(json)
}

func JsonDecoder(w http.ResponseWriter, r *http.Request, dst interface{}) (int, string) {
	if r.Method != "POST" && r.Method != "PUT" && r.Method != "GET" {
		return 405, "Method not allowed"
	}
	if r.Header.Get("Content-Type") != "" {
		value := r.Header.Get("Content-Type")
		if value != "application/json" {
			msg := "Wrong content type"
			return 415, msg
		}
	}

	r.Body = http.MaxBytesReader(w, r.Body, 500)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(dst)
	if err != nil {
		return 400, "error decoding request body"
	}

	return 200, ""
}
