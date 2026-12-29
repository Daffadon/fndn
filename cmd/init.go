package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "fndn",
	Short: "fndn - Foundation for Go projects",
	Long: `fndn helps you bootstrap Go backend projects with clean architecture.
It provides commands to initialize modules, generate boilerplate, and scaffold features.`,
	SilenceErrors: true,
	SilenceUsage:  true,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Run `fndn --help` to see available commands.")
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(generateCmd)
	generateCmd.AddCommand(frameworkCmd)
	generateCmd.AddCommand(dbCmd)
	generateCmd.AddCommand(mqCmd)
	generateCmd.AddCommand(cacheCmd)
	generateCmd.AddCommand(storageCmd)
}

func SetVersionInfo(version, commit, date string) {
	if version == "" {
		version = "dev"
	}
	v := version
	if commit != "" {
		v += " (commit " + commit + ")"
	}
	if date != "" {
		v += " built " + date
	}
	rootCmd.Version = v
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
