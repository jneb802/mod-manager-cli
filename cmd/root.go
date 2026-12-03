package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/gofrs/flock"
	"github.com/spf13/cobra"

	"mmcli/internal/config"
	"mmcli/internal/pkgarchive"
)

var verbose bool
var jsonOutput bool

var rootCmd = &cobra.Command{
	Use:   "mmcli",
	Short: "Valheim mod manager for macOS and Linux",
	Long:  "A CLI tool for managing BepInEx mods, profiles, and game launching for Valheim on macOS and Linux.",
}

func Execute() {
	for _, command := range []*cobra.Command{initCmd, installCmd, updateCmd, profileImportCmd, modpackInstallCmd} {
		command.RunE = withPackageLock(command.RunE)
	}
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Output in JSON format for scripting and automation")
}

func withPackageLock(run func(*cobra.Command, []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		paths, err := config.DefaultPaths()
		if err != nil {
			return err
		}
		if err := os.MkdirAll(paths.ConfigDir, 0700); err != nil {
			return err
		}
		lock := flock.New(filepath.Join(paths.ConfigDir, ".mmcli-install.lock"))
		if err := lock.Lock(); err != nil {
			return err
		}
		defer lock.Unlock()
		pkgarchive.CleanLegacy(filepath.Join(paths.ConfigDir, "cache"), args...)
		return run(cmd, args)
	}
}
