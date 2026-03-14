package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tjons/spire-load-test/pkg/harness"
)

var DownCmd = &cobra.Command{
	Use:   "down",
	Short: "Tear down the load test environment",
	Long:  `Tear down the load test environment by deleting created agents and registration entries.`,
	RunE:  runDown,
	Args:  cobra.NoArgs,
}

func runDown(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	agents, err := harness.GetAgentsInDocker(ctx)
	if err != nil {
		return fmt.Errorf("failed to get agents in Docker: %w", err)
	}

	fmt.Printf("Found %d agents running, will remove all.\n", len(agents))

	for _, agent := range agents {
		if err := harness.DeleteEntriesForAgent(ctx, agent.AgentID()); err != nil {
			return fmt.Errorf("failed to delete entries for agent %d: %w", agent.AgentID(), err)
		}

		if agent.HasThrasher() {
			if err := harness.StopThrasher(ctx, agent.AgentID()); err != nil {
				return fmt.Errorf("failed to stop thrasher for agent %d: %w", agent.AgentID(), err)
			}
		}

		if err := agent.Teardown(ctx); err != nil {
			return fmt.Errorf("failed to tear down Docker agent %d: %w", agent.AgentID(), err)
		}
	}

	fmt.Printf("Successfully removed %d agents and their entries.\n", len(agents))

	return nil
}
