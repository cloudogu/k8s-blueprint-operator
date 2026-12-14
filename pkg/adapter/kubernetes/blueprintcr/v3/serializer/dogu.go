package serializer

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	bpv3 "github.com/cloudogu/k8s-blueprint-lib/v3/api/v3"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/utils/ptr"

	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
)

func ConvertDogus(dogus []bpv3.Dogu) ([]domain.Dogu, error) {
	var convertedDogus []domain.Dogu
	var errorList []error

	for _, dogu := range dogus {
		result := domain.Dogu{}
		name, err := cescommons.QualifiedNameFromString(dogu.Name)
		if err != nil {
			errorList = append(errorList, err)
			continue
		}
		result.Name = name

		apiVersion, err := convertDoguApiVersionFromDTOToDomain(dogu.DoguApiVersion)
		if err != nil {
			errorList = append(errorList, fmt.Errorf("could not convert dogu api version of target dogu %q: %w", dogu.Name, err))
			continue
		}
		result.ApiVersion = apiVersion

		var version *ecosystem.DoguVersion
		if dogu.Version != nil && *dogu.Version != "" {
			doguVersion, err := ecosystem.ParseDoguVersion(*dogu.Version, apiVersion)
			version = &doguVersion
			if err != nil {
				errorList = append(errorList, fmt.Errorf("could not parse version of target dogu %q: %w", dogu.Name, err))
				continue
			}
		}
		result.Version = version
		result.Absent = ptr.Deref(dogu.Absent, false)

		values, err := convertValuesFromDTOToDomain(dogu.Values)
		if err != nil {
			errorList = append(errorList, fmt.Errorf("could not parse values of target dogu %q: %w", dogu.Name, err))
			continue
		}

		result.Values = values
		if len(dogu.MappedValues) > 0 {
			result.MappedValues = maps.Clone(dogu.MappedValues)
		}

		if result.IsV3() && dogu.PlatformConfig != nil {
			errorList = append(errorList, fmt.Errorf("platformConfig is not allowed for V3 dogu %q; configure it via values or mappedValues", dogu.Name))
			continue
		}

		err = convertPlatformConfigFromDTOToDomain(&dogu, &result)
		if err != nil {
			errorList = append(errorList, err)
			continue
		}

		convertedDogus = append(convertedDogus, result)
	}

	err := errors.Join(errorList...)
	if err != nil {
		return convertedDogus, fmt.Errorf("cannot convert blueprint dogus: %w", err)
	}

	return convertedDogus, err
}

// convertValuesFromDTOToDomain unmarshals the values into a map. Missing, null or empty values result in nil.
// Values that are not a json object are an error.
func convertValuesFromDTOToDomain(values *apiextensionsv1.JSON) (map[string]any, error) {
	if values == nil || len(values.Raw) == 0 {
		return nil, nil
	}

	var result map[string]any
	err := json.Unmarshal(values.Raw, &result)
	if err != nil {
		return nil, fmt.Errorf("values must be a json object: %w", err)
	}

	if len(result) == 0 {
		return nil, nil
	}

	return result, nil
}

// convertDoguApiVersionFromDTOToDomain defaults a missing api version to v2.
func convertDoguApiVersionFromDTOToDomain(apiVersion *bpv3.DoguApiVersion) (ecosystem.DoguApiVersion, error) {
	if apiVersion == nil {
		return ecosystem.DoguApiVersionV2, nil
	}

	switch *apiVersion {
	case bpv3.DoguApiVersionV2:
		return ecosystem.DoguApiVersionV2, nil
	case bpv3.DoguApiVersionV3:
		return ecosystem.DoguApiVersionV3, nil
	default:
		return "", fmt.Errorf("unknown dogu api version %q", *apiVersion)
	}
}

func convertPlatformConfigFromDTOToDomain(dtoDogu *bpv3.Dogu, domainDogu *domain.Dogu) error {
	if dtoDogu.PlatformConfig == nil {
		return nil
	}

	var minVolumeSize *resource.Quantity
	var additionalMounts []ecosystem.AdditionalMount
	var err error
	if dtoDogu.PlatformConfig.ResourceConfig != nil {
		domainDogu.StorageClassName = dtoDogu.PlatformConfig.ResourceConfig.StorageClassName

		if dtoDogu.PlatformConfig.ResourceConfig.MinVolumeSize != nil {
			minVolumeSizeStr := dtoDogu.PlatformConfig.ResourceConfig.MinVolumeSize
			minVolumeSize, err = ecosystem.GetNonNilQuantityRef(*minVolumeSizeStr)
			if err != nil {
				return fmt.Errorf("could not parse minimum volume size %q for dogu %q", *minVolumeSizeStr, dtoDogu.Name)
			}
			domainDogu.MinVolumeSize = minVolumeSize
		}
	}

	if dtoDogu.PlatformConfig.AdditionalMountsConfig != nil {
		additionalMounts = convertAdditionalMountsFromDTOToDomain(dtoDogu.PlatformConfig.AdditionalMountsConfig)
		domainDogu.AdditionalMounts = additionalMounts
	}

	return nil
}

// ConvertMaskDogus converts the mask dogus. The format of a mask version depends on the api version
// of the blueprint dogu with the same name. If there is no such dogu, v2 is assumed.
func ConvertMaskDogus(dogus []bpv3.MaskDogu, blueprintDogus []domain.Dogu) ([]domain.MaskDogu, error) {
	var convertedDogus []domain.MaskDogu
	var errorList []error

	for _, dogu := range dogus {
		name, err := cescommons.QualifiedNameFromString(dogu.Name)
		if err != nil {
			errorList = append(errorList, err)
			continue
		}

		apiVersion := ecosystem.DoguApiVersionV2
		if blueprintDogu, found := domain.FindDoguByName(blueprintDogus, name.SimpleName); found && blueprintDogu.IsV3() {
			apiVersion = ecosystem.DoguApiVersionV3
		}

		var version *ecosystem.DoguVersion
		if dogu.Version != nil && *dogu.Version != "" {
			doguVersion, err := ecosystem.ParseDoguVersion(*dogu.Version, apiVersion)
			version = &doguVersion
			if err != nil {
				errorList = append(errorList, fmt.Errorf("could not parse version of mask dogu %q: %w", dogu.Name, err))
				continue
			}
		}

		convertedDogus = append(convertedDogus, domain.MaskDogu{
			Name:    name,
			Version: version,
			Absent:  ptr.Deref(dogu.Absent, false),
		})
	}

	err := errors.Join(errorList...)
	if err != nil {
		return convertedDogus, fmt.Errorf("cannot convert blueprint dogus: %w", err)
	}

	return convertedDogus, err
}

func convertAdditionalMountsFromDTOToDomain(mounts []bpv3.AdditionalMount) []ecosystem.AdditionalMount {
	var result []ecosystem.AdditionalMount
	for _, m := range mounts {
		result = append(result, ecosystem.AdditionalMount{
			SourceType: ecosystem.DataSourceType(m.SourceType),
			Name:       m.Name,
			Volume:     m.Volume,
			Subfolder:  ptr.Deref(m.Subfolder, ""),
		})
	}

	return result
}

func ConvertToDoguDTOs(dogus []domain.Dogu) ([]bpv3.Dogu, error) {
	converted := make([]bpv3.Dogu, 0, len(dogus))
	var errorList []error

	for _, dogu := range dogus {
		var version *string
		if dogu.Version != nil {
			version = ptr.To(dogu.Version.String())
		}

		values, err := convertValuesFromDomainToDTO(dogu.Values)
		if err != nil {
			errorList = append(errorList, fmt.Errorf("could not serialize values of dogu %q: %w", dogu.Name, err))
			continue
		}

		var mappedValues map[string]string
		if len(dogu.MappedValues) > 0 {
			mappedValues = maps.Clone(dogu.MappedValues)
		}

		converted = append(converted, bpv3.Dogu{
			Name:           dogu.Name.String(),
			DoguApiVersion: ptr.To(convertDoguApiVersionFromDomainToDTO(dogu.ApiVersion)),
			Version:        version,
			Absent:         &dogu.Absent,
			PlatformConfig: convertPlatformConfigDTO(dogu),
			Values:         values,
			MappedValues:   mappedValues,
		})
	}

	err := errors.Join(errorList...)
	if err != nil {
		return nil, fmt.Errorf("cannot convert dogus to dto: %w", err)
	}

	return converted, nil
}

func convertValuesFromDomainToDTO(values map[string]any) (*apiextensionsv1.JSON, error) {
	if len(values) == 0 {
		return nil, nil
	}

	raw, err := json.Marshal(values)
	if err != nil {
		return nil, err
	}

	return &apiextensionsv1.JSON{Raw: raw}, nil
}

// convertDoguApiVersionFromDomainToDTO writes a missing api version as v2.
func convertDoguApiVersionFromDomainToDTO(apiVersion ecosystem.DoguApiVersion) bpv3.DoguApiVersion {
	if apiVersion == ecosystem.DoguApiVersionV3 {
		return bpv3.DoguApiVersionV3
	}

	return bpv3.DoguApiVersionV2
}

func convertPlatformConfigDTO(dogu domain.Dogu) *bpv3.PlatformConfig {
	if dogu.MinVolumeSize == nil && len(dogu.AdditionalMounts) == 0 {
		return nil
	}

	config := bpv3.PlatformConfig{}
	config.ResourceConfig = convertResourceConfigDTO(dogu)
	config.AdditionalMountsConfig = convertAdditionalMountsConfigDTO(dogu)

	return &config
}

func convertResourceConfigDTO(dogu domain.Dogu) *bpv3.ResourceConfig {
	config := bpv3.ResourceConfig{}
	config.MinVolumeSize = ecosystem.GetQuantityString(dogu.MinVolumeSize)
	config.StorageClassName = dogu.StorageClassName

	return &config
}

func convertAdditionalMountsConfigDTO(dogu domain.Dogu) []bpv3.AdditionalMount {
	var config []bpv3.AdditionalMount
	for _, m := range dogu.AdditionalMounts {
		var subfolder *string
		if m.Subfolder != "" {
			subfolder = &m.Subfolder
		}
		config = append(config, bpv3.AdditionalMount{
			SourceType: bpv3.DataSourceType(m.SourceType),
			Name:       m.Name,
			Volume:     m.Volume,
			Subfolder:  subfolder,
		})
	}
	return config
}
