package domain

import (
	"testing"

	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
