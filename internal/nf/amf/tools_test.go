package amf_test

import (
	"net/http"
	"testing"

	"github.com/erdembehic/free5gc-mcp/internal/nf/amf"
	"github.com/erdembehic/free5gc-mcp/internal/nf/nftest"
)

func TestTools(t *testing.T) {
	nftest.Run(t, amf.NF, amf.Register, expectedRoutes)
}

// expectedRoutes pins every tool to the free5gc SBI operation it calls. String
// arguments are filled with their own parameter name, numbers with 1.
var expectedRoutes = map[string]nftest.Route{
	"amf_n1n2_message_status_get": {
		Method: http.MethodGet,
		Path:   "/namf-comm/v1/ue-contexts/ue_context_id/n1-n2-messages/n1n2_message_id",
	},
	"amf_ue_context_get": {
		Method: http.MethodGet,
		Path:   "/namf-mt/v1/ue-contexts/ue_context_id",
		Query:  "info-class=info_class",
	},
	"amf_ue_context_release": {
		Method: http.MethodPost,
		Path:   "/namf-comm/v1/ue-contexts/ue_context_id/release",
	},
	"amf_ue_get": {
		Method: http.MethodGet,
		Path:   "/namf-oam/v1/registered-ue-context/supi",
	},
	"amf_ue_list": {
		Method: http.MethodGet,
		Path:   "/namf-oam/v1/registered-ue-context",
	},
}
