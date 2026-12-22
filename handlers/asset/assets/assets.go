package assets

import (
	"app/policies"
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

const permView = "asset.assets.view"
const permManage = "asset.assets.manage"

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Asset/Assets/Index", inertia.Props{"items": []any{}})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Asset/Assets/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("asset.assets.index").With("status", "Asset module skeleton: store not implemented yet.")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Asset/Assets/Show", inertia.Props{"id": r.PathValue("asset")})
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Asset/Assets/Edit", inertia.Props{"id": r.PathValue("asset")})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("asset.assets.index").With("status", "Asset module skeleton: update not implemented yet.")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("asset.assets.index").With("status", "Asset module skeleton: delete not implemented yet.")
}
