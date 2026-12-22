package modules

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	return inertia.Render("Modules/Index", inertia.Props{
		"modules": []map[string]any{
			{"key": "master", "name": "Master Data", "status": "skeleton", "description": "Customers, suppliers, items, and other master entities."},
			{"key": "sales", "name": "Sales", "status": "skeleton", "description": "Quotations and contracts."},
			{"key": "procurement", "name": "Procurement", "status": "skeleton", "description": "Purchase requests and purchase orders."},
			{"key": "inventory", "name": "Inventory", "status": "skeleton", "description": "Stock movements and warehouse operations."},
			{"key": "asset", "name": "Asset", "status": "skeleton", "description": "Asset register and lifecycle."},
			{"key": "hcga", "name": "HCGA", "status": "skeleton", "description": "Employees and leave requests."},
			{"key": "accfin", "name": "Accfin", "status": "skeleton", "description": "Journals and accounting operations."},
			{"key": "projects", "name": "Project", "status": "skeleton", "description": "Project tasks and BAST."},
			{"key": "admin", "name": "Admin & Reporting", "status": "skeleton", "description": "Roles and reports."},
		},
	})
}
