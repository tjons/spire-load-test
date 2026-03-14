package harness

import (
	"bytes"
	"context"
	crand "crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	v1 "github.com/moby/docker-image-spec/specs-go/v1"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
)

const agentTelemetryPort = 9991

func renderAgentConfig(agent *dockerAgent) string {
	return fmt.Sprintf(`agent {
    data_dir = "/var/lib/spire-agent/.data"
    log_level = "DEBUG"
    server_address = "host.docker.internal"
    server_port = "8081"
    socket_path ="/tmp/spire-agent/public/api/agent.sock"
    insecure_bootstrap = true
    trust_domain = "example.org"
	log_source_location = true
}

plugins {
    NodeAttestor "x509pop" {
        plugin_data {
			private_key_path = "./conf/agent/dummy_x509pop_key.pem"
			certificate_path = "./conf/agent/dummy_x509pop_cert.pem"
        }
    }
    KeyManager "disk" {
        plugin_data {
            directory = "/var/lib/spire-agent/.data"
        }
    }
    WorkloadAttestor "unix" {
        plugin_data {
        }
    }
}

telemetry {
    Prometheus {
        port = %d
		host = "0.0.0.0"
    }
}

health_checks {
	listener_enabled = true
	bind_address = "0.0.0.0"
	bind_port = "8080"
	live_path = "/live"
	ready_path = "/ready"
}
`, agentTelemetryPort)
}

type dockerAgent struct {
	isRunning   bool
	hasThrasher bool
	agentIndex  int
	name        string
	containerID string
	agentDir    string
	agentPath   string
}

func (d *dockerAgent) IsRunning() bool {
	return d.isRunning
}

func (d *dockerAgent) HasThrasher() bool {
	return d.hasThrasher
}

func (d *dockerAgent) AgentID() int {
	return d.agentIndex
}

func (d *dockerAgent) AgentPath() string {
	return d.agentPath
}

func (d *dockerAgent) Name() string {
	return d.name
}

func createDummyCertAndKey(agentName, agentDir string) error {
	dummyKeyPath := fmt.Sprintf("%s/dummy_x509pop_key.pem", agentDir)
	dummyCertPath := fmt.Sprintf("%s/dummy_x509pop_cert.pem", agentDir)

	dummyCaCrtPath := path.Join(dataDirectory, "..", "loadtest-pki", "ca.crt")
	dummyCaKeyPath := path.Join(dataDirectory, "..", "loadtest-pki", "ca.key")

	dummyCaCrt, err := os.ReadFile(dummyCaCrtPath)
	if err != nil {
		return fmt.Errorf("failed to read dummy CA certificate: %w", err)
	}

	block, _ := pem.Decode(dummyCaCrt)
	if block == nil {
		return fmt.Errorf("failed to decode dummy CA certificate PEM")
	}

	dummyCa, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return fmt.Errorf("failed to parse dummy CA certificate: %w", err)
	}

	dummyCaKey, err := os.ReadFile(dummyCaKeyPath)
	if err != nil {
		return fmt.Errorf("failed to read dummy CA key: %w", err)
	}

	dummyCaKeyBlock, _ := pem.Decode(dummyCaKey)
	if dummyCaKeyBlock == nil {
		return fmt.Errorf("failed to decode dummy CA key PEM")
	}

	dummyCaPrivateKey, err := x509.ParsePKCS8PrivateKey(dummyCaKeyBlock.Bytes)
	if err != nil {
		return fmt.Errorf("failed to parse dummy CA private key: %w", err)
	}

	agentCert := &x509.Certificate{
		SerialNumber: big.NewInt(rand.Int63()),
		Subject: pkix.Name{
			CommonName: agentName,
		},
		NotBefore: time.Now(),
		NotAfter:  time.Now().AddDate(0, 0, 3),
		KeyUsage:  x509.KeyUsageDigitalSignature,
	}

	certPrivateKey, err := rsa.GenerateKey(crand.Reader, 4096)
	if err != nil {
		return err
	}

	certBytes, err := x509.CreateCertificate(crand.Reader, agentCert, dummyCa, &certPrivateKey.PublicKey, dummyCaPrivateKey)
	if err != nil {
		return fmt.Errorf("failed to create dummy certificate: %w", err)
	}

	certPem := new(bytes.Buffer)
	pem.Encode(certPem, &pem.Block{
		Type:  "CERTIFICATE",
		Bytes: certBytes,
	})

	keyPem := new(bytes.Buffer)
	pem.Encode(keyPem, &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(certPrivateKey),
	})

	if err := os.WriteFile(dummyKeyPath, keyPem.Bytes(), 0666); err != nil {
		return fmt.Errorf("failed to write dummy key: %w", err)
	}

	if err := os.WriteFile(dummyCertPath, certPem.Bytes(), 0666); err != nil {
		return fmt.Errorf("failed to write dummy certificate: %w", err)
	}

	return nil
}

func NewDockerAgent(ctx context.Context, index int) (*dockerAgent, error) {
	name := fmt.Sprintf("spire-loadtest-agent-%d", index)

	agentDir := fmt.Sprintf("%s/%s", dataDirectory, name)
	if err := os.MkdirAll(agentDir, 0777); err != nil {
		return nil, fmt.Errorf("failed to create agent directory: %w", err)
	}

	agentConfigPath := fmt.Sprintf("%s/agent.conf", agentDir)
	if err := os.WriteFile(agentConfigPath, []byte(renderAgentConfig(&dockerAgent{agentIndex: index, name: name})), 0666); err != nil {
		return nil, fmt.Errorf("failed to write agent config: %w", err)
	}

	if err := createDummyCertAndKey(name, agentDir); err != nil {
		return nil, fmt.Errorf("failed to create dummy cert and key: %w", err)
	}

	apiClient, err := client.New(client.FromEnv)
	if err != nil {
		return nil, fmt.Errorf("failed to create Docker client: %w", err)
	}
	defer apiClient.Close()

	resp, err := apiClient.ContainerCreate(ctx, client.ContainerCreateOptions{
		Name: name,
		Config: &container.Config{
			Image: "ghcr.io/spiffe/spire-agent:1.14.0",
			Env: []string{
				"HTTP_PROXY=''",
				"HTTPS_PROXY=''",
				"NO_PROXY='192.168.0.0/16,localhost,host.docker.internal,172.0.0.0/8'",
				"http_proxy=''",
				"https_proxy=''",
				"no_proxy='192.168.0.0/16,localhost,host.docker.internal,172.0.0.0/8'",
			},
			Healthcheck: &v1.HealthcheckConfig{},
			ExposedPorts: network.PortSet{
				network.MustParsePort(fmt.Sprintf("%d/tcp", agentTelemetryPort)): struct{}{},
			},
			Entrypoint: []string{
				"/opt/spire/bin/spire-agent",
				"run",
				"-config",
				"/opt/spire/conf/agent/agent.conf",
			},
		},
		NetworkingConfig: &network.NetworkingConfig{
			EndpointsConfig: map[string]*network.EndpointSettings{
				"alloy-example_default": {
					NetworkID: "alloy-example_default",
				},
			},
		},
		HostConfig: &container.HostConfig{
			Binds: []string{
				fmt.Sprintf("%s:/var/lib/spire-agent/.data:rw", path.Join(dataDirectory, name, ".agent-data")),
				fmt.Sprintf("%s:/opt/spire/conf/agent/agent.conf:ro", renderAgentConfigPath(name)),
				fmt.Sprintf("spire-agent-volume-%d:/tmp/spire-agent/public/api/:rw", index),
				fmt.Sprintf("%s:/opt/spire/conf/agent/dummy_root_ca.crt:ro", path.Join(dataDirectory, "..", "conf", "agent", "dummy_root_ca.crt")),
				fmt.Sprintf("%s:/opt/spire/conf/agent/dummy_x509pop_cert.pem:ro", fmt.Sprintf("%s/%s/dummy_x509pop_cert.pem", dataDirectory, name)),
				fmt.Sprintf("%s:/opt/spire/conf/agent/dummy_x509pop_key.pem:ro", fmt.Sprintf("%s/%s/dummy_x509pop_key.pem", dataDirectory, name)),
				"/var/run/docker.sock:/var/run/docker.sock:rw",
			},
			Privileged: true,
			PidMode:    "host",
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Docker container: %w", err)
	}

	if _, err := apiClient.ContainerStart(ctx, resp.ID, client.ContainerStartOptions{}); err != nil {
		return nil, fmt.Errorf("failed to start Docker container: %w", err)
	}

	agentPath, err := getParentIDForAgent(ctx, index)
	if err != nil {
		return nil, fmt.Errorf("failed to get parent ID for agent: %w", err)
	}

	return &dockerAgent{
		agentIndex:  index,
		name:        name,
		containerID: resp.ID,
		agentDir:    agentDir,
		agentPath:   agentPath,
	}, nil
}

func renderAgentConfigPath(name string) string {
	return fmt.Sprintf("%s/%s/agent.conf", dataDirectory, name)
}

func GetAgentsInDocker(ctx context.Context) ([]*dockerAgent, error) {
	apiClient, err := client.New(client.FromEnv)
	if err != nil {
		return nil, fmt.Errorf("failed to create Docker client: %w", err)
	}
	defer apiClient.Close()

	containersList, err := apiClient.ContainerList(ctx, client.ContainerListOptions{All: true})
	if err != nil {
		return nil, fmt.Errorf("failed to list Docker containers: %w", err)
	}
	containers := make(map[string]container.Summary, len(containersList.Items))
	for _, c := range containersList.Items {
		containers[c.Names[0]] = c
	}

	agentDirs, err := os.ReadDir(dataDirectory)
	if err != nil {
		return nil, fmt.Errorf("failed to read agent directories: %w", err)
	}

	agents := make([]*dockerAgent, 0, len(agentDirs))
	for _, agent := range agentDirs {
		if agent.IsDir() && strings.HasPrefix(agent.Name(), "spire-loadtest-agent-") {
			indexStr := strings.TrimPrefix(agent.Name(), "spire-loadtest-agent-")
			index, err := strconv.Atoi(indexStr)
			if err != nil {
				return nil, fmt.Errorf("failed to parse agent index from directory name: %w", err)
			}
			discoveredAgent := &dockerAgent{
				agentIndex: index,
				name:       agent.Name(),
				agentDir:   agent.Name(),
				// Default to true for isRunning since if the container is missing we want to attempt to clean it up in case it's a remnant of a previously running agent
				isRunning: true,
			}

			thrasherContainer, thrasherExists := containers["/"+thrasherNameForAgent(index)]
			if thrasherExists {
				discoveredAgent.hasThrasher = thrasherContainer.State == "running"
			}

			agentContainer, containerExists := containers["/"+agent.Name()]
			if containerExists {
				discoveredAgent.isRunning = agentContainer.State == "running"
				discoveredAgent.containerID = agentContainer.ID
			}

			agentPath, err := getParentIDForAgent(ctx, index)
			if err != nil {
				return nil, fmt.Errorf("failed to get parent ID for agent: %w", err)
			}

			discoveredAgent.agentPath = agentPath

			agents = append(agents, discoveredAgent)
		}

	}

	return agents, nil
}

func (d *dockerAgent) Teardown(ctx context.Context) error {
	apiClient, err := client.New(client.FromEnv)
	if err != nil {
		return fmt.Errorf("failed to create Docker client: %w", err)
	}
	defer apiClient.Close()

	agentDir := fmt.Sprintf("%s/%s", dataDirectory, d.agentDir)
	if err := os.RemoveAll(agentDir); err != nil {
		return fmt.Errorf("failed to remove agent directory %s: %w", agentDir, err)
	}

	_, err = apiClient.ContainerStop(ctx, d.containerID, client.ContainerStopOptions{})
	if err != nil {
		return fmt.Errorf("failed to stop container %s: %w", d.containerID, err)
	}

	_, err = apiClient.ContainerRemove(ctx, d.containerID, client.ContainerRemoveOptions{Force: true})
	if err != nil {
		return fmt.Errorf("failed to remove container %s: %w", d.containerID, err)
	}
	return nil
}
