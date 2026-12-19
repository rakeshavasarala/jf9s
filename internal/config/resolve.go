package config

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Options struct {
	URL       string
	ContextID string
	ReadOnly  bool
}

type Resolved struct {
	File     File
	Contexts []Context
	Current  Context
	JFPresent bool
	JFVersion string
	Hint     string
}

func Resolve(opts Options) (Resolved, error) {
	cfg, err := LoadFile(ConfigFile())
	if err != nil {
		return Resolved{}, err
	}
	jfPresent := JFAvailable()
	res := Resolved{
		File:      cfg,
		JFPresent: jfPresent,
	}
	if jfPresent {
		res.JFVersion = JFVersion()
	}

	jfCtxs, jfCurrent, err := LoadJFCLI(JFCLIConfigPath(), jfPresent)
	if err != nil {
		return res, err
	}

	seen := map[string]int{}
	for _, c := range jfCtxs {
		seen[c.ID] = len(res.Contexts)
		res.Contexts = append(res.Contexts, c)
	}
	for id, c := range cfg.JF9s.Contexts {
		c.ID = id
		if idx, ok := seen[id]; ok {
			merged := res.Contexts[idx]
			overlay(&merged, c)
			res.Contexts[idx] = merged
			continue
		}
		res.Contexts = append(res.Contexts, c)
	}

	if opts.URL != "" {
		ctx, err := contextFromFlags(opts.URL)
		if err != nil {
			return res, err
		}
		res.Current = ctx
		res.Contexts = append([]Context{ctx}, res.Contexts...)
		return applyOverrides(res, opts), nil
	}

	want := opts.ContextID
	if want == "" {
		want = cfg.JF9s.CurrentContext
	}
	if want == "" {
		want = jfCurrent
	}
	if want == "" && len(res.Contexts) > 0 {
		want = res.Contexts[0].ID
	}

	if want != "" {
		for _, c := range res.Contexts {
			if c.ID == want {
				res.Current = c
				break
			}
		}
		if res.Current.ID == "" {
			return res, fmt.Errorf("unknown context %q", want)
		}
	}

	if res.Current.ID == "" {
		res.Hint = "no context configured; run `jf config add` or start with --url and JF9S_ACCESS_TOKEN"
	}
	if res.Current.DisabledReason != "" {
		res.Hint = res.Current.DisabledReason
	}
	return applyOverrides(res, opts), nil
}

func applyOverrides(res Resolved, opts Options) Resolved {
	if opts.ReadOnly {
		res.Current.ReadOnly = true
		res.File.JF9s.ReadOnly = true
	}
	if res.File.JF9s.ReadOnly {
		res.Current.ReadOnly = true
	}
	return res
}

func contextFromFlags(url string) (Context, error) {
	url = strings.TrimRight(url, "/")
	ctx := Context{
		ID:             "flag",
		Source:         "flag",
		URL:            url,
		ArtifactoryURL: derive(url, "artifactory"),
		XrayURL:        derive(url, "xray"),
		AccessURL:      derive(url, "access"),
		Transport:      "http",
	}
	if tok := os.Getenv("JF9S_ACCESS_TOKEN"); tok != "" {
		ctx.Token = tok
		return ctx, nil
	}
	user := os.Getenv("JF9S_USER")
	pass := os.Getenv("JF9S_PASSWORD")
	if user != "" && pass != "" {
		ctx.User = user
		ctx.Password = pass
		return ctx, nil
	}
	return ctx, fmt.Errorf("--url requires JF9S_ACCESS_TOKEN or JF9S_USER and JF9S_PASSWORD")
}

func overlay(dst *Context, src Context) {
	if src.ReadOnly {
		dst.ReadOnly = true
	}
	if src.Project != "" {
		dst.Project = src.Project
	}
	if src.Transport != "" {
		dst.Transport = src.Transport
	}
	if src.ProxyURL != "" {
		dst.ProxyURL = src.ProxyURL
	}
	if src.CAFile != "" {
		dst.CAFile = src.CAFile
	}
	if src.CAData != "" {
		dst.CAData = src.CAData
	}
	if src.TLSServerName != "" {
		dst.TLSServerName = src.TLSServerName
	}
	if src.InsecureSkipTLSVerify {
		dst.InsecureSkipTLSVerify = true
	}
	if len(src.TokenCommand) > 0 {
		dst.TokenCommand = src.TokenCommand
	}
}

func (c Context) AuthType() string {
	if len(c.TokenCommand) > 0 {
		return "tokenCommand"
	}
	if c.Token != "" {
		return "token"
	}
	if c.User != "" && c.Password != "" {
		return "basic"
	}
	if c.ClientCert != "" || c.ClientCertData != "" {
		return "mTLS"
	}
	if c.DisabledReason != "" {
		return "unavailable"
	}
	return "none"
}

func (c *Context) ResolveToken() error {
	if len(c.TokenCommand) == 0 {
		return nil
	}
	cmd := exec.Command(c.TokenCommand[0], c.TokenCommand[1:]...)
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("tokenCommand: %w", err)
	}
	c.Token = strings.TrimSpace(string(out))
	return nil
}

func FindContext(contexts []Context, id string) (Context, bool) {
	for _, c := range contexts {
		if c.ID == id {
			return c, true
		}
	}
	return Context{}, false
}
