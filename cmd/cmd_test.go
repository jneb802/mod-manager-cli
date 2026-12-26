package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

// TestAllCommandsRegistered verifies that all expected commands are registered on the root.
func TestAllCommandsRegistered(t *testing.T) {
	expectedTopLevel := []string{
		"install",
		"remove",
		"list",
		"enable",
		"disable",
		"update",
		"check-updates",
		"anticheat",
		"start",
		"logs",
		"init",
		"version",
		"tui",
		"profile",
		"config",
		"server",
		"modpack",
		"bepinex",
		"dep",
	}

	commands := make(map[string]bool)
	for _, cmd := range rootCmd.Commands() {
		commands[cmd.Name()] = true
	}

	for _, name := range expectedTopLevel {
		if !commands[name] {
			t.Errorf("missing top-level command: %s", name)
		}
	}
}

// TestProfileSubcommands verifies profile has all its subcommands.
func TestProfileSubcommands(t *testing.T) {
	expected := []string{"create", "list", "switch", "delete", "import", "open"}

	var profileCmd *cobra.Command
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "profile" {
			profileCmd = cmd
			break
		}
	}
	if profileCmd == nil {
		t.Fatal("profile command not found")
	}

	subcommands := make(map[string]bool)
	for _, cmd := range profileCmd.Commands() {
		subcommands[cmd.Name()] = true
	}

	for _, name := range expected {
		if !subcommands[name] {
			t.Errorf("missing profile subcommand: %s", name)
		}
	}
}

// TestConfigSubcommands verifies config has all its subcommands.
func TestConfigSubcommands(t *testing.T) {
	expected := []string{"list", "diff", "push", "pull", "open", "clean"}

	var configCmd *cobra.Command
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "config" {
			configCmd = cmd
			break
		}
	}
	if configCmd == nil {
		t.Fatal("config command not found")
	}

	subcommands := make(map[string]bool)
	for _, cmd := range configCmd.Commands() {
		subcommands[cmd.Name()] = true
	}

	for _, name := range expected {
		if !subcommands[name] {
			t.Errorf("missing config subcommand: %s", name)
		}
	}
}

// TestServerSubcommands verifies server has all its subcommands.
func TestServerSubcommands(t *testing.T) {
	expected := []string{
		"add", "list", "switch", "remove",
		"status", "start", "stop", "restart",
		"logs", "settings", "update",
	}

	var serverCmd *cobra.Command
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "server" {
			serverCmd = cmd
			break
		}
	}
	if serverCmd == nil {
		t.Fatal("server command not found")
	}

	subcommands := make(map[string]bool)
	for _, cmd := range serverCmd.Commands() {
		subcommands[cmd.Name()] = true
	}

	for _, name := range expected {
		if !subcommands[name] {
			t.Errorf("missing server subcommand: %s", name)
		}
	}
}

// TestModpackSubcommands verifies modpack has all its subcommands.
func TestModpackSubcommands(t *testing.T) {
	expected := []string{"sync", "publish"}

	var modpackCmd *cobra.Command
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "modpack" {
			modpackCmd = cmd
			break
		}
	}
	if modpackCmd == nil {
		t.Fatal("modpack command not found")
	}

	subcommands := make(map[string]bool)
	for _, cmd := range modpackCmd.Commands() {
		subcommands[cmd.Name()] = true
	}

	for _, name := range expected {
		if !subcommands[name] {
			t.Errorf("missing modpack subcommand: %s", name)
		}
	}
}

// TestDepSubcommands verifies dep has all its subcommands and flags.
func TestDepSubcommands(t *testing.T) {
	expected := []string{"ignore", "unignore", "list"}

	subcommands := make(map[string]bool)
	for _, cmd := range depCmd.Commands() {
		subcommands[cmd.Name()] = true
	}
	for _, name := range expected {
		if !subcommands[name] {
			t.Errorf("missing dep subcommand: %s", name)
		}
	}
	if depCmd.PersistentFlags().Lookup("profile") == nil {
		t.Error("dep is missing --profile")
	}
	if depIgnoreCmd.Flags().Lookup("replaced-by") == nil {
		t.Error("dep ignore is missing --replaced-by")
	}
}

func TestDepName(t *testing.T) {
	tests := []struct {
		input   string
		want    string
		wantErr bool
	}{
		{input: "HugotheDwarf-More_and_Modified_Player_Cloth_Colliders", want: "HugotheDwarf-More_and_Modified_Player_Cloth_Colliders"},
		{input: "HugotheDwarf-More_and_Modified_Player_Cloth_Colliders-3.1.0", want: "HugotheDwarf-More_and_Modified_Player_Cloth_Colliders"},
		{input: "Author-My-Cool-Mod", want: "Author-My-Cool-Mod"},
		{input: "Author-My-Cool-Mod-1.0.0", want: "Author-My-Cool-Mod"},
		{input: "NoDash", wantErr: true},
		{input: "Owner-", wantErr: true},
		{input: "-Name", wantErr: true},
		{input: "Owner-1.0.0", want: "Owner-1.0.0"},
	}
	for _, tt := range tests {
		got, err := depName(tt.input)
		if tt.wantErr {
			if err == nil {
				t.Errorf("depName(%q) = %q, want error", tt.input, got)
			}
			continue
		}
		if err != nil || got != tt.want {
			t.Errorf("depName(%q) = %q, %v; want %q", tt.input, got, err, tt.want)
		}
	}
}

// TestServerSettingsSetSubcommand verifies the nested settings set command exists.
func TestServerSettingsSetSubcommand(t *testing.T) {
	var serverCmd *cobra.Command
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "server" {
			serverCmd = cmd
			break
		}
	}
	if serverCmd == nil {
		t.Fatal("server command not found")
	}

	var settingsCmd *cobra.Command
	for _, cmd := range serverCmd.Commands() {
		if cmd.Name() == "settings" {
			settingsCmd = cmd
			break
		}
	}
	if settingsCmd == nil {
		t.Fatal("server settings command not found")
	}

	subcommands := make(map[string]bool)
	for _, cmd := range settingsCmd.Commands() {
		subcommands[cmd.Name()] = true
	}

	if !subcommands["set"] {
		t.Error("missing server settings set subcommand")
	}
}

// TestRootFlags verifies global flags are registered.
func TestRootFlags(t *testing.T) {
	flags := rootCmd.PersistentFlags()

	if flags.Lookup("verbose") == nil {
		t.Error("missing --verbose flag")
	}
	if flags.Lookup("json") == nil {
		t.Error("missing --json flag")
	}
}

// TestInstallFlags verifies install command flags.
func TestInstallFlags(t *testing.T) {
	var installCmd *cobra.Command
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "install" {
			installCmd = cmd
			break
		}
	}
	if installCmd == nil {
		t.Fatal("install command not found")
	}

	flags := installCmd.Flags()
	if flags.Lookup("client") == nil {
		t.Error("missing --client flag")
	}
	if flags.Lookup("server") == nil {
		t.Error("missing --server flag")
	}
}

// TestRemoveFlags verifies remove command flags.
func TestRemoveFlags(t *testing.T) {
	var removeCmd *cobra.Command
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "remove" {
			removeCmd = cmd
			break
		}
	}
	if removeCmd == nil {
		t.Fatal("remove command not found")
	}

	flags := removeCmd.Flags()
	if flags.Lookup("server") == nil {
		t.Error("missing --server flag")
	}
}

