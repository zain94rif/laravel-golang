package projecttasks

import (
	"app/policies"
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

const permView = "projects.tasks.view"
const permManage = "projects.tasks.manage"

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Projects/Tasks/Index", inertia.Props{"items": []any{}})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Projects/Tasks/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("projects.tasks.index").With("status", "Project task module skeleton: store not implemented yet.")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Projects/Tasks/Show", inertia.Props{"id": r.PathValue("project_task")})
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Projects/Tasks/Edit", inertia.Props{"id": r.PathValue("project_task")})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("projects.tasks.index").With("status", "Project task module skeleton: update not implemented yet.")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("projects.tasks.index").With("status", "Project task module skeleton: delete not implemented yet.")
}
