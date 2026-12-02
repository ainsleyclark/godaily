// Copyright (c) 2026 godaily (Ainsley Clark) All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package digest

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/ainsleyclark/godaily/pkg/gateway/slack"
)

const (
	// maxJobAttempts is how many times a nightly job (collect, build, send) runs before the
	// handler gives up and reports the failure (#344).
	maxJobAttempts = 3

	// retryBudget is the latest point, measured from the first attempt,
	// at which another attempt may start. Vercel stops functions at 300s
	// and a collect takes about a minute, so a retry that starts after
	// this could be killed mid-run.
	retryBudget = 180 * time.Second
)

// retryBackoff is the wait before the second and third attempts.
var retryBackoff = [maxJobAttempts - 1]time.Duration{10 * time.Second, 30 * time.Second}

// withRetry runs fn up to maxJobAttempts times, waiting retryBackoff between
// attempts, and returns the last error. It stops early when the context is
// done or when the next attempt would start after retryBudget. Each failed
// attempt is logged as a warning. When a retry succeeds, a Slack warning
// records the earlier failure so it isn't hidden.
func (h *Handler) withRetry(ctx context.Context, job string, fn func() error) error {
	start := time.Now()
	var lastErr error
	for attempt := 1; ; attempt++ {
		err := fn()
		if err == nil {
			if attempt > 1 {
				h.notifyRecovered(ctx, job, attempt, lastErr)
			}
			return nil
		}
		lastErr = err

		if attempt == maxJobAttempts || ctx.Err() != nil {
			return err
		}
		wait := retryBackoff[attempt-1]
		if time.Since(start)+wait > retryBudget {
			slog.WarnContext(ctx, job+" failed, no time left to retry", "attempt", attempt, "err", err)
			return err
		}

		slog.WarnContext(ctx, job+" failed, retrying", "attempt", attempt, "wait", wait.String(), "err", err)
		select {
		case <-ctx.Done():
			return err
		case <-time.After(wait):
		}
	}
}

// notifyRecovered tells Slack that a job only succeeded after a retry, so a
// recurring transient failure is still visible.
func (h *Handler) notifyRecovered(ctx context.Context, job string, attempt int, cause error) {
	slog.WarnContext(ctx, job+" succeeded after retry", "attempt", attempt, "err", cause)
	if h.slack == nil {
		return
	}
	h.slack.MustSend(ctx, slack.Warn(
		job+" succeeded on retry",
		fmt.Sprintf("Attempt %d of %d succeeded. The earlier attempt failed with: %v", attempt, maxJobAttempts, cause),
	))
}
