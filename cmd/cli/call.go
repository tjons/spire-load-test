package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"github.com/tjons/spire-load-test/pkg/harness"
	"github.com/tjons/spire-load-test/pkg/spirecall"
)

var RunCallCmd = &cobra.Command{
	Use:   "call",
	Short: "Benchmark a call test against the SPIRE server",
	Long:  `Benchmark a call test against the SPIRE server by making repeated calls to the server and measuring latency.`,
	RunE:  runCall,
	Args:  cobra.MinimumNArgs(1),
}

func runCall(cmd *cobra.Command, args []string) error {
	times, err := cmd.Flags().GetInt("times")
	if err != nil {
		return fmt.Errorf("failed to get call count: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	clientSet, err := harness.NewClientset(ctx)
	if err != nil {
		return err
	}

	callName := args[0]
	callFunc, ok := spirecall.Calls[callName]
	if !ok {
		return fmt.Errorf("unknown call: %s", callName)
	}

	call := callFunc(clientSet).WithTimes(times)
	callsDone := make(chan struct{})

	go func() {
		defer close(callsDone)
		call.Execute(ctx)
	}()

	t := time.Tick(time.Second)

waitLoop:
	for {
		select {
		case <-callsDone:
			fmt.Printf("Test completed.")
			break waitLoop
		case <-t:
			status, completed := call.Status()
			fmt.Printf("Call %s status: %s, completed %d/%d\n", callName, status, completed, times)
		}
	}

	if call.Succeeded() {
		fmt.Printf("Call %s succeeded: %s\n", callName, call.Message())
	} else {
		fmt.Printf("Call %s failed: %s\n", callName, call.Message())
	}

	return nil
}
