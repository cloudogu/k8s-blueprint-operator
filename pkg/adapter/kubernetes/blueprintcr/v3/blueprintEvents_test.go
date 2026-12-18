package v3

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain"
	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
)

type unknownTestEvent struct{}

func (e unknownTestEvent) Name() string    { return "Unknown" }
func (e unknownTestEvent) Message() string { return "" }

func Test_getEventActionAndType(t *testing.T) {
	tests := []struct {
		event      domain.Event
		wantAction string
		wantType   string
	}{
		{domain.BlueprintSpecInvalidEvent{}, eventActionValidateBlueprint, corev1.EventTypeWarning},
		{domain.MissingConfigReferencesEvent{}, eventActionValidateBlueprint, corev1.EventTypeNormal},
		{domain.StateDiffDeterminedEvent{}, eventActionDetermineStateDiff, corev1.EventTypeNormal},
		{domain.EcosystemHealthyEvent{}, eventActionCheckHealth, corev1.EventTypeNormal},
		{domain.EcosystemUnhealthyEvent{}, eventActionCheckHealth, corev1.EventTypeWarning},
		{domain.ApplyEcosystemConfigEvent{}, eventActionApplyConfig, corev1.EventTypeNormal},
		{domain.EcosystemConfigAppliedEvent{}, eventActionApplyConfig, corev1.EventTypeNormal},
		{domain.DogusAppliedEvent{}, eventActionApplyDogus, corev1.EventTypeNormal},
		{domain.DogusNotUpToDateEvent{}, eventActionCheckDogusUpToDate, corev1.EventTypeNormal},
		{domain.BlueprintAppliedEvent{}, eventActionApplyBlueprint, corev1.EventTypeNormal},
		{domain.CompletedEvent{}, eventActionApplyBlueprint, corev1.EventTypeNormal},
		{domain.NewExecutionFailedEvent(errors.New("test")), eventActionApplyBlueprint, corev1.EventTypeWarning},
		{domain.BlueprintStoppedEvent{}, eventActionStopBlueprint, corev1.EventTypeNormal},
		{unknownTestEvent{}, eventActionReconcileBlueprint, corev1.EventTypeNormal},
	}
	for _, tt := range tests {
		t.Run(tt.event.Name(), func(t *testing.T) {
			action, eventType := getEventActionAndType(tt.event)

			assert.Equal(t, tt.wantAction, action)
			assert.Equal(t, tt.wantType, eventType)
		})
	}
}

func Test_truncateEventNote(t *testing.T) {
	t.Run("should not change short note", func(t *testing.T) {
		assert.Equal(t, "short note", truncateEventNote("short note"))
	})
	t.Run("should not change note with maximum length", func(t *testing.T) {
		note := strings.Repeat("a", maxEventNoteBytes)

		assert.Equal(t, note, truncateEventNote(note))
	})
	t.Run("should truncate long note to maximum length", func(t *testing.T) {
		note := strings.Repeat("a", maxEventNoteBytes+1)

		actual := truncateEventNote(note)

		assert.Len(t, actual, maxEventNoteBytes)
		assert.True(t, strings.HasSuffix(actual, truncatedNoteSuffix))
	})
	t.Run("should not split multibyte characters", func(t *testing.T) {
		// "ä" has two bytes, so the cut position falls into the middle of a character
		note := "a" + strings.Repeat("ä", maxEventNoteBytes)

		actual := truncateEventNote(note)

		assert.LessOrEqual(t, len(actual), maxEventNoteBytes)
		assert.True(t, utf8.ValidString(actual))
		assert.True(t, strings.HasSuffix(actual, "ä"+truncatedNoteSuffix))
	})
}
