package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/spiffe/go-spiffe/v2/svid/jwtsvid"
	"github.com/spiffe/go-spiffe/v2/svid/x509svid"
	"github.com/spiffe/go-spiffe/v2/workloadapi"
)

type testAttestationMeasurement struct {
	x509SourceCreationTimes []time.Duration
	jwtSourceCreationTimes  []time.Duration
	x509SvidFetchTime       []time.Duration
	jwtSvidFetchTime        []time.Duration
}

func averageTime(times []time.Duration) time.Duration {
	var total time.Duration
	for _, t := range times {
		total += t
	}
	if len(times) == 0 {
		return 0
	}
	return total / time.Duration(len(times))
}

func (m *testAttestationMeasurement) String() string {
	b := strings.Builder{}
	b.WriteString("\n==========\nLoad Test Results:\n")
	b.WriteString(fmt.Sprintf("Average time to create workload x509 source: %s\n", averageTime(m.x509SourceCreationTimes)))
	b.WriteString(fmt.Sprintf("Average time to create workload jwt source: %s\n", averageTime(m.jwtSourceCreationTimes)))
	b.WriteString(fmt.Sprintf("Average time to fetch X509-SVID:  %s\n", averageTime(m.x509SvidFetchTime)))
	b.WriteString(fmt.Sprintf("Average time to fetch JWT-SVID:   %s\n", averageTime(m.jwtSvidFetchTime)))

	return b.String()
}

const fetchX509Times = 1
const fetchJWTTimes = 1
const parallelAttestationRoutines = 1
const socketPath = "unix:///tmp/spire-agent/public/agent.sock"

var seed = rand.Intn(100000)
var backoffTime = 10 * time.Second
var maxRuns = 100

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i := 0; i < maxRuns; i++ {
		l := log.New(os.Stdout, fmt.Sprintf("run %d: ", i), log.LstdFlags)
		l.Printf("Starting attestation load test with %d x509 fetches and %d jwt fetches\n", fetchX509Times, fetchJWTTimes)
		wg := &sync.WaitGroup{}

		for i := 0; i < parallelAttestationRoutines; i++ {
			wg.Add(1)
			go func(run int) {
				l := log.New(os.Stdout, fmt.Sprintf("routine %d: ", run), log.LstdFlags)
				l.Printf("Test workload running with socket path: %s\n", socketPath)

				m := &testAttestationMeasurement{
					x509SourceCreationTimes: make([]time.Duration, 0),
					jwtSourceCreationTimes:  make([]time.Duration, 0),
					x509SvidFetchTime:       make([]time.Duration, 0),
					jwtSvidFetchTime:        make([]time.Duration, 0),
				}

				l.Printf("Starting attestation load test with %d x509 fetches and %d jwt fetches\n", fetchX509Times, fetchJWTTimes)
				for i := 0; i < fetchX509Times; i++ {
					sourceCreationTime := time.Now()
					x509Source, err := workloadapi.NewX509Source(
						ctx,
						workloadapi.WithClientOptions(workloadapi.WithAddr(socketPath)),
						workloadapi.WithDefaultX509SVIDPicker(func(svids []*x509svid.SVID) *x509svid.SVID {
							svid := rand.Intn(len(svids))
							return svids[svid]
						}),
					)
					if err != nil {
						l.Printf("failed to create x509 source: %v\n", err)
					}
					l.Printf("Fetched x509SVID, attempt %d...\n", i)
					m.x509SourceCreationTimes = append(m.x509SourceCreationTimes, time.Since(sourceCreationTime))

					x509SvidFetchStart := time.Now()
					s, err := x509Source.GetX509SVID()
					if err != nil {
						l.Printf("failed to get x509 svid: %v\n", err)
					}
					l.Printf("Received SVID with SPIFFE ID %s, attempt %d\n", s.ID.String(), i)
					m.x509SvidFetchTime = append(m.x509SvidFetchTime, time.Since(x509SvidFetchStart))
					x509Source.Close()
				}

				for i := 0; i < fetchJWTTimes; i++ {
					sourceCreationTime := time.Now()
					jwtSource, err := workloadapi.NewJWTSource(
						ctx,
						workloadapi.WithClientOptions(workloadapi.WithAddr(socketPath)),
						workloadapi.WithDefaultJWTSVIDPicker(func(svids []*jwtsvid.SVID) *jwtsvid.SVID {
							svid := rand.Intn(len(svids))
							return svids[svid]
						}),
					)
					if err != nil {
						l.Printf("failed to create jwt source: %v\n", err)
					}
					l.Printf("Created JWT-SVID source... attempt %d\n", i)
					m.jwtSourceCreationTimes = append(m.jwtSourceCreationTimes, time.Since(sourceCreationTime))

					jwtSvidFetchStart := time.Now()
					j, err := jwtSource.FetchJWTSVIDs(ctx, jwtsvid.Params{
						Audience: fmt.Sprintf("test-aud-%d-%d", seed, i),
					})
					if err != nil {
						l.Printf("Error fetching JWT-SVID: %v\n", err)
					}

					l.Printf("Received JWT-SVID %s with Audience %v\n", j[0].Marshal(), j[0].Audience)
					m.jwtSvidFetchTime = append(m.jwtSvidFetchTime, time.Since(jwtSvidFetchStart))
					jwtSource.Close()
				}

				l.Println("Test completed successfully!")
				l.Println(m.String())
				wg.Done()
			}(i)
		}

		wg.Wait()
		log.Printf("Completed run %d successfully!\n", i)
		log.Printf("Sleeping for %s before starting next run...\n", backoffTime)
		time.Sleep(backoffTime)
	}

	log.Printf("All %d routines done for all runs. Exiting.", parallelAttestationRoutines)

	os.Exit(0)
}
