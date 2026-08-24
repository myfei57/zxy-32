package console

import (
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

// pathParam extracts a route parameter written by chi into the context.
func pathParam(r *http.Request, key string) string {
	return chi.URLParam(r, key)
}

// esc escapes a value for HTML output.
func esc(v any) string {
	return html.EscapeString(strings.TrimSpace(fmt.Sprint(v)))
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

func ftoa(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}
