package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func ViewModule(permissionKey string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := user.Can(ctx, permissionKey)
		if err != nil {
			return err
		}
		return auth.Allow(allowed)
	}
}

func ManageModule(permissionKey string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := user.Can(ctx, permissionKey)
		if err != nil {
			return err
		}
		return auth.Allow(allowed)
	}
}
