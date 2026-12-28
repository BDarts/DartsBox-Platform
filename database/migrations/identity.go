package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createIdentitiesTable(ctx context.Context) error {
	return schema.Create(ctx, "identities", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("issuer")
		table.String("subject")
		table.Unique("issuer", "subject").Name("identities_issuer_subject_unique")
		table.Timestamps()
	})
}

func dropUniqueUserEmail(ctx context.Context) error {
	exists, err := schema.HasUnique(ctx, "users", "users_email_unique")
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}

	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.DropUnique("users_email_unique")
	})
}
