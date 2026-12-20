// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package websocket

import (
	"testing"

	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func projectConn(userID int64) *Connection {
	return &Connection{
		userID:        userID,
		subscriptions: map[string]bool{EventProjectTasksChanged: true},
		send:          make(chan OutgoingMessage, 16),
	}
}

// Fixtures: project 3 is owned by user 3 and shared with users 1 and 2,
// directly and through team 1. Project 1 is owned by user 1 and not shared.
func TestProjectTasksChangedListener(t *testing.T) {
	t.Run("pushes to every user who can read the project", func(t *testing.T) {
		setupNotificationListenerTest(t)
		InitHub()
		owner, shared1, shared2 := projectConn(3), projectConn(1), projectConn(2)
		for _, c := range []*Connection{owner, shared1, shared2} {
			GetHub().Register(c)
		}

		ev := &models.TaskUpdatedEvent{
			Task: &models.Task{ID: 32, ProjectID: 3},
			Doer: &user.User{ID: 1},
		}
		events.TestListener(t, ev, &ProjectTasksChangedListener{kind: ev.Name()})

		for _, c := range []*Connection{owner, shared1, shared2} {
			require.Len(t, c.send, 1, "user %d", c.userID)
			msg := <-c.send
			assert.Equal(t, EventProjectTasksChanged, msg.Event)
			p, ok := msg.Data.(ProjectTasksChangedPayload)
			require.True(t, ok)
			assert.Equal(t, int64(3), p.ProjectID)
			assert.Equal(t, int64(32), p.TaskID)
			assert.Equal(t, int64(1), p.DoerID)
			assert.Equal(t, "task.updated", p.Kind)
		}
	})

	t.Run("pushes to every connection of an account, including the doer's", func(t *testing.T) {
		setupNotificationListenerTest(t)
		InitHub()
		first, second := projectConn(1), projectConn(1)
		GetHub().Register(first)
		GetHub().Register(second)

		ev := &models.TaskUpdatedEvent{
			Task: &models.Task{ID: 1, ProjectID: 1},
			Doer: &user.User{ID: 1},
		}
		events.TestListener(t, ev, &ProjectTasksChangedListener{kind: ev.Name()})

		assert.Len(t, first.send, 1)
		assert.Len(t, second.send, 1)
	})

	t.Run("does not push to users without access", func(t *testing.T) {
		setupNotificationListenerTest(t)
		InitHub()
		outsider := projectConn(2)
		GetHub().Register(outsider)

		ev := &models.TaskCreatedEvent{
			Task: &models.Task{ID: 1, ProjectID: 1},
			Doer: &user.User{ID: 1},
		}
		events.TestListener(t, ev, &ProjectTasksChangedListener{kind: ev.Name()})

		assert.Empty(t, outsider.send)
	})

	t.Run("project events use the project id", func(t *testing.T) {
		setupNotificationListenerTest(t)
		InitHub()
		owner := projectConn(1)
		GetHub().Register(owner)

		ev := &models.ProjectUpdatedEvent{Project: &models.Project{ID: 1}, Doer: &user.User{ID: 1}}
		events.TestListener(t, ev, &ProjectTasksChangedListener{kind: ev.Name()})

		require.Len(t, owner.send, 1)
		p := (<-owner.send).Data.(ProjectTasksChangedPayload)
		assert.Equal(t, int64(1), p.ProjectID)
		assert.Zero(t, p.TaskID)
	})

	t.Run("project.tasks.changed can be subscribed to", func(t *testing.T) {
		assert.True(t, isValidEvent(EventProjectTasksChanged))
	})
}
