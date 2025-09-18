package something

import (
	"github.com/autopilot3/ap3-helpers-go/http/route"
)

var Router = &route.Router{
	Get: route.RoutingMap{},
	Post: route.RoutingMap{
		"/something/more": handlePostSomethingMore,
	},
	Put:    route.RoutingMap{},
	Delete: route.RoutingMap{},
}
