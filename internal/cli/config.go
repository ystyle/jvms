package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/codegangsta/cli"
	appcfg "github.com/ystyle/jvms/internal/config"
)

func configCommand(config *appcfg.Config) *cli.Command {
	return &cli.Command{
		Name:  "config",
		Usage: "Show or update JVMS configuration.",
		Flags: []cli.Flag{
			cli.StringFlag{
				Name:  appcfg.JavaHomeFlag,
				Usage: "set the JAVA_HOME location",
			},
			cli.StringFlag{
				Name:  appcfg.OriginalPathFlag,
				Usage: "set the Windows JDK download index URL or path",
			},
			cli.StringFlag{
				Name:  appcfg.ProxyFlag,
				Usage: "set the download proxy; pass an empty value to clear it",
			},
			cli.StringFlag{
				Name:  appcfg.APISourcesFlag,
				Usage: "fetch versions from public Azul and Adoptium APIs (true or false)",
			},
			cli.StringFlag{
				Name:  appcfg.AllowAutoInstallFlag,
				Usage: "allow one automatic SDKMAN installation attempt (true or false)",
			},
			cli.StringFlag{
				Name:  appcfg.SDKMANInstallURLFlag,
				Usage: "set the HTTPS SDKMAN installer URL",
			},
			cli.Int64Flag{
				Name:  appcfg.SDKMANInstallerMaxBytesFlag,
				Usage: "set the maximum SDKMAN installer download size in bytes",
				Value: appcfg.DefaultSDKMANInstallerMaxBytes,
			},
			cli.StringFlag{
				Name:  appcfg.DismissSDKInstallWarningFlag,
				Usage: "dismiss the SDKMAN install warning (true or false)",
			},
			cli.StringFlag{
				Name:  appcfg.CacheToggleFlag,
				Usage: "enable or disable the JDK catalog cache (true or false)",
			},
			cli.StringFlag{
				Name:  appcfg.CacheTTLFlag,
				Usage: "set cache lifetime, for example 30m or 24h",
			},
		},
		Action: configFunc(config),
	}
}

func configFunc(config *appcfg.Config) func(*cli.Context) error {
	return func(c *cli.Context) error {
		next := *config

		if c.IsSet(appcfg.JavaHomeFlag) {
			next.JavaHome = strings.TrimSpace(c.String(appcfg.JavaHomeFlag))
		}

		if c.IsSet(appcfg.OriginalPathFlag) {
			next.OriginalPath = strings.TrimSpace(c.String(appcfg.OriginalPathFlag))
		}

		if c.IsSet(appcfg.ProxyFlag) {
			next.Proxy = strings.TrimSpace(c.String(appcfg.ProxyFlag))
		}

		if err := next.SetBool(c, appcfg.APISourcesFlag, &next.APISources); err != nil {
			return err
		}

		if err := next.SetBool(c, appcfg.AllowAutoInstallFlag, &next.AllowAutoInstallSDKMAN); err != nil {
			return err
		}

		if err := next.SetBool(c, appcfg.DismissSDKInstallWarningFlag, &next.DismissSDKInstallWarning); err != nil {
			return err
		}

		if c.IsSet(appcfg.SDKMANInstallURLFlag) {
			value, err := appcfg.ParseSDKMANInstallURL(c.String(appcfg.SDKMANInstallURLFlag))
			if err != nil {
				return err
			}

			next.SDKMANInstallURL = value
		}

		if c.IsSet(appcfg.SDKMANInstallerMaxBytesFlag) {
			next.SDKMANInstallerMaxBytes = c.Int64(appcfg.SDKMANInstallerMaxBytesFlag)
			if err := appcfg.ValidateSDKMANInstallerMaxBytes(next.SDKMANInstallerMaxBytes); err != nil {
				return err
			}
		}

		if err := next.SetBool(c, appcfg.CacheToggleFlag, &next.CacheEnabled); err != nil {
			return err
		}

		if c.IsSet(appcfg.CacheTTLFlag) {
			value, err := appcfg.ParseCacheTTL(c.String(appcfg.CacheTTLFlag))
			if err != nil {
				return err
			}

			next.CacheTTL = value
		}

		*config = next
		printConfig(c.App.Writer, config)
		return nil
	}
}

func printConfig(w io.Writer, config *appcfg.Config) {
	fmt.Fprintln(w, "Configuration flags (set with `jvms config --flag=value`):")
	fmt.Fprintf(w, "  --%s=%s\n", appcfg.JavaHomeFlag, config.JavaHome)
	fmt.Fprintf(w, "  --%s=%s\n", appcfg.OriginalPathFlag, config.OriginalPath)
	fmt.Fprintf(w, "  --%s=%s  (empty clears it)\n", appcfg.ProxyFlag, config.Proxy)
	fmt.Fprintf(w, "  --%s=%t  (false disables the public Azul and Adoptium APIs)\n", appcfg.APISourcesFlag, config.APISources)
	fmt.Fprintf(w, "  --%s=%t  (true | false)\n", appcfg.AllowAutoInstallFlag, config.AllowAutoInstallSDKMAN)
	fmt.Fprintf(w, "  --%s=%s  (HTTPS URL)\n", appcfg.SDKMANInstallURLFlag, config.SDKMANInstallURL)
	fmt.Fprintf(w, "  --%s=%d  (bytes)\n", appcfg.SDKMANInstallerMaxBytesFlag, config.SDKMANInstallerMaxBytes)
	fmt.Fprintf(w, "  --%s=%t  (true | false)\n", appcfg.DismissSDKInstallWarningFlag, config.DismissSDKInstallWarning)
	fmt.Fprintf(w, "  --%s=%t  (true | false)\n", appcfg.CacheToggleFlag, config.CacheEnabled)
	fmt.Fprintf(w, "  --%s=%s  (duration, e.g. 30m or 24h)\n", appcfg.CacheTTLFlag, config.CacheTTL)
}
