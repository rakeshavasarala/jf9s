package config

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type jfCLIFile struct {
	Servers []jfCLIServer `json:"servers"`
	Version string        `json:"version"`
}

type jfCLIServer struct {
	URL              string `json:"url"`
	ArtifactoryURL   string `json:"artifactoryUrl"`
	XrayURL          string `json:"xrayUrl"`
	AccessURL        string `json:"accessUrl"`
	DistributionURL  string `json:"distributionUrl"`
	User             string `json:"user"`
	Password         string `json:"password"`
	AccessToken      string `json:"accessToken"`
	RefreshToken     string `json:"refreshToken"`
	ServerID         string `json:"serverId"`
	IsDefault        bool   `json:"isDefault"`
	ClientCertPath   string `json:"clientCertPath"`
	ClientCertKey    string `json:"clientCertKeyPath"`
	InsecureTLS      bool   `json:"insecureTls"`
	Enc              bool   `json:"enc"`
}

type exportToken struct {
	Version         int    `json:"version"`
	URL             string `json:"url"`
	ArtifactoryURL  string `json:"artifactoryUrl"`
	XrayURL         string `json:"xrayUrl"`
	AccessURL       string `json:"accessUrl"`
	User            string `json:"user"`
	Password        string `json:"password"`
	AccessToken     string `json:"accessToken"`
	RefreshToken    string `json:"refreshToken"`
	ServerID        string `json:"serverId"`
	ClientCertPath  string `json:"clientCertPath"`
	ClientCertKey   string `json:"clientCertKeyPath"`
	InsecureTLS     bool   `json:"insecureTls"`
}

// JFAvailable reports whether `jf` is on PATH.
func JFAvailable() bool {
	_, err := exec.LookPath("jf")
	return err == nil
}

func JFVersion() string {
	out, err := exec.Command("jf", "--version").CombinedOutput()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func LoadJFCLI(path string, jfPresent bool) ([]Context, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, "", nil
		}
		return nil, "", err
	}
	var file jfCLIFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, "", fmt.Errorf("parse jf CLI config: %w", err)
	}
	var contexts []Context
	var current string
	envID := os.Getenv("JFROG_CLI_SERVER_ID")
	for _, s := range file.Servers {
		ctx := contextFromJF(s)
		encrypted := s.Enc || looksEncrypted(s.Password) || looksEncrypted(s.AccessToken)
		ctx.Encrypted = encrypted
		if encrypted && !jfPresent {
			ctx.DisabledReason = "encrypted jf CLI config; install jf"
			ctx.Password = ""
			ctx.Token = ""
		} else if jfPresent {
			exported, err := ExportJF(s.ServerID)
			if err == nil {
				mergeExport(&ctx, exported)
			}
		}
		if envID != "" && s.ServerID == envID {
			current = s.ServerID
		} else if current == "" && s.IsDefault {
			current = s.ServerID
		}
		contexts = append(contexts, ctx)
	}
	if current == "" && len(contexts) > 0 {
		current = contexts[0].ID
	}
	return contexts, current, nil
}

func contextFromJF(s jfCLIServer) Context {
	url := strings.TrimRight(s.URL, "/")
	ctx := Context{
		ID:                    s.ServerID,
		Source:                "jf CLI",
		URL:                   url,
		ArtifactoryURL:        firstNonEmpty(s.ArtifactoryURL, derive(url, "artifactory")),
		XrayURL:               firstNonEmpty(s.XrayURL, derive(url, "xray")),
		AccessURL:             firstNonEmpty(s.AccessURL, derive(url, "access")),
		User:                  s.User,
		Password:              s.Password,
		Token:                 s.AccessToken,
		RefreshToken:          s.RefreshToken,
		ClientCert:            s.ClientCertPath,
		ClientKey:             s.ClientCertKey,
		InsecureSkipTLSVerify: s.InsecureTLS,
		Transport:             "http",
		FromJF:                true,
	}
	return ctx
}

func looksEncrypted(v string) bool {
	return strings.HasPrefix(v, "enc:") || strings.HasPrefix(v, "aes:")
}

func derive(base, svc string) string {
	if base == "" {
		return ""
	}
	return strings.TrimRight(base, "/") + "/" + svc + "/"
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// ExportJF runs `jf config export <id>` and decodes the Config Token.
func ExportJF(serverID string) (Context, error) {
	cmd := exec.Command("jf", "config", "export", serverID)
	out, err := cmd.Output()
	if err != nil {
		return Context{}, fmt.Errorf("jf config export %s: %w", serverID, err)
	}
	return DecodeExportToken(strings.TrimSpace(string(out)))
}

func DecodeExportToken(token string) (Context, error) {
	raw, err := base64.StdEncoding.DecodeString(token)
	if err != nil {
		raw, err = base64.RawStdEncoding.DecodeString(token)
		if err != nil {
			return Context{}, fmt.Errorf("decode jf config token: %w", err)
		}
	}
	var exp exportToken
	if err := json.Unmarshal(raw, &exp); err != nil {
		return Context{}, fmt.Errorf("parse jf config token: %w", err)
	}
	url := strings.TrimRight(exp.URL, "/")
	return Context{
		ID:                    exp.ServerID,
		Source:                "jf CLI",
		URL:                   url,
		ArtifactoryURL:        firstNonEmpty(exp.ArtifactoryURL, derive(url, "artifactory")),
		XrayURL:               firstNonEmpty(exp.XrayURL, derive(url, "xray")),
		AccessURL:             firstNonEmpty(exp.AccessURL, derive(url, "access")),
		User:                  exp.User,
		Password:              exp.Password,
		Token:                 exp.AccessToken,
		RefreshToken:          exp.RefreshToken,
		ClientCert:            exp.ClientCertPath,
		ClientKey:             exp.ClientCertKey,
		InsecureSkipTLSVerify: exp.InsecureTLS,
		Transport:             "http",
		FromJF:                true,
	}, nil
}

func mergeExport(dst *Context, src Context) {
	if src.URL != "" {
		dst.URL = src.URL
	}
	if src.ArtifactoryURL != "" {
		dst.ArtifactoryURL = src.ArtifactoryURL
	}
	if src.XrayURL != "" {
		dst.XrayURL = src.XrayURL
	}
	if src.AccessURL != "" {
		dst.AccessURL = src.AccessURL
	}
	if src.User != "" {
		dst.User = src.User
	}
	if src.Password != "" {
		dst.Password = src.Password
	}
	if src.Token != "" {
		dst.Token = src.Token
	}
	if src.RefreshToken != "" {
		dst.RefreshToken = src.RefreshToken
	}
	if src.ClientCert != "" {
		dst.ClientCert = src.ClientCert
	}
	if src.ClientKey != "" {
		dst.ClientKey = src.ClientKey
	}
	dst.InsecureSkipTLSVerify = src.InsecureSkipTLSVerify || dst.InsecureSkipTLSVerify
	dst.Encrypted = false
	dst.DisabledReason = ""
}

// UseJF runs `jf config use <id>`.
func UseJF(serverID string) error {
	cmd := exec.Command("jf", "config", "use", serverID)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("jf config use %s: %s", serverID, strings.TrimSpace(string(out)))
	}
	return nil
}

// PingJF runs `jf rt ping --server-id <id>` which may refresh tokens.
func PingJF(serverID string) error {
	cmd := exec.Command("jf", "rt", "ping", "--server-id", serverID)
	return cmd.Run()
}
