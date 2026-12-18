package application

import (
	"fmt"
	"testing"
	"time"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domainservice"
	"github.com/cloudogu/k8s-registry-lib/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/resource"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var version3211 = ecosystem.MustParseDoguVersion("3.2.1-1", ecosystem.DoguApiVersionV2)
var version3212 = ecosystem.MustParseDoguVersion("3.2.1-2", ecosystem.DoguApiVersionV2)

var postgresqlQualifiedName = cescommons.QualifiedName{
	Namespace:  "official",
	SimpleName: "postgresql",
}
var ldapQualifiedName = cescommons.QualifiedName{
	Namespace:  "official",
	SimpleName: "ldap",
}
var casQualifiedName = cescommons.QualifiedName{
	Namespace:  "official",
	SimpleName: "cas",
}

var (
	rewriteTarget    = "/"
	additionalConfig = "additional"
	subfolder        = "subfolder"
	subfolder2       = "secsubfolder"
)

func TestDoguInstallationUseCase_applyDoguState(t *testing.T) {
	t.Run("action none", func(t *testing.T) {
		// given
		sut := NewDoguInstallationUseCase(nil, nil, nil, nil, nil)

		// when
		err := sut.applyDoguState(testCtx, domain.DoguDiff{
			DoguName: "postgresql",
			Actual: domain.DoguDiffState{
				Namespace: "official",
				Version:   &version3211,
				Absent:    false,
			},
			Expected: domain.DoguDiffState{
				Namespace: "official",
				Version:   &version3211,
				Absent:    false,
			},
			NeededActions: []domain.Action{},
		}, &ecosystem.DoguInstallation{
			Name:    postgresqlQualifiedName,
			Version: version3211,
		}, domain.BlueprintConfiguration{})

		// then
		require.NoError(t, err)
	})

	t.Run("action install", func(t *testing.T) {
		volumeSize := resource.MustParse("2Gi")
		storageClassName := "example-storage-class"
		additionalMounts := []ecosystem.AdditionalMount{
			{
				SourceType: ecosystem.DataSourceConfigMap,
				Name:       "configmap",
				Volume:     "volume",
				Subfolder:  subfolder,
			},
		}

		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().
			Create(testCtx,
				ecosystem.InstallDogu(postgresqlQualifiedName, &version3211, &volumeSize, &storageClassName, additionalMounts)).
			Return(nil)

		sut := NewDoguInstallationUseCase(nil, doguRepoMock, nil, nil, nil)

		// when
		err := sut.applyDoguState(
			testCtx,
			domain.DoguDiff{
				DoguName: "postgresql",
				Actual: domain.DoguDiffState{
					Namespace: "official",
					Version:   &version3211,
					Absent:    true,
				},
				Expected: domain.DoguDiffState{
					Namespace:        "official",
					Version:          &version3211,
					Absent:           false,
					MinVolumeSize:    &volumeSize,
					StorageClassName: &storageClassName,
					AdditionalMounts: []ecosystem.AdditionalMount{
						{
							SourceType: ecosystem.DataSourceConfigMap,
							Name:       "configmap",
							Volume:     "volume",
							Subfolder:  subfolder,
						},
					},
				},
				NeededActions: []domain.Action{domain.ActionInstall},
			},
			nil,
			domain.BlueprintConfiguration{},
		)

		// then
		require.NoError(t, err)
	})

	t.Run("action install v3 dogu", func(t *testing.T) {
		version := ecosystem.MustParseDoguVersion("1.0.0-dev.3", ecosystem.DoguApiVersionV3)
		values := map[string]any{"replicas": float64(2)}
		mappedValues := map[string]string{"logLevel": "debug"}

		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().
			Create(testCtx, &ecosystem.DoguInstallation{
				Name:         postgresqlQualifiedName,
				Version:      version,
				ApiVersion:   ecosystem.DoguApiVersionV3,
				Values:       values,
				MappedValues: mappedValues,
			}).
			Return(nil)

		sut := NewDoguInstallationUseCase(nil, doguRepoMock, nil, nil, nil)

		// when
		err := sut.applyDoguState(
			testCtx,
			domain.DoguDiff{
				DoguName: "postgresql",
				Actual:   domain.DoguDiffState{Absent: true},
				Expected: domain.DoguDiffState{
					Namespace:    "official",
					Version:      &version,
					ApiVersion:   ecosystem.DoguApiVersionV3,
					Values:       values,
					MappedValues: mappedValues,
				},
				NeededActions: []domain.Action{domain.ActionInstall},
			},
			nil,
			domain.BlueprintConfiguration{},
		)

		// then
		require.NoError(t, err)
	})

	t.Run("action upgrade and update values of v3 dogu with a single update", func(t *testing.T) {
		version100 := ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3)
		version110 := ecosystem.MustParseDoguVersion("1.1.0", ecosystem.DoguApiVersionV3)

		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().
			Update(testCtx, &ecosystem.DoguInstallation{
				Name:                postgresqlQualifiedName,
				Version:             version110,
				InstalledVersion:    version100,
				ApiVersion:          ecosystem.DoguApiVersionV3,
				PauseReconciliation: false,
				Values:              map[string]any{"replicas": float64(2)},
				MappedValues:        map[string]string{"logLevel": "debug"},
			}).
			Return(nil).
			Once()

		sut := NewDoguInstallationUseCase(nil, doguRepoMock, nil, nil, nil)

		// when
		err := sut.applyDoguState(
			testCtx,
			domain.DoguDiff{
				DoguName: "postgresql",
				Expected: domain.DoguDiffState{
					Namespace:    "official",
					Version:      &version110,
					ApiVersion:   ecosystem.DoguApiVersionV3,
					Values:       map[string]any{"replicas": float64(2)},
					MappedValues: map[string]string{"logLevel": "debug"},
				},
				NeededActions: []domain.Action{domain.ActionUpgrade, domain.ActionUpdateDoguValues},
			},
			&ecosystem.DoguInstallation{
				Name:                postgresqlQualifiedName,
				Version:             version100,
				InstalledVersion:    version100,
				ApiVersion:          ecosystem.DoguApiVersionV3,
				PauseReconciliation: true,
				Values:              map[string]any{"replicas": float64(1), "manual": true},
				MappedValues:        map[string]string{"logLevel": "info"},
			},
			domain.BlueprintConfiguration{},
		)

		// then
		require.NoError(t, err)
	})

	t.Run("action migrate to v3 migrates v2 dogu to v3", func(t *testing.T) {
		chartVersion := ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3)

		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().
			Update(testCtx, &ecosystem.DoguInstallation{
				Name:                postgresqlQualifiedName,
				Version:             chartVersion,
				InstalledVersion:    version3211,
				ApiVersion:          ecosystem.DoguApiVersionV3,
				PauseReconciliation: false,
				Values:              map[string]any{"replicas": float64(2)},
				MappedValues:        map[string]string{"logLevel": "debug"},
			}).
			Return(nil).
			Once()

		sut := NewDoguInstallationUseCase(nil, doguRepoMock, nil, nil, nil)

		// when
		err := sut.applyDoguState(
			testCtx,
			domain.DoguDiff{
				DoguName: "postgresql",
				Expected: domain.DoguDiffState{
					Namespace:    "official",
					Version:      &chartVersion,
					ApiVersion:   ecosystem.DoguApiVersionV3,
					Values:       map[string]any{"replicas": float64(2)},
					MappedValues: map[string]string{"logLevel": "debug"},
				},
				NeededActions: []domain.Action{domain.ActionMigrateToV3},
			},
			&ecosystem.DoguInstallation{
				Name:                postgresqlQualifiedName,
				Version:             version3211,
				InstalledVersion:    version3211,
				ApiVersion:          ecosystem.DoguApiVersionV2,
				PauseReconciliation: true,
			},
			domain.BlueprintConfiguration{},
		)

		// then
		require.NoError(t, err)
	})

	t.Run("action uninstall v3 dogu", func(t *testing.T) {
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().
			Delete(testCtx, cescommons.SimpleName("postgresql")).
			Return(nil)

		sut := NewDoguInstallationUseCase(nil, doguRepoMock, nil, nil, nil)

		// when
		err := sut.applyDoguState(
			testCtx,
			domain.DoguDiff{
				DoguName:      "postgresql",
				Expected:      domain.DoguDiffState{Namespace: "official", Absent: true, ApiVersion: ecosystem.DoguApiVersionV3},
				NeededActions: []domain.Action{domain.ActionUninstall},
			},
			&ecosystem.DoguInstallation{
				Name:       postgresqlQualifiedName,
				Version:    ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3),
				ApiVersion: ecosystem.DoguApiVersionV3,
			},
			domain.BlueprintConfiguration{},
		)

		// then
		require.NoError(t, err)
	})

	t.Run("action uninstall", func(t *testing.T) {
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().
			Delete(testCtx, cescommons.SimpleName("postgresql")).
			Return(nil)

		sut := NewDoguInstallationUseCase(nil, doguRepoMock, nil, nil, nil)

		// when
		err := sut.applyDoguState(
			testCtx,
			domain.DoguDiff{
				DoguName:      "postgresql",
				NeededActions: []domain.Action{domain.ActionUninstall},
			},
			&ecosystem.DoguInstallation{
				Name:    postgresqlQualifiedName,
				Version: version3211,
			},
			domain.BlueprintConfiguration{},
		)

		// then
		require.NoError(t, err)
	})

	t.Run("action uninstall throws NotFoundError when dogu not found", func(t *testing.T) {
		doguRepoMock := newMockDoguInstallationRepository(t)

		sut := NewDoguInstallationUseCase(nil, doguRepoMock, nil, nil, nil)

		// when
		err := sut.applyDoguState(
			testCtx,
			domain.DoguDiff{
				DoguName:      "postgresql",
				NeededActions: []domain.Action{domain.ActionUninstall},
			},
			nil,
			domain.BlueprintConfiguration{},
		)

		// then
		require.Error(t, err)
		var targetError *domainservice.NotFoundError
		assert.ErrorAs(t, err, &targetError)
	})

	t.Run("action upgrade", func(t *testing.T) {
		dogu := &ecosystem.DoguInstallation{
			Name:    postgresqlQualifiedName,
			Version: version3211,
		}
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().
			Update(testCtx, dogu).
			Return(nil)

		sut := NewDoguInstallationUseCase(nil, doguRepoMock, nil, nil, nil)

		dogu.PauseReconciliation = true // test if it gets reset on update (the dogu in the EXPECT Update call has this to false)

		// when
		err := sut.applyDoguState(
			testCtx,
			domain.DoguDiff{
				DoguName: "postgresql",
				Expected: domain.DoguDiffState{
					Version: &version3212,
				},
				NeededActions: []domain.Action{domain.ActionUpgrade},
			},
			dogu,
			domain.BlueprintConfiguration{},
		)

		// then
		require.NoError(t, err)
		assert.Equal(t, version3212, dogu.Version)
	})

	t.Run("action downgrade", func(t *testing.T) {

		dogu := &ecosystem.DoguInstallation{
			Name:    postgresqlQualifiedName,
			Version: version3212,
		}

		sut := NewDoguInstallationUseCase(nil, nil, nil, nil, nil)

		// when
		err := sut.applyDoguState(
			testCtx,
			domain.DoguDiff{
				DoguName: "postgresql",
				Expected: domain.DoguDiffState{
					Version: &version3211,
				},
				NeededActions: []domain.Action{domain.ActionDowngrade},
			},
			dogu,
			domain.BlueprintConfiguration{},
		)

		// then
		require.ErrorContains(t, err, fmt.Sprintf(noDowngradesExplanationTextFmt, "dogu", "dogus"))
		assert.Equal(t, version3212, dogu.Version)
	})

	t.Run("action update volume size", func(t *testing.T) {
		volumeSize := resource.MustParse("2Gi")
		expectedVolumeSize := resource.MustParse("3Gi")
		expectedDogu := &ecosystem.DoguInstallation{
			Name:          postgresqlQualifiedName,
			MinVolumeSize: &expectedVolumeSize,
		}

		dogu := &ecosystem.DoguInstallation{
			Name:          postgresqlQualifiedName,
			MinVolumeSize: &volumeSize,
		}

		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().Update(testCtx, expectedDogu).Return(nil)

		sut := NewDoguInstallationUseCase(nil, doguRepoMock, nil, nil, nil)

		// when
		err := sut.applyDoguState(
			testCtx,
			domain.DoguDiff{
				DoguName: "postgresql",
				Expected: domain.DoguDiffState{
					MinVolumeSize: &expectedVolumeSize,
				},
				NeededActions: []domain.Action{domain.ActionUpdateDoguResourceMinVolumeSize},
			},
			dogu,
			domain.BlueprintConfiguration{},
		)

		// then
		require.NoError(t, err)
	})

	t.Run("should update additional mounts", func(t *testing.T) {
		expectedDogu := &ecosystem.DoguInstallation{
			Name: postgresqlQualifiedName,
			AdditionalMounts: []ecosystem.AdditionalMount{
				{
					SourceType: ecosystem.DataSourceConfigMap,
					Name:       "configmap",
					Volume:     "volume",
					Subfolder:  subfolder,
				},
				{
					SourceType: ecosystem.DataSourceSecret,
					Name:       "secret",
					Volume:     "secvolume",
					Subfolder:  subfolder2,
				},
			},
		}

		dogu := &ecosystem.DoguInstallation{
			Name: postgresqlQualifiedName,
			AdditionalMounts: []ecosystem.AdditionalMount{
				{
					SourceType: ecosystem.DataSourceConfigMap,
					Name:       "configmap",
					Volume:     "volume",
					Subfolder:  subfolder,
				},
				{
					SourceType: ecosystem.DataSourceSecret,
					Name:       "secret",
					Volume:     "secvolume",
					Subfolder:  subfolder2,
				},
			},
		}

		diff := domain.DoguDiff{
			DoguName: "postgresql",
			Expected: domain.DoguDiffState{
				AdditionalMounts: []ecosystem.AdditionalMount{
					{
						SourceType: ecosystem.DataSourceConfigMap,
						Name:       "configmap",
						Volume:     "volume",
						Subfolder:  subfolder,
					},
					{
						SourceType: ecosystem.DataSourceSecret,
						Name:       "secret",
						Volume:     "secvolume",
						Subfolder:  subfolder2,
					},
				},
			},
			NeededActions: []domain.Action{domain.ActionUpdateAdditionalMounts},
		}

		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().Update(testCtx, expectedDogu).Return(nil)

		sut := NewDoguInstallationUseCase(nil, doguRepoMock, nil, nil, nil)

		// when
		err := sut.applyDoguState(testCtx, diff, dogu, domain.BlueprintConfiguration{})

		// then
		require.NoError(t, err)
	})

	t.Run("should process multiple update actions", func(t *testing.T) {
		volumeSize := resource.MustParse("2Gi")
		expectedVolumeSize := resource.MustParse("3Gi")
		expectedDogu := &ecosystem.DoguInstallation{
			Name:          postgresqlQualifiedName,
			Version:       version3212,
			MinVolumeSize: &expectedVolumeSize,
		}

		dogu := &ecosystem.DoguInstallation{
			Name:          postgresqlQualifiedName,
			Version:       version3211,
			MinVolumeSize: &volumeSize,
		}

		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().Update(testCtx, expectedDogu).Return(nil)

		sut := NewDoguInstallationUseCase(nil, doguRepoMock, nil, nil, nil)

		// when
		err := sut.applyDoguState(
			testCtx,
			domain.DoguDiff{
				DoguName: "postgresql",
				Expected: domain.DoguDiffState{
					Version:       &version3212,
					MinVolumeSize: &expectedVolumeSize,
				},
				NeededActions: []domain.Action{
					domain.ActionUpgrade,
					domain.ActionUpdateDoguResourceMinVolumeSize,
				},
			},
			dogu,
			domain.BlueprintConfiguration{},
		)

		// then
		require.NoError(t, err)
	})

	t.Run("action SwitchNamespace not allowed", func(t *testing.T) {
		dogu := &ecosystem.DoguInstallation{
			Name:    postgresqlQualifiedName,
			Version: version3212,
		}

		sut := NewDoguInstallationUseCase(nil, nil, nil, nil, nil)

		// when
		err := sut.applyDoguState(
			testCtx,
			domain.DoguDiff{
				DoguName: "postgresql",
				Expected: domain.DoguDiffState{
					Namespace: "premium",
				},
				NeededActions: []domain.Action{domain.ActionSwitchDoguNamespace},
			},
			dogu,
			domain.BlueprintConfiguration{
				AllowDoguNamespaceSwitch: false,
			},
		)

		// then
		require.ErrorContains(t, err, "not allowed to switch dogu namespace")
	})

	t.Run("action SwitchNamespace allowed", func(t *testing.T) {
		dogu := &ecosystem.DoguInstallation{
			Name:    postgresqlQualifiedName,
			Version: version3212,
		}
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().Update(testCtx, dogu).Return(nil)

		sut := NewDoguInstallationUseCase(nil, doguRepoMock, nil, nil, nil)

		// when
		err := sut.applyDoguState(
			testCtx,
			domain.DoguDiff{
				DoguName: "postgresql",
				Expected: domain.DoguDiffState{
					Namespace: "premium",
				},
				NeededActions: []domain.Action{domain.ActionSwitchDoguNamespace},
			},
			dogu,
			domain.BlueprintConfiguration{
				AllowDoguNamespaceSwitch: true,
			},
		)

		// then
		require.NoError(t, err)
		assert.Equal(t, cescommons.Namespace("premium"), dogu.Name.Namespace)
	})

	t.Run("unknown action", func(t *testing.T) {
		// given
		sut := NewDoguInstallationUseCase(nil, nil, nil, nil, nil)

		// when
		err := sut.applyDoguState(
			testCtx,
			domain.DoguDiff{
				DoguName: "postgresql",
				Expected: domain.DoguDiffState{
					Namespace: "premium",
				},
				NeededActions: []domain.Action{"unknown"},
			},
			nil,
			domain.BlueprintConfiguration{},
		)

		// then
		require.ErrorContains(t, err, "cannot perform unknown action \"unknown\"")
	})

	t.Run("should no fail with no actions", func(t *testing.T) {
		// given
		sut := NewDoguInstallationUseCase(nil, nil, nil, nil, nil)

		// when
		err := sut.applyDoguState(
			testCtx,
			domain.DoguDiff{
				DoguName: "postgresql",
				Expected: domain.DoguDiffState{
					Namespace: "premium",
				},
				NeededActions: []domain.Action{},
			},
			nil,
			domain.BlueprintConfiguration{},
		)

		// then
		require.NoError(t, err)
	})
}

func TestDoguInstallationUseCase_ApplyDoguStates(t *testing.T) {
	t.Run("cannot load doguInstallations", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(nil, assert.AnError)

		sut := NewDoguInstallationUseCase(nil, doguRepoMock, nil, nil, nil)

		// when
		err := sut.ApplyDoguStates(testCtx, &domain.BlueprintSpec{})

		// then
		require.ErrorIs(t, err, assert.AnError)
		assert.ErrorContains(t, err, "cannot load dogu installations")
	})

	t.Run("success", func(t *testing.T) {
		// given
		blueprint := &domain.BlueprintSpec{
			StateDiff: domain.StateDiff{
				DoguDiffs: []domain.DoguDiff{
					{
						DoguName:      "postgresql",
						NeededActions: []domain.Action{},
					},
				},
			},
			Config: domain.BlueprintConfiguration{},
		}
		blueprintSpecRepoMock := newMockBlueprintSpecRepository(t)

		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{}, nil)

		sut := NewDoguInstallationUseCase(blueprintSpecRepoMock, doguRepoMock, nil, nil, nil)

		// when
		err := sut.ApplyDoguStates(testCtx, blueprint)

		// then
		require.NoError(t, err)
	})

	t.Run("action error", func(t *testing.T) {
		// given
		blueprint := &domain.BlueprintSpec{
			StateDiff: domain.StateDiff{
				DoguDiffs: []domain.DoguDiff{
					{
						DoguName:      "postgresql",
						NeededActions: []domain.Action{domain.ActionDowngrade},
					},
				},
			},
			Config: domain.BlueprintConfiguration{},
		}

		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"postgresql": {
				Name:          postgresqlQualifiedName,
				Version:       version3211,
				UpgradeConfig: ecosystem.UpgradeConfig{},
			},
		}, nil)

		sut := NewDoguInstallationUseCase(nil, doguRepoMock, nil, nil, nil)

		// when
		err := sut.ApplyDoguStates(testCtx, blueprint)

		// then
		require.ErrorContains(t, err, fmt.Sprintf(noDowngradesExplanationTextFmt, "dogu", "dogus"))
		require.ErrorContains(t, err, "an error occurred while applying dogu state to the ecosystem")
	})
}

func TestDoguInstallationUseCase_CheckDogusUpToDate(t *testing.T) {
	timeMay := v1.NewTime(time.Date(2024, time.May, 23, 10, 0, 0, 0, time.UTC))
	timeJune := v1.NewTime(time.Date(2024, time.June, 23, 10, 0, 0, 0, time.UTC))
	timeJuly := v1.NewTime(time.Date(2024, time.July, 23, 10, 0, 0, 0, time.UTC))
	t.Run("is up to date", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"postgresql": {
				Name:             postgresqlQualifiedName,
				Version:          version3211,
				InstalledVersion: version3211,
				StartedAt:        timeJuly,
			},
			"ldap": {
				Name:             ldapQualifiedName,
				Version:          version3212,
				InstalledVersion: version3212,
				StartedAt:        timeJune,
			},
		}, nil)

		globalConfigRepoMock := newMockGlobalConfigRepository(t)
		globalConf := config.GlobalConfig{
			Config: config.Config{
				LastUpdated: &timeMay,
			},
		}
		globalConfigRepoMock.EXPECT().Get(testCtx).Return(globalConf, nil)
		doguConfigRepoMock := newMockDoguConfigRepository(t)
		sensitveDoguConfigRepoMock := newMockSensitiveDoguConfigRepository(t)
		postgresDoguConf := config.DoguConfig{
			DoguName: postgresqlQualifiedName.SimpleName,
			Config: config.Config{
				LastUpdated: &timeJune,
			},
		}
		ldapDoguConf := config.DoguConfig{
			DoguName: ldapQualifiedName.SimpleName,
			Config: config.Config{
				LastUpdated: &timeMay,
			},
		}
		doguConfigRepoMock.EXPECT().Get(testCtx, postgresqlQualifiedName.SimpleName).Return(postgresDoguConf, nil)
		doguConfigRepoMock.EXPECT().Get(testCtx, ldapQualifiedName.SimpleName).Return(ldapDoguConf, nil)
		sensitveDoguConfigRepoMock.EXPECT().Get(testCtx, postgresqlQualifiedName.SimpleName).Return(postgresDoguConf, nil)
		sensitveDoguConfigRepoMock.EXPECT().Get(testCtx, ldapQualifiedName.SimpleName).Return(ldapDoguConf, nil)

		useCase := &DoguInstallationUseCase{
			doguRepo:                doguRepoMock,
			globalConfigRepo:        globalConfigRepoMock,
			doguConfigRepo:          doguConfigRepoMock,
			sensitiveDoguConfigRepo: sensitveDoguConfigRepoMock,
		}

		// when
		dogusNotUpToDate, err := useCase.CheckDogusUpToDate(testCtx)
		// then
		require.NoError(t, err)
		require.Empty(t, dogusNotUpToDate)
	})
	t.Run("v3 dogu with installed version different from version is not up to date", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"ldap": {
				Name:             ldapQualifiedName,
				ApiVersion:       ecosystem.DoguApiVersionV3,
				Version:          ecosystem.MustParseDoguVersion("1.1.0", ecosystem.DoguApiVersionV3),
				InstalledVersion: ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3),
			},
		}, nil)
		globalConfigRepoMock := newMockGlobalConfigRepository(t)
		globalConfigRepoMock.EXPECT().Get(testCtx).Return(config.GlobalConfig{Config: config.Config{LastUpdated: &timeMay}}, nil)

		useCase := &DoguInstallationUseCase{
			doguRepo:                doguRepoMock,
			globalConfigRepo:        globalConfigRepoMock,
			doguConfigRepo:          newMockDoguConfigRepository(t),
			sensitiveDoguConfigRepo: newMockSensitiveDoguConfigRepository(t),
		}

		// when
		dogusNotUpToDate, err := useCase.CheckDogusUpToDate(testCtx)
		// then
		require.NoError(t, err)
		assert.Equal(t, []cescommons.SimpleName{ldapQualifiedName.SimpleName}, dogusNotUpToDate)
	})
	t.Run("v3 dogu without installed version is not up to date", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"ldap": {
				Name:       ldapQualifiedName,
				ApiVersion: ecosystem.DoguApiVersionV3,
				Version:    ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3),
			},
		}, nil)
		globalConfigRepoMock := newMockGlobalConfigRepository(t)
		globalConfigRepoMock.EXPECT().Get(testCtx).Return(config.GlobalConfig{Config: config.Config{LastUpdated: &timeMay}}, nil)

		useCase := &DoguInstallationUseCase{
			doguRepo:                doguRepoMock,
			globalConfigRepo:        globalConfigRepoMock,
			doguConfigRepo:          newMockDoguConfigRepository(t),
			sensitiveDoguConfigRepo: newMockSensitiveDoguConfigRepository(t),
		}

		// when
		dogusNotUpToDate, err := useCase.CheckDogusUpToDate(testCtx)
		// then
		require.NoError(t, err)
		assert.Equal(t, []cescommons.SimpleName{ldapQualifiedName.SimpleName}, dogusNotUpToDate)
	})
	t.Run("v3 dogu with same version is up to date without loading dogu config", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"ldap": {
				Name:             ldapQualifiedName,
				ApiVersion:       ecosystem.DoguApiVersionV3,
				Version:          ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3),
				InstalledVersion: ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3),
				// started before the config changed, which would not be up to date for a v2 dogu
				StartedAt: timeMay,
			},
		}, nil)
		globalConfigRepoMock := newMockGlobalConfigRepository(t)
		globalConfigRepoMock.EXPECT().Get(testCtx).Return(config.GlobalConfig{Config: config.Config{LastUpdated: &timeJuly}}, nil)

		useCase := &DoguInstallationUseCase{
			doguRepo:         doguRepoMock,
			globalConfigRepo: globalConfigRepoMock,
			// no expectations: v3 dogus have no v2 config maps
			doguConfigRepo:          newMockDoguConfigRepository(t),
			sensitiveDoguConfigRepo: newMockSensitiveDoguConfigRepository(t),
		}

		// when
		dogusNotUpToDate, err := useCase.CheckDogusUpToDate(testCtx)
		// then
		require.NoError(t, err)
		require.Empty(t, dogusNotUpToDate)
	})
	t.Run("v3 dogu with build metadata only in version is up to date", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"ldap": {
				Name:       ldapQualifiedName,
				ApiVersion: ecosystem.DoguApiVersionV3,
				Version:    ecosystem.MustParseDoguVersion("1.0.0-dev.3+abc", ecosystem.DoguApiVersionV3),
				// the dogu-operator sets the chart version without build metadata
				InstalledVersion: ecosystem.MustParseDoguVersion("1.0.0-dev.3", ecosystem.DoguApiVersionV3),
			},
		}, nil)
		globalConfigRepoMock := newMockGlobalConfigRepository(t)
		globalConfigRepoMock.EXPECT().Get(testCtx).Return(config.GlobalConfig{Config: config.Config{LastUpdated: &timeMay}}, nil)

		useCase := &DoguInstallationUseCase{
			doguRepo:                doguRepoMock,
			globalConfigRepo:        globalConfigRepoMock,
			doguConfigRepo:          newMockDoguConfigRepository(t),
			sensitiveDoguConfigRepo: newMockSensitiveDoguConfigRepository(t),
		}

		// when
		dogusNotUpToDate, err := useCase.CheckDogusUpToDate(testCtx)
		// then
		require.NoError(t, err)
		require.Empty(t, dogusNotUpToDate)
	})
	t.Run("mixed v2 and v3 dogus", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"postgresql": {
				Name:             postgresqlQualifiedName,
				Version:          version3211,
				InstalledVersion: version3211,
				StartedAt:        timeJuly,
			},
			"ldap": {
				Name:             ldapQualifiedName,
				ApiVersion:       ecosystem.DoguApiVersionV3,
				Version:          ecosystem.MustParseDoguVersion("1.1.0", ecosystem.DoguApiVersionV3),
				InstalledVersion: ecosystem.MustParseDoguVersion("1.0.0", ecosystem.DoguApiVersionV3),
			},
			"redmine": {
				Name:             redmineQualifiedDoguName,
				ApiVersion:       ecosystem.DoguApiVersionV3,
				Version:          ecosystem.MustParseDoguVersion("2.0.0", ecosystem.DoguApiVersionV3),
				InstalledVersion: ecosystem.MustParseDoguVersion("2.0.0", ecosystem.DoguApiVersionV3),
			},
		}, nil)

		globalConfigRepoMock := newMockGlobalConfigRepository(t)
		globalConfigRepoMock.EXPECT().Get(testCtx).Return(config.GlobalConfig{Config: config.Config{LastUpdated: &timeMay}}, nil)
		postgresDoguConf := config.DoguConfig{
			DoguName: postgresqlQualifiedName.SimpleName,
			Config:   config.Config{LastUpdated: &timeJune},
		}
		// config is only loaded for the v2 dogu
		doguConfigRepoMock := newMockDoguConfigRepository(t)
		doguConfigRepoMock.EXPECT().Get(testCtx, postgresqlQualifiedName.SimpleName).Return(postgresDoguConf, nil)
		sensitveDoguConfigRepoMock := newMockSensitiveDoguConfigRepository(t)
		sensitveDoguConfigRepoMock.EXPECT().Get(testCtx, postgresqlQualifiedName.SimpleName).Return(postgresDoguConf, nil)

		useCase := &DoguInstallationUseCase{
			doguRepo:                doguRepoMock,
			globalConfigRepo:        globalConfigRepoMock,
			doguConfigRepo:          doguConfigRepoMock,
			sensitiveDoguConfigRepo: sensitveDoguConfigRepoMock,
		}

		// when
		dogusNotUpToDate, err := useCase.CheckDogusUpToDate(testCtx)
		// then
		require.NoError(t, err)
		assert.Equal(t, []cescommons.SimpleName{ldapQualifiedName.SimpleName}, dogusNotUpToDate)
	})
	t.Run("version is not up to date", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"postgresql": {
				Name:             postgresqlQualifiedName,
				Version:          version3211,
				InstalledVersion: version3212,
				StartedAt:        timeJuly,
			},
		}, nil)

		globalConfigRepoMock := newMockGlobalConfigRepository(t)
		globalConf := config.GlobalConfig{
			Config: config.Config{
				LastUpdated: &timeMay,
			},
		}
		globalConfigRepoMock.EXPECT().Get(testCtx).Return(globalConf, nil)

		useCase := &DoguInstallationUseCase{
			doguRepo:         doguRepoMock,
			doguConfigRepo:   newMockDoguConfigRepository(t),
			globalConfigRepo: globalConfigRepoMock,
		}

		// when
		dogusNotUpToDate, err := useCase.CheckDogusUpToDate(testCtx)
		// then
		require.NoError(t, err)
		assert.Len(t, dogusNotUpToDate, 1)
		assert.Equal(t, dogusNotUpToDate[0], postgresqlQualifiedName.SimpleName)
	})
	t.Run("global config is not up to date", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"postgresql": {
				Name:             postgresqlQualifiedName,
				Version:          version3211,
				InstalledVersion: version3211,
				StartedAt:        timeJune,
			},
		}, nil)

		globalConfigRepoMock := newMockGlobalConfigRepository(t)
		globalConf := config.GlobalConfig{
			Config: config.Config{
				LastUpdated: &timeJuly,
			},
		}
		globalConfigRepoMock.EXPECT().Get(testCtx).Return(globalConf, nil)
		doguConfigRepoMock := newMockDoguConfigRepository(t)
		sensitiveDoguConfigRepoMock := newMockSensitiveDoguConfigRepository(t)
		doguConf := config.DoguConfig{
			DoguName: postgresqlQualifiedName.SimpleName,
			Config: config.Config{
				LastUpdated: &timeMay,
			},
		}
		doguConfigRepoMock.EXPECT().Get(testCtx, postgresqlQualifiedName.SimpleName).Return(doguConf, nil)
		sensitiveDoguConfigRepoMock.EXPECT().Get(testCtx, postgresqlQualifiedName.SimpleName).Return(doguConf, nil)

		useCase := &DoguInstallationUseCase{
			doguRepo:                doguRepoMock,
			globalConfigRepo:        globalConfigRepoMock,
			doguConfigRepo:          doguConfigRepoMock,
			sensitiveDoguConfigRepo: sensitiveDoguConfigRepoMock,
		}

		// when
		dogusNotUpToDate, err := useCase.CheckDogusUpToDate(testCtx)
		// then
		require.NoError(t, err)
		assert.Len(t, dogusNotUpToDate, 1)
		assert.Equal(t, dogusNotUpToDate[0], postgresqlQualifiedName.SimpleName)
	})
	t.Run("dogu config is not up to date", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"postgresql": {
				Name:             postgresqlQualifiedName,
				Version:          version3211,
				InstalledVersion: version3211,
				StartedAt:        timeJune,
			},
		}, nil)

		globalConfigRepoMock := newMockGlobalConfigRepository(t)
		globalConf := config.GlobalConfig{
			Config: config.Config{
				LastUpdated: &timeMay,
			},
		}
		globalConfigRepoMock.EXPECT().Get(testCtx).Return(globalConf, nil)
		doguConfigRepoMock := newMockDoguConfigRepository(t)
		doguConf := config.DoguConfig{
			DoguName: postgresqlQualifiedName.SimpleName,
			Config: config.Config{
				LastUpdated: &timeJuly,
			},
		}
		doguConfigRepoMock.EXPECT().Get(testCtx, postgresqlQualifiedName.SimpleName).Return(doguConf, nil)
		sensitiveDoguConfigRepoMock := newMockSensitiveDoguConfigRepository(t)
		sensitivbeDoguConf := config.DoguConfig{
			DoguName: postgresqlQualifiedName.SimpleName,
			Config: config.Config{
				LastUpdated: &timeMay,
			},
		}
		sensitiveDoguConfigRepoMock.EXPECT().Get(testCtx, postgresqlQualifiedName.SimpleName).Return(sensitivbeDoguConf, nil)

		useCase := &DoguInstallationUseCase{
			doguRepo:                doguRepoMock,
			globalConfigRepo:        globalConfigRepoMock,
			doguConfigRepo:          doguConfigRepoMock,
			sensitiveDoguConfigRepo: sensitiveDoguConfigRepoMock,
		}

		// when
		dogusNotUpToDate, err := useCase.CheckDogusUpToDate(testCtx)
		// then
		require.NoError(t, err)
		assert.Len(t, dogusNotUpToDate, 1)
		assert.Equal(t, dogusNotUpToDate[0], postgresqlQualifiedName.SimpleName)
	})
	t.Run("sensitive dogu config is not up to date", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"postgresql": {
				Name:             postgresqlQualifiedName,
				Version:          version3211,
				InstalledVersion: version3211,
				StartedAt:        timeJune,
			},
		}, nil)

		globalConfigRepoMock := newMockGlobalConfigRepository(t)
		globalConf := config.GlobalConfig{
			Config: config.Config{
				LastUpdated: &timeMay,
			},
		}
		globalConfigRepoMock.EXPECT().Get(testCtx).Return(globalConf, nil)
		doguConfigRepoMock := newMockDoguConfigRepository(t)
		doguConf := config.DoguConfig{
			DoguName: postgresqlQualifiedName.SimpleName,
			Config: config.Config{
				LastUpdated: &timeMay,
			},
		}
		doguConfigRepoMock.EXPECT().Get(testCtx, postgresqlQualifiedName.SimpleName).Return(doguConf, nil)
		sensitiveDoguConfigRepoMock := newMockSensitiveDoguConfigRepository(t)
		sensitivbeDoguConf := config.DoguConfig{
			DoguName: postgresqlQualifiedName.SimpleName,
			Config: config.Config{
				LastUpdated: &timeJuly,
			},
		}
		sensitiveDoguConfigRepoMock.EXPECT().Get(testCtx, postgresqlQualifiedName.SimpleName).Return(sensitivbeDoguConf, nil)

		useCase := &DoguInstallationUseCase{
			doguRepo:                doguRepoMock,
			globalConfigRepo:        globalConfigRepoMock,
			doguConfigRepo:          doguConfigRepoMock,
			sensitiveDoguConfigRepo: sensitiveDoguConfigRepoMock,
		}

		// when
		dogusNotUpToDate, err := useCase.CheckDogusUpToDate(testCtx)
		// then
		require.NoError(t, err)
		assert.Len(t, dogusNotUpToDate, 1)
		assert.Equal(t, dogusNotUpToDate[0], postgresqlQualifiedName.SimpleName)
	})
	t.Run("multiple dogus are not up to date", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"postgresql": { // version is not up to date
				Name:             postgresqlQualifiedName,
				Version:          version3211,
				InstalledVersion: version3212,
				StartedAt:        timeJuly,
			},
			"ldap": { // dogu config is not up to date
				Name:             ldapQualifiedName,
				Version:          version3211,
				InstalledVersion: version3211,
				StartedAt:        timeJune,
			},
			"cas": { // global config is not up to date
				Name:             casQualifiedName,
				Version:          version3211,
				InstalledVersion: version3211,
				StartedAt:        timeMay,
			},
		}, nil)

		globalConfigRepoMock := newMockGlobalConfigRepository(t)
		globalConf := config.GlobalConfig{
			Config: config.Config{
				LastUpdated: &timeJune,
			},
		}
		globalConfigRepoMock.EXPECT().Get(testCtx).Return(globalConf, nil)
		doguConfigRepoMock := newMockDoguConfigRepository(t)
		sensitiveDoguConfigRepoMock := newMockSensitiveDoguConfigRepository(t)
		ldapDoguConf := config.DoguConfig{
			DoguName: postgresqlQualifiedName.SimpleName,
			Config: config.Config{
				LastUpdated: &timeJuly,
			},
		}
		casDoguConf := config.DoguConfig{
			DoguName: postgresqlQualifiedName.SimpleName,
			Config: config.Config{
				LastUpdated: &timeMay,
			},
		}
		doguConfigRepoMock.EXPECT().Get(testCtx, ldapQualifiedName.SimpleName).Return(ldapDoguConf, nil)
		doguConfigRepoMock.EXPECT().Get(testCtx, casQualifiedName.SimpleName).Return(casDoguConf, nil)
		sensitiveDoguConfigRepoMock.EXPECT().Get(testCtx, ldapQualifiedName.SimpleName).Return(ldapDoguConf, nil)
		sensitiveDoguConfigRepoMock.EXPECT().Get(testCtx, casQualifiedName.SimpleName).Return(casDoguConf, nil)

		useCase := &DoguInstallationUseCase{
			doguRepo:                doguRepoMock,
			globalConfigRepo:        globalConfigRepoMock,
			doguConfigRepo:          doguConfigRepoMock,
			sensitiveDoguConfigRepo: sensitiveDoguConfigRepoMock,
		}

		// when
		dogusNotUpToDate, err := useCase.CheckDogusUpToDate(testCtx)
		// then
		require.NoError(t, err)
		assert.Len(t, dogusNotUpToDate, 3)
		assert.Contains(t, dogusNotUpToDate, postgresqlQualifiedName.SimpleName)
		assert.Contains(t, dogusNotUpToDate, ldapQualifiedName.SimpleName)
		assert.Contains(t, dogusNotUpToDate, casQualifiedName.SimpleName)
	})

	t.Run("error on dogu GetAll error", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(nil, assert.AnError)

		useCase := &DoguInstallationUseCase{
			doguRepo: doguRepoMock,
		}

		// when
		dogusNotUpToDate, err := useCase.CheckDogusUpToDate(testCtx)
		// then
		require.Error(t, err)
		require.Nil(t, dogusNotUpToDate)
	})
	t.Run("error on global config Get error", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(nil, nil)

		globalConfigRepoMock := newMockGlobalConfigRepository(t)
		globalConfigRepoMock.EXPECT().Get(testCtx).Return(config.GlobalConfig{}, assert.AnError)

		useCase := &DoguInstallationUseCase{
			doguRepo:         doguRepoMock,
			globalConfigRepo: globalConfigRepoMock,
		}

		// when
		dogusNotUpToDate, err := useCase.CheckDogusUpToDate(testCtx)
		// then
		require.Error(t, err)
		require.Nil(t, dogusNotUpToDate)
	})
	t.Run("error on dogu config Get error", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"postgresql": {
				Name:             postgresqlQualifiedName,
				Version:          version3211,
				InstalledVersion: version3211,
				StartedAt:        timeJuly,
			},
		}, nil)

		globalConfigRepoMock := newMockGlobalConfigRepository(t)
		globalConfigRepoMock.EXPECT().Get(testCtx).Return(config.GlobalConfig{}, nil)
		doguConfigRepoMock := newMockDoguConfigRepository(t)
		doguConfigRepoMock.EXPECT().Get(testCtx, postgresqlQualifiedName.SimpleName).Return(config.DoguConfig{}, assert.AnError)

		useCase := &DoguInstallationUseCase{
			doguRepo:         doguRepoMock,
			globalConfigRepo: globalConfigRepoMock,
			doguConfigRepo:   doguConfigRepoMock,
		}

		// when
		dogusNotUpToDate, err := useCase.CheckDogusUpToDate(testCtx)
		// then
		require.Error(t, err)
		require.Nil(t, dogusNotUpToDate)
	})
	t.Run("error on sensitive dogu config Get error", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"postgresql": {
				Name:             postgresqlQualifiedName,
				Version:          version3211,
				InstalledVersion: version3211,
				StartedAt:        timeJuly,
			},
		}, nil)

		globalConfigRepoMock := newMockGlobalConfigRepository(t)
		globalConfigRepoMock.EXPECT().Get(testCtx).Return(config.GlobalConfig{}, nil)
		doguConfigRepoMock := newMockDoguConfigRepository(t)
		doguConfigRepoMock.EXPECT().Get(testCtx, postgresqlQualifiedName.SimpleName).Return(config.DoguConfig{}, nil)
		sensitiveDoguConfigRepoMock := newMockSensitiveDoguConfigRepository(t)
		sensitiveDoguConfigRepoMock.EXPECT().Get(testCtx, postgresqlQualifiedName.SimpleName).Return(config.DoguConfig{}, assert.AnError)

		useCase := &DoguInstallationUseCase{
			doguRepo:                doguRepoMock,
			globalConfigRepo:        globalConfigRepoMock,
			doguConfigRepo:          doguConfigRepoMock,
			sensitiveDoguConfigRepo: sensitiveDoguConfigRepoMock,
		}

		// when
		dogusNotUpToDate, err := useCase.CheckDogusUpToDate(testCtx)
		// then
		require.Error(t, err)
		require.Nil(t, dogusNotUpToDate)
	})
}

func TestDoguInstallationUseCase_CheckDoguHealth(t *testing.T) {
	redmineQualifiedName := cescommons.QualifiedName{Namespace: "official", SimpleName: "redmine"}
	scmQualifiedName := cescommons.QualifiedName{Namespace: "official", SimpleName: "scm"}
	jenkinsQualifiedName := cescommons.QualifiedName{Namespace: "official", SimpleName: "jenkins"}

	t.Run("should treat v2 and v3 dogus alike", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"postgresql": {Name: postgresqlQualifiedName, Health: ecosystem.AvailableHealthStatus},
			"ldap":       {Name: ldapQualifiedName, ApiVersion: ecosystem.DoguApiVersionV3, Health: ecosystem.AvailableHealthStatus},
			"redmine":    {Name: redmineQualifiedName, Health: ecosystem.UnavailableHealthStatus},
			"cas":        {Name: casQualifiedName, ApiVersion: ecosystem.DoguApiVersionV3, Health: ecosystem.UnavailableHealthStatus},
			"scm":        {Name: scmQualifiedName, Health: ecosystem.PendingHealthStatus},
			"jenkins":    {Name: jenkinsQualifiedName, ApiVersion: ecosystem.DoguApiVersionV3, Health: ecosystem.PendingHealthStatus},
		}, nil)
		sut := &DoguInstallationUseCase{doguRepo: doguRepoMock}

		// when
		result, err := sut.CheckDoguHealth(testCtx)

		// then
		require.NoError(t, err)
		require.Len(t, result.DogusByStatus, 3)
		assert.ElementsMatch(t, []cescommons.SimpleName{"postgresql", "ldap"}, result.DogusByStatus[ecosystem.AvailableHealthStatus])
		assert.ElementsMatch(t, []cescommons.SimpleName{"redmine", "cas"}, result.DogusByStatus[ecosystem.UnavailableHealthStatus])
		assert.ElementsMatch(t, []cescommons.SimpleName{"scm", "jenkins"}, result.DogusByStatus[ecosystem.PendingHealthStatus])
		assert.False(t, result.AllHealthy())
		assert.Equal(t, "4 dogu(s) are unhealthy: cas, jenkins, redmine, scm", result.String())
	})

	t.Run("should be healthy if all v2 and v3 dogus are healthy", func(t *testing.T) {
		// given
		doguRepoMock := newMockDoguInstallationRepository(t)
		doguRepoMock.EXPECT().GetAll(testCtx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"postgresql": {Name: postgresqlQualifiedName, Health: ecosystem.AvailableHealthStatus},
			"ldap":       {Name: ldapQualifiedName, ApiVersion: ecosystem.DoguApiVersionV3, Health: ecosystem.AvailableHealthStatus},
		}, nil)
		sut := &DoguInstallationUseCase{doguRepo: doguRepoMock}

		// when
		result, err := sut.CheckDoguHealth(testCtx)

		// then
		require.NoError(t, err)
		assert.True(t, result.AllHealthy())
	})
}
