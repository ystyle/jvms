# SDKMAN provider

On Linux and macOS, JVMS uses SDKMAN for Java catalogs, installation, removal,
and switching. Available JDK distributions and versions come from SDKMAN for
the host platform.

## Setup

Requires `bash`, `curl`, `zip`, and `unzip` on `PATH`. Run as your regular user
without `sudo`. JVMS uses `SDKMAN_DIR` if set, otherwise `~/.sdkman`.

The SDKMAN installer requires Bash 4 or newer. On macOS, run `brew install bash`,
then `export PATH="$(brew --prefix bash)/bin:$PATH"` before `jvms init`.

Download and extract the matching `.tar.gz` archive from the
[releases page](https://github.com/ystyle/jvms/releases). Archive names
start with `jvms_<version>_` and end with:

Platform | Archive suffixes
Linux | `linux_amd64.tar.gz`, `linux_386.tar.gz`, `linux_armv6.tar.gz`, `linux_arm64.tar.gz`
macOS | `darwin_amd64.tar.gz` (Intel), `darwin_arm64.tar.gz` (Apple Silicon)

Extract the archive with `tar -xzf <archive>`.

The ARMv6 binary also supports ARMv7 and ARMv8 in 32 bit mode. Place `jvms` in
a directory on your `PATH`, such as `~/.local/bin`, and make it executable with
`chmod +x ~/.local/bin/jvms`.

With SDKMAN already installed, run `jvms init`. Otherwise follow
[SDKMAN's installation instructions](https://sdkman.io/install/) or enable
JVMS to run its installation script (disabled by default):

```sh
jvms config --allow_auto_install_sdkman=true
jvms init
```

JVMS resets this permission just before running the installer. If the installer
fails or is interrupted, enable it again before retrying.

Open a new terminal after SDKMAN installation so its shell setup takes effect.

## Usage

Run `jvms rls` to see SDKMAN Java identifiers and `jvms list` to see installed
versions. Use those identifiers with `jvms install`, `jvms switch`, `jvms use`,
and `jvms remove`, or run `jvms tui` to open the picker. Switching sets SDKMAN's
default Java version.

Installing a JDK through SDKMAN may update both your current Java version and
the default. JVMS shows a warning in the CLI and install confirmations and
records SDKMAN's actual current selection after installation. To hide the warning:

```sh
jvms config --dismiss_sdk_install_warning=true
```
