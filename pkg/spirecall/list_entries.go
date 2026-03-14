package spirecall

import (
	"context"

	entryv1 "github.com/spiffe/spire-api-sdk/proto/spire/api/server/entry/v1"
	"github.com/tjons/spire-load-test/pkg/harness"
)

func init() {
	Calls["list-entries"] = func(clientSet *harness.ClientSet) harness.Call {
		return NewListEntriesCall(clientSet)
	}
}

func NewListEntriesCall(clientSet *harness.ClientSet) harness.Call {
	return &call{
		name:      "SPIRE server listEntries",
		clientSet: clientSet,
		status:    harness.CallStatusPending,
		capabilities: capabilitySet{
			CapabilitySetTimes: struct{}{},
		},
		runFunc: func(ctx context.Context) error {
			_, err := clientSet.EntryClient.ListEntries(ctx, &entryv1.ListEntriesRequest{})
			return err
		},
	}
}
