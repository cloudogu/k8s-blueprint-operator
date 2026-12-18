package dogucr

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domainservice"
	"github.com/cloudogu/k8s-dogu-lib/v3/api/v3beta1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var (
	ldapDoguName = cescommons.QualifiedName{
		Namespace:  "official",
		SimpleName: "ldap",
	}
	volSize25G       = resource.MustParse("25G")
	defaultVolSize   = resource.MustParse(defaultMinDataVolumeSize)
	storageClassName = "storageClassName"
	postgresDoguName = cescommons.QualifiedName{
		Namespace:  cescommons.Namespace("official"),
		SimpleName: cescommons.SimpleName("postgresql"),
	}
	subfolder        = "subfolder"
	subfolder2       = "secsubfolder"
	rewriteTarget    = "/"
	additionalConfig = "additional"
	proxyBodySize    = resource.MustParse("1G")
)

func Test_parseDoguCR(t *testing.T) {
	type args struct {
		cr *v3beta1.Dogu
	}
	pointInTime := metav1.NewTime(time.Date(2024, 9, 23, 10, 0, 0, 0, time.UTC))
	tests := []struct {
		name    string
		args    args
		want    *ecosystem.DoguInstallation
		wantErr bool
	}{
		{
			name:    "nil",
			args:    args{cr: nil},
			want:    nil,
			wantErr: true,
		},
		{
			name: "ok",
			args: args{cr: &v3beta1.Dogu{
				TypeMeta: metav1.TypeMeta{},
				ObjectMeta: metav1.ObjectMeta{
					Name:            "postgresql",
					ResourceVersion: crResourceVersion,
				},
				Spec: v3beta1.DoguSpec{
					Name:          "postgresql",
					DoguNamespace: "official",
					Version:       version3214.String(),
					Resources: v3beta1.DoguResources{ //nolint:staticcheck // legacy fields are still used by v2 dogus
						StorageClassName: &storageClassName,
					},
					UpgradeConfig: v3beta1.UpgradeConfig{
						AllowNamespaceSwitch: true,
					},
				},
				Status: v3beta1.DoguStatus{
					Status:           "installed",
					Health:           v3beta1.AvailableHealthStatus,
					InstalledVersion: version3213.String(),
					StartedAt:        pointInTime,
				},
			}},
			want: &ecosystem.DoguInstallation{
				Name:       postgresDoguName,
				Version:    version3214,
				ApiVersion: ecosystem.DoguApiVersionV2,
				Status:     "installed",
				Health:     ecosystem.AvailableHealthStatus,
				UpgradeConfig: ecosystem.UpgradeConfig{
					AllowNamespaceSwitch: true,
				},
				MinVolumeSize:      &defaultVolSize,
				StorageClassName:   &storageClassName,
				PersistenceContext: persistenceContext,
				InstalledVersion:   version3213,
				StartedAt:          pointInTime,
			},
			wantErr: false,
		},
		{
			name: "cannot parse version",
			args: args{cr: &v3beta1.Dogu{
				TypeMeta: metav1.TypeMeta{},
				ObjectMeta: metav1.ObjectMeta{
					Name:            "postgresql",
					ResourceVersion: "abc",
				},
				Spec: v3beta1.DoguSpec{
					Name:          "postgresql",
					DoguNamespace: "official",
					Version:       "vxyz",
					Resources:     v3beta1.DoguResources{}, //nolint:staticcheck // legacy fields are still used by v2 dogus
					UpgradeConfig: v3beta1.UpgradeConfig{
						AllowNamespaceSwitch: false,
					},
				},
				Status: v3beta1.DoguStatus{
					Status: "installed",
					Health: v3beta1.AvailableHealthStatus,
				},
			}},
			want:    nil,
			wantErr: true,
		},
		{
			name: "cannot parse installed version",
			args: args{cr: &v3beta1.Dogu{
				TypeMeta: metav1.TypeMeta{},
				ObjectMeta: metav1.ObjectMeta{
					Name:            "postgresql",
					ResourceVersion: "abc",
				},
				Spec: v3beta1.DoguSpec{
					Name:          "postgresql",
					DoguNamespace: "official",
					Version:       version3214.String(),
					Resources:     v3beta1.DoguResources{}, //nolint:staticcheck // legacy fields are still used by v2 dogus
					UpgradeConfig: v3beta1.UpgradeConfig{
						AllowNamespaceSwitch: false,
					},
				},
				Status: v3beta1.DoguStatus{
					Status:           "installed",
					Health:           v3beta1.AvailableHealthStatus,
					InstalledVersion: "xyvz",
				},
			}},
			want:    nil,
			wantErr: true,
		},
		{
			name: "accepts empty installed version",
			args: args{cr: &v3beta1.Dogu{
				TypeMeta: metav1.TypeMeta{},
				ObjectMeta: metav1.ObjectMeta{
					Name:            "postgresql",
					ResourceVersion: "abc",
				},
				Spec: v3beta1.DoguSpec{
					Name:          "postgresql",
					DoguNamespace: "official",
					Version:       version3214.String(),
					Resources:     v3beta1.DoguResources{}, //nolint:staticcheck // legacy fields are still used by v2 dogus
					UpgradeConfig: v3beta1.UpgradeConfig{
						AllowNamespaceSwitch: false,
					},
				},
				Status: v3beta1.DoguStatus{
					Status:           "installed",
					Health:           v3beta1.AvailableHealthStatus,
					InstalledVersion: "",
				},
			}},
			want: &ecosystem.DoguInstallation{
				Name:       postgresDoguName,
				Version:    version3214,
				ApiVersion: ecosystem.DoguApiVersionV2,
				Status:     "installed",
				Health:     ecosystem.AvailableHealthStatus,
				UpgradeConfig: ecosystem.UpgradeConfig{
					AllowNamespaceSwitch: false,
				},
				MinVolumeSize:      &defaultVolSize,
				PersistenceContext: persistenceContext,
			},
			wantErr: false,
		},
		{
			name: "parse additional mounts",
			args: args{cr: &v3beta1.Dogu{
				TypeMeta: metav1.TypeMeta{},
				ObjectMeta: metav1.ObjectMeta{
					Name:            "postgresql",
					ResourceVersion: "abc",
				},
				Spec: v3beta1.DoguSpec{
					Name:          "postgresql",
					DoguNamespace: "official",
					Version:       version3214.String(),
					Resources:     v3beta1.DoguResources{}, //nolint:staticcheck // legacy fields are still used by v2 dogus
					AdditionalMounts: []v3beta1.DataMount{ //nolint:staticcheck // legacy fields are still used by v2 dogus
						{
							SourceType: v3beta1.DataSourceConfigMap,
							Name:       "configmap",
							Volume:     "volume",
							Subfolder:  "subfolder",
						},
						{
							SourceType: v3beta1.DataSourceSecret,
							Name:       "secret",
							Volume:     "secvolume",
							Subfolder:  "secsubfolder",
						},
					},
				},
			}},
			want: &ecosystem.DoguInstallation{
				Name:               postgresDoguName,
				Version:            version3214,
				ApiVersion:         ecosystem.DoguApiVersionV2,
				PersistenceContext: persistenceContext,
				MinVolumeSize:      &defaultVolSize,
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
			wantErr: false,
		},
		{
			name: "parse deprecated DataVolumeSize",
			args: args{cr: &v3beta1.Dogu{
				TypeMeta: metav1.TypeMeta{},
				ObjectMeta: metav1.ObjectMeta{
					Name:            "postgresql",
					ResourceVersion: "abc",
				},
				Spec: v3beta1.DoguSpec{
					Name:          "postgresql",
					DoguNamespace: "official",
					Version:       version3214.String(),
					Resources: v3beta1.DoguResources{ //nolint:staticcheck // legacy fields are still used by v2 dogus
						DataVolumeSize: "25G",
					},
				},
			}},
			want: &ecosystem.DoguInstallation{
				Name:               postgresDoguName,
				Version:            version3214,
				ApiVersion:         ecosystem.DoguApiVersionV2,
				PersistenceContext: persistenceContext,
				MinVolumeSize:      &volSize25G,
			},
			wantErr: false,
		},
		{
			name: "prefer MinDataVolumeSize over DataVolumeSize",
			args: args{cr: &v3beta1.Dogu{
				TypeMeta: metav1.TypeMeta{},
				ObjectMeta: metav1.ObjectMeta{
					Name:            "postgresql",
					ResourceVersion: "abc",
				},
				Spec: v3beta1.DoguSpec{
					Name:          "postgresql",
					DoguNamespace: "official",
					Version:       version3214.String(),
					Resources: v3beta1.DoguResources{ //nolint:staticcheck // legacy fields are still used by v2 dogus
						DataVolumeSize:    "20G",
						MinDataVolumeSize: volSize25G,
					},
				},
			}},
			want: &ecosystem.DoguInstallation{
				Name:               postgresDoguName,
				Version:            version3214,
				ApiVersion:         ecosystem.DoguApiVersionV2,
				PersistenceContext: persistenceContext,
				MinVolumeSize:      &volSize25G,
			},
			wantErr: false,
		},
		{
			name: "parse MinDataVolumeSize without DataVolumeSize",
			args: args{cr: &v3beta1.Dogu{
				TypeMeta: metav1.TypeMeta{},
				ObjectMeta: metav1.ObjectMeta{
					Name:            "postgresql",
					ResourceVersion: "abc",
				},
				Spec: v3beta1.DoguSpec{
					Name:          "postgresql",
					DoguNamespace: "official",
					Version:       version3214.String(),
					Resources: v3beta1.DoguResources{ //nolint:staticcheck // legacy fields are still used by v2 dogus
						MinDataVolumeSize: volSize25G,
					},
				},
			}},
			want: &ecosystem.DoguInstallation{
				Name:               postgresDoguName,
				Version:            version3214,
				ApiVersion:         ecosystem.DoguApiVersionV2,
				PersistenceContext: persistenceContext,
				MinVolumeSize:      &volSize25G,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDoguCR(tt.args.cr)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseDoguCR() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseDoguCR() \ngot = %+v \nwant= %+v", got, tt.want)
			}
		})
	}
}

func Test_toDoguCR(t *testing.T) {
	tests := []struct {
		name string
		dogu *ecosystem.DoguInstallation
		want *v3beta1.Dogu
	}{
		{
			name: "ok",
			dogu: &ecosystem.DoguInstallation{
				Name:       postgresDoguName,
				Version:    version3214,
				ApiVersion: ecosystem.DoguApiVersionV2,
				Status:     "installed",
				Health:     ecosystem.AvailableHealthStatus,
				UpgradeConfig: ecosystem.UpgradeConfig{
					AllowNamespaceSwitch: true,
				},
				PauseReconciliation: true,
			},
			want: &v3beta1.Dogu{
				TypeMeta: metav1.TypeMeta{},
				ObjectMeta: metav1.ObjectMeta{
					Name: "postgresql",
					Labels: map[string]string{
						"app":                          "ces",
						"k8s.cloudogu.com/app":         "ces",
						"dogu.name":                    "postgresql",
						"k8s.cloudogu.com/dogu.name":   "postgresql",
						"app.kubernetes.io/name":       "postgresql",
						"app.kubernetes.io/version":    version3214.String(),
						"app.kubernetes.io/part-of":    "ces",
						"app.kubernetes.io/managed-by": "k8s-blueprint-operator",
					},
				},
				Spec: v3beta1.DoguSpec{
					Name:           "postgresql",
					DoguNamespace:  "official",
					Version:        version3214.String(),
					DoguApiVersion: v3beta1.DoguApiVersionV2,
					Resources: v3beta1.DoguResources{ //nolint:staticcheck // legacy fields are still used by v2 dogus
						DataVolumeSize: "",
					},
					UpgradeConfig: v3beta1.UpgradeConfig{
						AllowNamespaceSwitch: true,
						ForceUpgrade:         false,
					},
					PauseReconciliation: false, // should be always false on installation
				},
				Status: v3beta1.DoguStatus{},
			},
		},
		{
			name: "convert additional mounts",
			dogu: &ecosystem.DoguInstallation{
				Name:       postgresDoguName,
				Version:    version3214,
				ApiVersion: ecosystem.DoguApiVersionV2,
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
			want: &v3beta1.Dogu{
				TypeMeta: metav1.TypeMeta{},
				ObjectMeta: metav1.ObjectMeta{
					Name: "postgresql",
					Labels: map[string]string{
						"app":                          "ces",
						"k8s.cloudogu.com/app":         "ces",
						"dogu.name":                    "postgresql",
						"k8s.cloudogu.com/dogu.name":   "postgresql",
						"app.kubernetes.io/name":       "postgresql",
						"app.kubernetes.io/version":    version3214.String(),
						"app.kubernetes.io/part-of":    "ces",
						"app.kubernetes.io/managed-by": "k8s-blueprint-operator",
					},
				},
				Spec: v3beta1.DoguSpec{
					Name:           "postgresql",
					DoguNamespace:  "official",
					Version:        version3214.String(),
					DoguApiVersion: v3beta1.DoguApiVersionV2,
					AdditionalMounts: []v3beta1.DataMount{ //nolint:staticcheck // legacy fields are still used by v2 dogus
						{
							SourceType: v3beta1.DataSourceConfigMap,
							Name:       "configmap",
							Volume:     "volume",
							Subfolder:  "subfolder",
						},
						{
							SourceType: v3beta1.DataSourceSecret,
							Name:       "secret",
							Volume:     "secvolume",
							Subfolder:  "secsubfolder",
						},
					},
				},
				Status: v3beta1.DoguStatus{},
			},
		},
		{
			name: "set MinDataVolumeSize instead of deprecated DataVolumeSize",
			dogu: &ecosystem.DoguInstallation{
				Name:       postgresDoguName,
				Version:    version3214,
				ApiVersion: ecosystem.DoguApiVersionV2,
				Status:     "installed",
				Health:     ecosystem.AvailableHealthStatus,
				UpgradeConfig: ecosystem.UpgradeConfig{
					AllowNamespaceSwitch: true,
				},
				MinVolumeSize: &volSize25G,
			},
			want: &v3beta1.Dogu{
				TypeMeta: metav1.TypeMeta{},
				ObjectMeta: metav1.ObjectMeta{
					Name: "postgresql",
					Labels: map[string]string{
						"app":                          "ces",
						"k8s.cloudogu.com/app":         "ces",
						"dogu.name":                    "postgresql",
						"k8s.cloudogu.com/dogu.name":   "postgresql",
						"app.kubernetes.io/name":       "postgresql",
						"app.kubernetes.io/version":    version3214.String(),
						"app.kubernetes.io/part-of":    "ces",
						"app.kubernetes.io/managed-by": "k8s-blueprint-operator",
					},
				},
				Spec: v3beta1.DoguSpec{
					Name:           "postgresql",
					DoguNamespace:  "official",
					Version:        version3214.String(),
					DoguApiVersion: v3beta1.DoguApiVersionV2,
					Resources: v3beta1.DoguResources{ //nolint:staticcheck // legacy fields are still used by v2 dogus
						MinDataVolumeSize: volSize25G,
					},
					UpgradeConfig: v3beta1.UpgradeConfig{
						AllowNamespaceSwitch: true,
						ForceUpgrade:         false,
					},
				},
				Status: v3beta1.DoguStatus{},
			},
		},
		{
			name: "v3 dogu with values",
			dogu: &ecosystem.DoguInstallation{
				Name:         postgresDoguName,
				Version:      ecosystem.MustParseDoguVersion("1.0.0-dev.3+abc", ecosystem.DoguApiVersionV3),
				ApiVersion:   ecosystem.DoguApiVersionV3,
				Values:       map[string]any{"replicas": 2, "nested": map[string]any{"key": "value"}},
				MappedValues: map[string]string{"logLevel": "debug"},
				UpgradeConfig: ecosystem.UpgradeConfig{
					AllowNamespaceSwitch: true,
				},
				// v2 fields must not be written for v3 dogus
				MinVolumeSize:    &volSize25G,
				StorageClassName: &storageClassName,
				AdditionalMounts: []ecosystem.AdditionalMount{{SourceType: ecosystem.DataSourceConfigMap, Name: "cm", Volume: "data"}},
			},
			want: &v3beta1.Dogu{
				TypeMeta: metav1.TypeMeta{},
				ObjectMeta: metav1.ObjectMeta{
					Name: "postgresql",
					Labels: map[string]string{
						"app":                        "ces",
						"k8s.cloudogu.com/app":       "ces",
						"dogu.name":                  "postgresql",
						"k8s.cloudogu.com/dogu.name": "postgresql",
						"app.kubernetes.io/name":     "postgresql",
						// '+' is not allowed in label values, so the build metadata is cut off
						"app.kubernetes.io/version":    "1.0.0-dev.3",
						"app.kubernetes.io/part-of":    "ces",
						"app.kubernetes.io/managed-by": "k8s-blueprint-operator",
					},
				},
				Spec: v3beta1.DoguSpec{
					Name:           "postgresql",
					DoguNamespace:  "official",
					Version:        "1.0.0-dev.3+abc",
					DoguApiVersion: v3beta1.DoguApiVersionV3,
					Values:         apiextensionsv1.JSON{Raw: []byte(`{"nested":{"key":"value"},"replicas":2}`)},
					MappedValues:   map[string]string{"logLevel": "debug"},
					UpgradeConfig: v3beta1.UpgradeConfig{
						AllowNamespaceSwitch: true,
						ForceUpgrade:         false,
					},
				},
				Status: v3beta1.DoguStatus{},
			},
		},
		{
			name: "v3 dogu without values",
			dogu: &ecosystem.DoguInstallation{
				Name:       postgresDoguName,
				Version:    ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3),
				ApiVersion: ecosystem.DoguApiVersionV3,
			},
			want: &v3beta1.Dogu{
				TypeMeta: metav1.TypeMeta{},
				ObjectMeta: metav1.ObjectMeta{
					Name: "postgresql",
					Labels: map[string]string{
						"app":                          "ces",
						"k8s.cloudogu.com/app":         "ces",
						"dogu.name":                    "postgresql",
						"k8s.cloudogu.com/dogu.name":   "postgresql",
						"app.kubernetes.io/name":       "postgresql",
						"app.kubernetes.io/version":    "1.0.0",
						"app.kubernetes.io/part-of":    "ces",
						"app.kubernetes.io/managed-by": "k8s-blueprint-operator",
					},
				},
				Spec: v3beta1.DoguSpec{
					Name:           "postgresql",
					DoguNamespace:  "official",
					Version:        "1.0.0",
					DoguApiVersion: v3beta1.DoguApiVersionV3,
					Values:         apiextensionsv1.JSON{Raw: []byte(`{}`)},
				},
				Status: v3beta1.DoguStatus{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := toDoguCR(tt.dogu)
			require.NoError(t, err)
			assert.Equalf(t, tt.want, got, "toDoguCR(%v)", tt.dogu)
		})
	}
}

func Test_toDoguCRPatch(t *testing.T) {
	tests := []struct {
		name string
		dogu *ecosystem.DoguInstallation
		want *doguCRPatch
	}{
		{
			name: "ok",
			dogu: &ecosystem.DoguInstallation{
				Name:       postgresDoguName,
				Version:    version3214,
				ApiVersion: ecosystem.DoguApiVersionV2,
				Status:     "installed",
				Health:     ecosystem.AvailableHealthStatus,
				UpgradeConfig: ecosystem.UpgradeConfig{
					AllowNamespaceSwitch: true,
				},
				PauseReconciliation: true,
			},
			want: &doguCRPatch{
				Spec: doguSpecPatch{
					Name:          "postgresql",
					DoguNamespace: "official",
					Version:       version3214.String(),
					UpgradeConfig: upgradeConfigPatch{
						AllowNamespaceSwitch: true,
					},
					PauseReconciliation: true,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toDoguCRPatch(tt.dogu)
			assert.Equalf(t, tt.want, got, "toDoguCR(%v)", tt.dogu)
		})
	}
}

func Test_toDoguCRPatchBytes(t *testing.T) {
	quantity2 := resource.MustParse("2Gi")
	storageClassName := "example-storage-class"
	tests := []struct {
		name    string
		dogu    *ecosystem.DoguInstallation
		want    string
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "ok",
			dogu: &ecosystem.DoguInstallation{
				Name:       postgresDoguName,
				Version:    version3214,
				ApiVersion: ecosystem.DoguApiVersionV2,
				Status:     "installed",
				Health:     ecosystem.AvailableHealthStatus,
				UpgradeConfig: ecosystem.UpgradeConfig{
					AllowNamespaceSwitch: true,
				},
				MinVolumeSize:    &quantity2,
				StorageClassName: &storageClassName,
				AdditionalMounts: []ecosystem.AdditionalMount{
					{SourceType: ecosystem.DataSourceConfigMap, Name: "test", Volume: "volume", Subfolder: subfolder},
				},
			},
			want:    "{\"spec\":{\"name\":\"postgresql\",\"doguNamespace\":\"official\",\"version\":\"3.2.1-4\",\"resources\":{\"dataVolumeSize\":\"\",\"minDataVolumeSize\":\"2Gi\",\"storageClassName\":\"example-storage-class\"},\"supportMode\":false,\"pauseReconciliation\":false,\"upgradeConfig\":{\"allowNamespaceSwitch\":true,\"forceUpgrade\":false},\"additionalMounts\":[{\"sourceType\":\"ConfigMap\",\"name\":\"test\",\"volume\":\"volume\",\"subfolder\":\"subfolder\"}]}}",
			wantErr: assert.NoError,
		},
		{
			name: "test default minVolumeSize",
			dogu: &ecosystem.DoguInstallation{
				Name:       postgresDoguName,
				Version:    version3214,
				ApiVersion: ecosystem.DoguApiVersionV2,
				Status:     "installed",
				Health:     ecosystem.AvailableHealthStatus,
				UpgradeConfig: ecosystem.UpgradeConfig{
					AllowNamespaceSwitch: true,
				},
				StorageClassName: &storageClassName,
				AdditionalMounts: []ecosystem.AdditionalMount{
					{SourceType: ecosystem.DataSourceConfigMap, Name: "test", Volume: "volume", Subfolder: subfolder},
				},
			},
			want:    "{\"spec\":{\"name\":\"postgresql\",\"doguNamespace\":\"official\",\"version\":\"3.2.1-4\",\"resources\":{\"dataVolumeSize\":\"\",\"minDataVolumeSize\":\"0\",\"storageClassName\":\"example-storage-class\"},\"supportMode\":false,\"pauseReconciliation\":false,\"upgradeConfig\":{\"allowNamespaceSwitch\":true,\"forceUpgrade\":false},\"additionalMounts\":[{\"sourceType\":\"ConfigMap\",\"name\":\"test\",\"volume\":\"volume\",\"subfolder\":\"subfolder\"}]}}",
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := toDoguCRPatchBytes(tt.dogu)
			if !tt.wantErr(t, err, fmt.Sprintf("toDoguCRPatchBytes(%v)", tt.dogu)) {
				return
			}
			assert.Equalf(t, tt.want, string(got), "toDoguCRPatchBytes(%v)", tt.dogu)
		})
	}
}

func Test_parseDoguCR_missingDoguNamespace(t *testing.T) {
	cr := &v3beta1.Dogu{
		Spec: v3beta1.DoguSpec{
			Name:    "postgresql",
			Version: version3214.String(),
		},
	}

	_, err := parseDoguCR(cr)

	assert.ErrorContains(t, err, "cannot load dogu CR as it cannot be parsed correctly")
}

func Test_getMinDataVolumeSize(t *testing.T) {
	tests := []struct {
		name      string
		resources v3beta1.DoguResources //nolint:staticcheck // legacy fields are still used by v2 dogus
		want      resource.Quantity
		wantErr   assert.ErrorAssertionFunc
	}{
		{
			name:      "default if nothing is set",
			resources: v3beta1.DoguResources{}, //nolint:staticcheck // legacy fields are still used by v2 dogus
			want:      defaultVolSize,
			wantErr:   assert.NoError,
		},
		{
			name:      "use deprecated DataVolumeSize",
			resources: v3beta1.DoguResources{DataVolumeSize: "25G"}, //nolint:staticcheck // legacy fields are still used by v2 dogus
			want:      volSize25G,
			wantErr:   assert.NoError,
		},
		{
			name: "prefer MinDataVolumeSize",
			resources: v3beta1.DoguResources{ //nolint:staticcheck // legacy fields are still used by v2 dogus
				DataVolumeSize:    "1G",
				MinDataVolumeSize: volSize25G,
			},
			want:    volSize25G,
			wantErr: assert.NoError,
		},
		{
			name:      "error on invalid deprecated DataVolumeSize",
			resources: v3beta1.DoguResources{DataVolumeSize: "abc"}, //nolint:staticcheck // legacy fields are still used by v2 dogus
			want:      resource.Quantity{},
			wantErr:   assert.Error,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := getMinDataVolumeSize(tt.resources)
			tt.wantErr(t, err)
			assert.True(t, tt.want.Equal(got), "want %s, got %s", tt.want.String(), got.String())
		})
	}
}

func Test_parseDoguCR_doguApiVersion(t *testing.T) {
	t.Run("should parse v3 dogu completely", func(t *testing.T) {
		pointInTime := metav1.NewTime(time.Date(2024, 9, 23, 10, 0, 0, 0, time.UTC))
		cr := &v3beta1.Dogu{
			ObjectMeta: metav1.ObjectMeta{Name: "postgresql", ResourceVersion: crResourceVersion},
			Spec: v3beta1.DoguSpec{
				Name:                "postgresql",
				DoguNamespace:       "official",
				Version:             "1.2.0+build.7",
				DoguApiVersion:      v3beta1.DoguApiVersionV3,
				Values:              apiextensionsv1.JSON{Raw: []byte(`{"replicas":2,"nested":{"key":"value"}}`)},
				MappedValues:        map[string]string{"logLevel": "debug"},
				PauseReconciliation: true,
				UpgradeConfig:       v3beta1.UpgradeConfig{AllowNamespaceSwitch: true},
				// fields of v2 dogus are not read for v3 dogus, even if they are invalid
				Resources:        v3beta1.DoguResources{DataVolumeSize: "not a quantity", StorageClassName: &storageClassName}, //nolint:staticcheck // set to check that v3 dogus ignore them
				AdditionalMounts: []v3beta1.DataMount{{SourceType: v3beta1.DataSourceConfigMap, Name: "cm", Volume: "data"}},   //nolint:staticcheck // set to check that v3 dogus ignore them
			},
			Status: v3beta1.DoguStatus{
				Status:           "installed",
				InstalledVersion: "1.1.0",
				StartedAt:        pointInTime,
				Conditions:       healthyCondition(metav1.ConditionTrue),
			},
		}

		got, err := parseDoguCR(cr)

		require.NoError(t, err)
		assert.Equal(t, &ecosystem.DoguInstallation{
			Name:                postgresDoguName,
			Version:             ecosystem.MustParseDoguVersion("1.2.0+build.7", ecosystem.DoguApiVersionV3),
			Status:              "installed",
			Health:              ecosystem.AvailableHealthStatus,
			InstalledVersion:    ecosystem.MustParseDoguVersion("1.1.0", ecosystem.DoguApiVersionV3),
			StartedAt:           pointInTime,
			UpgradeConfig:       ecosystem.UpgradeConfig{AllowNamespaceSwitch: true},
			PauseReconciliation: true,
			PersistenceContext:  persistenceContext,
			ApiVersion:          ecosystem.DoguApiVersionV3,
			Values:              map[string]any{"replicas": float64(2), "nested": map[string]any{"key": "value"}},
			MappedValues:        map[string]string{"logLevel": "debug"},
		}, got)
		assert.True(t, got.IsV3())
	})

	t.Run("should parse v3 dogu with dev version", func(t *testing.T) {
		cr := &v3beta1.Dogu{
			ObjectMeta: metav1.ObjectMeta{Name: "postgresql", ResourceVersion: crResourceVersion},
			Spec: v3beta1.DoguSpec{
				Name:           "postgresql",
				DoguNamespace:  "official",
				Version:        "0.0.1-dev.20261214.3",
				DoguApiVersion: v3beta1.DoguApiVersionV3,
			},
			Status: v3beta1.DoguStatus{InstalledVersion: "0.0.1-dev.20261213.1"},
		}

		got, err := parseDoguCR(cr)

		require.NoError(t, err)
		assert.Equal(t, "0.0.1-dev.20261214.3", got.Version.String())
		assert.Equal(t, ecosystem.DoguApiVersionV3, got.Version.ApiVersion())
		assert.Equal(t, "0.0.1-dev.20261213.1", got.InstalledVersion.String())
	})

	t.Run("should parse v3 dogu without values and installed version", func(t *testing.T) {
		for _, raw := range []string{"", "null", "{}"} {
			t.Run(fmt.Sprintf("values %q", raw), func(t *testing.T) {
				cr := &v3beta1.Dogu{
					ObjectMeta: metav1.ObjectMeta{Name: "postgresql", ResourceVersion: crResourceVersion},
					Spec: v3beta1.DoguSpec{
						Name:           "postgresql",
						DoguNamespace:  "official",
						Version:        "1.0.0",
						DoguApiVersion: v3beta1.DoguApiVersionV3,
						Values:         apiextensionsv1.JSON{Raw: []byte(raw)},
					},
				}

				got, err := parseDoguCR(cr)

				require.NoError(t, err)
				assert.Nil(t, got.Values)
				assert.Nil(t, got.MappedValues)
				assert.Equal(t, ecosystem.DoguVersion{}, got.InstalledVersion)
			})
		}
	})

	t.Run("should fail for v3 dogu with invalid fields", func(t *testing.T) {
		tests := []struct {
			name    string
			spec    v3beta1.DoguSpec
			status  v3beta1.DoguStatus
			wantErr string
		}{
			{
				name:    "invalid version",
				spec:    v3beta1.DoguSpec{Name: "postgresql", DoguNamespace: "official", Version: "not a version"},
				wantErr: "could not parse v3 dogu version \"not a version\"",
			},
			{
				name:    "invalid installed version",
				spec:    v3beta1.DoguSpec{Name: "postgresql", DoguNamespace: "official", Version: "1.0.0"},
				status:  v3beta1.DoguStatus{InstalledVersion: "also not a version"},
				wantErr: "could not parse v3 dogu version \"also not a version\"",
			},
			{
				name:    "invalid values",
				spec:    v3beta1.DoguSpec{Name: "postgresql", DoguNamespace: "official", Version: "1.0.0", Values: apiextensionsv1.JSON{Raw: []byte(`[1,2]`)}},
				wantErr: "cannot unmarshal",
			},
			{
				name:    "missing dogu namespace",
				spec:    v3beta1.DoguSpec{Name: "postgresql", Version: "1.0.0"},
				wantErr: "cannot load dogu CR as it cannot be parsed correctly",
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				tt.spec.DoguApiVersion = v3beta1.DoguApiVersionV3
				cr := &v3beta1.Dogu{ObjectMeta: metav1.ObjectMeta{Name: "postgresql"}, Spec: tt.spec, Status: tt.status}

				_, err := parseDoguCR(cr)

				require.Error(t, err)
				var internalErr *domainservice.InternalError
				assert.ErrorAs(t, err, &internalErr)
				assert.ErrorContains(t, err, "cannot load dogu CR as it cannot be parsed correctly")
				assert.ErrorContains(t, err, tt.wantErr)
			})
		}
	})

	t.Run("should fail for v3 dogu without dogu namespace", func(t *testing.T) {
		cr := &v3beta1.Dogu{
			Spec: v3beta1.DoguSpec{
				Name:           "postgresql",
				DoguApiVersion: v3beta1.DoguApiVersionV3,
			},
		}

		_, err := parseDoguCR(cr)

		assert.ErrorContains(t, err, "cannot load dogu CR as it cannot be parsed correctly")
	})

	for _, apiVersion := range []v3beta1.DoguApiVersion{v3beta1.DoguApiVersionV2, ""} {
		t.Run(fmt.Sprintf("should not detect v3 dogu for doguApiVersion %q", apiVersion), func(t *testing.T) {
			cr := &v3beta1.Dogu{
				ObjectMeta: metav1.ObjectMeta{Name: "postgresql", ResourceVersion: crResourceVersion},
				Spec: v3beta1.DoguSpec{
					Name:           "postgresql",
					DoguNamespace:  "official",
					Version:        version3214.String(),
					DoguApiVersion: apiVersion,
				},
			}

			got, err := parseDoguCR(cr)

			assert.NoError(t, err)
			assert.False(t, got.IsV3())
			assert.Equal(t, ecosystem.DoguApiVersionV2, got.ApiVersion)
			assert.Equal(t, version3214, got.Version)
			assert.Equal(t, &defaultVolSize, got.MinVolumeSize)
		})

		t.Run(fmt.Sprintf("should still fail on invalid version for doguApiVersion %q", apiVersion), func(t *testing.T) {
			cr := &v3beta1.Dogu{
				Spec: v3beta1.DoguSpec{
					Name:           "postgresql",
					DoguNamespace:  "official",
					Version:        "not a version",
					DoguApiVersion: apiVersion,
				},
			}

			_, err := parseDoguCR(cr)

			assert.ErrorContains(t, err, "cannot load dogu CR as it cannot be parsed correctly")
		})
	}
}

func healthyCondition(status metav1.ConditionStatus) []metav1.Condition {
	return []metav1.Condition{{Type: v3beta1.ConditionHealthy, Status: status}}
}

func newDoguCRWithStatus(apiVersion v3beta1.DoguApiVersion, status v3beta1.DoguStatus) *v3beta1.Dogu {
	return &v3beta1.Dogu{
		ObjectMeta: metav1.ObjectMeta{Name: "postgresql", ResourceVersion: crResourceVersion},
		Spec: v3beta1.DoguSpec{
			Name:           "postgresql",
			DoguNamespace:  "official",
			Version:        version3214.String(),
			DoguApiVersion: apiVersion,
		},
		Status: status,
	}
}

func Test_parseDoguCR_health(t *testing.T) {
	t.Run("v3 dogu", func(t *testing.T) {
		tests := []struct {
			name       string
			conditions []metav1.Condition
			want       ecosystem.HealthStatus
		}{
			{name: "healthy condition true", conditions: healthyCondition(metav1.ConditionTrue), want: ecosystem.AvailableHealthStatus},
			{name: "healthy condition false", conditions: healthyCondition(metav1.ConditionFalse), want: ecosystem.UnavailableHealthStatus},
			{name: "healthy condition unknown", conditions: healthyCondition(metav1.ConditionUnknown), want: string(v3beta1.UnknownHealthStatus)},
			{name: "healthy condition missing", conditions: nil, want: ecosystem.UnavailableHealthStatus},
			{
				name:       "only other conditions",
				conditions: []metav1.Condition{{Type: v3beta1.ConditionReady, Status: metav1.ConditionTrue}},
				want:       ecosystem.UnavailableHealthStatus,
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				cr := newDoguCRWithStatus(v3beta1.DoguApiVersionV3, v3beta1.DoguStatus{Conditions: tt.conditions})

				got, err := parseDoguCR(cr)

				assert.NoError(t, err)
				assert.Equal(t, tt.want, got.Health)
			})
		}

		t.Run("condition wins over contradicting status.health", func(t *testing.T) {
			cr := newDoguCRWithStatus(v3beta1.DoguApiVersionV3, v3beta1.DoguStatus{
				Health:     v3beta1.AvailableHealthStatus,
				Conditions: healthyCondition(metav1.ConditionFalse),
			})

			got, err := parseDoguCR(cr)

			assert.NoError(t, err)
			assert.Equal(t, ecosystem.UnavailableHealthStatus, got.Health)
		})
	})

	t.Run("v2 dogu", func(t *testing.T) {
		tests := []struct {
			name      string
			health    v3beta1.HealthStatus
			condition metav1.ConditionStatus
			want      ecosystem.HealthStatus
		}{
			{name: "status.health available wins over healthy condition false", health: v3beta1.AvailableHealthStatus, condition: metav1.ConditionFalse, want: ecosystem.AvailableHealthStatus},
			{name: "status.health unavailable wins over healthy condition true", health: v3beta1.UnavailableHealthStatus, condition: metav1.ConditionTrue, want: ecosystem.UnavailableHealthStatus},
			{name: "empty status.health stays pending", health: v3beta1.PendingHealthStatus, condition: metav1.ConditionTrue, want: ecosystem.PendingHealthStatus},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				cr := newDoguCRWithStatus(v3beta1.DoguApiVersionV2, v3beta1.DoguStatus{
					Health:     tt.health,
					Conditions: healthyCondition(tt.condition),
				})

				got, err := parseDoguCR(cr)

				assert.NoError(t, err)
				assert.Equal(t, tt.want, got.Health)
			})
		}
	})
}
