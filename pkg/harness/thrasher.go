package harness

import (
	"context"
	"fmt"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
)

func RunThrasher(ctx context.Context, agentID int) error {
	name := thrasherNameForAgent(agentID)

	apiClient, err := client.New(client.FromEnv)
	if err != nil {
		return fmt.Errorf("failed to create Docker client: %w", err)
	}
	defer apiClient.Close()

	resp, err := apiClient.ContainerCreate(ctx, client.ContainerCreateOptions{
		Name: name,
		Config: &container.Config{
			User:  "501",
			Image: "spire-loadtest-workload:latest",
			Env: []string{
				"HTTP_PROXY=''",
				"HTTPS_PROXY=''",
				"http_proxy=''",
				"https_proxy=''",
			},
			ExposedPorts: network.PortSet{
				// network.MustParsePort(fmt.Sprintf("%d/tcp", getTelemetryPort(index))): struct{}{},
			},
			Entrypoint: []string{
				"./main",
			},
		},
		// NetworkingConfig: &network.NetworkingConfig{
		// 	EndpointsConfig: map[string]*network.EndpointSettings{
		// 		"alloy-example_default": {
		// 			NetworkID: "alloy-example_default",
		// 		},
		// 	},
		// },
		HostConfig: &container.HostConfig{
			Binds: []string{
				fmt.Sprintf("spire-agent-volume-%d:/tmp/spire-agent/public/:rw", agentID),
			},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create Thrasher container: %w", err)
	}

	if _, err := apiClient.ContainerStart(ctx, resp.ID, client.ContainerStartOptions{}); err != nil {
		return fmt.Errorf("failed to start Thrasher container: %w", err)
	}

	return nil
}

func thrasherNameForAgent(agentID int) string {
	return fmt.Sprintf("spire-loadtest-agent-thrasher-%d", agentID)
}

func StopThrasher(ctx context.Context, agentID int) error {
	name := thrasherNameForAgent(agentID)

	apiClient, err := client.New(client.FromEnv)
	if err != nil {
		return fmt.Errorf("failed to create Docker client: %w", err)
	}
	defer apiClient.Close()

	_, err = apiClient.ContainerStop(ctx, name, client.ContainerStopOptions{})
	if err != nil {
		return fmt.Errorf("failed to stop Thrasher container: %w", err)
	}

	_, err = apiClient.ContainerRemove(ctx, name, client.ContainerRemoveOptions{
		Force: true,
	})
	if err != nil {
		return fmt.Errorf("failed to remove Thrasher container: %w", err)
	}

	return nil
}
