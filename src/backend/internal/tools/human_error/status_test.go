package humanerror_test

import (
	"errors"
	"testing"

	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestIsRPCNotFound(t *testing.T) {
	t.Parallel()

	// Test with gRPC NotFound error
	grpcErr := status.Error(codes.NotFound, "not found")
	if !human_error.IsRPCNotFound(grpcErr) {
		t.Error("Expected IsRPCNotFound to return true for NotFound error")
	}

	// Test with non-gRPC error
	regularErr := errors.New("regular error")
	if human_error.IsRPCNotFound(regularErr) {
		t.Error("Expected IsRPCNotFound to return false for regular error")
	}

	// Test with different gRPC error
	invalidArgErr := status.Error(codes.InvalidArgument, "invalid argument")
	if human_error.IsRPCNotFound(invalidArgErr) {
		t.Error("Expected IsRPCNotFound to return false for InvalidArgument error")
	}
}

func TestIsRPCCancelled(t *testing.T) {
	t.Parallel()

	// Test with gRPC Canceled error
	grpcErr := status.Error(codes.Canceled, "canceled")
	if !human_error.IsRPCCancelled(grpcErr) {
		t.Error("Expected IsRPCCancelled to return true for Canceled error")
	}

	// Test with non-gRPC error
	regularErr := errors.New("regular error")
	if human_error.IsRPCCancelled(regularErr) {
		t.Error("Expected IsRPCCancelled to return false for regular error")
	}

	// Test with different gRPC error
	internalErr := status.Error(codes.Internal, "internal error")
	if human_error.IsRPCCancelled(internalErr) {
		t.Error("Expected IsRPCCancelled to return false for Internal error")
	}
}

func TestIsTooManyRequests(t *testing.T) {
	t.Parallel()

	// Test with gRPC ResourceExhausted error
	grpcErr := status.Error(codes.ResourceExhausted, "resource exhausted")
	if !human_error.IsTooManyRequests(grpcErr) {
		t.Error("Expected IsTooManyRequests to return true for ResourceExhausted error")
	}

	// Test with non-gRPC error
	regularErr := errors.New("regular error")
	if human_error.IsTooManyRequests(regularErr) {
		t.Error("Expected IsTooManyRequests to return false for regular error")
	}

	// Test with different gRPC error
	notFoundErr := status.Error(codes.NotFound, "not found")
	if human_error.IsTooManyRequests(notFoundErr) {
		t.Error("Expected IsTooManyRequests to return false for NotFound error")
	}
}

func TestIsServiceUnavailable(t *testing.T) {
	t.Parallel()

	// Test with gRPC Unavailable error
	grpcErr := status.Error(codes.Unavailable, "unavailable")
	if !human_error.IsServiceUnavailable(grpcErr) {
		t.Error("Expected IsServiceUnavailable to return true for Unavailable error")
	}

	// Test with non-gRPC error
	regularErr := errors.New("regular error")
	if human_error.IsServiceUnavailable(regularErr) {
		t.Error("Expected IsServiceUnavailable to return false for regular error")
	}

	// Test with different gRPC error
	permissionErr := status.Error(codes.PermissionDenied, "permission denied")
	if human_error.IsServiceUnavailable(permissionErr) {
		t.Error("Expected IsServiceUnavailable to return false for PermissionDenied error")
	}
}

func TestIsConflict(t *testing.T) {
	t.Parallel()

	// Test with gRPC AlreadyExists error
	grpcErr := status.Error(codes.AlreadyExists, "already exists")
	if !human_error.IsConflict(grpcErr) {
		t.Error("Expected IsConflict to return true for AlreadyExists error")
	}

	// Test with non-gRPC error
	regularErr := errors.New("regular error")
	if human_error.IsConflict(regularErr) {
		t.Error("Expected IsConflict to return false for regular error")
	}

	// Test with different gRPC error
	notFoundErr := status.Error(codes.NotFound, "not found")
	if human_error.IsConflict(notFoundErr) {
		t.Error("Expected IsConflict to return false for NotFound error")
	}
}
