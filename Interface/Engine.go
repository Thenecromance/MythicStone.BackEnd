package Interface

import "MythicStone/models/sys_models"

type Engine interface {
	RegisterMiddleWares(middlewares ...*sys_models.MiddleWare) error
	RegisterRoutes(routes ...*sys_models.Route) error
	RegisterRouteToGroup(targetPath string, route ...*sys_models.Route) error

	Run() error

	// ------ Getters for Managers ------

	GetMiddleWareManager() MiddleWareManager
	GetRouteManager() RouteManager
}

type MiddleWareManager interface {
	Get(name string) (*sys_models.MiddleWare, error)
	Register(middlewares ...*sys_models.MiddleWare) error
	List() []*sys_models.MiddleWare
}

type RouteManager interface {
	Get(name string) (*sys_models.Route, error)
	Register(routes ...*sys_models.Route) error
}
