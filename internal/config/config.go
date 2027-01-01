package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tucnak/store"
	"github.com/ystyle/jvms/internal/fsutil"
	"github.com/ystyle/jvms/internal/httpclient"
)

const (
	ProjectConfigDir               = "jvms"
	ConfigFileName                 = "jvms.json"
	DefaultCacheTTL                = "24h"
	DefaultOriginalPath            = "https://raw.githubusercontent.com/ystyle/jvms/new/jdkdlindex.json"
	DefaultSDKMANInstallURL        = "https://get.sdkman.io?ci=true"
	DefaultSDKMANInstallerMaxBytes = 24 << 10
)

var DefaultJavaHome = DefaultPlatformJavaHome()

type Config struct {
	JavaHome                 string `json:"java_home"`
	CurrentJDKVersion        string `json:"current_jdk_version"`
	OriginalPath             string `json:"original_path"`
	Proxy                    string `json:"proxy"`
	APISources               bool   `json:"api_sources"`
	AllowAutoInstallSDKMAN   bool   `json:"allow_auto_install_sdkman"`
	SDKMANInstallURL         string `json:"sdkman_install_url"`
	SDKMANInstallerMaxBytes  int64  `json:"sdkman_installer_max_bytes"`
	DismissSDKInstallWarning bool   `json:"dismiss_sdk_install_warning"`

	CacheEnabled bool   `json:"cache_enabled"`
	CacheTTL     string `json:"cache_ttl"`

	// Runtime values (not persisted)
	Store      string `json:"-"`
	Download   string `json:"-"`
	loadFailed bool
}

// NewConfig creates a new Config instance with default values
func NewConfig() *Config {
	return &Config{
		CacheEnabled:            true,
		CacheTTL:                DefaultCacheTTL,
		SDKMANInstallURL:        DefaultSDKMANInstallURL,
		SDKMANInstallerMaxBytes: DefaultSDKMANInstallerMaxBytes,
		APISources:              true,
	}
}

func (c *Config) JavaHomeNotSet() bool {
	return c.JavaHome == ""
}

func (c *Config) Save() error {
	// CLI shutdown also runs after a failed startup; preserve the original file.
	if c.loadFailed {
		return nil
	}

	if err := store.Save(ConfigFileName, c); err != nil {
		return errors.New("failed to save the config:" + err.Error())
	}

	return nil
}

// applyDefaults initializes existing settings and runtime paths.
func (c *Config) applyDefaults() {
	if c.SDKMANInstallURL == "" {
		c.SDKMANInstallURL = DefaultSDKMANInstallURL
	}

	if c.OriginalPath == "" {
		c.OriginalPath = DefaultOriginalPath
	}

	if c.JavaHome == "" {
		c.JavaHome = DefaultPlatformJavaHome()
	}

	dir := fsutil.GetCurrentPath()
	if c.Store == "" {
		c.Store = filepath.Join(dir, "store")
		// Override store path by storepath file
		if storepath, err := os.ReadFile(filepath.Join(dir, "storepath")); err == nil {
			c.Store = (string(storepath))
		}
	}

	if c.Download == "" {
		c.Download = filepath.Join(dir, "download")
	}

	if c.Proxy != "" {
		httpclient.SetProxy(c.Proxy)
	}

}

// Load owns store initialization and overlays persisted settings on policy defaults.
func (c *Config) Load() error {
	c.loadFailed = true

	next := *NewConfig()
	next.Store, next.Download = c.Store, c.Download

	store.Register("json", marshalFunc, json.Unmarshal)
	store.Init(ProjectConfigDir)

	err := store.Load(ConfigFileName, &next)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if next.CacheTTL == "" {
		next.CacheTTL = DefaultCacheTTL
	}

	if next.SDKMANInstallURL == "" {
		next.SDKMANInstallURL = DefaultSDKMANInstallURL
	}

	if next.CacheTTL, err = ParseCacheTTL(next.CacheTTL); err != nil {
		return err
	}

	if next.SDKMANInstallURL, err = ParseSDKMANInstallURL(next.SDKMANInstallURL); err != nil {
		return err
	}

	if err := ValidateSDKMANInstallerMaxBytes(next.SDKMANInstallerMaxBytes); err != nil {
		return err
	}

	next.applyDefaults()
	*c = next
	return nil
}

func marshalFunc(v interface{}) ([]byte, error) { return json.MarshalIndent(v, "", "    ") }
