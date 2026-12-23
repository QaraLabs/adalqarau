package rpc

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/build"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/snapshot"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1/analyticsv1connect"
)

// Steps are all steps of a build: the snapshot, then one step per module.
// Every module reads the frozen facts, so each requires the snapshot.
func Steps(db *chdb.DB, modules []module.Module) []build.StepSpec {
	steps := []build.StepSpec{{Name: snapshot.StepName}}
	for _, m := range modules {
		spec := build.StepSpec{
			Name:     m.Name,
			Requires: append([]string{snapshot.StepName}, m.Requires...),
		}
		if m.Publish != "" {
			spec.Publish = func(ctx context.Context, buildID string, publishedAt time.Time) error {
				return m.RunPublish(ctx, db, buildID, publishedAt)
			}
		}
		steps = append(steps, spec)
	}
	return steps
}

// BuildHandler serves analytics.v1.BuildService.
type BuildHandler struct {
	db      *chdb.DB
	manager *build.Manager
	modules []module.Module
	logger  *slog.Logger
	// layout remembers the answer for the build queries read: a published
	// build does not change, and every paged read asks which one it is.
	layout atomic.Pointer[buildLayout]
}

type buildLayout struct {
	buildID  string
	outdated bool
}

var _ analyticsv1connect.BuildServiceHandler = (*BuildHandler)(nil)

// NewBuildHandler returns a handler over manager whose steps compute in db.
func NewBuildHandler(db *chdb.DB, manager *build.Manager, modules []module.Module, logger *slog.Logger) *BuildHandler {
	return &BuildHandler{db: db, manager: manager, modules: modules, logger: logger}
}

// ListSteps returns every step in run order with its parameters.
func (h *BuildHandler) ListSteps(
	context.Context,
	*connect.Request[analyticsv1.ListStepsRequest],
) (*connect.Response[analyticsv1.ListStepsResponse], error) {
	steps := []*analyticsv1.StepSpec{{Name: snapshot.StepName}}
	for _, m := range h.modules {
		steps = append(steps, &analyticsv1.StepSpec{
			Name:     m.Name,
			Requires: append([]string{snapshot.StepName}, m.Requires...),
			Params:   m.Params,
		})
	}
	return connect.NewResponse(&analyticsv1.ListStepsResponse{Steps: steps}), nil
}

// StartBuild creates a build or returns the existing one.
func (h *BuildHandler) StartBuild(
	ctx context.Context,
	request *connect.Request[analyticsv1.StartBuildRequest],
) (*connect.Response[analyticsv1.StartBuildResponse], error) {
	started, err := h.manager.Start(ctx, request.Msg.GetBuildId())
	if err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}
	return connect.NewResponse(&analyticsv1.StartBuildResponse{Build: buildToProto(started)}), nil
}

// RunStep computes one step of an open build.
func (h *BuildHandler) RunStep(
	ctx context.Context,
	request *connect.Request[analyticsv1.RunStepRequest],
) (*connect.Response[analyticsv1.RunStepResponse], error) {
	buildID, step := request.Msg.GetBuildId(), request.Msg.GetStep()
	run, err := h.stepRunner(request.Msg)
	if err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}

	startedAt := time.Now()
	result, err := h.manager.RunStep(ctx, buildID, step, run)
	if err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}
	h.logger.InfoContext(ctx, "step finished",
		slog.String("build_id", buildID), slog.String("step", step),
		slog.Uint64("rows", result.Rows), slog.Duration("duration", time.Since(startedAt)))
	return connect.NewResponse(&analyticsv1.RunStepResponse{Result: stepToProto(result)}), nil
}

// stepRunner resolves a request to the function that computes its step.
func (h *BuildHandler) stepRunner(message *analyticsv1.RunStepRequest) (func(context.Context) (uint64, error), error) {
	buildID, params := message.GetBuildId(), message.GetParams()
	if message.GetStep() == snapshot.StepName {
		if len(params) != 0 {
			return nil, fmt.Errorf("%w: the snapshot step takes no parameters", module.ErrInvalid)
		}
		return func(ctx context.Context) (uint64, error) {
			return snapshot.Run(ctx, h.db, buildID)
		}, nil
	}
	for _, m := range h.modules {
		if m.Name == message.GetStep() {
			return func(ctx context.Context) (uint64, error) {
				return m.Compute(ctx, h.db, buildID, params)
			}, nil
		}
	}
	return nil, fmt.Errorf("%w: unknown step %q", module.ErrInvalid, message.GetStep())
}

// PublishBuild makes a build the one queries read.
func (h *BuildHandler) PublishBuild(
	ctx context.Context,
	request *connect.Request[analyticsv1.PublishBuildRequest],
) (*connect.Response[analyticsv1.PublishBuildResponse], error) {
	published, err := h.manager.Publish(ctx, request.Msg.GetBuildId())
	if err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}
	h.logger.InfoContext(ctx, "build published", slog.String("build_id", published.ID))
	return connect.NewResponse(&analyticsv1.PublishBuildResponse{Build: buildToProto(published)}), nil
}

// GetBuild returns a build and its steps.
func (h *BuildHandler) GetBuild(
	ctx context.Context,
	request *connect.Request[analyticsv1.GetBuildRequest],
) (*connect.Response[analyticsv1.GetBuildResponse], error) {
	found, err := h.manager.Get(ctx, request.Msg.GetBuildId())
	if err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}
	return connect.NewResponse(&analyticsv1.GetBuildResponse{Build: buildToProto(found)}), nil
}

// GetPublishedBuild returns the build queries read, if any.
func (h *BuildHandler) GetPublishedBuild(
	ctx context.Context,
	request *connect.Request[analyticsv1.GetPublishedBuildRequest],
) (*connect.Response[analyticsv1.GetPublishedBuildResponse], error) {
	published, err := h.manager.Published(ctx)
	if errors.Is(err, build.ErrNothingPublished) {
		return connect.NewResponse(&analyticsv1.GetPublishedBuildResponse{}), nil
	}
	if err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}
	outdated, err := h.outdated(ctx, published.ID)
	if err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}
	return connect.NewResponse(&analyticsv1.GetPublishedBuildResponse{
		Build:    buildToProto(published),
		Outdated: outdated,
	}), nil
}

func (h *BuildHandler) outdated(ctx context.Context, buildID string) (bool, error) {
	if known := h.layout.Load(); known != nil && known.buildID == buildID {
		return known.outdated, nil
	}
	outdated, err := module.Outdated(ctx, h.db, buildID, h.modules)
	if err != nil {
		return false, err
	}
	h.layout.Store(&buildLayout{buildID: buildID, outdated: outdated})
	return outdated, nil
}

func buildToProto(b build.Build) *analyticsv1.Build {
	message := &analyticsv1.Build{
		BuildId:     b.ID,
		CreatedAt:   timestamppb.New(b.CreatedAt),
		PublishedAt: optionalTimestamp(b.PublishedAt),
		Steps:       make([]*analyticsv1.StepResult, 0, len(b.Steps)),
	}
	switch b.Status {
	case build.StatusOpen:
		message.Status = analyticsv1.BuildStatus_BUILD_STATUS_OPEN
	case build.StatusPublished:
		message.Status = analyticsv1.BuildStatus_BUILD_STATUS_PUBLISHED
	}
	for _, step := range b.Steps {
		message.Steps = append(message.Steps, stepToProto(step))
	}
	return message
}

func stepToProto(result build.StepResult) *analyticsv1.StepResult {
	message := &analyticsv1.StepResult{
		Step:       result.Step,
		Rows:       result.Rows,
		StartedAt:  timestamppb.New(result.StartedAt),
		FinishedAt: optionalTimestamp(result.FinishedAt),
		Error:      result.Error,
	}
	switch result.Status {
	case build.StepRunning:
		message.Status = analyticsv1.StepStatus_STEP_STATUS_RUNNING
	case build.StepSucceeded:
		message.Status = analyticsv1.StepStatus_STEP_STATUS_SUCCEEDED
	case build.StepFailed:
		message.Status = analyticsv1.StepStatus_STEP_STATUS_FAILED
	}
	return message
}

func optionalTimestamp(value *time.Time) *timestamppb.Timestamp {
	if value == nil {
		return nil
	}
	return timestamppb.New(*value)
}
