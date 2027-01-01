package cli

import (
	"bytes"
	"flag"
	"fmt"
	"reflect"
	"testing"

	"github.com/codegangsta/cli"
	appcfg "github.com/ystyle/jvms/internal/config"
)

func configContext(t *testing.T, cfg *appcfg.Config, args ...string) *cli.Context {
	t.Helper()
	set := flag.NewFlagSet("config", flag.ContinueOnError)

	for _, f := range configCommand(cfg).Flags {
		f.Apply(set)
	}

	if err := set.Parse(args); err != nil {
		t.Fatal(err)
	}

	return cli.NewContext(cli.NewApp(), set, nil)
}

func TestConfigRejectsAllChangesWhenAnyOptionIsInvalid(t *testing.T) {
	for _, invalidOption := range []string{
		"--cache_toggle=bad", "--cache_ttl=-1h", "--api_sources=bad", "--dismiss-sdk-install-warning=bad",
		"--sdkman-installer-max-bytes=0", "--sdkman-installer-max-bytes=-1",
	} {
		t.Run(invalidOption, func(t *testing.T) {
			cfg := appcfg.NewConfig()
			cfg.JavaHome = "test-original-java-home"
			before := *cfg

			ctx := configContext(t, cfg, "--java_home=test-changed-java-home", invalidOption)
			if err := configFunc(cfg)(ctx); err == nil {
				t.Fatalf("expected command to reject invalid option %s", invalidOption)
			}

			if !reflect.DeepEqual(*cfg, before) {
				t.Errorf("rejected command must leave all settings unchanged: before %+v, after %+v", before, *cfg)
			}
		})
	}
}

func TestConfigCanDisableAPISources(t *testing.T) {
	cfg := appcfg.NewConfig()
	ctx := configContext(t, cfg, "--api_sources=false")

	if err := configFunc(cfg)(ctx); err != nil {
		t.Fatal(err)
	}

	if cfg.APISources {
		t.Fatal("api_sources should be false")
	}
}

func TestConfigSDKMANInstallerMaxBytes(t *testing.T) {
	cfg := appcfg.NewConfig()
	const customLimit = appcfg.DefaultSDKMANInstallerMaxBytes * 2
	option := fmt.Sprintf("--sdkman-installer-max-bytes=%d", customLimit)
	ctx := configContext(t, cfg, option)
	var output bytes.Buffer
	ctx.App.Writer = &output
	if err := configFunc(cfg)(ctx); err != nil {
		t.Fatal(err)
	}

	if cfg.SDKMANInstallerMaxBytes != customLimit || !bytes.Contains(output.Bytes(), []byte(option)) {
		t.Fatalf("installer limit = %d, output: %s", cfg.SDKMANInstallerMaxBytes, output.String())
	}
}
