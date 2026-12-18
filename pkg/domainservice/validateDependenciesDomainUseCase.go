package domainservice

import (
	"context"
	"errors"
	"fmt"
	"slices"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/cesapp-lib/core"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/util"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

const (
	nginxDependencyName       = "nginx"
	registratorDependencyName = "registrator"
	casDependencyName         = "cas"
	postfixDependencyName     = "postfix"
)

type ValidateDependenciesDomainUseCase struct {
	remoteDoguRegistry            RemoteDoguRegistry
	authRegistrationEnabled       bool
	disablePostfixDependencyCheck bool
}

func NewValidateDependenciesDomainUseCase(remoteDoguRegistry RemoteDoguRegistry, authRegistrationEnabled bool, disablePostfixDependencyCheck bool) *ValidateDependenciesDomainUseCase {
	return &ValidateDependenciesDomainUseCase{
		remoteDoguRegistry:            remoteDoguRegistry,
		authRegistrationEnabled:       authRegistrationEnabled,
		disablePostfixDependencyCheck: disablePostfixDependencyCheck,
	}
}

// ValidateDependenciesForAllDogus checks if for all dogus in the blueprint there are also all dependencies in the blueprint.
// The dependencies are validated against dogu specifications in a remote dogu registry.
// This functions returns no error if everything is ok or
// a domain.InvalidBlueprintError if there are dependencies missing or
// an InternalError if there is any other error, e.g. with the connection to the remote dogu registry
func (useCase *ValidateDependenciesDomainUseCase) ValidateDependenciesForAllDogus(ctx context.Context, effectiveBlueprint domain.EffectiveBlueprint) error {
	logger := log.FromContext(ctx).WithName("ValidateDependenciesDomainUseCase.ValidateDependenciesForAllDogus")
	// V3 dogus have no dogu.json in the remote dogu registry. Therefore, only the dependencies of v2 dogus are validated
	// and only v2 dogus can satisfy them.
	wantedV2Dogus, wantedV3DoguNames := splitWantedDogusByApiVersion(effectiveBlueprint.GetWantedDogus())
	if len(wantedV2Dogus) == 0 {
		logger.V(2).Info("skip dependency validation as no v2 dogus are wanted")
		return nil
	}

	dogusToLoad := util.Map(wantedV2Dogus, func(dogu domain.Dogu) cescommons.QualifiedVersion {
		return cescommons.QualifiedVersion{
			Name:    dogu.Name,
			Version: coreVersionOf(dogu),
		}
	})
	logger.V(2).Info("load dogu specifications...", "wantedV2Dogus", wantedV2Dogus)
	doguSpecsOfWantedDogus, err := useCase.remoteDoguRegistry.GetDogus(ctx, dogusToLoad)
	if err != nil {
		var notFoundError *NotFoundError
		if errors.As(err, &notFoundError) {
			return &domain.InvalidBlueprintError{WrappedError: err, Message: "remote dogu registry has no dogu specification for at least one wanted dogu"}
		} else { // should be InternalError
			return &InternalError{WrappedError: err, Message: "cannot load dogu specifications from remote registry for dogu dependency validation"}
		}
	}
	logger.V(2).Info("dogu specifications loaded", "specs", doguSpecsOfWantedDogus)

	var errorList []error
	for _, wantedDogu := range wantedV2Dogus {
		dependencyDoguSpec := doguSpecsOfWantedDogus[wantedDogu.Name]
		logger.V(2).Info(fmt.Sprintf("check dependencies of %q in version %q", wantedDogu.Name, wantedDogu.Version))
		// Optional dependencies are not validated at all, so an optional dependency to a V3 dogu is fine.
		err = useCase.checkDoguDependencies(ctx, wantedV2Dogus, wantedV3DoguNames, doguSpecsOfWantedDogus, dependencyDoguSpec.Dependencies)
		if err != nil {
			errorList = append(errorList, fmt.Errorf("dependencies for dogu '%s' are not satisfied in blueprint: %w", wantedDogu.Name, err))
		}
	}
	err = errors.Join(errorList...)
	if err != nil {
		err = &domain.InvalidBlueprintError{
			WrappedError: err,
			Message:      "dependencies are not satisfied in effective blueprint",
		}
	}
	return err
}

func splitWantedDogusByApiVersion(wantedDogus []domain.Dogu) (v2Dogus []domain.Dogu, v3DoguNames []cescommons.SimpleName) {
	for _, dogu := range wantedDogus {
		if dogu.IsV3() {
			v3DoguNames = append(v3DoguNames, dogu.Name.SimpleName)
		} else {
			v2Dogus = append(v2Dogus, dogu)
		}
	}
	return v2Dogus, v3DoguNames
}

func (useCase *ValidateDependenciesDomainUseCase) checkDoguDependencies(
	ctx context.Context,
	wantedV2Dogus []domain.Dogu,
	wantedV3DoguNames []cescommons.SimpleName,
	knownDoguSpecs map[cescommons.QualifiedName]*core.Dogu,
	dependenciesOfWantedDogu []core.Dependency,
) error {
	logger := log.FromContext(ctx).WithName("ValidateDependenciesDomainUseCase.checkDoguDependencies")
	var problems []error

	for _, dependencyOfWantedDogu := range dependenciesOfWantedDogu {
		logger.V(2).Info(fmt.Sprintf(
			"check dependency %q in version %q...",
			dependencyOfWantedDogu.Name, dependencyOfWantedDogu.Version,
		))
		if dependencyOfWantedDogu.Type != core.DependencyTypeDogu {
			logger.V(1).Info(fmt.Sprintf(
				"dogu has a dependency %q of type %q. At the moment only dogu dependencies are validated.",
				dependencyOfWantedDogu.Name, dependencyOfWantedDogu.Type,
			))
			continue
		}

		// Ignore registrator dogu because this is only needed in single node version of the Cloudogu EcoSystem.
		if dependencyOfWantedDogu.Name == registratorDependencyName {
			continue
		}

		// Exception for the old nginx dependency from the single node Cloudogu EcoSystem.
		// ingress-nginx dependency was replaced by the k8s-ces-gateway
		if dependencyOfWantedDogu.Name == nginxDependencyName {
			continue
		}

		// When auth registration is not needed, CAS should be installed as a component and is therefore not checked.
		if useCase.authRegistrationEnabled && dependencyOfWantedDogu.Name == casDependencyName {
			continue
		}

		// If the flag is set postfix is not checked, e.g. because it is installed as a component.
		if useCase.disablePostfixDependencyCheck && dependencyOfWantedDogu.Name == postfixDependencyName {
			continue
		}

		// check if dogu exists in blueprint and version is ok
		err := checkDoguDependency(dependencyOfWantedDogu, wantedV2Dogus, wantedV3DoguNames, knownDoguSpecs)
		problems = append(problems, err)
	}
	err := errors.Join(problems...)
	return err
}

func checkDoguDependency(
	dependencyOfWantedDogu core.Dependency,
	wantedV2Dogus []domain.Dogu,
	wantedV3DoguNames []cescommons.SimpleName,
	knownDoguSpecs map[cescommons.QualifiedName]*core.Dogu,
) error {
	// this also works with namespace changes as only the simple dogu name get searched
	dependencyInBlueprint, found := domain.FindDoguByName(wantedV2Dogus, cescommons.SimpleName(dependencyOfWantedDogu.Name))
	if !found {
		if slices.Contains(wantedV3DoguNames, cescommons.SimpleName(dependencyOfWantedDogu.Name)) {
			return fmt.Errorf("dependency %q is a V3 dogu in the blueprint; v2 dogus cannot depend on V3 dogus", dependencyOfWantedDogu.Name)
		}

		return fmt.Errorf("dependency '%s' in version '%s' is not a present dogu in the effective blueprint", dependencyOfWantedDogu.Name, dependencyOfWantedDogu.Version)
	}
	dependencyDoguSpec := knownDoguSpecs[dependencyInBlueprint.Name]
	return checkDependencyVersion(dependencyInBlueprint, dependencyDoguSpec.Version)
}

func checkDependencyVersion(doguInBlueprint domain.Dogu, expectedVersion string) error {
	// it does not count as an error if no version is specified as the field is optional
	if expectedVersion == "" {
		return nil
	}
	comparator, err := core.ParseVersionComparator(expectedVersion)
	if err != nil {
		return fmt.Errorf("failed to parse version comparator of version %s for dogu dependency %s: %w", expectedVersion, doguInBlueprint.Name, err)
	}
	allows, err := comparator.Allows(coreVersionOf(doguInBlueprint))
	if err != nil {
		return fmt.Errorf("an error occurred when comparing the versions: %w", err)
	}
	if !allows {
		return fmt.Errorf("parsed version %s does not fulfill version requirement of %s dogu %s", doguInBlueprint.Version, expectedVersion, doguInBlueprint.Name)
	}
	return nil // no error, dependency is ok
}
