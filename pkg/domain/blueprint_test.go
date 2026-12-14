package domain

import (
	"testing"

	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	libconfig "github.com/cloudogu/k8s-registry-lib/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var version3_2_1_4 = ecosystem.MustParseDoguVersion("3.2.1-4", ecosystem.DoguApiVersionV2)

func Test_validate_ok(t *testing.T) {
	dogus := []Dogu{
		{Name: officialDogu1, Version: &version3_2_1_0, Absent: true},
		{Name: officialDogu2, Absent: true},
		{Name: officialDogu3, Version: &version3_2_1_0, Absent: false},
		{Name: officialNexus, Version: &version3213},
	}

	blueprint := Blueprint{Dogus: dogus}

	err := blueprint.Validate()

	require.NoError(t, err)
}

func Test_validate_multipleErrors(t *testing.T) {

	dogus := []Dogu{
		{Version: nil},
	}
	blueprint := Blueprint{
		Dogus: dogus,
		Config: Config{
			Global: GlobalConfigEntries{
				{
					Key:    "",
					Absent: true,
				},
			},
		},
	}

	err := blueprint.Validate()

	require.Error(t, err)
	assert.ErrorContains(t, err, "blueprint is invalid")
	assert.ErrorContains(t, err, "dogu is invalid")
	assert.ErrorContains(t, err, "dogu version must not be empty")
	assert.ErrorContains(t, err, `key for global config should not be empty`)
}

func Test_validateDogus_ok(t *testing.T) {
	dogus := []Dogu{
		{Name: officialDogu1, Version: &version3_2_1_4, Absent: true},
		//versionIsOptionalForStateAbsent
		{Name: officialDogu2, Absent: true},
		{Name: officialDogu3, Version: &version3212, Absent: false},
		//StateDefaultsToPresent
		{Name: officialNexus, Version: &version3212},
	}
	blueprint := Blueprint{Dogus: dogus}

	err := blueprint.validateDogus()

	require.NoError(t, err)
}

func Test_validateDogus_multipleErrors(t *testing.T) {
	mounts := []ecosystem.AdditionalMount{
		{
			SourceType: "thisIsNotValid",
		},
	}
	dogus := []Dogu{
		{Name: officialDogu1},
		{Name: officialDogu2, AdditionalMounts: mounts},
	}
	blueprint := Blueprint{Dogus: dogus}

	err := blueprint.validateDogus()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "additional mounts sourceType must be one of 'ConfigMap', 'Secret'")
	assert.Contains(t, err.Error(), "dogu version must not be empty")
}

func Test_validateDoguUniqueness(t *testing.T) {
	dogus := []Dogu{
		{Name: officialDogu1, Version: &version3_2_1_0, Absent: false},
		{Name: officialDogu1, Version: &version3213},
		{Name: officialDogu2, Version: &version3213},
		{Name: officialDogu2, Version: &version3213},
	}

	blueprint := Blueprint{Dogus: dogus}

	err := blueprint.validateDoguUniqueness()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "there are duplicate dogus")
	assert.Contains(t, err.Error(), "dogu1")
	assert.Contains(t, err.Error(), "dogu2")
}

func Test_validateNoConfigForV3Dogus(t *testing.T) {
	versionV3 := ecosystem.MustParseDoguVersion("1.2.3", ecosystem.DoguApiVersionV3)
	value := libconfig.Value("value")
	normalEntry := ConfigEntry{Key: "key", Value: &value}
	sensitiveEntry := ConfigEntry{Key: "secret", Sensitive: true, SecretRef: &SensitiveValueRef{SecretName: "my-secret", SecretKey: "key"}}

	t.Run("config for V3 dogu is invalid", func(t *testing.T) {
		blueprint := Blueprint{
			Dogus:  []Dogu{{Name: officialDogu1, Version: &versionV3, ApiVersion: ecosystem.DoguApiVersionV3}},
			Config: Config{Dogus: DoguConfig{officialDogu1.SimpleName: {normalEntry}}},
		}

		err := blueprint.Validate()

		require.Error(t, err)
		assert.ErrorContains(t, err, "blueprint is invalid")
		assert.ErrorContains(t, err, `config for dogu "dogu1" is not allowed as it is a V3 dogu; configure it via values or mappedValues`)
	})

	t.Run("sensitive config for V3 dogu is invalid", func(t *testing.T) {
		blueprint := Blueprint{
			Dogus:  []Dogu{{Name: officialDogu1, Version: &versionV3, ApiVersion: ecosystem.DoguApiVersionV3}},
			Config: Config{Dogus: DoguConfig{officialDogu1.SimpleName: {sensitiveEntry}}},
		}

		err := blueprint.Validate()

		require.Error(t, err)
		assert.ErrorContains(t, err, `config for dogu "dogu1" is not allowed as it is a V3 dogu`)
	})

	t.Run("config for absent V3 dogu is invalid", func(t *testing.T) {
		blueprint := Blueprint{
			Dogus:  []Dogu{{Name: officialDogu1, Absent: true, ApiVersion: ecosystem.DoguApiVersionV3}},
			Config: Config{Dogus: DoguConfig{officialDogu1.SimpleName: {normalEntry}}},
		}

		err := blueprint.Validate()

		require.Error(t, err)
		assert.ErrorContains(t, err, `config for dogu "dogu1" is not allowed as it is a V3 dogu`)
	})

	t.Run("config for v2 dogu and V3 dogu with values is ok", func(t *testing.T) {
		blueprint := Blueprint{
			Dogus: []Dogu{
				{Name: officialDogu1, Version: &version3213, ApiVersion: ecosystem.DoguApiVersionV2},
				{Name: officialDogu2, Version: &versionV3, ApiVersion: ecosystem.DoguApiVersionV3, Values: map[string]any{"key": "value"}},
			},
			Config: Config{Dogus: DoguConfig{officialDogu1.SimpleName: {normalEntry, sensitiveEntry}}},
		}

		err := blueprint.Validate()

		require.NoError(t, err)
	})

	t.Run("all violations are reported together", func(t *testing.T) {
		blueprint := Blueprint{
			Dogus: []Dogu{
				{Name: officialDogu1, Version: &versionV3, ApiVersion: ecosystem.DoguApiVersionV3},
				{Name: officialDogu2, Version: &versionV3, ApiVersion: ecosystem.DoguApiVersionV3},
				{Name: officialDogu3, Version: &version3213, ApiVersion: ecosystem.DoguApiVersionV2, MappedValues: map[string]string{"key": "value"}},
			},
			Config: Config{Dogus: DoguConfig{
				officialDogu1.SimpleName: {normalEntry},
				officialDogu2.SimpleName: {sensitiveEntry},
			}},
		}

		err := blueprint.Validate()

		require.Error(t, err)
		assert.ErrorContains(t, err, `values and mappedValues are only allowed for V3 dogus (dogu "official/dogu3" has doguApiVersion v2)`)
		assert.ErrorContains(t, err, `config for dogu "dogu1" is not allowed as it is a V3 dogu`)
		assert.ErrorContains(t, err, `config for dogu "dogu2" is not allowed as it is a V3 dogu`)
	})
}
