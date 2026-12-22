package excel

import (
	"archive/zip"
	"bufio"
	"compress/flate"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
)

const (
	// maxSheetHyperlinks is Excel's limit for one worksheet. A sheet with more
	// links opens as a damaged file.
	maxSheetHyperlinks = 65530

	// A contract difference row has two links, a dumping row has one.
	contractDiffRowsPerSheet = 32000
	dumpingRowsPerSheet      = maxSheetHyperlinks
	dataRowsPerSheet         = maxExcelRows - 1
)

type xlsxCellStyle int

const (
	xlsxStyleGeneral xlsxCellStyle = iota
	xlsxStyleText
	xlsxStyleCurrency
	xlsxStyleNumber
	xlsxStyleFloat
)

type xlsxSheet struct {
	name string
	id   int
}

type xlsxHyperlink struct {
	cell string
	url  string
}

type streamingXLSX struct {
	ctx    context.Context
	zip    *zip.Writer
	sheets []xlsxSheet
}

type streamingSheet struct {
	workbook   *streamingXLSX
	writer     *bufio.Writer
	id         int
	row        int
	colNames   []string
	rowBuf     []byte
	hyperlinks []xlsxHyperlink
}

func writeAllIndicatorsWorkbook(ctx context.Context, writer io.Writer, sources AllIndicatorsSources) error {
	sources, closeSources, err := prepareAllIndicatorsSources(ctx, sources)
	if err != nil {
		return fmt.Errorf("prepare all-indicators sources: %w", err)
	}
	defer func() { _ = closeSources() }()
	if sources.spoolContext != nil {
		ctx = sources.spoolContext
	}

	workbook := newStreamingXLSX(ctx, writer)
	if err = writeSheetSeries(ctx, workbook, sheetContractDiff, contractDiffRowsPerSheet, []string{
		"ID", "Первый договор", "Ссылка первый", "Финальный договор", "Ссылка финальный",
		"Начальная сумма", "Финальная сумма", "Разница суммы контракта в %",
		"БИН Заказчика", "БИН Исполнителя", "Количество доп. соглашений",
		"Дата заключения последнего договора",
	}, sources.ContractDiffs, buildContractDiffRow, []xlsxCellStyle{
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleCurrency, xlsxStyleCurrency, xlsxStyleFloat, xlsxStyleText, xlsxStyleText,
		xlsxStyleNumber, xlsxStyleText,
	}, map[int]bool{3: true, 5: true}); err != nil {
		return fmt.Errorf("stream contract diff sheets: %w", err)
	}
	if err = writeSheetSeries(ctx, workbook, sheetCustomerSupplier, dataRowsPerSheet, []string{
		"ID", "БИН Заказчика", "БИН Исполнителя", "Количество общих сделок",
		"Процент общих сделок у заказчика %", "Процент общих сделок у поставщика %",
	}, sources.CustomerSupplierPairs, buildCustomerSupplierPairRow, []xlsxCellStyle{
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleNumber,
		xlsxStyleFloat, xlsxStyleFloat,
	}, nil); err != nil {
		return fmt.Errorf("stream partnership sheets: %w", err)
	}
	if err = writeSheetSeries(ctx, workbook, sheetProblematic, dataRowsPerSheet, []string{
		"ID", "Номер договора", "Дата создания договора", "Дата оплаты договора", "Сумма оплаты",
		"Типа актов", "Фактическое торговое наименование", "БИН Заказчика", "БИН Исполнителя",
		"Дата заключения последнего договора",
	}, sources.ProblematicContracts, buildProblematicContractRow, []xlsxCellStyle{
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleFloat,
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText,
	}, nil); err != nil {
		return fmt.Errorf("stream accelerated payment sheets: %w", err)
	}

	dumpingHeaders := []string{
		"ID", "Ссылка", "Номер договора", "Процент демпинга %", "Запланированная сумма",
		"Сумма договора", "Фактическое торговое наименование", "БИН Заказчика",
		"БИН Исполнителя", "Регион", "Год", "Дата создания",
		"Дата заключения последнего договора",
	}
	dumpingStyles := []xlsxCellStyle{
		xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleFloat, xlsxStyleCurrency,
		xlsxStyleCurrency, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText,
		xlsxStyleNumber, xlsxStyleText, xlsxStyleText,
	}
	if err = writeSheetSeries(ctx, workbook, sheetDumpingContracts, dumpingRowsPerSheet, dumpingHeaders,
		sources.DumpingContracts, func(item analysis.DumpingContract) []any {
			return buildDumpingContractRowGeneric(&item)
		}, dumpingStyles, map[int]bool{2: true}); err != nil {
		return fmt.Errorf("stream dumping sheets: %w", err)
	}
	if err = writeSheetSeries(ctx, workbook, sheetMinimalDumpingContract, dumpingRowsPerSheet, dumpingHeaders,
		sources.MinimalDumpingContracts, func(item analysis.MinimalDumpingContract) []any {
			return buildDumpingContractRowGeneric(&item)
		}, dumpingStyles, map[int]bool{2: true}); err != nil {
		return fmt.Errorf("stream minimal dumping sheets: %w", err)
	}
	if err = writeSheetSeries(ctx, workbook, sheetContracts, dataRowsPerSheet, getContractHeaders(),
		sources.Contracts, buildContractRow, []xlsxCellStyle{
			xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleCurrency,
			xlsxStyleCurrency, xlsxStyleText, xlsxStyleText, xlsxStyleNumber, xlsxStyleText,
			xlsxStyleText, xlsxStyleText, xlsxStyleText, xlsxStyleNumber, xlsxStyleText,
		}, nil); err != nil {
		return fmt.Errorf("stream contract sheets: %w", err)
	}
	if err = writeSheetSeries(ctx, workbook, sheetPaymentsBase, dataRowsPerSheet,
		[]string{"Contract ID", "Дата оплаты", "Сумма оплаты"}, sources.ContractPayments,
		func(payment contract.Payment) []any {
			return []any{payment.ContractID, payment.PayDate, payment.PaySum}
		},
		[]xlsxCellStyle{xlsxStyleText, xlsxStyleText, xlsxStyleCurrency}, nil); err != nil {
		return fmt.Errorf("stream payment sheets: %w", err)
	}
	if err = workbook.Close(); err != nil {
		return fmt.Errorf("close workbook: %w", err)
	}
	if err = closeSources(); err != nil {
		return fmt.Errorf("close all-indicators sources: %w", err)
	}
	closeSources = func() error { return nil }
	return nil
}

func newStreamingXLSX(ctx context.Context, writer io.Writer) *streamingXLSX {
	zw := zip.NewWriter(&contextWriter{ctx: ctx, writer: writer})
	// BestSpeed compresses repetitive worksheet XML ~3-5x faster CPU with only
	// modest size growth, keeping exports fast under container CPU limits.
	zw.RegisterCompressor(zip.Deflate, func(out io.Writer) (io.WriteCloser, error) {
		return flate.NewWriter(out, flate.BestSpeed)
	})
	return &streamingXLSX{ctx: ctx, zip: zw}
}

func writeSheetSeries[T any](
	ctx context.Context,
	workbook *streamingXLSX,
	baseSheet string,
	maxDataRows int,
	headers []string,
	source func(context.Context, func([]T) error) error,
	buildRow func(T) []any,
	styles []xlsxCellStyle,
	hyperlinkColumns map[int]bool,
) error {
	if source == nil {
		return fmt.Errorf("source for %s is nil", baseSheet)
	}
	var sheet *streamingSheet
	sheetIndex := 0
	finishSheet := func() error {
		if sheet == nil {
			return nil
		}
		err := sheet.Close()
		sheet = nil
		return err
	}
	startSheet := func() error {
		var err error
		sheetIndex++
		sheet, err = workbook.NewSheet(baseSheet+"_"+strconv.Itoa(sheetIndex), headers)
		return err
	}
	err := source(ctx, func(batch []T) error {
		for _, item := range batch {
			if err := ctx.Err(); err != nil {
				return err
			}
			if sheet == nil {
				if err := startSheet(); err != nil {
					return err
				}
			} else if sheet.row-1 == maxDataRows {
				if err := finishSheet(); err != nil {
					return err
				}
				if err := startSheet(); err != nil {
					return err
				}
			}
			values := buildRow(item)
			if len(values) != len(styles) {
				return fmt.Errorf("sheet %s row has %d columns, want %d", baseSheet, len(values), len(styles))
			}
			if err := sheet.WriteRow(values, styles, hyperlinkColumns); err != nil {
				return err
			}
		}
		return nil
	})
	return errors.Join(err, finishSheet())
}

func (w *streamingXLSX) NewSheet(name string, headers []string) (*streamingSheet, error) {
	if err := w.ctx.Err(); err != nil {
		return nil, err
	}
	id := len(w.sheets) + 1
	entry, err := w.zip.CreateHeader(&zip.FileHeader{Name: "xl/worksheets/sheet" + strconv.Itoa(id) + ".xml", Method: zip.Deflate})
	if err != nil {
		return nil, fmt.Errorf("create sheet %s: %w", name, err)
	}
	buffered := bufio.NewWriterSize(entry, 64*1024)
	colNames := make([]string, len(headers))
	for i := range headers {
		colNames[i] = columnName(i + 1)
	}
	sheet := &streamingSheet{
		workbook: w,
		writer:   buffered,
		id:       id,
		colNames: colNames,
		rowBuf:   make([]byte, 0, 2048),
	}
	if _, err = buffered.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">`); err != nil {
		return nil, err
	}
	if len(headers) > 0 {
		if _, err = buffered.WriteString(`<cols>`); err != nil {
			return nil, err
		}
		for index, header := range headers {
			width := max(float64(len([]rune(header))+ColumnPadding), float64(MinColumnWidth))
			if _, err = fmt.Fprintf(buffered, `<col min="%d" max="%d" width="%.2f" customWidth="1"/>`, index+1, index+1, width); err != nil {
				return nil, err
			}
		}
		if _, err = buffered.WriteString(`</cols>`); err != nil {
			return nil, err
		}
	}
	if _, err = buffered.WriteString(`<sheetData>`); err != nil {
		return nil, err
	}
	w.sheets = append(w.sheets, xlsxSheet{name: name, id: id})
	if err = sheet.WriteRow(stringValues(headers), makeStyles(len(headers), xlsxStyleGeneral), nil); err != nil {
		return nil, err
	}
	return sheet, nil
}

func (s *streamingSheet) colName(index int) string {
	for len(s.colNames) <= index {
		s.colNames = append(s.colNames, columnName(len(s.colNames)+1))
	}
	return s.colNames[index]
}

func (s *streamingSheet) WriteRow(values []any, styles []xlsxCellStyle, hyperlinkColumns map[int]bool) error {
	if err := s.workbook.ctx.Err(); err != nil {
		return err
	}
	s.row++
	buf := s.rowBuf[:0]
	buf = append(buf, `<row r="`...)
	buf = strconv.AppendInt(buf, int64(s.row), 10)
	buf = append(buf, `">`...)
	for index, value := range values {
		col := s.colName(index)
		buf = appendXLSXCell(buf, col, s.row, styles[index], value)
		if hyperlinkColumns[index+1] {
			if url, ok := value.(string); ok && (strings.HasPrefix(url, "https://") || strings.HasPrefix(url, "http://")) {
				s.hyperlinks = append(s.hyperlinks, xlsxHyperlink{cell: col + strconv.Itoa(s.row), url: url})
			}
		}
	}
	buf = append(buf, `</row>`...)
	s.rowBuf = buf
	_, err := s.writer.Write(buf)
	return err
}

func (s *streamingSheet) Close() error {
	if _, err := s.writer.WriteString(`</sheetData>`); err != nil {
		return err
	}
	if len(s.hyperlinks) > 0 {
		if _, err := s.writer.WriteString(`<hyperlinks>`); err != nil {
			return err
		}
		for index, link := range s.hyperlinks {
			if _, err := fmt.Fprintf(s.writer, `<hyperlink ref="%s" r:id="rId%d"/>`, link.cell, index+1); err != nil {
				return err
			}
		}
		if _, err := s.writer.WriteString(`</hyperlinks>`); err != nil {
			return err
		}
	}
	if _, err := s.writer.WriteString(`</worksheet>`); err != nil {
		return err
	}
	if err := s.writer.Flush(); err != nil {
		return err
	}
	if len(s.hyperlinks) == 0 {
		return nil
	}
	rels, err := s.workbook.zip.CreateHeader(&zip.FileHeader{Name: "xl/worksheets/_rels/sheet" + strconv.Itoa(s.id) + ".xml.rels", Method: zip.Deflate})
	if err != nil {
		return err
	}
	if _, err = io.WriteString(rels, `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`); err != nil {
		return err
	}
	for index, link := range s.hyperlinks {
		if _, err = fmt.Fprintf(rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink" Target="%s" TargetMode="External"/>`, index+1, escapeXML(link.url)); err != nil {
			return err
		}
	}
	_, err = io.WriteString(rels, `</Relationships>`)
	return err
}

func (w *streamingXLSX) Close() error {
	if err := w.ctx.Err(); err != nil {
		return err
	}
	if len(w.sheets) == 0 {
		sheet, err := w.NewSheet(defaultSheetName, nil)
		if err != nil {
			return err
		}
		if err = sheet.Close(); err != nil {
			return err
		}
	}
	if err := w.writePackageMetadata(); err != nil {
		return err
	}
	return w.zip.Close()
}

func (w *streamingXLSX) writePackageMetadata() error {
	entries := []struct {
		name string
		body string
	}{
		{"[Content_Types].xml", w.contentTypesXML()},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", w.workbookXML()},
		{"xl/_rels/workbook.xml.rels", w.workbookRelsXML()},
		{"xl/styles.xml", xlsxStylesXML},
	}
	for _, entry := range entries {
		writer, err := w.zip.CreateHeader(&zip.FileHeader{Name: entry.name, Method: zip.Deflate})
		if err != nil {
			return err
		}
		if _, err = io.WriteString(writer, entry.body); err != nil {
			return err
		}
	}
	return nil
}

func (w *streamingXLSX) contentTypesXML() string {
	var body strings.Builder
	body.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>`)
	for _, sheet := range w.sheets {
		fmt.Fprintf(&body, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, sheet.id)
	}
	body.WriteString(`</Types>`)
	return body.String()
}

func (w *streamingXLSX) workbookXML() string {
	var body strings.Builder
	body.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`)
	for _, sheet := range w.sheets {
		fmt.Fprintf(&body, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, escapeXML(sheet.name), sheet.id, sheet.id)
	}
	body.WriteString(`</sheets></workbook>`)
	return body.String()
}

func (w *streamingXLSX) workbookRelsXML() string {
	var body strings.Builder
	body.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	for _, sheet := range w.sheets {
		fmt.Fprintf(&body, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, sheet.id, sheet.id)
	}
	fmt.Fprintf(&body, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`, len(w.sheets)+1)
	return body.String()
}

func writeXLSXCell(writer io.Writer, reference string, style xlsxCellStyle, value any) error {
	var buf []byte
	buf = append(buf, `<c r="`...)
	buf = append(buf, reference...)
	buf = append(buf, `" s="`...)
	buf = strconv.AppendInt(buf, int64(style), 10)
	buf = appendXLSXCellBody(buf, style, value)
	_, err := writer.Write(buf)
	return err
}

func appendXLSXCell(dst []byte, col string, row int, style xlsxCellStyle, value any) []byte {
	dst = append(dst, `<c r="`...)
	dst = append(dst, col...)
	dst = strconv.AppendInt(dst, int64(row), 10)
	dst = append(dst, `" s="`...)
	dst = strconv.AppendInt(dst, int64(style), 10)
	return appendXLSXCellBody(dst, style, value)
}

func appendXLSXCellBody(dst []byte, style xlsxCellStyle, value any) []byte {
	if value == nil {
		return append(dst, `"/>`...)
	}

	// Fast-path common pointer and scalar types to avoid reflect.ValueOf per cell.
	switch typed := value.(type) {
	case string:
		if style != xlsxStyleText {
			if _, err := strconv.ParseFloat(typed, 64); err == nil {
				dst = append(dst, `"><v>`...)
				dst = append(dst, typed...)
				return append(dst, `</v></c>`...)
			}
		}
		return appendInlineStrCell(dst, typed)
	case *string:
		if typed == nil {
			return append(dst, `"/>`...)
		}
		return appendXLSXCellValue(dst, style, *typed)
	case int:
		return appendIntCell(dst, style, int64(typed))
	case int32:
		return appendIntCell(dst, style, int64(typed))
	case int64:
		return appendIntCell(dst, style, typed)
	case *int:
		if typed == nil {
			return append(dst, `"/>`...)
		}
		return appendIntCell(dst, style, int64(*typed))
	case *int32:
		if typed == nil {
			return append(dst, `"/>`...)
		}
		return appendIntCell(dst, style, int64(*typed))
	case *int64:
		if typed == nil {
			return append(dst, `"/>`...)
		}
		return appendIntCell(dst, style, *typed)
	case float64:
		return appendFloatCell(dst, style, typed, 64)
	case *float64:
		if typed == nil {
			return append(dst, `"/>`...)
		}
		return appendFloatCell(dst, style, *typed, 64)
	case float32:
		return appendFloatCell(dst, style, float64(typed), 32)
	case *float32:
		if typed == nil {
			return append(dst, `"/>`...)
		}
		return appendFloatCell(dst, style, float64(*typed), 32)
	case bool:
		return appendInlineStrCell(dst, strconv.FormatBool(typed))
	}

	// An optional value is its pointee: printing the pointer would put a memory
	// address in the sheet.
	if reflected := reflect.ValueOf(value); reflected.Kind() == reflect.Pointer {
		if reflected.IsNil() {
			return append(dst, `"/>`...)
		}
		value = reflected.Elem().Interface()
	}
	return appendXLSXCellValue(dst, style, value)
}

func appendXLSXCellValue(dst []byte, style xlsxCellStyle, value any) []byte {
	if style != xlsxStyleText {
		if number, ok := xlsxNumber(value); ok {
			dst = append(dst, `"><v>`...)
			dst = append(dst, number...)
			return append(dst, `</v></c>`...)
		}
	}
	if s, ok := value.(string); ok {
		return appendInlineStrCell(dst, s)
	}
	return appendInlineStrCell(dst, fmt.Sprint(value))
}

func appendIntCell(dst []byte, style xlsxCellStyle, number int64) []byte {
	if style != xlsxStyleText {
		dst = append(dst, `"><v>`...)
		dst = strconv.AppendInt(dst, number, 10)
		return append(dst, `</v></c>`...)
	}
	dst = append(dst, `" t="inlineStr"><is><t xml:space="preserve">`...)
	dst = strconv.AppendInt(dst, number, 10)
	return append(dst, `</t></is></c>`...)
}

func appendFloatCell(dst []byte, style xlsxCellStyle, number float64, bitSize int) []byte {
	if style != xlsxStyleText && !math.IsNaN(number) && !math.IsInf(number, 0) {
		dst = append(dst, `"><v>`...)
		dst = strconv.AppendFloat(dst, number, 'f', -1, bitSize)
		return append(dst, `</v></c>`...)
	}
	return appendInlineStrCell(dst, strconv.FormatFloat(number, 'g', -1, bitSize))
}

func appendInlineStrCell(dst []byte, value string) []byte {
	dst = append(dst, `" t="inlineStr"><is><t xml:space="preserve">`...)
	dst = appendEscapedXML(dst, value)
	return append(dst, `</t></is></c>`...)
}

func appendEscapedXML(dst []byte, value string) []byte {
	start := 0
	for i := 0; i < len(value); i++ {
		var esc string
		switch value[i] {
		case '&':
			esc = "&amp;"
		case '<':
			esc = "&lt;"
		case '>':
			esc = "&gt;"
		case '"':
			esc = "&#34;"
		case '\'':
			esc = "&#39;"
		case '\t':
			esc = "&#x9;"
		case '\n':
			esc = "&#xA;"
		case '\r':
			esc = "&#xD;"
		default:
			if value[i] < 0x20 {
				esc = "\uFFFD"
				break
			}
			continue
		}
		dst = append(dst, value[start:i]...)
		dst = append(dst, esc...)
		start = i + 1
	}
	return append(dst, value[start:]...)
}

func xlsxNumber(value any) (string, bool) {
	switch number := value.(type) {
	case int:
		return strconv.Itoa(number), true
	case int8:
		return strconv.FormatInt(int64(number), 10), true
	case int16:
		return strconv.FormatInt(int64(number), 10), true
	case int32:
		return strconv.FormatInt(int64(number), 10), true
	case int64:
		return strconv.FormatInt(number, 10), true
	case uint:
		return strconv.FormatUint(uint64(number), 10), true
	case uint8:
		return strconv.FormatUint(uint64(number), 10), true
	case uint16:
		return strconv.FormatUint(uint64(number), 10), true
	case uint32:
		return strconv.FormatUint(uint64(number), 10), true
	case uint64:
		return strconv.FormatUint(number, 10), true
	case float32:
		value := float64(number)
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return "", false
		}
		return strconv.FormatFloat(value, 'f', -1, 32), true
	case float64:
		if math.IsNaN(number) || math.IsInf(number, 0) {
			return "", false
		}
		return strconv.FormatFloat(number, 'f', -1, 64), true
	case string:
		if _, err := strconv.ParseFloat(number, 64); err == nil {
			return number, true
		}
	}
	if stringer, ok := value.(fmt.Stringer); ok {
		number := stringer.String()
		if _, err := strconv.ParseFloat(number, 64); err == nil {
			return number, true
		}
	}
	return "", false
}

func stringValues(values []string) []any {
	result := make([]any, len(values))
	for index := range values {
		result[index] = values[index]
	}
	return result
}

func makeStyles(count int, style xlsxCellStyle) []xlsxCellStyle {
	result := make([]xlsxCellStyle, count)
	for index := range result {
		result[index] = style
	}
	return result
}

func columnName(column int) string {
	var name [8]byte
	position := len(name)
	for column > 0 {
		column--
		position--
		name[position] = byte('A' + column%26)
		column /= 26
	}
	return string(name[position:])
}

func escapeXML(value string) string {
	var escaped strings.Builder
	_ = xml.EscapeText(&escaped, []byte(value))
	return escaped.String()
}

type contextWriter struct {
	ctx    context.Context
	writer io.Writer
}

func (w *contextWriter) Write(data []byte) (int, error) {
	if err := w.ctx.Err(); err != nil {
		return 0, err
	}
	return w.writer.Write(data)
}

const xlsxStylesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><numFmts count="1"><numFmt numFmtId="164" formatCode="#,##0.00"/></numFmts><fonts count="1"><font><sz val="11"/><name val="Calibri"/><family val="2"/></font></fonts><fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills><borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs><cellXfs count="5"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/><xf numFmtId="49" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/><xf numFmtId="164" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/><xf numFmtId="1" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/><xf numFmtId="2" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/></cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`
