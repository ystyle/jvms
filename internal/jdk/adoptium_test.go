package jdk

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"testing"
)

func setAdoptiumAPIBase(t *testing.T, base string) {
	t.Helper()
	previous := adoptiumAPIBase
	adoptiumAPIBase = base
	t.Cleanup(func() {
		adoptiumAPIBase = previous
	})
}

func adoptiumTestAsset(arch, osName, fileName string) map[string]any {
	return map[string]any{
		"binary": map[string]any{
			"image_type":   "jdk",
			"architecture": arch,
			"os":           osName,
			"package": map[string]any{
				"link": "https://example.com/" + fileName,
			},
		},
	}
}

func TestAdoptiumProviderFetchesFilteredLatestReleases(t *testing.T) {
	arch := adoptiumArch(runtime.GOARCH)
	osName := adoptiumOS(runtime.GOOS)
	mux := http.NewServeMux()
	mux.HandleFunc("/info/available_releases", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"available_releases": []int{17, 21}})
	})
	mux.HandleFunc("/assets/latest/17/hotspot", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]any{
			adoptiumTestAsset(arch, osName, "OpenJDK17U-jdk_hotspot_17.0.1.zip"),
			adoptiumTestAsset("other", osName, "ignored.zip"),
		})
	})
	mux.HandleFunc("/assets/latest/21/hotspot", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]any{
			adoptiumTestAsset(arch, osName, "OpenJDK21U-jdk_hotspot_21.0.1.zip"),
		})
	})

	server := httptest.NewServer(mux)
	defer server.Close()
	setAdoptiumAPIBase(t, server.URL)

	out := make(chan JdkVersion, 4)
	if err := (adoptiumProvider{}).Fetch(out); err != nil {
		t.Fatal(err)
	}
	close(out)

	var got []JdkVersion
	for version := range out {
		got = append(got, version)
	}

	want := []JdkVersion{
		{Version: "OpenJDK17U-jdk_hotspot_17.0.1", Url: "https://example.com/OpenJDK17U-jdk_hotspot_17.0.1.zip"},
		{Version: "OpenJDK21U-jdk_hotspot_21.0.1", Url: "https://example.com/OpenJDK21U-jdk_hotspot_21.0.1.zip"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("versions = %v, want %v", got, want)
	}
}

func TestAdoptiumProviderReturnsHTTPErrorInsteadOfPanicking(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream down", http.StatusBadGateway)
	}))
	defer server.Close()
	setAdoptiumAPIBase(t, server.URL)

	out := make(chan JdkVersion, 1)
	if err := (adoptiumProvider{}).Fetch(out); err == nil {
		t.Fatal("expected fetch error")
	}
}

func TestAdoptiumProviderKeepsEarlierReleasesOnError(t *testing.T) {
	arch := adoptiumArch(runtime.GOARCH)
	osName := adoptiumOS(runtime.GOOS)
	mux := http.NewServeMux()
	mux.HandleFunc("/info/available_releases", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"available_releases": []int{17, 21}})
	})
	mux.HandleFunc("/assets/latest/17/hotspot", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]any{
			adoptiumTestAsset(arch, osName, "OpenJDK17U-jdk_hotspot_17.0.1.zip"),
		})
	})
	mux.HandleFunc("/assets/latest/21/hotspot", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream down", http.StatusBadGateway)
	})

	server := httptest.NewServer(mux)
	defer server.Close()
	setAdoptiumAPIBase(t, server.URL)

	out := make(chan JdkVersion, 4)
	if err := (adoptiumProvider{}).Fetch(out); err == nil {
		t.Fatal("expected fetch error for release 21")
	}
	close(out)

	var got []JdkVersion
	for version := range out {
		got = append(got, version)
	}

	want := []JdkVersion{{Version: "OpenJDK17U-jdk_hotspot_17.0.1", Url: "https://example.com/OpenJDK17U-jdk_hotspot_17.0.1.zip"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("versions = %v, want %v", got, want)
	}
}

func TestAdoptiumPlatformMapping(t *testing.T) {
	for goarch, want := range map[string]string{
		"amd64": "x64",
		"arm64": "aarch64",
		"386":   "x86",
		"arm":   "arm",
	} {
		if got := adoptiumArch(goarch); got != want {
			t.Errorf("adoptiumArch(%q) = %q, want %q", goarch, got, want)
		}
	}

	for goos, want := range map[string]string{
		"darwin":  "mac",
		"linux":   "linux",
		"windows": "windows",
	} {
		if got := adoptiumOS(goos); got != want {
			t.Errorf("adoptiumOS(%q) = %q, want %q", goos, got, want)
		}
	}
}
