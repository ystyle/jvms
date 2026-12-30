package jdk

import (
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"runtime"
	"strings"
	"time"

	"github.com/ystyle/jvms/internal/httpclient"
)

const adoptiumRequestTimeout = 30 * time.Second

// adoptiumAPIBase is a variable so tests can point the provider at a local server.
var adoptiumAPIBase = "https://api.adoptium.net/v3"

type adoptiumProvider struct{}

type adoptiumAvailableReleases struct {
	AvailableReleases []int `json:"available_releases"`
}

type adoptiumAsset struct {
	Binary struct {
		ImageType    string `json:"image_type"`
		Architecture string `json:"architecture"`
		OS           string `json:"os"`
		Package      struct {
			Link string `json:"link"`
		} `json:"package"`
	} `json:"binary"`
}

func (p adoptiumProvider) Name() string {
	return "Adoptium"
}

func (p adoptiumProvider) Fetch(out chan<- JdkVersion) error {
	body, err := httpclient.GetBytes(adoptiumAPIBase+"/info/available_releases", adoptiumRequestTimeout)
	if err != nil {
		return fmt.Errorf("adoptium available releases: %w", err)
	}

	var releases adoptiumAvailableReleases
	if err := json.Unmarshal(body, &releases); err != nil {
		return fmt.Errorf("decode adoptium available releases: %w", err)
	}

	arch := adoptiumArch(runtime.GOARCH)
	osName := adoptiumOS(runtime.GOOS)
	for _, release := range releases.AvailableReleases {
		assets, err := adoptiumReleaseAssets(release, arch, osName)
		if err != nil {
			return err
		}

		for _, asset := range assets {
			if asset.Binary.ImageType != "jdk" || asset.Binary.Architecture != arch || asset.Binary.OS != osName {
				continue
			}

			link := asset.Binary.Package.Link
			if link == "" {
				continue
			}

			version := strings.TrimSuffix(path.Base(link), ".zip")
			if version == "" {
				continue
			}

			out <- JdkVersion{
				Version: version,
				Url:     link,
			}
		}
	}

	return nil
}

func adoptiumReleaseAssets(release int, arch, osName string) ([]adoptiumAsset, error) {
	endpoint := fmt.Sprintf(
		"%s/assets/latest/%d/hotspot?vendor=eclipse&architecture=%s&os=%s&image_type=jdk",
		adoptiumAPIBase, release, url.QueryEscape(arch), url.QueryEscape(osName),
	)
	body, err := httpclient.GetBytes(endpoint, adoptiumRequestTimeout)
	if err != nil {
		return nil, fmt.Errorf("adoptium release %d: %w", release, err)
	}

	var assets []adoptiumAsset
	if err := json.Unmarshal(body, &assets); err != nil {
		return nil, fmt.Errorf("decode adoptium release %d: %w", release, err)
	}

	return assets, nil
}

func adoptiumArch(goarch string) string {
	switch goarch {
	case "amd64":
		return "x64"
	case "arm64":
		return "aarch64"
	case "386":
		return "x86"
	default:
		return goarch
	}
}

func adoptiumOS(goos string) string {
	switch goos {
	case "darwin":
		return "mac"
	default:
		return goos
	}
}
