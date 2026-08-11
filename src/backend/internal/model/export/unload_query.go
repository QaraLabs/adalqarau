package export

import (
	"encoding/json"
	"fmt"
	"time"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Unload struct {
	ID              int64              `json:"id"`
	Status          Status             `json:"status"`
	URL             string             `json:"url"`
	Author          string             `json:"author"`
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`
	CompletedAt     *time.Time         `json:"completed_at"`
	Request         GetIndicatorFilter `json:"request"`
	Indicator       Indicator          `json:"indicator"`
	LeaseToken      string             `json:"-"`
	OwnerUserID     int32              `json:"-"`
	CreatedByUserID int32              `json:"-"`
	E2ERunID        string             `json:"-"`
}

type UnloadCreationNotification struct {
	Unload     Unload
	LeaseToken string
}

type UnloadStagingCleanup struct {
	UnloadID   int64
	Bucket     string
	Key        string
	LeaseToken string
}

type UnloadPublicationCleanup struct {
	UnloadID         int64
	Status           Status
	Bucket           string
	Key              string
	PublicationToken string
	LeaseToken       string
	Attempts         int32
}

type UnloadPublicationFailure struct {
	Attempts    int32
	NextRetryAt time.Time
}

func (u *Unload) ToProto() *pb.UnloadInfo {
	return &pb.UnloadInfo{
		UnloadId:  u.ID,
		Author:    u.Author,
		Request:   (&u.Request).ToProto(),
		Status:    pb.UnloadStatus(u.Status),
		CreatedAt: timestamppb.New(u.CreatedAt),
		UpdatedAt: timestamppb.New(u.UpdatedAt),
		Indicator: pb.Indicator(u.Indicator),
	}
}

func (u *Unload) FromProto(req *pb.CreateUnloadRequest, filter GetIndicatorFilter) {
	u.Status = UnloadStatusCreated
	u.Author = req.GetAuthor()
	u.Indicator = Indicator(req.GetIndicator())
	u.Request = filter
}

func (u *Unload) ToRequestJSONB() (json.RawMessage, error) {
	const op = "export.Unload.ToRequestJSONB"

	data, err := json.Marshal(u.Request)
	if err != nil {
		return nil, fmt.Errorf("%s: marshal request: %w", op, err)
	}

	return json.RawMessage(data), nil
}

func (u *Unload) FromRequestJSONB(data []byte) error {
	const op = "export.Unload.FromRequestJSONB"

	if err := json.Unmarshal(data, &u.Request); err != nil {
		return fmt.Errorf("%s: unmarshal request: %w", op, err)
	}

	return nil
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
	IndicatorSeasonalYearEndSpike
	IndicatorDuplicatePlanCosts
	IndicatorUnitQuantityAnomalies
	IndicatorDeprecatedPrepaymentMultiplier
	IndicatorDirectAwardConcentration
	IndicatorRepeatedNeed
	IndicatorMultiSupplierFragmentation
	IndicatorPaymentWithoutAct
	IndicatorSharedSupplierContacts
	IndicatorAnomalousPrepayment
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
		return "Совместные участия в тендерах"
	case IndicatorAnomalousPrices:
		return "Аномальные цены"
	case IndicatorContractFragmentation:
		return "Фрагментация договора"
	case IndicatorSuspiciousContracts:
		return "Подозрительные договоры"
	case IndicatorSeasonalYearEndSpike:
		return "Сезонный всплеск платежей в конце года"
	case IndicatorDuplicatePlanCosts:
		return "Дублирующиеся суммы планов"
	case IndicatorUnitQuantityAnomalies:
		return "Аномалии количества и цены за единицу"
	case IndicatorDirectAwardConcentration:
		return "Концентрация прямых договоров"
	case IndicatorRepeatedNeed:
		return "Повторная потребность"
	case IndicatorMultiSupplierFragmentation:
		return "Дробление между поставщиками"
	case IndicatorPaymentWithoutAct:
		return "Оплата без акта"
	case IndicatorSharedSupplierContacts:
		return "Общие контакты поставщиков"
	case IndicatorAnomalousPrepayment:
		return "Аномальная предоплата"
	case IndicatorAllIndicators:
		return "Все индикаторы"
	case IndicatorUnknown:
		return "Неизвестный индикатор"
	default:
		return "Неизвестный индикатор"
	}
}
