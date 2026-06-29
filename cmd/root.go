package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/arturcarvalho/roost/internal/config"
	"github.com/arturcarvalho/roost/internal/installer"
	"github.com/arturcarvalho/roost/internal/tui"
	"github.com/spf13/cobra"
)

var pickFlag string

var rootCmd = &cobra.Command{
	Use:   "roost <owner/repo>",
	Short: "Fetch and install configs from a GitHub repo",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		slug := args[0]

		fmt.Printf("Cloning %s...\n", slug)
		repo, err := config.CloneRepo(slug)
		if err != nil {
			return err
		}
		defer repo.Cleanup()

		configs, err := config.Scan(repo)
		if err != nil {
			return err
		}
		if len(configs) == 0 {
			fmt.Println("No configs found for this OS.")
			return nil
		}

		var chosen []int

		if pickFlag != "" {
			wanted := map[string]bool{}
			for _, name := range strings.Split(pickFlag, ",") {
				wanted[strings.TrimSpace(name)] = true
			}
			for i, c := range configs {
				if wanted[c.Name] {
					chosen = append(chosen, i)
				}
			}
			if len(chosen) == 0 {
				return fmt.Errorf("none of the requested configs found: %s", pickFlag)
			}
		} else {
			items := make([]tui.Item, len(configs))
			for i, c := range configs {
				items[i] = tui.Item{Label: c.Name, SubLabel: c.Platform}
			}
			chosen, err = tui.Run(items)
			if err != nil {
				return err
			}
			if len(chosen) == 0 {
				fmt.Println("Nothing selected.")
				return nil
			}
		}

		fmt.Println()
		for _, i := range chosen {
			c := configs[i]
			dst := installer.Resolve(c.Name)
			fmt.Printf("Installing %s → %s\n", c.Name, dst)
			if err := installer.Install(c.SrcPath, dst); err != nil {
				fmt.Fprintf(os.Stderr, "  error: %v\n", err)
			} else {
				fmt.Printf("  ✓ done\n")
			}
		}

		return nil
	},
}

func Execute() {
	rootCmd.Flags().StringVar(&pickFlag, "pick", "", "comma-separated list of configs to install non-interactively")
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
