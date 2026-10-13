package nrf_test

import (
	"net/http"
	"testing"

	"github.com/erdembehic/free5gc-mcp/internal/nf/nftest"
	"github.com/erdembehic/free5gc-mcp/internal/nf/nrf"
)

func TestTools(t *testing.T) {
	nftest.Run(t, nrf.NF, nrf.Register, expectedRoutes)
}

// expectedRoutes pins every tool to the free5gc SBI operation it calls. String
// arguments are filled with their own parameter name, numbers with 1.
var expectedRoutes = map[string]nftest.Route{
	"nrf_nf_discover": {
		Method: http.MethodGet,
		Path:   "/nnrf-disc/v1/nf-instances",
		Query: "requester-nf-type=requester_nf_type&snssais=snssais&supi=supi&" +
			"target-nf-type=target_nf_type",
	},
	"nrf_nf_instance_deregister": {
		Method: http.MethodDelete,
		Path:   "/nnrf-nfm/v1/nf-instances/nf_instance_id",
	},
	"nrf_nf_instance_get": {
		Method: http.MethodGet,
		Path:   "/nnrf-nfm/v1/nf-instances/nf_instance_id",
	},
	"nrf_nf_instances_list": {
		Method: http.MethodGet,
		Path:   "/nnrf-nfm/v1/nf-instances",
		Query:  "limit=1&nf-type=nf_type",
	},
}
