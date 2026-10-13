# free5gc-mcp — Usage Guide

The full configuration table, security model and tool reference are in [README.md](../README.md). This guide covers day-to-day usage; sample outputs were taken against free5gc v4.3.0. Turkish version: [usage.tr.md](usage.tr.md).

## Running

One binary serves every NF. Only NFs whose `<NF>_BASE_URL` is set are exposed; set a single URL to get a per-NF server.

```bash
export MCP_AUTH_TOKEN=$(openssl rand -hex 32)
make image
docker run --rm -p 127.0.0.1:8000:8000 -e MCP_AUTH_TOKEN \
  -e NRF_BASE_URL=http://127.0.0.10:8000 -e AMF_BASE_URL=http://127.0.0.18:8000 \
  free5gc-mcp:1.1.0
```

Docker Compose: copy `deploy/compose/.env.example` to `.env`, fill it in, then run `docker compose up --build`.

Kubernetes (minikube, towards5gs chart):

```bash
make deploy-minikube
kubectl -n free5gc-mcp get secret free5gc-mcp-auth -o jsonpath='{.data.token}' | base64 -d
kubectl label namespace <client-namespace> free5gc-mcp/access=allowed     # NetworkPolicy
kubectl -n free5gc-mcp port-forward svc/free5gc-mcp 8000:8000
```

## Request pattern

```bash
mcp() {  # mcp <tool> '<json-args>'
  curl -s -X POST "${MCP_URL:-http://127.0.0.1:8000}/mcp" \
    -H "Authorization: Bearer $MCP_AUTH_TOKEN" \
    -H "Content-Type: application/json" -H "Accept: application/json, text/event-stream" \
    -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/call\",\"params\":{\"name\":\"$1\",\"arguments\":$2}}"
}
```

- `GET /health` needs no token: `{"nfs":["AMF","NRF"],"server":"free5gc-mcp","status":"healthy","version":"1.1.0"}`
- `/mcp` without a token, or with a wrong one, returns `401`.
- A ready-made collection: `MCP_AUTH_TOKEN=... scripts/mcp-curl.sh [nrf|amf|udm|...]`

## Error format

```json
{"error":true,"code":"AMF_API_ERROR","status":404,"detail":"CONTEXT_NOT_FOUND",
 "endpoint":"/namf-oam/v1/registered-ue-context/imsi-208930000000001","method":"GET"}
```

`status: 0` means no response was received (connection, TLS, OAuth2 token, 10 MiB limit). `INVALID_ARGUMENT` means a required argument is missing; the NF is not called. Path arguments are escaped:

```bash
mcp nrf_nf_instance_get '{"nf_instance_id":"?nf-type=AMF"}'
# {"code":"NRF_API_ERROR","detail":"UNSPECIFIED","endpoint":"/nnrf-nfm/v1/nf-instances/%3Fnf-type=AMF",...,"status":404}
```

## Read-only mode

`MCP_READ_ONLY=true` does not register the 13 state-changing tools: `amf_ue_context_release`, `ausf_ue_auth_initiate`, `bsf_pcf_binding_delete`, `bsf_pcf_ue_binding_delete`, `chf_charging_data_release`, `chf_charging_data_update`, `nef_pfd_transaction_delete`, `nef_ti_subscription_delete`, `nrf_nf_instance_deregister`, `nssf_nssai_availability_delete`, `pcf_app_session_delete`, `pcf_sm_policy_delete`, `smf_sm_context_release`. It is on in the Kubernetes base and off in the minikube overlay.

## OAuth2

free5gc ships with `oauth: true`; the NFs then reject calls without an NRF token (HTTP 401). Steps:

1. Register an AF in the NRF: `PUT /nnrf-nfm/v1/nf-instances/$ID` with `{"nfInstanceId":"$ID","nfType":"AF","nfStatus":"REGISTERED"}`.
2. Put `af_$ID.pem` into the NRF certificate directory (URI SAN `urn:uuid:$ID`).
3. Add `OAUTH_ENABLED=true` and `OAUTH_NF_INSTANCE_ID=$ID` to the MCP environment.

`test/e2e/start-core.sh` automates these steps and can serve as an example. With OAuth2 enabled, `pcf_am_policy_get` is unavailable: the PCF cannot advertise `npcf-oam`, so the NRF does not issue that token.

## Examples (subscriber `imsi-208930000000001`, PLMN 208/93)

```bash
P='{\"mcc\":\"208\",\"mnc\":\"93\"}'
mcp nrf_nf_instances_list '{"nf_type":"AMF"}'
mcp nrf_nf_discover '{"target_nf_type":"AMF","requester_nf_type":"SMF"}'
mcp amf_ue_list '{}'
mcp smf_up_nodes_links_list '{}'
mcp udm_am_data_get "{\"supi\":\"imsi-208930000000001\",\"plmn_id\":\"$P\"}"
# {"gpsis":["msisdn-0900000000"],"subscribedUeAmbr":{"uplink":"1 Gbps","downlink":"2 Gbps"},...}
mcp udm_subscriber_data_get "{\"supi\":\"imsi-208930000000001\",\"dataset_names\":\"AM,SMF_SEL\",\"plmn_id\":\"$P\"}"
mcp udr_provisioned_data_get '{"ue_id":"imsi-208930000000001","serving_plmn_id":"20893"}'
mcp udr_ue_am_policy_data_get '{"ue_id":"imsi-208930000000001"}'
mcp ausf_ue_auth_initiate '{"supi_or_suci":"imsi-208930000000001","serving_network_name":"5G:mnc093.mcc208.3gppnetwork.org"}'
# write: generates a new 5G-AKA vector and advances the subscriber's SQN
```

Pass `plmn_id` to the UDM SDM tools; free5gc looks data up per PLMN and returns `DATA_NOT_FOUND` without it.

## End-to-end test

```bash
make e2e-images FREE5GC_DIR=/path/to/free5gc   # free5gc checkout with NF submodules
make e2e                                       # minikube; reports in test/e2e/out/
```

## Known limitations

- The towards5gs chart runs free5gc v3.0.x; several services use older API versions there, so 20 of 41 tools get `404 page not found`.
- No UPF tools; go-upf has no management API.
- Operations that return 501 in free5gc have no tools; see "Not exposed" in the README.
