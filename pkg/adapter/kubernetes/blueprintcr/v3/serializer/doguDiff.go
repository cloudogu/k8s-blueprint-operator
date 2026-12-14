package serializer

import (
	bpv3 "github.com/cloudogu/k8s-blueprint-lib/v3/api/v3"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"k8s.io/utils/ptr"
)

func convertToDoguDiffDTO(domainModel domain.DoguDiff) bpv3.DoguDiff {
	neededActions := domainModel.NeededActions
	doguActions := make([]bpv3.DoguAction, 0, len(neededActions))
	for _, action := range neededActions {
		doguActions = append(doguActions, bpv3.DoguAction(action))
	}

	return bpv3.DoguDiff{
		Actual:        convertToDoguDiffStateDTO(domainModel.Actual),
		Expected:      convertToDoguDiffStateDTO(domainModel.Expected),
		NeededActions: doguActions,
	}
}

func convertToDoguDiffStateDTO(domainModel domain.DoguDiffState) bpv3.DoguDiffState {
	var version *string
	if domainModel.Version != nil {
		version = ptr.To(domainModel.Version.String())
	}

	var resourceConfig *bpv3.ResourceConfig
	if domainModel.MinVolumeSize != nil || domainModel.StorageClassName != nil {
		resourceConfig = &bpv3.ResourceConfig{
			MinVolumeSize:    ecosystem.GetQuantityString(domainModel.MinVolumeSize),
			StorageClassName: domainModel.StorageClassName,
		}
	}

	// an absent actual state has no api version
	var doguApiVersion *bpv3.DoguApiVersion
	if domainModel.ApiVersion != "" {
		doguApiVersion = ptr.To(convertDoguApiVersionFromDomainToDTO(domainModel.ApiVersion))
	}

	// values and mapped values are deliberately not part of the diff in the blueprint status
	return bpv3.DoguDiffState{
		Namespace:        string(domainModel.Namespace),
		Version:          version,
		Absent:           domainModel.Absent,
		DoguApiVersion:   doguApiVersion,
		ResourceConfig:   resourceConfig,
		AdditionalMounts: convertAdditionalMountsToDoguDiffDTO(domainModel.AdditionalMounts),
	}
}

func convertAdditionalMountsToDoguDiffDTO(mounts []ecosystem.AdditionalMount) []bpv3.AdditionalMount {
	if len(mounts) == 0 {
		// an empty slice and nil are serialized differently
		// we want no entry instead of an empty json list if there are no mounts given
		return nil
	}
	result := make([]bpv3.AdditionalMount, len(mounts))
	for index, mount := range mounts {
		var subfolder *string
		if mount.Subfolder != "" {
			subfolder = &mount.Subfolder
		}
		result[index] = bpv3.AdditionalMount{
			SourceType: bpv3.DataSourceType(mount.SourceType),
			Name:       mount.Name,
			Volume:     mount.Volume,
			Subfolder:  subfolder,
		}
	}
	return result
}
