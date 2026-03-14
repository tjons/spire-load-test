package harness

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"

	"github.com/spiffe/go-spiffe/v2/spiffegrpc/grpccredentials"
	"github.com/spiffe/go-spiffe/v2/spiffeid"
	"github.com/spiffe/go-spiffe/v2/spiffetls/tlsconfig"
	"github.com/spiffe/go-spiffe/v2/svid/x509svid"
	"github.com/spiffe/go-spiffe/v2/workloadapi"
	agent "github.com/spiffe/spire-api-sdk/proto/spire/api/server/agent/v1"
	spireentry "github.com/spiffe/spire-api-sdk/proto/spire/api/server/entry/v1"
	spiretypes "github.com/spiffe/spire-api-sdk/proto/spire/api/types"
	"google.golang.org/grpc"
)

func DeleteEntriesForAgent(ctx context.Context, agentNumber int) error {
	source, err := workloadapi.NewX509Source(
		ctx,
		workloadapi.WithClientOptions(workloadapi.WithAddr(agentSocketPath)),
		workloadapi.WithDefaultX509SVIDPicker(func(svids []*x509svid.SVID) *x509svid.SVID {
			for _, svid := range svids {
				if svid.ID.Path() == LoadTestClientSpiffeID.Path() {
					return svid
				}
			}
			return nil
		}),
	)
	if err != nil {
		return err
	}

	serverID := spiffeid.RequireFromString("spiffe://example.org/spire/server")

	conn, err := grpc.NewClient(spireServerAddress, grpc.WithTransportCredentials(
		grpccredentials.MTLSClientCredentials(source, source, tlsconfig.AuthorizeID(serverID)),
	))
	if err != nil {
		return err
	}

	parentAgentId, err := getParentIDForAgent(ctx, agentNumber)
	if err != nil {
		return err
	}

	entryClient := spireentry.NewEntryClient(conn)
	agentClient := agent.NewAgentClient(conn)

	entriesResp, err := entryClient.ListEntries(ctx, &spireentry.ListEntriesRequest{
		Filter: &spireentry.ListEntriesRequest_Filter{
			ByParentId: &spiretypes.SPIFFEID{
				TrustDomain: "example.org",
				Path:        parentAgentId,
			},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to list entries for agent %d: %w", agentNumber, err)
	}

	var entriesToDelete []string
	for _, entry := range entriesResp.Entries {
		entriesToDelete = append(entriesToDelete, entry.Id)
	}

	if len(entriesToDelete) == 0 {
		return nil
	}

	deleteResp, err := entryClient.BatchDeleteEntry(ctx, &spireentry.BatchDeleteEntryRequest{
		Ids: entriesToDelete,
	})
	if err != nil {
		return fmt.Errorf("failed to delete entries for agent %d: %w", agentNumber, err)
	}
	var deleted int
	for _, result := range deleteResp.Results {
		if result.Status.Code == 0 {
			deleted++
		}
	}

	_, err = agentClient.DeleteAgent(ctx, &agent.DeleteAgentRequest{
		Id: &spiretypes.SPIFFEID{
			TrustDomain: "example.org",
			Path:        parentAgentId,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to delete agent %d: %w", agentNumber, err)
	}

	return nil
}

func CreateEntriesForAgent(ctx context.Context, entryCount, agentID int, agentPath string) error {
	source, err := workloadapi.NewX509Source(
		ctx,
		workloadapi.WithClientOptions(workloadapi.WithAddr(agentSocketPath)),
		workloadapi.WithDefaultX509SVIDPicker(func(svids []*x509svid.SVID) *x509svid.SVID {
			for _, svid := range svids {
				if svid.ID.Path() == LoadTestClientSpiffeID.Path() {
					return svid
				}
			}
			return nil
		}),
	)
	if err != nil {
		return err
	}

	serverID := spiffeid.RequireFromString("spiffe://example.org/spire/server")

	conn, err := grpc.NewClient(spireServerAddress, grpc.WithTransportCredentials(
		grpccredentials.MTLSClientCredentials(source, source, tlsconfig.AuthorizeID(serverID)),
	))
	if err != nil {
		return err
	}

	entryClient := spireentry.NewEntryClient(conn)

	var created int
	for i := 0; i < entryCount; i++ {
		resp, err := entryClient.BatchCreateEntry(ctx, &spireentry.BatchCreateEntryRequest{
			Entries: []*spiretypes.Entry{
				{
					ParentId: &spiretypes.SPIFFEID{
						TrustDomain: "example.org",
						Path:        agentPath,
					},
					SpiffeId: &spiretypes.SPIFFEID{
						TrustDomain: "example.org",
						Path:        fmt.Sprintf("/test/%d/workload/%d/agent/%d", seed, i, agentID),
					},
					Selectors: []*spiretypes.Selector{
						{
							Type:  "unix",
							Value: "uid:501",
						},
						// {
						// 	Type:  "selector",
						// 	Value: "something:weird",
						// },
						// {
						// 	Type:  "selector",
						// 	Value: "something1:weird",
						// },
						// {
						// 	Type:  "selector",
						// 	Value: "something2:weird",
						// },
						// {
						// 	Type:  "selector",
						// 	Value: "something3:weird",
						// },
					},
					Hint: fmt.Sprintf("SVID for test workload %d on agent %s", i, agentPath),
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
		if err != nil {
			return fmt.Errorf("failed to create entry %d for agent %s: %w", i, agentPath, err)
		}
		for _, result := range resp.Results {
			if result.Status.Code != 0 {
				return fmt.Errorf("failed to create entry %d for agent %s: %s", i, agentPath, result.Status.Message)
			}
		}
		created++
	}

	return nil
}

func getParentIDForAgent(ctx context.Context, agentNumber int) (string, error) {
	certPath := fmt.Sprintf("%s/spire-loadtest-agent-%d/dummy_x509pop_cert.pem", dataDirectory, agentNumber)
	certPem, err := os.ReadFile(certPath)
	if err != nil {
		return "", fmt.Errorf("failed to read cert for agent %d: %w", agentNumber, err)
	}

	cert, _ := pem.Decode(certPem)

	agentX509, err := x509.ParseCertificate(cert.Bytes)
	if err != nil {
		return "", fmt.Errorf("failed to parse cert for agent %d: %w", agentNumber, err)
	}

	return fmt.Sprintf("/spire/agent/x509pop/cn/%s/%s", agentX509.Subject.CommonName, agentX509.SerialNumber.Text(16)), nil
}
