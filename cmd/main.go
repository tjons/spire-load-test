package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path"
	"time"

	"github.com/spf13/cobra"
	"github.com/tjons/spire-load-test/cmd/cli"
	"github.com/tjons/spire-load-test/pkg/harness"
)

var (
	dataDirectory      string
	agentSocketPath    string
	spireServerAddress string
	agentCount         int
	perAgentEntryCount int

	callCount int
)

func init() {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting current working directory: %v\n", err)
		os.Exit(1)
	}

	rootCmd.PersistentFlags().StringVar(&dataDirectory, "wd", path.Join(wd, ".data"), "Working directory for the load test")
	rootCmd.PersistentFlags().StringVar(&agentSocketPath, "agent-socket-path", "unix:///tmp/spire-agent/public/api.sock", "Path to the SPIRE agent socket for the load test tool to retrieve an admin SVID")
	rootCmd.PersistentFlags().StringVar(&spireServerAddress, "spire-server-address", "localhost:8081", "Address of the SPIRE server for the load test tool to connect to")

	cli.UpCmd.Flags().IntVar(&agentCount, "agent-count", 10, "Number of agents to create in Docker for the load test")
	cli.UpCmd.Flags().IntVar(&perAgentEntryCount, "per-agent-entry-count", 100, "Number of registration entries to create per agent for the load test")

	cli.RunCallCmd.Flags().IntVar(&callCount, "times", 100, "Number of repetitions to perform for the specified call in the load test")

	rootCmd.AddCommand(cli.UpCmd, cli.DownCmd, cli.StatusCmd, cli.RunThrasherCmd, cli.RunCallCmd)
}

func runLoadTest(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	flag.Parse()
	l := log.New(os.Stdout, "", log.LstdFlags)
	l.Printf("Test workload running with socket path: %s", agentSocketPath)

	return ctx.Err()
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error executing command: %v\n", err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "spire-load-test",
	Short: "A load testing tool for SPIRE deployments",
	Long: `A load testing tool for SPIRE deployments.

	spire-load-test can be used to create a specified number of agents and registration entries,
	as well as perform various operations such as fetching SVIDs and listing entries.`,

	Args: cobra.ArbitraryArgs,
	RunE: runLoadTest,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if _, err := os.Stat(dataDirectory); os.IsNotExist(err) {
			if err := os.MkdirAll(dataDirectory, 0755); err != nil {
				return fmt.Errorf("failed to create data directory: %w", err)
			}
		}

		harness.Configure(dataDirectory, agentSocketPath, spireServerAddress, agentCount, perAgentEntryCount, time.Now().UnixNano())

		return nil
	},
}
