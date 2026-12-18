package v3

import (
	"unicode/utf8"

	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain"
	corev1 "k8s.io/api/core/v1"
)

// The action of an event describes what the operator did or tried to do regarding the blueprint.
// Together with the reason (the name of the domain event), it identifies a kind of event.
const (
	// eventActionLoadBlueprint is the action of events, which occur while loading the blueprint CR.
	eventActionLoadBlueprint = "LoadBlueprint"
	// eventActionReconcileBlueprint is the fallback action for events without a more specific action.
	eventActionReconcileBlueprint = "ReconcileBlueprint"
	eventActionValidateBlueprint  = "ValidateBlueprint"
	eventActionDetermineStateDiff = "DetermineStateDiff"
	eventActionCheckHealth        = "CheckEcosystemHealth"
	eventActionApplyConfig        = "ApplyEcosystemConfig"
	eventActionApplyDogus         = "ApplyDogus"
	eventActionCheckDogusUpToDate = "CheckDogusUpToDate"
	eventActionApplyBlueprint     = "ApplyBlueprint"
	eventActionStopBlueprint      = "StopBlueprint"
)

// maxEventNoteBytes is the maximum length of the note of an event, which is accepted by the events.k8s.io/v1 API.
const maxEventNoteBytes = 1024

const truncatedNoteSuffix = "…"

// getEventActionAndType returns the action and the type of the Kubernetes event for the given domain event.
func getEventActionAndType(event domain.Event) (action string, eventType string) {
	switch event.(type) {
	case domain.BlueprintSpecInvalidEvent:
		return eventActionValidateBlueprint, corev1.EventTypeWarning
	case domain.MissingConfigReferencesEvent:
		return eventActionValidateBlueprint, corev1.EventTypeNormal
	case domain.StateDiffDeterminedEvent:
		return eventActionDetermineStateDiff, corev1.EventTypeNormal
	case domain.EcosystemHealthyEvent:
		return eventActionCheckHealth, corev1.EventTypeNormal
	case domain.EcosystemUnhealthyEvent:
		return eventActionCheckHealth, corev1.EventTypeWarning
	case domain.ApplyEcosystemConfigEvent, domain.EcosystemConfigAppliedEvent:
		return eventActionApplyConfig, corev1.EventTypeNormal
	case domain.DogusAppliedEvent:
		return eventActionApplyDogus, corev1.EventTypeNormal
	case domain.DogusNotUpToDateEvent:
		return eventActionCheckDogusUpToDate, corev1.EventTypeNormal
	case domain.BlueprintAppliedEvent, domain.CompletedEvent:
		return eventActionApplyBlueprint, corev1.EventTypeNormal
	case domain.ExecutionFailedEvent:
		return eventActionApplyBlueprint, corev1.EventTypeWarning
	case domain.BlueprintStoppedEvent:
		return eventActionStopBlueprint, corev1.EventTypeNormal
	default:
		return eventActionReconcileBlueprint, corev1.EventTypeNormal
	}
}

// truncateEventNote shortens the note to the maximum length accepted by the events API,
// as the API server rejects events with longer notes.
func truncateEventNote(note string) string {
	if len(note) <= maxEventNoteBytes {
		return note
	}

	cut := maxEventNoteBytes - len(truncatedNoteSuffix)
	for cut > 0 && !utf8.RuneStart(note[cut]) {
		cut--
	}
	return note[:cut] + truncatedNoteSuffix
}
