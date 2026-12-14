package app

import (
	"encoding/json"
	"net/http"
)

type versionResponse struct {
	Version   string `json:"version"`
	BuildTime string `json:"build_time"`
}

func versionHandler(info BuildInfo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(versionResponse{
			Version:   info.Version,
			BuildTime: info.BuildTime,
		})
	}
}
