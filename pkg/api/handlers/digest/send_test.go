// Copyright (c) 2026 godaily (Ainsley Clark) All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package digest

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ainsleydev/webkit/pkg/webkit"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/ainsleyclark/godaily/pkg/env"
	mockdigest "github.com/ainsleyclark/godaily/pkg/mocks/digest"
	"github.com/ainsleyclark/godaily/pkg/mocks/slack"
)

func TestSend(t *testing.T) {
	t.Parallel()

	type Test struct {
		Handler  *Handler
		Context  *webkit.Context
		Recorder *httptest.ResponseRecorder
		Runner   *mockdigest.MockService
		Slack    *mockslack.MockSender
	}

	setup := func(t *testing.T, req *http.Request) Test {
		t.Helper()

		ctrl := gomock.NewController(t)
		runner := mockdigest.NewMockService(ctrl)
		slackMock := mockslack.NewMockSender(ctrl)
		slackMock.EXPECT().MustSend(gomock.Any(), gomock.Any()).AnyTimes()
		rec := httptest.NewRecorder()

		return Test{
			Handler:  &Handler{runner: runner, config: &env.Config{}, slack: slackMock},
			Context:  webkit.NewContext(rec, req),
			Recorder: rec,
			Runner:   runner,
			Slack:    slackMock,
		}
	}

	t.Run("Sends digest successfully on a weekday", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			// Fake clock starts on Saturday 2000-01-01; advance to Monday.
			time.Sleep(48 * time.Hour)

			req := httptest.NewRequest(http.MethodGet, "/digest/send", nil)
			deps := setup(t, req)
			deps.Runner.EXPECT().SendDigest(gomock.Any(), gomock.Any(), false).Return(nil)

			err := deps.Handler.Send(deps.Context)

			assert.NoError(t, err)
			assert.Equal(t, http.StatusOK, deps.Recorder.Code)
		})
	})

	t.Run("Send digest error returns internal server error", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			time.Sleep(48 * time.Hour)

			req := httptest.NewRequest(http.MethodGet, "/digest/send", nil)
			deps := setup(t, req)
			deps.Runner.EXPECT().SendDigest(gomock.Any(), gomock.Any(), false).
				Return(errors.New("send failed")).
				Times(maxJobAttempts)

			_ = deps.Handler.Send(deps.Context)

			assert.Equal(t, http.StatusInternalServerError, deps.Recorder.Code)
		})
	})

	t.Run("Retries a failed send and succeeds", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			time.Sleep(48 * time.Hour)

			req := httptest.NewRequest(http.MethodGet, "/digest/send", nil)
			deps := setup(t, req)
			gomock.InOrder(
				deps.Runner.EXPECT().SendDigest(gomock.Any(), gomock.Any(), false).
					Return(errors.New("listing active subscribers: EOF")),
				deps.Runner.EXPECT().SendDigest(gomock.Any(), gomock.Any(), false).
					Return(nil),
			)

			err := deps.Handler.Send(deps.Context)

			assert.NoError(t, err)
			assert.Equal(t, http.StatusOK, deps.Recorder.Code)
		})
	})

	t.Run("Skips send on weekend", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/digest/send", nil)
			deps := setup(t, req)

			err := deps.Handler.Send(deps.Context)

			assert.NoError(t, err)
			assert.Equal(t, http.StatusOK, deps.Recorder.Code)
		})
	})
}
