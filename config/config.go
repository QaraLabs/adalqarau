package config

import (
	"os"

	"gopkg.in/yaml.v2"
)

type API struct {
	BaseURL string `yaml:"base_url"`
	Token   string `yaml:"token"`
}

type CronSettings struct {
	FetchContractsEnabled                    bool    `yaml:"fetch_contracts_enabled"`
	ProcessContractsForPairsEnabled          bool    `yaml:"process_contracts_for_pairs_enabled"`
	FetchContractsCustomerSupplierRawEnabled bool    `yaml:"fetch_contracts_customer_supplier_raw_enabled"`
	ProcessContractsDiffEnabled              bool    `yaml:"process_contracts_diff_enabled"`
	ProcessProblematicContractsEnabled       bool    `yaml:"process_problematic_contracts_enabled"`
	ResyncContractEnabled                    bool    `yaml:"resync_contract_enabled"`
	FetchContractsBatchSize                  int     `yaml:"fetch_contracts_batch_size"`
	SaveContractsBatchSize                   int     `yaml:"save_contracts_batch_size"`
	ContractSumThreshold                     float64 `yaml:"contract_sum_threshold"`
	ContractDiffPercentageThreshold          float64 `yaml:"contract_diff_percentage_threshold"`
}

type Config struct {
	Database struct {
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		DBName   string `yaml:"dbname"`
	} `yaml:"database"`
	API  API          `yaml:"api"`
	Cron CronSettings `yaml:"cron"`
}

func LoadConfig() (*Config, error) {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config/config.yaml"
	}

	configFile, err := os.Open(configPath)
	if err != nil {
		return nil, err
	}
	defer configFile.Close()

	var config Config
	decoder := yaml.NewDecoder(configFile)
	if err := decoder.Decode(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
