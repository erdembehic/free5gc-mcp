package ausf_test

import (
	"net/http"
	"testing"

	"github.com/erdembehic/free5gc-mcp/internal/nf/ausf"
	"github.com/erdembehic/free5gc-mcp/internal/nf/nftest"
)

func TestTools(t *testing.T) {
	nftest.Run(t, ausf.NF, ausf.Register, expectedRoutes)
}

// expectedRoutes pins every tool to the free5gc SBI operation it calls. String
// arguments are filled with their own parameter name, numbers with 1.
var expectedRoutes = map[string]nftest.Route{
	"ausf_ue_auth_initiate": {
		Method: http.MethodPost,
		Path:   "/nausf-auth/v1/ue-authentications",
	},
}
