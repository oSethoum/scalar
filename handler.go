package scalar

import (
	"context"
	"fmt"
	"net/http"
)

// Handler returns an [http.HandlerFunc] that serves the Scalar API reference.
func Handler(options *Options) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		htmlContent, err := apiReferenceHTML(r.Context(), options)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, htmlContent)
	}
}

// HandlerWithContext returns an [http.HandlerFunc] that serves the Scalar API reference
// using the provided context for spec fetching.
func HandlerWithContext(ctx context.Context, options *Options) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		htmlContent, err := apiReferenceHTML(ctx, options)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, htmlContent)
	}
}
