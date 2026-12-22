package stockmovements

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

const permView = "inventory.stock_movements.view"
const permManage = "inventory.stock_movements.manage"

type formInput struct {
	Number    string  `json:"number" form:"number" validate:"required,max=100"`
	ItemID    int64   `json:"item_id" form:"item_id" validate:"required"`
	Warehouse string  `json:"warehouse" form:"warehouse" validate:"required,max=100"`
	Movement  string  `json:"movement" form:"movement" validate:"required,max=20"`
	Quantity  float64 `json:"quantity" form:"quantity" validate:"required"`
	Reference *string `json:"reference" form:"reference" validate:"omitempty,max=255"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	items, err := model.Query[models.StockMovement]().With("item").OrderByDesc("id").Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	canManage, _ := auth.Can(r, policies.ManageModule(permManage))
	return inertia.Render("Inventory/StockMovements/Index", inertia.Props{"items": items, "can": map[string]bool{"manage": canManage}})
}
func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	items, err := model.Query[models.Item]().OrderBy("name").Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Inventory/StockMovements/Create", inertia.Props{"items": items})
}
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModule(permManage)); err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[formInput]()
	if err != nil {
		return web.Fail(err)
	}
	item := models.StockMovement{Number: input.Number, ItemID: input.ItemID, Warehouse: input.Warehouse, Movement: input.Movement, Quantity: input.Quantity, Reference: input.Reference}
	if err := model.Create(r.Context(), &item); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("inventory.stock_movements.index").With("status", "Stock movement created.")
}
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewModule(permView)); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("stock_movement")
	if err != nil {
		return web.Fail(err)
	}
	item, err := model.Query[models.StockMovement]().With("item").Find(r.Context(), id)
	if err != nil {
		return web.Fail(err)
	}
	canManage, _ := auth.Can(r, policies.ManageModule(permManage))
	return inertia.Render("Inventory/StockMovements/Show", inertia.Props{"item": item, "can": map[string]bool{"manage": canManage}})
}
