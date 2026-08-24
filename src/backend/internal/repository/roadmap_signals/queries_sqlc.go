package roadmapsignals

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	GetAnomalousPrepaymentLastUpdated(context.Context) (pgtype.Timestamptz, error)
	GetDirectAwardConcentrationLastUpdated(context.Context) (pgtype.Timestamptz, error)
	GetMultiSupplierFragmentationLastUpdated(context.Context) (pgtype.Timestamptz, error)
	GetPaymentWithoutActLastUpdated(context.Context) (pgtype.Timestamptz, error)
	GetRepeatedNeedLastUpdated(context.Context) (pgtype.Timestamptz, error)
	GetSharedSupplierContactsLastUpdated(context.Context) (pgtype.Timestamptz, error)
	ListAnomalousPrepaymentSignals(context.Context, db.ListAnomalousPrepaymentSignalsParams) (db.ListAnomalousPrepaymentSignalsRow, error)
	ListDirectAwardConcentrationSignals(context.Context, db.ListDirectAwardConcentrationSignalsParams) (db.ListDirectAwardConcentrationSignalsRow, error)
	ListMultiSupplierFragmentationSignals(context.Context, db.ListMultiSupplierFragmentationSignalsParams) (db.ListMultiSupplierFragmentationSignalsRow, error)
	ListPaymentWithoutActSignals(context.Context, db.ListPaymentWithoutActSignalsParams) (db.ListPaymentWithoutActSignalsRow, error)
	ListRepeatedNeedSignals(context.Context, db.ListRepeatedNeedSignalsParams) (db.ListRepeatedNeedSignalsRow, error)
	ListRoadmapSignalYears(context.Context, string) ([]int32, error)
	ListSharedSupplierContactSignals(context.Context, db.ListSharedSupplierContactSignalsParams) (db.ListSharedSupplierContactSignalsRow, error)
	ProcessAnomalousPrepayments(context.Context, db.ProcessAnomalousPrepaymentsParams) (db.ProcessAnomalousPrepaymentsRow, error)
	ProcessDirectAwardConcentration(context.Context, []string) (db.ProcessDirectAwardConcentrationRow, error)
	ProcessMultiSupplierFragmentation(context.Context, db.ProcessMultiSupplierFragmentationParams) (db.ProcessMultiSupplierFragmentationRow, error)
	ProcessPaymentWithoutAct(context.Context, db.ProcessPaymentWithoutActParams) (db.ProcessPaymentWithoutActRow, error)
	ProcessRepeatedNeeds(context.Context) (db.ProcessRepeatedNeedsRow, error)
	ProcessSharedSupplierContacts(context.Context) (db.ProcessSharedSupplierContactsRow, error)
}
