package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"mmcli/internal/config"
)

var depCmd = &cobra.Command{
	Use:   "dep",
	Short: "Manage ignored dependencies of a profile",
	Long: `Manage the dependencies that installs skip in a profile. When a mod declares an
ignored dependency, install, update and profile import do not install it or
its own dependencies. An explicit 'mmcli install <mod>' still installs it.
Commands act on the active profile unless --profile is given.`,
}

var depIgnoreCmd = &cobra.Command{
	Use:   "ignore <Owner-Name>",
	Short: "Skip a dependency in installs, optionally naming the mod that replaces it",
	Long: `Record that the profile does not want the Owner-Name dependency. Installs and
updates then skip it. --replaced-by names the mod that provides it instead;
mmcli shows that name and does not install or check the replacement.
This command does not remove a copy that is already installed; use
'mmcli remove' for that.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		paths, reg, profile, err := loadDepProfile(cmd)
		if err != nil {
			return err
		}
		name, err := depName(args[0])
		if err != nil {
			return err
		}
		replacement, _ := cmd.Flags().GetString("replaced-by")
		reg.IgnoreDependency(profile, name, replacement)
		if err := config.SaveRegistry(paths, reg); err != nil {
			return err
		}

		if replacement == "" {
			fmt.Printf("Ignoring dependency %s in profile '%s'\n", name, profile)
		} else {
			fmt.Printf("Ignoring dependency %s in profile '%s' (replaced by %s)\n", name, profile, replacement)
		}
		if _, installed := reg.GetMod(profile, name); installed {
			fmt.Printf("%s is still installed. Run 'mmcli remove %s' to remove it.\n", name, name)
		}
		return nil
	},
}

var depUnignoreCmd = &cobra.Command{
	Use:   "unignore <Owner-Name>",
	Short: "Stop skipping a dependency in installs",
	Long: `Remove the Owner-Name dependency from the profile's ignored dependencies.
The next install or update of a mod that declares it installs it again.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		paths, reg, profile, err := loadDepProfile(cmd)
		if err != nil {
			return err
		}
		name, err := depName(args[0])
		if err != nil {
			return err
		}
		if !reg.UnignoreDependency(profile, name) {
			return fmt.Errorf("dependency %s is not ignored in profile '%s'", name, profile)
		}
		if err := config.SaveRegistry(paths, reg); err != nil {
			return err
		}
		fmt.Printf("Stopped ignoring dependency %s in profile '%s'\n", name, profile)
		return nil
	},
}

var depListCmd = &cobra.Command{
	Use:   "list",
	Short: "List the ignored dependencies of a profile",
	Long:  `List the profile's ignored dependencies and their replacements. Use --json for machine-readable output.`,
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		_, reg, profile, err := loadDepProfile(cmd)
		if err != nil {
			return err
		}
		ignored := reg.GetSettings(profile).IgnoredDependencies

		type ignoredJSON struct {
			Name       string `json:"name"`
			ReplacedBy string `json:"replaced_by"`
		}
		items := make([]ignoredJSON, 0, len(ignored))
		for name, replacement := range ignored {
			items = append(items, ignoredJSON{Name: name, ReplacedBy: replacement})
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })

		if jsonOutput {
			return json.NewEncoder(os.Stdout).Encode(items)
		}
		if len(items) == 0 {
			fmt.Printf("No ignored dependencies in profile '%s'.\n", profile)
			return nil
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "DEPENDENCY\tREPLACED BY")
		for _, item := range items {
			replacement := item.ReplacedBy
			if replacement == "" {
				replacement = "-"
			}
			fmt.Fprintf(w, "%s\t%s\n", item.Name, replacement)
		}
		return w.Flush()
	},
}

// loadDepProfile loads the registry and the profile named by --profile, or
// the active profile when the flag is empty.
func loadDepProfile(cmd *cobra.Command) (config.Paths, config.Registry, string, error) {
	paths, cfg, err := loadConfig()
	if err != nil {
		return config.Paths{}, config.Registry{}, "", err
	}
	reg, err := config.LoadRegistry(paths)
	if err != nil {
		return config.Paths{}, config.Registry{}, "", err
	}
	profile, _ := cmd.Flags().GetString("profile")
	if profile == "" {
		profile = cfg.ActiveProfile
	}
	if _, err := os.Stat(paths.ProfileDir(profile)); err != nil {
		return config.Paths{}, config.Registry{}, "", fmt.Errorf("profile '%s' does not exist", profile)
	}
	return paths, reg, profile, nil
}

var depVersionSuffix = regexp.MustCompile(`^\d+(\.\d+)*$`)

// depName returns the Owner-Name of a dependency given as Owner-Name or
// Owner-Name-Version.
func depName(arg string) (string, error) {
	parts := strings.Split(arg, "-")
	if len(parts) >= 3 && depVersionSuffix.MatchString(parts[len(parts)-1]) {
		parts = parts[:len(parts)-1]
	}
	if len(parts) < 2 || parts[0] == "" || parts[len(parts)-1] == "" {
		return "", fmt.Errorf("dependency must be Owner-Name, got %q", arg)
	}
	return strings.Join(parts, "-"), nil
}

func init() {
	rootCmd.AddCommand(depCmd)
	depCmd.PersistentFlags().String("profile", "", "Profile to change (default: the active profile)")
	depIgnoreCmd.Flags().String("replaced-by", "", "Mod that replaces the dependency (shown in output only)")
	depCmd.AddCommand(depIgnoreCmd)
	depCmd.AddCommand(depUnignoreCmd)
	depCmd.AddCommand(depListCmd)
}
