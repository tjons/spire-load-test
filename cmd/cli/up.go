package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tjons/spire-load-test/pkg/harness"
)

var UpCmd = &cobra.Command{
	Use:   "up",
	Short: "Initialize the load test environment",
	Long:  `Initialize the load test environment by creating necessary agents and registration entries.`,
	RunE:  runUp,
	Args:  cobra.NoArgs,
}

func runUp(cmd *cobra.Command, args []string) error {
	agentCount, err := cmd.Flags().GetInt("agent-count")
	if err != nil {
		return fmt.Errorf("failed to get agent count: %w", err)
	}

	perAgentEntryCount, err := cmd.Flags().GetInt("per-agent-entry-count")
	if err != nil {
		return fmt.Errorf("failed to get per-agent entry count: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i := 0; i < agentCount; i++ {
		agent, err := harness.NewDockerAgent(ctx, i)
		if err != nil {
			return fmt.Errorf("failed to create Docker agent %d: %w", i, err)
		}

		if err := harness.CreateEntriesForAgent(ctx, perAgentEntryCount, agent.AgentID(), agent.AgentPath()); err != nil {
			return fmt.Errorf("failed to create entries for agent %d: %w", i, err)
		}
	}

	return nil
}
