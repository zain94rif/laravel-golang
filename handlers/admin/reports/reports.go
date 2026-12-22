package reports

import (
	"app/policies"
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

const permView = "admin.reports.view"
const permManage = "admin.reports.manage"

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Reports/Index", inertia.Props{
		"reports": []any{},
	})
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Reports/Show", inertia.Props{
		"key": r.PathValue("report"),
	})
}
