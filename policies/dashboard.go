package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func ViewDashboard() auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := user.Can(ctx, "dashboard.view")
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}
