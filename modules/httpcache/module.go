package httpcache

import (
	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
	"go.uber.org/zap"
	"net/http"
)

var logPlugin LogPlugin

func init() {
	caddy.RegisterModule(&Cache{})
	httpcaddyfile.RegisterHandlerDirective("http_cache", parseCaddyfile)
}

var _ caddy.Module = (*Cache)(nil)

type Cache struct {
	logger *zap.Logger
}

func (Cache) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "http.handlers.http_cache",
		New: func() caddy.Module { return new(Cache) },
	}
}

func (m *Cache) Provision(ctx caddy.Context) error {
	m.logger = ctx.Logger(m)
	m.logger.Info("cache provisioning")
	//logPlugin, _ = NewLogPlugin()
	return nil
}

func (m Cache) ServeHTTP(w http.ResponseWriter, r *http.Request, next caddyhttp.Handler) error {
	// Пример: просто логируем и пропускаем дальше
	m.logger.Info("HTTP cache middleware triggered", zap.String("uri", r.RequestURI))

	// Реализуй свою кэш-логику здесь: lookup, store, validation, etc.

	return next.ServeHTTP(w, r)
}

func (m *Cache) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	return nil
}

func parseCaddyfile(h httpcaddyfile.Helper) (caddyhttp.MiddlewareHandler, error) {
	var m Cache
	err := m.UnmarshalCaddyfile(h.Dispenser)
	if err != nil {
		return nil, err
	}
	return &m, nil
}
