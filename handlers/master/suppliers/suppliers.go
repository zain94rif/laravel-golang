package suppliers

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

const permView = "master.suppliers.view"
const permManage = "master.suppliers.manage"

type formInput struct {
	Code     string  `json:"code" form:"code" validate:"required,max=50"`
	Name     string  `json:"name" form:"name" validate:"required,max=255"`
	Email    *string `json:"email" form:"email" validate:"omitempty,email,max=255"`
	Phone    *string `json:"phone" form:"phone" validate:"omitempty,max=50"`
	IsActive bool    `json:"is_active" form:"is_active"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	items, err := model.Query[models.Supplier]().OrderByDesc("id").Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	canManage, _ := auth.Can(r, policies.ManageModule(permManage))
	return inertia.Render("Master/Suppliers/Index", inertia.Props{"items": items, "can": map[string]bool{"manage": canManage}})
}
func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Master/Suppliers/Create", inertia.Props{})
}
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[formInput]()
	if err != nil {
		return web.Fail(err)
	}
	item := models.Supplier{Code: input.Code, Name: input.Name, Email: input.Email, Phone: input.Phone, IsActive: input.IsActive}
	if err := model.Create(r.Context(), &item); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("master.suppliers.index").With("status", "Supplier created.")
}
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("supplier")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.Supplier]().Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	canManage, _ := auth.Can(r, policies.ManageModule(permManage))
	return inertia.Render("Master/Suppliers/Show", inertia.Props{"item": item, "can": map[string]bool{"manage": canManage}})
}
func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("supplier")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.Supplier]().Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Master/Suppliers/Edit", inertia.Props{"item": item})
}
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[formInput]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("supplier")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.Supplier]().Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	item.Code, item.Name, item.Email, item.Phone, item.IsActive = input.Code, input.Name, input.Email, input.Phone, input.IsActive
	if err := model.Save(r.Context(), &item); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("master.suppliers.index").With("status", "Supplier updated.")
}
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("supplier")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.Supplier]().Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r.Context(), &item); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("master.suppliers.index").With("status", "Supplier deleted.")
}
