// Package nf lists the network functions the server can expose.
package nf

import (
	"github.com/mark3labs/mcp-go/server"

	"github.com/erdembehic/free5gc-mcp/internal/nf/amf"
	"github.com/erdembehic/free5gc-mcp/internal/nf/ausf"
	"github.com/erdembehic/free5gc-mcp/internal/nf/bsf"
	"github.com/erdembehic/free5gc-mcp/internal/nf/chf"
	"github.com/erdembehic/free5gc-mcp/internal/nf/nef"
	"github.com/erdembehic/free5gc-mcp/internal/nf/nrf"
	"github.com/erdembehic/free5gc-mcp/internal/nf/nssf"
	"github.com/erdembehic/free5gc-mcp/internal/nf/pcf"
	"github.com/erdembehic/free5gc-mcp/internal/nf/smf"
	"github.com/erdembehic/free5gc-mcp/internal/nf/udm"
	"github.com/erdembehic/free5gc-mcp/internal/nf/udr"
	"github.com/erdembehic/free5gc-mcp/internal/sbi"
)

// Module pairs an NF with the function that registers its tools.
type Module struct {
	NF       sbi.NF
	Register func(*server.MCPServer, *sbi.Client)
}

// All is every supported NF, in registration order.
var All = []Module{
	{amf.NF, amf.Register},
	{smf.NF, smf.Register},
	{nrf.NF, nrf.Register},
	{pcf.NF, pcf.Register},
	{udm.NF, udm.Register},
	{udr.NF, udr.Register},
	{ausf.NF, ausf.Register},
	{nssf.NF, nssf.Register},
	{bsf.NF, bsf.Register},
	{chf.NF, chf.Register},
	{nef.NF, nef.Register},
}
