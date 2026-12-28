package audit

import (
	"context"
	"encoding/json"
	"strconv"

	"go.laravel.com/model"

	"app/models"
)

func Record(ctx context.Context, actorID *int64, action, resourceType string, resourceID int64) error {
	metadata, _ := json.Marshal(map[string]string{"source": "platform"})
	event := models.AuditEvent{
		ActorID: actorID, Action: action, ResourceType: resourceType,
		ResourceID: strconv.FormatInt(resourceID, 10), Outcome: "success", Metadata: string(metadata),
	}
	return model.Create(ctx, &event)
}
