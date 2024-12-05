package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/mdryaan/snoop/internal/replay"
	"github.com/spf13/cobra"
)

var replayCmd = &cobra.Command{
	Use:   "replay",
	Short: "Replay saved requests to a target URL",
	RunE:  runReplay,
}

func init() {
	rootCmd.AddCommand(replayCmd)

	replayCmd.Flags().String("file", "", "NDJSON file of captured requests (required)")
	replayCmd.Flags().String("target", "", "Target base URL to replay requests to (required)")
	replayCmd.Flags().Duration("delay", 0, "Delay between replayed requests (e.g. 500ms)")
	replayCmd.Flags().String("filter", "", "Only replay requests with this HTTP method")

	replayCmd.MarkFlagRequired("file")
	replayCmd.MarkFlagRequired("target")
}

func runReplay(cmd *cobra.Command, _ []string) error {
	file, _ := cmd.Flags().GetString("file")
	target, _ := cmd.Flags().GetString("target")
	delay, _ := cmd.Flags().GetDuration("delay")
	filter, _ := cmd.Flags().GetString("filter")

	r := replay.NewReplayer(replay.Options{
		File:      file,
		TargetURL: target,
		Delay:     delay,
		Filter:    filter,
	})

	fmt.Fprintf(os.Stderr, "Replaying %s → %s\n", file, target)
	start := time.Now()

	results, err := r.Run()
	if err != nil {
		return fmt.Errorf("replay failed: %w", err)
	}

	elapsed := time.Since(start)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "STATUS\tMETHOD\tPATH\tERROR")
	for _, res := range results {
		errStr := ""
		if res.Err != nil {
			errStr = res.Err.Error()
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", res.StatusCode, res.Method, res.Path, errStr)
	}
	w.Flush()

	fmt.Fprintf(os.Stderr, "\nReplayed %d request(s) in %s\n", len(results), elapsed.Round(time.Millisecond))
	return nil
}
