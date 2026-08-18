package api

import (
	"context"
	"net/http"
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/app"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/config"
)

type Server struct {
	config  config.Config
	service *app.Service
	mux     *http.ServeMux
	server  *http.Server
}

func NewServer(cfg config.Config, service *app.Service) *Server {
	s := &Server{
		config:  cfg,
		service: service,
		mux:     http.NewServeMux(),
	}
	s.routes()
	s.server = &http.Server{
		Addr:         cfg.Listen,
		Handler:      withRequestID(withLogging(s.mux)),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}
	return s
}

func (s *Server) ListenAndServe() error {
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	if ctx == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
	}
	return s.server.Shutdown(ctx)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", s.health)
	s.mux.HandleFunc("GET /api/shipments", s.listShipments)
	s.mux.HandleFunc("POST /api/shipments", s.createShipment)
	s.mux.HandleFunc("GET /api/shipments/{id}", s.getShipment)
	s.mux.HandleFunc("POST /api/shipments/{id}/scan", s.scanPackage)
	s.mux.HandleFunc("POST /api/shipments/{id}/dispatch", s.dispatchShipment)
	s.mux.HandleFunc("POST /api/shipments/{id}/exception", s.markException)
	s.mux.HandleFunc("GET /api/shipments/{id}/events", s.events)
	s.mux.HandleFunc("GET /api/shipments/{id}/audits", s.audits)
	s.mux.HandleFunc("GET /api/dashboard", s.dashboard)
	s.mux.HandleFunc("GET /api/metrics", s.metrics)
	s.mux.HandleFunc("POST /api/import/events", s.importEvents)
	s.mux.Handle("/", fileServer(s.config.FrontendDist))
}
