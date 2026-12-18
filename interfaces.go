package main

import (
	"github.com/go-logr/logr"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/recorder"
)

type eventRecorder interface {
	recorder.EventRecorder
}

type controllerManager interface {
	manager.Manager
}

// used for mocks

//nolint:unused
//goland:noinspection GoUnusedType
type logSink interface {
	logr.LogSink
}
