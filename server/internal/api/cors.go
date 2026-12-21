package api

import "net/http"

// CORS lets other sites call the API with an API token, never with the
// browser's session cookie: allowing credentials for any origin would let any
// page read the API as whoever is signed in. The web app is served from this
// origin, so it needs no CORS at all. x-language is allowed because the app
// names the language it reads on its calls, and an embedded form sends that
// header cross-origin, so a preflight has to accept it.
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") == "" {
			next.ServeHTTP(w, r)
			return
		}
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("Access-Control-Allow-Headers", "accept, authorization, content-type, origin, x-language, x-requested-with")
		h.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		h.Set("Access-Control-Max-Age", "600")
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			h.Set("Content-Length", "0")
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
