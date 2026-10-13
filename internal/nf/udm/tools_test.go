package udm_test

import (
	"net/http"
	"testing"

	"github.com/erdembehic/free5gc-mcp/internal/nf/nftest"
	"github.com/erdembehic/free5gc-mcp/internal/nf/udm"
)

func TestTools(t *testing.T) {
	nftest.Run(t, udm.NF, udm.Register, expectedRoutes)
}

// expectedRoutes pins every tool to the free5gc SBI operation it calls. String
// arguments are filled with their own parameter name, numbers with 1.
var expectedRoutes = map[string]nftest.Route{
	"udm_am_data_get": {
		Method: http.MethodGet,
		Path:   "/nudm-sdm/v2/supi/am-data",
		Query:  "plmn-id=plmn_id",
	},
	"udm_amf_3gpp_registration_get": {
		Method: http.MethodGet,
		Path:   "/nudm-uecm/v1/ue_id/registrations/amf-3gpp-access",
	},
	"udm_nssai_get": {
		Method: http.MethodGet,
		Path:   "/nudm-sdm/v2/supi/nssai",
		Query:  "plmn-id=plmn_id",
	},
	"udm_sm_data_get": {
		Method: http.MethodGet,
		Path:   "/nudm-sdm/v2/supi/sm-data",
		Query:  "dnn=dnn&plmn-id=plmn_id&single-nssai=single_nssai",
	},
	"udm_smf_select_data_get": {
		Method: http.MethodGet,
		Path:   "/nudm-sdm/v2/supi/smf-select-data",
		Query:  "plmn-id=plmn_id",
	},
	"udm_subscriber_data_get": {
		Method: http.MethodGet,
		Path:   "/nudm-sdm/v2/supi",
		Query:  "dataset-names=dataset_names&plmn-id=plmn_id",
	},
	"udm_ue_context_in_smf_get": {
		Method: http.MethodGet,
		Path:   "/nudm-sdm/v2/supi/ue-context-in-smf-data",
	},
}
