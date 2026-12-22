package dashboard

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewDashboard()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	return inertia.Render("Dashboard", inertia.Props{
		"user": map[string]any{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	})
}
