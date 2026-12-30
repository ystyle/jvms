package jdk

import (
	"reflect"
	"strings"
	"testing"
	"time"

	appcfg "github.com/ystyle/jvms/internal/config"
)

type panickingProvider struct{}

func (p panickingProvider) Name() string { return "panicking" }

func (p panickingProvider) Fetch(out chan<- Version) error {
	panic("boom")
}

type blockingProvider struct {
	block <-chan struct{}
}

func (p blockingProvider) Name() string { return "blocking" }

func (p blockingProvider) Fetch(out chan<- Version) error {
	<-p.block
	return nil
}

func setProviderFetchTimeout(t *testing.T, timeout time.Duration) {
	t.Helper()
	previous := providerFetchTimeout
	providerFetchTimeout = timeout
	t.Cleanup(func() {
		providerFetchTimeout = previous
	})
}

func TestFetchJdkVersionsRecoversFromProviderPanic(t *testing.T) {
	fast := catalogTestProvider{versions: []Version{{Version: "21", Url: "https://example.com/21.zip"}}}
	versions, errs, err := fetchJdkVersions([]jdkProvider{panickingProvider{}, fast}, true)
	if err != nil {
		t.Fatalf("provider panic must not be fatal: %v", err)
	}

	want := []Version{{Version: "21", Url: "https://example.com/21.zip"}}
	if !reflect.DeepEqual(versions, want) {
		t.Fatalf("versions = %v, want %v", versions, want)
	}

	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "panicked") {
		t.Fatalf("errors = %v, want provider panic error", errs)
	}
}

func TestFetchJdkVersionsKeepsPartialCatalogAfterTimeout(t *testing.T) {
	setProviderFetchTimeout(t, 200*time.Millisecond)
	block := make(chan struct{})
	t.Cleanup(func() { close(block) })

	fast := catalogTestProvider{versions: []Version{{Version: "17", Url: "https://example.com/17.zip"}}}
	versions, errs, err := fetchJdkVersions([]jdkProvider{fast, blockingProvider{block: block}}, true)
	if err != nil {
		t.Fatalf("timeout with partial results must not be fatal: %v", err)
	}

	want := []Version{{Version: "17", Url: "https://example.com/17.zip"}}
	if !reflect.DeepEqual(versions, want) {
		t.Fatalf("versions = %v, want %v", versions, want)
	}

	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "timed out") {
		t.Fatalf("errors = %v, want provider timeout error", errs)
	}
}

func TestFetchJdkVersionsTimeoutWithoutResultsIsFatal(t *testing.T) {
	setProviderFetchTimeout(t, 200*time.Millisecond)
	block := make(chan struct{})
	t.Cleanup(func() { close(block) })

	versions, errs, err := fetchJdkVersions([]jdkProvider{blockingProvider{block: block}}, true)
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("err = %v, want timeout error", err)
	}

	if len(versions) != 0 {
		t.Fatalf("versions = %v, want empty", versions)
	}

	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "timed out") {
		t.Fatalf("errors = %v, want timeout error", errs)
	}
}

func TestConfiguredProvidersRespectAPISources(t *testing.T) {
	config := &appcfg.Config{OriginalPath: "https://example.com/index.json", APISources: false}

	providers := configuredProviders(config)
	if len(providers) != 1 || providers[0].Name() != "Original" {
		t.Fatalf("providers with APISources=false = %v, want only Original", providers)
	}

	config.APISources = true
	providers = configuredProviders(config)
	names := make([]string, 0, len(providers))
	for _, provider := range providers {
		names = append(names, provider.Name())
	}

	want := []string{"Azul", "Original", "Adoptium"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("provider names = %v, want %v", names, want)
	}
}
