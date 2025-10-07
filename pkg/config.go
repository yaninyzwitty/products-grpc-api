package pkg

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	AdminToken string `yaml:"admin_token"`

	AnalyticsCollectorAPIToken string `yaml:"analytics_collector_api_token"`
	AnalyticsCollectorHost     string `yaml:"analytics_collector_host"`

	ClickhouseConnectionString string `yaml:"clickhouse_connection_string"`

	DNSPort uint16 `yaml:"dns_port"`

	LocalClusterEndpoint string `yaml:"local_cluster_endpoint"`
	LocalClusterToken    string `yaml:"local_cluster_token"`

	NomadAddress string `yaml:"nomad_address"`
	NomadToken   string `yaml:"nomad_token"`

	PostgresConnectionString string `yaml:"postgres_connection_string"`

	PosthogAPIKey string `yaml:"posthog_api_key"`

	RedisURL        string `yaml:"redis_url"`
	RedisClusterURL string `yaml:"redis_cluster_url"`

	SandboxAccessTokenHashSeed string   `yaml:"sandbox_access_token_hash_seed"`
	SupabaseJWTSecrets         []string `yaml:"supabase_jwt_secrets"`

	TemplateManagerHost string `yaml:"template_manager_host"`
}

func (c *Config) LoadConfig(path string) error {
	f, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read configuration %w", err)
	}
	err = yaml.Unmarshal(f, c)
	if err != nil {
		return fmt.Errorf("failed to parse config: %w", err)
	}

	return nil

}
