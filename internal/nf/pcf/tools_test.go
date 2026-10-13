package pcf_test

import (
	"net/http"
	"testing"

	"github.com/erdembehic/free5gc-mcp/internal/nf/nftest"
	"github.com/erdembehic/free5gc-mcp/internal/nf/pcf"
)

func TestTools(t *testing.T) {
	nftest.Run(t, pcf.NF, pcf.Register, expectedRoutes)
}

// expectedRoutes pins every tool to the free5gc SBI operation it calls. String
// arguments are filled with their own parameter name, numbers with 1.
var expectedRoutes = map[string]nftest.Route{
	"pcf_am_policy_association_get": {
		Method: http.MethodGet,
		Path:   "/npcf-am-policy-control/v1/policies/pol_asso_id",
	},
	"pcf_am_policy_get": {
		Method: http.MethodGet,
		Path:   "/npcf-oam/v1/am-policy/supi",
	},
	"pcf_app_session_delete": {
		Method: http.MethodPost,
		Path:   "/npcf-policyauthorization/v1/app-sessions/app_session_id/delete",
	},
	"pcf_app_session_get": {
		Method: http.MethodGet,
		Path:   "/npcf-policyauthorization/v1/app-sessions/app_session_id",
	},
	"pcf_sm_policy_delete": {
		Method: http.MethodPost,
		Path:   "/npcf-smpolicycontrol/v1/sm-policies/sm_policy_id/delete",
	},
	"pcf_sm_policy_get": {
		Method: http.MethodGet,
		Path:   "/npcf-smpolicycontrol/v1/sm-policies/sm_policy_id",
	},
}
