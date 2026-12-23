package sharedsuppliercontacts_test

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/sharedsuppliercontacts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// created is when the fixture contracts were created: noon in Almaty.
var created = time.Date(2025, 3, 1, 7, 0, 0, 0, time.UTC)

func stamp(at time.Time) *timestamppb.Timestamp { return timestamppb.New(at) }

// world collects the facts of a test. Every contract gets its own customer,
// so two suppliers have a customer in common only when a test says so.
type world struct {
	contracts []*analyticsv1.ContractSnapshot
	tenders   []*analyticsv1.TenderSnapshot
}

// bin is the BIN of supplier n of a scenario.
func bin(scenario, n int) string { return fmt.Sprintf("2%05d%06d", scenario, n) }

// contract adds a root contract of the supplier and returns it for changes.
func (w *world) contract(supplierBIN string, change func(*analyticsv1.ContractSnapshot)) *analyticsv1.ContractSnapshot {
	id := int64(len(w.contracts) + 1)
	customer := fmt.Sprintf("1%011d", id)
	snapshot := &analyticsv1.ContractSnapshot{
		Contract: &analyticsv1.Contract{
			Id: id, RootId: id, LastUpdateDate: stamp(created), Crdate: stamp(created),
			ContractSum: 100_000, FinYear: 2025, RegionId: 7,
			CustomerBin: customer, SupplierBin: supplierBIN,
			FaktTradeName: "Открытый конкурс", TrdBuyId: 9000 + id, TrdBuyNumberAnno: fmt.Sprintf("ANNO-%d", id),
		},
		Customer: &analyticsv1.Company{Pid: id, Bin: customer, NameRu: "Заказчик"},
		Supplier: &analyticsv1.Company{Pid: 1_000_000 + id, Bin: supplierBIN, NameRu: "ТОО " + supplierBIN},
	}
	if change != nil {
		change(snapshot)
	}
	w.contracts = append(w.contracts, snapshot)
	return snapshot
}

// tender adds a tender the given suppliers applied to.
func (w *world) tender(bins ...string) {
	id := int64(len(w.tenders) + 1)
	participants := make([]*analyticsv1.TenderParticipant, 0, len(bins))
	for i, supplierBIN := range bins {
		participants = append(participants, &analyticsv1.TenderParticipant{Id: id*100 + int64(i), SupplierBin: supplierBIN})
	}
	w.tenders = append(w.tenders, &analyticsv1.TenderSnapshot{TrdBuyId: 50_000 + id, Participants: participants})
}

func (w *world) compute(t *testing.T) *modtest.Built {
	t.Helper()
	return modtest.Run(t, modtest.Fixtures{Contracts: w.contracts, Tenders: w.tenders},
		modtest.Step{Module: sharedsuppliercontacts.Module})
}

func email(address string) func(*analyticsv1.ContractSnapshot) {
	return func(s *analyticsv1.ContractSnapshot) { s.Supplier.Email = address }
}

func phone(number string) func(*analyticsv1.ContractSnapshot) {
	return func(s *analyticsv1.ContractSnapshot) { s.Supplier.Phone = number }
}

func website(url string) func(*analyticsv1.ContractSnapshot) {
	return func(s *analyticsv1.ContractSnapshot) { s.Supplier.Website = url }
}

func address(text string) func(*analyticsv1.ContractSnapshot) {
	return func(s *analyticsv1.ContractSnapshot) { s.Contract.SupplierLegalAddress = text }
}

// amendmentOf turns the contract into a later record of another contract.
func amendmentOf(rootID int64, then func(*analyticsv1.ContractSnapshot)) func(*analyticsv1.ContractSnapshot) {
	return func(s *analyticsv1.ContractSnapshot) {
		s.Contract.RootId = rootID
		s.Contract.ParentId = rootID
		if then != nil {
			then(s)
		}
	}
}

// signal renders a signal as "supplier kind linked,linked" for comparison.
func signal(supplierBIN, kind string, linked ...string) string {
	return supplierBIN + " " + kind + " " + strings.Join(linked, ",")
}

// mutual lists the signals of a group in which every member is linked to
// every other one.
func mutual(kind string, members ...string) []string {
	signals := make([]string, 0, len(members))
	for _, member := range members {
		var others []string
		for _, other := range members {
			if other != member {
				others = append(others, other)
			}
		}
		signals = append(signals, signal(member, kind, others...))
	}
	return signals
}

// deleted marks the contract as deleted at the source.
func deleted(then func(*analyticsv1.ContractSnapshot)) func(*analyticsv1.ContractSnapshot) {
	return func(s *analyticsv1.ContractSnapshot) {
		s.Contract.Deleted = true
		then(s)
	}
}

func TestLinksSuppliersThatShareAContact(t *testing.T) {
	scenarios := []struct {
		name  string
		build func(w *world, n int) (want []string)
	}{
		{
			name: "a supplier with deleted contracts alone",
			build: func(w *world, n int) []string {
				w.contract(bin(n, 1), phone("77019990001"))
				w.contract(bin(n, 2), deleted(phone("77019990001")))
				return nil
			},
		},
		{
			name: "an address, and a common customer, of deleted contracts alone",
			build: func(w *world, n int) []string {
				customer := fmt.Sprintf("3%011d", n)
				of := func(text string) func(*analyticsv1.ContractSnapshot) {
					return func(s *analyticsv1.ContractSnapshot) {
						s.Contract.SupplierLegalAddress = text
						s.Contract.CustomerBin, s.Customer.Bin = customer, customer
					}
				}
				// One address, but the common customer is that of a deleted contract.
				w.contract(bin(n, 1), of("Deleted street 1"))
				w.contract(bin(n, 2), address("Deleted street 1"))
				w.contract(bin(n, 2), deleted(of("Deleted street 1")))
				// One customer, but the common address is that of a deleted contract.
				w.contract(bin(n, 3), of("Deleted street 2"))
				w.contract(bin(n, 4), of(""))
				w.contract(bin(n, 4), deleted(of("Deleted street 2")))
				return nil
			},
		},
		{
			name: "email regardless of case and spaces, and its domain",
			build: func(w *world, n int) []string {
				w.contract(bin(n, 1), email(" Office@Alpha.KZ "))
				w.contract(bin(n, 2), email("office@alpha.kz"))
				return append(mutual("email", bin(n, 1), bin(n, 2)), mutual("domain", bin(n, 1), bin(n, 2))...)
			},
		},
		{
			name: "different mailboxes of one domain",
			build: func(w *world, n int) []string {
				w.contract(bin(n, 1), email("sales@beta.kz"))
				w.contract(bin(n, 2), email("tender@beta.kz"))
				return mutual("domain", bin(n, 1), bin(n, 2))
			},
		},
		{
			name: "web site without scheme, www, path, or port",
			build: func(w *world, n int) []string {
				w.contract(bin(n, 1), website(" HTTPS://WWW.Gamma.kz/about/us "))
				w.contract(bin(n, 2), website("gamma.kz:8080"))
				w.contract(bin(n, 3), email("info@GAMMA.kz"))
				w.contract(bin(n, 4), website("shop.gamma.kz"))
				return mutual("domain", bin(n, 1), bin(n, 2), bin(n, 3))
			},
		},
		{
			name: "phone by its digits",
			build: func(w *world, n int) []string {
				w.contract(bin(n, 1), phone("+7 (701) 111-22-33"))
				w.contract(bin(n, 2), phone("77011112233"))
				return mutual("phone", bin(n, 1), bin(n, 2))
			},
		},
		{
			name: "phone of ten digits",
			build: func(w *world, n int) []string {
				w.contract(bin(n, 1), phone("701 222 33 44"))
				w.contract(bin(n, 2), phone("7012223344"))
				return mutual("phone", bin(n, 1), bin(n, 2))
			},
		},
		{
			name: "phones of nine and twelve digits are not numbers",
			build: func(w *world, n int) []string {
				w.contract(bin(n, 1), phone("701333445"))
				w.contract(bin(n, 2), phone("701333445"))
				w.contract(bin(n, 3), phone("770133344556"))
				w.contract(bin(n, 4), phone("770133344556"))
				return nil
			},
		},
		{
			name: "empty contacts link nobody",
			build: func(w *world, n int) []string {
				w.contract(bin(n, 1), email("  "))
				w.contract(bin(n, 2), email("  "))
				return nil
			},
		},
		{
			name: "a web site without a host links nobody",
			build: func(w *world, n int) []string {
				w.contract(bin(n, 1), website("http://"))
				w.contract(bin(n, 2), website("www."))
				w.contract(bin(n, 3), website(" https:///about "))
				return nil
			},
		},
		{
			name: "blank addresses with a customer in common link nobody",
			build: func(w *world, n int) []string {
				for i := 1; i <= 2; i++ {
					w.contract(bin(n, i), func(s *analyticsv1.ContractSnapshot) {
						s.Contract.SupplierLegalAddress = "  "
						s.Contract.CustomerBin = "199999999999"
					})
				}
				return nil
			},
		},
		{
			name: "ten suppliers are still a group",
			build: func(w *world, n int) []string {
				members := make([]string, 0, 10)
				for i := 1; i <= 10; i++ {
					members = append(members, bin(n, i))
					w.contract(bin(n, i), phone("7705000000"))
				}
				return mutual("phone", members...)
			},
		},
		{
			name: "eleven suppliers are a shared service",
			build: func(w *world, n int) []string {
				for i := 1; i <= 11; i++ {
					w.contract(bin(n, i), phone("7706000000"))
				}
				return nil
			},
		},
		{
			name: "a supplier with several contracts counts once",
			build: func(w *world, n int) []string {
				w.contract(bin(n, 1), phone("7707000000"))
				w.contract(bin(n, 1), phone("7707000000"))
				w.contract(bin(n, 2), phone("7707000000"))
				return mutual("phone", bin(n, 1), bin(n, 2))
			},
		},
		{
			name: "a company known only from an amendment is not a supplier",
			build: func(w *world, n int) []string {
				first := w.contract(bin(n, 1), phone("7708000000"))
				w.contract(bin(n, 2), phone("7708000000"))
				w.contract(bin(n, 3), amendmentOf(first.GetContract().GetId(), phone("7708000000")))
				return mutual("phone", bin(n, 1), bin(n, 2))
			},
		},
		{
			name: "address alone links nobody",
			build: func(w *world, n int) []string {
				w.contract(bin(n, 1), address("г. Алматы, ул. Абая 1"))
				w.contract(bin(n, 2), address("г. Алматы, ул. Абая 1"))
				return nil
			},
		},
		{
			name: "address with a tender in common, regardless of case and spacing",
			build: func(w *world, n int) []string {
				w.contract(bin(n, 1), address("  г. Алматы,   ул. Абая 2 "))
				w.contract(bin(n, 2), address("Г. АЛМАТЫ, УЛ.\tАБАЯ 2"))
				w.contract(bin(n, 3), address("г. Алматы, ул. Абая 2"))
				w.tender(bin(n, 1), bin(n, 2), bin(n+500, 9))
				w.tender(bin(n, 3))
				// The third supplier shares the address but no tender.
				return mutual("address", bin(n, 1), bin(n, 2))
			},
		},
		{
			name: "address, email, and web site between line breaks and tabs",
			build: func(w *world, n int) []string {
				w.contract(bin(n, 1), func(s *analyticsv1.ContractSnapshot) {
					address("\nг. Алматы,\r\nул. Абая 12\n")(s)
					email("\toffice@delta.kz\r\n")(s)
				})
				w.contract(bin(n, 2), func(s *analyticsv1.ContractSnapshot) {
					address("г. Алматы, ул. Абая 12")(s)
					email("office@delta.kz")(s)
				})
				w.contract(bin(n, 3), website("\n https://www.delta.kz\n"))
				w.tender(bin(n, 1), bin(n, 2))
				return slices.Concat(
					mutual("address", bin(n, 1), bin(n, 2)),
					mutual("email", bin(n, 1), bin(n, 2)),
					mutual("domain", bin(n, 1), bin(n, 2), bin(n, 3)),
				)
			},
		},
		{
			name: "address with a customer in common",
			build: func(w *world, n int) []string {
				customer := func(s *analyticsv1.ContractSnapshot) {
					s.Contract.CustomerBin = bin(n, 99)
					s.Contract.SupplierLegalAddress = "г. Алматы, ул. Абая 3"
				}
				w.contract(bin(n, 1), customer)
				w.contract(bin(n, 2), customer)
				return mutual("address", bin(n, 1), bin(n, 2))
			},
		},
		{
			name: "address with only an unnamed customer in common",
			build: func(w *world, n int) []string {
				unnamed := func(s *analyticsv1.ContractSnapshot) {
					s.Contract.CustomerBin = ""
					s.Contract.SupplierLegalAddress = "г. Алматы, ул. Абая 4"
				}
				w.contract(bin(n, 1), unnamed)
				w.contract(bin(n, 2), unnamed)
				return nil
			},
		},
		{
			name: "address with a customer in common only through an amendment",
			build: func(w *world, n int) []string {
				shared := func(s *analyticsv1.ContractSnapshot) { s.Contract.CustomerBin = bin(n, 99) }
				first := w.contract(bin(n, 1), func(s *analyticsv1.ContractSnapshot) {
					shared(s)
					address("г. Алматы, ул. Абая 5")(s)
				})
				w.contract(bin(n, 2), address("г. Алматы, ул. Абая 5"))
				w.contract(bin(n, 2), amendmentOf(first.GetContract().GetId(), shared))
				return nil
			},
		},
		{
			name: "address is the one of the latest contract",
			build: func(w *world, n int) []string {
				later := func(text string) func(*analyticsv1.ContractSnapshot) {
					return func(s *analyticsv1.ContractSnapshot) {
						s.Contract.LastUpdateDate = stamp(created.Add(24 * time.Hour))
						s.Contract.SupplierLegalAddress = text
					}
				}
				// Supplier 1 moved away from the address it shared with 2,
				// to the address of 3.
				w.contract(bin(n, 1), address("г. Алматы, ул. Абая 6"))
				w.contract(bin(n, 1), later("г. Алматы, ул. Абая 7"))
				w.contract(bin(n, 2), address("г. Алматы, ул. Абая 6"))
				w.contract(bin(n, 3), address("г. Алматы, ул. Абая 7"))
				w.tender(bin(n, 1), bin(n, 2), bin(n, 3))
				return mutual("address", bin(n, 1), bin(n, 3))
			},
		},
		{
			name: "address links only the pairs that met",
			build: func(w *world, n int) []string {
				for i := 1; i <= 3; i++ {
					w.contract(bin(n, i), address("г. Алматы, ул. Абая 8"))
				}
				w.tender(bin(n, 1), bin(n, 2))
				w.tender(bin(n, 2), bin(n, 3))
				return []string{
					signal(bin(n, 1), "address", bin(n, 2)),
					signal(bin(n, 2), "address", bin(n, 1), bin(n, 3)),
					signal(bin(n, 3), "address", bin(n, 2)),
				}
			},
		},
	}

	w := &world{}
	want := make(map[string]string)
	for i, s := range scenarios {
		for _, expected := range s.build(w, i+1) {
			want[expected] = s.name
		}
	}

	got := make(map[string]bool)
	for _, row := range w.compute(t).Rows(t, sharedsuppliercontacts.Module.Tables[0]) {
		supplierBIN, _ := row["supplier_bin"].(string)
		kind, _ := row["contact_type"].(string)
		members, _ := row["supplier_bins"].([]string)
		size, _ := row["group_size"].(int64)
		if len(members) == 0 || members[0] != supplierBIN || int(size) != len(members) {
			t.Errorf("signal of %s: supplier_bins = %v, group_size = %d", supplierBIN, members, size)
			continue
		}
		rendered := signal(supplierBIN, kind, members[1:]...)
		got[rendered] = true
		if _, ok := want[rendered]; !ok {
			t.Errorf("unexpected signal %q", rendered)
		}
	}
	for expected, name := range want {
		if !got[expected] {
			t.Errorf("missing signal %q (%s)", expected, name)
		}
	}
}

func TestSignalKeepsTheIdentityPostgreSQLGaveIt(t *testing.T) {
	w := &world{}
	w.contract(bin(1, 1), phone("+7 701 111 22 33"))
	w.contract(bin(1, 2), phone("77011112233"))
	rows := w.compute(t).Rows(t, sharedsuppliercontacts.Module.Tables[0])
	if len(rows) != 2 {
		t.Fatalf("got %d signals, want 2", len(rows))
	}

	digest := func(text string) string {
		sum := md5.Sum([]byte(text))
		return hex.EncodeToString(sum[:])
	}
	for _, row := range rows {
		supplierBIN, _ := row["supplier_bin"].(string)
		want := digest("shared_supplier_contacts|phone|" + digest("77011112233") + "|" + supplierBIN)
		if row["evidence_key"] != want {
			t.Errorf("evidence_key of %s = %v, want %s", supplierBIN, row["evidence_key"], want)
		}
		if row["supplier_name"] != "ТОО "+supplierBIN {
			t.Errorf("supplier_name of %s = %v", supplierBIN, row["supplier_name"])
		}
		names, _ := row["supplier_names"].([]string)
		members, _ := row["supplier_bins"].([]string)
		for i, member := range members {
			if i >= len(names) || names[i] != "ТОО "+member {
				t.Errorf("supplier_names of %s = %v, want the names of %v", supplierBIN, names, members)
				break
			}
		}
	}
}

func TestDimensionsListWhereAndWhenTheGroupHoldsContracts(t *testing.T) {
	first, second := bin(1, 1), bin(1, 2)
	w := &world{}
	in := func(year, region int32, method string, at time.Time) func(*analyticsv1.ContractSnapshot) {
		return func(s *analyticsv1.ContractSnapshot) {
			s.Supplier.Phone = "77011112233"
			s.Contract.FinYear, s.Contract.RegionId = year, region
			s.Contract.FaktTradeName = method
			s.Contract.Crdate = stamp(at)
		}
	}
	// 31 March 20:00 UTC is already 1 April in Almaty.
	april := time.Date(2025, 3, 31, 20, 0, 0, 0, time.UTC)
	a := w.contract(first, in(2025, 7, "Открытый конкурс", created))
	b := w.contract(first, in(2025, 7, "Запрос ценовых предложений", april))
	c := w.contract(second, in(2025, 7, "Открытый конкурс", created))
	d := w.contract(second, in(2024, 8, "Открытый конкурс", created))
	e := w.contract(second, func(s *analyticsv1.ContractSnapshot) {
		in(2025, 9, "Открытый конкурс", created)(s)
		s.Contract.Crdate = nil
		s.Contract.TrdBuyId = 0
		s.Contract.TrdBuyNumberAnno = ""
	})
	// None of these place the group anywhere.
	w.contract(second, in(2025, 0, "Открытый конкурс", created))
	w.contract(second, in(0, 7, "Открытый конкурс", created))
	w.contract(second, deleted(in(2025, 11, "Открытый конкурс", created)))
	w.contract(second, amendmentOf(c.GetContract().GetId(), in(2025, 10, "Открытый конкурс", created)))

	id := func(s *analyticsv1.ContractSnapshot) int64 { return s.GetContract().GetId() }
	tender := func(s *analyticsv1.ContractSnapshot) int64 { return s.GetContract().GetTrdBuyId() }
	anno := func(s *analyticsv1.ContractSnapshot) string { return s.GetContract().GetTrdBuyNumberAnno() }

	type place struct {
		year, region int64
	}
	type dimension struct {
		contracts    []int64
		methods      []string
		months       []int64
		methodMonths []string
		tenders      []int64
		annos        []string
	}
	want := map[place]dimension{
		{2025, 7}: {
			contracts:    []int64{id(a), id(b), id(c)},
			methods:      []string{"Запрос ценовых предложений", "Открытый конкурс"},
			months:       []int64{3, 4},
			methodMonths: []string{"3|Открытый конкурс", "4|Запрос ценовых предложений"},
			tenders:      []int64{tender(a), tender(b), tender(c)},
			annos:        []string{anno(a), anno(b), anno(c)},
		},
		{2024, 8}: {
			contracts:    []int64{id(d)},
			methods:      []string{"Открытый конкурс"},
			months:       []int64{3},
			methodMonths: []string{"3|Открытый конкурс"},
			tenders:      []int64{tender(d)},
			annos:        []string{anno(d)},
		},
		// A contract without a creation date has month 0, and one without a
		// tender adds no tender reference.
		{2025, 9}: {
			contracts:    []int64{id(e)},
			methods:      []string{"Открытый конкурс"},
			months:       []int64{0},
			methodMonths: []string{"0|Открытый конкурс"},
			tenders:      []int64{},
			annos:        []string{},
		},
	}

	rows := w.compute(t).Rows(t, sharedsuppliercontacts.Module.Tables[1])
	// Both suppliers have a signal, and each signal covers the whole group.
	if len(rows) != 2*len(want) {
		t.Fatalf("got %d dimension rows, want %d", len(rows), 2*len(want))
	}
	seen := make(map[string]int)
	for _, row := range rows {
		supplierBIN, _ := row["supplier_bin"].(string)
		seen[supplierBIN]++
		year, _ := row["year"].(int64)
		region, _ := row["region_id"].(int64)
		expected, ok := want[place{year, region}]
		if !ok {
			t.Errorf("unexpected dimension %d/%d of %s", year, region, supplierBIN)
			continue
		}
		label := fmt.Sprintf("%s in %d/%d", supplierBIN, year, region)
		equal(t, label, row, "contract_ids", expected.contracts)
		equal(t, label, row, "trade_methods", expected.methods)
		equal(t, label, row, "months", expected.months)
		equal(t, label, row, "method_months", expected.methodMonths)
		equal(t, label, row, "trd_buy_ids", expected.tenders)
		equal(t, label, row, "trd_buy_number_annos", expected.annos)

		other := second
		if supplierBIN == second {
			other = first
		}
		equal(t, label, row, "supplier_bins", []string{supplierBIN, other})
		equal(t, label, row, "supplier_names", []string{"ТОО " + supplierBIN, "ТОО " + other})
		// Only the first supplier's signal has its own contract in 2025/7
		// alone; the second supplier holds one in every place.
		if own := supplierBIN == second || (year == 2025 && region == 7); row["supplier_present"] != own {
			t.Errorf("%s: supplier_present = %v, want %v", label, row["supplier_present"], own)
		}
		if row["contact_type"] != "phone" || row["group_size"] != int64(2) || row["supplier_name"] != "ТОО "+supplierBIN {
			t.Errorf("%s: signal columns = %v, %v, %v", label, row["contact_type"], row["group_size"], row["supplier_name"])
		}
	}
	if seen[first] != len(want) || seen[second] != len(want) {
		t.Errorf("dimension rows per supplier = %v, want %d each", seen, len(want))
	}
}

// equal compares a list column with the expected list.
func equal[T comparable](t *testing.T, label string, row map[string]any, column string, want []T) {
	t.Helper()
	got, _ := row[column].([]T)
	if !slices.Equal(got, want) {
		t.Errorf("%s: %s = %v, want %v", label, column, row[column], want)
	}
}

// rowIDs returns the identifier of every row in the order given. An
// identifier is a non-negative integer of at most 53 bits, so that a
// JavaScript number and a spreadsheet hold it exactly, and no two rows share
// one.
func rowIDs(t *testing.T, rows []map[string]any) []int64 {
	t.Helper()
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		id, ok := row["id"].(int64)
		if !ok || id < 0 || id >= 1<<53 {
			t.Fatalf("id = %v, want a non-negative integer of at most 53 bits", row["id"])
		}
		if slices.Contains(ids, id) {
			t.Fatalf("id %d is on more than one row", id)
		}
		ids = append(ids, id)
	}
	return ids
}

func TestSignalsKeepADistinctIdentifierAcrossBuilds(t *testing.T) {
	// Two suppliers share an email and its domain: four signals. The first
	// supplier also has a contract in another region, so every signal has two
	// dimension rows.
	build := func() (ids []int64, dimensions map[string][]int64) {
		w := &world{}
		w.contract(bin(1, 1), email("office@alpha.kz"))
		w.contract(bin(1, 2), email("office@alpha.kz"))
		w.contract(bin(1, 1), func(s *analyticsv1.ContractSnapshot) { s.Contract.RegionId = 8 })
		built := w.compute(t)

		signals := built.Rows(t, sharedsuppliercontacts.Module.Tables[0])
		ids = rowIDs(t, signals)
		byKey := make(map[string]int64, len(signals))
		for i, row := range signals {
			key, _ := row["evidence_key"].(string)
			byKey[key] = ids[i]
		}
		dimensions = make(map[string][]int64)
		for _, row := range built.Rows(t, sharedsuppliercontacts.Module.Tables[1]) {
			key, _ := row["evidence_key"].(string)
			if row["id"] != byKey[key] {
				t.Errorf("dimension of signal %s has id %v, want the signal's %d", key, row["id"], byKey[key])
			}
			region, _ := row["region_id"].(int64)
			dimensions[key] = append(dimensions[key], region)
		}
		return ids, dimensions
	}
	first, dimensions := build()
	second, _ := build()
	if len(first) != 4 {
		t.Fatalf("%d signals, want 4", len(first))
	}
	if len(dimensions) != 4 {
		t.Errorf("%d signals have dimensions, want 4", len(dimensions))
	}
	for key, regions := range dimensions {
		if !slices.Equal(regions, []int64{7, 8}) {
			t.Errorf("signal %s has dimensions in regions %v, want 7 and 8", key, regions)
		}
	}
	if !slices.Equal(first, second) {
		t.Errorf("identifiers changed between builds of the same facts: %v, then %v", first, second)
	}
}
