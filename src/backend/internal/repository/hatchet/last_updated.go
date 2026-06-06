package hatchet

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hatchet-dev/hatchet/pkg/client/rest"
	hatchet "github.com/hatchet-dev/hatchet/sdks/go"
)

func GetLastSucceededRunTime(ctx context.Context, workflowName string) (*time.Time, error) {
	const op = "hatchet.GetLastSucceededRunTime"

	client, err := hatchet.NewClient()
	if err != nil {
		return nil, fmt.Errorf("%s: create hatchet client: %w", op, err)
	}

	workflowID, err := client.Workflows().GetId(ctx, workflowName)
	if err != nil {
		return nil, fmt.Errorf("%s: get hatchet workflow %s: %w", op, workflowName, err)
	}

	limit := int64(1000)
	since := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	statuses := []rest.V1TaskStatus{rest.V1TaskStatusCOMPLETED}
	workflowIDs := []uuid.UUID{workflowID}
	runs, err := client.Runs().List(ctx, rest.V1WorkflowRunListParams{
		Limit:       &limit,
		Since:       since,
		Statuses:    &statuses,
		WorkflowIds: &workflowIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: list hatchet workflow runs %s: %w", op, workflowName, err)
	}

	var latest *time.Time
	for _, run := range runs.Rows {
		if run.FinishedAt != nil && (latest == nil || run.FinishedAt.After(*latest)) {
			finishedAt := *run.FinishedAt
			latest = &finishedAt
		}
	}

	return latest, nil
}
