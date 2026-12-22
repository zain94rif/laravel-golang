package items

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

const permView = "master.items.view"
const permManage = "master.items.manage"

type formInput struct {
	Code     string  `json:"code" form:"code" validate:"required,max=50"`
	Name     string  `json:"name" form:"name" validate:"required,max=255"`
	Unit     *string `json:"unit" form:"unit" validate:"omitempty,max=50"`
	IsActive bool    `json:"is_active" form:"is_active"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	items, err := model.Query[models.Item]().OrderByDesc("id").Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	canManage, _ := auth.Can(r, policies.ManageModule(permManage))
	return inertia.Render("Master/Items/Index", inertia.Props{"items": items, "can": map[string]bool{"manage": canManage}})
}
func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Master/Items/Create", inertia.Props{})
}
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[formInput]()
	if err != nil {
		return web.Fail(err)
	}
	item := models.Item{Code: input.Code, Name: input.Name, Unit: input.Unit, IsActive: input.IsActive}
	if err := model.Create(r.Context(), &item); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("master.items.index").With("status", "Item created.")
}
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("item")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.Item]().Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	canManage, _ := auth.Can(r, policies.ManageModule(permManage))
	return inertia.Render("Master/Items/Show", inertia.Props{"item": item, "can": map[string]bool{"manage": canManage}})
}
func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("item")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.Item]().Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Master/Items/Edit", inertia.Props{"item": item})
}
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[formInput]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("item")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.Item]().Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	item.Code, item.Name, item.Unit, item.IsActive = input.Code, input.Name, input.Unit, input.IsActive
	if err := model.Save(r.Context(), &item); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("master.items.index").With("status", "Item updated.")
}
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("item")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.Item]().Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r.Context(), &item); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("master.items.index").With("status", "Item deleted.")
}
