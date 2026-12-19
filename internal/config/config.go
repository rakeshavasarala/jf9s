package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

type File struct {
	JF9s       Settings          `yaml:"jf9s"`
	Aliases    map[string]string `yaml:"aliases"`
	Favourites map[string]string `yaml:"favourites"`
	AQL        map[string]string `yaml:"aql"`
}

type Settings struct {
	CurrentContext string             `yaml:"currentContext"`
	RefreshRate    Duration           `yaml:"refreshRate"`
	ReadOnly       bool               `yaml:"readOnly"`
	LogFile        string             `yaml:"logFile"`
	LogLevel       string             `yaml:"logLevel"`
	Skin           string             `yaml:"skin"`
	UI             UISettings         `yaml:"ui"`
	Contexts       map[string]Context `yaml:"contexts"`
}

type UISettings struct {
	Headless    bool   `yaml:"headless"`
	Crumbsless  bool   `yaml:"crumbsless"`
	DefaultView string `yaml:"defaultView"`
}

// Context is one JFrog Platform server plus credentials.
type Context struct {
	ID                    string   `yaml:"-" json:"id"`
	Source                string   `yaml:"-" json:"source"`
	URL                   string   `yaml:"url" json:"url"`
	ArtifactoryURL        string   `yaml:"artifactoryUrl" json:"artifactoryUrl"`
	XrayURL               string   `yaml:"xrayUrl" json:"xrayUrl"`
	AccessURL             string   `yaml:"accessUrl" json:"accessUrl"`
	User                  string   `yaml:"user" json:"user"`
	Password              string   `yaml:"password" json:"password"`
	Token                 string   `yaml:"token" json:"accessToken"`
	RefreshToken          string   `yaml:"-" json:"refreshToken"`
	TokenCommand          []string `yaml:"tokenCommand" json:"-"`
	ReadOnly              bool     `yaml:"readOnly" json:"-"`
	Project               string   `yaml:"project" json:"-"`
	Transport             string   `yaml:"transport" json:"-"`
	ProxyURL              string   `yaml:"proxyURL" json:"-"`
	CAFile                string   `yaml:"caFile" json:"-"`
	CAData                string   `yaml:"caData" json:"-"`
	TLSServerName         string   `yaml:"tlsServerName" json:"-"`
	InsecureSkipTLSVerify bool     `yaml:"insecureSkipTLSVerify" json:"insecureTls"`
	ClientCert            string   `yaml:"clientCert" json:"clientCertPath"`
	ClientKey             string   `yaml:"clientKey" json:"clientCertKeyPath"`
	ClientCertData        string   `yaml:"clientCertData" json:"-"`
	ClientKeyData         string   `yaml:"clientKeyData" json:"-"`
	Encrypted             bool     `yaml:"-" json:"-"`
	DisabledReason        string   `yaml:"-" json:"-"`
	FromJF                bool     `yaml:"-" json:"-"`
}

type Duration struct {
	time.Duration
}

func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	if value.Value == "" {
		d.Duration = 0
		return nil
	}
	parsed, err := time.ParseDuration(value.Value)
	if err != nil {
		return err
	}
	d.Duration = parsed
	return nil
}

func (d Duration) MarshalYAML() (any, error) {
	if d.Duration == 0 {
		return "", nil
	}
	return d.String(), nil
}

func DefaultFile() File {
	return File{
		JF9s: Settings{
			RefreshRate: Duration{30 * time.Second},
			LogFile:     DefaultLogFile(),
			LogLevel:    "info",
			Skin:        "default",
			UI: UISettings{
				DefaultView: "repos",
			},
			Contexts: map[string]Context{},
		},
		Aliases:    map[string]string{},
		Favourites: map[string]string{},
		AQL:        map[string]string{},
	}
}

func LoadFile(path string) (File, error) {
	cfg := DefaultFile()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse %s: %w", path, err)
	}
	if cfg.JF9s.RefreshRate.Duration == 0 {
		cfg.JF9s.RefreshRate.Duration = 30 * time.Second
	}
	if cfg.JF9s.LogFile == "" {
		cfg.JF9s.LogFile = DefaultLogFile()
	} else {
		cfg.JF9s.LogFile = expandHome(cfg.JF9s.LogFile)
	}
	if cfg.JF9s.LogLevel == "" {
		cfg.JF9s.LogLevel = "info"
	}
	if cfg.JF9s.Skin == "" {
		cfg.JF9s.Skin = "default"
	}
	if cfg.JF9s.UI.DefaultView == "" {
		cfg.JF9s.UI.DefaultView = "repos"
	}
	if cfg.JF9s.Contexts == nil {
		cfg.JF9s.Contexts = map[string]Context{}
	}
	if cfg.Aliases == nil {
		cfg.Aliases = map[string]string{}
	}
	if cfg.Favourites == nil {
		cfg.Favourites = map[string]string{}
	}
	if cfg.AQL == nil {
		cfg.AQL = map[string]string{}
	}
	for id, ctx := range cfg.JF9s.Contexts {
		ctx.ID = id
		ctx.Source = "jf9s"
		ctx.CAFile = expandHome(ctx.CAFile)
		ctx.ClientCert = expandHome(ctx.ClientCert)
		ctx.ClientKey = expandHome(ctx.ClientKey)
		if ctx.Transport == "" {
			ctx.Transport = "http"
		}
		cfg.JF9s.Contexts[id] = ctx
	}
	return cfg, nil
}

func SaveFile(path string, cfg File) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
