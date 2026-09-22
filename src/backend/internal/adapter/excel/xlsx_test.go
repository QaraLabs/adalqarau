package excel

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
)

type testXLSX struct {
	files  map[string][]byte
	sheets []testXLSXSheet
}

type testXLSXSheet struct {
	Name string
	Path string
}

type testXLSXWorkbookXML struct {
	Sheets []struct {
		Name string `xml:"name,attr"`
		ID   string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
	} `xml:"sheets>sheet"`
}

type testXLSXRelationships struct {
	Relationships []struct {
		ID     string `xml:"Id,attr"`
		Target string `xml:"Target,attr"`
	} `xml:"Relationship"`
}

type testXLSXWorksheet struct {
	Rows []struct {
		Cells []testXLSXCell `xml:"c"`
	} `xml:"sheetData>row"`
	Links []struct {
		Ref string `xml:"ref,attr"`
		ID  string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
	} `xml:"hyperlinks>hyperlink"`
}

type testXLSXCell struct {
	Ref   string `xml:"r,attr"`
	Style int    `xml:"s,attr"`
	Type  string `xml:"t,attr"`
	Value string `xml:"v"`
	Text  string `xml:"is>t"`
}

func openTestXLSX(t testing.TB, reader io.Reader) *testXLSX {
	t.Helper()
	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read xlsx: %v", err)
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("open xlsx: %v", err)
	}
	files := make(map[string][]byte, len(archive.File))
	for _, file := range archive.File {
		body, readErr := func() ([]byte, error) {
			opened, openErr := file.Open()
			if openErr != nil {
				return nil, openErr
			}
			defer opened.Close()
			return io.ReadAll(opened)
		}()
		if readErr != nil {
			t.Fatalf("read %s: %v", file.Name, readErr)
		}
		files[file.Name] = body
	}
	var workbook testXLSXWorkbookXML
	if unmarshalErr := xml.Unmarshal(files["xl/workbook.xml"], &workbook); unmarshalErr != nil {
		t.Fatalf("parse workbook: %v", unmarshalErr)
	}
	var relationships testXLSXRelationships
	if unmarshalErr := xml.Unmarshal(files["xl/_rels/workbook.xml.rels"], &relationships); unmarshalErr != nil {
		t.Fatalf("parse workbook relationships: %v", unmarshalErr)
	}
	paths := make(map[string]string, len(relationships.Relationships))
	for _, relationship := range relationships.Relationships {
		paths[relationship.ID] = "xl/" + strings.TrimPrefix(relationship.Target, "/")
	}
	result := &testXLSX{files: files}
	for _, sheet := range workbook.Sheets {
		result.sheets = append(result.sheets, testXLSXSheet{Name: sheet.Name, Path: paths[sheet.ID]})
	}
	return result
}

func (w *testXLSX) sheetList() []string {
	result := make([]string, len(w.sheets))
	for i, sheet := range w.sheets {
		result[i] = sheet.Name
	}
	return result
}

func (w *testXLSX) worksheet(name string) (testXLSXWorksheet, error) {
	for _, sheet := range w.sheets {
		if sheet.Name != name {
			continue
		}
		var worksheet testXLSXWorksheet
		if err := xml.Unmarshal(w.files[sheet.Path], &worksheet); err != nil {
			return worksheet, fmt.Errorf("parse sheet %s: %w", name, err)
		}
		return worksheet, nil
	}
	return testXLSXWorksheet{}, fmt.Errorf("sheet %q not found", name)
}

func (w *testXLSX) rows(name string) ([][]string, error) {
	worksheet, err := w.worksheet(name)
	if err != nil {
		return nil, err
	}
	result := make([][]string, 0, len(worksheet.Rows))
	for _, row := range worksheet.Rows {
		values := make([]string, 0, len(row.Cells))
		for _, cell := range row.Cells {
			for len(values) < columnIndex(cell.Ref) {
				values = append(values, "")
			}
			values[columnIndex(cell.Ref)-1] = cellValue(cell)
		}
		result = append(result, values)
	}
	return result, nil
}

func (w *testXLSX) cell(name, reference string) (testXLSXCell, error) {
	worksheet, err := w.worksheet(name)
	if err != nil {
		return testXLSXCell{}, err
	}
	for _, row := range worksheet.Rows {
		for _, cell := range row.Cells {
			if cell.Ref == reference {
				return cell, nil
			}
		}
	}
	return testXLSXCell{}, fmt.Errorf("cell %s!%s not found", name, reference)
}

func (w *testXLSX) hyperlink(name, reference string) (bool, string, error) {
	worksheet, err := w.worksheet(name)
	if err != nil {
		return false, "", err
	}
	var relationID string
	for _, link := range worksheet.Links {
		if link.Ref == reference {
			relationID = link.ID
			break
		}
	}
	if relationID == "" {
		return false, "", nil
	}
	path := "xl/worksheets/_rels/" + strings.TrimPrefix(strings.TrimPrefix(w.sheetPath(name), "xl/worksheets/"), "/") + ".rels"
	var relationships testXLSXRelationships
	if unmarshalErr := xml.Unmarshal(w.files[path], &relationships); unmarshalErr != nil {
		return false, "", unmarshalErr
	}
	for _, relationship := range relationships.Relationships {
		if relationship.ID == relationID {
			return true, relationship.Target, nil
		}
	}
	return false, "", fmt.Errorf("relationship %q not found", relationID)
}

func (w *testXLSX) sheetPath(name string) string {
	for _, sheet := range w.sheets {
		if sheet.Name == name {
			return sheet.Path
		}
	}
	return ""
}

func cellValue(cell testXLSXCell) string {
	if cell.Type == "inlineStr" {
		return cell.Text
	}
	if cell.Style == int(xlsxStyleCurrency) || cell.Style == int(xlsxStyleFloat) {
		if number, err := strconv.ParseFloat(cell.Value, 64); err == nil {
			return fmt.Sprintf("%.2f", number)
		}
	}
	return cell.Value
}

func columnIndex(reference string) int {
	column := strings.TrimRight(reference, "0123456789")
	result := 0
	for _, character := range column {
		result = result*26 + int(character-'A'+1)
	}
	return result
}

func (w *testXLSX) cellValue(name, reference string) (string, error) {
	cell, err := w.cell(name, reference)
	if err != nil {
		return "", err
	}
	return cellValue(cell), nil
}

func (w *testXLSX) cellStyle(name, reference string) (int, error) {
	cell, err := w.cell(name, reference)
	if err != nil {
		return 0, err
	}
	return cell.Style, nil
}
