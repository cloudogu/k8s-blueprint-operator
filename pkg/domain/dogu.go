package domain

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"strings"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
)

// Dogu defines a Dogu, its version, and the installation state in which it is supposed to be after a blueprint
// was applied.
type Dogu struct {
	// Name defines the name of the dogu, e.g. "official/postgresql"
	Name cescommons.QualifiedName
	// Version defines the version of the dogu that is to be installed. Must not be empty if the targetState is "present";
	// otherwise it is optional and is not going to be interpreted.
	Version *ecosystem.DoguVersion
	// Absent defines if the dogu should be absent in the ecosystem. Defaults to false.
	Absent bool
	// MinVolumeSize is the minimum storage of the dogu. 0 indicates that the default size should be set.
	// Reducing this value below the actual volume size has no impact as we do not support downsizing.
	MinVolumeSize *ecosystem.VolumeSize
	// StorageClassName is the name of the storage class to be used by the dogu volume.
	// For the difference between null and empty string, see the appropriate kubernetes documentation:
	// https://kubernetes.io/docs/concepts/storage/persistent-volumes/#class-1
	StorageClassName *string
	// AdditionalMounts provides the possibility to mount additional data into the dogu.
	AdditionalMounts []ecosystem.AdditionalMount
	// ApiVersion defines whether the dogu is a v2 dogu or a helm-chart based v3 dogu.
	ApiVersion ecosystem.DoguApiVersion
	// Values are free chart values of a v3 dogu.
	Values map[string]any
	// MappedValues are meta values of a v3 dogu, defined in its dogu-values-metadata.yaml.
	MappedValues map[string]string
}

// IsV3 returns true if the dogu is a helm-chart based v3 dogu.
func (dogu Dogu) IsV3() bool {
	return dogu.ApiVersion == ecosystem.DoguApiVersionV3
}

// CanSwitchApiVersionFrom reports whether this blueprint dogu may switch from the given installed dogu API version.
// Only present dogus may be migrated from v2 to v3, which is done by the dogu-operator.
// Absent dogus must keep their installed dogu API version, as a dogu is either migrated or deleted.
func (dogu Dogu) CanSwitchApiVersionFrom(installed ecosystem.DoguApiVersion) bool {
	from, to := installed.OrDefault(), dogu.ApiVersion.OrDefault()
	return from == to || (!dogu.Absent && from == ecosystem.DoguApiVersionV2 && to == ecosystem.DoguApiVersionV3)
}

// validate checks if the Dogu is semantically correct.
func (dogu Dogu) validate() error {
	var errorList []error

	if !dogu.Absent && (dogu.Version == nil || *dogu.Version == ecosystem.DoguVersion{}) {
		errorList = append(errorList, fmt.Errorf("dogu version must not be empty: %s", dogu.Name))
	}
	// minVolumeSize is already checked while unmarshalling json/yaml

	for _, mount := range dogu.AdditionalMounts {
		if mount.SourceType != ecosystem.DataSourceConfigMap && mount.SourceType != ecosystem.DataSourceSecret {
			errorList = append(errorList, fmt.Errorf(
				"dogu additional mounts sourceType must be one of '%s', '%s': %s",
				ecosystem.DataSourceConfigMap,
				ecosystem.DataSourceSecret,
				dogu.Name,
			))
		}
		if strings.HasPrefix(mount.Subfolder, "/") {
			errorList = append(errorList, fmt.Errorf("dogu additional mounts Subfolder must be a relative path : %s", dogu.Name))
		}
	}

	// Only v2 dogus may use a platformConfig, absent ones included.
	if dogu.IsV3() && (dogu.MinVolumeSize != nil || dogu.StorageClassName != nil || len(dogu.AdditionalMounts) > 0) {
		errorList = append(errorList, fmt.Errorf("platformConfig is not allowed for V3 dogu %q; configure it via values or mappedValues", dogu.Name))
	}

	// Only V3 dogus may use values and mappedValues, absent ones included.
	if !dogu.IsV3() && (len(dogu.Values) > 0 || len(dogu.MappedValues) > 0) {
		errorList = append(errorList, fmt.Errorf("values and mappedValues are only allowed for V3 dogus (dogu %q has doguApiVersion %s)", dogu.Name, ecosystem.DoguApiVersionV2))
	}

	err := errors.Join(errorList...)
	if err != nil {
		err = fmt.Errorf("dogu is invalid: %w", err)
	}
	return err
}

func FindDoguByName(dogus []Dogu, name cescommons.SimpleName) (Dogu, bool) {
	for _, dogu := range dogus {
		if dogu.Name.SimpleName == name {
			return dogu, true
		}
	}
	return Dogu{}, false
}

// valuesEqual compares the values of v3 dogus. nil and an empty map are considered equal.
// Nested values are compared deeply.
func valuesEqual(a, b map[string]any) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	return reflect.DeepEqual(a, b)
}

// mappedValuesEqual compares the mapped values of v3 dogus. nil and an empty map are considered equal.
func mappedValuesEqual(a, b map[string]string) bool {
	return maps.Equal(a, b)
}
