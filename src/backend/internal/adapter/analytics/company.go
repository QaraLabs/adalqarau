package analytics

// CompanyReads serves the company pages and the company search: the rows of
// every indicator a company appears in, its signal counts, and its risk.
type CompanyReads struct {
	*CompanyAppearanceReads
	*CompanyCountReads
	*CompanyRiskReads
}

// CompanyReads returns the company pages' read adapter.
func (c *Client) CompanyReads() *CompanyReads {
	return &CompanyReads{
		CompanyAppearanceReads: c.CompanyAppearanceReads(),
		CompanyCountReads:      c.CompanyCountReads(),
		CompanyRiskReads:       c.CompanyRiskReads(),
	}
}
