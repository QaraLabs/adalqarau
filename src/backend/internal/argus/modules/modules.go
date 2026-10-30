// Package modules lists every module of a build.
package modules

import (
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/acceleratedpayments"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/anomalousprepayment"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/anomalousprices"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/contractfragmentation"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/contractsumincrease"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/directawardconcentration"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/duplicateplancosts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/jointbidders"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/minimaldumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/multisupplierfragmentation"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/partnershipintensity"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/paymentwithoutact"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/repeatedneed"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/seasonalyearendspike"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/sharedsuppliercontacts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/superdumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/suspiciouscontracts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/unitquantityanomalies"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/projections/companyindicatorcounts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/projections/companyrisk"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/projections/companysearch"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/projections/facts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/projections/indicatorcounts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/projections/marketstats"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/projections/partnershipbytrademethod"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/projections/tendercompetition"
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
