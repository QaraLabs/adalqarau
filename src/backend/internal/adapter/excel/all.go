package excel

import (
	"context"
	"io"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
)

const (
	maxExcelRows     = 1048576
	headerRowOffset  = 2
	defaultSheetName = "Sheet1"

	sheetContractDiff           = "Индикатор №1"
	sheetCustomerSupplier       = "Индикатор №2"
	sheetProblematic            = "Индикатор №3"
	sheetDumpingContracts       = "Индикатор №4"
	sheetMinimalDumpingContract = "Индикатор №5"
	sheetContracts              = "Договоры"
	sheetPaymentsBase           = "Оплаты"

	numFmtText     = 49
	numFmtCurrency = 511
	numFmtNumber   = 1
	numFmtFloat    = 2
	ColumnPadding  = 2
	MinColumnWidth = 9
)

type AllIndicatorsSources struct {
	Open                    func(context.Context) (AllIndicatorsSources, func() error, error)
	spoolContext            context.Context
	SpoolBudget             *SpoolBudget
	ContractDiffs           func(context.Context, func([]analysis.ContractDiff) error) error
	CustomerSupplierPairs   func(context.Context, func([]analysis.CustomerSupplierPair) error) error
	ProblematicContracts    func(context.Context, func([]analysis.ProblematicContract) error) error
	DumpingContracts        func(context.Context, func([]analysis.DumpingContract) error) error
	MinimalDumpingContracts func(context.Context, func([]analysis.MinimalDumpingContract) error) error
	Contracts               func(context.Context, func([]contract.Contract) error) error
	ContractPayments        func(context.Context, func([]contract.Payment) error) error
}

func GenerateAllIndicatorsExcelStream(
	ctx context.Context,
	sources AllIndicatorsSources,
) (*io.PipeReader, error) {
	reader, writer := io.Pipe()
	go func() {
		err := writeAllIndicatorsWorkbook(ctx, writer, sources)
		_ = writer.CloseWithError(err)
	}()
	return reader, nil
}

func getContractHeaders() []string {
	return []string{
		"ID",
		"Номер договора",
		"Дата создания",
		"Дата обновления",
		"Сумма договора",
		"Фактическая сумма",
		"ID основного договора",
		"ID родительского договора",
		"Год",
		"БИН заказчика",
		"БИН поставщика",
		"Адрес заказчика",
		"Адрес поставщика",
		"Регион ID",
		"Фактическое торговое наименование",
	}
}

func buildContractRow(contract contract.Contract) []any {
	return []any{
		contract.ID,
		contract.ContractNumberSys,
		contract.CrDate,
		contract.LastUpdateDate,
		contract.ContractSum,
		contract.FaktSum,
		contract.RootID,
		contract.ParentID,
		contract.FinYear,
		contract.CustomerBIN,
		contract.SupplierBIN,
		contract.CustomerLegalAddress,
		contract.SupplierLegalAddress,
		contract.RegionID,
		contract.FaktTradeName,
	}
}
