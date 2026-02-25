package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"vmdev/pkg/config"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all VMs",
	Run: func(cmd *cobra.Command, args []string) {
		entries, err := os.ReadDir("vms")
		if err != nil {
			fmt.Println("No VMs found")
			return
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "NAME\tSTATUS\tTEMPLATE\tIP")

		for _, e := range entries {
			if !e.IsDir() {
				continue
			}

			vmDir := fmt.Sprintf("vms/%s", e.Name())
			cfg, err := config.LoadVMConfig(vmDir)
			if err != nil {
				continue
			}

			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", cfg.Name, cfg.State, cfg.Template, cfg.IP)
		}
		w.Flush()
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
