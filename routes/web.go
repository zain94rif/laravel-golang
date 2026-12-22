package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accfin/journals"
	"app/handlers/admin/reports"
	adminroles "app/handlers/admin/roles"
	"app/handlers/asset/assets"
	authhandler "app/handlers/auth"
	"app/handlers/dashboard"
	hcgaemployees "app/handlers/hcga/employees"
	"app/handlers/hcga/leaverequests"
	"app/handlers/inventory/stockmovements"
	"app/handlers/master/customers"
	"app/handlers/master/items"
	"app/handlers/master/suppliers"
	"app/handlers/modules"
	"app/handlers/procurement/purchaseorders"
	"app/handlers/procurement/purchaserequests"
	"app/handlers/projects/basts"
	"app/handlers/projects/projecttasks"
	"app/handlers/sales/contracts"
	"app/handlers/sales/quotations"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		if auth.Check(r) {
			return web.RedirectRoute("dashboard")
		}
		return web.RedirectRoute("login")
	}).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", authhandler.Create).Name("login")
		route.Post("/login", authhandler.Store).Name("login.store").Middleware(middleware.ThrottlePerMinute(10))
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/logout", authhandler.Destroy).Name("logout")
		route.Get("/modules", modules.Index).Name("modules.index")

		registerResource(route.Prefix("/master/customers").Name("master.customers."), "customer",
			customers.Index, customers.Create, customers.Store, customers.Show, customers.Edit, customers.Update, customers.Destroy)
		registerResource(route.Prefix("/master/suppliers").Name("master.suppliers."), "supplier",
			suppliers.Index, suppliers.Create, suppliers.Store, suppliers.Show, suppliers.Edit, suppliers.Update, suppliers.Destroy)
		registerResource(route.Prefix("/master/items").Name("master.items."), "item",
			items.Index, items.Create, items.Store, items.Show, items.Edit, items.Update, items.Destroy)

		registerResource(route.Prefix("/sales/quotations").Name("sales.quotations."), "quotation",
			quotations.Index, quotations.Create, quotations.Store, quotations.Show, quotations.Edit, quotations.Update, quotations.Destroy)
		registerResource(route.Prefix("/sales/contracts").Name("sales.contracts."), "contract",
			contracts.Index, contracts.Create, contracts.Store, contracts.Show, contracts.Edit, contracts.Update, contracts.Destroy)

		registerResource(route.Prefix("/procurement/purchase-requests").Name("procurement.purchase_requests."), "purchase_request",
			purchaserequests.Index, purchaserequests.Create, purchaserequests.Store, purchaserequests.Show, purchaserequests.Edit, purchaserequests.Update, purchaserequests.Destroy)
		registerResource(route.Prefix("/procurement/purchase-orders").Name("procurement.purchase_orders."), "purchase_order",
			purchaseorders.Index, purchaseorders.Create, purchaseorders.Store, purchaseorders.Show, purchaseorders.Edit, purchaseorders.Update, purchaseorders.Destroy)

		route.Get("/inventory/stock-movements", stockmovements.Index).Name("inventory.stock_movements.index")
		route.Get("/inventory/stock-movements/create", stockmovements.Create).Name("inventory.stock_movements.create")
		route.Post("/inventory/stock-movements", stockmovements.Store).Name("inventory.stock_movements.store")
		route.Get("/inventory/stock-movements/{stock_movement}", stockmovements.Show).Name("inventory.stock_movements.show")

		registerResource(route.Prefix("/asset/assets").Name("asset.assets."), "asset",
			assets.Index, assets.Create, assets.Store, assets.Show, assets.Edit, assets.Update, assets.Destroy)

		registerResource(route.Prefix("/hcga/employees").Name("hcga.employees."), "employee",
			hcgaemployees.Index, hcgaemployees.Create, hcgaemployees.Store, hcgaemployees.Show, hcgaemployees.Edit, hcgaemployees.Update, hcgaemployees.Destroy)
		registerResource(route.Prefix("/hcga/leave-requests").Name("hcga.leave_requests."), "leave_request",
			leaverequests.Index, leaverequests.Create, leaverequests.Store, leaverequests.Show, leaverequests.Edit, leaverequests.Update, leaverequests.Destroy)

		route.Get("/accfin/journals", journals.Index).Name("accfin.journals.index")
		route.Get("/accfin/journals/create", journals.Create).Name("accfin.journals.create")
		route.Post("/accfin/journals", journals.Store).Name("accfin.journals.store")
		route.Get("/accfin/journals/{journal}", journals.Show).Name("accfin.journals.show")

		registerResource(route.Prefix("/projects/tasks").Name("projects.tasks."), "project_task",
			projecttasks.Index, projecttasks.Create, projecttasks.Store, projecttasks.Show, projecttasks.Edit, projecttasks.Update, projecttasks.Destroy)
		registerResource(route.Prefix("/projects/basts").Name("projects.basts."), "bast",
			basts.Index, basts.Create, basts.Store, basts.Show, basts.Edit, basts.Update, basts.Destroy)

		registerResource(route.Prefix("/admin/roles").Name("admin.roles."), "role",
			adminroles.Index, adminroles.Create, adminroles.Store, adminroles.Show, adminroles.Edit, adminroles.Update, adminroles.Destroy)
		route.Get("/admin/reports", reports.Index).Name("admin.reports.index")
		route.Get("/admin/reports/{report}", reports.Show).Name("admin.reports.show")
	})

	if cfg.App.Env == "local" || cfg.App.Env == "testing" {
		route.Get("/dev/login", authhandler.DevLogin).Name("dev.login")
	}

	route.Fallback(func(*web.Request) *web.Response {
		return inertia.Render("Error", inertia.Props{
			"status":  404,
			"message": "The page you are looking for could not be found.",
		}).WithStatus(404)
	})
}

func registerResource(route *routing.Router, param string,
	index, create, store, show, edit, update, destroy web.Handler,
) {
	route.Get("/", index).Name("index")
	route.Get("/create", create).Name("create")
	route.Post("/", store).Name("store")
	route.Get("/{"+param+"}", show).Name("show")
	route.Get("/{"+param+"}/edit", edit).Name("edit")
	route.Put("/{"+param+"}", update).Name("update")
	route.Patch("/{"+param+"}", update)
	route.Delete("/{"+param+"}", destroy).Name("destroy")
}
