package dashboard

import (
	"github.com/chamois-dev/chamois/internal/middleware"
	"github.com/chamois-dev/chamois/internal/web"
)

type Deps struct {
	AuthMiddleware *middleware.Auth
	Renderer       *web.Renderer
}
