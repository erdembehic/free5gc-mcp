package nef_test

import (
	"net/http"
	"testing"

	"github.com/erdembehic/free5gc-mcp/internal/nf/nef"
	"github.com/erdembehic/free5gc-mcp/internal/nf/nftest"
)

func TestTools(t *testing.T) {
	nftest.Run(t, nef.NF, nef.Register, expectedRoutes)
}

// expectedRoutes pins every tool to the free5gc SBI operation it calls. String
// arguments are filled with their own parameter name, numbers with 1.
var expectedRoutes = map[string]nftest.Route{
	"nef_pfd_application_get": {
		Method: http.MethodGet,
		Path:   "/nnef-pfdmanagement/v1/applications/app_id",
	},
	"nef_pfd_applications_list": {
		Method: http.MethodGet,
		Path:   "/nnef-pfdmanagement/v1/applications",
	},
	"nef_pfd_transaction_delete": {
		Method: http.MethodDelete,
		Path:   "/3gpp-pfd-management/v1/scs_as_id/transactions/trans_id",
	},
	"nef_pfd_transaction_get": {
		Method: http.MethodGet,
		Path:   "/3gpp-pfd-management/v1/scs_as_id/transactions/trans_id",
	},
	"nef_pfd_transactions_list": {
		Method: http.MethodGet,
		Path:   "/3gpp-pfd-management/v1/scs_as_id/transactions",
	},
	"nef_ti_subscription_delete": {
		Method: http.MethodDelete,
		Path:   "/3gpp-traffic-influence/v1/af_id/subscriptions/sub_id",
	},
	"nef_ti_subscription_get": {
		Method: http.MethodGet,
		Path:   "/3gpp-traffic-influence/v1/af_id/subscriptions/sub_id",
	},
	"nef_ti_subscriptions_list": {
		Method: http.MethodGet,
		Path:   "/3gpp-traffic-influence/v1/af_id/subscriptions",
	},
}
