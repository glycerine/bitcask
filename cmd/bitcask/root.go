package main

import (
	"fmt"
	"os"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"go.mills.io/bitcask/v2/internal"
)

// RootCmd represents the base command when called without any subcommands
func RootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "bitcask",
		Version: internal.FullVersion(),
		Short:   "Command-line tools for bitcask",
		Long: `This is the command-line tool to interact with a bitcask database.

This lets you get, set and delete key/value pairs as well as perform merge
(or compaction) operations. This tool serves as an example implementation
however is also intended to be useful in shell scripts.`,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			// set logging level
			if viper.GetBool("debug") {
				log.SetLevel(log.DebugLevel)
			} else {
				log.SetLevel(log.InfoLevel)
			}
		},
		SilenceErrors: true,
		SilenceUsage:  true,
	}

	cmd.PersistentFlags().BoolP(
		"debug", "d", false,
		"Enable debug logging",
	)

	cmd.PersistentFlags().StringP(
		"path", "p", "/tmp/bitcask",
		"Path to Bitcask database",
	)

	if err := viper.BindPFlag("path", cmd.PersistentFlags().Lookup("path")); err != nil {
		log.Fatal("error binding path flag")
	}
	viper.SetDefault("path", "/tmp/bitcask")

	if err := viper.BindPFlag("debug", cmd.PersistentFlags().Lookup("debug")); err != nil {
		log.Fatal("error binding debug flag")
	}
	viper.SetDefault("debug", false)

	return cmd
}

// Execute adds all child commands to the root command
// and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	cobra.OnInitialize(func() {
		viper.SetEnvPrefix("bitcask")
		viper.AutomaticEnv()
	})

	root := RootCmd()

	// Sub-commands
	root.AddCommand(DelCmd())
	root.AddCommand(ExportCmd())
	root.AddCommand(GetCmd())
	root.AddCommand(ImportCmd())
	root.AddCommand(InitCmd())
	root.AddCommand(KeysCmd())
	root.AddCommand(MergeCmd())
	root.AddCommand(PutCmd())
	root.AddCommand(RangeCmd())
	root.AddCommand(RecoverCmd())
	root.AddCommand(ScanCmd())
	root.AddCommand(StatsCmd())

	if err := root.Execute(); err != nil {
		fmt.Fprintf(root.ErrOrStderr(), "%s\n", err)
		os.Exit(1)
	}
}
