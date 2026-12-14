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
	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
)

var version3214 = ecosystem.MustParseDoguVersion("3.2.1-4", ecosystem.DoguApiVersionV2)
var version1231 = ecosystem.MustParseDoguVersion("1.2.3-1", ecosystem.DoguApiVersionV2)
var version3213 = ecosystem.MustParseDoguVersion("3.2.1-3", ecosystem.DoguApiVersionV2)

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
				MinVolumeSize:      &volumeQuantity2,
				PersistenceContext: map[string]interface{}{"doguInstallationRepoContext": doguInstallationRepoContext{resourceVersion: ""}},
			},
			"ldap": {
				Name:               ldapDoguName,
				Version:            version3213,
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
					// a version which is invalid for v2 dogus and no minDataVolumeSize
					Name:           "ldap",
					DoguNamespace:  "official",
					Version:        "invalid",
					DoguApiVersion: v3beta1.DoguApiVersionV3,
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
			Health:             ecosystem.AvailableHealthStatus,
			MinVolumeSize:      &volumeQuantity2,
			PersistenceContext: map[string]interface{}{"doguInstallationRepoContext": doguInstallationRepoContext{resourceVersion: ""}},
		}, actual["postgresql"])
		assert.Equal(t, &ecosystem.DoguInstallation{
			Name:   ldapDoguName,
			IsV3:   true,
			Health: ecosystem.UnavailableHealthStatus,
		}, actual["ldap"])
		assert.False(t, actual["postgresql"].IsV3)
		assert.True(t, actual["ldap"].IsV3)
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
			Name:    postgresDoguName,
			Version: version3214,
		}

		// when
		err := repo.Create(testCtx, dogu)

		// then
		require.NoError(t, err)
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
			Name:    postgresDoguName,
			Version: version3214,
		}

		// when
		err := repo.Update(testCtx, dogu)

		// then
		require.NoError(t, err)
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
