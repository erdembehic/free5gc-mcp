package bsf_test

import (
	"net/http"
	"testing"

	"github.com/erdembehic/free5gc-mcp/internal/nf/bsf"
	"github.com/erdembehic/free5gc-mcp/internal/nf/nftest"
)

func TestTools(t *testing.T) {
	nftest.Run(t, bsf.NF, bsf.Register, expectedRoutes)
}

// expectedRoutes pins every tool to the free5gc SBI operation it calls. String
// arguments are filled with their own parameter name, numbers with 1.
var expectedRoutes = map[string]nftest.Route{
	"bsf_pcf_binding_delete": {
		Method: http.MethodDelete,
		Path:   "/nbsf-management/v1/pcfBindings/binding_id",
	},
	"bsf_pcf_binding_get": {
		Method: http.MethodGet,
		Path:   "/nbsf-management/v1/pcfBindings/binding_id",
	},
	"bsf_pcf_bindings_list": {
		Method: http.MethodGet,
		Path:   "/nbsf-management/v1/pcfBindings",
		Query: "dnn=dnn&gpsi=gpsi&ipv4Addr=ipv4_addr&ipv6Prefix=ipv6_prefix&" +
			"macAddr48=mac_addr48&snssai=snssai&supi=supi",
	},
	"bsf_pcf_ue_binding_delete": {
		Method: http.MethodDelete,
		Path:   "/nbsf-management/v1/pcf-ue-bindings/binding_id",
	},
	"bsf_pcf_ue_bindings_list": {
		Method: http.MethodGet,
		Path:   "/nbsf-management/v1/pcf-ue-bindings",
		Query:  "gpsi=gpsi&supi=supi",
	},
}
