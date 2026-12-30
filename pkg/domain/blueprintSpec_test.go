package domain

import (
	"maps"
	"testing"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/common"
	libconfig "github.com/cloudogu/k8s-registry-lib/config"
	"github.com/google/go-cmp/cmp"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
)

var version3211 = ecosystem.MustParseDoguVersion("3.2.1-1", ecosystem.DoguApiVersionV2)
var version3212 = ecosystem.MustParseDoguVersion("3.2.1-2", ecosystem.DoguApiVersionV2)
var version3213 = ecosystem.MustParseDoguVersion("3.2.1-3", ecosystem.DoguApiVersionV2)
var subfolder = "subfolder"

var k8sNginxStatic = cescommons.QualifiedName{Namespace: "k8s", SimpleName: "nginx-static"}
var officialNexus = cescommons.QualifiedName{
	Namespace:  "official",
	SimpleName: "nexus",
}
var premiumNexus = cescommons.QualifiedName{
	Namespace:  "premium",
	SimpleName: "nexus",
}

var (
	debugValue = libconfig.Value("DEBUG")
	infoValue  = libconfig.Value("INFO")
	someValue1 = libconfig.Value("value1")
	someValue2 = libconfig.Value("value2")
)

func Test_BlueprintSpec_Validate_allOk(t *testing.T) {
	spec := BlueprintSpec{Id: "29.11.2023"}

	err := spec.ValidateStatically()

	require.Nil(t, err)
	require.Equal(t, 0, len(spec.Events))
}

func Test_BlueprintSpec_Validate_emptyID(t *testing.T) {
	spec := BlueprintSpec{}

	err := spec.ValidateStatically()

	assert.True(t, meta.IsStatusConditionFalse(spec.Conditions, ConditionValid))
	require.NotNil(t, err, "No ID definition should lead to an error")
	var invalidError *InvalidBlueprintError
	assert.ErrorAs(t, err, &invalidError)
	require.Equal(t, 1, len(spec.Events))
	assert.Equal(t, BlueprintSpecInvalidEvent{err}, spec.Events[0])
}

func Test_BlueprintSpec_Validate_combineErrors(t *testing.T) {
	name, _ := cescommons.QualifiedNameFromString("/noNamespace")
	spec := BlueprintSpec{
		Blueprint:     Blueprint{Dogus: []Dogu{{Version: &ecosystem.DoguVersion{}, Absent: false}}},
		BlueprintMask: BlueprintMask{Dogus: []MaskDogu{{Name: name}}},
	}

	err := spec.ValidateStatically()

	var invalidError *InvalidBlueprintError
	assert.ErrorAs(t, err, &invalidError)
	assert.ErrorContains(t, err, "blueprint spec is invalid")
	assert.ErrorContains(t, err, "blueprint spec doesn't have an ID")
	assert.ErrorContains(t, err, "blueprint is invalid")
	assert.ErrorContains(t, err, "blueprint mask is invalid")
}

func Test_BlueprintSpec_validateMaskAgainstBlueprint(t *testing.T) {
	t.Run("mask for dogu which is not in blueprint", func(t *testing.T) {
		spec := BlueprintSpec{
			Blueprint:     Blueprint{Dogus: []Dogu{}},
			BlueprintMask: BlueprintMask{Dogus: []MaskDogu{{Name: officialNexus}}},
		}

		err := spec.validateMaskAgainstBlueprint()

		assert.ErrorContains(t, err, "blueprint mask does not match the blueprint")
		assert.ErrorContains(t, err, "dogu \"official/nexus\" is missing in the blueprint")
	})
	t.Run("namespace switch allowed", func(t *testing.T) {
		spec := BlueprintSpec{
			Blueprint:     Blueprint{Dogus: []Dogu{{Name: officialNexus}}},
			BlueprintMask: BlueprintMask{Dogus: []MaskDogu{{Name: premiumNexus}}},
			Config:        BlueprintConfiguration{AllowDoguNamespaceSwitch: true},
		}

		err := spec.validateMaskAgainstBlueprint()

		require.Nil(t, err)
	})
	t.Run("namespace switch not allowed", func(t *testing.T) {
		spec := BlueprintSpec{
			Blueprint:     Blueprint{Dogus: []Dogu{{Name: officialNexus}}},
			BlueprintMask: BlueprintMask{Dogus: []MaskDogu{{Name: premiumNexus}}},
			Config:        BlueprintConfiguration{AllowDoguNamespaceSwitch: false},
		}

		err := spec.validateMaskAgainstBlueprint()

		assert.ErrorContains(t, err, "blueprint mask does not match the blueprint")
		assert.ErrorContains(t, err, "namespace switch is not allowed by default for dogu \"premium/nexus\": activate the feature flag for that")
	})
	t.Run("absent dogus cannot be present in blueprint mask", func(t *testing.T) {
		spec := BlueprintSpec{
			Blueprint:     Blueprint{Dogus: []Dogu{{Name: officialNexus, Absent: true}}},
			BlueprintMask: BlueprintMask{Dogus: []MaskDogu{{Name: officialNexus, Absent: false}}},
		}

		err := spec.validateMaskAgainstBlueprint()

		assert.ErrorContains(t, err, "blueprint mask does not match the blueprint")
		assert.ErrorContains(t, err, "absent dogu \"nexus\" cannot be present in blueprint mask")
	})
}

func Test_BlueprintSpec_CalculateEffectiveBlueprint(t *testing.T) {
	t.Run("no mask", func(t *testing.T) {
		dogus := []Dogu{
			{Name: officialDogu1, Version: &version3211, Absent: false},
			{Name: officialDogu2, Version: &version3212, Absent: false},
			{Name: officialDogu3, Version: &version3213, Absent: true},
		}

		spec := BlueprintSpec{
			Blueprint:     Blueprint{Dogus: dogus},
			BlueprintMask: BlueprintMask{Dogus: []MaskDogu{}},
		}

		err := spec.CalculateEffectiveBlueprint()

		require.Nil(t, err)
	})

	t.Run("change version", func(t *testing.T) {
		dogus := []Dogu{
			{Name: officialDogu1, Version: &version3211, Absent: false},
			{Name: officialDogu2, Version: &version3212, Absent: false},
		}

		maskedDogus := []MaskDogu{
			{Name: officialDogu1, Version: &version3212, Absent: false},
			{Name: officialDogu2, Version: &version3211, Absent: false},
		}

		spec := BlueprintSpec{
			Blueprint:     Blueprint{Dogus: dogus},
			BlueprintMask: BlueprintMask{Dogus: maskedDogus},
		}
		err := spec.CalculateEffectiveBlueprint()

		require.Nil(t, err)
		require.Equal(t, 2, len(spec.EffectiveBlueprint.Dogus), "effective blueprint should contain the elements from the mask")
		assert.Equal(t, Dogu{Name: officialDogu1, Version: &version3212, Absent: false}, spec.EffectiveBlueprint.Dogus[0])
		assert.Equal(t, Dogu{Name: officialDogu2, Version: &version3211, Absent: false}, spec.EffectiveBlueprint.Dogus[1])
	})

	t.Run("make dogu absent", func(t *testing.T) {
		dogus := []Dogu{
			{Name: officialDogu1, Version: &version3211, Absent: false},
			{Name: officialDogu2, Version: &version3212, Absent: false},
		}

		maskedDogus := []MaskDogu{
			{Name: officialDogu1, Version: &version3211, Absent: true},
			{Name: officialDogu2, Absent: true},
		}

		config := Config{
			Dogus: map[cescommons.SimpleName]DoguConfigEntries{
				officialDogu1.SimpleName: {ConfigEntry{Key: "test", Value: &val1}},
			},
		}

		spec := BlueprintSpec{
			Blueprint:     Blueprint{Dogus: dogus, Config: config},
			BlueprintMask: BlueprintMask{Dogus: maskedDogus},
		}
		err := spec.CalculateEffectiveBlueprint()

		require.Nil(t, err)
		require.Equal(t, 2, len(spec.EffectiveBlueprint.Dogus), "effective blueprint should contain the elements from the mask")
		assert.Equal(t, Dogu{Name: officialDogu1, Version: &version3211, Absent: true}, spec.EffectiveBlueprint.Dogus[0])
		assert.Equal(t, Dogu{Name: officialDogu2, Version: &version3212, Absent: true}, spec.EffectiveBlueprint.Dogus[1])
		assert.NotContains(t, spec.EffectiveBlueprint.Config.Dogus, officialDogu1.SimpleName)
	})

	t.Run("change dogu namespace", func(t *testing.T) {
		dogus := []Dogu{
			{Name: officialNexus, Version: &version3211, Absent: false},
		}

		maskedDogus := []MaskDogu{
			{Name: premiumNexus, Version: &version3211, Absent: false},
		}

		spec := BlueprintSpec{
			Blueprint:     Blueprint{Dogus: dogus},
			BlueprintMask: BlueprintMask{Dogus: maskedDogus},
			Config:        BlueprintConfiguration{AllowDoguNamespaceSwitch: false},
		}
		err := spec.CalculateEffectiveBlueprint()

		require.Error(t, err, "without the feature flag, namespace changes are not allowed")
		require.ErrorContains(t, err, "changing the dogu namespace is forbidden by default and can be allowed by a flag: \"official/nexus\" -> \"premium/nexus\"")
	})

	t.Run("change dogu namespace with flag", func(t *testing.T) {
		dogus := []Dogu{
			{Name: officialNexus, Version: &version3211, Absent: false},
		}

		maskedDogus := []MaskDogu{
			{Name: premiumNexus, Version: &version3211, Absent: false},
		}

		spec := BlueprintSpec{
			Blueprint:     Blueprint{Dogus: dogus},
			BlueprintMask: BlueprintMask{Dogus: maskedDogus},
			Config:        BlueprintConfiguration{AllowDoguNamespaceSwitch: true},
		}
		err := spec.CalculateEffectiveBlueprint()

		require.NoError(t, err, "with the feature flag namespace changes should be allowed")
		require.Equal(t, 1, len(spec.EffectiveBlueprint.Dogus), "effective blueprint should contain the elements from the mask")
		assert.Equal(t, Dogu{Name: premiumNexus, Version: &version3211, Absent: false}, spec.EffectiveBlueprint.Dogus[0])
	})

	t.Run("validate only config for dogus in blueprint", func(t *testing.T) {
		config := Config{
			Dogus: map[cescommons.SimpleName]DoguConfigEntries{
				"my-dogu": {},
			},
		}

		spec := BlueprintSpec{
			Blueprint: Blueprint{Config: config},
		}

		err := spec.CalculateEffectiveBlueprint()

		assert.ErrorContains(t, err, "setting config for dogu \"my-dogu\" is not allowed as it will not be installed with the blueprint")
		assert.Equal(t, 1, len(spec.Events))
		assert.Equal(t, "BlueprintSpecInvalid", spec.Events[0].Name())
	})

	t.Run("add additionalMounts", func(t *testing.T) {
		dogus := []Dogu{
			{
				Name:    k8sNginxStatic,
				Version: &version3211,
				Absent:  false,
				AdditionalMounts: []ecosystem.AdditionalMount{
					{SourceType: ecosystem.DataSourceConfigMap, Name: "html-config", Volume: "customhtml", Subfolder: subfolder},
				},
			},
		}

		spec := BlueprintSpec{
			Blueprint: Blueprint{Dogus: dogus},
		}
		err := spec.CalculateEffectiveBlueprint()

		require.Nil(t, err)
		assert.Equal(t, dogus[0], spec.EffectiveBlueprint.Dogus[0], "effective blueprint should contain dogu with all field from the original blueprint")
	})

	t.Run("keep api version and values of v3 dogus if the mask overrides version or absent", func(t *testing.T) {
		v3Version1 := ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3)
		v3Version2 := ecosystem.MustParseDoguVersion("1.1.0-rc.1", ecosystem.DoguApiVersionV3)
		values := map[string]any{"replicas": float64(2), "nested": map[string]any{"key": "value"}}
		mappedValues := map[string]string{"logLevel": "debug"}
		dogus := []Dogu{
			{Name: officialDogu1, ApiVersion: ecosystem.DoguApiVersionV3, Version: &v3Version1, Values: values, MappedValues: mappedValues},
			{Name: officialDogu2, ApiVersion: ecosystem.DoguApiVersionV3, Version: &v3Version1, Values: values, MappedValues: mappedValues},
		}
		maskedDogus := []MaskDogu{
			{Name: officialDogu1, Version: &v3Version2},
			{Name: officialDogu2, Absent: true},
		}

		spec := BlueprintSpec{
			Blueprint:     Blueprint{Dogus: dogus},
			BlueprintMask: BlueprintMask{Dogus: maskedDogus},
		}
		err := spec.CalculateEffectiveBlueprint()

		require.NoError(t, err)
		require.Len(t, spec.EffectiveBlueprint.Dogus, 2)
		assert.Equal(t, Dogu{Name: officialDogu1, ApiVersion: ecosystem.DoguApiVersionV3, Version: &v3Version2, Values: values, MappedValues: mappedValues}, spec.EffectiveBlueprint.Dogus[0])
		assert.Equal(t, Dogu{Name: officialDogu2, ApiVersion: ecosystem.DoguApiVersionV3, Version: &v3Version1, Absent: true, Values: values, MappedValues: mappedValues}, spec.EffectiveBlueprint.Dogus[1])
	})
}

func TestBlueprintSpec_MissingConfigReferences(t *testing.T) {
	t.Run("first call -> new event", func(t *testing.T) {
		blueprint := BlueprintSpec{}
		blueprint.MissingConfigReferences(assert.AnError)

		require.Equal(t, 1, len(blueprint.Events))
		assert.Equal(t, "MissingConfigReferences", blueprint.Events[0].Name())
		assert.Equal(t, assert.AnError.Error(), blueprint.Events[0].Message())
		assert.True(t, meta.IsStatusConditionFalse(blueprint.Conditions, ConditionExecutable))
	})

	t.Run("repeated call -> no event", func(t *testing.T) {
		blueprint := BlueprintSpec{}

		blueprint.MissingConfigReferences(assert.AnError)
		blueprint.Events = []Event(nil)
		blueprint.MissingConfigReferences(assert.AnError)

		assert.True(t, meta.IsStatusConditionFalse(blueprint.Conditions, ConditionExecutable))
		assert.Equal(t, []Event(nil), blueprint.Events, "no additional event if status already was AwaitSelfUpgrade")
	})

}

func TestBlueprintSpec_DetermineStateDiff(t *testing.T) {
	// not every single case is tested here as this is a rather coarse-grained function
	// have a look at the tests for the more specialized functions used in the command, to see all possible combinations of diffs.
	t.Run("all ok with empty blueprint", func(t *testing.T) {
		// given
		spec := BlueprintSpec{
			EffectiveBlueprint: EffectiveBlueprint{
				Dogus: []Dogu{},
			},
		}

		clusterState := ecosystem.EcosystemState{
			InstalledDogus: map[cescommons.SimpleName]*ecosystem.DoguInstallation{},
		}

		// when
		err := spec.DetermineStateDiff(clusterState, map[common.DoguConfigKey]common.SensitiveDoguConfigValue{}, map[common.DoguConfigKey]common.DoguConfigValue{}, map[common.GlobalConfigKey]common.GlobalConfigValue{}, map[common.GlobalConfigKey]common.GlobalConfigValue{}, false)

		// then
		stateDiff := StateDiff{
			DoguDiffs: DoguDiffs{},
		}

		assert.True(t, meta.IsStatusConditionTrue(spec.Conditions, ConditionExecutable))
		require.NoError(t, err)
		require.Empty(t, spec.Events)
		assert.Equal(t, stateDiff, spec.StateDiff)
	})

	t.Run("all ok with filled blueprint", func(t *testing.T) {
		// given
		spec := BlueprintSpec{
			EffectiveBlueprint: EffectiveBlueprint{
				Dogus:  []Dogu{{Name: officialNexus, Version: &version3211}},
				Config: Config{Global: GlobalConfigEntries{{Key: "test", Value: &val1}}},
			},
		}

		clusterState := ecosystem.EcosystemState{
			InstalledDogus: map[cescommons.SimpleName]*ecosystem.DoguInstallation{},
		}

		// when
		err := spec.DetermineStateDiff(clusterState, map[common.DoguConfigKey]common.SensitiveDoguConfigValue{}, map[common.DoguConfigKey]common.DoguConfigValue{}, map[common.GlobalConfigKey]common.GlobalConfigValue{}, map[common.GlobalConfigKey]common.GlobalConfigValue{}, false)

		// then
		stateDiff := StateDiff{
			DoguDiffs: DoguDiffs{
				{
					DoguName: "nexus",
					Actual: DoguDiffState{
						Absent: true,
					},
					Expected: DoguDiffState{
						Namespace: "official",
						Version:   &version3211,
					},
					NeededActions: []Action{ActionInstall},
				},
			},
			GlobalConfigDiffs: GlobalConfigDiffs{
				{
					Key:    "test",
					Actual: GlobalConfigValueState{},
					Expected: GlobalConfigValueState{
						Value:  (*string)(&val1),
						Exists: true,
					},
					NeededAction: ConfigActionSet,
				},
			},
		}

		assert.True(t, meta.IsStatusConditionTrue(spec.Conditions, ConditionExecutable))
		require.NoError(t, err)
		require.Equal(t, 1, len(spec.Events))
		assert.Equal(t, newStateDiffEvent(stateDiff), spec.Events[0])
		assert.Empty(t, cmp.Diff(stateDiff, spec.StateDiff))
	})

	t.Run("ok with allowed dogu namespace switch", func(t *testing.T) {
		// given
		spec := BlueprintSpec{
			EffectiveBlueprint: EffectiveBlueprint{
				Dogus: []Dogu{
					{
						Name: cescommons.QualifiedName{
							Namespace:  "namespace-change",
							SimpleName: "name",
						},
					},
				},
			},
			Config: BlueprintConfiguration{
				AllowDoguNamespaceSwitch: true,
			},
		}

		clusterState := ecosystem.EcosystemState{
			InstalledDogus: map[cescommons.SimpleName]*ecosystem.DoguInstallation{
				"name": {Name: cescommons.QualifiedName{
					Namespace:  "namespace",
					SimpleName: "name",
				}},
			},
		}

		// when
		err := spec.DetermineStateDiff(clusterState, map[common.DoguConfigKey]common.SensitiveDoguConfigValue{}, map[common.DoguConfigKey]common.DoguConfigValue{}, map[common.GlobalConfigKey]common.GlobalConfigValue{}, map[common.GlobalConfigKey]common.GlobalConfigValue{}, false)

		// then
		require.NoError(t, err)
		assert.True(t, meta.IsStatusConditionTrue(spec.Conditions, ConditionExecutable))
	})

	t.Run("invalid blueprint state with not allowed dogu namespace switch", func(t *testing.T) {
		// given
		spec := BlueprintSpec{
			EffectiveBlueprint: EffectiveBlueprint{
				Dogus: []Dogu{
					{
						Name: cescommons.QualifiedName{
							Namespace:  "namespace-change",
							SimpleName: "ldap",
						},
					},
				},
			},
			Config: BlueprintConfiguration{
				AllowDoguNamespaceSwitch: false,
			},
		}

		clusterState := ecosystem.EcosystemState{
			InstalledDogus: map[cescommons.SimpleName]*ecosystem.DoguInstallation{
				"ldap": {Name: cescommons.QualifiedName{
					Namespace:  "namespace",
					SimpleName: "ldap",
				}},
			},
		}

		// when
		err := spec.DetermineStateDiff(clusterState, map[common.DoguConfigKey]common.SensitiveDoguConfigValue{}, map[common.DoguConfigKey]common.DoguConfigValue{}, map[common.GlobalConfigKey]common.GlobalConfigValue{}, map[common.GlobalConfigKey]common.GlobalConfigValue{}, false)

		// then
		assert.True(t, meta.IsStatusConditionFalse(spec.Conditions, ConditionExecutable))
		require.Error(t, err)
		assert.ErrorContains(t, err, "ldap: action \"dogu namespace switch\" is not allowed")
	})

	t.Run("invalid blueprint state with not allowed dogu downgrade", func(t *testing.T) {
		// given
		spec := BlueprintSpec{
			EffectiveBlueprint: EffectiveBlueprint{
				Dogus: []Dogu{
					{
						Name: cescommons.QualifiedName{
							Namespace:  "namespace",
							SimpleName: "ldap",
						},
						Version: &version3211,
					},
				},
			},
			Config: BlueprintConfiguration{},
		}

		clusterState := ecosystem.EcosystemState{
			InstalledDogus: map[cescommons.SimpleName]*ecosystem.DoguInstallation{
				"ldap": {
					Name: cescommons.QualifiedName{
						Namespace:  "namespace",
						SimpleName: "ldap",
					},
					Version:          version3212,
					InstalledVersion: version3212,
				},
			},
		}

		// when
		err := spec.DetermineStateDiff(clusterState, map[common.DoguConfigKey]common.SensitiveDoguConfigValue{}, map[common.DoguConfigKey]common.DoguConfigValue{}, map[common.GlobalConfigKey]common.GlobalConfigValue{}, map[common.GlobalConfigKey]common.GlobalConfigValue{}, false)

		// then
		assert.True(t, meta.IsStatusConditionFalse(spec.Conditions, ConditionExecutable))
		require.Error(t, err)
		assert.ErrorContains(t, err, "ldap: action \"downgrade\" is not allowed")
	})
}

func TestBlueprintSpec_CompletePostProcessing(t *testing.T) {
	t.Run("ok with event", func(t *testing.T) {
		// given
		blueprint := &BlueprintSpec{}
		// when
		changed := blueprint.Complete()
		// then
		assert.True(t, changed)
		condition := meta.FindStatusCondition(blueprint.Conditions, ConditionCompleted)
		assert.Equal(t, metav1.ConditionTrue, condition.Status)
		assert.Equal(t, "Completed", condition.Reason)
		assert.Empty(t, condition.Message)
		assert.Equal(t, []Event{CompletedEvent{}}, blueprint.Events)
	})
	t.Run("no change if executed twice", func(t *testing.T) {
		// given
		blueprint := &BlueprintSpec{}
		// when
		changed := blueprint.Complete()
		assert.True(t, changed)
		blueprint.Events = nil
		changed = blueprint.Complete()
		// then
		assert.False(t, changed)
		condition := meta.FindStatusCondition(blueprint.Conditions, ConditionCompleted)
		assert.Equal(t, metav1.ConditionTrue, condition.Status)
		assert.Equal(t, "Completed", condition.Reason)
		assert.Empty(t, condition.Message)
		assert.Equal(t, 0, len(blueprint.Events))
	})
}

func TestBlueprintSpec_ValidateDynamically(t *testing.T) {
	t.Run("all ok, no errors", func(t *testing.T) {
		blueprint := BlueprintSpec{}

		blueprint.ValidateDynamically(nil)

		assert.True(t, meta.IsStatusConditionTrue(blueprint.Conditions, ConditionValid))
		require.Equal(t, 0, len(blueprint.Events))

	})

	t.Run("given dependency error", func(t *testing.T) {
		blueprint := BlueprintSpec{}
		givenErr := assert.AnError

		blueprint.ValidateDynamically(givenErr)

		require.Equal(t, 1, len(blueprint.Events))
		assert.Equal(t, "BlueprintSpecInvalid", blueprint.Events[0].Name())
	})
}

func TestBlueprintSpec_ShouldBeApplied(t *testing.T) {
	conditionCompleted := Condition{
		Type:   ConditionCompleted,
		Status: metav1.ConditionTrue,
	}
	t.Run("should be applied on global config change", func(t *testing.T) {
		spec := &BlueprintSpec{
			Config: BlueprintConfiguration{
				Stopped: false,
			},
			StateDiff: StateDiff{
				GlobalConfigDiffs: []GlobalConfigEntryDiff{
					{
						Key:          "test",
						NeededAction: ConfigActionSet,
					},
				},
			},
			Conditions: []Condition{conditionCompleted},
		}
		assert.Truef(t, spec.ShouldBeApplied(), "ShouldBeApplied()")
	})
	t.Run("should be applied on dogu config change", func(t *testing.T) {
		doguKey := common.DoguConfigKey{
			DoguName: "testDogu",
			Key:      "testKey",
		}
		spec := &BlueprintSpec{
			Config: BlueprintConfiguration{
				Stopped: false,
			},
			StateDiff: StateDiff{
				DoguConfigDiffs: map[cescommons.SimpleName]DoguConfigDiffs{
					cescommons.SimpleName("testDogu"): {
						{
							Key:          doguKey,
							NeededAction: ConfigActionSet,
						},
					},
				},
			},
			Conditions: []Condition{conditionCompleted},
		}
		assert.Truef(t, spec.ShouldBeApplied(), "ShouldBeApplied()")
	})
	t.Run("should be applied on sensitive dogu config change", func(t *testing.T) {
		doguKey := common.DoguConfigKey{
			DoguName: "testDogu",
			Key:      "testKey",
		}
		spec := &BlueprintSpec{
			Config: BlueprintConfiguration{
				Stopped: false,
			},
			StateDiff: StateDiff{
				SensitiveDoguConfigDiffs: map[cescommons.SimpleName]SensitiveDoguConfigDiffs{
					cescommons.SimpleName("testDogu"): {
						{
							Key:          doguKey,
							NeededAction: ConfigActionSet,
						},
					},
				},
			},
			Conditions: []Condition{conditionCompleted},
		}
		assert.Truef(t, spec.ShouldBeApplied(), "ShouldBeApplied()")
	})
	t.Run("should be applied on condition completed false", func(t *testing.T) {
		spec := &BlueprintSpec{
			Conditions: []Condition{{
				Type:   ConditionCompleted,
				Status: metav1.ConditionFalse,
			}},
		}
		assert.Truef(t, spec.ShouldBeApplied(), "ShouldBeApplied()")
	})
	t.Run("should be applied on condition completed unknown", func(t *testing.T) {
		spec := &BlueprintSpec{
			Conditions: []Condition{{
				Type:   ConditionCompleted,
				Status: metav1.ConditionUnknown,
			}},
		}
		assert.Truef(t, spec.ShouldBeApplied(), "ShouldBeApplied()")
	})
	t.Run("should be applied on condition completed not set", func(t *testing.T) {
		spec := &BlueprintSpec{
			Conditions: []Condition{},
		}
		assert.Truef(t, spec.ShouldBeApplied(), "ShouldBeApplied()")
	})
	t.Run("should not be applied without any changes", func(t *testing.T) {
		spec := &BlueprintSpec{
			Config: BlueprintConfiguration{
				Stopped: false,
			},
			Conditions: []Condition{conditionCompleted},
		}
		assert.Falsef(t, spec.ShouldBeApplied(), "ShouldBeApplied()")
	})
	t.Run("should not be applied due to being stopped", func(t *testing.T) {
		spec := &BlueprintSpec{
			Config: BlueprintConfiguration{
				Stopped: true,
			},
		}
		assert.Falsef(t, spec.ShouldBeApplied(), "ShouldBeApplied()")
	})

}

func TestBlueprintSpec_HandleHealthResult(t *testing.T) {
	t.Run("healthy", func(t *testing.T) {
		blueprint := BlueprintSpec{}

		changed := blueprint.HandleHealthResult(ecosystem.HealthResult{}, nil)

		assert.True(t, changed)
		condition := meta.FindStatusCondition(blueprint.Conditions, ConditionEcosystemHealthy)
		assert.Equal(t, metav1.ConditionTrue, condition.Status)
		assert.Equal(t, "Healthy", condition.Reason)
		assert.Equal(t, "dogu health ignored: false", condition.Message)
	})

	t.Run("unhealthy", func(t *testing.T) {
		blueprint := BlueprintSpec{}
		health := ecosystem.HealthResult{
			DoguHealth: ecosystem.DoguHealthResult{
				DogusByStatus: map[ecosystem.HealthStatus][]cescommons.SimpleName{
					ecosystem.UnavailableHealthStatus: {"ldap"},
				},
			},
		}

		changed := blueprint.HandleHealthResult(health, nil)

		assert.True(t, changed)
		condition := meta.FindStatusCondition(blueprint.Conditions, ConditionEcosystemHealthy)
		assert.Equal(t, metav1.ConditionFalse, condition.Status)
		assert.Equal(t, "Unhealthy", condition.Reason)
		assert.Contains(t, condition.Message, "ecosystem health:")
		assert.Contains(t, condition.Message, "1 dogu(s) are unhealthy: ldap")
	})

	t.Run("error given, condition Unknown", func(t *testing.T) {
		blueprint := BlueprintSpec{}

		changed := blueprint.HandleHealthResult(ecosystem.HealthResult{}, assert.AnError)

		assert.True(t, changed)
		condition := meta.FindStatusCondition(blueprint.Conditions, ConditionEcosystemHealthy)
		assert.Equal(t, metav1.ConditionUnknown, condition.Status)
		assert.Equal(t, "CannotCheckHealth", condition.Reason)
		assert.Equal(t, assert.AnError.Error(), condition.Message)
	})

	t.Run("no condition change", func(t *testing.T) {
		blueprint := BlueprintSpec{}

		changed := blueprint.HandleHealthResult(ecosystem.HealthResult{}, assert.AnError)
		assert.True(t, changed, "condition should change after the first call")
		changed = blueprint.HandleHealthResult(ecosystem.HealthResult{}, assert.AnError)
		assert.False(t, changed, "condition should not change here")
	})
}

func Test_removeLogLevelChangesFromConfig(t *testing.T) {
	t.Run("should remove logging config entries and keep others", func(t *testing.T) {
		// given
		config := Config{
			Dogus: map[cescommons.SimpleName]DoguConfigEntries{
				"dogu1": {
					{Key: "logging/root", Value: &debugValue},
					{Key: "other/setting", Value: &someValue1},
					{Key: "another/config", Value: &someValue2},
				},
				"dogu2": {
					{Key: "logging/root", Value: &infoValue},
					{Key: "database/host", Value: &someValue1},
				},
			},
			Global: GlobalConfigEntries{
				{Key: "global/setting", Value: &someValue1},
			},
		}

		// when
		result := removeLogLevelChangesFromConfig(config)

		// then
		assert.Equal(t, config.Global, result.Global, "Global config should be preserved")

		// Check dogu1 config
		dogu1Config := result.Dogus["dogu1"]
		assert.Len(t, dogu1Config, 2, "dogu1 should have 2 config entries after removing logging")
		assert.Contains(t, dogu1Config, ConfigEntry{Key: "other/setting", Value: &someValue1})
		assert.Contains(t, dogu1Config, ConfigEntry{Key: "another/config", Value: &someValue2})
		assert.NotContains(t, dogu1Config, ConfigEntry{Key: "logging/root", Value: &debugValue})

		// Check dogu2 config
		dogu2Config := result.Dogus["dogu2"]
		assert.Len(t, dogu2Config, 1, "dogu2 should have 1 config entry after removing logging")
		assert.Contains(t, dogu2Config, ConfigEntry{Key: "database/host", Value: &someValue1})
	})

	t.Run("should return empty config entries for dogu with only logging config", func(t *testing.T) {
		// given
		config := Config{
			Dogus: map[cescommons.SimpleName]DoguConfigEntries{
				"dogu-with-only-logging": {
					{Key: "logging/root", Value: &debugValue},
				},
			},
		}

		// when
		result := removeLogLevelChangesFromConfig(config)

		// then
		assert.Len(t, result.Dogus["dogu-with-only-logging"], 0, "dogu with only logging should have empty config")
	})

	t.Run("should handle empty dogu config", func(t *testing.T) {
		// given
		config := Config{
			Dogus: map[cescommons.SimpleName]DoguConfigEntries{
				"empty-dogu": {},
			},
		}

		// when
		result := removeLogLevelChangesFromConfig(config)

		// then
		assert.Len(t, result.Dogus["empty-dogu"], 0, "empty dogu config should remain empty")
	})

	t.Run("should handle empty config", func(t *testing.T) {
		// given
		config := Config{
			Dogus:  map[cescommons.SimpleName]DoguConfigEntries{},
			Global: GlobalConfigEntries{},
		}

		// when
		result := removeLogLevelChangesFromConfig(config)

		// then
		assert.Empty(t, result.Dogus, "empty dogus map should remain empty")
		assert.Empty(t, result.Global, "empty global config should remain empty")
	})
}

func TestBlueprintSpec_DetermineStateDiff_mainLogLevelOfV3Dogus(t *testing.T) {
	v1 := ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3)
	v2 := ecosystem.MustParseDoguVersion("1.1.0", ecosystem.DoguApiVersionV3)

	blueprintDogu := func(version ecosystem.DoguVersion, values map[string]any, mappedValues map[string]string) Dogu {
		return Dogu{Name: officialNexus, Version: &version, ApiVersion: ecosystem.DoguApiVersionV3, Values: values, MappedValues: mappedValues}
	}
	installedDogu := func(mappedValues map[string]string) *ecosystem.DoguInstallation {
		return &ecosystem.DoguInstallation{Name: officialNexus, Version: v1, InstalledVersion: v1, ApiVersion: ecosystem.DoguApiVersionV3, MappedValues: mappedValues}
	}

	tests := []struct {
		name            string
		debugModeActive bool
		blueprint       Dogu
		installed       *ecosystem.DoguInstallation
		wantActions     []Action
		// wantMappedValues are the mapped values which get written to the dogu CR
		wantMappedValues map[string]string
	}{
		{
			name:            "active: different log level is no change",
			debugModeActive: true,
			blueprint:       blueprintDogu(v1, nil, map[string]string{"mainLogLevel": "info"}),
			installed:       installedDogu(map[string]string{"mainLogLevel": "debug"}),
		},
		{
			name:            "active: log level only in blueprint is no change",
			debugModeActive: true,
			blueprint:       blueprintDogu(v1, nil, map[string]string{"mainLogLevel": "info"}),
			installed:       installedDogu(nil),
		},
		{
			name:            "active: log level only in dogu CR is no change",
			debugModeActive: true,
			blueprint:       blueprintDogu(v1, nil, nil),
			installed:       installedDogu(map[string]string{"mainLogLevel": "debug"}),
		},
		{
			name:             "active: other mapped value is applied, log level is kept",
			debugModeActive:  true,
			blueprint:        blueprintDogu(v1, nil, map[string]string{"mainLogLevel": "info", "other": "new"}),
			installed:        installedDogu(map[string]string{"mainLogLevel": "debug", "other": "old", "manual": "x"}),
			wantActions:      []Action{ActionUpdateDoguValues},
			wantMappedValues: map[string]string{"mainLogLevel": "debug", "other": "new"},
		},
		{
			name:             "active: other mapped value is applied, log level stays unset",
			debugModeActive:  true,
			blueprint:        blueprintDogu(v1, nil, map[string]string{"mainLogLevel": "info", "other": "new"}),
			installed:        installedDogu(nil),
			wantActions:      []Action{ActionUpdateDoguValues},
			wantMappedValues: map[string]string{"other": "new"},
		},
		{
			name:             "active: values are applied, log level only in dogu CR is kept",
			debugModeActive:  true,
			blueprint:        blueprintDogu(v1, map[string]any{"replicas": float64(2)}, nil),
			installed:        installedDogu(map[string]string{"mainLogLevel": "debug"}),
			wantActions:      []Action{ActionUpdateDoguValues},
			wantMappedValues: map[string]string{"mainLogLevel": "debug"},
		},
		{
			name:             "active: version is upgraded without touching the log level",
			debugModeActive:  true,
			blueprint:        blueprintDogu(v2, nil, map[string]string{"mainLogLevel": "info"}),
			installed:        installedDogu(map[string]string{"mainLogLevel": "debug"}),
			wantActions:      []Action{ActionUpgrade},
			wantMappedValues: map[string]string{"mainLogLevel": "debug"},
		},
		{
			name:             "active: installation uses log level of blueprint",
			debugModeActive:  true,
			blueprint:        blueprintDogu(v1, nil, map[string]string{"mainLogLevel": "info"}),
			wantActions:      []Action{ActionInstall},
			wantMappedValues: map[string]string{"mainLogLevel": "info"},
		},
		{
			name:             "active: migration from v2 uses log level of blueprint",
			debugModeActive:  true,
			blueprint:        blueprintDogu(v1, nil, map[string]string{"mainLogLevel": "info"}),
			installed:        &ecosystem.DoguInstallation{Name: officialNexus, Version: version3211, InstalledVersion: version3211, ApiVersion: ecosystem.DoguApiVersionV2},
			wantActions:      []Action{ActionMigrateToV3},
			wantMappedValues: map[string]string{"mainLogLevel": "info"},
		},
		{
			name:             "inactive: log level of blueprint is applied",
			blueprint:        blueprintDogu(v1, nil, map[string]string{"mainLogLevel": "info"}),
			installed:        installedDogu(map[string]string{"mainLogLevel": "debug"}),
			wantActions:      []Action{ActionUpdateDoguValues},
			wantMappedValues: map[string]string{"mainLogLevel": "info"},
		},
		{
			name:        "inactive: log level only in dogu CR is removed",
			blueprint:   blueprintDogu(v1, nil, nil),
			installed:   installedDogu(map[string]string{"mainLogLevel": "debug"}),
			wantActions: []Action{ActionUpdateDoguValues},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			blueprintMappedValues := maps.Clone(tt.blueprint.MappedValues)
			spec := BlueprintSpec{EffectiveBlueprint: EffectiveBlueprint{Dogus: []Dogu{tt.blueprint}}}
			state := ecosystem.EcosystemState{InstalledDogus: map[cescommons.SimpleName]*ecosystem.DoguInstallation{}}
			if tt.installed != nil {
				state.InstalledDogus[tt.installed.Name.SimpleName] = tt.installed
			}

			err := spec.DetermineStateDiff(state, nil, nil, nil, nil, tt.debugModeActive)

			require.NoError(t, err)
			assert.Equal(t, blueprintMappedValues, spec.EffectiveBlueprint.Dogus[0].MappedValues, "the blueprint itself must not be changed")
			if tt.wantActions == nil {
				assert.Empty(t, spec.StateDiff.DoguDiffs)
				return
			}
			require.Len(t, spec.StateDiff.DoguDiffs, 1)
			assert.Equal(t, tt.wantActions, spec.StateDiff.DoguDiffs[0].NeededActions)
			assert.Equal(t, tt.wantMappedValues, spec.StateDiff.DoguDiffs[0].Expected.MappedValues)
		})
	}
}

func TestBlueprintSpec_MarkBlueprintStopped(t *testing.T) {
	t.Run("should add a blueprint stopped event", func(t *testing.T) {
		// given
		spec := &BlueprintSpec{}
		// when
		spec.MarkBlueprintStopped()
		// then
		require.Len(t, spec.Events, 1)
		assert.Equal(t, BlueprintStoppedEvent{}, spec.Events[0])
	})
}

func TestBlueprintSpec_MarkDogusApplied(t *testing.T) {
	t.Run("should add event if dogus are applied and no error occurred", func(t *testing.T) {
		// given
		spec := &BlueprintSpec{
			StateDiff: StateDiff{
				DoguDiffs: DoguDiffs{{DoguName: "test"}},
			},
		}
		// when
		changed := spec.MarkDogusApplied(true, nil)
		// then
		assert.False(t, changed)
		require.Len(t, spec.Events, 1)
		assert.Equal(t, DogusAppliedEvent{Diffs: DoguDiffs{{DoguName: "test"}}}, spec.Events[0])
		assert.Nil(t, meta.FindStatusCondition(spec.Conditions, ConditionLastApplySucceeded))
	})

	t.Run("should not add event if dogus are not applied and no error occurred", func(t *testing.T) {
		// given
		spec := &BlueprintSpec{}
		// when
		changed := spec.MarkDogusApplied(false, nil)
		// then
		assert.False(t, changed)
		require.Empty(t, spec.Events)
		assert.Nil(t, meta.FindStatusCondition(spec.Conditions, ConditionLastApplySucceeded))
	})

	t.Run("should add event and set condition on error", func(t *testing.T) {
		// given
		spec := &BlueprintSpec{
			StateDiff: StateDiff{
				DoguDiffs: DoguDiffs{{DoguName: "test"}},
			},
		}
		// when
		changed := spec.MarkDogusApplied(true, assert.AnError)
		// then
		assert.True(t, changed)
		require.Len(t, spec.Events, 2)
		assert.Equal(t, DogusAppliedEvent{Diffs: DoguDiffs{{DoguName: "test"}}}, spec.Events[0])
		assert.Equal(t, ExecutionFailedEvent{err: assert.AnError}, spec.Events[1])

		condition := meta.FindStatusCondition(spec.Conditions, ConditionLastApplySucceeded)
		require.NotNil(t, condition)
		assert.Equal(t, metav1.ConditionFalse, condition.Status)
		assert.Equal(t, ReasonLastApplyErrorAtDogus, condition.Reason)
		assert.Equal(t, assert.AnError.Error(), condition.Message)
	})

	t.Run("should not add applied event but set condition on error", func(t *testing.T) {
		// given
		spec := &BlueprintSpec{}
		// when
		changed := spec.MarkDogusApplied(false, assert.AnError)
		// then
		assert.True(t, changed)
		require.Len(t, spec.Events, 1)
		assert.Equal(t, ExecutionFailedEvent{err: assert.AnError}, spec.Events[0])

		condition := meta.FindStatusCondition(spec.Conditions, ConditionLastApplySucceeded)
		require.NotNil(t, condition)
		assert.Equal(t, metav1.ConditionFalse, condition.Status)
		assert.Equal(t, ReasonLastApplyErrorAtDogus, condition.Reason)
		assert.Equal(t, assert.AnError.Error(), condition.Message)
	})

	t.Run("should not change condition if already set", func(t *testing.T) {
		// given
		spec := &BlueprintSpec{
			Conditions: []Condition{
				{
					Type:    ConditionLastApplySucceeded,
					Status:  metav1.ConditionFalse,
					Reason:  ReasonLastApplyErrorAtDogus,
					Message: assert.AnError.Error(),
				},
			},
		}
		// when
		changed := spec.MarkDogusApplied(false, assert.AnError)
		// then
		assert.False(t, changed)
		require.Empty(t, spec.Events)
	})
}
