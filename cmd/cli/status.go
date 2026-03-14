package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tjons/spire-load-test/pkg/harness"
)

var StatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check the status of the load test environment",
	Long:  `Check the status of the load test environment by listing running agents.`,
	RunE:  runStatus,
	Args:  cobra.NoArgs,
}

func runStatus(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	agents, err := harness.GetAgentsInDocker(ctx)
	if err != nil {
		return fmt.Errorf("failed to get agents in Docker: %w", err)
	}

	var (
		runningAgents    int
		runningThrashers int
	)
	for _, agent := range agents {
		if agent.IsRunning() {
			runningAgents++
		}
		if agent.HasThrasher() {
			runningThrashers++
		}
	}

	fmt.Printf("Found %d agents in Docker, %d of which are running\n", len(agents), runningAgents)
	fmt.Printf("%d thrasher containers are running\n", runningThrashers)

	return nil
}
