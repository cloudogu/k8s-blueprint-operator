package domainservice

import (
	"testing"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"github.com/stretchr/testify/assert"
)

func TestValidateDoguApiVersionDomainUseCase_ValidateDoguApiVersions(t *testing.T) {
	installedDogusRepoFn := func(t *testing.T) DoguInstallationRepository {
		m := NewMockDoguInstallationRepository(t)
		m.EXPECT().GetAll(ctx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"redmine":  {Name: officialRedmine, ApiVersion: ecosystem.DoguApiVersionV3},
			"postgres": {Name: officialPostgres, ApiVersion: ecosystem.DoguApiVersionV3},
			"scm":      {Name: officialScm, ApiVersion: ecosystem.DoguApiVersionV2},
			"plantuml": {Name: officialPlantuml, ApiVersion: ecosystem.DoguApiVersionV2},
		}, nil)
		return m
	}
	invalidWith := func(message string) assert.ErrorAssertionFunc {
		return func(t assert.TestingT, err error, i ...interface{}) bool {
			var invalidErr *domain.InvalidBlueprintError
			return assert.ErrorAs(t, err, &invalidErr) &&
				assert.EqualError(t, err, message)
		}
	}
	const apiVersionChangeHint = " cannot change their dogu API version via blueprint; " +
		"only a migration of present dogus from v2 to v3 is supported and absent dogus must be marked with their installed dogu API version"
	v2 := ecosystem.DoguApiVersionV2
	v3 := ecosystem.DoguApiVersionV3

	tests := []struct {
		name               string
		doguRepositoryFn   func(t *testing.T) DoguInstallationRepository
		effectiveBlueprint domain.EffectiveBlueprint
		wantErr            assert.ErrorAssertionFunc
	}{
		{
			name: "fail to load installed dogus",
			doguRepositoryFn: func(t *testing.T) DoguInstallationRepository {
				m := NewMockDoguInstallationRepository(t)
				m.EXPECT().GetAll(ctx).Return(nil, assert.AnError)
				return m
			},
			effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{{Name: officialRedmine, ApiVersion: v3}},
			},
			wantErr: func(t assert.TestingT, err error, i ...interface{}) bool {
				var internalErr *InternalError
				return assert.ErrorIs(t, err, assert.AnError) &&
					assert.ErrorAs(t, err, &internalErr) &&
					assert.ErrorContains(t, err, "cannot get installed dogus for dogu API version validation")
			},
		},
		{
			name: "no dogus installed",
			doguRepositoryFn: func(t *testing.T) DoguInstallationRepository {
				m := NewMockDoguInstallationRepository(t)
				m.EXPECT().GetAll(ctx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{}, nil)
				return m
			},
			effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{
					{Name: officialRedmine, ApiVersion: v3},
					{Name: officialPostgres, ApiVersion: v2, Absent: true},
				},
			},
			wantErr: assert.NoError,
		},
		{
			name:             "same dogu API versions, present and absent",
			doguRepositoryFn: installedDogusRepoFn,
			effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{
					{Name: officialRedmine, ApiVersion: v3},
					{Name: officialPostgres, ApiVersion: v3, Absent: true},
					{Name: officialScm, ApiVersion: v2},
					{Name: officialPlantuml, ApiVersion: v2, Absent: true},
					{Name: officialNginx, ApiVersion: v3},
				},
			},
			wantErr: assert.NoError,
		},
		{
			name:             "migration of present dogu from v2 to v3",
			doguRepositoryFn: installedDogusRepoFn,
			effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{{Name: officialScm, ApiVersion: v3}},
			},
			wantErr: assert.NoError,
		},
		{
			name:             "present dogu from v3 to v2",
			doguRepositoryFn: installedDogusRepoFn,
			effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{{Name: officialRedmine, ApiVersion: v2}},
			},
			wantErr: invalidWith("dogu(s) redmine (installed: v3, blueprint: v2)" + apiVersionChangeHint),
		},
		{
			name:             "absent dogu installed as v3 marked as v2",
			doguRepositoryFn: installedDogusRepoFn,
			effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{{Name: officialPostgres, ApiVersion: v2, Absent: true}},
			},
			wantErr: invalidWith("dogu(s) postgres (absent, installed: v3, blueprint: v2)" + apiVersionChangeHint),
		},
		{
			name:             "absent dogu installed as v2 marked as v3",
			doguRepositoryFn: installedDogusRepoFn,
			effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{{Name: officialScm, ApiVersion: v3, Absent: true}},
			},
			wantErr: invalidWith("dogu(s) scm (absent, installed: v2, blueprint: v3)" + apiVersionChangeHint),
		},
		{
			name:             "multiple violations sorted and without duplicates",
			doguRepositoryFn: installedDogusRepoFn,
			effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{
					{Name: officialScm, ApiVersion: v3, Absent: true},
					{Name: officialRedmine, ApiVersion: v2},
					{Name: officialPlantuml, ApiVersion: v3},
					{Name: officialPostgres, ApiVersion: v2, Absent: true},
					{Name: officialRedmine, ApiVersion: v2},
				},
			},
			wantErr: invalidWith("dogu(s) postgres (absent, installed: v3, blueprint: v2), redmine (installed: v3, blueprint: v2), scm (absent, installed: v2, blueprint: v3)" + apiVersionChangeHint),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useCase := NewValidateDoguApiVersionDomainUseCase(tt.doguRepositoryFn(t))
			err := useCase.ValidateDoguApiVersions(ctx, tt.effectiveBlueprint)
			tt.wantErr(t, err)
		})
	}
}
