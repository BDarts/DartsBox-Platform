package listeners

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/auth"

	"app/internal/audit"
	"app/models"
)

var All = []laravel.Listener{
	laravel.Listen(HandleExample),
	laravel.Listen(HandleLogout),
}

func HandleLogout(ctx context.Context, event auth.LoggedOut[models.User]) error {
	return audit.Record(ctx, &event.User.ID, "auth.logout", "user", event.User.ID)
}
