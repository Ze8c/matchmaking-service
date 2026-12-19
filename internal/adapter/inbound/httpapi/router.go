package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

type HttpHandler interface {
	Path() string
	Handle(w http.ResponseWriter, r *http.Request) // <- http.HandlerFunc
}

type HttpRouter interface {
	SetHandler(handler HttpHandler)
	NewUse(middlewares ...MW)
	AddUse(middlewares ...MW)
	Shutdown(ctx context.Context) error
}

type MW func(http.HandlerFunc) http.HandlerFunc

type httpRouter struct {
	server *http.Server
	mux    *http.ServeMux
	mws    []MW
}

// StartHttpRouter creates a mux, starts the server in a goroutine, and returns an HttpRouter.
// An error is returned synchronously if the port could not be acquired.
func StartHttpRouter(port string) (HttpRouter, error) {
	mux := http.NewServeMux()

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second, // осторожно с WS — см. примечание ниже
		IdleTimeout:       0,
	}

	// We listen on the port synchronously — if it’s occupied, we return an error to `main`.
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "tcp", server.Addr)
	if err != nil {
		return nil, fmt.Errorf("listen %s: %w", server.Addr, err)
	}

	router := &httpRouter{server: server, mux: mux, mws: make([]MW, 0, 1)}

	go func() {
		slog.Info("Server listening on", "port", ln.Addr())
		if err := server.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			// we allow it to finish normally
			slog.Error("HTTP server stopped unexpectedly", "err", err)
		}
	}()

	return router, nil
}

func (r *httpRouter) SetHandler(handler HttpHandler) {
	mws := r.mws
	handle := handler.Handle

	for i := len(mws) - 1; i >= 0; i-- {
		handle = mws[i](handle)
	}

	r.mux.HandleFunc(handler.Path(), handle)
}

func (r *httpRouter) NewUse(middlewares ...MW) {
	r.mws = middlewares
}

func (r *httpRouter) AddUse(middlewares ...MW) {
	r.mws = append(r.mws, middlewares...)
}

func (r *httpRouter) Shutdown(ctx context.Context) error { return r.server.Shutdown(ctx) }
