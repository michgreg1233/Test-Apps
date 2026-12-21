package auth

import (
	"net/http"
	"strings"
)

// CORS mengizinkan frontend di origin lain (mis. GitHub Pages) memanggil API dengan cookie sesi.
// origins berisi origin persis, misalnya https://michgreg1233.github.io. Daftar kosong berarti tanpa header CORS.
func CORS(next http.Handler, origins []string) http.Handler {
	izin := map[string]bool{}
	for _, o := range origins {
		o = strings.TrimRight(strings.TrimSpace(o), "/")
		if o != "" {
			izin[o] = true
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && izin[origin] {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Add("Vary", "Origin")
			// Preflight: balas langsung tanpa meneruskan ke mux (tidak ada rute OPTIONS).
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				h.Set("Access-Control-Allow-Headers", "Content-Type")
				h.Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
