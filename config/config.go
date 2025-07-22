package config

import (
	"os"
	"time"

	yaml "gopkg.in/yaml.v3"
)

const (
	DefaultCronTimeout = 10 * time.Minute
	ShortCronTimeout   = 30 * time.Second
)

const (
	HTTPServerReadHeaderTimeout = 10 * time.Second
	HTTPServerReadTimeout       = 30 * time.Second
	HTTPServerWriteTimeout      = 30 * time.Second
	HTTPServerIdleTimeout       = 120 * time.Second
)

type API struct {
	BaseURL string `yaml:"base_url"`
	Token   string `yaml:"token"`
}

type Minio struct {
	Endpoint  string `yaml:"endpoint"`
	AccessKey string `yaml:"access_key"`
	SecretKey string `yaml:"secret_key"`
	Bucket    string `yaml:"bucket"`
	PublicURL string `yaml:"public_url"`
}

type CronSettings struct {
	SyncContractsEnabled                  bool    `yaml:"sync_contracts_enabled"`
	ResyncContractEnabled                 bool    `yaml:"resync_contract_enabled"`
	ProcessContractsDiffEnabled           bool    `yaml:"process_contracts_diff_enabled"`
	ProcessContractsForPairsEnabled       bool    `yaml:"process_contracts_for_pairs_enabled"`
	ProcessProblematicContractsEnabled    bool    `yaml:"process_problematic_contracts_enabled"`
	ProcessUnloadRequestsEnabled          bool    `yaml:"process_unload_requests_enabled"`
	FetchContractsBatchSize               int     `yaml:"fetch_contracts_batch_size"`
	SaveContractsBatchSize                int     `yaml:"save_contracts_batch_size"`
	ContractSumThreshold                  float64 `yaml:"contract_sum_threshold"`
	ContractDiffPercentageThreshold       float64 `yaml:"contract_diff_percentage_threshold"`
	ProcessDumpingContractsEnabled        bool    `yaml:"process_dumping_contracts_enabled"`
	ProcessMinimalDumpingContractsEnabled bool    `yaml:"process_minimal_dumping_contracts_enabled"`
	DumpingPercentageThreshold            float64 `yaml:"dumping_percentage_threshold"`
	MinimalDumpingPercentageThreshold     float64 `yaml:"minimal_dumping_percentage_threshold"`
}

type Telegram struct {
	Token  string `yaml:"token"`
	ChatID int64  `yaml:"chat_id"`
}

type Vault struct {
	Address string `yaml:"address"`
	Token   string `yaml:"token"`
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
	Telegram      Telegram     `yaml:"telegram"`
	Vault         Vault        `yaml:"vault"`
	IsLocal       bool         `yaml:"-"`
}

func LoadConfig() (*Config, error) {
	localConfigPath := os.Getenv("CONFIG_PATH")
	if localConfigPath == "" {
		localConfigPath = "config/config_local.yaml"
	}

	defaultConfigPath := "config/config.yaml"

	configPath := defaultConfigPath
	isLocal := false
	if _, err := os.Stat(localConfigPath); err == nil {
		configPath = localConfigPath
		isLocal = true
	}

	configBytes, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var config Config

	if err = yaml.Unmarshal([]byte(os.ExpandEnv(string(configBytes))), &config); err != nil {
		return nil, err
	}

	config.IsLocal = isLocal

	return &config, nil
}
