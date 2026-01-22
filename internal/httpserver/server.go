package httpserver

import (
	"context"
	"go.uber.org/zap"
	"net"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Server struct {
	addr   string
	logger *zap.Logger
	srv    *http.Server
}

func NewServer(addr string, logger *zap.Logger) *Server {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("ok"))
	})
	s := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	return &Server{
		addr:   addr,
		logger: logger,
		srv:    s,
	}
}

func (s *Server) Run() error {
	s.logger.Sugar().Infof("starting http server on %s", s.addr)
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	return s.srv.Serve(ln)
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Sugar().Info("shutting down http server")
	return s.srv.Shutdown(ctx)
}
