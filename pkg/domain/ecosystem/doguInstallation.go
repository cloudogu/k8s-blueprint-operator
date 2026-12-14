package ecosystem

import (
	"fmt"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DoguInstallation represents an installed or to be installed dogu in the ecosystem.
type DoguInstallation struct {
	// Name identifies the dogu by simple dogu name and namespace.
	Name cescommons.QualifiedName
	// Version is the desired version of the dogu
	Version DoguVersion
	// Status is the installation status of the dogu in the ecosystem
	Status string
	// Health is the current health status of the dogu in the ecosystem
	Health HealthStatus
	// InstalledVersion is the current version of the dogu
	InstalledVersion DoguVersion
	// StartedAt contains the time of the last restart of the dogu.
	StartedAt metav1.Time
	// UpgradeConfig contains configuration for dogu upgrades
	UpgradeConfig UpgradeConfig
	// PauseReconciliation indicates whether the reconciliation loop should be running (pauseReconciliation=false) or not (pauseReconciliation=true).
	PauseReconciliation bool
	// PersistenceContext can hold generic values needed for persistence with repositories, e.g. version counters or transaction contexts.
	// This field has a generic map type as the values within it highly depend on the used type of repository.
	// This field should be ignored in the whole domain.
	PersistenceContext map[string]interface{}
	// MinVolumeSize is the minimum storage of the dogu. This field is optional and can be nil to indicate that no
	// storage is needed.
	MinVolumeSize *VolumeSize
	// StorageClassName is the name of the storage class to be used by the dogu volume.
	// For the difference between null and empty string, see the appropriate kubernetes documentation:
	// https://kubernetes.io/docs/concepts/storage/persistent-volumes/#class-1
	StorageClassName *string
	// AdditionalMounts provides the possibility to mount additional data into the dogu.
	AdditionalMounts []AdditionalMount
	// ApiVersion defines whether the dogu is a v2 dogu or a helm-chart based v3 dogu.
	ApiVersion DoguApiVersion
	// Values are free chart values of a v3 dogu.
	Values map[string]any
	// MappedValues are meta values of a v3 dogu, defined in its dogu-values-metadata.yaml.
	MappedValues map[string]string
}

type ReverseProxyConfig struct {
	MaxBodySize      *BodySize
	RewriteTarget    RewriteTarget
	AdditionalConfig AdditionalConfig
}

func (r *ReverseProxyConfig) IsEmpty() bool {
	return r.MaxBodySize == nil && r.RewriteTarget == "" && r.AdditionalConfig == ""
}

// UpgradeConfig contains configuration hints regarding aspects during the upgrade of dogus.
type UpgradeConfig struct {
	// AllowNamespaceSwitch lets a dogu switch its dogu namespace during an upgrade. The dogu must be technically the
	// same dogu which did reside in a different namespace. The remote dogu's version must be equal to or greater than
	// the version of the local dogu.
	AllowNamespaceSwitch bool `json:"allowNamespaceSwitch,omitempty"`
}

type DataSourceType string

const (
	// DataSourceConfigMap mounts a config map as a data source.
	DataSourceConfigMap DataSourceType = "ConfigMap"
	// DataSourceSecret mounts a secret as a data source.
	DataSourceSecret DataSourceType = "Secret"
)

// AdditionalMount is a description of what data should be mounted to a specific Dogu volume (already defined in dogu.json).
type AdditionalMount struct {
	// SourceType defines where the data is coming from.
	// Valid options are:
	//   ConfigMap - data stored in a kubernetes ConfigMap.
	//   Secret - data stored in a kubernetes Secret.
	SourceType DataSourceType
	// Name is the name of the data source.
	Name string
	// Volume is the name of the volume to which the data should be mounted. It is defined in the respective dogu.json.
	Volume string
	// Subfolder defines a subfolder in which the data should be put within the volume.
	Subfolder string
}

// InstallDogu is a factory for new v2 DoguInstallation's.
func InstallDogu(
	name cescommons.QualifiedName,
	version *DoguVersion,
	minVolumeSize *VolumeSize,
	storageClassName *string,
	additionalMounts []AdditionalMount) *DoguInstallation {

	doguVersion := DoguVersion{}
	if version != nil {
		doguVersion = *version
	}

	return &DoguInstallation{
		Name:             name,
		Version:          doguVersion,
		ApiVersion:       DoguApiVersionV2,
		UpgradeConfig:    UpgradeConfig{AllowNamespaceSwitch: false},
		MinVolumeSize:    minVolumeSize,
		StorageClassName: storageClassName,
		AdditionalMounts: additionalMounts,
	}
}

// InstallV3Dogu is a factory for v3 DoguInstallation's.
func InstallV3Dogu(
	name cescommons.QualifiedName,
	version *DoguVersion,
	values map[string]any,
	mappedValues map[string]string) *DoguInstallation {

	doguVersion := DoguVersion{}
	if version != nil {
		doguVersion = *version
	}

	return &DoguInstallation{
		Name:          name,
		Version:       doguVersion,
		ApiVersion:    DoguApiVersionV3,
		UpgradeConfig: UpgradeConfig{AllowNamespaceSwitch: false},
		Values:        values,
		MappedValues:  mappedValues,
	}
}

// IsV3 returns true if the dogu is a helm-chart based v3 dogu.
func (dogu *DoguInstallation) IsV3() bool {
	return dogu.ApiVersion == DoguApiVersionV3
}

func (dogu *DoguInstallation) IsHealthy() bool {
	return dogu.Health == AvailableHealthStatus
}

func (dogu *DoguInstallation) IsVersionUpToDate() bool {
	return dogu.Version.IsEqualTo(dogu.InstalledVersion)
}

func (dogu *DoguInstallation) IsConfigUpToDate(globalConfigUpdateTime *metav1.Time, doguConfigUpdateTime *metav1.Time, sensitiveDoguConfigUpdateTime *metav1.Time) bool {
	return !dogu.StartedAt.Before(globalConfigUpdateTime) &&
		!dogu.StartedAt.Before(doguConfigUpdateTime) &&
		!dogu.StartedAt.Before(sensitiveDoguConfigUpdateTime)
}

func (dogu *DoguInstallation) Upgrade(newVersion *DoguVersion) {
	dogu.Version = DoguVersion{}
	if newVersion != nil {
		dogu.Version = *newVersion
	}

	dogu.UpgradeConfig.AllowNamespaceSwitch = false
}

// MigrateToV3 switches an installed v2 dogu to a v3 dogu with the given chart version and values.
// The dogu-operator migrates the dogu as soon as its CR is switched to v3.
// The resource config and additional mounts are kept, as they are ignored for v3 dogus.
func (dogu *DoguInstallation) MigrateToV3(chartVersion *DoguVersion, values map[string]any, mappedValues map[string]string) {
	dogu.ApiVersion = DoguApiVersionV3
	dogu.Upgrade(chartVersion)
	dogu.UpdateValues(values, mappedValues)
}

func (dogu *DoguInstallation) SwitchNamespace(newNamespace cescommons.Namespace, isNamespaceSwitchAllowed bool) error {
	if !isNamespaceSwitchAllowed {
		return fmt.Errorf("not allowed to switch dogu namespace from %q to %q", dogu.Name.Namespace, newNamespace)
	}
	dogu.Name.Namespace = newNamespace
	dogu.UpgradeConfig.AllowNamespaceSwitch = true
	return nil
}

func (dogu *DoguInstallation) UpdateMinVolumeSize(size *VolumeSize) {
	dogu.MinVolumeSize = size
}

func (dogu *DoguInstallation) UpdateAdditionalMounts(mounts []AdditionalMount) {
	dogu.AdditionalMounts = mounts
}

// UpdateValues replaces the values and mapped values of a v3 dogu completely.
func (dogu *DoguInstallation) UpdateValues(values map[string]any, mappedValues map[string]string) {
	dogu.Values = values
	dogu.MappedValues = mappedValues
}

func (dogu *DoguInstallation) SetReconciliationPaused(isPaused bool) {
	dogu.PauseReconciliation = isPaused
}
