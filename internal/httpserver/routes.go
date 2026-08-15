package httpserver

import "net/http"

func newRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", handlePage)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir()))))
	mux.HandleFunc("POST /api/render", handleRenderStub)
	mux.HandleFunc("/", handleNotFound)

	return loggingMiddleware(mux)
}
