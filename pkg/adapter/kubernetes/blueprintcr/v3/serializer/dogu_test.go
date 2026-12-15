package serializer

import (
	"fmt"
	"math"
	"testing"

	bpv3 "github.com/cloudogu/k8s-blueprint-lib/v3/api/v3"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/utils/ptr"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"

	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
)

var (
	wrongVersion        = "1."
	rewriteTarget       = "/"
	additionalConfig    = "additional"
	volumeSize          = resource.MustParse("1Gi")
	volumeSizeString    = volumeSize.String()
	storageClassName    = "example-storage-class"
	proxyBodySize       = resource.MustParse("1G")
	proxyBodySizeString = proxyBodySize.String()
	subfolder           = "subfolder"
	subfolder2          = "secsubfolder"
)

func TestConvertDogus(t *testing.T) {
	type args struct {
		dogus []bpv3.Dogu
	}

	wrongVolumeSize := "1GIE"

	tests := []struct {
		name    string
		args    args
		want    []domain.Dogu
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name:    "nil",
			args:    args{dogus: nil},
			want:    nil,
			wantErr: assert.NoError,
		},
		{
			name:    "empty list",
			args:    args{dogus: []bpv3.Dogu{}},
			want:    nil,
			wantErr: assert.NoError,
		},
		{
			name:    "normal dogu",
			args:    args{dogus: []bpv3.Dogu{{Name: "official/postgres", Version: ptr.To(version3211.String()), Absent: &falseVar}}},
			want:    []domain.Dogu{{Name: cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"}, ApiVersion: ecosystem.DoguApiVersionV2, Version: &version3211, Absent: false}},
			wantErr: assert.NoError,
		},
		{
			name:    "absent dogu",
			args:    args{dogus: []bpv3.Dogu{{Name: "official/postgres", Absent: &trueVar}}},
			want:    []domain.Dogu{{Name: cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"}, ApiVersion: ecosystem.DoguApiVersionV2, Absent: true}},
			wantErr: assert.NoError,
		},
		{
			name:    "dogu with max proxy body size",
			args:    args{dogus: []bpv3.Dogu{{Name: "official/postgres", Version: ptr.To(version3211.String()), Absent: &falseVar, PlatformConfig: &bpv3.PlatformConfig{}}}},
			want:    []domain.Dogu{{Name: cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"}, ApiVersion: ecosystem.DoguApiVersionV2, Version: &version3211, Absent: false}},
			wantErr: assert.NoError,
		},
		{
			name:    "dogu with proxy rewrite target",
			args:    args{dogus: []bpv3.Dogu{{Name: "official/postgres", Version: ptr.To(version3211.String()), Absent: &falseVar, PlatformConfig: &bpv3.PlatformConfig{}}}},
			want:    []domain.Dogu{{Name: cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"}, ApiVersion: ecosystem.DoguApiVersionV2, Version: &version3211, Absent: false}},
			wantErr: assert.NoError,
		},
		{
			name:    "dogu with proxy additional config",
			args:    args{dogus: []bpv3.Dogu{{Name: "official/postgres", Version: ptr.To(version3211.String()), Absent: &falseVar, PlatformConfig: &bpv3.PlatformConfig{}}}},
			want:    []domain.Dogu{{Name: cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"}, ApiVersion: ecosystem.DoguApiVersionV2, Version: &version3211, Absent: false}},
			wantErr: assert.NoError,
		},
		{
			name:    "dogu with min volume size",
			args:    args{dogus: []bpv3.Dogu{{Name: "official/postgres", Version: ptr.To(version3211.String()), PlatformConfig: &bpv3.PlatformConfig{ResourceConfig: &bpv3.ResourceConfig{MinVolumeSize: &volumeSizeString, StorageClassName: &storageClassName}}}}},
			want:    []domain.Dogu{{Name: cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"}, ApiVersion: ecosystem.DoguApiVersionV2, Version: &version3211, Absent: false, MinVolumeSize: &volumeSize, StorageClassName: &storageClassName}},
			wantErr: assert.NoError,
		},
		{
			name:    "dogu with invalid volume size",
			args:    args{dogus: []bpv3.Dogu{{Name: "official/postgres", Version: ptr.To(version3211.String()), PlatformConfig: &bpv3.PlatformConfig{ResourceConfig: &bpv3.ResourceConfig{MinVolumeSize: &wrongVolumeSize}}}}},
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name:    "no namespace",
			args:    args{dogus: []bpv3.Dogu{{Name: "postgres", Version: ptr.To(version3211.String())}}},
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name:    "unparsable version",
			args:    args{dogus: []bpv3.Dogu{{Name: "official/postgres", Version: &wrongVersion}}},
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name:    "unknown dogu api version",
			args:    args{dogus: []bpv3.Dogu{{Name: "official/postgres", Version: ptr.To("1.0.0"), DoguApiVersion: ptr.To(bpv3.DoguApiVersion("v4"))}}},
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name:    "explicit v2 dogu",
			args:    args{dogus: []bpv3.Dogu{{Name: "official/postgres", Version: ptr.To(version3211.String()), DoguApiVersion: ptr.To(bpv3.DoguApiVersionV2)}}},
			want:    []domain.Dogu{{Name: cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"}, ApiVersion: ecosystem.DoguApiVersionV2, Version: &version3211}},
			wantErr: assert.NoError,
		},
		{
			name:    "v3 dogu with dev version",
			args:    args{dogus: []bpv3.Dogu{{Name: "official/postgres", Version: ptr.To("0.0.1-dev.20261210123456"), DoguApiVersion: ptr.To(bpv3.DoguApiVersionV3)}}},
			want:    []domain.Dogu{{Name: cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"}, ApiVersion: ecosystem.DoguApiVersionV3, Version: ptr.To(ecosystem.MustParseDoguVersion("0.0.1-dev.20261210123456", ecosystem.DoguApiVersionV3))}},
			wantErr: assert.NoError,
		},
		{
			name:    "v3 dogu with prerelease version",
			args:    args{dogus: []bpv3.Dogu{{Name: "official/postgres", Version: ptr.To("1.0.0-rc.1"), DoguApiVersion: ptr.To(bpv3.DoguApiVersionV3)}}},
			want:    []domain.Dogu{{Name: cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"}, ApiVersion: ecosystem.DoguApiVersionV3, Version: ptr.To(ecosystem.MustParseDoguVersion("1.0.0-rc.1", ecosystem.DoguApiVersionV3))}},
			wantErr: assert.NoError,
		},
		{
			name:    "v2 dogu with dev version",
			args:    args{dogus: []bpv3.Dogu{{Name: "official/postgres", Version: ptr.To("0.0.1-dev.20261210123456")}}},
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name: "v3 dogu with values and mapped values",
			args: args{dogus: []bpv3.Dogu{{
				Name:           "official/postgres",
				Version:        ptr.To("1.0.0"),
				DoguApiVersion: ptr.To(bpv3.DoguApiVersionV3),
				Values:         &apiextensionsv1.JSON{Raw: []byte(`{"replicas":2,"resources":{"limits":{"memory":"1Gi"}},"hosts":["a","b"]}`)},
				MappedValues:   map[string]string{"logLevel": "debug"},
			}}},
			want: []domain.Dogu{{
				Name:       cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"},
				ApiVersion: ecosystem.DoguApiVersionV3,
				Version:    ptr.To(ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3)),
				Values: map[string]any{
					"replicas":  float64(2),
					"resources": map[string]any{"limits": map[string]any{"memory": "1Gi"}},
					"hosts":     []any{"a", "b"},
				},
				MappedValues: map[string]string{"logLevel": "debug"},
			}},
			wantErr: assert.NoError,
		},
		{
			name: "null values are nil",
			args: args{dogus: []bpv3.Dogu{{
				Name:           "official/postgres",
				Version:        ptr.To("1.0.0"),
				DoguApiVersion: ptr.To(bpv3.DoguApiVersionV3),
				Values:         &apiextensionsv1.JSON{Raw: []byte(`null`)},
			}}},
			want: []domain.Dogu{{
				Name:       cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"},
				ApiVersion: ecosystem.DoguApiVersionV3,
				Version:    ptr.To(ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3)),
			}},
			wantErr: assert.NoError,
		},
		{
			name: "values that are not a json object",
			args: args{dogus: []bpv3.Dogu{{
				Name:           "official/postgres",
				Version:        ptr.To("1.0.0"),
				DoguApiVersion: ptr.To(bpv3.DoguApiVersionV3),
				Values:         &apiextensionsv1.JSON{Raw: []byte(`[1,2]`)},
			}}},
			want: nil,
			wantErr: func(t assert.TestingT, err error, i ...interface{}) bool {
				return assert.ErrorContains(t, err, `could not parse values of target dogu "official/postgres"`, i...)
			},
		},
		{
			name: "should convert additionalMounts",
			args: args{dogus: []bpv3.Dogu{{
				Name:    "official/postgres",
				Version: ptr.To(version3211.String()),
				PlatformConfig: &bpv3.PlatformConfig{
					AdditionalMountsConfig: []bpv3.AdditionalMount{
						{
							SourceType: bpv3.DataSourceConfigMap,
							Name:       "configMap",
							Volume:     "volume",
							Subfolder:  &subfolder,
						},
						{
							SourceType: bpv3.DataSourceSecret,
							Name:       "sec",
							Volume:     "secvolume",
							Subfolder:  &subfolder2,
						},
					},
				},
			}}},
			want: []domain.Dogu{{
				Name:       cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"},
				ApiVersion: ecosystem.DoguApiVersionV2,
				Version:    &version3211,
				Absent:     false,
				AdditionalMounts: []ecosystem.AdditionalMount{
					{
						SourceType: ecosystem.DataSourceConfigMap,
						Name:       "configMap",
						Volume:     "volume",
						Subfolder:  subfolder,
					},
					{
						SourceType: ecosystem.DataSourceSecret,
						Name:       "sec",
						Volume:     "secvolume",
						Subfolder:  subfolder2,
					},
				}}},
			wantErr: assert.NoError,
		},
		{
			name: "should return nil slice if dogu contains an nil slice",
			args: args{dogus: []bpv3.Dogu{{
				Name:    "official/postgres",
				Version: ptr.To(version3211.String()),
				PlatformConfig: &bpv3.PlatformConfig{
					AdditionalMountsConfig: nil,
				},
			}}},
			want: []domain.Dogu{{
				Name:             cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"},
				ApiVersion:       ecosystem.DoguApiVersionV2,
				Version:          &version3211,
				Absent:           false,
				AdditionalMounts: nil,
			}},
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ConvertDogus(tt.args.dogus)
			if !tt.wantErr(t, err, fmt.Sprintf("ConvertDogus(%v)", tt.args.dogus)) {
				return
			}
			assert.Equalf(t, tt.want, got, "ConvertDogus(%v)", tt.args.dogus)
		})
	}
}

func TestConvertDogus_platformConfigForV3Dogu(t *testing.T) {
	// The platformConfig of V3 dogus is converted like for v2 dogus. It is rejected by the static validation of the domain,
	// so that the blueprint gets an invalid condition instead of failing to load.
	v3 := ptr.To(bpv3.DoguApiVersionV3)
	versionV3 := ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3)
	tests := []struct {
		name           string
		platformConfig *bpv3.PlatformConfig
		want           domain.Dogu
	}{
		{
			name:           "empty platformConfig",
			platformConfig: &bpv3.PlatformConfig{},
			want:           domain.Dogu{},
		},
		{
			name:           "reverseProxy is not part of the domain",
			platformConfig: &bpv3.PlatformConfig{ReverseProxyConfig: &bpv3.ReverseProxyConfig{RewriteTarget: &rewriteTarget}},
			want:           domain.Dogu{},
		},
		{
			name:           "resource",
			platformConfig: &bpv3.PlatformConfig{ResourceConfig: &bpv3.ResourceConfig{MinVolumeSize: &volumeSizeString, StorageClassName: &storageClassName}},
			want:           domain.Dogu{MinVolumeSize: &volumeSize, StorageClassName: &storageClassName},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dogus := []bpv3.Dogu{{
				Name:           "official/postgres",
				DoguApiVersion: v3,
				Version:        ptr.To("1.0.0"),
				PlatformConfig: tt.platformConfig,
			}}

			got, err := ConvertDogus(dogus)

			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Equal(t, tt.want.MinVolumeSize, got[0].MinVolumeSize)
			assert.Equal(t, tt.want.StorageClassName, got[0].StorageClassName)
			assert.Equal(t, ecosystem.DoguApiVersionV3, got[0].ApiVersion)
			assert.Equal(t, &versionV3, got[0].Version)
		})
	}

	t.Run("platformConfig for v2 dogu is still allowed", func(t *testing.T) {
		dogus := []bpv3.Dogu{{
			Name:           "official/postgres",
			Version:        ptr.To(version3211.String()),
			PlatformConfig: &bpv3.PlatformConfig{ReverseProxyConfig: &bpv3.ReverseProxyConfig{RewriteTarget: &rewriteTarget}},
		}}

		_, err := ConvertDogus(dogus)

		require.NoError(t, err)
	})
}

func TestConvertMaskDogus(t *testing.T) {
	type args struct {
		dogus []bpv3.MaskDogu
	}
	tests := []struct {
		name    string
		args    args
		want    []domain.MaskDogu
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name:    "nil",
			args:    args{dogus: nil},
			want:    nil,
			wantErr: assert.NoError,
		},
		{
			name:    "empty list",
			args:    args{dogus: []bpv3.MaskDogu{}},
			want:    nil,
			wantErr: assert.NoError,
		},
		{
			name:    "normal dogu",
			args:    args{dogus: []bpv3.MaskDogu{{Name: "official/postgres", Version: ptr.To(version3211.String()), Absent: &falseVar}}},
			want:    []domain.MaskDogu{{Name: cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"}, Version: &version3211, Absent: false}},
			wantErr: assert.NoError,
		},
		{
			name:    "absent dogu",
			args:    args{dogus: []bpv3.MaskDogu{{Name: "official/postgres", Absent: &trueVar}}},
			want:    []domain.MaskDogu{{Name: cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"}, Absent: true}},
			wantErr: assert.NoError,
		},
		{
			name:    "no namespace",
			args:    args{dogus: []bpv3.MaskDogu{{Name: "postgres", Version: ptr.To(version3211.String())}}},
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name:    "unparsable version",
			args:    args{dogus: []bpv3.MaskDogu{{Name: "official/postgres", Version: &wrongVersion}}},
			want:    nil,
			wantErr: assert.Error,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ConvertMaskDogus(tt.args.dogus, nil)
			if !tt.wantErr(t, err, fmt.Sprintf("ConvertMaskDogus(%v)", tt.args.dogus)) {
				return
			}
			assert.Equalf(t, tt.want, got, "ConvertMaskDogus(%v)", tt.args.dogus)
		})
	}
}

func TestConvertToDoguDTOs(t *testing.T) {
	type args struct {
		dogus []domain.Dogu
	}
	tests := []struct {
		name string
		args args
		want []bpv3.Dogu
	}{
		{
			name: "nil",
			args: args{},
			want: []bpv3.Dogu{},
		},
		{
			name: "empty list",
			args: args{dogus: []domain.Dogu{}},
			want: []bpv3.Dogu{},
		},
		{
			name: "ok",
			args: args{dogus: []domain.Dogu{{
				Name:             cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"},
				Version:          &version3211,
				Absent:           false,
				MinVolumeSize:    &volumeSize,
				StorageClassName: &storageClassName,
			}}},
			want: []bpv3.Dogu{{Name: "official/postgres", DoguApiVersion: ptr.To(bpv3.DoguApiVersionV2), Version: ptr.To(version3211.String()), Absent: &falseVar, PlatformConfig: &bpv3.PlatformConfig{ResourceConfig: &bpv3.ResourceConfig{MinVolumeSize: &volumeSizeString, StorageClassName: &storageClassName}}}},
		},
		{
			name: "additionalMountsConfig",
			args: args{dogus: []domain.Dogu{{
				Name:             cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"},
				Version:          &version3211,
				Absent:           false,
				MinVolumeSize:    &volumeSize,
				StorageClassName: &storageClassName,
				AdditionalMounts: []ecosystem.AdditionalMount{
					{
						SourceType: ecosystem.DataSourceConfigMap,
						Name:       "configMap",
						Volume:     "volume",
						Subfolder:  subfolder,
					},
					{
						SourceType: ecosystem.DataSourceSecret,
						Name:       "sec",
						Volume:     "secvolume",
						Subfolder:  subfolder2,
					},
				},
			}}},
			want: []bpv3.Dogu{{
				Name:           "official/postgres",
				DoguApiVersion: ptr.To(bpv3.DoguApiVersionV2),
				Version:        ptr.To(version3211.String()),
				Absent:         &falseVar,
				PlatformConfig: &bpv3.PlatformConfig{
					ResourceConfig: &bpv3.ResourceConfig{MinVolumeSize: &volumeSizeString, StorageClassName: &storageClassName},
					AdditionalMountsConfig: []bpv3.AdditionalMount{
						{
							SourceType: bpv3.DataSourceConfigMap,
							Name:       "configMap",
							Volume:     "volume",
							Subfolder:  &subfolder,
						},
						{
							SourceType: bpv3.DataSourceSecret,
							Name:       "sec",
							Volume:     "secvolume",
							Subfolder:  &subfolder2,
						},
					},
				}}},
		},
		{
			name: "should return nil slice if dogu contains an nil slice",
			args: args{dogus: []domain.Dogu{{
				Name:             cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"},
				Version:          &version3211,
				Absent:           false,
				MinVolumeSize:    &volumeSize,
				StorageClassName: &storageClassName,
				AdditionalMounts: nil,
			}}},
			want: []bpv3.Dogu{{
				Name:           "official/postgres",
				DoguApiVersion: ptr.To(bpv3.DoguApiVersionV2),
				Version:        ptr.To(version3211.String()),
				Absent:         &falseVar,
				PlatformConfig: &bpv3.PlatformConfig{
					ResourceConfig:         &bpv3.ResourceConfig{MinVolumeSize: &volumeSizeString, StorageClassName: &storageClassName},
					AdditionalMountsConfig: nil,
				}}},
		},
		{
			name: "v3 dogu with values and mapped values",
			args: args{dogus: []domain.Dogu{{
				Name:         cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"},
				ApiVersion:   ecosystem.DoguApiVersionV3,
				Version:      ptr.To(ecosystem.MustParseDoguVersion("1.0.0-dev.3+abc", ecosystem.DoguApiVersionV3)),
				Values:       map[string]any{"replicas": float64(2)},
				MappedValues: map[string]string{"logLevel": "debug"},
			}}},
			want: []bpv3.Dogu{{
				Name:           "official/postgres",
				DoguApiVersion: ptr.To(bpv3.DoguApiVersionV3),
				Version:        ptr.To("1.0.0-dev.3+abc"),
				Absent:         &falseVar,
				Values:         &apiextensionsv1.JSON{Raw: []byte(`{"replicas":2}`)},
				MappedValues:   map[string]string{"logLevel": "debug"},
			}},
		},
		{
			name: "empty values and mapped values are omitted",
			args: args{dogus: []domain.Dogu{{
				Name:         cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"},
				ApiVersion:   ecosystem.DoguApiVersionV3,
				Version:      ptr.To(ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3)),
				Values:       map[string]any{},
				MappedValues: map[string]string{},
			}}},
			want: []bpv3.Dogu{{
				Name:           "official/postgres",
				DoguApiVersion: ptr.To(bpv3.DoguApiVersionV3),
				Version:        ptr.To("1.0.0"),
				Absent:         &falseVar,
			}},
		},
		{
			name: "missing api version is written as v2",
			args: args{dogus: []domain.Dogu{{
				Name:    cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"},
				Version: &version3211,
			}}},
			want: []bpv3.Dogu{{
				Name:           "official/postgres",
				DoguApiVersion: ptr.To(bpv3.DoguApiVersionV2),
				Version:        ptr.To(version3211.String()),
				Absent:         &falseVar,
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ConvertToDoguDTOs(tt.args.dogus)
			require.NoError(t, err)
			assert.Equalf(t, tt.want, got, "ConvertToDoguDTOs(%v)", tt.args.dogus)
		})
	}
}

func TestConvertToDoguDTOs_unserializableValues(t *testing.T) {
	dogus := []domain.Dogu{{
		Name:       cescommons.QualifiedName{Namespace: "official", SimpleName: "postgres"},
		ApiVersion: ecosystem.DoguApiVersionV3,
		Version:    ptr.To(ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3)),
		Values:     map[string]any{"invalid": math.NaN()},
	}}

	_, err := ConvertToDoguDTOs(dogus)

	assert.ErrorContains(t, err, `could not serialize values of dogu "official/postgres"`)
}

func TestConvertDogus_roundtrip(t *testing.T) {
	t.Run("v3 dogu with nested values survives dto -> domain -> dto", func(t *testing.T) {
		given := []bpv3.Dogu{{
			Name:           "official/postgres",
			DoguApiVersion: ptr.To(bpv3.DoguApiVersionV3),
			Version:        ptr.To("0.0.1-dev.20261210123456"),
			Absent:         &falseVar,
			Values: &apiextensionsv1.JSON{Raw: []byte(`{
				"replicas": 2,
				"ratio": 0.5,
				"enabled": true,
				"resources": {"limits": {"memory": "1Gi"}},
				"hosts": ["a", {"name": "b"}],
				"nothing": null
			}`)},
			MappedValues: map[string]string{"logLevel": "debug", "admin/group": "admins"},
		}}

		domainDogus, err := ConvertDogus(given)
		require.NoError(t, err)
		got, err := ConvertToDoguDTOs(domainDogus)
		require.NoError(t, err)

		require.Len(t, got, 1)
		assert.JSONEq(t, string(given[0].Values.Raw), string(got[0].Values.Raw))
		got[0].Values, given[0].Values = nil, nil
		assert.Equal(t, given, got)
	})
}
