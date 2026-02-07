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

// IsRPCPermissionDenied проверяет, является ли ошибка ошибкой отказа в доступе.

// IsRPCUnauthenticated проверяет, является ли ошибка ошибкой аутентификации.

// IsRPCInvalidArgument проверяет, является ли ошибка ошибкой неверного аргумента.

// IsRPCAlreadyExists проверяет, является ли ошибка ошибкой "уже существует".

// IsRPCDeadlineExceeded проверяет, является ли ошибка ошибкой превышения времени ожидания.

// IsRPCResourceExhausted проверяет, является ли ошибка ошибкой исчерпания ресурсов.

// IsRPCFailedPrecondition проверяет, является ли ошибка ошибкой невыполненного предусловия.

// IsRPCAborted проверяет, является ли ошибка ошибкой прерывания операции.

// IsRPCOutOfRange проверяет, является ли ошибка ошибкой выхода за границы.

// IsRPCUnimplemented проверяет, является ли ошибка ошибкой нереализованного метода.

// IsRPCUnavailable проверяет, является ли ошибка ошибкой недоступности сервиса.

// IsRPCDataLoss проверяет, является ли ошибка ошибкой потери данных.

// IsRPCUnknown проверяет, является ли ошибка неизвестной ошибкой.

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
