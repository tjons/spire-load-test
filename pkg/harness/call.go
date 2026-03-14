package harness

import (
	"context"

	"github.com/spiffe/go-spiffe/v2/spiffegrpc/grpccredentials"
	"github.com/spiffe/go-spiffe/v2/spiffeid"
	"github.com/spiffe/go-spiffe/v2/spiffetls/tlsconfig"
	"github.com/spiffe/go-spiffe/v2/svid/x509svid"
	"github.com/spiffe/go-spiffe/v2/workloadapi"
	agentv1 "github.com/spiffe/spire-api-sdk/proto/spire/api/server/agent/v1"
	entryv1 "github.com/spiffe/spire-api-sdk/proto/spire/api/server/entry/v1"
	"google.golang.org/grpc"
)

type CallStatus int

func (s CallStatus) String() string {
	switch s {
	case CallStatusPending:
		return "pending"
	case CallStatusRunning:
		return "running"
	case CallStatusCompleted:
		return "completed"
	default:
		return "unknown"
	}
}

const (
	CallStatusPending CallStatus = iota
	CallStatusRunning
	CallStatusCompleted
)

type Call interface {
	WithTimes(times int) Call
	Execute(ctx context.Context)
	Status() (CallStatus, int)
	Succeeded() bool
	Message() string
}

type ClientSet struct {
	EntryClient entryv1.EntryClient
	AgentClient agentv1.AgentClient
}

func NewClientset(ctx context.Context) (*ClientSet, error) {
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
		return nil, err
	}

	serverID := spiffeid.RequireFromString("spiffe://example.org/spire/server")

	conn, err := grpc.NewClient(spireServerAddress, grpc.WithTransportCredentials(
		grpccredentials.MTLSClientCredentials(source, source, tlsconfig.AuthorizeID(serverID)),
	))
	if err != nil {
		return nil, err
	}

	c := &ClientSet{
		EntryClient: entryv1.NewEntryClient(conn),
		AgentClient: agentv1.NewAgentClient(conn),
	}

	return c, nil
}

type CallOpt func(Call) Call
