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

func createDashboardUser(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()

	password, err := hash.Make(client.Context(), "password")
	if err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User, func(u *models.User) {
		u.Password = password
	})

	permission := models.Permission{Name: "View dashboard", Key: "dashboard.view"}
	if err := model.Create(client.Context(), &permission); err != nil {
		t.Fatal(err)
	}
	role := models.Role{Name: "Admin", Slug: "admin-" + t.Name(), IsSystem: true}
	if err := model.Create(client.Context(), &role); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "insert into permission_role (role_id, permission_id, created_at, updated_at) values (?, ?, datetime('now'), datetime('now'))", role.ID, permission.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "insert into role_user (user_id, role_id, created_at, updated_at) values (?, ?, datetime('now'), datetime('now'))", user.ID, role.ID); err != nil {
		t.Fatal(err)
	}

	return user
}

func TestLoginScreenCanBeRendered(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestUsersCanAuthenticate(t *testing.T) {
	client := tests.New(t)
	user := createDashboardUser(t, client)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/dashboard")

	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
}

func TestUsersCannotAuthenticateWithInvalidPassword(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "password")
	if err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User, func(u *models.User) {
		u.Password = password
	})

	response := client.From("/login").WithoutRedirects().Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"wrong-password"},
	})

	response.AssertRedirect("/login")
	response.AssertInvalid("email")
}

func TestGuestsCannotAccessDashboard(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestUsersCanLogout(t *testing.T) {
	client := tests.New(t)
	user := createDashboardUser(t, client)

	client.ActingAs(&user).Post("/logout", url.Values{}).AssertRedirect("/login")
	client.Get("/dashboard").AssertRedirect("/login")
}

func TestDashboardRequiresPermission(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").AssertForbidden()
}

func TestDevLoginSignsInSeededUser(t *testing.T) {
	client := tests.New(t).Seed("database")

	client.Get("/dev/login?email=admin@zaas.local").AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
}

func TestDevLoginIsNotAvailableInProduction(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV": "production",
		"APP_URL": "http://example.com",
	}))

	client.WithHeader("Host", "example.com").Get("/dev/login").AssertNotFound()
}
