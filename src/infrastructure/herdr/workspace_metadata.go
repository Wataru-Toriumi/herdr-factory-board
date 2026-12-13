package herdr

import (
	"context"
	"strconv"
	"time"
)

// ReportBoardSummary は読み取り時刻を順序に使い、別ペインから遅れて届いた古い集計を防ぐ。
func ReportBoardSummary(ctx context.Context, bin, workspace, summary string, readAt time.Time, ttl time.Duration) error {
	args := []string{"workspace", "report-metadata", workspace, "--source", "factory-board", "--seq", strconv.FormatInt(readAt.UnixMicro(), 10)}
	if summary == "" {
		args = append(args, "--clear-token", "factory_board")
	} else {
		args = append(args, "--token", "factory_board="+summary, "--ttl-ms", strconv.FormatInt(ttl.Milliseconds(), 10))
	}
	_, err := command(bin).Output(ctx, args...)
	return err
}
