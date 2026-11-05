package export

import (
	"encoding/json"
	"fmt"
	"path"
	"time"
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
	OutputBucket    string             `json:"-"`
	OutputKey       string             `json:"-"`
	OutputExpiresAt *time.Time         `json:"-"`
}

const (
	// UnloadObjectPrefix holds every published workbook, each attempt under a
	// directory of its own. See UnloadObjectKey.
	UnloadObjectPrefix = "unloads/"
	// UnloadObjectLifetimeDays is how long storage keeps an object under the
	// prefix. It removes the object of an attempt that was fenced out, which can
	// land after reconciliation has given up on it, because a store may finish a
	// copy its client abandoned. A completed row's object must outlive the row's
	// 24 hours, and retention deletes it first.
	UnloadObjectLifetimeDays = 2
)

// UnloadObjectKey is where one attempt publishes. No two attempts share a key,
// so a late copy can only write to its own abandoned object, never over the one
// a completed row serves. The last element is what a download is named.
func UnloadObjectKey(attempt, fileName string) string {
	return path.Join(UnloadObjectPrefix, attempt, fileName)
}

type StorageObject struct {
	Bucket    string
	Key       string
	ExpiresAt time.Time
}

// UnloadStagingCleanup is a staging object an attempt recorded. LeaseToken is
// that attempt's, which fences the record: it is cleared only while it still
// names the same object.
type UnloadStagingCleanup struct {
	UnloadID   int64
	Bucket     string
	Key        string
	LeaseToken string
}

// UnloadPublicationCleanup is a final object an attempt recorded before it
// published. PublicationToken fences the record like a staging lease token.
type UnloadPublicationCleanup struct {
	UnloadID         int64
	Status           Status
	Bucket           string
	Key              string
	PublicationToken string
	// Attempts counts the failed tries to reconcile it.
	Attempts int32
}

type UnloadPublicationFailure struct {
	Attempts    int32
	NextRetryAt time.Time
}

func (u *Unload) ToRequestJSONB() (json.RawMessage, error) {
	data, err := json.Marshal(u.Request)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	return json.RawMessage(data), nil
}

func (u *Unload) FromRequestJSONB(data []byte) error {
	if err := json.Unmarshal(data, &u.Request); err != nil {
		return fmt.Errorf("unmarshal request: %w", err)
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
		return "Рост суммы договора после заключения"
	case IndicatorCustomerSupplierPairs:
		return "Концентрация договоров заказчик–поставщик"
	case IndicatorProblematicContracts:
		return "Первый платёж вскоре после заключения"
	case IndicatorDumpingContracts:
		return "Значительная скидка от плановой суммы"
	case IndicatorMinimalDumpingContracts:
		return "Цена почти без снижения"
	case IndicatorFrequentCobidders:
		return "Повторное совместное участие поставщиков"
	case IndicatorAnomalousPrices:
		return "Отклонение от медианной цены"
	case IndicatorContractFragmentation:
		return "Дробление договоров у одного поставщика"
	case IndicatorSuspiciousContracts:
		return "Подозрительные договоры"
	case IndicatorSeasonalYearEndSpike:
		return "Концентрация платежей в конце года"
	case IndicatorDuplicatePlanCosts:
		return "Дублирующиеся позиции плана"
	case IndicatorUnitQuantityAnomalies:
		return "Статистический выброс цены за единицу ТРУ"
	case IndicatorDirectAwardConcentration:
		return "Концентрация прямых закупок у поставщика"
	case IndicatorRepeatedNeed:
		return "Точное повторение оплаченной потребности"
	case IndicatorMultiSupplierFragmentation:
		return "Краткосрочное дробление потребности"
	case IndicatorPaymentWithoutAct:
		return "Оплата при отсутствии акта в данных"
	case IndicatorSharedSupplierContacts:
		return "Совпадающие контакты поставщиков"
	case IndicatorAnomalousPrepayment:
		return "Выброс высокой предоплаты"
	case IndicatorAllIndicators:
		return "Все индикаторы"
	case IndicatorUnknown:
		return "Неизвестный индикатор"
	default:
		return "Неизвестный индикатор"
	}
}
