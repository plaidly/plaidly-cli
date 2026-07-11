package mockbackend

import (
	"fmt"

	"github.com/plaidly/plaidly-cli/internal/apierror"
)

func notFound(resource string) *apierror.Error {
	return apierror.NotFound(fmt.Sprintf("%s not found", resource))
}

func notFoundID(resource, id string) *apierror.Error {
	return apierror.NotFound(fmt.Sprintf("%s %q not found", resource, id))
}
