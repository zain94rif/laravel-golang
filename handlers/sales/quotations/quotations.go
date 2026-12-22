package quotations

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

const permView = "sales.quotations.view"
const permManage = "sales.quotations.manage"

type formInput struct {
	Number     string  `json:"number" form:"number" validate:"required,max=100"`
	CustomerID int64   `json:"customer_id" form:"customer_id" validate:"required"`
	Status     string  `json:"status" form:"status" validate:"required,max=50"`
	Total      float64 `json:"total" form:"total"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	items, err := model.Query[models.Quotation]().With("customer").OrderByDesc("id").Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	canManage, _ := auth.Can(r, policies.ManageModule(permManage))
	return inertia.Render("Sales/Quotations/Index", inertia.Props{"items": items, "can": map[string]bool{"manage": canManage}})
}
func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	customers, err := model.Query[models.Customer]().OrderBy("name").Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Sales/Quotations/Create", inertia.Props{"customers": customers})
}
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[formInput]()
	if err != nil {
		return web.Fail(err)
	}
	item := models.Quotation{Number: input.Number, CustomerID: input.CustomerID, Status: input.Status, Total: input.Total}
	if err := model.Create(r.Context(), &item); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("sales.quotations.index").With("status", "Quotation created.")
}
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("quotation")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.Quotation]().With("customer").Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	canManage, _ := auth.Can(r, policies.ManageModule(permManage))
	return inertia.Render("Sales/Quotations/Show", inertia.Props{"item": item, "can": map[string]bool{"manage": canManage}})
}
func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("quotation")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.Quotation]().Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	customers, err := model.Query[models.Customer]().OrderBy("name").Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Sales/Quotations/Edit", inertia.Props{"item": item, "customers": customers})
}
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[formInput]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("quotation")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.Quotation]().Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	item.Number, item.CustomerID, item.Status, item.Total = input.Number, input.CustomerID, input.Status, input.Total
	if err := model.Save(r.Context(), &item); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("sales.quotations.index").With("status", "Quotation updated.")
}
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("quotation")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.Quotation]().Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r.Context(), &item); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("sales.quotations.index").With("status", "Quotation deleted.")
}
