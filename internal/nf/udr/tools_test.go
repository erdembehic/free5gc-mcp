package udr_test

import (
	"net/http"
	"testing"

	"github.com/erdembehic/free5gc-mcp/internal/nf/nftest"
	"github.com/erdembehic/free5gc-mcp/internal/nf/udr"
)

func TestTools(t *testing.T) {
	nftest.Run(t, udr.NF, udr.Register, expectedRoutes)
}

// expectedRoutes pins every tool to the free5gc SBI operation it calls. String
// arguments are filled with their own parameter name, numbers with 1.
var expectedRoutes = map[string]nftest.Route{
	"udr_am_subscription_data_get": {
		Method: http.MethodGet,
		Path:   "/nudr-dr/v2/subscription-data/ue_id/serving_plmn_id/provisioned-data/am-data",
	},
	"udr_auth_subscription_get": {
		Method: http.MethodGet,
		Path:   "/nudr-dr/v2/subscription-data/ue_id/serving_plmn_id/authentication-subscription",
	},
	"udr_bdt_policy_data_list": {
		Method: http.MethodGet,
		Path:   "/nudr-dr/v2/policy-data/bdt-data",
	},
	"udr_influence_data_list": {
		Method: http.MethodGet,
		Path:   "/nudr-dr/v2/application-data/influenceData",
		Query: "dnns=dnns&influence-Ids=influence_ids&internal-Group-Id=internal_group_ids" +
			"&snssais=snssais&supis=supis",
	},
	"udr_pfd_get": {
		Method: http.MethodGet,
		Path:   "/nudr-dr/v2/application-data/pfds/app_id",
	},
	"udr_pfds_list": {
		Method: http.MethodGet,
		Path:   "/nudr-dr/v2/application-data/pfds",
		Query:  "appId=app_ids",
	},
	"udr_provisioned_data_get": {
		Method: http.MethodGet,
		Path:   "/nudr-dr/v2/subscription-data/ue_id/serving_plmn_id/provisioned-data",
	},
	"udr_sm_subscription_data_get": {
		Method: http.MethodGet,
		Path:   "/nudr-dr/v2/subscription-data/ue_id/serving_plmn_id/provisioned-data/sm-data",
	},
	"udr_smf_registrations_get": {
		Method: http.MethodGet,
		Path:   "/nudr-dr/v2/subscription-data/ue_id/serving_plmn_id/smf-registrations",
	},
	"udr_ue_am_policy_data_get": {
		Method: http.MethodGet,
		Path:   "/nudr-dr/v2/policy-data/ues/ue_id/am-data",
	},
	"udr_ue_policy_set_get": {
		Method: http.MethodGet,
		Path:   "/nudr-dr/v2/policy-data/ues/ue_id/ue-policy-set",
	},
	"udr_ue_sm_policy_data_get": {
		Method: http.MethodGet,
		Path:   "/nudr-dr/v2/policy-data/ues/ue_id/sm-data",
		Query:  "dnn=dnn&snssai=snssai",
	},
}
