#!/usr/bin/env bash
# Calls a set of read-only tools on a running free5gc-mcp.
# Usage: MCP_AUTH_TOKEN=... [MCP_URL=http://127.0.0.1:8000] scripts/mcp-curl.sh [nf]
set -euo pipefail

: "${MCP_AUTH_TOKEN:?set MCP_AUTH_TOKEN}"
MCP_URL="${MCP_URL:-http://127.0.0.1:8000}"
SUPI="${SUPI:-imsi-208930000000001}"
PLMN_MCC="${PLMN_MCC:-208}"
PLMN_MNC="${PLMN_MNC:-93}"
NF_INSTANCE_ID="${NF_INSTANCE_ID:-00000000-0000-4000-8000-000000000000}"
FILTER="${1:-all}"
PLMN_JSON="{\\\"mcc\\\":\\\"$PLMN_MCC\\\",\\\"mnc\\\":\\\"$PLMN_MNC\\\"}"

call() {  # call <tool> '<json-args>'
  local tool="$1" args="$2"
  [[ "$FILTER" == "all" || "$tool" == "$FILTER"_* ]] || return 0
  echo -e "\n── $tool $args"
  curl -s -X POST "$MCP_URL/mcp" \
    -H "Authorization: Bearer $MCP_AUTH_TOKEN" \
    -H "Content-Type: application/json" -H "Accept: application/json, text/event-stream" \
    -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/call\",\"params\":{\"name\":\"$tool\",\"arguments\":$args}}" |
    python3 -c 'import sys,json; r=json.load(sys.stdin); r=r.get("result",r); print(("ERROR " if r.get("isError") else "")+r["content"][0]["text"][:400] if "content" in r else json.dumps(r))'
}

echo "health: $(curl -s "$MCP_URL/health")"
call nrf_nf_instances_list '{"nf_type":"AMF"}'
call nrf_nf_discover '{"target_nf_type":"UDM","requester_nf_type":"AMF"}'
call amf_ue_list '{}'
call amf_ue_get "{\"supi\":\"$SUPI\"}"
call smf_up_nodes_links_list '{}'
call smf_user_plane_info_get '{}'
call udm_am_data_get "{\"supi\":\"$SUPI\",\"plmn_id\":\"$PLMN_JSON\"}"
call udm_subscriber_data_get "{\"supi\":\"$SUPI\",\"dataset_names\":\"AM,SMF_SEL\",\"plmn_id\":\"$PLMN_JSON\"}"
call udr_provisioned_data_get "{\"ue_id\":\"$SUPI\",\"serving_plmn_id\":\"$PLMN_MCC$PLMN_MNC\"}"
call udr_ue_am_policy_data_get "{\"ue_id\":\"$SUPI\"}"
call pcf_am_policy_get "{\"supi\":\"$SUPI\"}"
call nssf_network_slice_info_get "{\"nf_type\":\"AMF\",\"nf_id\":\"$NF_INSTANCE_ID\",\"home_plmn_id\":\"$PLMN_JSON\"}"
call bsf_pcf_bindings_list '{"ipv4_addr":"10.60.0.1"}'
call nef_pfd_applications_list '{}'
