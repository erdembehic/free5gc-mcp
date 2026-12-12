<h1 align="center">free5gc-mcp</h1>

<p align="center">
  <b>Operate a free5gc 5G core from any MCP client.</b><br>
  56 tools · 11 network functions · one small static binary
</p>

<p align="center">
  <img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue">
  <img alt="Go" src="https://img.shields.io/badge/go-1.26-00ADD8">
  <img alt="MCP" src="https://img.shields.io/badge/MCP-2025--11--25-6f42c1">
  <img alt="free5gc" src="https://img.shields.io/badge/free5gc-v4.3.0-orange">
  <img alt="E2E" src="https://img.shields.io/badge/e2e-56%2F56-brightgreen">
  <img alt="Image" src="https://img.shields.io/badge/image-~12%20MB-informational">
</p>

[Model Context Protocol](https://modelcontextprotocol.io) server for [free5gc](https://github.com/free5gc/free5gc). It exposes the SBI operations of the AMF, SMF, NRF, PCF, UDM, UDR, AUSF, NSSF, BSF, CHF and NEF as MCP tools, so an MCP client (an LLM agent, an IDE, your own script) can inspect and operate a 5G core.

## Highlights

- **One binary, one image.** Every NF whose `<NF>_BASE_URL` is set is served on a single `/mcp` endpoint; set one base URL to run a per-NF server.
- **MCP Streamable HTTP**, stateless. Protocol 2025-11-25; older revisions back to 2024-11-05 are negotiated. `POST /mcp` for MCP, `GET /health` for probes.
- **Safe by default.** Bearer authentication, `MCP_READ_ONLY` mode, escaped and validated path arguments, size limits, a `scratch` image running as non-root with a read-only filesystem.
- **NRF OAuth2.** Works with free5gc's `oauth: true`: tokens are requested per SBI scope and cached.
- **Only real operations.** 56 tools (43 read-only). Handlers that free5gc stubs with `501 Not Implemented` are left out ([Not exposed](#not-exposed)).
- **Tested against a real core**, not mocks only (see [Verification](#verification)).

## How it works

```mermaid
flowchart LR
    C["MCP client<br/>(agent, IDE, script)"] -- "POST /mcp<br/>Bearer token" --> S

    subgraph S["free5gc-mcp"]
        direction TB
        A["auth · read-only filter"] --> T["56 tools"] --> K["SBI client<br/>path checks · size cap · OAuth2"]
    end

    K -- "client_credentials" --> NRF
    K -- "HTTP/2 SBI" --> AMF & SMF & PCF & UDM & UDR & AUSF & NSSF & BSF & CHF & NEF
    NRF((NRF))

    subgraph Core["free5gc core"]
        NRF
        AMF
        SMF
        PCF
        UDM
        UDR
        AUSF
        NSSF
        BSF
        CHF
        NEF
    end
```

| NF | Tools | What you can do |
|---|---|---|
| NRF | 4 | list, get, discover and deregister NF instances |
| AMF | 5 | registered UEs, UE contexts, N1N2 status, release a context |
| SMF | 4 | user plane topology, PDU session info, release an SM context |
| UDM / UDR | see [reference](#tool-reference) | subscriber data, registrations, policy data, traffic influence, PFDs |
| PCF / BSF | see [reference](#tool-reference) | AM/SM policies, application sessions, PCF bindings |
| AUSF / NSSF | see [reference](#tool-reference) | 5G-AKA initiation, slice selection and availability |
| CHF / NEF | 2 / 8 | charging sessions, traffic influence, PFD management |

## Verification

Run against free5gc **v4.3.0** (AMF/AUSF/NRF/NSSF/PCF/SMF/UDM v1.4.6, UDR v1.4.5, CHF/NEF v1.2.6, BSF v1.0.5) in minikube. Details and per-tool results: [docs/test-report.md](docs/test-report.md).

| Check | Result |
|---|---|
| Unit tests (`go test -race`), every tool's route, escaping, arguments, errors | pass |
| golangci-lint with free5gc's configuration, govulncheck | 0 issues, no reachable vulnerabilities |
| End to end, NRF OAuth2 **off** | **56 / 56** tools reach the real NF handler |
| End to end, NRF OAuth2 **on** | **55 / 56**; `pcf_am_policy_get` fails because free5gc's PCF never advertises the scope it checks |
| Functional test on created resources (NRF, UDM, PCF, BSF, NSSF, NEF, CHF, UDR) | **55 / 55** checks; 49 tools return and delete real data |
| Not covered | 7 AMF/SMF tools that need a gNB, UE and UPF (UERANSIM, gtp5g) |

Usage guide: [docs/usage.md](docs/usage.md) (Turkish: [docs/usage.tr.md](docs/usage.tr.md)). Contributing: [CONTRIBUTING.md](CONTRIBUTING.md).

## Quick start

```bash
make image                                   # free5gc-mcp:1.2.0 (scratch, ~12 MB)
docker run --rm -p 127.0.0.1:8000:8000 \
  -e MCP_AUTH_TOKEN=$(openssl rand -hex 32) \
  -e NRF_BASE_URL=http://127.0.0.10:8000 -e AMF_BASE_URL=http://127.0.0.18:8000 \
  free5gc-mcp:1.2.0
```

```bash
curl -s -X POST http://127.0.0.1:8000/mcp \
  -H "Authorization: Bearer $MCP_AUTH_TOKEN" \
  -H "Content-Type: application/json" -H "Accept: application/json, text/event-stream" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"nrf_nf_instances_list","arguments":{"nf_type":"AMF"}}}'
```

MCP client configuration (`.mcp.json` format):

```json
{
  "mcpServers": {
    "free5gc": {
      "type": "http",
      "url": "http://127.0.0.1:8000/mcp",
      "headers": {"Authorization": "Bearer <MCP_AUTH_TOKEN>"}
    }
  }
}
```

## Configuration

Per NF (`<NF>` = AMF, SMF, NRF, PCF, UDM, UDR, AUSF, NSSF, BSF, CHF, NEF):

| Variable | Default | Description |
|---|---|---|
| `<NF>_BASE_URL` | — | SBI base URL, e.g. `http://127.0.0.18:8000`. The NF is exposed when this is set. |
| `<NF>_TIMEOUT` | `15` | Request timeout in seconds. |
| `<NF>_VERIFY_SSL` | `true` | Verify the SBI TLS certificate. |
| `<NF>_TOKEN` | — | Static Bearer token sent to the SBI. Ignored when OAuth2 is enabled. |
| `<NF>_OAUTH_ENABLED` / `OAUTH_ENABLED` | `false` | Obtain tokens from the NRF (see [OAuth2](#oauth2-with-the-nrf)). |
| `<NF>_OAUTH_NRF_URL` / `OAUTH_NRF_URL` | `NRF_BASE_URL` | NRF base URL for `/oauth2/token`. |
| `<NF>_OAUTH_NF_INSTANCE_ID` / `OAUTH_NF_INSTANCE_ID` | — | nfInstanceId of the consumer NF the server acts as. |
| `<NF>_OAUTH_NF_TYPE` / `OAUTH_NF_TYPE` | `AF` | nfType of that consumer. |

Server:

| Variable | Default | Description |
|---|---|---|
| `MCP_AUTH_TOKEN` | — (required) | Bearer token clients must present (min. 16 characters). |
| `MCP_AUTH_DISABLED` | `false` | Run without client authentication (development only). |
| `MCP_READ_ONLY` | `false` | Expose read-only tools only. |
| `MCP_SERVER_NAME` | `free5gc-mcp` | Name reported in MCP `initialize`. |
| `HOST`, `PORT` | `0.0.0.0`, `8000` | Listen address. |
| `LOG_LEVEL` | `INFO` | `DEBUG`, `INFO`, `WARN`, `ERROR`. |

Invalid values (non-boolean flags, non-positive timeouts, non-http(s) URLs, a configured NF with a broken URL) stop the server at startup; at least one `<NF>_BASE_URL` is required.

## Security model

| Control | Behaviour |
|---|---|
| Client authentication | `MCP_AUTH_TOKEN` is required (constant-time comparison); `/health` is unauthenticated. |
| Read-only mode | `MCP_READ_ONLY=true` removes the 13 tools not annotated `readOnlyHint` (deregister, release, delete, update, authentication). The Kubernetes base enables it. |
| Request integrity | Path arguments are escaped with `url.PathEscape`; the client also rejects `.`/`..` segments, empty segments and `?`/`#`, so an argument cannot reach a different SBI resource. |
| Limits | SBI responses are capped at 10 MiB; request timeout 15 s by default. |
| Network | The Kubernetes NetworkPolicy admits port 8000 only from the same namespace and namespaces labelled `free5gc-mcp/access=allowed`; egress only to the `free5gc` namespace and DNS. |
| Runtime | `scratch` image, user 1000, read-only root filesystem, all capabilities dropped. |

Tools carry the MCP annotations `readOnlyHint`, `destructiveHint` and `idempotentHint`; clients should confirm before calling a destructive tool.

## OAuth2 with the NRF

free5gc ships with `oauth: true` in `nrfcfg.yaml`; the NFs then reject SBI calls without an NRF-issued token (HTTP 401). With `OAUTH_ENABLED=true` the server requests a `client_credentials` token per SBI service (the scope free5gc checks, e.g. `namf-oam`) and caches it until 30 s before expiry.

The NRF only issues tokens to a registered NF with a known certificate, so the operator must:

1. Register a consumer NF profile, e.g. an AF: `PUT {nrf}/nnrf-nfm/v1/nf-instances/{id}` with `{"nfInstanceId":"{id}","nfType":"AF","nfStatus":"REGISTERED"}`.
2. Put its certificate into the NRF certificate directory as `<nftype>_<id>.pem` (e.g. `cert/af_{id}.pem`) with the URI SAN `urn:uuid:{id}`. The NRF only warns when the issuer is not its root CA.
3. Set `OAUTH_ENABLED=true`, `OAUTH_NF_INSTANCE_ID={id}`, `OAUTH_NF_TYPE=AF` (and `OAUTH_NRF_URL` if the NRF is not `NRF_BASE_URL`).

`test/e2e/start-core.sh` automates exactly these steps for the end-to-end test. Scopes that differ from the URL prefix are mapped per NF (`ScopeOverrides`): SMF `/upi/v1` → `nsmf-oam`, NEF `/3gpp-pfd-management/v1` → `nnef-pfdmanagement`.

Known limitation: `pcf_am_policy_get` cannot be used while OAuth2 is enforced. The PCF protects `/npcf-oam` with scope `npcf-oam` but its configuration validator rejects `npcf-oam` in `serviceList`, so the NRF never issues it.

## Error format

Successful calls return the SBI JSON body unchanged (`{}` for an empty 2xx body). Errors set `isError: true`:

```json
{"error": true, "code": "AMF_API_ERROR", "status": 404, "detail": "CONTEXT_NOT_FOUND",
 "endpoint": "/namf-oam/v1/registered-ue-context/imsi-208930000000001", "method": "GET"}
```

| `code` | Meaning |
|---|---|
| `<NF>_API_ERROR` | The SBI call failed; `status` is the HTTP status or `0` when no response was received (connection, TLS, OAuth2 token, response size). |
| `INVALID_ARGUMENT` | A required argument is missing; no SBI call was made. |
| `TOOL_ERROR` | Any other failure. |

## Repository layout

```
cmd/free5gc-mcp/      entry point
internal/app/         configuration, bearer auth, read-only filter, HTTP server
internal/sbi/         SBI client: path validation, size limit, NRF OAuth2 tokens
internal/toolutil/    error payloads shared by all tools
internal/nf/<nf>/     tools of one NF (+ tools_test.go: expected SBI route of every tool)
internal/nf/nftest/   shared tool test harness
deploy/k8s/           kustomize base + overlays (minikube, prod)
deploy/compose/       docker compose example
test/e2e/             free5gc v4.x core + free5gc-mcp in one pod, end-to-end test
```

## Development

Go 1.26 (the module requires `go 1.26.2`):

```bash
make build    # bin/free5gc-mcp
make test     # go test -race ./...
make lint     # golangci-lint v2.11.4 with free5gc's AMF .golangci.yml
```

The tool tests run every tool against an `httptest` SBI and check the exact method, path and query (`internal/nf/<nf>/tools_test.go`), argument escaping, missing-argument handling, the error payload and annotations. `internal/sbi` covers path validation, limits and OAuth2 (token requests, caching, scope mapping); `internal/app` covers authentication, read-only mode and NF configuration.

## Deployment

**Docker Compose:** see [deploy/compose](deploy/compose/).

**Kubernetes** (kustomize):

```bash
make auth-secret                              # Secret free5gc-mcp-auth with a random client token
kubectl apply -k deploy/k8s/overlays/minikube # or overlays/prod
kubectl -n free5gc-mcp get secret free5gc-mcp-auth -o jsonpath='{.data.token}' | base64 -d
kubectl label namespace <client-namespace> free5gc-mcp/access=allowed
```

NF URLs live in the `free5gc-mcp-config` ConfigMap (set by the overlay); static SBI tokens and `OAUTH_*` values go into the optional Secret `free5gc-mcp-sbi`. `make deploy-minikube` builds the image, loads it into minikube and applies the minikube overlay (towards5gs Helm chart service names).

## End-to-end test

`test/e2e` runs free5gc's own NFs (built from a free5gc checkout, stock `config/`, MongoDB, no UPF) and free5gc-mcp as a sidecar in one pod, seeds a test subscriber and calls all 56 tools, once with NRF OAuth2 disabled and once enabled:

```bash
make e2e-images FREE5GC_DIR=/path/to/free5gc   # free5gc checkout with NF submodules
make e2e                                       # reports in test/e2e/out/
```

A tool passes when its request reaches the real free5gc handler: 25 tools must return data, the others must get a ProblemDetails answer from the NF. `404 page not found`, `501` and transport errors fail the run.

In the OAuth2-disabled pass, `test/e2e/functional.py` then creates real resources through the NFs' SBI APIs (NRF profile, UDM registrations, PCF policies and app session, BSF bindings, NSSF availability, NEF traffic influence and PFDs, CHF charging session) and checks that 49 tools return or delete them. Seven AMF/SMF UE-context tools need a gNB, UE and UPF and are skipped. See [docs/test-report.md](docs/test-report.md).

## Tool reference

Generated from `tools/list`; path placeholders are tool parameters.

### AMF (5 tools)

| Tool | SBI call | Parameters (`?` = optional) | Access | Purpose |
|---|---|---|---|---|
| `amf_n1n2_message_status_get` | `GET /namf-comm/v1/ue-contexts/{ue_context_id}/n1-n2-messages/{n1n2_message_id}` | `n1n2_message_id`, `ue_context_id` | read | Returns the delivery status of an N1N2 message transfer previously requested by another NF (e.g. the SMF) |
| `amf_ue_context_get` | `GET /namf-mt/v1/ue-contexts/{ue_context_id}` | `ue_context_id`, `info_class`? | read | Returns domain selection info for a UE by ueContextId (SUPI, GUTI, or TMSI) |
| `amf_ue_context_release` | `POST /namf-comm/v1/ue-contexts/{ue_context_id}/release` | `body`, `ue_context_id` | **write, destructive** | Namf_Communication UEContextRelease (TS 29.518): deletes the UE context held by this AMF, as done by the old AMF after an inter-AMF mobility procedure |
| `amf_ue_get` | `GET /namf-oam/v1/registered-ue-context/{supi}` | `supi` | read | Returns the AMF context for a specific UE identified by SUPI (e.g. 'imsi-001010000000001') |
| `amf_ue_list` | `GET /namf-oam/v1/registered-ue-context` | — | read | Lists all UEs currently registered with this AMF |

### SMF (4 tools)

| Tool | SBI call | Parameters (`?` = optional) | Access | Purpose |
|---|---|---|---|---|
| `smf_sm_context_release` | `POST /nsmf-pdusession/v1/sm-contexts/{sm_context_ref}/release` | `sm_context_ref`, `body`? | **write, destructive** | Releases an SM context, terminating the corresponding PDU session |
| `smf_ue_pdu_session_info_get` | `GET /nsmf-oam/v1/ue-pdu-session-info/{sm_context_ref}` | `sm_context_ref` | read | Returns PDU session info for a specific SM context identified by smContextRef |
| `smf_up_nodes_links_list` | `GET /upi/v1/upNodesLinks` | — | read | Returns the current user plane topology as seen by the SMF: all UPF nodes (AN, UPF, PSA) and the N9 links between them |
| `smf_user_plane_info_get` | `GET /nsmf-oam/v1/user-plane-info/` | — | read | Returns the SMF user plane topology: all UPF nodes with their node IDs, interfaces (N3/N9/N6), DNN configurations, and the links between them |

### NRF (4 tools)

| Tool | SBI call | Parameters (`?` = optional) | Access | Purpose |
|---|---|---|---|---|
| `nrf_nf_discover` | `GET /nnrf-disc/v1/nf-instances` | `requester_nf_type`, `target_nf_type`, `snssais`?, `supi`? | read | Discovers NF instances registered in the NRF matching the given criteria. target_nf_type and requester_nf_type are required by the NRF |
| `nrf_nf_instance_deregister` | `DELETE /nnrf-nfm/v1/nf-instances/{nf_instance_id}` | `nf_instance_id` | **write, destructive** | Deregisters an NF instance from the NRF |
| `nrf_nf_instance_get` | `GET /nnrf-nfm/v1/nf-instances/{nf_instance_id}` | `nf_instance_id` | read | Returns the NFProfile of a specific NF instance by its UUID |
| `nrf_nf_instances_list` | `GET /nnrf-nfm/v1/nf-instances` | `limit`?, `nf_type`? | read | Lists NF instances registered in the NRF, optionally filtered by NF type |

### PCF (6 tools)

| Tool | SBI call | Parameters (`?` = optional) | Access | Purpose |
|---|---|---|---|---|
| `pcf_am_policy_association_get` | `GET /npcf-am-policy-control/v1/policies/{pol_asso_id}` | `pol_asso_id` | read | Returns the AM policy association for a given policy association ID |
| `pcf_am_policy_get` | `GET /npcf-oam/v1/am-policy/{supi}` | `supi` | read | Returns the Access and Mobility (AM) policy for a UE identified by SUPI |
| `pcf_app_session_delete` | `POST /npcf-policyauthorization/v1/app-sessions/{app_session_id}/delete` | `app_session_id`, `body`? | **write, destructive** | Deletes an application session context at the PCF |
| `pcf_app_session_get` | `GET /npcf-policyauthorization/v1/app-sessions/{app_session_id}` | `app_session_id` | read | Returns an application session context from the PCF |
| `pcf_sm_policy_delete` | `POST /npcf-smpolicycontrol/v1/sm-policies/{sm_policy_id}/delete` | `body`, `sm_policy_id` | **write, destructive** | Deletes an SM policy association at the PCF |
| `pcf_sm_policy_get` | `GET /npcf-smpolicycontrol/v1/sm-policies/{sm_policy_id}` | `sm_policy_id` | read | Returns the Session Management (SM) policy for a given SM policy ID |

### UDM (7 tools)

| Tool | SBI call | Parameters (`?` = optional) | Access | Purpose |
|---|---|---|---|---|
| `udm_am_data_get` | `GET /nudm-sdm/v2/{supi}/am-data` | `supi`, `plmn_id`? | read | Returns Access and Mobility (AM) subscription data for a UE |
| `udm_amf_3gpp_registration_get` | `GET /nudm-uecm/v1/{ue_id}/registrations/amf-3gpp-access` | `ue_id` | read | Returns the 3GPP AMF registration for a UE |
| `udm_nssai_get` | `GET /nudm-sdm/v2/{supi}/nssai` | `supi`, `plmn_id`? | read | Returns the subscribed Network Slice Selection Assistance Information (NSSAI) for a UE |
| `udm_sm_data_get` | `GET /nudm-sdm/v2/{supi}/sm-data` | `supi`, `dnn`?, `plmn_id`?, `single_nssai`? | read | Returns Session Management (SM) subscription data for a UE |
| `udm_smf_select_data_get` | `GET /nudm-sdm/v2/{supi}/smf-select-data` | `supi`, `plmn_id`? | read | Returns SMF selection subscription data for a UE |
| `udm_subscriber_data_get` | `GET /nudm-sdm/v2/{supi}` | `dataset_names`, `supi`, `plmn_id`? | read | Returns several subscription data sets for a UE identified by SUPI in one response (e.g. AM, SMF_SEL, SM, TRACE), as selected by dataset_names |
| `udm_ue_context_in_smf_get` | `GET /nudm-sdm/v2/{supi}/ue-context-in-smf-data` | `supi` | read | Returns the UE context in SMF data for a subscriber |

### UDR (12 tools)

| Tool | SBI call | Parameters (`?` = optional) | Access | Purpose |
|---|---|---|---|---|
| `udr_am_subscription_data_get` | `GET /nudr-dr/v2/subscription-data/{ue_id}/{serving_plmn_id}/provisioned-data/am-data` | `serving_plmn_id`, `ue_id` | read | Returns Access and Mobility provisioned subscription data for a UE from the UDR |
| `udr_auth_subscription_get` | `GET /nudr-dr/v2/subscription-data/{ue_id}/{serving_plmn_id}/authentication-subscription` | `serving_plmn_id`, `ue_id` | read | Returns the authentication subscription record for a UE from the UDR |
| `udr_bdt_policy_data_list` | `GET /nudr-dr/v2/policy-data/bdt-data` | — | read | Returns all Background Data Transfer (BDT) policy data from the UDR |
| `udr_influence_data_list` | `GET /nudr-dr/v2/application-data/influenceData` | — (filters: `dnns`, `snssais`, `supis`, `internal_group_ids`, `influence_ids`) | read | Returns Traffic Influence data stored in the UDR; free5gc returns `[]` without a filter |
| `udr_pfd_get` | `GET /nudr-dr/v2/application-data/pfds/{app_id}` | `app_id` | read | Returns Packet Flow Descriptions (PFDs) for a specific application from the UDR |
| `udr_pfds_list` | `GET /nudr-dr/v2/application-data/pfds` | `app_ids`? | read | Returns all Packet Flow Descriptions (PFDs) stored in the UDR |
| `udr_provisioned_data_get` | `GET /nudr-dr/v2/subscription-data/{ue_id}/{serving_plmn_id}/provisioned-data` | `serving_plmn_id`, `ue_id` | read | Returns all provisioned subscription data for a UE from the UDR |
| `udr_sm_subscription_data_get` | `GET /nudr-dr/v2/subscription-data/{ue_id}/{serving_plmn_id}/provisioned-data/sm-data` | `serving_plmn_id`, `ue_id` | read | Returns Session Management provisioned subscription data for a UE from the UDR |
| `udr_smf_registrations_get` | `GET /nudr-dr/v2/subscription-data/{ue_id}/{serving_plmn_id}/smf-registrations` | `serving_plmn_id`, `ue_id` | read | Returns the SMF PDU session registrations stored in the UDR for a UE |
| `udr_ue_am_policy_data_get` | `GET /nudr-dr/v2/policy-data/ues/{ue_id}/am-data` | `ue_id` | read | Returns the AM policy data stored in the UDR for a UE |
| `udr_ue_policy_set_get` | `GET /nudr-dr/v2/policy-data/ues/{ue_id}/ue-policy-set` | `ue_id` | read | Returns the UE policy set stored in the UDR for a UE |
| `udr_ue_sm_policy_data_get` | `GET /nudr-dr/v2/policy-data/ues/{ue_id}/sm-data` | `ue_id`, `snssai`, `dnn` | read | Returns the SM policy data stored in the UDR for a UE, S-NSSAI and DNN |

### AUSF (1 tools)

| Tool | SBI call | Parameters (`?` = optional) | Access | Purpose |
|---|---|---|---|---|
| `ausf_ue_auth_initiate` | `POST /nausf-auth/v1/ue-authentications` | `serving_network_name`, `supi_or_suci` | **write** | Initiates a 5G authentication procedure for a UE at the AUSF |

### NSSF (2 tools)

| Tool | SBI call | Parameters (`?` = optional) | Access | Purpose |
|---|---|---|---|---|
| `nssf_network_slice_info_get` | `GET /nnssf-nsselection/v2/network-slice-information` | `nf_id`, `nf_type`, `home_plmn_id`?, `slice_info_for_pdu_session`?, `slice_info_for_registration`?, `tai`? | read | Queries the NSSF for authorized network slice information |
| `nssf_nssai_availability_delete` | `DELETE /nnssf-nssaiavailability/v1/nssai-availability/{nf_id}` | `nf_id` | **write, destructive** | Removes the NSSAI availability registration for an NF instance from the NSSF |

### BSF (5 tools)

| Tool | SBI call | Parameters (`?` = optional) | Access | Purpose |
|---|---|---|---|---|
| `bsf_pcf_binding_delete` | `DELETE /nbsf-management/v1/pcfBindings/{binding_id}` | `binding_id` | **write, destructive** | Deletes a PCF session binding from the BSF |
| `bsf_pcf_binding_get` | `GET /nbsf-management/v1/pcfBindings/{binding_id}` | `binding_id` | read | Returns a specific PCF session binding by its binding ID |
| `bsf_pcf_bindings_list` | `GET /nbsf-management/v1/pcfBindings` | `dnn`?, `gpsi`?, `ipv4_addr`?, `ipv6_prefix`?, `mac_addr48`?, `snssai`?, `supi`? | read | Queries PCF session bindings stored in the BSF |
| `bsf_pcf_ue_binding_delete` | `DELETE /nbsf-management/v1/pcf-ue-bindings/{binding_id}` | `binding_id` | **write, destructive** | Deletes a PCF UE-level policy binding from the BSF |
| `bsf_pcf_ue_bindings_list` | `GET /nbsf-management/v1/pcf-ue-bindings` | `gpsi`?, `supi`? | read | Queries PCF UE-level policy bindings stored in the BSF |

### CHF (2 tools)

| Tool | SBI call | Parameters (`?` = optional) | Access | Purpose |
|---|---|---|---|---|
| `chf_charging_data_release` | `POST /nchf-convergedcharging/v3/chargingdata/{charging_data_ref}/release` | `charging_data_ref`, `body`? | **write, destructive** | Releases a converged (online/offline) charging data session at the CHF |
| `chf_charging_data_update` | `POST /nchf-convergedcharging/v3/chargingdata/{charging_data_ref}/update` | `body`, `charging_data_ref` | **write** | Sends an interim charging update to the CHF for an active converged charging session |

### NEF (8 tools)

| Tool | SBI call | Parameters (`?` = optional) | Access | Purpose |
|---|---|---|---|---|
| `nef_pfd_application_get` | `GET /nnef-pfdmanagement/v1/applications/{app_id}` | `app_id` | read | Returns PFD sets for a specific application from the NEF PFD store |
| `nef_pfd_applications_list` | `GET /nnef-pfdmanagement/v1/applications` | — | read | Lists all PFD (Packet Flow Description) applications stored in the NEF |
| `nef_pfd_transaction_delete` | `DELETE /3gpp-pfd-management/v1/{scs_as_id}/transactions/{trans_id}` | `scs_as_id`, `trans_id` | **write, destructive** | Deletes a PFD management transaction and all its application PFD sets from the NEF |
| `nef_pfd_transaction_get` | `GET /3gpp-pfd-management/v1/{scs_as_id}/transactions/{trans_id}` | `scs_as_id`, `trans_id` | read | Returns a specific PFD management transaction for an SCS/AS |
| `nef_pfd_transactions_list` | `GET /3gpp-pfd-management/v1/{scs_as_id}/transactions` | `scs_as_id` | read | Lists all PFD management transactions for an SCS/AS from the NEF |
| `nef_ti_subscription_delete` | `DELETE /3gpp-traffic-influence/v1/{af_id}/subscriptions/{sub_id}` | `af_id`, `sub_id` | **write, destructive** | Deletes a Traffic Influence subscription from the NEF |
| `nef_ti_subscription_get` | `GET /3gpp-traffic-influence/v1/{af_id}/subscriptions/{sub_id}` | `af_id`, `sub_id` | read | Returns a specific Traffic Influence subscription by AF ID and subscription ID |
| `nef_ti_subscriptions_list` | `GET /3gpp-traffic-influence/v1/{af_id}/subscriptions` | `af_id` | read | Lists all Traffic Influence (TI) subscriptions registered by an AF at the NEF |

## Not exposed

These SBI operations exist as routes in free5gc but return `501 Not Implemented` or a fixed placeholder, so no tool is provided for them:

| Operation | free5gc handler |
|---|---|
| AUSF `DELETE …/5g-aka-confirmation`, `DELETE …/eap-session` | `HTTPDelete5gAkaAuthenticationResult`, `HTTPDeleteEapAuthenticationResult` (501) |
| PCF `GET /npcf-ue-policy-control/v1/policies/{id}` | `HTTPReadIndividualUEPolicyAssociation` (501) |
| SMF `POST /pdu-sessions/{ref}/release`, `/retrieve`, `POST /sm-contexts/{ref}/retrieve` | `HTTPReleasePduSession`, `HTTPRetrievePduSession`, `HTTPRetrieveSmContext` (501) |
| UDM `GET /{ueId}/registrations`, `/registrations/smf-registrations[/{id}]` | `HandleGetRegistrations`, `HandleGetSmfRegistration`, `HandleRetrieveSmfRegistration` (501) |
| UDM `GET /nudm-mt/v1/{supi}` | `HandleQueryUeInfo` (501) |
| CHF `nchf-offlineonlycharging` update/release, `GET /recharging` | 501 / fixed string `"recharge"` |
| NRF bootstrapping | `HTTPBootstrappingInfoRequest` (501) |
| NSSF `GET /nssai-availability/{nfId}` | no such route (only PUT/PATCH/DELETE) |
| AMF `POST /ue-contexts/{id}/n1-n2-messages` | implemented, but N1/N2 content needs `multipart/related` binary parts a JSON tool cannot carry |

## Compatibility

The tools target the API versions of current free5gc (e.g. `nudm-sdm/v2`, `nudr-dr/v2`, `nnssf-nsselection/v2`). Older releases, such as the free5gc v3.0.x images of the towards5gs Helm chart, serve several services under other versions; there 21 of 41 configured tools work and the rest get `404 page not found` (details in the test report).

UDM SDM tools need `plmn_id` (e.g. `{"mcc":"208","mnc":"93"}`): free5gc looks subscription data up per serving PLMN and returns `DATA_NOT_FOUND` without it.

## License

Apache License 2.0, as free5gc.
