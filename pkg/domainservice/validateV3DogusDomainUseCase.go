package domainservice

import (
	"context"
	"fmt"
	"slices"
	"strings"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// ValidateV3DogusDomainUseCase rejects blueprints which reference dogus installed as V3 dogus, as these cannot be managed by blueprint yet.
type ValidateV3DogusDomainUseCase struct {
	doguRepository DoguInstallationRepository
}

func NewValidateV3DogusDomainUseCase(doguRepository DoguInstallationRepository) *ValidateV3DogusDomainUseCase {
	return &ValidateV3DogusDomainUseCase{
		doguRepository: doguRepository,
	}
}

// ValidateNoV3Dogus checks that the effective blueprint neither contains installed V3 dogus nor config for them.
// returns a domain.InvalidBlueprintError if the blueprint references installed V3 dogus or a InternalError if the installed dogus cannot be loaded.
func (useCase *ValidateV3DogusDomainUseCase) ValidateNoV3Dogus(ctx context.Context, effectiveBlueprint domain.EffectiveBlueprint) error {
	logger := log.FromContext(ctx).WithName("ValidateV3DogusDomainUseCase.ValidateNoV3Dogus")

	logger.V(2).Info("load installed dogus")
	installedDogus, err := useCase.doguRepository.GetAll(ctx)
	if err != nil {
		return &InternalError{WrappedError: err, Message: "cannot get installed dogus for V3 dogu validation"}
	}

	v3Dogus := map[cescommons.SimpleName]bool{}
	for name, dogu := range installedDogus {
		if dogu.IsV3() {
			v3Dogus[name] = true
		}
	}

	if len(v3Dogus) == 0 {
		return nil
	}

	var blueprintDogus []cescommons.SimpleName
	for _, dogu := range effectiveBlueprint.Dogus {
		blueprintDogus = append(blueprintDogus, dogu.Name.SimpleName)
	}

	// Every config entry is either sensitive or not, so both lists together contain all dogus with config entries, including absent keys and references.
	blueprintDogus = append(blueprintDogus, effectiveBlueprint.Config.GetDogusWithChangedConfig()...)
	blueprintDogus = append(blueprintDogus, effectiveBlueprint.Config.GetDogusWithChangedSensitiveConfig()...)

	var affectedDogus []string
	for _, name := range blueprintDogus {
		if v3Dogus[name] {
			affectedDogus = append(affectedDogus, string(name))
		}
	}

	if len(affectedDogus) == 0 {
		return nil
	}

	slices.Sort(affectedDogus)
	affectedDogus = slices.Compact(affectedDogus)

	return &domain.InvalidBlueprintError{
		Message: fmt.Sprintf("dogu(s) %s are installed as V3 dogus and cannot be managed by blueprint yet", strings.Join(affectedDogus, ", ")),
	}
}
