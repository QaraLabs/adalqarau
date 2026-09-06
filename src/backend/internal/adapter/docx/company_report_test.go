package docx

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	companyindicatorsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompanyReportRenderer(t *testing.T) {
	t.Parallel()

	output, err := NewCompanyReportRenderer().RenderCompanyReport(companyindicatorsservice.CompanyReportDocument{
		Year:    2024,
		Company: &company.Company{BIN: "000000000001", FullNameRu: "Test Company"},
		Summary: &companyindicatorsmodel.IndicatorSummary{DumpingContractsCount: 2},
		Author:  "tester",
		Indicators: []companyindicatorsmodel.IndicatorType{
			companyindicatorsmodel.IndicatorSuperDumping,
		},
		GeneratedAt: time.Date(2026, time.September, 1, 12, 30, 0, 0, time.UTC),
	})

	require.NoError(t, err)
	require.Greater(t, len(output), 4)
	assert.Equal(t, []byte("PK"), output[:2])
}

func TestIndicatorCount(t *testing.T) {
	t.Parallel()

	summary := &companyindicatorsmodel.IndicatorSummary{
		DumpingContractsCount: 3,
		IndicatorStats: []companyindicatorsmodel.IndicatorSummaryStat{{
			IndicatorType: companyindicatorsmodel.IndicatorRepeatedNeed, SelectedYearCount: 5,
		}},
	}
	assert.Equal(t, int32(3), indicatorCount(summary, companyindicatorsmodel.IndicatorSuperDumping))
	assert.Equal(t, int32(5), indicatorCount(summary, companyindicatorsmodel.IndicatorRepeatedNeed))
	assert.Zero(t, indicatorCount(nil, companyindicatorsmodel.IndicatorSuperDumping))
}

func TestCompanyReportRenderer_EmptyReportIncludesFinancialYear(t *testing.T) {
	t.Parallel()

	output, err := NewCompanyReportRenderer().RenderCompanyReport(companyindicatorsservice.CompanyReportDocument{
		Year:        2024,
		Summary:     &companyindicatorsmodel.IndicatorSummary{},
		Indicators:  []companyindicatorsmodel.IndicatorType{companyindicatorsmodel.IndicatorSuperDumping},
		GeneratedAt: time.Date(2026, time.September, 1, 12, 30, 0, 0, time.UTC),
	})
	require.NoError(t, err)

	archive, err := zip.NewReader(bytes.NewReader(output), int64(len(output)))
	require.NoError(t, err)
	document, err := archive.Open("word/document.xml")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, document.Close()) })
	xml, err := io.ReadAll(document)
	require.NoError(t, err)
	assert.Contains(t, string(xml), "Финансовый год: 2024")
	assert.Contains(t, string(xml), "Дата формирования: 2026-09-01 12:30")
	assert.Contains(t, string(xml), "По компании не найдено детальных вхождений индикаторов.")
}
