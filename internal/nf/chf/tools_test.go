package chf_test

import (
	"net/http"
	"testing"

	"github.com/erdembehic/free5gc-mcp/internal/nf/chf"
	"github.com/erdembehic/free5gc-mcp/internal/nf/nftest"
)

func TestTools(t *testing.T) {
	nftest.Run(t, chf.NF, chf.Register, expectedRoutes)
}

// expectedRoutes pins every tool to the free5gc SBI operation it calls. String
// arguments are filled with their own parameter name, numbers with 1.
var expectedRoutes = map[string]nftest.Route{
	"chf_charging_data_release": {
		Method: http.MethodPost,
		Path:   "/nchf-convergedcharging/v3/chargingdata/charging_data_ref/release",
	},
	"chf_charging_data_update": {
		Method: http.MethodPost,
		Path:   "/nchf-convergedcharging/v3/chargingdata/charging_data_ref/update",
	},
}
