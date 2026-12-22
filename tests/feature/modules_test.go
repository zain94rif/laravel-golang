package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func createModuleUser(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()

	password, err := hash.Make(client.Context(), "password")
	if err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User, func(u *models.User) { u.Password = password })
	role := models.Role{Name: "Admin", Slug: "admin-mod-" + t.Name(), IsSystem: true}
	if err := model.Create(client.Context(), &role); err != nil {
		t.Fatal(err)
	}
	permKeys := []string{
		"dashboard.view",
		"master.customers.view", "master.customers.manage",
		"master.suppliers.view", "master.suppliers.manage",
		"master.items.view", "master.items.manage",
		"sales.quotations.view", "sales.quotations.manage",
		"sales.contracts.view", "sales.contracts.manage",
		"procurement.purchase_requests.view", "procurement.purchase_requests.manage",
		"procurement.purchase_orders.view", "procurement.purchase_orders.manage",
		"inventory.stock_movements.view", "inventory.stock_movements.manage",
		"asset.assets.view", "asset.assets.manage",
		"hcga.employees.view", "hcga.employees.manage",
		"hcga.leave_requests.view", "hcga.leave_requests.manage",
		"accfin.journals.view", "accfin.journals.manage",
		"projects.tasks.view", "projects.tasks.manage",
		"projects.basts.view", "projects.basts.manage",
		"admin.roles.view", "admin.roles.manage",
		"admin.reports.view", "admin.reports.manage",
	}
	for _, key := range permKeys {
		perm := models.Permission{Name: key, Key: key}
		if err := model.Create(client.Context(), &perm); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(client.Context(), "insert into permission_role (role_id, permission_id, created_at, updated_at) values (?, ?, datetime('now'), datetime('now'))", role.ID, perm.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(client.Context(), "insert into role_user (user_id, role_id, created_at, updated_at) values (?, ?, datetime('now'), datetime('now'))", user.ID, role.ID); err != nil {
		t.Fatal(err)
	}
	return user
}

func TestModuleSkeletonRoutesRequireAuthentication(t *testing.T) {
	client := tests.New(t)

	client.Get("/modules").AssertRedirect("/login")
	client.Get("/master/customers").AssertRedirect("/login")
	client.Get("/sales/quotations").AssertRedirect("/login")
}

func TestAuthenticatedUserCanViewModuleSkeletonPages(t *testing.T) {
	client := tests.New(t)
	user := createModuleUser(t, client)

	routes := []struct {
		path      string
		component string
	}{
		{"/modules", "Modules/Index"},
		{"/master/customers", "Master/Customers/Index"},
		{"/master/suppliers", "Master/Suppliers/Index"},
		{"/master/items", "Master/Items/Index"},
		{"/sales/quotations", "Sales/Quotations/Index"},
		{"/sales/contracts", "Sales/Contracts/Index"},
		{"/procurement/purchase-requests", "Procurement/PurchaseRequests/Index"},
		{"/procurement/purchase-orders", "Procurement/PurchaseOrders/Index"},
		{"/inventory/stock-movements", "Inventory/StockMovements/Index"},
		{"/asset/assets", "Asset/Assets/Index"},
		{"/hcga/employees", "HCGA/Employees/Index"},
		{"/hcga/leave-requests", "HCGA/LeaveRequests/Index"},
		{"/accfin/journals", "Accfin/Journals/Index"},
		{"/projects/tasks", "Projects/Tasks/Index"},
		{"/projects/basts", "Projects/Basts/Index"},
		{"/admin/roles", "Admin/Roles/Index"},
		{"/admin/reports", "Admin/Reports/Index"},
	}

	for _, route := range routes {
		client.ActingAs(&user).Get(route.path).
			AssertOK().
			AssertInertia(route.component)
	}
}

func TestMasterCustomerStoreSkeletonRedirects(t *testing.T) {
	client := tests.New(t)
	user := createModuleUser(t, client)

	client.ActingAs(&user).Post("/master/customers", url.Values{
		"code": {"C001"},
		"name": {"Acme"},
	}).AssertRedirect("/master/customers")
}
