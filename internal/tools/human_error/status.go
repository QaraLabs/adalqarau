package human_error

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// IsRPCNotFound проверяет, является ли ошибка gRPC ошибкой "не найдено".
func IsRPCNotFound(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.NotFound {
			return true
		}
	}
	return false
}

// IsRPCInternal проверяет, является ли ошибка внутренней ошибкой gRPC сервера.
func IsRPCInternal(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.Internal {
			return true
		}
	}
	return false
}

// IsRPCPermissionDenied проверяет, является ли ошибка ошибкой отказа в доступе.
func IsRPCPermissionDenied(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.PermissionDenied {
			return true
		}
	}
	return false
}

// IsRPCUnauthenticated проверяет, является ли ошибка ошибкой аутентификации.
func IsRPCUnauthenticated(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.Unauthenticated {
			return true
		}
	}
	return false
}

// IsRPCInvalidArgument проверяет, является ли ошибка ошибкой неверного аргумента.
func IsRPCInvalidArgument(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.InvalidArgument {
			return true
		}
	}
	return false
}

// IsRPCAlreadyExists проверяет, является ли ошибка ошибкой "уже существует".
func IsRPCAlreadyExists(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.AlreadyExists {
			return true
		}
	}
	return false
}

// IsRPCDeadlineExceeded проверяет, является ли ошибка ошибкой превышения времени ожидания.
func IsRPCDeadlineExceeded(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.DeadlineExceeded {
			return true
		}
	}
	return false
}

// IsRPCResourceExhausted проверяет, является ли ошибка ошибкой исчерпания ресурсов.
func IsRPCResourceExhausted(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.ResourceExhausted {
			return true
		}
	}
	return false
}

// IsRPCFailedPrecondition проверяет, является ли ошибка ошибкой невыполненного предусловия.
func IsRPCFailedPrecondition(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.FailedPrecondition {
			return true
		}
	}
	return false
}

// IsRPCAborted проверяет, является ли ошибка ошибкой прерывания операции.
func IsRPCAborted(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.Aborted {
			return true
		}
	}
	return false
}

// IsRPCOutOfRange проверяет, является ли ошибка ошибкой выхода за границы.
func IsRPCOutOfRange(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.OutOfRange {
			return true
		}
	}
	return false
}

// IsRPCUnimplemented проверяет, является ли ошибка ошибкой нереализованного метода.
func IsRPCUnimplemented(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.Unimplemented {
			return true
		}
	}
	return false
}

// IsRPCUnavailable проверяет, является ли ошибка ошибкой недоступности сервиса.
func IsRPCUnavailable(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.Unavailable {
			return true
		}
	}
	return false
}

// IsRPCDataLoss проверяет, является ли ошибка ошибкой потери данных.
func IsRPCDataLoss(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.DataLoss {
			return true
		}
	}
	return false
}

// IsRPCUnknown проверяет, является ли ошибка неизвестной ошибкой.
func IsRPCUnknown(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.Unknown {
			return true
		}
	}
	return false
}

// ===============================================
// Additional gRPC Status Check Functions
// ===============================================

// IsRPCCancelled проверяет, является ли ошибка ошибкой отмененной операции.
func IsRPCCancelled(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.Canceled {
			return true
		}
	}
	return false
}

// ===============================================
// HTTP Status-based Check Functions for gRPC Gateway compatibility
// ===============================================

// IsConflict проверяет, является ли ошибка ошибкой конфликта.
func IsConflict(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.AlreadyExists {
			return true
		}
	}
	return false
}

// IsTooManyRequests проверяет, является ли ошибка ошибкой превышения лимита запросов.
func IsTooManyRequests(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.ResourceExhausted {
			return true
		}
	}
	return false
}

// IsServiceUnavailable проверяет, является ли ошибка ошибкой недоступности сервиса.
func IsServiceUnavailable(err error) bool {
	if stErr, ok := status.FromError(err); ok {
		if stErr.Code() == codes.Unavailable {
			return true
		}
	}
	return false
}
