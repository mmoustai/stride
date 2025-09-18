package root

import (
	"context"
	"errors"
	"net"
	"net/http"

	auth "github.com/autopilot3/ap3-auth-go"
	"github.com/autopilot3/ap3-helpers-go/errorc"
	httphelpers "github.com/autopilot3/ap3-helpers-go/http"
	"github.com/autopilot3/ap3-helpers-go/interceptor"
	"github.com/autopilot3/ap3-reference-api-go/config"
	"github.com/autopilot3/ap3-reference-api-go/services"
	"github.com/autopilot3/ap3-reference-api-go/services/types"
)

// root context
type Context struct {
	Session  *types.Session
	Config   *config.Config
	Services *services.Services
	SourceIP net.IP
}

func GetPublicHandlerCaller(rootCtx *Context, w http.ResponseWriter, r *http.Request) func(interface{}) error {
	return func(f interface{}) error {
		return f.(func(rootCtx *Context, w http.ResponseWriter, r *http.Request) error)(rootCtx, w, r)
	}
}

func GetInternalHandlerCaller(rootCtx *InternalContext, w http.ResponseWriter, r *http.Request) func(interface{}) error {
	return func(f interface{}) error {
		internalHandler, ok := f.(func(rootCtx *InternalContext, w http.ResponseWriter, r *http.Request) error)
		if ok {
			return internalHandler(rootCtx, w, r)
		}
		return (f.(func(*Context, http.ResponseWriter, *http.Request) error))(&rootCtx.Context, w, r)
	}
}

func GetNoauthHandlerCaller(rootCtx *NoauthContext, w http.ResponseWriter, r *http.Request) func(interface{}) error {
	return func(f interface{}) error {
		noauthHandler, ok := f.(func(rootCtx *NoauthContext, w http.ResponseWriter, r *http.Request) error)
		if ok {
			return noauthHandler(rootCtx, w, r)
		}
		return errors.New("attempted to call noauth handler with a wrong Context")
	}
}

func CreateContext(w http.ResponseWriter, r *http.Request,
	cfg *config.Config, services *services.Services) (*Context, context.Context, error) {
	ctx := r.Context()
	rootCtx := &Context{
		Config:   cfg,
		Services: services,
	}
	if ip, err := httphelpers.ClientIPFromRequest(r); err != nil {
		return nil, ctx, err
	} else {
		rootCtx.SourceIP = ip
	}

	// Public call
	session, err := services.Auth.FromRequest(ctx, r, auth.APITokenRenewFrequency)
	if err != nil {
		return nil, ctx, err
	}

	rootCtx.Session = &types.Session{
		Session: *session,
	}

	// Set details into context
	ctx = interceptor.SetClientIp(ctx, rootCtx.SourceIP.String())
	ctx = interceptor.SetInstanceID(ctx, rootCtx.Session.InstanceID)
	if rootCtx.Session.DebugID != "" {
		ctx = interceptor.SetDebugID(ctx, rootCtx.Session.DebugID)
	}
	ctx = interceptor.SetRequestID(ctx, httphelpers.GetRequestID(r))
	return rootCtx, ctx, nil
}

// root internal context
type InternalContext struct {
	Context
	HostID string
}

// returns http-error
func CreateInternalContext(w http.ResponseWriter, r *http.Request,
	cfg *config.Config, services *services.Services) (*InternalContext, context.Context, error) {

	ctx := r.Context()
	ad, err := services.InternalAuth.Validate(ctx, r, cfg.AdminSecret)
	if err != nil {
		return nil, ctx, err
	}
	rootCtx := &InternalContext{
		Context: Context{
			Config:   cfg,
			Services: services,
			Session: &types.Session{
				Session: auth.Session{
					IsInternal: true,
					Claims: auth.Claims{
						InstanceID: ad.InstanceID,
					},
				},
			},
		},
		HostID: ad.UserID,
	}
	if ip, err := httphelpers.ClientIPFromRequest(r); err != nil {
		return nil, ctx, errorc.NewHTTPError(ctx, http.StatusUnauthorized, err)
	} else {
		rootCtx.SourceIP = ip
	}
	// Set details into context
	ctx = interceptor.SetClientIp(ctx, rootCtx.SourceIP.String())
	ctx = interceptor.SetInstanceID(ctx, rootCtx.Session.InstanceID)
	ctx = interceptor.SetHostID(ctx, rootCtx.HostID)
	if cfg.DebugID != "" {
		ctx = interceptor.SetDebugID(ctx, cfg.DebugID)
	}
	ctx = interceptor.SetRequestID(ctx, httphelpers.GetRequestID(r))
	return rootCtx, ctx, nil
}

type NoauthContext struct {
	Config   *config.Config
	Services *services.Services
	SourceIP net.IP
}

func CreateNoauthContext(w http.ResponseWriter, r *http.Request, config *config.Config, services *services.Services) (*NoauthContext, context.Context, error) {
	ctx := r.Context()
	rootCtx := &NoauthContext{
		Config:   config,
		Services: services,
	}

	if ip, err := httphelpers.ClientIPFromRequest(r); err != nil {
		return nil, ctx, err
	} else {
		rootCtx.SourceIP = ip
	}
	ctx = interceptor.SetClientIp(ctx, rootCtx.SourceIP.String())
	ctx = interceptor.SetRequestID(ctx, httphelpers.GetRequestID(r))
	return rootCtx, ctx, nil
}
