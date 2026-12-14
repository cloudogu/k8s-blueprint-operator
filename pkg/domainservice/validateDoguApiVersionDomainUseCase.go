package domainservice

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// ValidateDoguApiVersionDomainUseCase rejects blueprints which change the dogu API version of installed dogus,
// except for the migration of present dogus from v2 to v3.
type ValidateDoguApiVersionDomainUseCase struct {
	doguRepository DoguInstallationRepository
}

func NewValidateDoguApiVersionDomainUseCase(doguRepository DoguInstallationRepository) *ValidateDoguApiVersionDomainUseCase {
	return &ValidateDoguApiVersionDomainUseCase{
		doguRepository: doguRepository,
	}
}

// ValidateDoguApiVersions checks that the dogus in the effective blueprint keep the dogu API version of their installation.
// A present dogu may be migrated from v2 to v3, but not from v3 to v2.
// An absent dogu must have its installed dogu API version, as a dogu is either migrated or deleted.
// returns a domain.InvalidBlueprintError if the dogu API version of an installed dogu changes in a forbidden way
// or an InternalError if the installed dogus cannot be loaded.
func (useCase *ValidateDoguApiVersionDomainUseCase) ValidateDoguApiVersions(ctx context.Context, effectiveBlueprint domain.EffectiveBlueprint) error {
	logger := log.FromContext(ctx).WithName("ValidateDoguApiVersionDomainUseCase.ValidateDoguApiVersions")

	logger.V(2).Info("load installed dogus")
	installedDogus, err := useCase.doguRepository.GetAll(ctx)
	if err != nil {
		return &InternalError{WrappedError: err, Message: "cannot get installed dogus for dogu API version validation"}
	}

	var violations []string
	for _, dogu := range effectiveBlueprint.Dogus {
		installedDogu, found := installedDogus[dogu.Name.SimpleName]
		if !found {
			continue
		}

		installedApiVersion := apiVersionOrDefault(installedDogu.ApiVersion)
		blueprintApiVersion := apiVersionOrDefault(dogu.ApiVersion)
		if installedApiVersion == blueprintApiVersion {
			continue
		}

		if !dogu.Absent && installedApiVersion == ecosystem.DoguApiVersionV2 && blueprintApiVersion == ecosystem.DoguApiVersionV3 {
			// migration from v2 to v3, which is done by the dogu operator
			continue
		}

		absentHint := ""
		if dogu.Absent {
			absentHint = "absent, "
		}

		violations = append(violations, fmt.Sprintf("%s (%sinstalled: %s, blueprint: %s)", dogu.Name.SimpleName, absentHint, installedApiVersion, blueprintApiVersion))
	}

	if len(violations) == 0 {
		return nil
	}

	slices.Sort(violations)
	violations = slices.Compact(violations)

	return &domain.InvalidBlueprintError{
		Message: fmt.Sprintf("dogu(s) %s cannot change their dogu API version via blueprint; "+
			"only a migration of present dogus from v2 to v3 is supported and absent dogus must be marked with their installed dogu API version",
			strings.Join(violations, ", ")),
	}
}

// apiVersionOrDefault treats an unset dogu API version as v2, the default of the blueprint API.
func apiVersionOrDefault(apiVersion ecosystem.DoguApiVersion) ecosystem.DoguApiVersion {
	if apiVersion == "" {
		return ecosystem.DoguApiVersionV2
	}

	return apiVersion
}
