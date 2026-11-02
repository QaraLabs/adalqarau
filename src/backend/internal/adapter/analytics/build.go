package analytics

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// StepParams holds the business parameters of build steps: step name, then
// parameter name.
type StepParams map[string]map[string]float64

// RunBuild computes build buildID from the facts the analytics service holds now and
// publishes it. The analytics service decides which steps a build has and in which order;
// params supplies the parameters each of them declares. A step whose
// parameters are missing fails the build before anything is computed, so a
// step added to the analytics service cannot silently run with made-up thresholds.
//
// It is safe to call again with the same identifier: finished steps are
// recomputed, and a build that is already published is left as is.
func (c *Client) RunBuild(ctx context.Context, buildID string, params StepParams) error {
	listed, err := c.build.ListSteps(ctx, connect.NewRequest(&analyticsv1.ListStepsRequest{}))
	if err != nil {
		return fmt.Errorf("analytics: list steps: %w", err)
	}
	steps := listed.Msg.GetSteps()
	requests := make([]*analyticsv1.RunStepRequest, 0, len(steps))
	for _, step := range steps {
		request := &analyticsv1.RunStepRequest{BuildId: buildID, Step: step.GetName()}
		if len(step.GetParams()) > 0 {
			request.Params = make(map[string]float64, len(step.GetParams()))
		}
		for _, name := range step.GetParams() {
			value, known := params[step.GetName()][name]
			if !known {
				return fmt.Errorf("analytics: build %s: no value for parameter %s of step %s", buildID, name, step.GetName())
			}
			request.Params[name] = value
		}
		requests = append(requests, request)
	}

	started, err := c.build.StartBuild(ctx, connect.NewRequest(&analyticsv1.StartBuildRequest{BuildId: buildID}))
	if err != nil {
		return fmt.Errorf("analytics: start build %s: %w", buildID, err)
	}
	if started.Msg.GetBuild().GetStatus() == analyticsv1.BuildStatus_BUILD_STATUS_PUBLISHED {
		return nil
	}

	for _, request := range requests {
		if _, err = c.build.RunStep(ctx, connect.NewRequest(request)); err != nil {
			return fmt.Errorf("analytics: build %s: run %s: %w", buildID, request.GetStep(), err)
		}
	}

	if _, err = c.build.PublishBuild(ctx, connect.NewRequest(&analyticsv1.PublishBuildRequest{BuildId: buildID})); err != nil {
		return fmt.Errorf("analytics: publish build %s: %w", buildID, err)
	}
	return nil
}
