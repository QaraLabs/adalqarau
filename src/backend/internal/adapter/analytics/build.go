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
// It is safe to call again with the same identifier: steps that already
// succeeded on this open build are skipped unless a prerequisite ran again,
// and a build that is already published is left as is.
func (c *Client) RunBuild(ctx context.Context, buildID string, params StepParams) error {
	listed, err := c.build.ListSteps(ctx, connect.NewRequest(&analyticsv1.ListStepsRequest{}))
	if err != nil {
		return fmt.Errorf("analytics: list steps: %w", err)
	}
	steps := listed.Msg.GetSteps()
	requests := make([]*analyticsv1.RunStepRequest, 0, len(steps))
	requires := make(map[string][]string, len(steps))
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
		requires[step.GetName()] = step.GetRequires()
	}

	started, err := c.build.StartBuild(ctx, connect.NewRequest(&analyticsv1.StartBuildRequest{BuildId: buildID}))
	if err != nil {
		return fmt.Errorf("analytics: start build %s: %w", buildID, err)
	}
	if started.Msg.GetBuild().GetStatus() == analyticsv1.BuildStatus_BUILD_STATUS_PUBLISHED {
		return nil
	}

	succeeded := make(map[string]bool, len(started.Msg.GetBuild().GetSteps()))
	for _, step := range started.Msg.GetBuild().GetSteps() {
		if step.GetStatus() == analyticsv1.StepStatus_STEP_STATUS_SUCCEEDED {
			succeeded[step.GetStep()] = true
		}
	}
	reran := make(map[string]bool, len(requests))

	for _, request := range requests {
		name := request.GetStep()
		depReran := false
		for _, dep := range requires[name] {
			if reran[dep] {
				depReran = true
				break
			}
		}
		if succeeded[name] && !depReran {
			continue
		}
		if _, err = c.build.RunStep(ctx, connect.NewRequest(request)); err != nil {
			return fmt.Errorf("analytics: build %s: run %s: %w", buildID, name, err)
		}
		reran[name] = true
	}

	if _, err = c.build.PublishBuild(ctx, connect.NewRequest(&analyticsv1.PublishBuildRequest{BuildId: buildID})); err != nil {
		return fmt.Errorf("analytics: publish build %s: %w", buildID, err)
	}
	return nil
}

// PublishedBuildOutdated reports whether the published build was computed by
// a release with another layout, so that some reads fail until a new build is
// published. Without a published build there is nothing to replace.
func (c *Client) PublishedBuildOutdated(ctx context.Context) (bool, error) {
	response, err := c.build.GetPublishedBuild(ctx, connect.NewRequest(&analyticsv1.GetPublishedBuildRequest{}))
	if err != nil {
		return false, fmt.Errorf("analytics: published build: %w", err)
	}
	return response.Msg.GetOutdated(), nil
}
