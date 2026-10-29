package rpc

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/build"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/snapshot"
	argusv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1/argusv1connect"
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

// BuildHandler serves argus.v1.BuildService.
type BuildHandler struct {
	db      *chdb.DB
	manager *build.Manager
	modules []module.Module
	logger  *slog.Logger
}

var _ argusv1connect.BuildServiceHandler = (*BuildHandler)(nil)

// NewBuildHandler returns a handler over manager whose steps compute in db.
func NewBuildHandler(db *chdb.DB, manager *build.Manager, modules []module.Module, logger *slog.Logger) *BuildHandler {
	return &BuildHandler{db: db, manager: manager, modules: modules, logger: logger}
}

// ListSteps returns every step in run order with its parameters.
func (h *BuildHandler) ListSteps(
	context.Context,
	*connect.Request[argusv1.ListStepsRequest],
) (*connect.Response[argusv1.ListStepsResponse], error) {
	steps := []*argusv1.StepSpec{{Name: snapshot.StepName}}
	for _, m := range h.modules {
		steps = append(steps, &argusv1.StepSpec{
			Name:     m.Name,
			Requires: append([]string{snapshot.StepName}, m.Requires...),
			Params:   m.Params,
		})
	}
	return connect.NewResponse(&argusv1.ListStepsResponse{Steps: steps}), nil
}

// StartBuild creates a build or returns the existing one.
func (h *BuildHandler) StartBuild(
	ctx context.Context,
	request *connect.Request[argusv1.StartBuildRequest],
) (*connect.Response[argusv1.StartBuildResponse], error) {
	started, err := h.manager.Start(ctx, request.Msg.GetBuildId())
	if err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}
	return connect.NewResponse(&argusv1.StartBuildResponse{Build: buildToProto(started)}), nil
}

// RunStep computes one step of an open build.
func (h *BuildHandler) RunStep(
	ctx context.Context,
	request *connect.Request[argusv1.RunStepRequest],
) (*connect.Response[argusv1.RunStepResponse], error) {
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
	return connect.NewResponse(&argusv1.RunStepResponse{Result: stepToProto(result)}), nil
}

// stepRunner resolves a request to the function that computes its step.
func (h *BuildHandler) stepRunner(message *argusv1.RunStepRequest) (func(context.Context) (uint64, error), error) {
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
	request *connect.Request[argusv1.PublishBuildRequest],
) (*connect.Response[argusv1.PublishBuildResponse], error) {
	published, err := h.manager.Publish(ctx, request.Msg.GetBuildId())
	if err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}
	h.logger.InfoContext(ctx, "build published", slog.String("build_id", published.ID))
	return connect.NewResponse(&argusv1.PublishBuildResponse{Build: buildToProto(published)}), nil
}

// GetBuild returns a build and its steps.
func (h *BuildHandler) GetBuild(
	ctx context.Context,
	request *connect.Request[argusv1.GetBuildRequest],
) (*connect.Response[argusv1.GetBuildResponse], error) {
	found, err := h.manager.Get(ctx, request.Msg.GetBuildId())
	if err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}
	return connect.NewResponse(&argusv1.GetBuildResponse{Build: buildToProto(found)}), nil
}

// GetPublishedBuild returns the build queries read, if any.
func (h *BuildHandler) GetPublishedBuild(
	ctx context.Context,
	request *connect.Request[argusv1.GetPublishedBuildRequest],
) (*connect.Response[argusv1.GetPublishedBuildResponse], error) {
	published, err := h.manager.Published(ctx)
	if errors.Is(err, build.ErrNothingPublished) {
		return connect.NewResponse(&argusv1.GetPublishedBuildResponse{}), nil
	}
	if err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}
	// The cached published build carries no steps; load them for the caller.
	full, err := h.manager.Get(ctx, published.ID)
	if err != nil {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}
	return connect.NewResponse(&argusv1.GetPublishedBuildResponse{Build: buildToProto(full)}), nil
}

func buildToProto(b build.Build) *argusv1.Build {
	message := &argusv1.Build{
		BuildId:     b.ID,
		CreatedAt:   timestamppb.New(b.CreatedAt),
		PublishedAt: optionalTimestamp(b.PublishedAt),
		Steps:       make([]*argusv1.StepResult, 0, len(b.Steps)),
	}
	switch b.Status {
	case build.StatusOpen:
		message.Status = argusv1.BuildStatus_BUILD_STATUS_OPEN
	case build.StatusPublished:
		message.Status = argusv1.BuildStatus_BUILD_STATUS_PUBLISHED
	}
	for _, step := range b.Steps {
		message.Steps = append(message.Steps, stepToProto(step))
	}
	return message
}

func stepToProto(result build.StepResult) *argusv1.StepResult {
	message := &argusv1.StepResult{
		Step:       result.Step,
		Rows:       result.Rows,
		StartedAt:  timestamppb.New(result.StartedAt),
		FinishedAt: optionalTimestamp(result.FinishedAt),
		Error:      result.Error,
	}
	switch result.Status {
	case build.StepRunning:
		message.Status = argusv1.StepStatus_STEP_STATUS_RUNNING
	case build.StepSucceeded:
		message.Status = argusv1.StepStatus_STEP_STATUS_SUCCEEDED
	case build.StepFailed:
		message.Status = argusv1.StepStatus_STEP_STATUS_FAILED
	}
	return message
}

func optionalTimestamp(value *time.Time) *timestamppb.Timestamp {
	if value == nil {
		return nil
	}
	return timestamppb.New(*value)
}
