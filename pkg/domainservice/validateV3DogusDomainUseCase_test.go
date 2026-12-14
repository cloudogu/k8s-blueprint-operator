package domainservice

import (
	"testing"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"github.com/stretchr/testify/assert"
)

func TestValidateV3DogusDomainUseCase_ValidateNoV3Dogus(t *testing.T) {
	installedWithV3 := func(t *testing.T) DoguInstallationRepository {
		m := NewMockDoguInstallationRepository(t)
		m.EXPECT().GetAll(ctx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"redmine":  {Name: officialRedmine, ApiVersion: ecosystem.DoguApiVersionV3},
			"postgres": {Name: officialPostgres, ApiVersion: ecosystem.DoguApiVersionV3},
			"scm":      {Name: officialScm},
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
				Dogus: []domain.Dogu{{Name: officialRedmine}},
			},
			wantErr: func(t assert.TestingT, err error, i ...interface{}) bool {
				var internalErr *InternalError
				return assert.ErrorIs(t, err, assert.AnError) &&
					assert.ErrorAs(t, err, &internalErr) &&
					assert.ErrorContains(t, err, "cannot get installed dogus for V3 dogu validation")
			},
		},
		{
			name: "no v3 dogus installed",
			doguRepositoryFn: func(t *testing.T) DoguInstallationRepository {
				m := NewMockDoguInstallationRepository(t)
				m.EXPECT().GetAll(ctx).Return(map[cescommons.SimpleName]*ecosystem.DoguInstallation{
					"redmine":  {Name: officialRedmine},
					"postgres": {Name: officialPostgres},
				}, nil)
				return m
			},
			effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{{Name: officialRedmine}, {Name: officialPostgres, Absent: true}},
				Config: domain.Config{Dogus: domain.DoguConfig{
					"redmine": {{Key: "logging/root", Absent: true}},
				}},
			},
			wantErr: assert.NoError,
		},
		{
			name:             "v3 dogus installed but not in blueprint",
			doguRepositoryFn: installedWithV3,
			effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{{Name: officialScm}},
				Config: domain.Config{Dogus: domain.DoguConfig{
					"scm": {{Key: "logging/root", Absent: true}},
					"cas": {{Key: "password", Sensitive: true, Absent: true}},
				}},
			},
			wantErr: assert.NoError,
		},
		{
			name:             "v3 dogu as absent dogu",
			doguRepositoryFn: installedWithV3,
			effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{{Name: officialPostgres, Absent: true}},
			},
			wantErr: invalidWith("dogu(s) postgres are installed as V3 dogus and cannot be managed by blueprint yet"),
		},
		{
			name:             "multiple v3 dogus with duplicates",
			doguRepositoryFn: installedWithV3,
			effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{{Name: officialRedmine}, {Name: officialScm}, {Name: officialPostgres, Absent: true}},
				Config: domain.Config{Dogus: domain.DoguConfig{
					"redmine": {
						{Key: "logging/root", Absent: true},
						{Key: "password", Sensitive: true, Absent: true},
					},
					"postgres": {{Key: "logging/root", Absent: true}},
				}},
			},
			wantErr: invalidWith("dogu(s) postgres, redmine are installed as V3 dogus and cannot be managed by blueprint yet"),
		},
		{
			name:             "v3 dogu as present dogu",
			doguRepositoryFn: installedWithV3,
			effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{{Name: officialRedmine}},
			},
			wantErr: invalidWith("dogu(s) redmine are installed as V3 dogus and cannot be managed by blueprint yet"),
		},
		{
			name:             "v3 dogu only in config",
			doguRepositoryFn: installedWithV3,
			effectiveBlueprint: domain.EffectiveBlueprint{
				Config: domain.Config{Dogus: domain.DoguConfig{
					"redmine": {{Key: "logging/root", Absent: true}},
				}},
			},
			wantErr: invalidWith("dogu(s) redmine are installed as V3 dogus and cannot be managed by blueprint yet"),
		},
		{
			name:             "v3 dogu only in sensitive config",
			doguRepositoryFn: installedWithV3,
			effectiveBlueprint: domain.EffectiveBlueprint{
				Config: domain.Config{Dogus: domain.DoguConfig{
					"postgres": {{Key: "password", Sensitive: true, SecretRef: &domain.SensitiveValueRef{SecretName: "secret", SecretKey: "password"}}},
				}},
			},
			wantErr: invalidWith("dogu(s) postgres are installed as V3 dogus and cannot be managed by blueprint yet"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useCase := NewValidateV3DogusDomainUseCase(tt.doguRepositoryFn(t))
			err := useCase.ValidateNoV3Dogus(ctx, tt.effectiveBlueprint)
			tt.wantErr(t, err)
		})
	}
}
