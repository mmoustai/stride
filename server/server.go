package server

import (
	"context"
	"net/http"
	"strings"

	"github.com/autopilot3/ap3-config-go/version"
	"github.com/autopilot3/ap3-reference-api-go/config"
	"github.com/autopilot3/ap3-reference-api-go/services"

	"github.com/autopilot3/ap3-helpers-go/errorc"
	httphelpers "github.com/autopilot3/ap3-helpers-go/http"
	"github.com/autopilot3/ap3-helpers-go/mongo"
	"github.com/autopilot3/ap3-helpers-go/prom"
)

type server struct {
	config     *config.Config
	services   *services.Services
	webMetrics *prom.WebMetrics
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if httphelpers.HttpProbes(w, r, httphelpers.HttpProbesOptions{
		ReadinessFn: mongo.ReadinessCheck(s.services.MongoClient),
	}) {
		return
	}
	wmObserve := s.webMetrics.Start(r)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Version", version.Version)
	httphelpers.PublicCORS(r, w)
	if r.Method == "OPTIONS" {
		wmObserve(r.Context(), nil)
		return
	}

	// Because in STG we are using api name as part of the path we need to trim it
	httphelpers.TrimAPIPrefix(r.URL)

	var (
		err error
		ctx context.Context
	)

	switch {
	case strings.HasPrefix(r.URL.Path, "/int/"):
		// uses root.InternalContext
		ctx, err = s.InternalHandle(w, r)
	case strings.HasPrefix(r.URL.Path, "/-/"):
		// uses root.NoauthContext
		ctx, err = s.NoauthHandle(w, r)
	default:
		// uses root.Context
		ctx, err = s.PublicHandle(w, r)
	}

	wmObserve(ctx, err)
	if err != nil {
		errorc.WriteJSON(ctx, w, r, err)
	}
}

func FromEnv(ctx context.Context) *server {
	srv := &server{
		config:     config.FromEnv(),
		webMetrics: prom.NewWebMetrics(),
	}
	srv.services = services.New(ctx, srv.config)
	return srv
}
