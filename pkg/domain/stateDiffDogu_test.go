package domain

import (
	"testing"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/resource"
)

var (
	additionalConfig = "additional"
	rewriteConfig    = "/"
	subfolder2       = "secsubfolder"
	subfolder3       = "different_subfolder"
)

func Test_determineDoguDiff(t *testing.T) {
	volumeSize1 := resource.MustParse("1Gi")
	volumeSize2 := resource.MustParse("2Gi")
	storageClassName := "example-storage-class"

	type args struct {
		blueprintDogu *Dogu
		installedDogu *ecosystem.DoguInstallation
	}
	quantity100M := resource.MustParse("100M")
	quantity10M := resource.MustParse("10M")

	tests := []struct {
		name string
		args args
		want *DoguDiff
	}{
		{
			name: "equal, no action",
			args: args{
				blueprintDogu: &Dogu{
					Name:    officialNexus,
					Version: &version3211,
					Absent:  false,
				},
				installedDogu: &ecosystem.DoguInstallation{
					Name:    officialNexus,
					Version: version3211,
				},
			},
			want: nil,
		},
		{
			name: "install",
			args: args{
				blueprintDogu: &Dogu{
					Name:             officialNexus,
					Version:          &version3211,
					Absent:           false,
					StorageClassName: &storageClassName,
				},
				installedDogu: nil,
			},
			want: &DoguDiff{
				DoguName: "nexus",
				Actual: DoguDiffState{
					Absent: true,
				},
				Expected: DoguDiffState{
					Namespace:        officialNamespace,
					Version:          &version3211,
					Absent:           false,
					StorageClassName: &storageClassName,
				},
				NeededActions: []Action{ActionInstall},
			},
		},
		{
			name: "uninstall",
			args: args{
				blueprintDogu: &Dogu{
					Name:   officialNexus,
					Absent: true,
				},
				installedDogu: &ecosystem.DoguInstallation{
					Name:             officialNexus,
					Version:          version3211,
					InstalledVersion: version3211,
				},
			},
			want: &DoguDiff{
				DoguName: "nexus",
				Actual: DoguDiffState{
					Namespace:        officialNamespace,
					Version:          &version3211,
					InstalledVersion: &version3211,
					Absent:           false,
				},
				Expected: DoguDiffState{
					Namespace: officialNamespace,
					Absent:    true,
				},
				NeededActions: []Action{ActionUninstall},
			},
		},
		{
			name: "namespace switch",
			args: args{
				blueprintDogu: &Dogu{
					Name:    premiumNexus,
					Version: &version3211,
					Absent:  false,
				},
				installedDogu: &ecosystem.DoguInstallation{
					Name:             officialNexus,
					Version:          version3211,
					InstalledVersion: version3211,
				},
			},
			want: &DoguDiff{
				DoguName: "nexus",
				Actual: DoguDiffState{
					Namespace:        officialNamespace,
					Version:          &version3211,
					InstalledVersion: &version3211,
					Absent:           false,
				},
				Expected: DoguDiffState{
					Namespace: "premium",
					Version:   &version3211,
					Absent:    false,
				},
				NeededActions: []Action{ActionSwitchDoguNamespace},
			},
		},
		{
			name: "upgrade",
			args: args{
				blueprintDogu: &Dogu{
					Name:    officialNexus,
					Version: &version3212,
					Absent:  false,
				},
				installedDogu: &ecosystem.DoguInstallation{
					Name:             officialNexus,
					Version:          version3211,
					InstalledVersion: version3211,
				},
			},
			want: &DoguDiff{
				DoguName: "nexus",
				Actual: DoguDiffState{
					Namespace:        officialNamespace,
					Version:          &version3211,
					InstalledVersion: &version3211,
					Absent:           false,
				},
				Expected: DoguDiffState{
					Namespace: officialNamespace,
					Version:   &version3212,
					Absent:    false,
				},
				NeededActions: []Action{ActionUpgrade},
			},
		},
		{
			name: "update minVolSize if actual < expected",
			args: args{
				blueprintDogu: &Dogu{
					Name:          officialNexus,
					Version:       &version3212,
					MinVolumeSize: &quantity100M,
				},
				installedDogu: &ecosystem.DoguInstallation{
					Name:             officialNexus,
					Version:          version3212,
					InstalledVersion: version3212,
					MinVolumeSize:    &quantity10M,
				},
			},
			want: &DoguDiff{
				DoguName: "nexus",
				Actual: DoguDiffState{
					Namespace:        officialNamespace,
					Version:          &version3212,
					InstalledVersion: &version3212,
					MinVolumeSize:    &quantity10M,
				},
				Expected: DoguDiffState{
					Namespace:     officialNamespace,
					Version:       &version3212,
					MinVolumeSize: &quantity100M,
				},
				NeededActions: []Action{ActionUpdateDoguResourceMinVolumeSize},
			},
		},
		{
			name: "don't update minVolSize if actual == expected",
			args: args{
				blueprintDogu: &Dogu{
					Name:          officialNexus,
					Version:       &version3212,
					MinVolumeSize: &quantity100M,
				},
				installedDogu: &ecosystem.DoguInstallation{
					Name:          officialNexus,
					Version:       version3212,
					MinVolumeSize: &quantity100M,
				},
			},
			want: nil,
		},
		{
			name: "don't update minVolSize if actual > expected",
			args: args{
				blueprintDogu: &Dogu{
					Name:          officialNexus,
					Version:       &version3212,
					MinVolumeSize: &quantity10M,
				},
				installedDogu: &ecosystem.DoguInstallation{
					Name:          officialNexus,
					Version:       version3212,
					MinVolumeSize: &quantity100M,
				},
			},
			want: nil,
		},
		{
			name: "multiple update actions",
			args: args{
				blueprintDogu: &Dogu{
					Name:          officialNexus,
					Version:       &version3212,
					MinVolumeSize: &volumeSize2,
				},
				installedDogu: &ecosystem.DoguInstallation{
					Name:             officialNexus,
					Version:          version3211,
					InstalledVersion: version3211,
					MinVolumeSize:    &volumeSize1,
				},
			},
			want: &DoguDiff{
				DoguName: "nexus",
				Actual: DoguDiffState{
					Namespace:        officialNamespace,
					Version:          &version3211,
					InstalledVersion: &version3211,
					MinVolumeSize:    &volumeSize1,
				},
				Expected: DoguDiffState{
					Namespace:     officialNamespace,
					Version:       &version3212,
					MinVolumeSize: &volumeSize2,
				},
				NeededActions: []Action{ActionUpdateDoguResourceMinVolumeSize, ActionUpgrade},
			},
		},
		{
			name: "downgrade",
			args: args{
				blueprintDogu: &Dogu{
					Name:    officialNexus,
					Version: &version3211,
				},
				installedDogu: &ecosystem.DoguInstallation{
					Name:             officialNexus,
					Version:          version3212,
					InstalledVersion: version3212,
				},
			},
			want: &DoguDiff{
				DoguName: "nexus",
				Actual: DoguDiffState{
					Namespace:        officialNamespace,
					Version:          &version3212,
					InstalledVersion: &version3212,
				},
				Expected: DoguDiffState{
					Namespace: officialNamespace,
					Version:   &version3211,
				},
				NeededActions: []Action{ActionDowngrade},
			},
		},
		{
			name: "ignore present dogu, no action",
			args: args{
				blueprintDogu: nil,
				installedDogu: &ecosystem.DoguInstallation{
					Name:    officialNexus,
					Version: version3211,
				},
			},
			want: nil,
		},
		{
			name: "should stay absent, no action",
			args: args{
				blueprintDogu: nil,
				installedDogu: nil,
			},
			want: nil,
		},
		{
			name: "no action if additional mounts are equal",
			args: args{
				blueprintDogu: &Dogu{
					Name:    officialNexus,
					Version: &version3212,
					AdditionalMounts: []ecosystem.AdditionalMount{
						{
							SourceType: ecosystem.DataSourceConfigMap,
							Name:       "configmap",
							Volume:     "volume",
							Subfolder:  subfolder,
						},
						{
							SourceType: ecosystem.DataSourceSecret,
							Name:       "secret",
							Volume:     "secvolume",
							Subfolder:  subfolder2,
						},
					},
				},
				installedDogu: &ecosystem.DoguInstallation{
					Name:    officialNexus,
					Version: version3212,
					AdditionalMounts: []ecosystem.AdditionalMount{
						{
							SourceType: ecosystem.DataSourceConfigMap,
							Name:       "configmap",
							Volume:     "volume",
							Subfolder:  subfolder,
						},
						{
							SourceType: ecosystem.DataSourceSecret,
							Name:       "secret",
							Volume:     "secvolume",
							Subfolder:  subfolder2,
						},
					},
				},
			},
			want: nil,
		},
		{
			name: "no action if additional mounts are equal but order is different",
			args: args{
				blueprintDogu: &Dogu{
					Name:    officialNexus,
					Version: &version3212,
					AdditionalMounts: []ecosystem.AdditionalMount{
						{
							SourceType: ecosystem.DataSourceSecret,
							Name:       "secret",
							Volume:     "secvolume",
							Subfolder:  subfolder2,
						},
						{
							SourceType: ecosystem.DataSourceConfigMap,
							Name:       "configmap",
							Volume:     "volume",
							Subfolder:  subfolder,
						},
					},
				},
				installedDogu: &ecosystem.DoguInstallation{
					Name:    officialNexus,
					Version: version3212,
					AdditionalMounts: []ecosystem.AdditionalMount{
						{
							SourceType: ecosystem.DataSourceConfigMap,
							Name:       "configmap",
							Volume:     "volume",
							Subfolder:  subfolder,
						},
						{
							SourceType: ecosystem.DataSourceSecret,
							Name:       "secret",
							Volume:     "secvolume",
							Subfolder:  subfolder2,
						},
					},
				},
			},
			want: nil,
		},
		{
			name: "needs update action for additional mounts if the size is different",
			args: args{
				blueprintDogu: &Dogu{
					Name:    officialNexus,
					Version: &version3212,
					AdditionalMounts: []ecosystem.AdditionalMount{
						{
							SourceType: ecosystem.DataSourceConfigMap,
							Name:       "configmap",
							Volume:     "volume",
							Subfolder:  subfolder,
						},
					},
				},
				installedDogu: &ecosystem.DoguInstallation{
					Name:             officialNexus,
					Version:          version3212,
					InstalledVersion: version3212,
					AdditionalMounts: []ecosystem.AdditionalMount{
						{
							SourceType: ecosystem.DataSourceConfigMap,
							Name:       "configmap",
							Volume:     "volume",
							Subfolder:  subfolder,
						},
						{
							SourceType: ecosystem.DataSourceSecret,
							Name:       "secret",
							Volume:     "secvolume",
							Subfolder:  subfolder2,
						},
					},
				},
			},
			want: &DoguDiff{
				DoguName: "nexus",
				Actual: DoguDiffState{
					Namespace:        officialNamespace,
					Version:          &version3212,
					InstalledVersion: &version3212,
					AdditionalMounts: []ecosystem.AdditionalMount{
						{
							SourceType: ecosystem.DataSourceConfigMap,
							Name:       "configmap",
							Volume:     "volume",
							Subfolder:  subfolder,
						},
						{
							SourceType: ecosystem.DataSourceSecret,
							Name:       "secret",
							Volume:     "secvolume",
							Subfolder:  subfolder2,
						},
					},
				},
				Expected: DoguDiffState{
					Namespace: officialNamespace,
					Version:   &version3212,
					AdditionalMounts: []ecosystem.AdditionalMount{
						{
							SourceType: ecosystem.DataSourceConfigMap,
							Name:       "configmap",
							Volume:     "volume",
							Subfolder:  subfolder,
						},
					},
				},
				NeededActions: []Action{ActionUpdateAdditionalMounts},
			},
		},
		{
			name: "needs update action for additional mounts if an element is different",
			args: args{
				blueprintDogu: &Dogu{
					Name:    officialNexus,
					Version: &version3212,
					AdditionalMounts: []ecosystem.AdditionalMount{
						{
							SourceType: ecosystem.DataSourceConfigMap,
							Name:       "configmap",
							Volume:     "volume",
							Subfolder:  subfolder3,
						},
						{
							SourceType: ecosystem.DataSourceSecret,
							Name:       "secret",
							Volume:     "secvolume",
							Subfolder:  subfolder2,
						},
					},
				},
				installedDogu: &ecosystem.DoguInstallation{
					Name:             officialNexus,
					Version:          version3212,
					InstalledVersion: version3212,
					AdditionalMounts: []ecosystem.AdditionalMount{
						{
							SourceType: ecosystem.DataSourceConfigMap,
							Name:       "configmap",
							Volume:     "volume",
							Subfolder:  subfolder,
						},
						{
							SourceType: ecosystem.DataSourceSecret,
							Name:       "secret",
							Volume:     "secvolume",
							Subfolder:  subfolder2,
						},
					},
				},
			},
			want: &DoguDiff{
				DoguName: "nexus",
				Actual: DoguDiffState{
					Namespace:        officialNamespace,
					Version:          &version3212,
					InstalledVersion: &version3212,
					AdditionalMounts: []ecosystem.AdditionalMount{
						{
							SourceType: ecosystem.DataSourceConfigMap,
							Name:       "configmap",
							Volume:     "volume",
							Subfolder:  subfolder,
						},
						{
							SourceType: ecosystem.DataSourceSecret,
							Name:       "secret",
							Volume:     "secvolume",
							Subfolder:  subfolder2,
						},
					},
				},
				Expected: DoguDiffState{
					Namespace: officialNamespace,
					Version:   &version3212,
					AdditionalMounts: []ecosystem.AdditionalMount{
						{
							SourceType: ecosystem.DataSourceConfigMap,
							Name:       "configmap",
							Volume:     "volume",
							Subfolder:  subfolder3,
						},
						{
							SourceType: ecosystem.DataSourceSecret,
							Name:       "secret",
							Volume:     "secvolume",
							Subfolder:  subfolder2,
						},
					},
				},
				NeededActions: []Action{ActionUpdateAdditionalMounts},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, determineDoguDiff(tt.args.blueprintDogu, tt.args.installedDogu), "determineDoguDiff(%v, %v)", tt.args.blueprintDogu, tt.args.installedDogu)
		})
	}
}

func Test_determineDoguDiffs(t *testing.T) {
	type args struct {
		blueprintDogus []Dogu
		installedDogus map[cescommons.SimpleName]*ecosystem.DoguInstallation
	}
	tests := []struct {
		name string
		args args
		want []DoguDiff
	}{
		{
			name: "no dogus",
			args: args{
				blueprintDogus: nil,
				installedDogus: nil,
			},
			want: []DoguDiff{},
		},
		{
			name: "a not installed dogu in the blueprint",
			args: args{
				blueprintDogus: []Dogu{
					{
						Name:    officialNexus,
						Version: &version3211,
						Absent:  false,
					},
				},
				installedDogus: nil,
			},
			want: []DoguDiff{
				{
					DoguName: "nexus",
					Actual: DoguDiffState{
						Absent: true,
					},
					Expected: DoguDiffState{
						Namespace: officialNamespace,
						Version:   &version3211,
						Absent:    false,
					},
					NeededActions: []Action{ActionInstall},
				},
			},
		},
		{
			name: "an installed dogu which is not in the blueprint",
			args: args{
				blueprintDogus: nil,
				installedDogus: map[cescommons.SimpleName]*ecosystem.DoguInstallation{
					"postgresql": {
						Name:    officialNexus,
						Version: version3211,
					},
				},
			},
			want: []DoguDiff{},
		},
		{
			name: "an installed dogu which is also in the blueprint",
			args: args{
				blueprintDogus: []Dogu{
					{
						Name:    officialNexus,
						Version: &version3212,
						Absent:  false,
					},
				},
				installedDogus: map[cescommons.SimpleName]*ecosystem.DoguInstallation{
					"nexus": {
						Name:             officialNexus,
						Version:          version3211,
						InstalledVersion: version3211,
					},
				},
			},
			want: []DoguDiff{
				{
					DoguName: "nexus",
					Actual: DoguDiffState{
						Namespace:        officialNamespace,
						Version:          &version3211,
						InstalledVersion: &version3211,
						Absent:           false,
					},
					Expected: DoguDiffState{
						Namespace: officialNamespace,
						Version:   &version3212,
						Absent:    false,
					},
					NeededActions: []Action{ActionUpgrade},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, determineDoguDiffs(tt.args.blueprintDogus, tt.args.installedDogus), "determineDoguDiffs(%v, %v)", tt.args.blueprintDogus, tt.args.installedDogus)
		})
	}
}

func TestDoguDiff_String(t *testing.T) {
	actual := DoguDiffState{
		Namespace:  "official",
		Version:    &version3211,
		ApiVersion: ecosystem.DoguApiVersionV2,
		Absent:     false,
	}
	expected := DoguDiffState{
		Namespace:  "premium",
		Version:    &version3212,
		ApiVersion: ecosystem.DoguApiVersionV2,
		Absent:     false,
	}
	diff := &DoguDiff{
		DoguName:      "postgresql",
		Actual:        actual,
		Expected:      expected,
		NeededActions: []Action{ActionUpgrade, ActionUpdateDoguResourceMinVolumeSize},
	}

	assert.Equal(t, "{"+
		"DoguName: \"postgresql\", "+
		"Actual: {Version: \"3.2.1-1\", ApiVersion: \"v2\", Namespace: \"official\", Absent: false}, "+
		"Expected: {Version: \"3.2.1-2\", ApiVersion: \"v2\", Namespace: \"premium\", Absent: false}, "+
		"NeededActions: [\"upgrade\" \"update resource minimum volume size\"]"+
		"}", diff.String())
}
func TestDoguDiffState_String(t *testing.T) {
	diff := &DoguDiffState{
		Namespace:  "official",
		Version:    &version3211,
		ApiVersion: ecosystem.DoguApiVersionV2,
		Absent:     false,
	}

	assert.Equal(t, "{Version: \"3.2.1-1\", ApiVersion: \"v2\", Namespace: \"official\", Absent: false}", diff.String())
}

func Test_determineDoguDiff_v3(t *testing.T) {
	v3Version := func(raw string) *ecosystem.DoguVersion {
		version := ecosystem.MustParseDoguVersion(raw, ecosystem.DoguApiVersionV3)
		return &version
	}
	blueprintDogu := func(version string, values map[string]any, mappedValues map[string]string) *Dogu {
		return &Dogu{
			Name:         officialNexus,
			Version:      v3Version(version),
			ApiVersion:   ecosystem.DoguApiVersionV3,
			Values:       values,
			MappedValues: mappedValues,
		}
	}
	installedDogu := func(version string, values map[string]any, mappedValues map[string]string) *ecosystem.DoguInstallation {
		return &ecosystem.DoguInstallation{
			Name:             officialNexus,
			Version:          *v3Version(version),
			InstalledVersion: *v3Version(version),
			ApiVersion:       ecosystem.DoguApiVersionV3,
			Values:           values,
			MappedValues:     mappedValues,
		}
	}

	t.Run("install", func(t *testing.T) {
		values := map[string]any{"replicas": float64(2)}
		mappedValues := map[string]string{"logLevel": "debug"}

		diff := determineDoguDiff(blueprintDogu("1.0.0", values, mappedValues), nil)

		want := &DoguDiff{
			DoguName: "nexus",
			Actual:   DoguDiffState{Absent: true},
			Expected: DoguDiffState{
				Namespace:    officialNamespace,
				Version:      v3Version("1.0.0"),
				ApiVersion:   ecosystem.DoguApiVersionV3,
				Values:       values,
				MappedValues: mappedValues,
			},
			NeededActions: []Action{ActionInstall},
		}
		assert.Equal(t, want, diff)
	})

	absentDogu := blueprintDogu("1.0.0", nil, nil)
	absentDogu.Version = nil
	absentDogu.Absent = true

	volumeSize := resource.MustParse("2Gi")
	doguWithResources := blueprintDogu("1.0.0", nil, nil)
	doguWithResources.MinVolumeSize = &volumeSize
	doguWithResources.AdditionalMounts = []ecosystem.AdditionalMount{{SourceType: ecosystem.DataSourceConfigMap, Name: "cm", Volume: "data"}}

	premiumDogu := blueprintDogu("1.0.0", nil, nil)
	premiumDogu.Name = premiumNexus

	installedV2Dogu := &ecosystem.DoguInstallation{
		Name:             officialNexus,
		Version:          version3211,
		InstalledVersion: version3211,
		ApiVersion:       ecosystem.DoguApiVersionV2,
	}

	tests := []struct {
		name      string
		blueprint *Dogu
		installed *ecosystem.DoguInstallation
		want      []Action
	}{
		{
			name:      "upgrade from prerelease to release",
			blueprint: blueprintDogu("1.0.0", nil, nil),
			installed: installedDogu("1.0.0-dev.3", nil, nil),
			want:      []Action{ActionUpgrade},
		},
		{
			name:      "downgrade",
			blueprint: blueprintDogu("1.0.0", nil, nil),
			installed: installedDogu("1.1.0", nil, nil),
			want:      []Action{ActionDowngrade},
		},
		{
			name:      "only build metadata differs, no action",
			blueprint: blueprintDogu("1.0.0+build.2", nil, nil),
			installed: installedDogu("1.0.0+build.1", nil, nil),
			want:      nil,
		},
		{
			name:      "value key added manually in dogu CR is rolled back",
			blueprint: blueprintDogu("1.0.0", map[string]any{"replicas": float64(2)}, nil),
			installed: installedDogu("1.0.0", map[string]any{"replicas": float64(2), "manual": true}, nil),
			want:      []Action{ActionUpdateDoguValues},
		},
		{
			name:      "changed mapped values",
			blueprint: blueprintDogu("1.0.0", nil, map[string]string{"logLevel": "debug"}),
			installed: installedDogu("1.0.0", nil, map[string]string{"logLevel": "info"}),
			want:      []Action{ActionUpdateDoguValues},
		},
		{
			name:      "nil and empty values are equal, no action",
			blueprint: blueprintDogu("1.0.0", nil, map[string]string{}),
			installed: installedDogu("1.0.0", map[string]any{}, nil),
			want:      nil,
		},
		{
			name:      "upgrade and changed values",
			blueprint: blueprintDogu("1.1.0", map[string]any{"replicas": float64(2)}, nil),
			installed: installedDogu("1.0.0", map[string]any{"replicas": float64(1)}, nil),
			want:      []Action{ActionUpgrade, ActionUpdateDoguValues},
		},
		{
			name:      "ignores min volume size and additional mounts",
			blueprint: doguWithResources,
			installed: installedDogu("1.0.0", nil, nil),
			want:      nil,
		},
		{
			name:      "uninstall",
			blueprint: absentDogu,
			installed: installedDogu("1.0.0", nil, nil),
			want:      []Action{ActionUninstall},
		},
		{
			name:      "switch from v3 to v2 is ignored",
			blueprint: &Dogu{Name: officialNexus, Version: &version3212, ApiVersion: ecosystem.DoguApiVersionV2},
			installed: installedDogu("1.0.0", nil, nil),
			want:      nil,
		},
		{
			name:      "migration from v2 to v3 regardless of the version",
			blueprint: blueprintDogu("0.1.0", map[string]any{"replicas": float64(2)}, nil),
			installed: installedV2Dogu,
			want:      []Action{ActionMigrateToV3},
		},
		{
			name:      "migration from v2 to v3 with namespace switch",
			blueprint: premiumDogu,
			installed: installedV2Dogu,
			want:      []Action{ActionSwitchDoguNamespace, ActionMigrateToV3},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diff := determineDoguDiff(tt.blueprint, tt.installed)

			if tt.want == nil {
				assert.Nil(t, diff)
				return
			}
			require.NotNil(t, diff)
			assert.Equal(t, tt.want, diff.NeededActions)
		})
	}
}
