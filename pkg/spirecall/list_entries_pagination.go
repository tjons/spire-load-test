package spirecall

import (
	"context"

	entryv1 "github.com/spiffe/spire-api-sdk/proto/spire/api/server/entry/v1"
	"github.com/tjons/spire-load-test/pkg/harness"
)

func init() {
	Calls["list-entries-pagination"] = func(clientSet *harness.ClientSet) harness.Call {
		return NewListEntriesPaginationCall(clientSet)
	}
}

func NewListEntriesPaginationCall(clientSet *harness.ClientSet) harness.Call {
	return &call{
		name:      "SPIRE server listEntries with pagination",
		clientSet: clientSet,
		status:    harness.CallStatusPending,
		capabilities: capabilitySet{
			CapabilitySetTimes: struct{}{},
		},
		runFunc: func(ctx context.Context) error {
			var (
				nextPageToken string
				mustRun       = true
			)

			for mustRun || nextPageToken != "" {
				mustRun = false
				resp, err := clientSet.EntryClient.ListEntries(ctx, &entryv1.ListEntriesRequest{
					PageSize:  5,
					PageToken: nextPageToken,
				})
				if err != nil {
					return err
				}
				nextPageToken = resp.GetNextPageToken()
			}

			return nil
		},
	}
}
