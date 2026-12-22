package seeders

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	adminRole, err := ensureRole(ctx, "Administrator", "admin", true)
	if err != nil {
		return err
	}

	dashboardPermission, err := ensurePermission(ctx, "View dashboard", "dashboard.view")
	if err != nil {
		return err
	}

	if err := ensureRolePermission(ctx, adminRole.ID, dashboardPermission.ID); err != nil {
		return err
	}

	permKeys := []string{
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
		perm, err := ensurePermission(ctx, key, key)
		if err != nil {
			return err
		}
		if err := ensureRolePermission(ctx, adminRole.ID, perm.ID); err != nil {
			return err
		}
	}

	password, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}

	users := []struct {
		name  string
		email string
	}{
		{name: "Test User", email: "test@example.com"},
		{name: "ZaaS Admin", email: "admin@zaas.local"},
	}

	for _, seed := range users {
		user, err := ensureUser(ctx, seed.name, seed.email, password)
		if err != nil {
			return err
		}
		if err := ensureUserRole(ctx, user.ID, adminRole.ID); err != nil {
			return err
		}
	}

	if err := seedModuleData(ctx); err != nil {
		return err
	}

	return nil
}

func ensureRole(ctx context.Context, name, slug string, isSystem bool) (*models.Role, error) {
	role, err := model.Query[models.Role]().WhereEq("slug", slug).First(ctx)
	if err == nil {
		return &role, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	created := models.Role{Name: name, Slug: slug, IsSystem: isSystem}
	if err := model.Create(ctx, &created); err != nil {
		return nil, err
	}
	return &created, nil
}

func ensurePermission(ctx context.Context, name, key string) (*models.Permission, error) {
	permission, err := model.Query[models.Permission]().WhereEq("key", key).First(ctx)
	if err == nil {
		return &permission, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	created := models.Permission{Name: name, Key: key}
	if err := model.Create(ctx, &created); err != nil {
		return nil, err
	}
	return &created, nil
}

func ensureUser(ctx context.Context, name, email, password string) (*models.User, error) {
	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err == nil {
		return &user, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	created := models.User{Name: name, Email: email, Password: password}
	if err := model.Create(ctx, &created); err != nil {
		return nil, err
	}
	return &created, nil
}

func ensureUserRole(ctx context.Context, userID, roleID int64) error {
	exists, err := model.Query[models.Role]().
		WhereEq("id", roleID).
		WhereHas("users", func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereEq("id", userID)
		}).
		Exists(ctx)
	if err != nil || exists {
		return err
	}

	_, err = db.Exec(ctx, "insert into role_user (user_id, role_id, created_at, updated_at) values (?, ?, datetime('now'), datetime('now'))", userID, roleID)
	return err
}

func ensureRolePermission(ctx context.Context, roleID, permissionID int64) error {
	exists, err := model.Query[models.Permission]().
		WhereEq("id", permissionID).
		WhereHas("roles", func(q *model.Builder[models.Role]) *model.Builder[models.Role] {
			return q.WhereEq("id", roleID)
		}).
		Exists(ctx)
	if err != nil || exists {
		return err
	}

	_, err = db.Exec(ctx, "insert into permission_role (role_id, permission_id, created_at, updated_at) values (?, ?, datetime('now'), datetime('now'))", roleID, permissionID)
	return err
}
func seedModuleData(ctx context.Context) error {
	if err := ensureCustomer(ctx, "CUS-001", "PT Contoh Sejahtera", "ops@contoh.test", "021-555-0001"); err != nil {
		return err
	}
	if err := ensureCustomer(ctx, "CUS-002", "CV Maju Bersama", "halo@maju.test", "021-555-0002"); err != nil {
		return err
	}
	if err := ensureSupplier(ctx, "SUP-001", "PT Sumber Makmur", "sales@sumber.test", "021-777-0001"); err != nil {
		return err
	}
	if err := ensureSupplier(ctx, "SUP-002", "PT Baja Utama", "sales@baja.test", "021-777-0002"); err != nil {
		return err
	}
	if err := ensureItem(ctx, "ITM-001", "Kertas A4", "rim"); err != nil {
		return err
	}
	if err := ensureItem(ctx, "ITM-002", "Tinta Printer", "pcs"); err != nil {
		return err
	}

	customer, err := model.Query[models.Customer]().WhereEq("code", "CUS-001").First(ctx)
	if err != nil {
		return err
	}
	supplier, err := model.Query[models.Supplier]().WhereEq("code", "SUP-001").First(ctx)
	if err != nil {
		return err
	}
	item, err := model.Query[models.Item]().WhereEq("code", "ITM-001").First(ctx)
	if err != nil {
		return err
	}
	admin, err := model.Query[models.User]().WhereEq("email", "admin@zaas.local").First(ctx)
	if err != nil {
		return err
	}

	if err := ensureQuotation(ctx, "QT-2026-001", customer.ID, "draft", 1500000); err != nil {
		return err
	}
	quotation, err := model.Query[models.Quotation]().WhereEq("number", "QT-2026-001").First(ctx)
	if err != nil {
		return err
	}
	qid := quotation.ID
	if err := ensureContract(ctx, "CTR-2026-001", &qid, customer.ID, "active", 1500000); err != nil {
		return err
	}

	if err := ensurePurchaseRequest(ctx, "PR-2026-001", &admin.ID, "approved", "Kebutuhan alat kantor"); err != nil {
		return err
	}
	pr, err := model.Query[models.PurchaseRequest]().WhereEq("number", "PR-2026-001").First(ctx)
	if err != nil {
		return err
	}
	prid := pr.ID
	if err := ensurePurchaseOrder(ctx, "PO-2026-001", supplier.ID, &prid, "issued", 2500000); err != nil {
		return err
	}

	if err := ensureStockMovement(ctx, "SM-2026-001", item.ID, "Main", "in", 100, "Initial stock"); err != nil {
		return err
	}
	if err := ensureStockMovement(ctx, "SM-2026-002", item.ID, "Main", "out", 5, "Office usage"); err != nil {
		return err
	}

	if err := ensureAsset(ctx, "AST-001", "Laptop Admin", "Laptop", "available"); err != nil {
		return err
	}
	if err := ensureAsset(ctx, "AST-002", "Printer Kantor", "Printer", "assigned"); err != nil {
		return err
	}

	if err := ensureEmployee(ctx, "EMP-001", "Budi Santoso", "budi@zaas.local", "Staff", "active"); err != nil {
		return err
	}
	if err := ensureEmployee(ctx, "EMP-002", "Siti Aminah", "siti@zaas.local", "Staff", "active"); err != nil {
		return err
	}
	emp, err := model.Query[models.Employee]().WhereEq("code", "EMP-001").First(ctx)
	if err != nil {
		return err
	}
	if err := ensureLeaveRequest(ctx, "LR-2026-001", emp.ID, "annual", "2026-12-20", "2026-12-21", "pending", "Cuti akhir tahun"); err != nil {
		return err
	}

	if err := ensureJournal(ctx, "JRN-2026-001", "2026-12", "Saldo awal", "posted"); err != nil {
		return err
	}

	if err := ensureProjectTask(ctx, "PRJ-001", "Setup modul master", "in_progress", 30); err != nil {
		return err
	}
	if err := ensureBast(ctx, "BAST-2026-001", "PRJ-001", "draft"); err != nil {
		return err
	}
	return nil
}

func ensureCustomer(ctx context.Context, code, name, email, phone string) error {
	_, err := model.Query[models.Customer]().WhereEq("code", code).First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}
	return model.Create(ctx, &models.Customer{Code: code, Name: name, Email: &email, Phone: &phone, IsActive: true})
}
func ensureSupplier(ctx context.Context, code, name, email, phone string) error {
	_, err := model.Query[models.Supplier]().WhereEq("code", code).First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}
	return model.Create(ctx, &models.Supplier{Code: code, Name: name, Email: &email, Phone: &phone, IsActive: true})
}
func ensureItem(ctx context.Context, code, name, unit string) error {
	_, err := model.Query[models.Item]().WhereEq("code", code).First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}
	return model.Create(ctx, &models.Item{Code: code, Name: name, Unit: &unit, IsActive: true})
}
func ensureQuotation(ctx context.Context, number string, customerID int64, status string, total float64) error {
	_, err := model.Query[models.Quotation]().WhereEq("number", number).First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}
	now := time.Now()
	return model.Create(ctx, &models.Quotation{Number: number, CustomerID: customerID, Status: status, Total: total, IssuedAt: &now})
}
func ensureContract(ctx context.Context, number string, quotationID *int64, customerID int64, status string, total float64) error {
	_, err := model.Query[models.Contract]().WhereEq("number", number).First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}
	now := time.Now()
	return model.Create(ctx, &models.Contract{Number: number, QuotationID: quotationID, CustomerID: customerID, Status: status, Total: total, SignedAt: &now})
}
func ensurePurchaseRequest(ctx context.Context, number string, requesterID *int64, status, notes string) error {
	_, err := model.Query[models.PurchaseRequest]().WhereEq("number", number).First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}
	return model.Create(ctx, &models.PurchaseRequest{Number: number, RequesterID: requesterID, Status: status, Notes: &notes})
}
func ensurePurchaseOrder(ctx context.Context, number string, supplierID int64, prID *int64, status string, total float64) error {
	_, err := model.Query[models.PurchaseOrder]().WhereEq("number", number).First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}
	return model.Create(ctx, &models.PurchaseOrder{Number: number, SupplierID: supplierID, PurchaseRequestID: prID, Status: status, Total: total})
}
func ensureStockMovement(ctx context.Context, number string, itemID int64, warehouse, movement string, qty float64, ref string) error {
	_, err := model.Query[models.StockMovement]().WhereEq("number", number).First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}
	now := time.Now()
	return model.Create(ctx, &models.StockMovement{Number: number, ItemID: itemID, Warehouse: warehouse, Movement: movement, Quantity: qty, Reference: &ref, PostedAt: &now})
}
func ensureAsset(ctx context.Context, code, name, category, status string) error {
	_, err := model.Query[models.Asset]().WhereEq("code", code).First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}
	return model.Create(ctx, &models.Asset{Code: code, Name: name, Category: &category, Status: status})
}
func ensureEmployee(ctx context.Context, code, name, email, title, status string) error {
	_, err := model.Query[models.Employee]().WhereEq("code", code).First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}
	return model.Create(ctx, &models.Employee{Code: code, Name: name, Email: &email, Title: &title, Status: status})
}
func ensureLeaveRequest(ctx context.Context, number string, employeeID int64, leaveType, start, end, status, reason string) error {
	_, err := model.Query[models.LeaveRequest]().WhereEq("number", number).First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}
	startAt, err := time.Parse("2006-01-02", start)
	if err != nil {
		return err
	}
	endAt, err := time.Parse("2006-01-02", end)
	if err != nil {
		return err
	}
	return model.Create(ctx, &models.LeaveRequest{Number: number, EmployeeID: employeeID, Type: leaveType, StartDate: &startAt, EndDate: &endAt, Status: status, Reason: &reason})
}
func ensureJournal(ctx context.Context, number, period, desc, status string) error {
	_, err := model.Query[models.Journal]().WhereEq("number", number).First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}
	now := time.Now()
	return model.Create(ctx, &models.Journal{Number: number, Period: period, Description: &desc, Status: status, PostedAt: &now})
}
func ensureProjectTask(ctx context.Context, project, name, status string, weight float64) error {
	exists, err := model.Query[models.ProjectTask]().WhereEq("project", project).WhereEq("name", name).Exists(ctx)
	if err != nil || exists {
		return err
	}
	return model.Create(ctx, &models.ProjectTask{Project: project, Name: name, Status: status, Weight: weight})
}
func ensureBast(ctx context.Context, number, project, status string) error {
	_, err := model.Query[models.Bast]().WhereEq("number", number).First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}
	return model.Create(ctx, &models.Bast{Number: number, Project: project, Status: status})
}
