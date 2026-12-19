package app

import (
	"fmt"
	"os"
	"strings"

	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/spf13/cobra"
)

var (
	flagContext  string
	flagURL      string
	flagReadOnly bool
	flagCommand  string
	flagLogLevel string
	version      = "1.0.0"
)

func Execute() error {
	root := &cobra.Command{
		Use:   "jf9s",
		Short: "A k9s-style terminal UI for JFrog",
		RunE:  runRoot,
	}
	root.PersistentFlags().StringVar(&flagContext, "context", "", "context id")
	root.PersistentFlags().StringVar(&flagURL, "url", "", "platform URL (credentials from JF9S_ACCESS_TOKEN or JF9S_USER/JF9S_PASSWORD)")
	root.PersistentFlags().BoolVar(&flagReadOnly, "readonly", false, "disable write actions")
	root.PersistentFlags().StringVarP(&flagCommand, "command", "c", "", "start in a view, e.g. -c 'repos docker-local'")
	root.PersistentFlags().StringVar(&flagLogLevel, "log-level", "", "log level")

	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println(version)
		},
	})
	root.AddCommand(&cobra.Command{
		Use:   "info",
		Short: "Print config paths, contexts and log file",
		RunE: func(cmd *cobra.Command, args []string) error {
			resolved, err := config.Resolve(config.Options{URL: flagURL, ContextID: flagContext, ReadOnly: flagReadOnly})
			if err != nil {
				return err
			}
			fmt.Printf("config: %s\n", config.ConfigFile())
			fmt.Printf("jf cli: %s\n", config.JFCLIConfigPath())
			fmt.Printf("log: %s\n", resolved.File.JF9s.LogFile)
			fmt.Printf("jf: %v %s\n", resolved.JFPresent, resolved.JFVersion)
			fmt.Printf("current: %s\n", resolved.Current.ID)
			for _, c := range resolved.Contexts {
				fmt.Printf("  %s  %s  %s  %s\n", c.ID, c.Source, c.URL, c.AuthType())
			}
			if resolved.Hint != "" {
				fmt.Println(resolved.Hint)
			}
			return nil
		},
	})
	return root.Execute()
}

func runRoot(cmd *cobra.Command, args []string) error {
	resolved, err := config.Resolve(config.Options{URL: flagURL, ContextID: flagContext, ReadOnly: flagReadOnly})
	if err != nil {
		return err
	}
	if flagLogLevel != "" {
		resolved.File.JF9s.LogLevel = flagLogLevel
	}
	if flagCommand != "" {
		parts := strings.Fields(flagCommand)
		if len(parts) > 0 {
			resolved.File.JF9s.UI.DefaultView = parts[0]
		}
	} else if len(args) > 0 {
		resolved.File.JF9s.UI.DefaultView = args[0]
	}
	application, err := New(resolved)
	if err != nil {
		return err
	}
	if flagCommand != "" {
		application.runCommand(flagCommand)
	} else if len(args) > 0 {
		application.runCommand(strings.Join(args, " "))
	}
	if err := application.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return err
	}
	return nil
}
