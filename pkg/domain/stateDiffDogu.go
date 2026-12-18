package domain

import (
	"fmt"
	"slices"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"golang.org/x/exp/maps"
)

// DoguDiffs contains the Diff for all expected Dogus to the current ecosystem.DoguInstallations.
type DoguDiffs []DoguDiff

func (diffs DoguDiffs) HasChanges() bool {
	for _, diff := range diffs {
		if diff.HasChanges() {
			return true
		}
	}
	return false
}

// DoguDiff represents the Diff for a single expected Dogu to the current ecosystem.DoguInstallation.
type DoguDiff struct {
	DoguName      cescommons.SimpleName
	Actual        DoguDiffState
	Expected      DoguDiffState
	NeededActions []Action
}

// DoguDiffState contains all fields to make a diff for dogus in respect to another DoguDiffState.
type DoguDiffState struct {
	Namespace        cescommons.Namespace
	Version          *ecosystem.DoguVersion
	InstalledVersion *ecosystem.DoguVersion
	Absent           bool
	MinVolumeSize    *ecosystem.VolumeSize
	StorageClassName *string
	AdditionalMounts []ecosystem.AdditionalMount
	// ApiVersion defines whether the dogu is a v2 dogu or a helm-chart based v3 dogu.
	ApiVersion ecosystem.DoguApiVersion
	// Values are the free chart values of a v3 dogu.
	Values map[string]any
	// MappedValues are the meta values of a v3 dogu.
	MappedValues map[string]string
}

// IsV3 returns true if the dogu is a helm-chart based v3 dogu.
func (diff DoguDiffState) IsV3() bool {
	return diff.ApiVersion == ecosystem.DoguApiVersionV3
}

func (diff DoguDiff) HasChanges() bool {
	return len(diff.NeededActions) != 0
}

// String returns a string representation of the DoguDiff.
func (diff *DoguDiff) String() string {
	return fmt.Sprintf(
		"{DoguName: %q, Actual: %s, Expected: %s, NeededActions: %q}",
		diff.DoguName,
		diff.Actual.String(),
		diff.Expected.String(),
		diff.NeededActions,
	)
}

// String returns a string representation of the DoguDiffState.
func (diff *DoguDiffState) String() string {
	return fmt.Sprintf(
		"{Version: %q, ApiVersion: %q, Namespace: %q, Absent: %t}",
		diff.getSafeVersionString(),
		diff.ApiVersion,
		diff.Namespace,
		diff.Absent,
	)
}

func (diff *DoguDiffState) getSafeVersionString() string {
	if diff.Version != nil {
		return diff.Version.String()
	} else {
		return ""
	}
}

// determineDoguDiffs creates DoguDiffs for all dogus in the blueprint and all installed dogus as well.
// see determineDoguDiff for more information.
func determineDoguDiffs(blueprintDogus []Dogu, installedDogus map[cescommons.SimpleName]*ecosystem.DoguInstallation) []DoguDiff {
	var doguDiffs = map[cescommons.SimpleName]DoguDiff{}
	for _, blueprintDogu := range blueprintDogus {
		installedDogu := installedDogus[blueprintDogu.Name.SimpleName]
		determinedDoguDiff := determineDoguDiff(&blueprintDogu, installedDogu)
		// only add changes to diff
		if determinedDoguDiff != nil {
			doguDiffs[blueprintDogu.Name.SimpleName] = *determinedDoguDiff
		}
	}
	for _, installedDogu := range installedDogus {
		_, found := FindDoguByName(blueprintDogus, installedDogu.Name.SimpleName)
		// Only create DoguDiff if the installed dogu is not found in the blueprint.
		// If the installed dogu is in blueprint the DoguDiff was already determined above.
		if !found {
			determinedDoguDiff := determineDoguDiff(nil, installedDogu)
			// only add changes to diff
			if determinedDoguDiff != nil {
				doguDiffs[installedDogu.Name.SimpleName] = *determinedDoguDiff
			}
		}
	}
	return maps.Values(doguDiffs)
}

// determineDoguDiff creates a DoguDiff out of a Dogu from the blueprint and the ecosystem.DoguInstallation in the ecosystem.
// if the Dogu is nil (was not in the blueprint), the actual state is also the expected state.
// if the installedDogu is nil, it is considered to be not installed currently.
// returns a DoguDiff
func determineDoguDiff(blueprintDogu *Dogu, installedDogu *ecosystem.DoguInstallation) *DoguDiff {
	var expectedState, actualState DoguDiffState
	var doguName cescommons.SimpleName = "" // either blueprintDogu or installedDogu could be nil

	if installedDogu == nil {
		actualState = DoguDiffState{
			Absent: true,
		}
	} else {
		doguName = installedDogu.Name.SimpleName
		actualState = DoguDiffState{
			Namespace:        installedDogu.Name.Namespace,
			Version:          &installedDogu.Version,
			InstalledVersion: &installedDogu.InstalledVersion,
			MinVolumeSize:    installedDogu.MinVolumeSize,
			StorageClassName: installedDogu.StorageClassName,
			AdditionalMounts: installedDogu.AdditionalMounts,
			ApiVersion:       installedDogu.ApiVersion,
			Values:           installedDogu.Values,
			MappedValues:     installedDogu.MappedValues,
		}
	}

	if blueprintDogu == nil {
		expectedState = actualState
	} else {
		doguName = blueprintDogu.Name.SimpleName
		expectedState = DoguDiffState{
			Namespace:        blueprintDogu.Name.Namespace,
			Version:          blueprintDogu.Version,
			Absent:           blueprintDogu.Absent,
			MinVolumeSize:    blueprintDogu.MinVolumeSize,
			StorageClassName: blueprintDogu.StorageClassName,
			AdditionalMounts: blueprintDogu.AdditionalMounts,
			ApiVersion:       blueprintDogu.ApiVersion,
			Values:           blueprintDogu.Values,
			MappedValues:     blueprintDogu.MappedValues,
		}
	}

	actions := getNeededDoguActions(expectedState, actualState)
	if len(actions) == 0 {
		return nil
	}

	return &DoguDiff{
		DoguName:      doguName,
		Expected:      expectedState,
		Actual:        actualState,
		NeededActions: actions,
	}
}

func getNeededDoguActions(expected DoguDiffState, actual DoguDiffState) []Action {
	if expected.Absent == actual.Absent {
		if expected.Absent {
			return []Action{}
		} else {
			return getActionsForPresentDoguDiffs(expected, actual)
		}
	} else {
		// actual state is always the opposite
		if expected.Absent {
			return []Action{ActionUninstall}
		} else {
			return []Action{ActionInstall}
		}
	}
}

func getActionsForPresentDoguDiffs(expected DoguDiffState, actual DoguDiffState) []Action {
	if expected.IsV3() && !actual.IsV3() {
		return getActionsForV2ToV3Migration(expected, actual)
	}

	if !expected.IsV3() && actual.IsV3() {
		// A switch from v3 back to v2 is not supported. The dynamic validation rejects such blueprints
		// before the state diff is determined. We create no actions here to never patch a dogu CR with the wrong api.
		return nil
	}

	if expected.IsV3() {
		return getActionsForPresentV3DoguDiffs(expected, actual)
	}

	return getActionsForPresentV2DoguDiffs(expected, actual)
}

func getActionsForPresentV2DoguDiffs(expected DoguDiffState, actual DoguDiffState) []Action {
	var neededActions []Action
	neededActions = appendActionForNamespace(neededActions, expected.Namespace, actual.Namespace)
	neededActions = appendActionForMinVolumeSize(neededActions, expected.MinVolumeSize, actual.MinVolumeSize)
	neededActions = appendActionForAdditionalMounts(neededActions, expected.AdditionalMounts, actual.AdditionalMounts)
	neededActions = appendActionForVersion(neededActions, expected.Version, actual.Version)

	return neededActions
}

// getActionsForPresentV3DoguDiffs determines the actions for v3 dogus. They are configured via values only,
// so the resource config and additional mounts are not compared.
func getActionsForPresentV3DoguDiffs(expected DoguDiffState, actual DoguDiffState) []Action {
	var neededActions []Action
	neededActions = appendActionForNamespace(neededActions, expected.Namespace, actual.Namespace)
	neededActions = appendActionForVersion(neededActions, expected.Version, actual.Version)

	if !valuesEqual(expected.Values, actual.Values) || !mappedValuesEqual(expected.MappedValues, actual.MappedValues) {
		neededActions = append(neededActions, ActionUpdateDoguValues)
	}

	return neededActions
}

// getActionsForV2ToV3Migration determines the actions to migrate an installed v2 dogu to v3.
// The dogu-operator does the migration itself as soon as the dogu CR is switched to v3.
// Versions are not compared, as v2 versions and chart versions cannot be compared.
// Values are not compared, as a v2 dogu has none and the migration sets them anyway.
func getActionsForV2ToV3Migration(expected DoguDiffState, actual DoguDiffState) []Action {
	var neededActions []Action
	neededActions = appendActionForNamespace(neededActions, expected.Namespace, actual.Namespace)

	return append(neededActions, ActionMigrateToV3)
}

func appendActionForNamespace(actions []Action, expectedNamespace cescommons.Namespace, actualNamespace cescommons.Namespace) []Action {
	if expectedNamespace != actualNamespace {
		return append(actions, ActionSwitchDoguNamespace)
	}

	return actions
}

func appendActionForVersion(actions []Action, expectedVersion *ecosystem.DoguVersion, actualVersion *ecosystem.DoguVersion) []Action {
	if expectedVersion == nil || actualVersion == nil {
		return actions
	}

	if expectedVersion.IsNewerThan(*actualVersion) {
		return append(actions, ActionUpgrade)
	}

	if actualVersion.IsNewerThan(*expectedVersion) {
		// if downgrades are allowed is not important here.
		// Downgrades can be rejected later, so forcing downgrades via a flag can be implemented without changing this code here.
		return append(actions, ActionDowngrade)
	}

	return actions
}

func appendActionForMinVolumeSize(actions []Action, expectedSize *ecosystem.VolumeSize, actualSize *ecosystem.VolumeSize) []Action {
	// if expected > actual = update needed
	if expectedSize == nil {
		return actions
	} else if actualSize == nil || expectedSize.Cmp(*actualSize) > 0 {
		return append(actions, ActionUpdateDoguResourceMinVolumeSize)
	}
	return actions
}

func appendActionForAdditionalMounts(actions []Action, expectedMounts []ecosystem.AdditionalMount, actualMounts []ecosystem.AdditionalMount) []Action {
	if !areAdditionalMountsEqual(expectedMounts, actualMounts) {
		return append(actions, ActionUpdateAdditionalMounts)
	}
	return actions
}

// areAdditionalMountsEqual compare the additional mounts without order
func areAdditionalMountsEqual(first []ecosystem.AdditionalMount, second []ecosystem.AdditionalMount) bool {
	if len(first) != len(second) {
		return false
	}
	for _, mount := range first {
		if !slices.Contains(second, mount) {
			return false
		}
	}
	return true
}
