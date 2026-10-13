package nssf_test

import (
	"net/http"
	"testing"

	"github.com/erdembehic/free5gc-mcp/internal/nf/nftest"
	"github.com/erdembehic/free5gc-mcp/internal/nf/nssf"
)

func TestTools(t *testing.T) {
	nftest.Run(t, nssf.NF, nssf.Register, expectedRoutes)
}

// expectedRoutes pins every tool to the free5gc SBI operation it calls. String
// arguments are filled with their own parameter name, numbers with 1.
var expectedRoutes = map[string]nftest.Route{
	"nssf_network_slice_info_get": {
		Method: http.MethodGet,
		Path:   "/nnssf-nsselection/v2/network-slice-information",
		Query: "home-plmn-id=home_plmn_id&nf-id=nf_id&nf-type=nf_type&" +
			"slice-info-request-for-pdu-session=slice_info_for_pdu_session&" +
			"slice-info-request-for-registration=slice_info_for_registration&tai=tai",
	},
	"nssf_nssai_availability_delete": {
		Method: http.MethodDelete,
		Path:   "/nnssf-nssaiavailability/v1/nssai-availability/nf_id",
	},
}
