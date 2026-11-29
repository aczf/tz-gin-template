package controller

import "template/service"

// Controller 聚合各业务模块控制器；新增模块时在此嵌入并在 New 中注入 srv。
type Controller struct {
	Hello
}

// New 创建聚合 Controller 并显式注入 Service 依赖。
func New(srv *service.Service) *Controller {
	return &Controller{
		Hello: Hello{srv: srv},
	}
}
