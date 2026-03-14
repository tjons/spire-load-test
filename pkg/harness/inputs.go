package harness

import "github.com/spiffe/go-spiffe/v2/spiffeid"

var (
	dataDirectory      string
	agentSocketPath    string
	spireServerAddress string
	agentCount         int
	perAgentEntryCount int
	seed               int64

	LoadTestClientSpiffeID = spiffeid.RequireFromString("spiffe://example.org/workload/loadtest-admin")
)

func Configure(
	dataDir, socketPath, serverAddress string,
	agents, entriesPerAgent int,
	testSeed int64,
) {
	dataDirectory = dataDir
	agentSocketPath = socketPath
	spireServerAddress = serverAddress
	agentCount = agents
	perAgentEntryCount = entriesPerAgent
	seed = testSeed
}
