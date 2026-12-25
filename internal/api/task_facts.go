package api

import (
	"bytes"
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ResponseState separates facts not returned from explicit null and invalid data.
type ResponseState uint8

const (
	ResponseAbsent ResponseState = iota
	ResponseNull
	ResponseValue
	ResponseInvalid
)

// ResponseFact is an immutable fact from a response, independent of Go defaults.
type ResponseFact struct {
	State ResponseState
	text  string
	raw   string
}

func (f ResponseFact) Text() (string, bool) {
	// State can be changed on a copy. JSON null also decodes into a string
	// without an error, but its original state is ResponseNull.
	return f.text, f.State == ResponseValue && (f.raw == "null" || len(f.raw) > 0 && f.raw[0] == '"')
}

func (f ResponseFact) Bool() (bool, bool) {
	switch f.raw {
	case "true":
		return true, f.State == ResponseValue
	case "false", "null":
		return false, f.State == ResponseValue
	default:
		return false, false
	}
}

func (f ResponseFact) Int() (int, bool) {
	if f.State != ResponseValue || jsonValueType([]byte(f.raw)) != "number" {
		return 0, false
	}
	value, err := strconv.Atoi(f.raw)
	if err == nil {
		return value, true
	}
	mantissa, shift, integral := jsonIntegerParts(f.raw)
	if !integral {
		return 0, false
	}
	negative := strings.HasPrefix(mantissa, "-")
	digits := strings.TrimLeft(strings.ReplaceAll(strings.TrimPrefix(mantissa, "-"), ".", ""), "0")
	if digits == "" {
		return 0, true
	}
	if shift < 0 {
		digits = digits[:len(digits)+shift]
	} else {
		maxDigits := len(strconv.Itoa(int(^uint(0) >> 1)))
		if shift > maxDigits-len(digits) {
			return 0, false
		}
		digits += strings.Repeat("0", shift)
	}
	if negative {
		digits = "-" + digits
	}
	value, err = strconv.Atoi(digits)
	return value, err == nil
}

// JSON returns owned bytes; callers cannot change retained response facts.
func (f ResponseFact) JSON() json.RawMessage { return json.RawMessage(f.raw) }

type ResponseIssue struct {
	Path     string
	Expected string
	Actual   string
}

// Maps and slices are private and never modified after decoding. Task copies
// safely share this snapshot, without sharing mutable resource data with callers.
type responseFacts struct {
	decoded  []string
	resource string
	facts    map[string]storedFact
	issues   []ResponseIssue
}

// Keep a single string header per field. Only escaped or invalid UTF-8
// strings need a separate decoded value in the immutable snapshot.
type storedFact struct {
	state        ResponseState
	decodedIndex uint32 // One-based, zero means no separate text.
	raw          string
}

type factType struct {
	name, kind string
	members    []factType
}

var dueFactTypes = sortedFactTypes("date datetime string lang timezone", "", "is_recurring")
var taskFactTypes = sortedFactTypes(
	"user_id id project_id section_id parent_id added_by_uid assigned_by_uid responsible_uid added_at completed_at completed_by_uid updated_at order_key content description",
	"priority child_order note_count day_order completed_count postponed_count",
	"is_collapsed checked is_deleted is_uncompletable",
	factType{name: "labels", kind: "string array"},
	factType{name: "due", kind: "object", members: dueFactTypes},
	factType{name: "deadline", kind: "object", members: sortedFactTypes("date lang", "", "")},
	factType{name: "duration", kind: "object", members: sortedFactTypes("unit", "amount", "")},
)

// Keep issue order deterministic without sorting the same schema for every task.
func sortedFactTypes(text, integers, booleans string, fields ...factType) []factType {
	for kind, names := range map[string]string{"string": text, "integer": integers, "boolean": booleans} {
		for _, name := range strings.Fields(names) {
			fields = append(fields, factType{name: name, kind: kind})
		}
	}
	sort.Slice(fields, func(i, j int) bool { return fields[i].name < fields[j].name })
	return fields
}

func decodeResponseFacts(data []byte, types []factType, task *Task) *responseFacts {
	facts := &responseFacts{facts: make(map[string]storedFact)}
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(data, &fields) // The established decoder already checks JSON.
	resource := facts.collect(fields, types, "", task)
	encoded, _ := json.Marshal(resource)
	facts.resource = string(encoded)
	return facts
}

func (f *responseFacts) collect(fields map[string]json.RawMessage, types []factType, prefix string, task *Task) map[string]json.RawMessage {
	result := make(map[string]json.RawMessage)
	for _, typeOf := range types {
		name := typeOf.name
		raw, present := fields[name]
		if !present {
			continue
		}
		raw = bytes.TrimSpace(raw)
		path := prefix + name
		fact := storedFact{state: ResponseValue, raw: string(raw)}
		if bytes.Equal(raw, []byte("null")) {
			fact.state = ResponseNull
		} else if !matchesFactType(raw, typeOf.kind) {
			fact.state = ResponseInvalid
			fact.raw = ""
			f.issues = append(f.issues, ResponseIssue{Path: path, Expected: typeOf.kind, Actual: jsonValueType(raw)})
		} else if typeOf.kind == "string" {
			if bytes.IndexByte(raw, '\\') >= 0 || !utf8.Valid(raw) {
				f.decoded = append(f.decoded, decodedFactText(raw, task, fields, name))
				fact.decodedIndex = uint32(len(f.decoded))
			}
		} else if typeOf.members != nil {
			var nested map[string]json.RawMessage
			_ = json.Unmarshal(raw, &nested)
			cleaned := f.collect(nested, typeOf.members, path+".", nil)
			raw, _ = json.Marshal(cleaned)
			fact.raw = string(raw)
		}
		f.facts[path] = fact
		if fact.state != ResponseInvalid {
			result[name] = raw
		}
	}
	return result
}

func jsonValueType(raw []byte) string {
	if len(raw) == 0 {
		return "missing"
	}
	switch raw[0] {
	case '"':
		return "string"
	case '{':
		return "object"
	case '[':
		return "array"
	case 't', 'f':
		return "boolean"
	case 'n':
		return "null"
	default:
		return "number"
	}
}

func matchesFactType(raw []byte, kind string) bool {
	actual := jsonValueType(raw)
	switch kind {
	case "integer":
		if actual != "number" {
			return false
		}
		_, _, integral := jsonIntegerParts(string(raw))
		return integral
	case "string array":
		if actual != "array" {
			return false
		}
		var elements []json.RawMessage
		_ = json.Unmarshal(raw, &elements)
		for _, element := range elements {
			if jsonValueType(bytes.TrimSpace(element)) != "string" {
				return false
			}
		}
		return true
	default:
		return actual == kind
	}
}

// JSON Schema integers are whole numeric values, including 1.0 and 1e2.
// Inspect decimal digits exactly: floating-point conversion would round large
// values, and expanding an unbounded exponent would allocate unbounded memory.
// The input has already been validated as a JSON number by the decoder.
func jsonIntegerParts(raw string) (mantissa string, shift int, integral bool) {
	if !strings.ContainsAny(raw, ".eE") {
		return raw, 0, true
	}
	mantissa = raw
	exponentText := "0"
	if index := strings.IndexAny(raw, "eE"); index >= 0 {
		mantissa, exponentText = raw[:index], raw[index+1:]
	}
	if strings.Trim(mantissa, "-0.") == "" {
		return "0", 0, true
	}
	fractionalDigits := 0
	if dot := strings.IndexByte(mantissa, '.'); dot >= 0 {
		fractionalDigits = len(mantissa) - dot - 1
	}
	trailingZeros := 0
	for index := len(mantissa) - 1; index >= 0; index-- {
		if mantissa[index] == '.' {
			continue
		}
		if mantissa[index] != '0' {
			break
		}
		trailingZeros++
	}
	exponent, err := strconv.Atoi(exponentText)
	if err != nil {
		if strings.HasPrefix(exponentText, "-") {
			return "", 0, false
		}
		// A positive exponent beyond int range exceeds any possible input length.
		exponent = int(^uint(0) >> 1)
	}
	if exponent < fractionalDigits-trailingZeros {
		return "", 0, false
	}
	return mantissa, exponent - fractionalDigits, true
}

func factAt(snapshot *responseFacts, path string) ResponseFact {
	if snapshot == nil {
		return ResponseFact{}
	}
	stored := snapshot.facts[path]
	fact := ResponseFact{State: stored.state, raw: stored.raw}
	if stored.decodedIndex != 0 {
		fact.text = snapshot.decoded[stored.decodedIndex-1]
	} else if len(stored.raw) > 0 && stored.raw[0] == '"' {
		fact.text = stored.raw[1 : len(stored.raw)-1]
	}
	return fact
}

func (t Task) ResponseFact(path string) ResponseFact { return factAt(t.response, path) }
func (d Due) ResponseFact(path string) ResponseFact  { return factAt(d.response, path) }

func (t Task) ResponseIssues() []ResponseIssue {
	if t.response == nil {
		return nil
	}
	return append([]ResponseIssue(nil), t.response.issues...)
}

// FaithfulResource projects only returned, supported facts. It does not infer
// presence from typed fields or change the legacy Task serialization. The map is
// owned by the caller; json.Number preserves integer values without float rounding.
func (t Task) FaithfulResource() map[string]any {
	resource := make(map[string]any)
	if t.response != nil {
		decoder := json.NewDecoder(strings.NewReader(t.response.resource))
		decoder.UseNumber()
		_ = decoder.Decode(&resource)
	}
	if content, ok := t.ResponseFact("content").Text(); ok {
		resource["reference_item"] = map[string]any{
			"is_reference": strings.HasPrefix(content, "* "), "source": "content_prefix",
		}
	}
	return resource
}

func decodedFactText(raw []byte, task *Task, fields map[string]json.RawMessage, name string) string {
	// Struct decoding also accepts case-insensitive keys, while the snapshot
	// records exact keys. Only share the immutable string when both agree.
	if task != nil && (name == "content" || name == "description") && !hasFoldedAlias(fields, name) {
		if name == "content" {
			return task.Content
		}
		return task.Description
	}
	var text string
	_ = json.Unmarshal(raw, &text)
	return text
}

func hasFoldedAlias(fields map[string]json.RawMessage, name string) bool {
	for k := range fields {
		if k != name && strings.EqualFold(k, name) {
			return true
		}
	}
	return false
}
