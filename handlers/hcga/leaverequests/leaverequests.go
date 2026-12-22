package leaverequests

import (
	"app/policies"
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

const permView = "hcga.leave_requests.view"
const permManage = "hcga.leave_requests.manage"

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("HCGA/LeaveRequests/Index", inertia.Props{"items": []any{}})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("HCGA/LeaveRequests/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("hcga.leave_requests.index").With("status", "Leave request module skeleton: store not implemented yet.")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("HCGA/LeaveRequests/Show", inertia.Props{"id": r.PathValue("leave_request")})
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("HCGA/LeaveRequests/Edit", inertia.Props{"id": r.PathValue("leave_request")})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("hcga.leave_requests.index").With("status", "Leave request module skeleton: update not implemented yet.")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("hcga.leave_requests.index").With("status", "Leave request module skeleton: delete not implemented yet.")
}
