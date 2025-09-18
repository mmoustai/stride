package something

import (
	"github.com/autopilot3/ap3-helpers-go/http/route"
)

var NoauthRouter = &route.Router{
	Get: route.RoutingMap{
		"/-/something/callback": handleSomethingCallback,
	},
	Post: route.RoutingMap{
		"/-/something/callback": handleSomethingCallback,
	},
	Put:    route.RoutingMap{},
	Delete: route.RoutingMap{},
}
