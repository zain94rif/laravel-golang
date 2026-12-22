package customers

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

const permView = "master.customers.view"
const permManage = "master.customers.manage"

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
	items, err := model.Query[models.Customer]().OrderByDesc("id").Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	canManage, _ := auth.Can(r, policies.ManageModule(permManage))
	return inertia.Render("Master/Customers/Index", inertia.Props{"items": items, "can": map[string]bool{"manage": canManage}})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Master/Customers/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[formInput]()
	if err != nil {
		return web.Fail(err)
	}
	customer := models.Customer{Code: input.Code, Name: input.Name, Email: input.Email, Phone: input.Phone, IsActive: input.IsActive}
	if err := model.Create(r.Context(), &customer); err != nil {
		return web.Fail(err)
	}
	actorID := models.CurrentUser(r.Context()).ID
	_ = services.From(r.Context()).WriteAudit(r.Context(), services.AuditEvent{
		ActorID: &actorID, Action: "create", Entity: "master.customer", EntityID: &customer.ID,
		Properties: map[string]any{"code": customer.Code, "name": customer.Name},
		RequestID:  r.ID(), IP: r.IP(),
	})
	return web.RedirectRoute("master.customers.index").With("status", "Customer created.")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("customer")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.Customer]().Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	canManage, _ := auth.Can(r, policies.ManageModule(permManage))
	return inertia.Render("Master/Customers/Show", inertia.Props{"item": item, "can": map[string]bool{"manage": canManage}})
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("customer")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.Customer]().Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Master/Customers/Edit", inertia.Props{"item": item})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[formInput]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("customer")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.Customer]().Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	before := map[string]any{"code": item.Code, "name": item.Name}
	item.Code, item.Name, item.Email, item.Phone, item.IsActive = input.Code, input.Name, input.Email, input.Phone, input.IsActive
	if err := model.Save(r.Context(), &item); err != nil {
		return web.Fail(err)
	}
	actorID := models.CurrentUser(r.Context()).ID
	_ = services.From(r.Context()).WriteAudit(r.Context(), services.AuditEvent{
		ActorID: &actorID, Action: "update", Entity: "master.customer", EntityID: &item.ID,
		Properties: map[string]any{"before": before, "after": map[string]any{"code": item.Code, "name": item.Name}},
		RequestID:  r.ID(), IP: r.IP(),
	})
	return web.RedirectRoute("master.customers.index").With("status", "Customer updated.")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("customer")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.Customer]().Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r.Context(), &item); err != nil {
		return web.Fail(err)
	}
	actorID := models.CurrentUser(r.Context()).ID
	_ = services.From(r.Context()).WriteAudit(r.Context(), services.AuditEvent{
		ActorID: &actorID, Action: "delete", Entity: "master.customer", EntityID: &item.ID,
		Properties: map[string]any{"code": item.Code, "name": item.Name},
		RequestID:  r.ID(), IP: r.IP(),
	})
	return web.RedirectRoute("master.customers.index").With("status", "Customer deleted.")
}
