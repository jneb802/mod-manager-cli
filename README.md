<p align="center">
  <img src="mmcliBanner.png" alt="mmcli banner" />
</p>

# mmcli

A command-line Valheim mod manager for macOS and Linux. Installs mods from [Thunderstore](https://thunderstore.io/c/valheim/) and [Hexium](https://valheim.hexium.gg), manages profiles, and launches the game with BepInEx.

## Install

### Shell script (recommended)

```
curl -fsSL https://raw.githubusercontent.com/jneb802/mod-manager-cli/main/install.sh | bash
```

The installer uses a user-writable location and does not require a password. It updates an existing writable `mmcli` install, installs to a writable directory already on your `PATH`, or installs to `~/.local/bin`.

If it installs to `~/.local/bin` and your shell cannot find `mmcli`, the installer adds this to your shell profile:

```
export PATH="$HOME/.local/bin:$PATH"
```

Restart your terminal, or run the `source` command printed by the installer.

### Homebrew

```
brew install jneb802/tap/mmcli
```

### Manual download

Download the latest binary for your platform from [Releases](https://github.com/jneb802/mod-manager-cli/releases), then:

```
mkdir -p ~/.local/bin
binary=mmcli-linux-amd64 # or mmcli-darwin-arm64 / mmcli-darwin-amd64
chmod +x "$binary"
mv "$binary" ~/.local/bin/mmcli
```

## Getting Started

```
mmcli init
```

This detects your Valheim install, installs BepInEx, and creates a default profile.

## Updating BepInEx

```
mmcli bepinex update
```

Installs the latest BepInExPack_Valheim over your current install. Mods, profiles, and your `BepInEx.cfg` are kept. Close Valheim first.

On Apple Silicon Macs, BepInExPack 5.4.2360 and later run Valheim natively instead of under Rosetta. Installs made by older mmcli versions still use Rosetta until you run this command. If mods fail to load natively, set `archpreference="x86_64"` in `run_bepinex.sh` inside the Valheim folder to go back to Rosetta.

## Interactive TUI

```
mmcli tui
```

A terminal UI for browsing, toggling, installing, updating, and removing mods with keyboard shortcuts.

## Launching the Game

```
mmcli start
```

Launches Valheim with BepInEx loaded and streams logs to the terminal.

## Installing Mods

```
mmcli install RandyKnapp-EpicLoot
```

Dependencies are resolved and installed automatically.

Both Thunderstore and Hexium are searched, so mods that are only published on
one of them install the same way. A package URL from either site works too:

```
mmcli install https://thunderstore.io/c/valheim/p/RandyKnapp/EpicLoot/
mmcli install https://valheim.hexium.gg/mods/Azumatt/AzuAutoStore
```

When both registries carry a mod, the higher version is used, so
`mmcli check-updates` reports a newer Hexium build of a mod that also exists on
Thunderstore.

### Ignoring a Dependency

A profile can skip a dependency that a mod declares, for example when another
mod replaces it. Install and update then do not install the ignored mod or its
own dependencies. An explicit `mmcli install <mod>` still installs it.

```
mmcli dep ignore HugotheDwarf-More_and_Modified_Player_Cloth_Colliders --replaced-by local-PlayerCapeColliders
mmcli dep list                    # show ignored dependencies (--json for scripts)
mmcli dep unignore <Owner-Name>   # install it again with the next install or update
```

The setting is stored per profile. The commands act on the active profile, or
on the profile given with `--profile <name>`. `dep ignore` does not remove a
copy that is already installed; run `mmcli remove <Owner-Name>` for that.

## Managing Mods

```
mmcli list                        # show installed mods
mmcli remove <mod>                # remove a mod and orphaned dependencies
```

## Profiles

Profiles let you maintain separate sets of mods (e.g. one for solo, one for a modded server).

```
mmcli profile create <name>
mmcli profile switch <name>
mmcli profile list
mmcli profile delete <name>
mmcli profile import <url|code>   # import from r2modman/Thunderstore profile code
mmcli profile open                # open profile folder in Finder
```
