package dogucr

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domainservice"
	"github.com/cloudogu/k8s-dogu-lib/v3/api/v3beta1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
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

	if cr.IsV3() {
		return parseV3DoguCR(cr)
	}

	return parseV2DoguCR(cr)
}

// parseV3DoguCR parses a helm-chart based v3 dogu.
func parseV3DoguCR(cr *v3beta1.Dogu) (*ecosystem.DoguInstallation, error) {
	version, versionErr := ecosystem.ParseDoguVersion(cr.Spec.Version, ecosystem.DoguApiVersionV3)
	var installedVersion ecosystem.DoguVersion
	var installedVersionErr error

	if cr.Status.InstalledVersion != "" {
		installedVersion, installedVersionErr = ecosystem.ParseDoguVersion(cr.Status.InstalledVersion, ecosystem.DoguApiVersionV3)
	}

	doguName, nameErr := cr.GetQualifiedName()
	values, valuesErr := parseValues(cr.Spec.Values)

	err := errors.Join(versionErr, nameErr, installedVersionErr, valuesErr)
	if err != nil {
		return nil, &domainservice.InternalError{
			WrappedError: err,
			Message:      "cannot load dogu CR as it cannot be parsed correctly",
		}
	}

	var mappedValues map[string]string
	if len(cr.Spec.MappedValues) > 0 {
		mappedValues = cr.Spec.MappedValues
	}

	return &ecosystem.DoguInstallation{
		Name:       doguName,
		Version:    version,
		ApiVersion: ecosystem.DoguApiVersionV3,
		Status:     cr.Status.Status,
		// for v3 dogus, the health is derived from the condition Healthy
		Health:              ecosystem.HealthStatus(cr.Status.GetHealthStatus()),
		InstalledVersion:    installedVersion,
		StartedAt:           cr.Status.StartedAt,
		UpgradeConfig:       ecosystem.UpgradeConfig{AllowNamespaceSwitch: cr.Spec.UpgradeConfig.AllowNamespaceSwitch},
		PauseReconciliation: cr.Spec.PauseReconciliation,
		PersistenceContext:  newPersistenceContext(cr),
		Values:              values,
		MappedValues:        mappedValues,
	}, nil
}

// parseValues unmarshals the chart values of a v3 dogu. Missing or empty values result in nil.
func parseValues(rawValues apiextensionsv1.JSON) (map[string]any, error) {
	if len(rawValues.Raw) == 0 {
		return nil, nil
	}

	var values map[string]any
	err := json.Unmarshal(rawValues.Raw, &values)
	if err != nil {
		return nil, fmt.Errorf("cannot parse values of v3 dogu: %w", err)
	}

	if len(values) == 0 {
		return nil, nil
	}

	return values, nil
}

func newPersistenceContext(cr *v3beta1.Dogu) map[string]interface{} {
	persistenceContext := make(map[string]interface{}, 1)
	persistenceContext[doguInstallationRepoContextKey] = doguInstallationRepoContext{
		resourceVersion: cr.GetResourceVersion(),
	}

	return persistenceContext
}

func parseV2DoguCR(cr *v3beta1.Dogu) (*ecosystem.DoguInstallation, error) {
	// parse dogu fields
	version, versionErr := ecosystem.ParseDoguVersion(cr.Spec.Version, ecosystem.DoguApiVersionV2)
	var installedVersion ecosystem.DoguVersion
	var installedVersionErr error
	if cr.Status.InstalledVersion != "" {
		installedVersion, installedVersionErr = ecosystem.ParseDoguVersion(cr.Status.InstalledVersion, ecosystem.DoguApiVersionV2)
	}
	doguName, nameErr := cr.GetQualifiedName()

	// the dogu-operator has a default of 2Gi if this field is 0 or not set
	// this getter gives us 2Gi if the field is 0 and also respects the deprecated field
	// for the state diff, we want the 2Gi but the consequence is,
	// that we maybe override an empty value with the default 2Gi if we update the Dogu CR for any reason.
	minVolumeSize, volumeSizeErr := getMinDataVolumeSize(cr.Spec.Resources) //nolint:staticcheck // legacy fields are still used by v2 dogus

	err := errors.Join(versionErr, nameErr, volumeSizeErr, installedVersionErr)
	if err != nil {
		return nil, &domainservice.InternalError{
			WrappedError: err,
			Message:      "cannot load dogu CR as it cannot be parsed correctly",
		}
	}

	return &ecosystem.DoguInstallation{
		Name:               doguName,
		Version:            version,
		ApiVersion:         ecosystem.DoguApiVersionV2,
		Status:             cr.Status.Status,
		Health:             ecosystem.HealthStatus(cr.Status.Health),
		InstalledVersion:   installedVersion,
		StartedAt:          cr.Status.StartedAt,
		UpgradeConfig:      ecosystem.UpgradeConfig{AllowNamespaceSwitch: cr.Spec.UpgradeConfig.AllowNamespaceSwitch},
		MinVolumeSize:      &minVolumeSize,
		StorageClassName:   cr.Spec.Resources.StorageClassName, //nolint:staticcheck // legacy fields are still used by v2 dogus
		PersistenceContext: newPersistenceContext(cr),
		AdditionalMounts:   parseAdditionalMounts(cr.Spec.AdditionalMounts), //nolint:staticcheck // legacy fields are still used by v2 dogus
	}, nil
}

// getMinDataVolumeSize returns the minimal data volume size of the dogu. It respects the deprecated field
// dataVolumeSize and falls back to the default of the dogu-operator if no size is set.
// This replicates the getter of v2 dogu CRs, which is not available for v3beta1.
func getMinDataVolumeSize(resources v3beta1.DoguResources) (resource.Quantity, error) { //nolint:staticcheck // legacy fields are still used by v2 dogus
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

func toDoguCR(dogu *ecosystem.DoguInstallation) (*v3beta1.Dogu, error) {
	cr := &v3beta1.Dogu{
		TypeMeta: metav1.TypeMeta{},
		ObjectMeta: metav1.ObjectMeta{
			Name: string(dogu.Name.SimpleName),
			Labels: map[string]string{
				"app":                          "ces",
				"k8s.cloudogu.com/app":         "ces",
				"dogu.name":                    string(dogu.Name.SimpleName),
				"k8s.cloudogu.com/dogu.name":   string(dogu.Name.SimpleName),
				"app.kubernetes.io/name":       string(dogu.Name.SimpleName),
				"app.kubernetes.io/version":    toVersionLabel(dogu.Version),
				"app.kubernetes.io/part-of":    "ces",
				"app.kubernetes.io/managed-by": "k8s-blueprint-operator",
			},
		},
		Spec: v3beta1.DoguSpec{
			Name:                string(dogu.Name.SimpleName),
			DoguNamespace:       string(dogu.Name.Namespace),
			Version:             dogu.Version.String(),
			SupportMode:         false, //nolint:staticcheck // legacy fields are still used by v2 dogus
			PauseReconciliation: false, // should be always false on installation
			UpgradeConfig: v3beta1.UpgradeConfig{
				AllowNamespaceSwitch: dogu.UpgradeConfig.AllowNamespaceSwitch,
				ForceUpgrade:         false,
			},
		},
		Status: v3beta1.DoguStatus{},
	}

	if dogu.IsV3() {
		values, err := marshalValues(dogu.Values)
		if err != nil {
			return nil, fmt.Errorf("cannot marshal values of v3 dogu: %w", err)
		}
		// v3 dogus are configured via values only, so resources and additional mounts are not set
		cr.Spec.DoguApiVersion = v3beta1.DoguApiVersionV3
		cr.Spec.Values = apiextensionsv1.JSON{Raw: values}
		cr.Spec.MappedValues = dogu.MappedValues

		return cr, nil
	}

	var minVolumeSize = ecosystem.VolumeSize{}
	if dogu.MinVolumeSize != nil {
		minVolumeSize = *dogu.MinVolumeSize
	}

	cr.Spec.DoguApiVersion = v3beta1.DoguApiVersionV2
	cr.Spec.Resources = v3beta1.DoguResources{ //nolint:staticcheck // legacy fields are still used by v2 dogus
		// always set MinDataVolumeSize instead of the deprecated DataVolumeSize
		// the dogu-operator has a default of 2GiB if this field is 0 or not set
		// we just always set this value, if a new dogu CR is created via blueprint
		MinDataVolumeSize: minVolumeSize,
		StorageClassName:  dogu.StorageClassName,
	}
	cr.Spec.AdditionalMounts = toDoguCRAdditionalMounts(dogu.AdditionalMounts) //nolint:staticcheck // legacy fields are still used by v2 dogus

	return cr, nil
}

// toVersionLabel returns the version without build metadata, as '+' is not allowed in label values.
func toVersionLabel(version ecosystem.DoguVersion) string {
	withoutBuildMetadata, _, _ := strings.Cut(version.String(), "+")

	return withoutBuildMetadata
}

// marshalValues marshals the chart values of a v3 dogu. Missing values result in an empty object, so that
// the values in the dogu CR are replaced completely.
func marshalValues(values map[string]any) ([]byte, error) {
	return json.Marshal(emptyIfNil(values))
}

// emptyIfNil returns an empty map for nil, so that it is serialized as an empty JSON object instead of null.
func emptyIfNil[V any](m map[string]V) map[string]V {
	if m == nil {
		return map[string]V{}
	}

	return m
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
			Version:       dogu.Version.String(),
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

// jsonPatchOpAdd adds a value or replaces it if the path already exists.
const jsonPatchOpAdd = "add"

type jsonPatchOperation struct {
	Op    string `json:"op"`
	Path  string `json:"path"`
	Value any    `json:"value"`
}

// toV3DoguCRJSONPatchBytes creates a JSON patch (RFC 6902) for v3 dogus.
// Unlike a merge patch, it replaces values and mapped values completely, so that keys which were added manually to the dogu CR are removed.
// "add" is used instead of "replace", because "replace" fails if the path does not exist.
func toV3DoguCRJSONPatchBytes(dogu *ecosystem.DoguInstallation) ([]byte, error) {
	patch, err := json.Marshal([]jsonPatchOperation{
		{Op: jsonPatchOpAdd, Path: "/spec/doguApiVersion", Value: v3beta1.DoguApiVersionV3},
		{Op: jsonPatchOpAdd, Path: "/spec/doguNamespace", Value: string(dogu.Name.Namespace)},
		{Op: jsonPatchOpAdd, Path: "/spec/version", Value: dogu.Version.String()},
		{Op: jsonPatchOpAdd, Path: "/spec/values", Value: emptyIfNil(dogu.Values)},
		{Op: jsonPatchOpAdd, Path: "/spec/mappedValues", Value: emptyIfNil(dogu.MappedValues)},
		{Op: jsonPatchOpAdd, Path: "/spec/pauseReconciliation", Value: dogu.PauseReconciliation},
	})

	if err != nil {
		return nil, fmt.Errorf("cannot marshal json patch for v3 dogu: %w", err)
	}

	return patch, nil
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
