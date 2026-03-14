package spirecall

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	entryv1 "github.com/spiffe/spire-api-sdk/proto/spire/api/server/entry/v1"
	spiretypes "github.com/spiffe/spire-api-sdk/proto/spire/api/types"

	"github.com/tjons/spire-load-test/pkg/harness"
)

func init() {
	Calls["create-entry"] = func(clientSet *harness.ClientSet) harness.Call {
		return NewCreateEntryCall(clientSet)
	}
}

var seed int64 = time.Now().UnixNano()

func NewCreateEntryCall(clientSet *harness.ClientSet) harness.Call {
	return &call{
		name:      "SPIRE server createEntry",
		clientSet: clientSet,
		status:    harness.CallStatusPending,
		capabilities: capabilitySet{
			CapabilitySetTimes: struct{}{},
		},
		runFunc: func(ctx context.Context) error {
			seedr := rand.New(rand.NewSource(time.Now().UnixNano())).Int()
			agentPath := fmt.Sprintf("/spire/agent/run/%d", seedr)

			_, err := clientSet.EntryClient.BatchCreateEntry(ctx, &entryv1.BatchCreateEntryRequest{
				Entries: []*spiretypes.Entry{
					{
						ParentId: &spiretypes.SPIFFEID{
							TrustDomain: "example.org",
							Path:        agentPath,
						},
						SpiffeId: &spiretypes.SPIFFEID{
							TrustDomain: "example.org",
							Path:        fmt.Sprintf("/generated-entry/run/%d/workload/%d", seed, seedr),
						},
						Selectors: []*spiretypes.Selector{
							{
								Type:  "unix",
								Value: "uid:501",
							},
						},
						Hint: fmt.Sprintf("SVID for test workload %d from seed run %d", seedr, seed),
						DnsNames: []string{
							"a.com",
							"b.com",
							"c.com",
						},
						X509SvidTtl: 60,
						JwtSvidTtl:  60,
					},
				},
			})
			return err
		},
	}
}
