package restorecr

import (
	"context"
	"testing"

	restorev1 "github.com/cloudogu/k8s-backup-lib/api/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	k8serrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var testCtx = context.Background()

func TestNewRestoreRepo(t *testing.T) {
	t.Run("should create new RestoreRepo", func(t *testing.T) {
		mRestoreClient := NewMockRestoreInterface(t)

		repo := NewRestoreRepo(mRestoreClient)

		assert.NotNil(t, repo)
		assert.Equal(t, mRestoreClient, repo.(*restoreRepo).restoreClient)
	})
}

func Test_restoreRepo_IsRestoreInProgress(t *testing.T) {
	t.Run("should return true if a restore is in progress", func(t *testing.T) {
		mRestoreClient := NewMockRestoreInterface(t)
		mRestoreClient.EXPECT().List(testCtx, metav1.ListOptions{}).Return(&restorev1.RestoreList{
			Items: []restorev1.Restore{
				{ObjectMeta: metav1.ObjectMeta{Name: "restore-1"}, Status: restorev1.RestoreStatus{Status: restorev1.RestoreStatusNew}},        //nolint:staticcheck // legacy restore status compatibility
				{ObjectMeta: metav1.ObjectMeta{Name: "restore-2"}, Status: restorev1.RestoreStatus{Status: restorev1.RestoreStatusCompleted}},  //nolint:staticcheck // legacy restore status compatibility
				{ObjectMeta: metav1.ObjectMeta{Name: "restore-3"}, Status: restorev1.RestoreStatus{Status: restorev1.RestoreStatusDeleting}},   //nolint:staticcheck // legacy restore status compatibility
				{ObjectMeta: metav1.ObjectMeta{Name: "restore-4"}, Status: restorev1.RestoreStatus{Status: restorev1.RestoreStatusFailed}},     //nolint:staticcheck // legacy restore status compatibility
				{ObjectMeta: metav1.ObjectMeta{Name: "restore-5"}, Status: restorev1.RestoreStatus{Status: restorev1.RestoreStatusInProgress}}, //nolint:staticcheck // legacy restore status compatibility
			},
		}, nil)

		repo := &restoreRepo{restoreClient: mRestoreClient}

		result, err := repo.IsRestoreInProgress(testCtx)

		require.NoError(t, err)
		assert.True(t, result)
	})

	t.Run("should return false if no restore is in progress", func(t *testing.T) {
		mRestoreClient := NewMockRestoreInterface(t)
		mRestoreClient.EXPECT().List(testCtx, metav1.ListOptions{}).Return(&restorev1.RestoreList{
			Items: []restorev1.Restore{
				{ObjectMeta: metav1.ObjectMeta{Name: "restore-1"}, Status: restorev1.RestoreStatus{Status: restorev1.RestoreStatusNew}},       //nolint:staticcheck // legacy restore status compatibility
				{ObjectMeta: metav1.ObjectMeta{Name: "restore-2"}, Status: restorev1.RestoreStatus{Status: restorev1.RestoreStatusCompleted}}, //nolint:staticcheck // legacy restore status compatibility
				{ObjectMeta: metav1.ObjectMeta{Name: "restore-3"}, Status: restorev1.RestoreStatus{Status: restorev1.RestoreStatusDeleting}},  //nolint:staticcheck // legacy restore status compatibility
				{ObjectMeta: metav1.ObjectMeta{Name: "restore-4"}, Status: restorev1.RestoreStatus{Status: restorev1.RestoreStatusFailed}},    //nolint:staticcheck // legacy restore status compatibility
				{ObjectMeta: metav1.ObjectMeta{Name: "restore-5"}, Status: restorev1.RestoreStatus{Status: restorev1.RestoreStatusCompleted}}, //nolint:staticcheck // legacy restore status compatibility
			},
		}, nil)

		repo := &restoreRepo{restoreClient: mRestoreClient}

		result, err := repo.IsRestoreInProgress(testCtx)

		require.NoError(t, err)
		assert.False(t, result)
	})

	t.Run("should return false if no restore exists", func(t *testing.T) {
		mRestoreClient := NewMockRestoreInterface(t)
		mRestoreClient.EXPECT().List(testCtx, metav1.ListOptions{}).Return(&restorev1.RestoreList{
			Items: []restorev1.Restore{},
		}, nil)

		repo := &restoreRepo{restoreClient: mRestoreClient}

		result, err := repo.IsRestoreInProgress(testCtx)

		require.NoError(t, err)
		assert.False(t, result)
	})

	t.Run("should fail if there is an error listing restores", func(t *testing.T) {
		mRestoreClient := NewMockRestoreInterface(t)
		mRestoreClient.EXPECT().List(testCtx, metav1.ListOptions{}).Return(nil, assert.AnError)

		repo := &restoreRepo{restoreClient: mRestoreClient}

		_, err := repo.IsRestoreInProgress(testCtx)

		require.Error(t, err)
		assert.ErrorIs(t, err, assert.AnError)
		assert.ErrorContains(t, err, "error while listing restore CRs")
	})

	t.Run("should not fail if no restores could be found", func(t *testing.T) {
		mRestoreClient := NewMockRestoreInterface(t)
		mRestoreClient.EXPECT().List(testCtx, metav1.ListOptions{}).Return(nil, k8serrors.NewNotFound(schema.GroupResource{}, "restores not found"))

		repo := &restoreRepo{restoreClient: mRestoreClient}

		result, err := repo.IsRestoreInProgress(testCtx)

		require.NoError(t, err)
		assert.False(t, result)
	})
}

func Test_isInProgress(t *testing.T) {
	succeeded := func(status metav1.ConditionStatus) []metav1.Condition {
		return []metav1.Condition{{Type: restorev1.ConditionSucceeded, Status: status}}
	}

	tests := []struct {
		name    string
		restore restorev1.Restore
		want    bool
	}{
		{
			name:    "in progress if Succeeded is Unknown",
			restore: restorev1.Restore{Status: restorev1.RestoreStatus{Conditions: succeeded(metav1.ConditionUnknown)}},
			want:    true,
		},
		{
			name:    "not in progress if Succeeded is True",
			restore: restorev1.Restore{Status: restorev1.RestoreStatus{Conditions: succeeded(metav1.ConditionTrue)}},
			want:    false,
		},
		{
			name:    "not in progress if Succeeded is False",
			restore: restorev1.Restore{Status: restorev1.RestoreStatus{Conditions: succeeded(metav1.ConditionFalse)}},
			want:    false,
		},
		{
			name: "condition wins over deprecated status",
			restore: restorev1.Restore{Status: restorev1.RestoreStatus{
				Status:     restorev1.RestoreStatusInProgress, //nolint:staticcheck // legacy restore status compatibility
				Conditions: succeeded(metav1.ConditionTrue),
			}},
			want: false,
		},
		{
			name: "use deprecated status without Succeeded condition",
			restore: restorev1.Restore{Status: restorev1.RestoreStatus{
				Status:     restorev1.RestoreStatusInProgress, //nolint:staticcheck // legacy restore status compatibility
				Conditions: []metav1.Condition{{Type: restorev1.ConditionPrepared, Status: metav1.ConditionTrue}},
			}},
			want: true,
		},
		{
			name:    "not in progress without status and conditions",
			restore: restorev1.Restore{},
			want:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, isInProgress(tt.restore))
		})
	}
}
