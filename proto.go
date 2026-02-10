package timepls

import (
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (t Time) ToProto() *timestamppb.Timestamp {
	return timestamppb.New(t.Time)
}

func (t *Time) FromProto(ts *timestamppb.Timestamp) {
	t.Time = ts.AsTime()
}
