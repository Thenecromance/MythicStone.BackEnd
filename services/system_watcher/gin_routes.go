//go:build gin
// +build gin

package system_watcher

import (
	"MythicStone/models/sys_models"
	"net/http"
)

//// RouterGroups 返回路由组配置
//func (s *Service) Handlers() []sys_models.Handlers {
//	handlers := []sys_models.Handlers{
//		{
//			Method:  "GET",
//			Path:    "/:realm/:name",
//			Handler: s.GetPlayer,
//		},
//		{
//			Method:  "GET",
//			Path:    "/:realm/:name/equipment",
//			Handler: s.GetEquipment,
//		},
//		{
//			Method:  "GET",
//			Path:    "/:realm/:name/static",
//			Handler: s.GetStatics,
//		},
//	}
//
//	return handlers
//}

func (s *Service) Routes() []*sys_models.Route {
	routes := []*sys_models.Route{
		sys_models.NewRoute("/system/status", http.MethodGet, s.getSystemStatus, "auth", "logging"),
	}
	return routes
}
