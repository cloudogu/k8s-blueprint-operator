package dogucr

import (
	"encoding/json"
	"errors"
	"fmt"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/cesapp-lib/core"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domainservice"
	"github.com/cloudogu/k8s-dogu-lib/v3/api/v3beta1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// defaultMinDataVolumeSize is the default size of a dogu volume, which the dogu-operator uses
// if neither minDataVolumeSize nor the deprecated dataVolumeSize is set in the dogu CR.
const defaultMinDataVolumeSize = "2Gi"

func parseDoguCR(cr *v3beta1.Dogu) (*ecosystem.DoguInstallation, error) {
	if cr == nil {
		return nil, &domainservice.InternalError{
			WrappedError: nil,
			Message:      "cannot parse dogu CR as it is nil",
		}
	}

	if isV3Dogu(cr) {
		return parseV3DoguCR(cr)
	}

	return parseV2DoguCR(cr)
}

// TODO: replace with (*v3beta1.Dogu).IsV3() as soon as k8s-dogu-lib PR #47 is released
func isV3Dogu(cr *v3beta1.Dogu) bool {
	return cr.Spec.DoguApiVersion == v3beta1.DoguApiVersionV3
}

// parseV3DoguCR parses only the fields of a v3 dogu, which are needed to recognize it.
// Fields which could fail to parse (e.g. version or volume size) are skipped on purpose, as v3 dogus may contain values which are invalid for v2 dogus.
func parseV3DoguCR(cr *v3beta1.Dogu) (*ecosystem.DoguInstallation, error) {
	doguName, nameErr := parseDoguName(cr)
	if nameErr != nil {
		return nil, &domainservice.InternalError{
			WrappedError: nameErr,
			Message:      "cannot load dogu CR as it cannot be parsed correctly",
		}
	}

	return &ecosystem.DoguInstallation{
		Name:   doguName,
		IsV3:   true,
		Health: healthFromConditions(cr.Status),
	}, nil
}

func parseV2DoguCR(cr *v3beta1.Dogu) (*ecosystem.DoguInstallation, error) {
	// parse dogu fields
	version, versionErr := core.ParseVersion(cr.Spec.Version)
	var installedVersion core.Version
	var installedVersionErr error
	if cr.Status.InstalledVersion != "" {
		installedVersion, installedVersionErr = core.ParseVersion(cr.Status.InstalledVersion)
	}
	doguName, nameErr := parseDoguName(cr)

	// the dogu-operator has a default of 2Gi if this field is 0 or not set
	// this getter gives us 2Gi if the field is 0 and also respects the deprecated field
	// for the state diff, we want the 2Gi but the consequence is,
	// that we maybe override an empty value with the default 2Gi if we update the Dogu CR for any reason.
	minVolumeSize, volumeSizeErr := getMinDataVolumeSize(cr.Spec.Resources)

	err := errors.Join(versionErr, nameErr, volumeSizeErr, installedVersionErr)
	if err != nil {
		return nil, &domainservice.InternalError{
			WrappedError: err,
			Message:      "cannot load dogu CR as it cannot be parsed correctly",
		}
	}

	// parse persistence context
	persistenceContext := make(map[string]interface{}, 1)
	persistenceContext[doguInstallationRepoContextKey] = doguInstallationRepoContext{
		resourceVersion: cr.GetResourceVersion(),
	}

	return &ecosystem.DoguInstallation{
		Name:               doguName,
		Version:            version,
		Status:             cr.Status.Status,
		Health:             ecosystem.HealthStatus(cr.Status.Health),
		InstalledVersion:   installedVersion,
		StartedAt:          cr.Status.StartedAt,
		UpgradeConfig:      ecosystem.UpgradeConfig{AllowNamespaceSwitch: cr.Spec.UpgradeConfig.AllowNamespaceSwitch},
		MinVolumeSize:      &minVolumeSize,
		StorageClassName:   cr.Spec.Resources.StorageClassName,
		PersistenceContext: persistenceContext,
		AdditionalMounts:   parseAdditionalMounts(cr.Spec.AdditionalMounts),
	}, nil
}

// healthFromConditions determines the health of a v3 dogu from its condition Healthy.
//
// TODO: replace with (v3beta1.DoguStatus).GetHealthStatus() as soon as k8s-dogu-lib PR #47 is released
func healthFromConditions(status v3beta1.DoguStatus) ecosystem.HealthStatus {
	if meta.IsStatusConditionTrue(status.Conditions, v3beta1.ConditionHealthy) {
		return ecosystem.AvailableHealthStatus
	}

	return ecosystem.UnavailableHealthStatus
}

func parseDoguName(cr *v3beta1.Dogu) (cescommons.QualifiedName, error) {
	return cescommons.NewQualifiedName(cescommons.Namespace(cr.Spec.DoguNamespace), cescommons.SimpleName(cr.Spec.Name))
}

// getMinDataVolumeSize returns the minimal data volume size of the dogu. It respects the deprecated field
// dataVolumeSize and falls back to the default of the dogu-operator if no size is set.
// This replicates the getter of v2 dogu CRs, which is not available for v3beta1.
func getMinDataVolumeSize(resources v3beta1.DoguResources) (resource.Quantity, error) {
	if !resources.MinDataVolumeSize.IsZero() {
		return resources.MinDataVolumeSize, nil
	}
	// as long as the deprecated field is still present:
	if resources.DataVolumeSize != "" {
		return resource.ParseQuantity(resources.DataVolumeSize)
	}
	return resource.MustParse(defaultMinDataVolumeSize), nil
}

func parseAdditionalMounts(mounts []v3beta1.DataMount) []ecosystem.AdditionalMount {
	var result []ecosystem.AdditionalMount
	for _, m := range mounts {
		result = append(result, ecosystem.AdditionalMount{
			SourceType: ecosystem.DataSourceType(m.SourceType),
			Name:       m.Name,
			Volume:     m.Volume,
			Subfolder:  m.Subfolder,
		})
	}
	return result
}

func toDoguCR(dogu *ecosystem.DoguInstallation) *v3beta1.Dogu {
	var minVolumeSize = ecosystem.VolumeSize{}
	if dogu.MinVolumeSize != nil {
		minVolumeSize = *dogu.MinVolumeSize
	}

	return &v3beta1.Dogu{
		TypeMeta: metav1.TypeMeta{},
		ObjectMeta: metav1.ObjectMeta{
			Name: string(dogu.Name.SimpleName),
			Labels: map[string]string{
				"app":                          "ces",
				"k8s.cloudogu.com/app":         "ces",
				"dogu.name":                    string(dogu.Name.SimpleName),
				"k8s.cloudogu.com/dogu.name":   string(dogu.Name.SimpleName),
				"app.kubernetes.io/name":       string(dogu.Name.SimpleName),
				"app.kubernetes.io/version":    dogu.Version.String(),
				"app.kubernetes.io/part-of":    "ces",
				"app.kubernetes.io/managed-by": "k8s-blueprint-operator",
			},
		},
		Spec: v3beta1.DoguSpec{
			Name:          string(dogu.Name.SimpleName),
			DoguNamespace: string(dogu.Name.Namespace),
			Version:       dogu.Version.Raw,
			// dogus installed via blueprint are always v2 dogus for now
			DoguApiVersion: v3beta1.DoguApiVersionV2,
			Resources: v3beta1.DoguResources{
				// always set MinDataVolumeSize instead of the deprecated DataVolumeSize
				// the dogu-operator has a default of 2GiB if this field is 0 or not set
				// we just always set this value, if a new dogu CR is created via blueprint
				MinDataVolumeSize: minVolumeSize,
				StorageClassName:  dogu.StorageClassName,
			},
			SupportMode:         false,
			PauseReconciliation: false, // should be always false on installation
			UpgradeConfig: v3beta1.UpgradeConfig{
				AllowNamespaceSwitch: dogu.UpgradeConfig.AllowNamespaceSwitch,
				ForceUpgrade:         false,
			},
			AdditionalMounts: toDoguCRAdditionalMounts(dogu.AdditionalMounts),
		},
		Status: v3beta1.DoguStatus{},
	}
}

func toDoguCRAdditionalMounts(mounts []ecosystem.AdditionalMount) []v3beta1.DataMount {
	var result []v3beta1.DataMount
	for _, m := range mounts {
		result = append(result, v3beta1.DataMount{
			SourceType: v3beta1.DataSourceType(m.SourceType),
			Name:       m.Name,
			Volume:     m.Volume,
			Subfolder:  m.Subfolder,
		})
	}
	return result
}

type doguCRPatch struct {
	Spec doguSpecPatch `json:"spec"`
}

type doguSpecPatch struct {
	// do not use omitempty, because we cannot delete things then
	Name                string              `json:"name"`
	DoguNamespace       string              `json:"doguNamespace"`
	Version             string              `json:"version"`
	Resources           doguResourcesPatch  `json:"resources"`
	SupportMode         bool                `json:"supportMode"`
	PauseReconciliation bool                `json:"pauseReconciliation"`
	UpgradeConfig       upgradeConfigPatch  `json:"upgradeConfig"`
	AdditionalMounts    []v3beta1.DataMount `json:"additionalMounts"`
}

type upgradeConfigPatch struct {
	AllowNamespaceSwitch bool `json:"allowNamespaceSwitch"`
	ForceUpgrade         bool `json:"forceUpgrade"`
}

// DoguResources defines the physical resources used by the dogu.
type doguResourcesPatch struct {
	// DataVolumeSize
	// Deprecated: use MinDataVolumeSize instead. Only set it to correct possibly wrong dogu CRs
	DataVolumeSize    string            `json:"dataVolumeSize"`
	MinDataVolumeSize resource.Quantity `json:"minDataVolumeSize"`
	StorageClassName  *string           `json:"storageClassName"`
}

func toDoguCRPatch(dogu *ecosystem.DoguInstallation) *doguCRPatch {
	var minVolumeSize = ecosystem.VolumeSize{}
	if dogu.MinVolumeSize != nil {
		minVolumeSize = *dogu.MinVolumeSize
	}

	return &doguCRPatch{
		Spec: doguSpecPatch{
			Name:          string(dogu.Name.SimpleName),
			DoguNamespace: string(dogu.Name.Namespace),
			Version:       dogu.Version.Raw,
			Resources: doguResourcesPatch{
				// replace the deprecated value from the dogu CR with an empty string and also set the new one
				// the dogu-operator has a default of 2Gi if this field is 0 or not set
				// we just always set this value, if a new dogu CR is created via blueprint
				DataVolumeSize:    "",
				MinDataVolumeSize: minVolumeSize,
				StorageClassName:  dogu.StorageClassName,
			},
			// always set this to false as a dogu cannot start in support mode
			SupportMode:         false,
			PauseReconciliation: dogu.PauseReconciliation,
			UpgradeConfig: upgradeConfigPatch{
				AllowNamespaceSwitch: dogu.UpgradeConfig.AllowNamespaceSwitch,
				// this is a useful default as long as blueprints itself have no forceUpgrade flag implemented
				ForceUpgrade: false,
			},
			AdditionalMounts: toDoguCRAdditionalMounts(dogu.AdditionalMounts),
		},
	}
}

func toDoguCRPatchBytes(dogu *ecosystem.DoguInstallation) ([]byte, error) {
	crPatch := toDoguCRPatch(dogu)
	patch, err := json.Marshal(crPatch)
	if err != nil {
		return []byte{}, &domainservice.InternalError{
			WrappedError: err,
			Message:      fmt.Sprintf("cannot patch dogu CR for dogu %q", dogu.Name),
		}
	}
	return patch, nil
}
