package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Roles []Role `json:"roles,omitzero" model:"belongs_to_many"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u *User) HasRole(ctx context.Context, slug string) (bool, error) {
	if u == nil {
		return false, nil
	}

	return model.Query[Role]().
		WhereHas("users", func(q *model.Builder[User]) *model.Builder[User] {
			return q.WhereEq("id", u.ID)
		}).
		WhereEq("slug", slug).
		Exists(ctx)
}

func (u *User) Can(ctx context.Context, permissionKey string) (bool, error) {
	if u == nil {
		return false, nil
	}

	isAdmin, err := u.HasRole(ctx, "admin")
	if err != nil || isAdmin {
		return isAdmin, err
	}

	return model.Query[Permission]().
		WhereEq("key", permissionKey).
		WhereHas("roles", func(q *model.Builder[Role]) *model.Builder[Role] {
			return q.WhereHas("users", func(uq *model.Builder[User]) *model.Builder[User] {
				return uq.WhereEq("id", u.ID)
			})
		}).
		Exists(ctx)
}
