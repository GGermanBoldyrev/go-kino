package audit

import (
	"context"
	"reflect"
	"slices"
)

type Event string

const (
	EventCreated  Event = "created"
	EventUpdated  Event = "updated"
	EventDeleted  Event = "deleted"
	EventRestored Event = "restored"
)

type FieldChange struct {
	Field string `json:"field"`
	Old   any    `json:"old"`
	New   any    `json:"new"`
}

type Entry struct {
	Entity   string
	EntityID string
	Event    Event
	Changes  []FieldChange
}

type Recorder interface {
	Record(ctx context.Context, e Entry) error
}

func Diff(before, after map[string]any) []FieldChange {
	seen := map[string]struct{}{}
	for f := range before {
		seen[f] = struct{}{}
	}
	for f := range after {
		seen[f] = struct{}{}
	}

	fields := make([]string, 0, len(seen))
	for f := range seen {
		fields = append(fields, f)
	}
	slices.Sort(fields)

	var changes []FieldChange
	for _, f := range fields {
		oldVal, newVal := before[f], after[f]
		if !reflect.DeepEqual(oldVal, newVal) {
			changes = append(changes, FieldChange{Field: f, Old: oldVal, New: newVal})
		}
	}
	return changes
}

type RequestContext struct {
	IP        string
	UserAgent string
	URL       string
}

type ctxKey int

const (
	actorKey ctxKey = iota
	requestKey
)

func WithActor(ctx context.Context, actorID string) context.Context {
	return context.WithValue(ctx, actorKey, actorID)
}

func ActorFromCtx(ctx context.Context) string {
	id, ok := ctx.Value(actorKey).(string)
	if !ok {
		return ""
	}
	return id
}

func WithRequest(ctx context.Context, rc RequestContext) context.Context {
	return context.WithValue(ctx, requestKey, rc)
}

func RequestFromCtx(ctx context.Context) RequestContext {
	rc, ok := ctx.Value(requestKey).(RequestContext)
	if !ok {
		return RequestContext{}
	}
	return rc
}
