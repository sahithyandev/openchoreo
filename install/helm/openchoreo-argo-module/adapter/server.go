// Copyright 2026 The OpenChoreo Authors
// SPDX-License-Identifier: Apache-2.0

// Package main provides the HTTP surface for the Argo workflow engine module.
package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

const apiPrefix = "/api/v1alpha1"

// Server serves the workflow engine adapter API.
type Server struct {
	logger       *slog.Logger
	capabilities []string
}

// NewServer creates an adapter HTTP server. Capabilities should only include
// operations implemented by this adapter.
func NewServer(logger *slog.Logger, capabilities []string) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{logger: logger, capabilities: capabilities}
}

// Handler returns the HTTP routes defined by the workflow engine proposal.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET "+apiPrefix+"/capabilities", s.capabilitiesHandler)
	mux.HandleFunc("POST "+apiPrefix+"/workflow-runs/validate", s.notImplemented)
	mux.HandleFunc("POST "+apiPrefix+"/workflow-runs", s.notImplemented)
	mux.HandleFunc("GET "+apiPrefix+"/workflow-runs/{runRef}", s.notImplemented)
	mux.HandleFunc("POST "+apiPrefix+"/workflow-runs/{runRef}/logs/query", s.notImplemented)
	mux.HandleFunc("POST "+apiPrefix+"/workflow-runs/{runRef}/events/query", s.notImplemented)
	mux.HandleFunc("POST "+apiPrefix+"/workflow-runs/{runRef}/cancel", s.notImplemented)
	mux.HandleFunc("DELETE "+apiPrefix+"/workflow-runs/{runRef}", s.notImplemented)
	return mux
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) capabilitiesHandler(w http.ResponseWriter, _ *http.Request) {
	capabilities := append([]string(nil), s.capabilities...)
	if capabilities == nil {
		capabilities = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"apiVersion":   "v1alpha1",
		"capabilities": capabilities,
	})
}

func (s *Server) notImplemented(w http.ResponseWriter, r *http.Request) {
	operation := strings.TrimPrefix(r.URL.Path, apiPrefix)
	s.logger.Debug("Workflow engine operation is not implemented", "method", r.Method, "path", operation)
	writeJSON(w, http.StatusNotImplemented, map[string]string{
		"error":   "not_implemented",
		"message": "This workflow engine operation is not implemented yet",
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		return
	}
}

// NewHTTPServer applies the standard timeouts used by OpenChoreo HTTP services.
func NewHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
