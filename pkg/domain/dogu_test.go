package domain

import (
	"testing"

	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/resource"
)

var (
	version123 = ecosystem.MustParseDoguVersion("1.2.3-4", ecosystem.DoguApiVersionV2)
)

func Test_TargetDogu_validate_errorOnMissingVersionForPresentDogu(t *testing.T) {
	dogu := Dogu{Name: officialDogu1, Absent: false}

	err := dogu.validate()

	require.NotNil(t, err)
	assert.Contains(t, err.Error(), "dogu version must not be empty")
}

func Test_TargetDogu_validate_missingVersionOkayForAbsentDogu(t *testing.T) {
	dogu := Dogu{Name: officialDogu1, Absent: true}

	err := dogu.validate()

	require.Nil(t, err)
}

func Test_TargetDogu_validate_defaultToPresentState(t *testing.T) {
	dogu := Dogu{Name: officialDogu1, Version: &version123}

	err := dogu.validate()

	require.Nil(t, err)
	assert.False(t, dogu.Absent)
}

func Test_TargetDogu_validate_AdditionalMounts(t *testing.T) {
	t.Run("additionalMounts ok", func(t *testing.T) {
		// given
		dogu := Dogu{Name: officialDogu1, Version: &version123, AdditionalMounts: []ecosystem.AdditionalMount{
			{
				SourceType: ecosystem.DataSourceConfigMap,
				Name:       "html-config",
				Volume:     "customhtml",
				Subfolder:  subfolder,
			},
		}}
		// when
		err := dogu.validate()
		// then
		require.NoError(t, err)
	})

	t.Run("unknown sourceType", func(t *testing.T) {
		// given
		dogu := Dogu{Name: officialDogu1, Version: &version123, AdditionalMounts: []ecosystem.AdditionalMount{
			{
				SourceType: "unsupportedType",
				Name:       "html-config",
				Volume:     "customhtml",
				Subfolder:  subfolder,
			},
		}}
		// when
		err := dogu.validate()
		// then
		require.Error(t, err)
		require.ErrorContains(t, err, "dogu is invalid: dogu additional mounts sourceType must be one of 'ConfigMap', 'Secret': official/dogu1")
	})

	t.Run("subfolder is no relative path", func(t *testing.T) {
		// given
		absoluteSubfolder := "/test"
		dogu := Dogu{Name: officialDogu1, Version: &version123, AdditionalMounts: []ecosystem.AdditionalMount{
			{
				SourceType: ecosystem.DataSourceConfigMap,
				Name:       "html-config",
				Volume:     "customhtml",
				Subfolder:  absoluteSubfolder,
			},
		}}
		// when
		err := dogu.validate()
		// then
		require.Error(t, err)
		require.ErrorContains(t, err, "dogu is invalid: dogu additional mounts Subfolder must be a relative path : official/dogu1")
	})

}

func Test_TargetDogu_validate_valuesOnlyAllowedForV3(t *testing.T) {
	versionV3 := ecosystem.MustParseDoguVersion("1.2.3", ecosystem.DoguApiVersionV3)
	volumeSize := resource.MustParse("2Gi")
	storageClass := "fast"
	mounts := []ecosystem.AdditionalMount{{SourceType: ecosystem.DataSourceConfigMap, Name: "html-config", Volume: "customhtml"}}

	tests := []struct {
		name    string
		dogu    Dogu
		wantErr string
	}{
		{
			name:    "v2 with values",
			dogu:    Dogu{Name: officialDogu1, Version: &version123, ApiVersion: ecosystem.DoguApiVersionV2, Values: map[string]any{"key": "value"}},
			wantErr: `values and mappedValues are only allowed for V3 dogus (dogu "official/dogu1" has doguApiVersion v2)`,
		},
		{
			name:    "v2 with mappedValues",
			dogu:    Dogu{Name: officialDogu1, Version: &version123, ApiVersion: ecosystem.DoguApiVersionV2, MappedValues: map[string]string{"key": "value"}},
			wantErr: `values and mappedValues are only allowed for V3 dogus (dogu "official/dogu1" has doguApiVersion v2)`,
		},
		{
			name:    "absent v2 with values",
			dogu:    Dogu{Name: officialDogu1, Absent: true, ApiVersion: ecosystem.DoguApiVersionV2, Values: map[string]any{"key": "value"}},
			wantErr: `values and mappedValues are only allowed for V3 dogus`,
		},
		{
			name: "V3 with values and mappedValues",
			dogu: Dogu{Name: officialDogu1, Version: &versionV3, ApiVersion: ecosystem.DoguApiVersionV3,
				Values: map[string]any{"key": "value"}, MappedValues: map[string]string{"key": "value"}},
		},
		{
			name: "v2 with platformConfig",
			dogu: Dogu{Name: officialDogu1, Version: &version123, ApiVersion: ecosystem.DoguApiVersionV2,
				MinVolumeSize: &volumeSize, StorageClassName: &storageClass, AdditionalMounts: mounts},
		},
		{
			name: "v2 with empty values",
			dogu: Dogu{Name: officialDogu1, Version: &version123, ApiVersion: ecosystem.DoguApiVersionV2,
				Values: map[string]any{}, MappedValues: map[string]string{}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.dogu.validate()

			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.ErrorContains(t, err, "dogu is invalid")
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func Test_TargetDogu_validate_platformConfigOnlyAllowedForV2(t *testing.T) {
	versionV3 := ecosystem.MustParseDoguVersion("1.2.3", ecosystem.DoguApiVersionV3)
	volumeSize := resource.MustParse("2Gi")
	storageClass := "fast"
	mounts := []ecosystem.AdditionalMount{{SourceType: ecosystem.DataSourceConfigMap, Name: "html-config", Volume: "customhtml"}}
	const wantErr = `platformConfig is not allowed for V3 dogu "official/dogu1"; configure it via values or mappedValues`

	tests := []struct {
		name    string
		dogu    Dogu
		wantErr bool
	}{
		{
			name:    "V3 with minVolumeSize",
			dogu:    Dogu{Name: officialDogu1, Version: &versionV3, ApiVersion: ecosystem.DoguApiVersionV3, MinVolumeSize: &volumeSize},
			wantErr: true,
		},
		{
			name:    "V3 with storageClassName",
			dogu:    Dogu{Name: officialDogu1, Version: &versionV3, ApiVersion: ecosystem.DoguApiVersionV3, StorageClassName: &storageClass},
			wantErr: true,
		},
		{
			name:    "V3 with additionalMounts",
			dogu:    Dogu{Name: officialDogu1, Version: &versionV3, ApiVersion: ecosystem.DoguApiVersionV3, AdditionalMounts: mounts},
			wantErr: true,
		},
		{
			name:    "absent V3 with storageClassName",
			dogu:    Dogu{Name: officialDogu1, Absent: true, ApiVersion: ecosystem.DoguApiVersionV3, StorageClassName: &storageClass},
			wantErr: true,
		},
		{
			name: "V3 without platformConfig",
			dogu: Dogu{Name: officialDogu1, Version: &versionV3, ApiVersion: ecosystem.DoguApiVersionV3, AdditionalMounts: []ecosystem.AdditionalMount{}},
		},
		{
			name: "v2 with platformConfig",
			dogu: Dogu{Name: officialDogu1, Version: &version123, ApiVersion: ecosystem.DoguApiVersionV2,
				MinVolumeSize: &volumeSize, StorageClassName: &storageClass, AdditionalMounts: mounts},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.dogu.validate()

			if !tt.wantErr {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.ErrorContains(t, err, "dogu is invalid")
			assert.ErrorContains(t, err, wantErr)
		})
	}
}

func Test_valuesEqual(t *testing.T) {
	tests := []struct {
		name string
		a    map[string]any
		b    map[string]any
		want bool
	}{
		{name: "both nil", a: nil, b: nil, want: true},
		{name: "nil and empty", a: nil, b: map[string]any{}, want: true},
		{name: "empty and nil", a: map[string]any{}, b: nil, want: true},
		{name: "nil and filled", a: nil, b: map[string]any{"a": "b"}, want: false},
		{
			name: "nested equal",
			a:    map[string]any{"replicas": float64(2), "resources": map[string]any{"limits": map[string]any{"memory": "1Gi"}}, "hosts": []any{"a", "b"}},
			b:    map[string]any{"replicas": float64(2), "resources": map[string]any{"limits": map[string]any{"memory": "1Gi"}}, "hosts": []any{"a", "b"}},
			want: true,
		},
		{
			name: "nested value differs",
			a:    map[string]any{"resources": map[string]any{"limits": map[string]any{"memory": "1Gi"}}},
			b:    map[string]any{"resources": map[string]any{"limits": map[string]any{"memory": "2Gi"}}},
			want: false,
		},
		{
			name: "list order differs",
			a:    map[string]any{"hosts": []any{"a", "b"}},
			b:    map[string]any{"hosts": []any{"b", "a"}},
			want: false,
		},
		{
			name: "additional key",
			a:    map[string]any{"a": "b"},
			b:    map[string]any{"a": "b", "c": "d"},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, valuesEqual(tt.a, tt.b))
		})
	}
}

func Test_mappedValuesEqual(t *testing.T) {
	tests := []struct {
		name string
		a    map[string]string
		b    map[string]string
		want bool
	}{
		{name: "both nil", a: nil, b: nil, want: true},
		{name: "nil and empty", a: nil, b: map[string]string{}, want: true},
		{name: "nil and filled", a: nil, b: map[string]string{"a": "b"}, want: false},
		{name: "equal", a: map[string]string{"a": "b"}, b: map[string]string{"a": "b"}, want: true},
		{name: "value differs", a: map[string]string{"a": "b"}, b: map[string]string{"a": "c"}, want: false},
		{name: "additional key", a: map[string]string{"a": "b"}, b: map[string]string{"a": "b", "c": "d"}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, mappedValuesEqual(tt.a, tt.b))
		})
	}
}

func TestDogu_CanSwitchApiVersionFrom(t *testing.T) {
	v2, v3 := ecosystem.DoguApiVersionV2, ecosystem.DoguApiVersionV3
	tests := []struct {
		name      string
		dogu      Dogu
		installed ecosystem.DoguApiVersion
		want      bool
	}{
		{name: "same version", dogu: Dogu{ApiVersion: v3}, installed: v3, want: true},
		{name: "unset versions default to v2", dogu: Dogu{ApiVersion: ""}, installed: v2, want: true},
		{name: "migration of present dogu from v2 to v3", dogu: Dogu{ApiVersion: v3}, installed: v2, want: true},
		{name: "migration of present dogu from unset to v3", dogu: Dogu{ApiVersion: v3}, installed: "", want: true},
		{name: "no switch from v3 to v2", dogu: Dogu{ApiVersion: v2}, installed: v3, want: false},
		{name: "absent dogu with same version", dogu: Dogu{ApiVersion: v2, Absent: true}, installed: v2, want: true},
		{name: "absent dogu cannot migrate from v2 to v3", dogu: Dogu{ApiVersion: v3, Absent: true}, installed: v2, want: false},
		{name: "absent dogu cannot switch from v3 to v2", dogu: Dogu{ApiVersion: v2, Absent: true}, installed: v3, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.dogu.CanSwitchApiVersionFrom(tt.installed))
		})
	}
}
