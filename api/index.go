package handler

import (
	"encoding/json"
	"net/http"
	

	"github.com/lestwastaken/lestresolver"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	// Enable CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	// Get imdb_id from query parameters (e.g., /api?imdb=tt1300854)
	imdbID := r.URL.Query().Get("imdb")
	if imdbID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Missing imdb parameter. Example: ?imdb=tt1300854"})
		return
	}

	opts := lestresolver.ResolveOptions{
		IMDBID: imdbID,
		Type:   lestresolver.Movie,
	}

	streams, err := opts.ResolveStreams()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	if len(streams) == 0 {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "No streams found"})
		return
	}

	// We return the highest quality stream, which is typically the first or last depending on the parser.
	// We'll just return the array and let the Flutter app pick.
	json.NewEncoder(w).Encode(map[string]interface{}{
		"source": streams[0].URL, // return the first one as default source
		"streams": streams,
	})
}
