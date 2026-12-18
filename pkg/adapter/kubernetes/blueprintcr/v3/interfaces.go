package v3

import (
	bpv3client "github.com/cloudogu/k8s-blueprint-lib/v3/client"
	"k8s.io/client-go/tools/events"
)

type eventRecorder interface {
	events.EventRecorder
}

type blueprintInterface interface {
	bpv3client.BlueprintInterface
}

type blueprintMaskInterface interface {
	bpv3client.BlueprintMaskInterface
}
