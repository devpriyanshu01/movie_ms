package discovery

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"
)

// Registry defines service registry.
type Registry interface {
	Register(ctx context.Context, instanceID string, serviceName string, hostPort string) error

	Deregister(ctx context.Context, instanceID string, serviceName string) error

	ServiceAddresses(ctx context.Context, serviceID string) ([]string, error)

	ReportHealthyState(instanceID string, serviceName string) error
}

// ErrNotFound is returned when no service addresses are found.
var ErrNotFound = errors.New("no service addresses found")

// GenerateInstanceId generates a pseudo-random service instance identifier using a service name suffixed by dash and a random number.
func GenerateInstanceID(serviceName string) string {
	return fmt.Sprintf("%s-%d", serviceName, rand.New(rand.NewSource(time.Now().UnixNano())).Int())
}
