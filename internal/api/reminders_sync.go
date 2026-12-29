package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type ReminderDue struct {
	Date string `json:"date"`
}

type Reminder struct {
	ID           string       `json:"id"`
	ItemID       string       `json:"item_id"`
	Type         string       `json:"type"`
	Due          *ReminderDue `json:"due,omitempty"`
	MinuteOffset int          `json:"minute_offset,omitempty"`
	IsDeleted    bool         `json:"is_deleted"`
}

type ReminderAddInput struct {
	TempID       string
	ItemID       string
	MinuteOffset int
	Due          *ReminderDue
}

type ReminderUpdateInput struct {
	ID           string
	MinuteOffset int
	Due          *ReminderDue
}

func (c *Client) FetchReminders(ctx context.Context) ([]Reminder, string, error) {
	resp, requestID, err := c.syncRequest(ctx, map[string]string{
		"sync_token":     "*",
		"resource_types": `["reminders"]`,
	})
	if err != nil {
		return nil, requestID, err
	}
	out := make([]Reminder, 0, len(resp.Reminders))
	for i := range resp.Reminders {
		if resp.Reminders[i].IsDeleted {
			continue
		}
		out = append(out, resp.Reminders[i])
	}
	return out, requestID, nil
}

func (c *Client) AddReminder(ctx context.Context, in ReminderAddInput) (string, string, error) {
	if strings.TrimSpace(in.ItemID) == "" {
		return "", "", fmt.Errorf("item_id is required")
	}
	tempID := strings.TrimSpace(in.TempID)
	if tempID == "" {
		tempID = NewRequestID()
	}
	args := map[string]any{
		"item_id": in.ItemID,
		"type":    "absolute",
	}
	if in.MinuteOffset > 0 {
		args["minute_offset"] = in.MinuteOffset
	}
	if in.Due != nil && strings.TrimSpace(in.Due.Date) != "" {
		args["due"] = map[string]any{"date": in.Due.Date}
	}
	uuid := NewRequestID()
	commands := []map[string]any{{
		"type":    "reminder_add",
		"uuid":    uuid,
		"temp_id": tempID,
		"args":    args,
	}}
	payload, err := json.Marshal(commands)
	if err != nil {
		return "", "", err
	}
	resp, requestID, err := c.syncRequest(ctx, map[string]string{"commands": string(payload)})
	if err != nil {
		return "", requestID, err
	}
	if err := checkSyncCommand(resp, uuid, "reminder_add", requestID, "todoist reminder list --task id:"+in.ItemID); err != nil {
		return "", requestID, err
	}
	if mapped := strings.TrimSpace(resp.TempIDMapping[tempID]); mapped != "" {
		return mapped, requestID, nil
	}
	return "", requestID, fmt.Errorf("reminder response omitted its server ID; run 'todoist reminder list --task id:%s' to confirm before retrying", in.ItemID)
}

func (c *Client) UpdateReminder(ctx context.Context, in ReminderUpdateInput) (string, error) {
	if strings.TrimSpace(in.ID) == "" {
		return "", fmt.Errorf("id is required")
	}
	args := map[string]any{"id": in.ID}
	if in.MinuteOffset > 0 {
		args["minute_offset"] = in.MinuteOffset
	}
	if in.Due != nil && strings.TrimSpace(in.Due.Date) != "" {
		args["due"] = map[string]any{"date": in.Due.Date}
	}
	uuid := NewRequestID()
	payload, err := json.Marshal([]map[string]any{{
		"type": "reminder_update",
		"uuid": uuid,
		"args": args,
	}})
	if err != nil {
		return "", err
	}
	resp, requestID, err := c.syncRequest(ctx, map[string]string{"commands": string(payload)})
	if err == nil {
		err = checkSyncCommand(resp, uuid, "reminder_update", requestID, "todoist reminder list --task <task-reference>")
	}
	return requestID, err
}

func (c *Client) DeleteReminder(ctx context.Context, id string) (string, error) {
	if strings.TrimSpace(id) == "" {
		return "", fmt.Errorf("id is required")
	}
	uuid := NewRequestID()
	payload, err := json.Marshal([]map[string]any{{
		"type": "reminder_delete",
		"uuid": uuid,
		"args": map[string]any{"id": id},
	}})
	if err != nil {
		return "", err
	}
	resp, requestID, err := c.syncRequest(ctx, map[string]string{"commands": string(payload)})
	if err == nil {
		err = checkSyncCommand(resp, uuid, "reminder_delete", requestID, "todoist reminder list --task <task-reference>")
	}
	return requestID, err
}
