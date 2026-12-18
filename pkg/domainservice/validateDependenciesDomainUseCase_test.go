package domainservice

import (
	"context"
	"testing"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/cesapp-lib/core"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var (
	version1_0_0_1  = ecosystem.MustParseDoguVersion("1.0.0-1", ecosystem.DoguApiVersionV2)
	version2_0_0_1  = ecosystem.MustParseDoguVersion("2.0.0-1", ecosystem.DoguApiVersionV2)
	version2_0_0_3  = ecosystem.MustParseDoguVersion("2.0.0-3", ecosystem.DoguApiVersionV2)
	version1_26_3_2 = ecosystem.MustParseDoguVersion("1.26.3-2", ecosystem.DoguApiVersionV2)

	officialNamespace   = cescommons.Namespace("official")
	premiumNamespace    = cescommons.Namespace("premium")
	k8sNamespace        = cescommons.Namespace("k8s")
	helloworldNamespace = cescommons.Namespace("helloworld")

	officialNginx         = cescommons.QualifiedName{Namespace: officialNamespace, SimpleName: cescommons.SimpleName("nginx")}
	officialRedmine       = cescommons.QualifiedName{Namespace: officialNamespace, SimpleName: cescommons.SimpleName("redmine")}
	officialRedmine2      = cescommons.QualifiedName{Namespace: officialNamespace, SimpleName: cescommons.SimpleName("redmine2")}
	officialPostgres      = cescommons.QualifiedName{Namespace: officialNamespace, SimpleName: cescommons.SimpleName("postgres")}
	premiumPostgres       = cescommons.QualifiedName{Namespace: premiumNamespace, SimpleName: cescommons.SimpleName("postgres")}
	officialK8sCesControl = cescommons.QualifiedName{Namespace: officialNamespace, SimpleName: cescommons.SimpleName("k8s-ces-control")}
	officialScm           = cescommons.QualifiedName{Namespace: officialNamespace, SimpleName: cescommons.SimpleName("scm")}
	k8sNginxStatic        = cescommons.QualifiedName{Namespace: k8sNamespace, SimpleName: cescommons.SimpleName("nginx-static")}
	k8sNginxIngress       = cescommons.QualifiedName{Namespace: k8sNamespace, SimpleName: cescommons.SimpleName("nginx-ingress")}
	officialPlantuml      = cescommons.QualifiedName{Namespace: officialNamespace, SimpleName: cescommons.SimpleName("plantuml")}
	officialUnknownDogu   = cescommons.QualifiedName{Namespace: officialNamespace, SimpleName: cescommons.SimpleName("unknownDogu")}
	helloworldBluespice   = cescommons.QualifiedName{Namespace: helloworldNamespace, SimpleName: cescommons.SimpleName("bluespice")}
	ldapMapper            = cescommons.QualifiedName{Namespace: officialNamespace, SimpleName: cescommons.SimpleName("ldap-mapper")}

	ctx = context.Background()
)

func Test_checkDependencyVersion(t *testing.T) {
	type args struct {
		doguInBlueprint domain.Dogu
		expectedVersion string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{name: "exact version", args: args{doguInBlueprint: domain.Dogu{Name: officialNginx, Version: &version2_0_0_1}, expectedVersion: "2.0.0-1"}, wantErr: false},
		{name: "has lower version", args: args{doguInBlueprint: domain.Dogu{Name: officialNginx, Version: &version2_0_0_1}, expectedVersion: ">=2.0.0-2"}, wantErr: true},
		{name: "has higher version", args: args{doguInBlueprint: domain.Dogu{Name: officialNginx, Version: &version2_0_0_3}, expectedVersion: ">=2.0.0-2"}, wantErr: false},
		{name: "needs lower version", args: args{doguInBlueprint: domain.Dogu{Name: officialNginx, Version: &version2_0_0_3}, expectedVersion: "<=2.0.0-2"}, wantErr: true},
		{name: "needs higher version", args: args{doguInBlueprint: domain.Dogu{Name: officialNginx, Version: &version2_0_0_1}, expectedVersion: ">2.0.0-1"}, wantErr: true},
		{name: "no constraint", args: args{doguInBlueprint: domain.Dogu{Name: officialNginx, Version: &version2_0_0_1}, expectedVersion: ""}, wantErr: false},
		{name: "not parsable expected version", args: args{doguInBlueprint: domain.Dogu{Name: officialNginx, Version: &version2_0_0_1}, expectedVersion: "abc"}, wantErr: true},
		{name: "empty actual version", args: args{doguInBlueprint: domain.Dogu{Name: officialNginx, Version: &ecosystem.DoguVersion{}}, expectedVersion: "2.0.0-1"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := checkDependencyVersion(tt.args.doguInBlueprint, tt.args.expectedVersion); (err != nil) != tt.wantErr {
				t.Errorf("checkDependencyVersion() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateDependenciesDomainUseCase_ValidateDependenciesForAllDogus(t *testing.T) {
	type args struct {
		effectiveBlueprint domain.EffectiveBlueprint
	}
	type constructorArgs struct {
		doguRegistry                  RemoteDoguRegistry
		authRegistrationEnabled       bool
		disablePostfixDependencyCheck bool
	}
	tests := []struct {
		name            string
		args            args
		constructorArgs constructorArgs
		wantErr         bool
		errorContains   string
	}{
		{
			name: "all ok",
			args: args{
				effectiveBlueprint: domain.EffectiveBlueprint{
					Dogus: []domain.Dogu{
						{Name: officialRedmine, Version: &version1_0_0_1},
						{Name: officialPostgres, Version: &version1_0_0_1},
					},
				},
			},
			constructorArgs: constructorArgs{
				doguRegistry: testDataDoguRegistry,
			},
			wantErr: false,
		},
		{
			name: "namespace change", // redmine has dependency to postgres, but postgres is usually in official
			args: args{
				effectiveBlueprint: domain.EffectiveBlueprint{
					Dogus: []domain.Dogu{
						{Name: officialRedmine, Version: &version1_0_0_1},
						{Name: officialPostgres, Version: &version1_0_0_1},
					},
				},
			},
			constructorArgs: constructorArgs{
				doguRegistry: testDataDoguRegistry,
			},
			wantErr: false,
		},
		{
			name: "missing dependency",
			args: args{
				effectiveBlueprint: domain.EffectiveBlueprint{
					Dogus: []domain.Dogu{
						{Name: officialRedmine, Version: &version1_0_0_1},
					},
				},
			},
			constructorArgs: constructorArgs{
				doguRegistry: testDataDoguRegistry,
			},
			wantErr:       true,
			errorContains: "dependencies for dogu 'official/redmine' are not satisfied in blueprint: dependency 'postgres' in version '1.0.0-1' is not a present dogu in the effective blueprint",
		},
		{
			name: "unknown dogu",
			args: args{
				effectiveBlueprint: domain.EffectiveBlueprint{
					Dogus: []domain.Dogu{
						{Name: officialRedmine2, Version: &version1_0_0_1},
					},
				},
			},
			constructorArgs: constructorArgs{
				doguRegistry: testDataDoguRegistry,
			},
			wantErr:       true,
			errorContains: "remote dogu registry has no dogu specification for at least one wanted dogu: dogu official/redmine2 in version 1.0.0-1 not found",
		},
		{
			name: "package dependency",
			args: args{
				effectiveBlueprint: domain.EffectiveBlueprint{
					Dogus: []domain.Dogu{
						{Name: officialK8sCesControl, Version: &version1_0_0_1},
					},
				},
			},
			constructorArgs: constructorArgs{
				doguRegistry: testDataDoguRegistry,
			},
			wantErr: false,
		},
		{
			name: "missing nginx-static and nginx ingress on nginx dependency",
			args: args{effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{
					{Name: officialScm, Version: &version1_0_0_1},
				},
			}},
			constructorArgs: constructorArgs{
				doguRegistry: testDataDoguRegistry,
			},
			wantErr: true,
		},
		{
			name: "ok with nginx dependency",
			args: args{effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{
					{Name: officialPlantuml, Version: &version1_0_0_1},
					{Name: k8sNginxStatic, Version: &version1_0_0_1},
					{Name: k8sNginxIngress, Version: &version1_0_0_1},
				},
			}},
			constructorArgs: constructorArgs{
				doguRegistry: testDataDoguRegistry,
			},
			wantErr: false,
		},
		{
			name: "registrator should be ignored",
			args: args{effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{
					{Name: ldapMapper, Version: &version1_0_0_1},
				},
			}},
			constructorArgs: constructorArgs{
				doguRegistry: testDataDoguRegistry,
			},
			wantErr: false,
		},
		{
			name: "cas should be ignored if auth registration is enabled",
			args: args{effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{
					{Name: helloworldBluespice, Version: &version1_0_0_1},
				},
			}},
			constructorArgs: constructorArgs{
				doguRegistry:            testDataDoguRegistryWithoutCasAndPostfix,
				authRegistrationEnabled: true,
			},
			wantErr: false,
		},
		{
			name: "postfix should be ignored if postfix dependency check is disabled",
			args: args{effectiveBlueprint: domain.EffectiveBlueprint{
				Dogus: []domain.Dogu{
					{Name: officialRedmine, Version: &version1_0_0_1},
				},
			}},
			constructorArgs: constructorArgs{
				doguRegistry:                  testDataDoguRegistryWithoutCasAndPostfix,
				disablePostfixDependencyCheck: true,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useCase := NewValidateDependenciesDomainUseCase(tt.constructorArgs.doguRegistry, tt.constructorArgs.authRegistrationEnabled, tt.constructorArgs.disablePostfixDependencyCheck)
			err := useCase.ValidateDependenciesForAllDogus(ctx, tt.args.effectiveBlueprint)
			if err != nil {
				if !tt.wantErr {
					t.Errorf("ValidateDependenciesForAllDogus() error = %v, wantErr %v", err, tt.wantErr)
				}
				assert.ErrorContains(t, err, tt.errorContains)
			}
		})
	}
}

func TestValidateDependenciesDomainUseCase_ValidateDependenciesForAllDogus_NotFoundError(t *testing.T) {
	// given
	RegistryMock := NewMockRemoteDoguRegistry(t)
	useCase := NewValidateDependenciesDomainUseCase(RegistryMock, false, false)

	RegistryMock.EXPECT().GetDogus(ctx, mock.Anything).Return(nil, &NotFoundError{Message: "my error"})
	// when
	err := useCase.ValidateDependenciesForAllDogus(ctx, domain.EffectiveBlueprint{
		Dogus: []domain.Dogu{
			{Name: officialUnknownDogu, Version: &version1_0_0_1},
		},
	})
	// then
	require.Error(t, err)
	var errorType *NotFoundError
	assert.ErrorAs(t, err, &errorType)
}

func TestValidateDependenciesDomainUseCase_ValidateDependenciesForAllDogus_internalError(t *testing.T) {
	// given
	RegistryMock := NewMockRemoteDoguRegistry(t)
	useCase := NewValidateDependenciesDomainUseCase(RegistryMock, false, false)

	RegistryMock.EXPECT().GetDogus(ctx, mock.Anything).Return(nil, &InternalError{Message: "my error"})
	// when
	err := useCase.ValidateDependenciesForAllDogus(ctx, domain.EffectiveBlueprint{
		Dogus: []domain.Dogu{
			{Name: officialRedmine, Version: &version1_0_0_1},
		},
	})
	// then
	require.Error(t, err)
	var internalError *InternalError
	assert.ErrorAs(t, err, &internalError)
}

func TestValidateDependenciesDomainUseCase_ValidateDependenciesForAllDogus_collectDependencyErrors(t *testing.T) {
	// given
	useCase := NewValidateDependenciesDomainUseCase(testDataDoguRegistry, false, false)
	// when
	err := useCase.ValidateDependenciesForAllDogus(ctx, domain.EffectiveBlueprint{
		Dogus: []domain.Dogu{
			{Name: officialRedmine, Version: &version1_0_0_1},
			{Name: helloworldBluespice, Version: &version1_0_0_1},
		},
	})
	// then
	require.Error(t, err)
	var expectedErrorType *domain.InvalidBlueprintError
	require.ErrorAs(t, err, &expectedErrorType)
	assert.ErrorContains(t, err, "dependencies are not satisfied in effective blueprint")
	assert.ErrorContains(t, err, "dependencies for dogu 'official/redmine' are not satisfied in blueprint: dependency 'postgres' in version '1.0.0-1' is not a present dogu in the effective blueprint")
	assert.ErrorContains(t, err, "dependencies for dogu 'helloworld/bluespice' are not satisfied in blueprint: dependency 'official/mysql' in version '1.0.0-1' is not a present dogu in the effective blueprint")
}

func TestValidateDependenciesDomainUseCase_ValidateDependenciesForAllDogus_v3Dogus(t *testing.T) {
	v3Version := ecosystem.MustParseDoguVersion("1.0.0-dev.1", ecosystem.DoguApiVersionV3)
	redmineSpec := &core.Dogu{
		Name:    "official/redmine",
		Version: "1.0.0-1",
		Dependencies: []core.Dependency{
			{Type: core.DependencyTypeDogu, Name: "postgres", Version: "1.0.0-1"},
		},
	}
	postgresSpec := &core.Dogu{Name: "official/postgres", Version: "1.0.0-1"}
	redmineToLoad := cescommons.QualifiedVersion{Name: officialRedmine, Version: mustCoreVersion(version1_0_0_1)}
	postgresToLoad := cescommons.QualifiedVersion{Name: officialPostgres, Version: mustCoreVersion(version1_0_0_1)}

	t.Run("load dogu specifications only for v2 dogus", func(t *testing.T) {
		// given
		registryMock := NewMockRemoteDoguRegistry(t)
		registryMock.EXPECT().GetDogus(ctx, []cescommons.QualifiedVersion{redmineToLoad, postgresToLoad}).
			Return(map[cescommons.QualifiedName]*core.Dogu{officialRedmine: redmineSpec, officialPostgres: postgresSpec}, nil)
		useCase := NewValidateDependenciesDomainUseCase(registryMock, false, false)
		// when
		err := useCase.ValidateDependenciesForAllDogus(ctx, domain.EffectiveBlueprint{
			Dogus: []domain.Dogu{
				{Name: officialRedmine, Version: &version1_0_0_1, ApiVersion: ecosystem.DoguApiVersionV2},
				{Name: officialScm, Version: &v3Version, ApiVersion: ecosystem.DoguApiVersionV3},
				{Name: officialPostgres, Version: &version1_0_0_1, ApiVersion: ecosystem.DoguApiVersionV2},
			},
		})
		// then
		require.NoError(t, err)
	})

	t.Run("do not call the remote dogu registry without v2 dogus", func(t *testing.T) {
		// given
		registryMock := NewMockRemoteDoguRegistry(t)
		useCase := NewValidateDependenciesDomainUseCase(registryMock, false, false)
		// when
		err := useCase.ValidateDependenciesForAllDogus(ctx, domain.EffectiveBlueprint{
			Dogus: []domain.Dogu{
				{Name: officialRedmine, Version: &v3Version, ApiVersion: ecosystem.DoguApiVersionV3},
				{Name: officialPostgres, Version: &version1_0_0_1, ApiVersion: ecosystem.DoguApiVersionV2, Absent: true},
			},
		})
		// then
		require.NoError(t, err)
	})

	t.Run("v2 dogu must not depend on a v3 dogu", func(t *testing.T) {
		// given
		registryMock := NewMockRemoteDoguRegistry(t)
		registryMock.EXPECT().GetDogus(ctx, []cescommons.QualifiedVersion{redmineToLoad}).
			Return(map[cescommons.QualifiedName]*core.Dogu{officialRedmine: redmineSpec}, nil)
		useCase := NewValidateDependenciesDomainUseCase(registryMock, false, false)
		// when
		err := useCase.ValidateDependenciesForAllDogus(ctx, domain.EffectiveBlueprint{
			Dogus: []domain.Dogu{
				{Name: officialRedmine, Version: &version1_0_0_1, ApiVersion: ecosystem.DoguApiVersionV2},
				{Name: officialPostgres, Version: &v3Version, ApiVersion: ecosystem.DoguApiVersionV3},
			},
		})
		// then
		var invalidErr *domain.InvalidBlueprintError
		require.ErrorAs(t, err, &invalidErr)
		assert.ErrorContains(t, err, "dependencies for dogu 'official/redmine' are not satisfied in blueprint: "+
			"dependency \"postgres\" is a V3 dogu in the blueprint; v2 dogus cannot depend on V3 dogus")
	})

	t.Run("optional dependency of a v2 dogu to a v3 dogu is ok", func(t *testing.T) {
		// given
		redmineWithOptionalPostgres := &core.Dogu{
			Name:    "official/redmine",
			Version: "1.0.0-1",
			OptionalDependencies: []core.Dependency{
				{Type: core.DependencyTypeDogu, Name: "postgres", Version: "1.0.0-1"},
			},
		}
		registryMock := NewMockRemoteDoguRegistry(t)
		registryMock.EXPECT().GetDogus(ctx, []cescommons.QualifiedVersion{redmineToLoad}).
			Return(map[cescommons.QualifiedName]*core.Dogu{officialRedmine: redmineWithOptionalPostgres}, nil)
		useCase := NewValidateDependenciesDomainUseCase(registryMock, false, false)
		// when
		err := useCase.ValidateDependenciesForAllDogus(ctx, domain.EffectiveBlueprint{
			Dogus: []domain.Dogu{
				{Name: officialRedmine, Version: &version1_0_0_1, ApiVersion: ecosystem.DoguApiVersionV2},
				{Name: officialPostgres, Version: &v3Version, ApiVersion: ecosystem.DoguApiVersionV3},
			},
		})
		// then
		require.NoError(t, err)
	})
}

func mustCoreVersion(version ecosystem.DoguVersion) core.Version {
	coreVersion, ok := version.CoreVersion()
	if !ok {
		panic("not a v2 dogu version: " + version.String())
	}
	return coreVersion
}
