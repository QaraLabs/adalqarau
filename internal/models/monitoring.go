package models

import "time"

type MonitoringInfo struct {
	ContractsCount             int
	ContractDiffCount          int
	CustomerSupplierPairsCount int
	ProblematicContractsCount  int
	CalculatedAt               time.Time
}
