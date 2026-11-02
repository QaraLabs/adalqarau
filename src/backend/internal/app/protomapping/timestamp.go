package protomapping

import (
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func ToProtoTimestamp(value *time.Time) *timestamppb.Timestamp {
	if value == nil || value.IsZero() {
		return nil
	}
	return timestamppb.New(*value)
}
