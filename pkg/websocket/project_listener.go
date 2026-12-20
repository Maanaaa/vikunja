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
	"encoding/json"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"

	"github.com/ThreeDotsLabs/watermill/message"
)

// EventProjectTasksChanged is pushed to every user who can read a project
// when one of its tasks, or the project itself, changes. The payload only
// names what changed: clients reload through the API, which applies the
// usual permission checks.
const EventProjectTasksChanged = "project.tasks.changed"

// ProjectTasksChangedPayload is the data of a project.tasks.changed message.
type ProjectTasksChangedPayload struct {
	ProjectID int64  `json:"project_id"`
	TaskID    int64  `json:"task_id,omitempty"`
	DoerID    int64  `json:"doer_id,omitempty"`
	Kind      string `json:"kind"`
}

// ProjectTasksChangedListener turns task and project events into
// project.tasks.changed pushes. kind is the source event name.
type ProjectTasksChangedListener struct {
	kind string
}

func (l *ProjectTasksChangedListener) Name() string {
	return "websocket.push.project.tasks.changed." + l.kind
}

// Every task event carries {task, doer}; project events carry {project, doer}.
type projectChangeEvent struct {
	Task *struct {
		ID        int64 `json:"id"`
		ProjectID int64 `json:"project_id"`
	} `json:"task"`
	Project *struct {
		ID int64 `json:"id"`
	} `json:"project"`
	Doer *struct {
		ID int64 `json:"id"`
	} `json:"doer"`
}

func (l *ProjectTasksChangedListener) Handle(msg *message.Message) error {
	var event projectChangeEvent
	if err := json.Unmarshal(msg.Payload, &event); err != nil {
		return err
	}

	payload := ProjectTasksChangedPayload{Kind: l.kind}
	switch {
	case event.Task != nil && event.Task.ProjectID > 0:
		payload.ProjectID = event.Task.ProjectID
		payload.TaskID = event.Task.ID
	case event.Project != nil && event.Project.ID > 0:
		payload.ProjectID = event.Project.ID
	default:
		return nil
	}
	if event.Doer != nil {
		payload.DoerID = event.Doer.ID
	}

	hub := GetHub()
	if hub == nil {
		return nil
	}

	s := db.NewSession()
	defer s.Close()

	userIDs, err := models.GetUserIDsWithProjectAccess(s, payload.ProjectID)
	if err != nil {
		log.Errorf("WebSocket: failed to list users of project %d: %v", payload.ProjectID, err)
		return nil
	}

	seen := make(map[int64]bool, len(userIDs))
	for _, uid := range userIDs {
		if seen[uid] {
			continue
		}
		seen[uid] = true
		hub.PublishForUser(uid, EventProjectTasksChanged, payload)
	}
	return nil
}

func registerProjectListeners() {
	for _, name := range []string{
		(&models.TaskCreatedEvent{}).Name(),
		(&models.TaskUpdatedEvent{}).Name(),
		(&models.TaskDeletedEvent{}).Name(),
		(&models.TaskAssigneeCreatedEvent{}).Name(),
		(&models.TaskAssigneeDeletedEvent{}).Name(),
		(&models.TaskCommentCreatedEvent{}).Name(),
		(&models.TaskCommentUpdatedEvent{}).Name(),
		(&models.TaskCommentDeletedEvent{}).Name(),
		(&models.TaskAttachmentCreatedEvent{}).Name(),
		(&models.TaskAttachmentDeletedEvent{}).Name(),
		(&models.TaskRelationCreatedEvent{}).Name(),
		(&models.TaskRelationDeletedEvent{}).Name(),
		(&models.ProjectUpdatedEvent{}).Name(),
	} {
		events.RegisterListener(name, &ProjectTasksChangedListener{kind: name})
	}
}
