package identity

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func UserFor(ctx context.Context, issuer, subject, name, email string, emailVerified bool) (models.User, error) {
	if issuer == "" || subject == "" {
		return models.User{}, fmt.Errorf("verified identity is missing its issuer or subject")
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.User, error) {
		identity, err := model.Query[models.Identity]().WhereEq("issuer", issuer).WhereEq("subject", subject).First(ctx)
		if err == nil {
			user, err := model.Find[models.User](ctx, identity.UserID)
			if err != nil {
				return models.User{}, err
			}
			values := db.Values{}
			if name != "" {
				values["name"] = name
			}
			if emailVerified && email != "" {
				now := time.Now().UTC()
				values["email"], values["email_verified_at"] = email, now
			} else if user.Email != "" || user.EmailVerifiedAt != nil {
				values["email"], values["email_verified_at"] = "", nil
			}
			if len(values) > 0 {
				if err := model.Update(ctx, &user, values); err != nil {
					return models.User{}, err
				}
			}
			return user, nil
		}
		var notFound *db.NotFoundError
		if !errors.As(err, &notFound) {
			return models.User{}, err
		}

		if name == "" {
			name = subject
		}
		user := models.User{Name: name}
		if emailVerified && email != "" {
			now := time.Now().UTC()
			user.Email = email
			user.EmailVerifiedAt = &now
		}
		if err := model.Create(ctx, &user); err != nil {
			return models.User{}, err
		}

		identity, created, err := model.FirstOrCreate[models.Identity](ctx,
			db.Values{"issuer": issuer, "subject": subject},
			db.Values{"user_id": user.ID},
		)
		if err != nil {
			return models.User{}, err
		}
		if created {
			return user, nil
		}
		if err := model.Delete(ctx, &user); err != nil {
			return models.User{}, err
		}

		return model.Find[models.User](ctx, identity.UserID)
	})
}
