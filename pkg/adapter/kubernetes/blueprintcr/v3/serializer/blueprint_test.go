package serializer

import (
	"fmt"
	"testing"

	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"github.com/cloudogu/k8s-registry-lib/config"
	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"

	crd "github.com/cloudogu/k8s-blueprint-lib/v3/api/v3"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain"
)

var (
	version3211 = ecosystem.MustParseDoguVersion("3.2.1-1", ecosystem.DoguApiVersionV2)
	version3212 = ecosystem.MustParseDoguVersion("3.2.1-2", ecosystem.DoguApiVersionV2)
	version1233 = ecosystem.MustParseDoguVersion("1.2.3-3", ecosystem.DoguApiVersionV2)
)

var (
	trueVar  = true
	falseVar = false
)

func TestConvertToBlueprintDTO(t *testing.T) {
	t.Run("convert dogus", func(t *testing.T) {
		dogus := []domain.Dogu{
			{Name: cescommons.QualifiedName{Namespace: "official", SimpleName: "dogu1"}, Version: &version3211, Absent: true},
			{Name: cescommons.QualifiedName{Namespace: "premium", SimpleName: "dogu3"}, Version: &version3212, Absent: false},
		}
		blueprint := domain.EffectiveBlueprint{
			Dogus: dogus,
		}

		//when
		blueprintV2, err := ConvertToBlueprintDTO(blueprint)

		//then
		require.NoError(t, err)
		convertedDogus := []crd.Dogu{
			{Name: "official/dogu1", DoguApiVersion: ptr.To(crd.DoguApiVersionV2), Version: ptr.To(version3211.String()), Absent: &trueVar},
			{Name: "premium/dogu3", DoguApiVersion: ptr.To(crd.DoguApiVersionV2), Version: ptr.To(version3212.String()), Absent: &falseVar},
		}
		expectedManifest := crd.BlueprintManifest{
			Dogus: convertedDogus,
		}
		assert.Empty(t, cmp.Diff(expectedManifest, blueprintV2))
	})

	t.Run("convert config", func(t *testing.T) {
		value42 := "42"
		blueprint := domain.EffectiveBlueprint{
			Config: domain.Config{
				Dogus: map[cescommons.SimpleName]domain.DoguConfigEntries{
					"my-dogu": {
						{
							Key:   "config",
							Value: (*config.Value)(&value42),
						},
						{
							Key:       "sensitive-config",
							Sensitive: true,
							SecretRef: &domain.SensitiveValueRef{
								SecretName: "mySecret",
								SecretKey:  "myKey",
							},
						},
						{
							Key: "configmap-config",
							ConfigRef: &domain.ConfigValueRef{
								ConfigMapName: "myConfigMap",
								ConfigMapKey:  "myKey",
							},
						},
					},
				},
				Global: domain.GlobalConfigEntries{
					{
						Key:    "test/key",
						Absent: true,
					},
				},
			},
		}
		blueprintV2, err := ConvertToBlueprintDTO(blueprint)
		require.NoError(t, err)

		expectedManifest := crd.BlueprintManifest{
			Dogus: []crd.Dogu{},
			Config: &crd.Config{
				Dogus: map[string][]crd.ConfigEntry{
					"my-dogu": {
						crd.ConfigEntry{
							Key:   "config",
							Value: &value42,
						},
						crd.ConfigEntry{
							Key:       "sensitive-config",
							Sensitive: &trueVar,
							SecretRef: &crd.Reference{
								Name: "mySecret",
								Key:  "myKey",
							},
						},
						crd.ConfigEntry{
							Key: "configmap-config",
							ConfigRef: &crd.Reference{
								Name: "myConfigMap",
								Key:  "myKey",
							},
						},
					},
				},
				Global: []crd.ConfigEntry{
					{
						Key:    "test/key",
						Absent: &trueVar,
					},
				},
			},
		}
		assert.Empty(t, cmp.Diff(expectedManifest, blueprintV2))
	})
}

func TestConvertToEffectiveBlueprintDomain(t *testing.T) {
	t.Run("all ok", func(t *testing.T) {
		//given
		subfolder := "subfolder"
		convertedDogus := []crd.Dogu{
			{Name: "official/dogu1", Version: ptr.To(version3211.String()), Absent: &trueVar},
			{Name: "official/dogu2", Absent: &trueVar},
			{Name: "premium/dogu3", Version: ptr.To(version3212.String()), Absent: &falseVar},
			{Name: "premium/dogu4", Version: ptr.To(version1233.String()), Absent: &falseVar},
			{
				Name:    "premium/dogu5",
				Version: ptr.To(version1233.String()),
				Absent:  &falseVar,
				PlatformConfig: &crd.PlatformConfig{
					ResourceConfig:     nil,
					ReverseProxyConfig: nil,
					AdditionalMountsConfig: []crd.AdditionalMount{
						{
							SourceType: crd.DataSourceConfigMap,
							Name:       "config",
							Volume:     "volume",
							Subfolder:  &subfolder,
						},
					},
				},
			},
		}

		value42 := "42"
		dto := crd.BlueprintManifest{
			Dogus: convertedDogus,
			Config: &crd.Config{
				Dogus: map[string][]crd.ConfigEntry{
					"my-dogu": {
						crd.ConfigEntry{
							Key:   "config",
							Value: &value42,
						},
						crd.ConfigEntry{
							Key:       "sensitive-config",
							Sensitive: &trueVar,
							SecretRef: &crd.Reference{
								Name: "mySecret",
								Key:  "myKey",
							},
						},
					},
				},
				Global: []crd.ConfigEntry{
					{
						Key:    "test/key",
						Absent: &trueVar,
					},
				},
			},
		}
		//when
		blueprint, err := ConvertToEffectiveBlueprintDomain(&dto)

		//then
		v2 := ecosystem.DoguApiVersionV2
		dogus := []domain.Dogu{
			{Name: cescommons.QualifiedName{Namespace: "official", SimpleName: "dogu1"}, ApiVersion: v2, Version: &version3211, Absent: true},
			{Name: cescommons.QualifiedName{Namespace: "official", SimpleName: "dogu2"}, ApiVersion: v2, Absent: true},
			{Name: cescommons.QualifiedName{Namespace: "premium", SimpleName: "dogu3"}, ApiVersion: v2, Version: &version3212, Absent: false},
			{Name: cescommons.QualifiedName{Namespace: "premium", SimpleName: "dogu4"}, ApiVersion: v2, Version: &version1233},
			{
				Name:       cescommons.QualifiedName{Namespace: "premium", SimpleName: "dogu5"},
				ApiVersion: v2,
				Version:    &version1233,
				AdditionalMounts: []ecosystem.AdditionalMount{
					{
						SourceType: ecosystem.DataSourceConfigMap,
						Name:       "config",
						Volume:     "volume",
						Subfolder:  subfolder,
					},
				},
			},
		}

		expected := domain.EffectiveBlueprint{
			Dogus: dogus,
			Config: domain.Config{
				Dogus: map[cescommons.SimpleName]domain.DoguConfigEntries{
					"my-dogu": {
						{
							Key:   "config",
							Value: (*config.Value)(&value42),
						},
						{
							Key:       "sensitive-config",
							Sensitive: true,
							SecretRef: &domain.SensitiveValueRef{
								SecretName: "mySecret",
								SecretKey:  "myKey",
							},
						},
					},
				},
				Global: domain.GlobalConfigEntries{
					{
						Key:    "test/key",
						Absent: true,
					},
				},
			},
		}

		require.NoError(t, err)
		assert.Empty(t, cmp.Diff(expected, blueprint))
	})

	t.Run("when manifest is nil return empty effective blueprint", func(t *testing.T) {
		//when
		blueprint, err := ConvertToEffectiveBlueprintDomain(nil)

		//then
		require.NoError(t, err)
		assert.Equal(t, domain.EffectiveBlueprint{}, blueprint)
	})

	t.Run("when convert dogu error return empty effective blueprint and error", func(t *testing.T) {
		//given
		dto := crd.BlueprintManifest{
			Dogus: []crd.Dogu{
				{Name: "dogu1", Version: ptr.To(version3211.String())}, // name contains no "/"
			},
		}

		//when
		blueprint, err := ConvertToEffectiveBlueprintDomain(&dto)

		//then
		require.Error(t, err)
		assert.ErrorContains(t, err, "cannot deserialize effective blueprint")
		assert.Equal(t, domain.EffectiveBlueprint{}, blueprint)
	})
}

func TestConvertToBlueprintDomain(t *testing.T) {
	t.Run("convert empty", func(t *testing.T) {
		given := crd.BlueprintManifest{}
		converted, err := ConvertToBlueprintDomain(given)

		require.NoError(t, err)
		assert.Equal(t, domain.Blueprint{}, converted)
	})

	t.Run("error converting", func(t *testing.T) {
		versionUnparsable := "unparsable"
		given := crd.BlueprintManifest{
			Dogus: []crd.Dogu{
				{
					Name:    "official/redmine",
					Version: &versionUnparsable,
				},
			},
		}
		_, err := ConvertToBlueprintDomain(given)

		require.Error(t, err)
		assert.ErrorContains(t, err, "cannot deserialize blueprint")
	})

	t.Run("convert dogu", func(t *testing.T) {
		given := crd.BlueprintManifest{
			Dogus: []crd.Dogu{
				{
					Name:    "official/redmine",
					Version: ptr.To(version1233.String()),
				},
			},
		}
		converted, err := ConvertToBlueprintDomain(given)

		require.NoError(t, err)
		assert.Equal(t, domain.Blueprint{
			Dogus: []domain.Dogu{
				{
					Name:       cescommons.QualifiedName{Namespace: "official", SimpleName: "redmine"},
					ApiVersion: ecosystem.DoguApiVersionV2,
					Version:    &version1233,
				},
			},
		}, converted)
	})
}

func TestConvertToBlueprintMaskDomain(t *testing.T) {
	type args struct {
		mask           *crd.BlueprintMaskManifest
		blueprintDogus []domain.Dogu
	}
	v3Ldap := domain.Dogu{
		Name:       cescommons.QualifiedName{Namespace: "official", SimpleName: "ldap"},
		ApiVersion: ecosystem.DoguApiVersionV3,
		Version:    ptr.To(ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3)),
	}
	v2Ldap := domain.Dogu{
		Name:       cescommons.QualifiedName{Namespace: "official", SimpleName: "ldap"},
		ApiVersion: ecosystem.DoguApiVersionV2,
		Version:    &version1233,
	}
	semverMask := &crd.BlueprintMaskManifest{
		Dogus: []crd.MaskDogu{{Name: "official/ldap", Version: ptr.To("1.1.0-rc.1")}},
	}
	tests := []struct {
		name    string
		args    args
		want    domain.BlueprintMask
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name:    "nil",
			args:    args{mask: nil},
			want:    domain.BlueprintMask{},
			wantErr: assert.NoError,
		},
		{
			name:    "empty",
			args:    args{mask: &crd.BlueprintMaskManifest{}},
			want:    domain.BlueprintMask{},
			wantErr: assert.NoError,
		},
		{
			name: "will convert a MaskDogu",
			args: args{mask: &crd.BlueprintMaskManifest{
				Dogus: []crd.MaskDogu{
					{
						Name:    "official/ldap",
						Version: ptr.To(version1233.String()),
					},
				},
			}},
			want: domain.BlueprintMask{
				Dogus: []domain.MaskDogu{
					{
						Name: cescommons.QualifiedName{
							Namespace:  "official",
							SimpleName: "ldap",
						},
						Version: &version1233,
					},
				},
			},
			wantErr: assert.NoError,
		},
		{
			name: "error if invalid mask",
			args: args{mask: &crd.BlueprintMaskManifest{
				Dogus: []crd.MaskDogu{
					{
						Name:    "invalid name",
						Version: ptr.To(version1233.String()),
					},
				},
			}},
			want: domain.BlueprintMask{},
			wantErr: func(t assert.TestingT, err error, i ...interface{}) bool {
				return assert.ErrorContains(t, err, "cannot deserialize blueprint mask", i)
			},
		},
		{
			name: "parses mask version as semver for a v3 blueprint dogu",
			args: args{mask: semverMask, blueprintDogus: []domain.Dogu{v3Ldap}},
			want: domain.BlueprintMask{
				Dogus: []domain.MaskDogu{{
					Name:    cescommons.QualifiedName{Namespace: "official", SimpleName: "ldap"},
					Version: ptr.To(ecosystem.MustParseDoguVersion("1.1.0-rc.1", ecosystem.DoguApiVersionV3)),
				}},
			},
			wantErr: assert.NoError,
		},
		{
			name:    "rejects a semver mask version for a v2 blueprint dogu",
			args:    args{mask: semverMask, blueprintDogus: []domain.Dogu{v2Ldap}},
			want:    domain.BlueprintMask{},
			wantErr: assert.Error,
		},
		{
			name:    "rejects a semver mask version if the dogu is not in the blueprint",
			args:    args{mask: semverMask, blueprintDogus: nil},
			want:    domain.BlueprintMask{},
			wantErr: assert.Error,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ConvertToBlueprintMaskDomain(tt.args.mask, tt.args.blueprintDogus)
			if !tt.wantErr(t, err, fmt.Sprintf("ConvertToBlueprintMaskDomain(%v)", tt.args.mask)) {
				return
			}
			assert.Equalf(t, tt.want, got, "ConvertToBlueprintMaskDomain(%v)", tt.args.mask)
		})
	}
}

func TestSerializeBlueprintAndMask(t *testing.T) {
	mask := &crd.BlueprintMaskManifest{
		Dogus: []crd.MaskDogu{{Name: "official/ldap", Version: ptr.To("1.1.0-rc.1")}},
	}

	t.Run("parses mask version with the api version of the blueprint dogu", func(t *testing.T) {
		manifest := crd.BlueprintManifest{
			Dogus: []crd.Dogu{{Name: "official/ldap", Version: ptr.To("1.0.0"), DoguApiVersion: ptr.To(crd.DoguApiVersionV3)}},
		}
		spec := &domain.BlueprintSpec{}

		err := SerializeBlueprintAndMask(spec, manifest, mask)

		require.NoError(t, err)
		require.Len(t, spec.BlueprintMask.Dogus, 1)
		assert.Equal(t, ptr.To(ecosystem.MustParseDoguVersion("1.1.0-rc.1", ecosystem.DoguApiVersionV3)), spec.BlueprintMask.Dogus[0].Version)
	})

	t.Run("assumes v2 for the mask if the blueprint cannot be converted", func(t *testing.T) {
		manifest := crd.BlueprintManifest{
			Dogus: []crd.Dogu{{Name: "official/ldap", Version: ptr.To("1.0.0"), DoguApiVersion: ptr.To(crd.DoguApiVersion("v4"))}},
		}
		spec := &domain.BlueprintSpec{}

		err := SerializeBlueprintAndMask(spec, manifest, mask)

		assert.ErrorContains(t, err, "cannot deserialize blueprint")
		assert.ErrorContains(t, err, "cannot deserialize blueprint mask")
	})
}
