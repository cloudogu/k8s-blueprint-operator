package v3

import (
	"context"
	"errors"
	"fmt"

	bpv3 "github.com/cloudogu/k8s-blueprint-lib/v3/api/v3"
	serializerv2 "github.com/cloudogu/k8s-blueprint-operator/v2/pkg/adapter/kubernetes/blueprintcr/v3/serializer"
	corev1 "k8s.io/api/core/v1"
	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/log"

	bpv3client "github.com/cloudogu/k8s-blueprint-lib/v3/client"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domain"
	"github.com/cloudogu/k8s-blueprint-operator/v2/pkg/domainservice"
)

const blueprintSpecRepoContextKey = "blueprintSpecRepoContext"

const (
	// eventActionLoadBlueprint is the action of events, which occur while loading the blueprint CR.
	eventActionLoadBlueprint = "LoadBlueprint"
	// eventActionReconcileBlueprint is the action of events, which occur while reconciling the blueprint.
	eventActionReconcileBlueprint = "ReconcileBlueprint"
)

type blueprintSpecRepoContext struct {
	resourceVersion string
}

type blueprintSpecRepo struct {
	blueprintClient     blueprintInterface
	blueprintMaskClient blueprintMaskInterface
	eventRecorder       eventRecorder
}

// NewBlueprintSpecRepository returns a new BlueprintSpecRepository to interact on BlueprintSpecs.
func NewBlueprintSpecRepository(
	blueprintClient bpv3client.BlueprintInterface,
	blueprintMaskClient bpv3client.BlueprintMaskInterface,
	eventRecorder eventRecorder,
) domainservice.BlueprintSpecRepository {
	return &blueprintSpecRepo{
		blueprintClient:     blueprintClient,
		blueprintMaskClient: blueprintMaskClient,
		eventRecorder:       eventRecorder,
	}
}

// GetById returns a Blueprint identified by its ID.
func (repo *blueprintSpecRepo) GetById(ctx context.Context, blueprintId string) (*domain.BlueprintSpec, error) {
	blueprintCR, err := repo.blueprintClient.Get(ctx, blueprintId, metav1.GetOptions{})
	if err != nil {
		if k8sErrors.IsNotFound(err) {
			return nil, &domainservice.NotFoundError{
				WrappedError: err,
				Message:      fmt.Sprintf("cannot load blueprint CR %q as it does not exist", blueprintId),
				DoNotRetry:   true,
			}
		}
		return nil, &domainservice.InternalError{
			WrappedError: err,
			Message:      fmt.Sprintf("error while loading blueprint CR %q", blueprintId),
		}
	}

	effectiveBlueprint, err := serializerv2.ConvertBlueprintStatus(blueprintCR)
	if err != nil {
		return nil, err
	}

	var conditions []domain.Condition
	if blueprintCR.Status != nil && blueprintCR.Status.Conditions != nil {
		conditions = blueprintCR.Status.Conditions
	}

	blueprintSpec := &domain.BlueprintSpec{
		Id:                 blueprintId,
		DisplayName:        blueprintCR.Spec.DisplayName,
		EffectiveBlueprint: effectiveBlueprint,
		Conditions:         conditions,
		Config: domain.BlueprintConfiguration{
			IgnoreDoguHealth:         ptr.Deref(blueprintCR.Spec.IgnoreDoguHealth, false),
			AllowDoguNamespaceSwitch: ptr.Deref(blueprintCR.Spec.AllowDoguNamespaceSwitch, false),
			Stopped:                  ptr.Deref(blueprintCR.Spec.Stopped, false),
		},
	}

	// mask could be nil, if there is non declared
	maskManifest, err := repo.getMaskManifest(ctx, blueprintId, blueprintCR)
	if err != nil {
		return nil, err
	}

	err = serializerv2.SerializeBlueprintAndMask(blueprintSpec, blueprintCR.Spec.Blueprint, maskManifest)
	if err != nil {
		invalidErrorEvent := domain.BlueprintSpecInvalidEvent{ValidationError: err}
		repo.recordEvent(blueprintCR, corev1.EventTypeWarning, eventActionLoadBlueprint, invalidErrorEvent)
		return nil, fmt.Errorf("could not deserialize blueprint CR %q: %w", blueprintId, err)
	}

	setPersistenceContext(blueprintCR, blueprintSpec)
	return blueprintSpec, nil
}

func (repo *blueprintSpecRepo) getMaskManifest(ctx context.Context, blueprintId string, blueprintCR *bpv3.Blueprint) (*bpv3.BlueprintMaskManifest, error) {
	if blueprintCR.Spec.MaskSource == nil {
		return nil, nil
	}

	if blueprintCR.Spec.MaskSource.Manifest != nil && blueprintCR.Spec.MaskSource.CrRef != nil {
		err := &domain.InvalidBlueprintError{Message: "blueprint mask and mask ref cannot be set at the same time"}
		invalidErrorEvent := domain.BlueprintSpecInvalidEvent{ValidationError: err}
		repo.recordEvent(blueprintCR, corev1.EventTypeWarning, eventActionLoadBlueprint, invalidErrorEvent)
		return nil, fmt.Errorf("could not deserialize blueprint CR %q: %w", blueprintId, err)
	}

	var maskManifest = blueprintCR.Spec.MaskSource.Manifest
	if blueprintCR.Spec.MaskSource.CrRef != nil {
		blueprintMask, maskErr := repo.blueprintMaskClient.Get(ctx, blueprintCR.Spec.MaskSource.CrRef.Name, metav1.GetOptions{})
		if maskErr != nil {
			return nil, &domainservice.NotFoundError{
				WrappedError: maskErr,
				Message:      fmt.Sprintf("could not get blueprint mask from ref %q in blueprint %q", blueprintCR.Spec.MaskSource.CrRef.Name, blueprintId),
				DoNotRetry:   false,
			}
		}

		maskManifest = &blueprintMask.Spec.BlueprintMaskManifest
	}
	return maskManifest, nil
}

func (repo *blueprintSpecRepo) Count(ctx context.Context, limit int) (int, error) {
	limit64 := int64(limit)

	list, err := repo.blueprintClient.List(ctx, metav1.ListOptions{Limit: limit64})
	if err != nil {
		return 0, &domainservice.InternalError{
			WrappedError: err,
			Message:      "error while listing blueprint resources",
		}
	}

	if list == nil {
		return 0, nil
	}

	return len(list.Items), nil
}

func (repo *blueprintSpecRepo) ListIds(ctx context.Context) ([]string, error) {
	list, err := repo.blueprintClient.List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, &domainservice.InternalError{
			WrappedError: err,
			Message:      "error while listing blueprint resources",
		}
	}

	result := make([]string, len(list.Items))
	for index, blueprint := range list.Items {
		result[index] = blueprint.Name
	}
	return result, nil
}

// Update persists changes in the blueprint to the corresponding blueprint CR.
func (repo *blueprintSpecRepo) Update(ctx context.Context, spec *domain.BlueprintSpec) error {
	logger := log.FromContext(ctx).WithName("blueprintSpecRepo.Update")

	persistenceContext, err := getPersistenceContext(ctx, spec)
	if err != nil {
		return err
	}

	effectiveBlueprint, err := serializerv2.ConvertToBlueprintDTO(spec.EffectiveBlueprint)
	if err != nil {
		return domainservice.NewInternalError(err, "cannot update blueprint CR status %q", spec.Id)
	}

	updatedBlueprint := &bpv3.Blueprint{
		ObjectMeta: metav1.ObjectMeta{
			Name:              spec.Id,
			ResourceVersion:   persistenceContext.resourceVersion,
			CreationTimestamp: metav1.Time{},
		},
		Status: &bpv3.BlueprintStatus{
			EffectiveBlueprint: &effectiveBlueprint,
			StateDiff:          serializerv2.ConvertToStateDiffDTO(spec.StateDiff),
			Conditions:         spec.Conditions,
		},
	}

	logger.V(2).Info("update blueprint CR status")

	CRAfterUpdate, err := repo.blueprintClient.UpdateStatus(ctx, updatedBlueprint, metav1.UpdateOptions{})
	if err != nil {
		if k8sErrors.IsConflict(err) {
			return domainservice.NewConflictError(err, "cannot update blueprint CR status %q as it was modified in the meantime", spec.Id)
		}
		return domainservice.NewInternalError(err, "cannot update blueprint CR status %q", spec.Id)
	}

	setPersistenceContext(CRAfterUpdate, spec)
	repo.publishEvents(CRAfterUpdate, spec.Events)
	spec.Events = []domain.Event{}

	return nil
}

func setPersistenceContext(blueprintCR *bpv3.Blueprint, spec *domain.BlueprintSpec) {
	if spec.PersistenceContext == nil {
		spec.PersistenceContext = make(map[string]interface{}, 1)
	}
	spec.PersistenceContext[blueprintSpecRepoContextKey] = blueprintSpecRepoContext{
		resourceVersion: blueprintCR.GetResourceVersion(),
	}
}

// getPersistenceContext reads the repo-specific resourceVersion from the domain.BlueprintSpec or returns an error.
func getPersistenceContext(ctx context.Context, spec *domain.BlueprintSpec) (blueprintSpecRepoContext, error) {
	logger := log.FromContext(ctx).WithName("blueprintSpecRepo.Update")
	rawField, versionExists := spec.PersistenceContext[blueprintSpecRepoContextKey]
	if versionExists {
		repoContext, isContext := rawField.(blueprintSpecRepoContext)
		if isContext {
			return repoContext, nil
		} else {
			err := fmt.Errorf("persistence context in blueprintSpec is not a 'blueprintSpecRepoContext' but '%T'", rawField)
			logger.Error(err, "does this value come from a different repository?")
			return blueprintSpecRepoContext{}, err
		}
	} else {
		err := errors.New("no blueprintSpecRepoContext was provided over the persistenceContext in the given blueprintSpec")
		logger.Error(err, "This is normally written while loading the blueprintSpec over this repository. "+
			"Did you try to persist a new blueprintSpec with repo.Update()?")
		return blueprintSpecRepoContext{}, err
	}
}

func (repo *blueprintSpecRepo) publishEvents(blueprintCR *bpv3.Blueprint, events []domain.Event) {
	for _, event := range events {
		repo.recordEvent(blueprintCR, corev1.EventTypeNormal, eventActionReconcileBlueprint, event)
	}
}

func (repo *blueprintSpecRepo) recordEvent(blueprintCR *bpv3.Blueprint, eventType string, action string, event domain.Event) {
	// use the message as an argument, as the note is a format string and the message could contain '%'
	repo.eventRecorder.Eventf(blueprintCR, nil, eventType, event.Name(), action, "%s", event.Message())
}
