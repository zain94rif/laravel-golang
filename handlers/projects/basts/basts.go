package basts

import (
	"app/policies"
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

const permView = "projects.basts.view"
const permManage = "projects.basts.manage"

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Projects/Basts/Index", inertia.Props{"items": []any{}})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Projects/Basts/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("projects.basts.index").With("status", "BAST module skeleton: store not implemented yet.")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Projects/Basts/Show", inertia.Props{"id": r.PathValue("bast")})
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Projects/Basts/Edit", inertia.Props{"id": r.PathValue("bast")})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("projects.basts.index").With("status", "BAST module skeleton: update not implemented yet.")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("projects.basts.index").With("status", "BAST module skeleton: delete not implemented yet.")
}
