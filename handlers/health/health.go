package health

import "go.laravel.com/web"

func Show(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"status": "ok",
		"app":    "ZaaS",
	})
}
