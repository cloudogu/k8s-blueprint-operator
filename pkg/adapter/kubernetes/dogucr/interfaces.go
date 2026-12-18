package dogucr

import (
	doguclient "github.com/cloudogu/k8s-dogu-lib/v3/client/typed/api/v3beta1"
)

// interface replication for generating mocks

//nolint:unused
type DoguInterface interface {
	doguclient.DoguInterface
}
