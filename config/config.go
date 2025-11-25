package config

import (
	"os"

	"gopkg.in/yaml.v2"
)

// Load parses the YAML input s into the Config
func Load(str []byte) (*Config, error) {
	cfg := &Config{}
	// If the entire config body is empty the UnmarshalYAML method is
	// never called. We thus have to set the DefaultConfig at the entry
	// point as well.
	*cfg = DefaultGlobalConfig
	err := yaml.UnmarshalStrict(str, cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

// LoadFile parses a given yaml file into a Config struct
func LoadFile(filename string) (*Config, error) {
	file, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	cfg, err := Load(file)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

var (
	DefaultGlobalConfig = Config{
		Server:           serverDefaultConfig,
		App:              appDefaultConfig,
		Storage:          storageConfig,
		Docs:             docsConfig,
		AdminUnits:       AdminUnits,
		Logging:          loggingConfig,
		ExternalServices: externalServiceConfig,
	}

	serverDefaultConfig = ServerConfig{
		Host: "0.0.0.0",
		Port: "26601",
		Https: struct {
			Enabled    bool   `yaml:"enabled"`
			CRT        string `yaml:"crt"`
			PrivateKey string `yaml:"privateKey"`
		}(struct {
			Enabled    bool
			CRT        string
			PrivateKey string
		}{
			Enabled:    false,
			CRT:        "",
			PrivateKey: "",
		}),
	}

	appDefaultConfig = AppConfig{
		Credentials: struct {
			Username string `yaml:"username"`
			Password string `yaml:"password"`
		}(struct {
			Username string
			Password string
		}{
			Username: "admin",
			Password: "admin",
		}),
		Permissions: struct {
			Enabled bool `yaml:"enabled"`
		}(struct{ Enabled bool }{
			Enabled: false,
		}),
		AsymmetricKey: []byte("62757917943431321817707590048496"),
	}

	storageConfig = StorageConfig{
		DSN:    "host=127.0.0.1 user=postgres password=password dbname=xyz port=5432 sslmode=disable",
		Schema: "",
		Driver: "postgres",
	}

	docsConfig = DocumentationConfig{
		URL: "http://127.0.0.1:26601/swagger/index.html",
	}

	AdminUnits = AdminUnitClientConfig{
		BaseUrl: "https://api.dac.labs.govnet.ug/",
		ApiKey:  "2ed561b0f3262056dc1f4329ddaaa081621a4b8e9e0cd9c3f5408e3b65204598.INn7fxhdpaE6Rqlmurpu7uoY6DxosThEFvLsaB/fqmdA9ee6nwIHFczPKFTTcakfcT/ZNOq5bSH08a7XMMK0e8ZrhHEtYdysQ0E6Rm6oLSMpqxkJwg==.W7krbw9c/z3DcPey",
	}

	loggingConfig = LoggingConfig{
		Enabled: false,
		File:    "/configs/logs.log",
	}

	externalServiceConfig = ExternalServiceConfig{
		MailGunConfig: struct {
			Domain string `yaml:"domain"`
			APIKey string `yaml:"apiKey"`
		}(struct {
			Domain string
			APIKey string
		}{Domain: "mgx.ugonline.go.ug", APIKey: "7a7fe4b41ace7dae80b6d473a827f014-1654a412-cd44afe1"}),
	}
)

type Config struct {
	Server           ServerConfig          `yaml:"server"`
	App              AppConfig             `yaml:"app"`
	Storage          StorageConfig         `yaml:"storage"`
	Logging          LoggingConfig         `yaml:"logging"`
	AdminUnits       AdminUnitClientConfig `yaml:"adminUnits"`
	Docs             DocumentationConfig   `yaml:"documentation"`
	ExternalServices ExternalServiceConfig `yaml:"externalServiceConfig"`
	Env              string                `yaml:"env"`
	Log              string                `yaml:"log"`
}

// DefaultConfig configures values that are global configurations
// around the application
type DefaultConfig struct {
	DefaultHostPort      []string `yaml:"default_host_port,omitempty"`
	DefaultCredentials   []string `yaml:"default_credentials,omitempty"`
	StorageConfig        string   `yaml:"storage_config,omitempty"`
	DefaultStorageSchema string   `yaml:"default_storage_schema,omitempty"`
	EnablePermissions    bool     `yaml:"enable_permissions,omitempty"`
	HTTPsEnabled         bool     `yaml:"https_enabled,omitempty"`
}

type TaskQueueConfig struct{}

// ServerConfig configures server configurations
type ServerConfig struct {
	Host  string `yaml:"host"`
	Port  string `yaml:"port"`
	Https struct {
		Enabled    bool   `yaml:"enabled"`
		CRT        string `yaml:"crt"`
		PrivateKey string `yaml:"privateKey"`
	}
}

type AppConfig struct {
	Credentials struct {
		Username string `yaml:"username"`
		Password string `yaml:"password"`
	}
	Permissions struct {
		Enabled bool `yaml:"enabled"`
	}
	Notify struct {
		BaseUrl string `yaml:"baseUrl"`
	}

	Docfy struct {
		BaseUrl string `yaml:"baseUrl"`
	}
	AsymmetricKey         []byte `yaml:"asymmetricKey"`
	GeneralAuthPrivateKey string `yaml:"general_auth_private_key"`
	AdminAuthPrivateKey   string `yaml:"admin_auth_private_key"`
	PublicPestoPubliKey   []byte
	PrivatePestoPublicKey []byte
}

type StorageConfig struct {
	DSN    string `yaml:"dsn"`
	Schema string `yaml:"schema"`
	Driver string `yaml:"driver"`
	Minio  struct {
		AccessKey string `yaml:"accessKey"`
		SecretKey string `yaml:"secretKey"`
		URI       string `yaml:"uri"`
		Bucket    string `yaml:"bucket"`
	}
}

type LoggingConfig struct {
	Enabled  bool   `yaml:"enabled"`
	File     string `yaml:"file"`
	LogLevel string `yaml:"logLevel"`
}

type DocumentationConfig struct {
	URL string
}

type AdminUnitClientConfig struct {
	BaseUrl string
	ApiKey  string
}

type ExternalServiceConfig struct {
	MailGunConfig struct {
		Domain string `yaml:"domain"`
		APIKey string `yaml:"apiKey"`
	} `yaml:"mailGunConfig"`
	BillioConfig struct {
		BaseURL string `yaml:"baseURL"`
	} `yaml:"billioConfig"`
	URAConfig struct {
		BaseURL   string `yaml:"baseURL"`
		Username  string `yaml:"username"`
		Password  string `yaml:"password"`
		Signature string `yaml:"signature"`
		TaxHead   string `yaml:"taxHead"`
	} `yaml:"uraConfig"`
	NiraConfig struct {
		BaseURL  string `yaml:"baseURL"`
		Username string `yaml:"username"`
		Password string `yaml:"password"`
	} `yaml:"niraConfig"`
	URSBConfig struct {
		BaseURL   string `yaml:"baseURL"`
		APIKey    string `yaml:"apiKey"`
		APISecret string `yaml:"apiSecret"`
	} `yaml:"ursbConfig"`
}
