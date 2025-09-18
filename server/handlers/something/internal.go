package something

import (
	"github.com/autopilot3/ap3-helpers-go/http/route"
)

var InternalRouter = &route.Router{
	Get: route.RoutingMap{
		"/int/something/": handleGetSomething,
	},
	Post: route.RoutingMap{
		"/int/something/":     handlePostSomething,
		"/int/something/more": handlePostSomethingMore,
	},
	Put:    route.RoutingMap{},
	Delete: route.RoutingMap{},
}
