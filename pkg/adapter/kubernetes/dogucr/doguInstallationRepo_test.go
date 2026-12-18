package dogucr

import (
	"context"
	"errors"
	"testing"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domainservice"
	"github.com/cloudogu/k8s-dogu-lib/v3/api/v3beta1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
)

var version3214 = ecosystem.MustParseDoguVersion("3.2.1-4", ecosystem.DoguApiVersionV2)
var version1231 = ecosystem.MustParseDoguVersion("1.2.3-1", ecosystem.DoguApiVersionV2)
var version3213 = ecosystem.MustParseDoguVersion("3.2.1-3", ecosystem.DoguApiVersionV2)
var v3Version100 = ecosystem.MustParseDoguVersion("1.0.0+build.1", ecosystem.DoguApiVersionV3)

var crResourceVersion = "abc"
var persistenceContext = map[string]interface{}{
	doguInstallationRepoContextKey: doguInstallationRepoContext{resourceVersion: crResourceVersion},
}

var testCtx = context.Background()

func Test_doguInstallationRepo_GetByName(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		repo := NewDoguInstallationRepo(doguClientMock)

		// when
		doguClientMock.EXPECT().Get(testCtx, "postgresql", metav1.GetOptions{}).Return(
			&v3beta1.Dogu{
				TypeMeta: metav1.TypeMeta{},
				ObjectMeta: metav1.ObjectMeta{
					Name:            "postgresql",
					ResourceVersion: crResourceVersion,
				},
				Spec: v3beta1.DoguSpec{
					Name:          "postgresql",
					DoguNamespace: "official",
					Version:       version3214.String(),
					Resources:     v3beta1.DoguResources{},
					UpgradeConfig: v3beta1.UpgradeConfig{
						AllowNamespaceSwitch: false,
					},
				},
				Status: v3beta1.DoguStatus{
					Status: "installed",
					Health: v3beta1.AvailableHealthStatus,
				},
			}, nil)
		quantity2 := resource.MustParse("2Gi")
		dogu, err := repo.GetByName(testCtx, "postgresql")

		// then
		require.NoError(t, err)
		assert.Equal(t, &ecosystem.DoguInstallation{
			Name:               postgresDoguName,
			Version:            version3214,
			ApiVersion:         ecosystem.DoguApiVersionV2,
			Status:             "installed",
			Health:             ecosystem.AvailableHealthStatus,
			UpgradeConfig:      ecosystem.UpgradeConfig{},
			PersistenceContext: persistenceContext,
			MinVolumeSize:      &quantity2,
		}, dogu)
	})

	t.Run("not found error", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		repo := NewDoguInstallationRepo(doguClientMock)
		// when
		doguClientMock.EXPECT().Get(testCtx, "postgresql", metav1.GetOptions{}).Return(
			nil,
			k8sErrors.NewNotFound(schema.GroupResource{}, "postgresql"),
		)

		_, err := repo.GetByName(testCtx, "postgresql")

		// then
		require.Error(t, err)
		var expectedError *domainservice.NotFoundError
		assert.ErrorAs(t, err, &expectedError)
	})

	t.Run("internal error", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		repo := NewDoguInstallationRepo(doguClientMock)
		// when
		doguClientMock.EXPECT().Get(testCtx, "postgresql", metav1.GetOptions{}).Return(
			nil,
			k8sErrors.NewInternalError(errors.New("test-error")),
		)

		_, err := repo.GetByName(testCtx, "postgresql")

		// then
		require.Error(t, err)
		var expectedError *domainservice.InternalError
		assert.ErrorAs(t, err, &expectedError)
	})
}

func Test_doguInstallationRepo_GetAll(t *testing.T) {
	t.Run("should fail to list dogus", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		doguClientMock.EXPECT().List(testCtx, metav1.ListOptions{}).Return(nil, assert.AnError)

		sut := &doguInstallationRepo{doguClient: doguClientMock}

		// when
		_, err := sut.GetAll(testCtx)

		// then
		require.Error(t, err)
		assert.ErrorIs(t, err, assert.AnError)
		expectedError := &domainservice.InternalError{}
		assert.ErrorAs(t, err, &expectedError)
		assert.ErrorContains(t, err, "error while listing dogu CRs")
	})
	t.Run("should fail for multiple dogus", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		doguList := &v3beta1.DoguList{Items: []v3beta1.Dogu{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name: "postgresql",
				},
				Spec: v3beta1.DoguSpec{
					Name:          "postgresql",
					DoguNamespace: "official",
					Version:       "invalid",
				},
			},
			{
				ObjectMeta: metav1.ObjectMeta{
					Name: "ldap",
				},
				Spec: v3beta1.DoguSpec{
					Name:          "ldap",
					DoguNamespace: "official",
					Version:       "invalid",
				},
			},
		}}
		doguClientMock.EXPECT().List(testCtx, metav1.ListOptions{}).Return(doguList, nil)

		sut := &doguInstallationRepo{doguClient: doguClientMock}

		// when
		_, err := sut.GetAll(testCtx)

		// then
		require.Error(t, err)
		expectedError := &domainservice.InternalError{}
		assert.ErrorAs(t, err, &expectedError)
		assert.ErrorContains(t, err, "failed to parse some dogu CRs")
	})
	t.Run("should succeed for multiple dogus", func(t *testing.T) {
		// given
		volumeQuantity2 := resource.MustParse("2Gi")
		volumeQuantity3 := resource.MustParse("3Gi")
		doguClientMock := NewMockDoguInterface(t)
		doguList := &v3beta1.DoguList{Items: []v3beta1.Dogu{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name: "postgresql",
				},
				Spec: v3beta1.DoguSpec{
					Name:          "postgresql",
					DoguNamespace: "official",
					Version:       "1.2.3-1",
				},
			},
			{
				ObjectMeta: metav1.ObjectMeta{
					Name: "ldap",
				},
				Spec: v3beta1.DoguSpec{
					Name:          "ldap",
					DoguNamespace: "official",
					Version:       "3.2.1-3",
					Resources: v3beta1.DoguResources{
						MinDataVolumeSize: volumeQuantity3,
					},
				},
			},
		}}
		doguClientMock.EXPECT().List(testCtx, metav1.ListOptions{}).Return(doguList, nil)

		sut := &doguInstallationRepo{doguClient: doguClientMock}

		// when
		actual, err := sut.GetAll(testCtx)

		// then
		require.NoError(t, err)
		expectedDoguInstallations := map[cescommons.SimpleName]*ecosystem.DoguInstallation{
			"postgresql": {
				Name:               postgresDoguName,
				Version:            version1231,
				ApiVersion:         ecosystem.DoguApiVersionV2,
				MinVolumeSize:      &volumeQuantity2,
				PersistenceContext: map[string]interface{}{"doguInstallationRepoContext": doguInstallationRepoContext{resourceVersion: ""}},
			},
			"ldap": {
				Name:               ldapDoguName,
				Version:            version3213,
				ApiVersion:         ecosystem.DoguApiVersionV2,
				MinVolumeSize:      &volumeQuantity3,
				PersistenceContext: map[string]interface{}{"doguInstallationRepoContext": doguInstallationRepoContext{resourceVersion: ""}},
			},
		}
		//assert.Equal(t, expectedDoguInstallations, actual)
		assert.Equal(t, expectedDoguInstallations["postgresql"], actual["postgresql"])
		assert.Equal(t, expectedDoguInstallations["ldap"], actual["ldap"])
	})
	t.Run("should succeed for mixed v2 and v3 dogus", func(t *testing.T) {
		// given
		volumeQuantity2 := resource.MustParse("2Gi")
		doguClientMock := NewMockDoguInterface(t)
		doguList := &v3beta1.DoguList{Items: []v3beta1.Dogu{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name: "postgresql",
				},
				Spec: v3beta1.DoguSpec{
					Name:           "postgresql",
					DoguNamespace:  "official",
					Version:        "1.2.3-1",
					DoguApiVersion: v3beta1.DoguApiVersionV2,
				},
				Status: v3beta1.DoguStatus{Health: v3beta1.AvailableHealthStatus},
			},
			{
				ObjectMeta: metav1.ObjectMeta{
					Name: "ldap",
				},
				Spec: v3beta1.DoguSpec{
					// a semver dev version, which is invalid for v2 dogus, and no minDataVolumeSize
					Name:           "ldap",
					DoguNamespace:  "official",
					Version:        "0.0.1-dev.3",
					DoguApiVersion: v3beta1.DoguApiVersionV3,
					MappedValues:   map[string]string{"logLevel": "debug"},
				},
				Status: v3beta1.DoguStatus{Conditions: healthyCondition(metav1.ConditionFalse)},
			},
		}}
		doguClientMock.EXPECT().List(testCtx, metav1.ListOptions{}).Return(doguList, nil)

		sut := &doguInstallationRepo{doguClient: doguClientMock}

		// when
		actual, err := sut.GetAll(testCtx)

		// then
		require.NoError(t, err)
		require.Len(t, actual, 2)
		assert.Equal(t, &ecosystem.DoguInstallation{
			Name:               postgresDoguName,
			Version:            version1231,
			ApiVersion:         ecosystem.DoguApiVersionV2,
			Health:             ecosystem.AvailableHealthStatus,
			MinVolumeSize:      &volumeQuantity2,
			PersistenceContext: map[string]interface{}{"doguInstallationRepoContext": doguInstallationRepoContext{resourceVersion: ""}},
		}, actual["postgresql"])
		assert.Equal(t, &ecosystem.DoguInstallation{
			Name:               ldapDoguName,
			Version:            ecosystem.MustParseDoguVersion("0.0.1-dev.3", ecosystem.DoguApiVersionV3),
			ApiVersion:         ecosystem.DoguApiVersionV3,
			Health:             ecosystem.UnavailableHealthStatus,
			MappedValues:       map[string]string{"logLevel": "debug"},
			PersistenceContext: map[string]interface{}{"doguInstallationRepoContext": doguInstallationRepoContext{resourceVersion: ""}},
		}, actual["ldap"])
		assert.False(t, actual["postgresql"].IsV3())
		assert.True(t, actual["ldap"].IsV3())
	})

	t.Run("should fail for v3 dogu with invalid version", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		doguList := &v3beta1.DoguList{Items: []v3beta1.Dogu{
			{
				ObjectMeta: metav1.ObjectMeta{Name: "ldap"},
				Spec: v3beta1.DoguSpec{
					Name:           "ldap",
					DoguNamespace:  "official",
					Version:        "invalid",
					DoguApiVersion: v3beta1.DoguApiVersionV3,
				},
			},
		}}
		doguClientMock.EXPECT().List(testCtx, metav1.ListOptions{}).Return(doguList, nil)

		sut := &doguInstallationRepo{doguClient: doguClientMock}

		// when
		_, err := sut.GetAll(testCtx)

		// then
		require.Error(t, err)
		assert.ErrorContains(t, err, "failed to parse some dogu CRs")
		assert.ErrorContains(t, err, "could not parse v3 dogu version \"invalid\"")
	})
}

func Test_doguInstallationRepo_Delete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		repo := &doguInstallationRepo{doguClient: doguClientMock}

		doguClientMock.EXPECT().Delete(testCtx, "postgresql", metav1.DeleteOptions{}).Return(nil)

		// when
		err := repo.Delete(testCtx, "postgresql")

		// then
		require.NoError(t, err)
	})

	t.Run("should return internal error on delete error", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		repo := &doguInstallationRepo{doguClient: doguClientMock}

		doguClientMock.EXPECT().Delete(testCtx, "postgresql", metav1.DeleteOptions{}).Return(assert.AnError)

		// when
		err := repo.Delete(testCtx, "postgresql")

		// then
		require.Error(t, err)
		var internalErr *domainservice.InternalError
		assert.ErrorAs(t, err, &internalErr)
		assert.ErrorContains(t, err, "cannot delete dogu CR for dogu \"postgresql\"")
	})
}

func Test_doguInstallationRepo_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		repo := &doguInstallationRepo{doguClient: doguClientMock}

		expectedDoguCr := &v3beta1.Dogu{
			ObjectMeta: metav1.ObjectMeta{
				Name: string(postgresDoguName.SimpleName),
				Labels: map[string]string{
					"app":                          "ces",
					"k8s.cloudogu.com/app":         "ces",
					"dogu.name":                    string(postgresDoguName.SimpleName),
					"k8s.cloudogu.com/dogu.name":   string(postgresDoguName.SimpleName),
					"app.kubernetes.io/name":       string(postgresDoguName.SimpleName),
					"app.kubernetes.io/version":    version3214.String(),
					"app.kubernetes.io/part-of":    "ces",
					"app.kubernetes.io/managed-by": "k8s-blueprint-operator",
				},
			},
			Spec: v3beta1.DoguSpec{
				Name:           string(postgresDoguName.SimpleName),
				DoguNamespace:  string(postgresDoguName.Namespace),
				Version:        version3214.String(),
				DoguApiVersion: v3beta1.DoguApiVersionV2,
			},
		}
		doguClientMock.EXPECT().Create(testCtx, expectedDoguCr, metav1.CreateOptions{}).Return(nil, nil)
		dogu := &ecosystem.DoguInstallation{
			Name:       postgresDoguName,
			Version:    version3214,
			ApiVersion: ecosystem.DoguApiVersionV2,
		}

		// when
		err := repo.Create(testCtx, dogu)

		// then
		require.NoError(t, err)
	})

	t.Run("success for v3 dogu", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		repo := &doguInstallationRepo{doguClient: doguClientMock}

		var actualCR *v3beta1.Dogu
		doguClientMock.EXPECT().Create(testCtx, mock.Anything, metav1.CreateOptions{}).
			Run(func(_ context.Context, dogu *v3beta1.Dogu, _ metav1.CreateOptions) { actualCR = dogu }).
			Return(nil, nil)
		dogu := ecosystem.InstallV3Dogu(
			postgresDoguName,
			&v3Version100,
			map[string]any{"replicas": 2},
			map[string]string{"logLevel": "debug"},
		)

		// when
		err := repo.Create(testCtx, dogu)

		// then
		require.NoError(t, err)
		assert.Equal(t, v3beta1.DoguSpec{
			Name:           "postgresql",
			DoguNamespace:  "official",
			Version:        "1.0.0+build.1",
			DoguApiVersion: v3beta1.DoguApiVersionV3,
			Values:         apiextensionsv1.JSON{Raw: []byte(`{"replicas":2}`)},
			MappedValues:   map[string]string{"logLevel": "debug"},
		}, actualCR.Spec)
	})

	t.Run("should return internal error if values of v3 dogu cannot be marshalled", func(t *testing.T) {
		// given
		repo := &doguInstallationRepo{doguClient: NewMockDoguInterface(t)}
		dogu := ecosystem.InstallV3Dogu(postgresDoguName, &v3Version100, map[string]any{"invalid": make(chan int)}, nil)

		// when
		err := repo.Create(testCtx, dogu)

		// then
		require.Error(t, err)
		var internalErr *domainservice.InternalError
		assert.ErrorAs(t, err, &internalErr)
		assert.ErrorContains(t, err, "cannot create dogu CR for dogu \"official/postgresql\"")
		assert.ErrorContains(t, err, "cannot marshal values of v3 dogu")
	})

	t.Run("should return internal error on create error", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		repo := &doguInstallationRepo{doguClient: doguClientMock}

		doguClientMock.EXPECT().Create(testCtx, mock.Anything, metav1.CreateOptions{}).Return(nil, assert.AnError)

		dogu := &ecosystem.DoguInstallation{
			Name: postgresDoguName,
		}

		// when
		err := repo.Create(testCtx, dogu)

		// then
		require.Error(t, err)
		var internalErr *domainservice.InternalError
		assert.ErrorAs(t, err, &internalErr)
		assert.ErrorContains(t, err, "cannot create dogu CR for dogu \"official/postgresql\"")
	})
}

func Test_doguInstallationRepo_Update(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		repo := &doguInstallationRepo{doguClient: doguClientMock}

		expectedDoguPatch := "{\"spec\":{" +
			"\"name\":\"postgresql\"," +
			"\"doguNamespace\":\"official\"," +
			"\"version\":\"3.2.1-4\"," +
			"\"resources\":{" +
			"\"dataVolumeSize\":\"\"," +
			"\"minDataVolumeSize\":\"0\"," +
			"\"storageClassName\":null}," +
			"\"supportMode\":false," +
			"\"pauseReconciliation\":false," +
			"\"upgradeConfig\":{\"allowNamespaceSwitch\":false,\"forceUpgrade\":false}," +
			"\"additionalMounts\":null}" +
			"}"
		doguClientMock.EXPECT().Patch(testCtx, "postgresql", types.MergePatchType, []byte(expectedDoguPatch), metav1.PatchOptions{}).Return(nil, nil)
		dogu := &ecosystem.DoguInstallation{
			Name:       postgresDoguName,
			Version:    version3214,
			ApiVersion: ecosystem.DoguApiVersionV2,
		}

		// when
		err := repo.Update(testCtx, dogu)

		// then
		require.NoError(t, err)
	})

	t.Run("success for v3 dogu with json patch", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		repo := &doguInstallationRepo{doguClient: doguClientMock}

		expectedDoguPatch := `[` +
			`{"op":"add","path":"/spec/doguApiVersion","value":"v3"},` +
			`{"op":"add","path":"/spec/doguNamespace","value":"official"},` +
			`{"op":"add","path":"/spec/version","value":"1.0.0+build.1"},` +
			`{"op":"add","path":"/spec/values","value":{"nested":{"key":"value"},"replicas":2}},` +
			`{"op":"add","path":"/spec/mappedValues","value":{"logLevel":"debug"}},` +
			`{"op":"add","path":"/spec/pauseReconciliation","value":true}` +
			`]`
		doguClientMock.EXPECT().Patch(testCtx, "postgresql", types.JSONPatchType, []byte(expectedDoguPatch), metav1.PatchOptions{}).Return(nil, nil)
		dogu := &ecosystem.DoguInstallation{
			Name:                postgresDoguName,
			Version:             v3Version100,
			ApiVersion:          ecosystem.DoguApiVersionV3,
			Values:              map[string]any{"replicas": 2, "nested": map[string]any{"key": "value"}},
			MappedValues:        map[string]string{"logLevel": "debug"},
			PauseReconciliation: true,
			// v2 fields are not patched for v3 dogus
			MinVolumeSize: &defaultVolSize,
		}

		// when
		err := repo.Update(testCtx, dogu)

		// then
		require.NoError(t, err)
	})

	t.Run("should switch dogu namespace of v3 dogu", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		repo := &doguInstallationRepo{doguClient: doguClientMock}

		expectedDoguPatch := `[` +
			`{"op":"add","path":"/spec/doguApiVersion","value":"v3"},` +
			`{"op":"add","path":"/spec/doguNamespace","value":"premium"},` +
			`{"op":"add","path":"/spec/version","value":"1.0.0+build.1"},` +
			`{"op":"add","path":"/spec/values","value":{}},` +
			`{"op":"add","path":"/spec/mappedValues","value":{}},` +
			`{"op":"add","path":"/spec/pauseReconciliation","value":false}` +
			`]`
		doguClientMock.EXPECT().Patch(testCtx, "postgresql", types.JSONPatchType, []byte(expectedDoguPatch), metav1.PatchOptions{}).Return(nil, nil)
		dogu := &ecosystem.DoguInstallation{
			Name:       postgresDoguName,
			Version:    v3Version100,
			ApiVersion: ecosystem.DoguApiVersionV3,
		}
		err := dogu.SwitchNamespace("premium", true)
		require.NoError(t, err)

		// when
		err = repo.Update(testCtx, dogu)

		// then
		require.NoError(t, err)
	})

	t.Run("should clear values and mapped values of v3 dogu with empty objects", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		repo := &doguInstallationRepo{doguClient: doguClientMock}

		expectedDoguPatch := `[` +
			`{"op":"add","path":"/spec/doguApiVersion","value":"v3"},` +
			`{"op":"add","path":"/spec/doguNamespace","value":"official"},` +
			`{"op":"add","path":"/spec/version","value":"1.0.0+build.1"},` +
			`{"op":"add","path":"/spec/values","value":{}},` +
			`{"op":"add","path":"/spec/mappedValues","value":{}},` +
			`{"op":"add","path":"/spec/pauseReconciliation","value":false}` +
			`]`
		doguClientMock.EXPECT().Patch(testCtx, "postgresql", types.JSONPatchType, []byte(expectedDoguPatch), metav1.PatchOptions{}).Return(nil, nil)
		dogu := &ecosystem.DoguInstallation{
			Name:         postgresDoguName,
			Version:      v3Version100,
			ApiVersion:   ecosystem.DoguApiVersionV3,
			Values:       map[string]any{},
			MappedValues: nil,
		}

		// when
		err := repo.Update(testCtx, dogu)

		// then
		require.NoError(t, err)
	})

	t.Run("should return internal error if json patch for v3 dogu cannot be marshalled", func(t *testing.T) {
		// given
		repo := &doguInstallationRepo{doguClient: NewMockDoguInterface(t)}
		dogu := &ecosystem.DoguInstallation{
			Name:       postgresDoguName,
			Version:    v3Version100,
			ApiVersion: ecosystem.DoguApiVersionV3,
			Values:     map[string]any{"invalid": make(chan int)},
		}

		// when
		err := repo.Update(testCtx, dogu)

		// then
		require.Error(t, err)
		var internalErr *domainservice.InternalError
		assert.ErrorAs(t, err, &internalErr)
		assert.ErrorContains(t, err, "cannot create patch for dogu CR for dogu \"official/postgresql\"")
		assert.ErrorContains(t, err, "cannot marshal json patch for v3 dogu")
	})

	t.Run("should return internal error on patch error for v3 dogu", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		repo := &doguInstallationRepo{doguClient: doguClientMock}

		doguClientMock.EXPECT().Patch(testCtx, "postgresql", types.JSONPatchType, mock.Anything, metav1.PatchOptions{}).Return(nil, assert.AnError)

		dogu := &ecosystem.DoguInstallation{
			Name:       postgresDoguName,
			Version:    v3Version100,
			ApiVersion: ecosystem.DoguApiVersionV3,
		}

		// when
		err := repo.Update(testCtx, dogu)

		// then
		require.Error(t, err)
		var internalErr *domainservice.InternalError
		assert.ErrorAs(t, err, &internalErr)
		assert.ErrorContains(t, err, "cannot patch dogu CR for dogu \"official/postgresql\"")
	})

	t.Run("should return internal error on create error", func(t *testing.T) {
		// given
		doguClientMock := NewMockDoguInterface(t)
		repo := &doguInstallationRepo{doguClient: doguClientMock}

		doguClientMock.EXPECT().Patch(testCtx, "postgresql", mock.Anything, mock.Anything, metav1.PatchOptions{}).Return(nil, assert.AnError)

		dogu := &ecosystem.DoguInstallation{
			Name: postgresDoguName,
		}

		// when
		err := repo.Update(testCtx, dogu)

		// then
		require.Error(t, err)
		var internalErr *domainservice.InternalError
		assert.ErrorAs(t, err, &internalErr)
		assert.ErrorContains(t, err, "cannot patch dogu CR for dogu \"official/postgresql\"")
	})
}
