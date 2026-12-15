package application

import (
	"context"
	"fmt"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domainservice"
	"golang.org/x/exp/maps"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

const noDowngradesExplanationTextFmt = "downgrades are not allowed as the data model of the %s could have changed and " +
	"doing rollbacks to older models is not supported. " +
	"You can downgrade %s by restoring a backup. " +
	"If you want an 'allow-downgrades' flag, issue a feature request"

type DoguInstallationUseCase struct {
	blueprintSpecRepo       blueprintSpecRepository
	doguRepo                doguInstallationRepository
	globalConfigRepo        globalConfigRepository
	doguConfigRepo          doguConfigRepository
	sensitiveDoguConfigRepo sensitiveDoguConfigRepository
}

func NewDoguInstallationUseCase(
	blueprintSpecRepo domainservice.BlueprintSpecRepository,
	doguRepo domainservice.DoguInstallationRepository,
	globalConfigRepo globalConfigRepository,
	doguConfigRepo doguConfigRepository,
	sensitiveDoguConfigRepo sensitiveDoguConfigRepository,
) *DoguInstallationUseCase {
	return &DoguInstallationUseCase{
		blueprintSpecRepo:       blueprintSpecRepo,
		doguRepo:                doguRepo,
		globalConfigRepo:        globalConfigRepo,
		doguConfigRepo:          doguConfigRepo,
		sensitiveDoguConfigRepo: sensitiveDoguConfigRepo,
	}
}

func (useCase *DoguInstallationUseCase) CheckDoguHealth(ctx context.Context) (ecosystem.DoguHealthResult, error) {
	logger := log.FromContext(ctx).WithName("DoguInstallationUseCase.CheckDoguHealth")
	logger.V(2).Info("check dogu health...")
	installedDogus, err := useCase.doguRepo.GetAll(ctx)
	if err != nil {
		return ecosystem.DoguHealthResult{}, fmt.Errorf("cannot evaluate dogu health states: %w", err)
	}
	// accept experimental maps.Values as we can implement it ourselves in a minute
	return ecosystem.CalculateDoguHealthResult(maps.Values(installedDogus)), nil
}

func (useCase *DoguInstallationUseCase) CheckDogusUpToDate(ctx context.Context) ([]cescommons.SimpleName, error) {
	logger := log.FromContext(ctx).WithName("DoguInstallationUseCase.CheckDoguHealth")
	logger.V(2).Info("check if dogus are up to date...")
	installedDogus, err := useCase.doguRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	globalConfig, err := useCase.globalConfigRepo.Get(ctx)
	if err != nil {
		return nil, err
	}
	globalConfigUpdateTime := globalConfig.LastUpdated

	var dogusNotUpToDate []cescommons.SimpleName

	for doguName, dogu := range installedDogus {
		versionUpToDate := dogu.IsVersionUpToDate()
		if !versionUpToDate {
			dogusNotUpToDate = append(dogusNotUpToDate, doguName)
			continue
		}

		if dogu.IsV3() {
			// A v3 dogu is up to date once its version is (the dogu-operator sets the rolled out chart version).
			// Config is not checked (v3 dogus have no v2 config maps), nor are the values (no reliable rollout signal).
			continue
		}

		doguConfigUpdateTime, sensitiveDoguConfigUpdateTime, err := useCase.getDoguConfigUpdateTimes(ctx, doguName)
		if err != nil {
			return nil, err
		}

		configUpToDate := dogu.IsConfigUpToDate(globalConfigUpdateTime, doguConfigUpdateTime, sensitiveDoguConfigUpdateTime)
		if !configUpToDate {
			dogusNotUpToDate = append(dogusNotUpToDate, doguName)
			continue
		}
	}

	return dogusNotUpToDate, nil
}

func (useCase *DoguInstallationUseCase) getDoguConfigUpdateTimes(ctx context.Context, doguName cescommons.SimpleName) (*metav1.Time, *metav1.Time, error) {
	doguConfig, err := useCase.doguConfigRepo.Get(ctx, doguName)
	if err != nil {
		return nil, nil, err
	}
	doguConfigUpdateTime := doguConfig.LastUpdated

	sensitveDoguConfig, err := useCase.sensitiveDoguConfigRepo.Get(ctx, doguName)
	if err != nil {
		return nil, nil, err
	}
	sensitiveDoguConfigUpdateTime := sensitveDoguConfig.LastUpdated
	return doguConfigUpdateTime, sensitiveDoguConfigUpdateTime, nil
}

// ApplyDoguStates applies the expected dogu state from the Blueprint to the ecosystem.
// Fail-fast here, so that the possible damage is as small as possible.
func (useCase *DoguInstallationUseCase) ApplyDoguStates(ctx context.Context, blueprint *domain.BlueprintSpec) error {
	logger := log.FromContext(ctx).WithName("DoguInstallationUseCase.ApplyDoguChanges")
	logger.V(2).Info("apply dogu states")
	// DoguDiff contains all installed dogus anyway (but some with action none) so we can load them all at once
	dogus, err := useCase.doguRepo.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("cannot load dogu installations to apply dogu state: %w", err)
	}

	for _, doguDiff := range blueprint.StateDiff.DoguDiffs {
		err = useCase.applyDoguState(ctx, doguDiff, dogus[doguDiff.DoguName], blueprint.Config)
		if err != nil {
			return fmt.Errorf("an error occurred while applying dogu state to the ecosystem: %w", err)
		}
	}
	return nil
}

func (useCase *DoguInstallationUseCase) applyDoguState(
	ctx context.Context,
	doguDiff domain.DoguDiff,
	doguInstallation *ecosystem.DoguInstallation,
	blueprintConfig domain.BlueprintConfiguration,
) error {
	logger := log.FromContext(ctx).
		WithName("DoguInstallationUseCase.applyDoguState").
		WithValues("dogu", doguDiff.DoguName, "diff", doguDiff.String())
	for _, action := range doguDiff.NeededActions {
		switch action {
		case domain.ActionInstall:
			logger.Info("install dogu")
			return useCase.doguRepo.Create(ctx, newDoguInstallation(doguDiff))
		case domain.ActionUninstall:
			if doguInstallation == nil {
				return &domainservice.NotFoundError{Message: fmt.Sprintf("dogu %q not found", doguDiff.DoguName)}
			}
			logger.Info("uninstall dogu")
			return useCase.doguRepo.Delete(ctx, doguInstallation.Name.SimpleName)
		case domain.ActionUpgrade:
			if doguDiff.Expected.IsV3() && !doguInstallation.IsV3() {
				logger.Info("migrate dogu from v2 to v3")
				doguInstallation.MigrateToV3(doguDiff.Expected.Version, doguDiff.Expected.Values, doguDiff.Expected.MappedValues)
				continue
			}
			doguInstallation.Upgrade(doguDiff.Expected.Version)
			continue
		case domain.ActionDowngrade:
			logger.Info("downgrade dogu")
			return fmt.Errorf(noDowngradesExplanationTextFmt, "dogu", "dogus")
		case domain.ActionSwitchDoguNamespace:
			logger.Info("do namespace switch for dogu")
			err := doguInstallation.SwitchNamespace(
				doguDiff.Expected.Namespace,
				blueprintConfig.AllowDoguNamespaceSwitch,
			)
			if err != nil {
				return err
			}
			continue
		case domain.ActionUpdateDoguResourceMinVolumeSize:
			logger.Info("update minimum volume size for dogu")
			doguInstallation.UpdateMinVolumeSize(doguDiff.Expected.MinVolumeSize)
			continue
		case domain.ActionUpdateAdditionalMounts:
			logger.Info("update additional mounts")
			doguInstallation.UpdateAdditionalMounts(doguDiff.Expected.AdditionalMounts)
			continue
		case domain.ActionUpdateDoguValues:
			logger.Info("update values of dogu")
			doguInstallation.UpdateValues(doguDiff.Expected.Values, doguDiff.Expected.MappedValues)
			continue
		default:
			return fmt.Errorf("cannot perform unknown action %q for dogu %q", action, doguDiff.DoguName)
		}
	}

	// If this routine did not terminate until this point, it is always an update.
	if len(doguDiff.NeededActions) > 0 {
		logger.Info("upgrade dogu")
		// remove potential pause reconciliation flags here so that the dogu gets updates again
		doguInstallation.SetReconciliationPaused(false)
		return useCase.doguRepo.Update(ctx, doguInstallation)
	}

	return nil
}

func newDoguInstallation(doguDiff domain.DoguDiff) *ecosystem.DoguInstallation {
	name := cescommons.QualifiedName{Namespace: doguDiff.Expected.Namespace, SimpleName: doguDiff.DoguName}
	if doguDiff.Expected.IsV3() {
		return ecosystem.InstallV3Dogu(
			name,
			doguDiff.Expected.Version,
			doguDiff.Expected.Values,
			doguDiff.Expected.MappedValues,
		)
	}

	return ecosystem.InstallDogu(
		name,
		doguDiff.Expected.Version,
		doguDiff.Expected.MinVolumeSize,
		doguDiff.Expected.StorageClassName,
		doguDiff.Expected.AdditionalMounts,
	)
}
