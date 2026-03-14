package cli

import (
	"context"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/tjons/spire-load-test/pkg/harness"
)

var RunThrasherCmd = &cobra.Command{
	Use:   "run-thrasher [agent-id]",
	Short: "Run the thrasher workload for a specific agent",
	Long:  `Run the thrasher workload for a specific agent by creating and starting a Docker container that performs attestation load testing.`,
	RunE:  runThrasher,
	Args:  cobra.MaximumNArgs(1),
}

func runThrasher(cmd *cobra.Command, args []string) error {
	if len(args) != 1 {
		fmt.Printf("Agent ID not provided, will run thrasher for all agents\n")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	agents, err := harness.GetAgentsInDocker(ctx)
	if err != nil {
		return fmt.Errorf("failed to get agents in Docker: %w", err)
	}

	for _, agent := range agents {
		agentID := strconv.Itoa(agent.AgentID())
		if len(args) == 0 || agentID == args[0] {
			if err := harness.RunThrasher(ctx, agent.AgentID()); err != nil {
				return fmt.Errorf("failed to run thrasher for agent %d: %w", agent.AgentID(), err)
			}
			fmt.Printf("Successfully started thrasher for agent %d\n", agent.AgentID())
		}
	}

	return nil
}
