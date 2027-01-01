package cli

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/ystyle/jvms/internal/platform"

	appcfg "github.com/ystyle/jvms/internal/config"
)

type manualActivationManager struct{ recordingManager }

func (*manualActivationManager) RequiresManualActivation() bool { return true }

func TestActivationHintOnlyAfterStandaloneInstall(t *testing.T) {
	manager := &manualActivationManager{}
	var output bytes.Buffer
	if err := installVersionWithOutput(manager, "21", &output); err != nil {
		t.Fatal(err)
	}

	if !strings.HasSuffix(output.String(), "Installed JDK 21. Use `jvms switch 21` to activate it.\n") {
		t.Fatalf("missing activation hint after install: %s", output.String())
	}

	output.Reset()
	if err := switchExactVersionWithOutput(appcfg.NewConfig(), manager, "25", true, &output); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(output.String(), "jvms switch") {
		t.Fatalf("unexpected activation hint during use: %s", output.String())
	}
}

type installWarningManager struct {
	recordingManager
}

func (m *installWarningManager) InstallWarning() string {
	return "SDKMAN may change your default/current Java version."
}

func TestInstallPrintsWarningWithoutConfirmation(t *testing.T) {
	manager := &installWarningManager{}
	var output bytes.Buffer
	if err := installVersionWithOutput(manager, "21.0.8-tem", &output); err != nil {
		t.Fatal(err)
	}

	if manager.installedV != "21.0.8-tem" || manager.switchedV != "" {
		t.Fatalf("install should delegate directly without switching: %+v", manager)
	}

	if !strings.Contains(output.String(), manager.InstallWarning()) || strings.Contains(output.String(), "Continue?") {
		t.Fatalf("expected an informational warning without a confirmation: %s", output.String())
	}
	if strings.Contains(output.String(), "jvms switch") {
		t.Fatalf("unexpected activation hint for SDKMAN: %s", output.String())
	}
}

func TestAlreadyInstalledQuietActions(t *testing.T) {
	manager := &manualActivationManager{}
	manager.installed = []platform.Installation{{Version: "25"}}
	config := &appcfg.Config{}
	var output bytes.Buffer
	if err := installVersionWithOutput(manager, "25", &output); err != nil {
		t.Fatal(err)
	}

	if strings.Contains(output.String(), "jvms switch") {
		t.Fatalf("unexpected activation hint for an installed version: %s", output.String())
	}

	if manager.installedV != "" {
		t.Fatal("reinstalled existing version")
	}

	if err := switchExactVersionWithOutput(config, manager, "25", true, io.Discard); err != nil {
		t.Fatal(err)
	}

	if manager.installedV != "" || manager.switchedV != "25" || config.CurrentJDKVersion != "25" {
		t.Fatalf("existing version was not activated correctly: %+v", manager)
	}
}
