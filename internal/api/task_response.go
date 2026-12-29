package api

import "encoding/json"

// UnmarshalJSON retains returned task facts while leaving
// the established JSON/NDJSON serialization unchanged.
func (t *Task) UnmarshalJSON(data []byte) error {
	type taskValue Task
	var value taskValue
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	// The legacy struct accepts folded keys, including duplicates in wire
	// order. Use its decoder when any key can be a noncanonical spelling.
	var fields struct {
		Due         json.RawMessage `json:"due"`
		Description json.RawMessage `json:"description"`
		SectionID   json.RawMessage `json:"section_id"`
		ParentID    json.RawMessage `json:"parent_id"`
		Checked     json.RawMessage `json:"checked"`
		CompletedAt json.RawMessage `json:"completed_at"`
		NoteCount   json.RawMessage `json:"note_count"`
	}
	if needsFoldedKeys(raw) {
		if err := json.Unmarshal(data, &fields); err != nil {
			return err
		}
	} else {
		fields.Due = raw["due"]
		fields.Description = raw["description"]
		fields.SectionID = raw["section_id"]
		fields.ParentID = raw["parent_id"]
		fields.Checked = raw["checked"]
		fields.CompletedAt = raw["completed_at"]
		fields.NoteCount = raw["note_count"]
	}
	*t = Task(value)
	t.DueReturned = len(fields.Due) > 0
	valueReturned := func(value json.RawMessage) bool {
		return len(value) > 0 && string(value) != "null"
	}
	t.Returned = TaskReturnedFields{
		Description: valueReturned(fields.Description),
		SectionID:   len(fields.SectionID) > 0,
		ParentID:    len(fields.ParentID) > 0,
		Checked:     valueReturned(fields.Checked),
		CompletedAt: len(fields.CompletedAt) > 0,
		NoteCount:   valueReturned(fields.NoteCount),
	}
	t.response = decodeResponseFacts(raw, taskFactTypes, t)
	return nil
}

func (d *Due) UnmarshalJSON(data []byte) error {
	type dueValue Due
	var value dueValue
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	*d = Due(value)
	d.response = decodeResponseFacts(fields, dueFactTypes, nil)
	// Malformed optional facts stay unknown rather than rejecting a creation.
	if zone, ok := d.ResponseFact("timezone").Text(); ok {
		d.Timezone = &zone
	}
	if recurring, ok := d.ResponseFact("is_recurring").Bool(); ok {
		d.IsRecurring = &recurring
	}
	if language, ok := d.ResponseFact("lang").Text(); ok {
		d.Lang = &language
	}
	return nil
}

func needsFoldedKeys(fields map[string]json.RawMessage) bool {
	for name := range fields {
		for i := 0; i < len(name); i++ {
			c := name[i]
			if c >= 'A' && c <= 'Z' || c >= 0x80 {
				return true
			}
		}
	}
	return false
}
