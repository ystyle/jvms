package jdk

import (
	"fmt"
	"log"
	"time"
)

func collectProviderVersions(
	versionsOut <-chan JdkVersion,
	results <-chan providerResult,
	mute bool,
	sink func(JdkVersion),
) ([]JdkVersion, []error, error) {
	timeout := time.After(providerFetchTimeout)
	var versions []JdkVersion
	var errs []error

	for versionsOut != nil || results != nil {
		select {
		case version, ok := <-versionsOut:
			if !ok {
				versionsOut = nil
				continue
			}

			versions = append(versions, version)
			if sink != nil {
				sink(version)
			}
		case result, ok := <-results:
			if !ok {
				results = nil
				continue
			}

			if result.err != nil {
				if !mute {
					log.Printf("%s provider failed: %v", result.name, result.err)
				}

				errs = append(errs, result.err)
			}
		case <-timeout:
			timeoutErr := fmt.Errorf("timed out fetching JDK versions after %s", providerFetchTimeout)
			if !mute {
				log.Printf("%s", timeoutErr)
			}
			errs = append(errs, timeoutErr)

			// Keep draining so providers that are still running can finish and
			// their goroutines can exit; do not discard the versions collected
			// from providers that already succeeded.
			go func() {
				for range versionsOut {
				}
				for range results {
				}
			}()

			if len(versions) == 0 {
				return versions, errs, timeoutErr
			}

			return versions, errs, nil
		}
	}

	return versions, errs, nil
}
