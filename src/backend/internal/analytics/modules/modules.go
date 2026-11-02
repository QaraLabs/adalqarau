// Package modules lists every module of a build.
package modules

import (
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/acceleratedpayments"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/anomalousprepayment"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/anomalousprices"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/contractfragmentation"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/contractsumincrease"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/directawardconcentration"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/duplicateplancosts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/jointbidders"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/minimaldumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/multisupplierfragmentation"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/partnershipintensity"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/paymentwithoutact"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/repeatedneed"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/seasonalyearendspike"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/sharedsuppliercontacts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/superdumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/suspiciouscontracts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/unitquantityanomalies"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/companyindicatorcounts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/companyrisk"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/companysearch"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/facts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/indicatorcounts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/marketstats"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/partnershipbytrademethod"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/tendercompetition"
)

// All returns every module in an order that satisfies their requirements: a
// module appears after the modules it requires.
func All() []module.Module {
	return []module.Module{
		facts.Module,
		superdumping.Module,
		minimaldumping.Module,
		acceleratedpayments.Module,
		contractsumincrease.Module,
		partnershipintensity.Module,
		contractfragmentation.Module,
		directawardconcentration.Module,
		repeatedneed.Module,
		multisupplierfragmentation.Module,
		paymentwithoutact.Module,
		sharedsuppliercontacts.Module,
		anomalousprepayment.Module,
		seasonalyearendspike.Module,
		duplicateplancosts.Module,
		unitquantityanomalies.Module,
		anomalousprices.Module,
		jointbidders.Module,
		// Scoring reads the indicators above, so it comes after them.
		suspiciouscontracts.Module,
		// Signal counts read every indicator above.
		indicatorcounts.Module,
		companyindicatorcounts.Module,
		// Company risk reads the scores and the score history.
		companyrisk.Module,
		// The company search reads the counts and the risk.
		companysearch.Module,
		// Projections of facts for the home page and visualizations.
		marketstats.Module,
		tendercompetition.Module,
		partnershipbytrademethod.Module,
	}
}

// Validate checks every declaration and that names are unique and
// requirements point backwards in the list.
func Validate(all []module.Module) error {
	seenModules := make(map[string]bool, len(all))
	seenTables := make(map[string]string)
	for _, m := range all {
		if err := m.Validate(); err != nil {
			return err
		}
		if seenModules[m.Name] {
			return fmt.Errorf("duplicate module %q", m.Name)
		}
		for _, required := range m.Requires {
			if !seenModules[required] {
				return fmt.Errorf("module %s requires %s, which is not listed before it", m.Name, required)
			}
		}
		seenModules[m.Name] = true
		for _, table := range m.Tables {
			if owner, taken := seenTables[table.Name]; taken {
				return fmt.Errorf("table %s is declared by both %s and %s", table.Name, owner, m.Name)
			}
			seenTables[table.Name] = m.Name
		}
	}
	return nil
}
