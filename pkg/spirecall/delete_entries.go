package spirecall

import (
	"context"

	entryv1 "github.com/spiffe/spire-api-sdk/proto/spire/api/server/entry/v1"
	spiretypes "github.com/spiffe/spire-api-sdk/proto/spire/api/types"

	"github.com/tjons/spire-load-test/pkg/harness"
)

type Capability string
type capabilitySet map[Capability]struct{}

func (c capabilitySet) Has(cap Capability) bool {
	_, ok := c[cap]
	return ok
}

const (
	CapabilitySetTimes = "times"
)

func init() {
	Calls["delete-entries"] = func(clientSet *harness.ClientSet) harness.Call {
		return NewDeleteEntryCall(clientSet)
	}
}

func NewDeleteEntryCall(clientSet *harness.ClientSet) harness.Call {
	return &call{
		name:         "SPIRE server deleteEntry",
		clientSet:    clientSet,
		status:       harness.CallStatusPending,
		capabilities: capabilitySet{},
		runFunc: func(ctx context.Context) error {
			entriesResp, err := clientSet.EntryClient.ListEntries(ctx, &entryv1.ListEntriesRequest{
				OutputMask: &spiretypes.EntryMask{
					SpiffeId: true,
				},
			})
			if err != nil {
				return err
			}
			var entryIDsToDelete []string
			for _, entry := range entriesResp.Entries {
				if entry.GetSpiffeId().GetPath() != harness.LoadTestClientSpiffeID.Path() {
					entryIDsToDelete = append(entryIDsToDelete, entry.GetId())
				}
			}

			_, err = clientSet.EntryClient.BatchDeleteEntry(ctx, &entryv1.BatchDeleteEntryRequest{
				Ids: entryIDsToDelete,
			})
			return err
		},
	}
}
