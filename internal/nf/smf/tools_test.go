package smf_test

import (
	"net/http"
	"testing"

	"github.com/erdembehic/free5gc-mcp/internal/nf/nftest"
	"github.com/erdembehic/free5gc-mcp/internal/nf/smf"
)

func TestTools(t *testing.T) {
	nftest.Run(t, smf.NF, smf.Register, expectedRoutes)
}

// expectedRoutes pins every tool to the free5gc SBI operation it calls. String
// arguments are filled with their own parameter name, numbers with 1.
var expectedRoutes = map[string]nftest.Route{
	"smf_sm_context_release": {
		Method: http.MethodPost,
		Path:   "/nsmf-pdusession/v1/sm-contexts/sm_context_ref/release",
	},
	"smf_ue_pdu_session_info_get": {
		Method: http.MethodGet,
		Path:   "/nsmf-oam/v1/ue-pdu-session-info/sm_context_ref",
	},
	"smf_up_nodes_links_list": {
		Method: http.MethodGet,
		Path:   "/upi/v1/upNodesLinks",
	},
	"smf_user_plane_info_get": {
		Method: http.MethodGet,
		Path:   "/nsmf-oam/v1/user-plane-info/",
	},
}
