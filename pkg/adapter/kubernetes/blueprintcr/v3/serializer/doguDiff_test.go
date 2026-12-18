package serializer

import (
	"testing"

	crd "github.com/cloudogu/k8s-blueprint-lib/v3/api/v3"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain/ecosystem"
	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/assert"
	"k8s.io/utils/ptr"
)

func Test_convertToDoguDiffStateDTO(t *testing.T) {
	t.Run("should convert resource config", func(t *testing.T) {
		// given
		storageClassName := "example-storage-class"
		domainDiffState := domain.DoguDiffState{
			MinVolumeSize:    &volumeSize,
			StorageClassName: &storageClassName,
		}
		// when
		result := convertToDoguDiffStateDTO(domainDiffState)
		// then
		want := crd.DoguDiffState{
			ResourceConfig: &crd.ResourceConfig{
				MinVolumeSize:    &volumeSizeString,
				StorageClassName: &storageClassName,
			},
		}

		assert.NotNil(t, result.ResourceConfig)
		assert.Empty(t, cmp.Diff(want, result))
	})

	t.Run("should convert dogu api version but not the values", func(t *testing.T) {
		// given
		domainDiffState := domain.DoguDiffState{
			Namespace:    "official",
			ApiVersion:   ecosystem.DoguApiVersionV3,
			Values:       map[string]any{"replicas": float64(2)},
			MappedValues: map[string]string{"logLevel": "debug"},
		}
		// when
		result := convertToDoguDiffStateDTO(domainDiffState)
		// then
		want := crd.DoguDiffState{
			Namespace:      "official",
			DoguApiVersion: ptr.To(crd.DoguApiVersionV3),
		}
		assert.Empty(t, cmp.Diff(want, result))
	})
	t.Run("should convert v2 dogu api version", func(t *testing.T) {
		result := convertToDoguDiffStateDTO(domain.DoguDiffState{ApiVersion: ecosystem.DoguApiVersionV2})

		assert.Equal(t, ptr.To(crd.DoguApiVersionV2), result.DoguApiVersion)
	})
	t.Run("should omit dogu api version of absent state without api version", func(t *testing.T) {
		result := convertToDoguDiffStateDTO(domain.DoguDiffState{Absent: true})

		assert.Nil(t, result.DoguApiVersion)
	})
}
