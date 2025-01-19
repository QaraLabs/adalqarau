package config

import (
	"os"

	"gopkg.in/yaml.v2"
)

type API struct {
	BaseURL string `yaml:"base_url"`
	Token   string `yaml:"token"`
}

type Minio struct {
	Endpoint  string `yaml:"endpoint"`
	AccessKey string `yaml:"access_key"`
	SecretKey string `yaml:"secret_key`
	Bucket    string `yaml:"bucket"`
}

type CronSettings struct {
	SyncContractsEnabled               bool    `yaml:"sync_contracts_enabled"`
	ResyncContractEnabled              bool    `yaml:"resync_contract_enabled"`
	ProcessContractsDiffEnabled        bool    `yaml:"process_contracts_diff_enabled"`
	ProcessContractsForPairsEnabled    bool    `yaml:"process_contracts_for_pairs_enabled"`
	ProcessProblematicContractsEnabled bool    `yaml:"process_problematic_contracts_enabled"`
	ProcessMonitoringInfoEnabled       bool    `yaml:"process_monitoring_info_enabled"`
	ProcessUnloadRequestsEnabled       bool    `yaml:"process_unload_requests_enabled"`
	FetchContractsBatchSize            int     `yaml:"fetch_contracts_batch_size"`
	SaveContractsBatchSize             int     `yaml:"save_contracts_batch_size"`
	ContractSumThreshold               float64 `yaml:"contract_sum_threshold"`
	ContractDiffPercentageThreshold    float64 `yaml:"contract_diff_percentage_threshold"`
}

type Config struct {
	Database struct {
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		DBName   string `yaml:"dbname"`
	} `yaml:"database"`
	API           API          `yaml:"api"`
	Cron          CronSettings `yaml:"cron"`
	AuthSecretKey string       `yaml:"auth_secret_key"`
	Minio         Minio        `yaml:"minio"`
}

func LoadConfig() (*Config, error) {
	localConfigPath := os.Getenv("CONFIG_PATH")
	if localConfigPath == "" {
		localConfigPath = "config/config_local.yaml"
	}

	defaultConfigPath := "config/config.yaml"

	configPath := defaultConfigPath
	if _, err := os.Stat(localConfigPath); err == nil {
		configPath = localConfigPath
	}

	configFile, err := os.Open(configPath)
	if err != nil {
		return nil, err
	}
	defer configFile.Close()

	configBytes := []byte{}
	_, err = configFile.Read(configBytes)

	if err != nil {
		return nil, err
	}

	configStr := os.ExpandEnv(string(configBytes))
	var config Config

	if err := yaml.Unmarshal([]byte(configStr), config); err != nil {
		return nil, err
	}

	return &config, nil
}
