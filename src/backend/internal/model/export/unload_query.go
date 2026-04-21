package export

import (
	"encoding/json"
	"time"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Unload struct {
	ID          int64              `json:"id"`
	Priority    int32              `json:"priority"`
	Status      Status             `json:"status"`
	URL         string             `json:"url"`
	Author      string             `json:"author"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	CompletedAt *time.Time         `json:"completed_at"`
	Request     GetIndicatorFilter `json:"request"`
	Indicator   Indicator          `json:"indicator"`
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

func (u *Unload) ToRequestJSONB() (json.RawMessage, error) {
	data, err := json.Marshal(u.Request)
	if err != nil {
		return nil, err
	}

	return json.RawMessage(data), nil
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
	IndicatorFrequentCobidders
	IndicatorAnomalousPrices
	IndicatorContractFragmentation
	IndicatorSuspiciousContracts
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
	case IndicatorFrequentCobidders:
		return "Частые совместные участники"
	case IndicatorAnomalousPrices:
		return "Аномальные цены"
	case IndicatorContractFragmentation:
		return "Фрагментация договора"
	case IndicatorSuspiciousContracts:
		return "Подозрительные договоры"
	case IndicatorAllIndicators:
		return "Все индикаторы"
	case IndicatorUnknown:
		return "Неизвестный индикатор"
	default:
		return "Неизвестный индикатор"
	}
}
