package export

import (
	"encoding/json"
	"time"

	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Unload struct {
	ID          int64              `json:"id"           db:"id"           yaml:"id"`
	Priority    int32              `json:"priority"     db:"priority"     yaml:"priority"`
	Status      Status             `json:"status"       db:"status"       yaml:"status"`
	URL         string             `json:"url"          db:"url"          yaml:"url"`
	Author      string             `json:"author"       db:"author"       yaml:"author"`
	CreatedAt   time.Time          `json:"created_at"   db:"created_at"   yaml:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"   db:"updated_at"   yaml:"updated_at"`
	CompletedAt *time.Time         `json:"completed_at" db:"completed_at" yaml:"completed_at,omitempty"`
	Request     GetIndicatorFilter `json:"request"      db:"-"            yaml:"request"`
	Indicator   Indicator          `json:"indicator"    db:"indicator"    yaml:"indicator"`
}

func (u *Unload) ToProto() *pb.UnloadInfo {
	return &pb.UnloadInfo{
		UnloadId:  u.ID,
		Author:    u.Author,
		Priority:  pb.Priority(u.Priority),
		Request:   (&u.Request).ToProto(),
		Status:    pb.UnloadStatus(u.Status),
		CreatedAt: timestamppb.New(u.CreatedAt),
		UpdatedAt: timestamppb.New(u.UpdatedAt),
		Indicator: pb.Indicator(u.Indicator),
	}
}

func (u *Unload) FromProto(req *pb.CreateUnloadRequest, filter GetIndicatorFilter) {
	u.Priority = int32(req.GetPriority())
	u.Status = UnloadStatusCreated
	u.Author = req.GetAuthor()
	u.Indicator = Indicator(req.GetIndicator())
	u.Request = filter
}

func (u *Unload) ToRequestJSONB() ([]byte, error) {
	return json.Marshal(u.Request)
}

func (u *Unload) FromRequestJSONB(data []byte) error {
	return json.Unmarshal(data, &u.Request)
}

type Status int32

const (
	UnloadStatusUnknown Status = iota
	UnloadStatusCreated
	UnloadStatusInProgress
	UnloadStatusCompleted
	UnloadStatusFailed
	UnloadStatusCanceled
)

type Indicator int32

const (
	IndicatorUnknown Indicator = iota
	IndicatorContractDiff
	IndicatorCustomerSupplierPairs
	IndicatorProblematicContracts
	IndicatorAllIndicators
	IndicatorDumpingContracts
	IndicatorMinimalDumpingContracts
)

// GetIndicatorName returns the Russian name of the indicator.
func (i Indicator) GetIndicatorName() string {
	switch i {
	case IndicatorContractDiff:
		return "Увеличение суммы договора"
	case IndicatorCustomerSupplierPairs:
		return "Анализ интенсивности партнерства"
	case IndicatorProblematicContracts:
		return "Ускоренное согласование оплаты"
	case IndicatorDumpingContracts:
		return "Сверх демпинговые договора"
	case IndicatorMinimalDumpingContracts:
		return "Минимальные демпинговые договора"
	case IndicatorAllIndicators:
		return "Все индикаторы"
	case IndicatorUnknown:
		return "Неизвестный индикатор"
	default:
		return "Неизвестный индикатор"
	}
}
