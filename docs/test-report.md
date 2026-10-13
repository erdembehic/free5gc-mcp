# Test report

**Date:** 2026-10-10 · **Version:** free5gc-mcp 1.1.0 (single module `github.com/erdembehic/free5gc-mcp`) · **Cluster:** minikube v1.37.0 (Kubernetes, containerd, kindnet)

## Summary

| Check | Result |
|---|---|
| `go build`, `go vet` | pass |
| golangci-lint v2.5.0 with free5gc's AMF `.golangci.yml` (incl. tests) | 0 issues |
| `go test -race ./...` (95 tests and sub-tests; every tool's route, escaping, required arguments, error payload, annotations; SBI client and OAuth2; auth, read-only mode, NF configuration) | pass |
| govulncheck (Go 1.26.9) | no vulnerabilities |
| E2E in minikube vs. free5gc v4.3.0, NRF OAuth2 **disabled** | **56/56 pass** |
| E2E in minikube vs. free5gc v4.3.0, NRF OAuth2 **enabled** | **55/56 pass**, 1 known free5gc limitation |
| Kustomize deployment in minikube vs. towards5gs chart | running; 21/41 tools work on free5gc v3.0.x (expected, older API versions) |
| Client auth / NetworkPolicy in minikube | 401 without token; policy enforced by kindnet |
| Re-run of non-passing cases | same results; causes confirmed (free5gc PCF validator, v3.0.x API versions, musl DNS in this node) |
| Docker Compose example | starts, `/health` 200, `/mcp` without token 401 |

## 1. End-to-end against free5gc v4.3.0 (minikube)

Setup (`test/e2e`, `make e2e-images e2e`): one pod in namespace `free5gc-e2e` with

- `mongo:6.0`,
- `free5gc-core:e2e` — NRF, AMF, SMF, UDR, PCF, UDM, NSSF, AUSF, CHF, NEF, BSF built with Go 1.26.9 from free5gc v4.3.0 (AMF/AUSF/NRF/NSSF/PCF/SMF/UDM v1.4.6, UDR v1.4.5, CHF/NEF v1.2.6, BSF v1.0.5), stock `config/` (127.0.0.x addresses), no UPF,
- `free5gc-mcp:e2e` as a sidecar (non-root, read-only root FS) with all 11 NFs configured,

plus test subscriber `imsi-208930000000001` (PLMN 208/93: AM, SM, SMF selection, authentication and AM policy data). The test calls all 56 tools through `kubectl port-forward`. Write tools are called with non-existent identifiers.

Pass criteria: the request reaches the real free5gc handler. 25 tools must return data; the others must get a ProblemDetails answer from the NF (no UE is attached, so contexts, sessions and policies do not exist). `404 page not found`, `501`, `5xx` and transport errors fail.

OAuth2 run: `oauth: true` in `nrfcfg.yaml`; the core start script registers AF `6b1c2c1e-…` in the NRF and writes `cert/af_<id>.pem`; free5gc-mcp runs with `OAUTH_ENABLED=true`. Verified inside the pod: a direct AMF call without a token returns 401, while all tools except `pcf_am_policy_get` succeed with NRF-issued tokens.

### OAuth2 disabled

OAuth2 off: 56 tools — PASS: 56

| Tool | Verdict | Observed | Note |
|---|---|---|---|
| `amf_n1n2_message_status_get` | PASS | 404 CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `amf_ue_context_get` | PASS | 404 CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `amf_ue_context_release` | PASS | 404 CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `amf_ue_get` | PASS | 404 CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `amf_ue_list` | PASS | 2xx | null |
| `ausf_ue_auth_initiate` | PASS | 2xx | {"authType":"5G_AKA","5gAuthData":{"rand":"02f85db7fb2080cc585b4304fc5e8435","hx |
| `bsf_pcf_binding_delete` | PASS | 404 RESOURCE_NOT_FOUND | ProblemDetails from the NF handler |
| `bsf_pcf_binding_get` | PASS | 404 RESOURCE_NOT_FOUND | ProblemDetails from the NF handler |
| `bsf_pcf_bindings_list` | PASS | 2xx | {} |
| `bsf_pcf_ue_binding_delete` | PASS | 404 RESOURCE_NOT_FOUND | ProblemDetails from the NF handler |
| `bsf_pcf_ue_bindings_list` | PASS | 2xx | [] |
| `chf_charging_data_release` | PASS | 400 {"status":400} | ProblemDetails from the NF handler |
| `chf_charging_data_update` | PASS | 400 {"status":400} | ProblemDetails from the NF handler |
| `nef_pfd_application_get` | PASS | 404 DATA_NOT_FOUND | ProblemDetails from the NF handler |
| `nef_pfd_applications_list` | PASS | 2xx | null |
| `nef_pfd_transaction_delete` | PASS | 404 AF not found | ProblemDetails from the NF handler |
| `nef_pfd_transaction_get` | PASS | 404 AF not found | ProblemDetails from the NF handler |
| `nef_pfd_transactions_list` | PASS | 404 Given AF is not existed | ProblemDetails from the NF handler |
| `nef_ti_subscription_delete` | PASS | 404 AF is not found | ProblemDetails from the NF handler |
| `nef_ti_subscription_get` | PASS | 404 AF is not found | ProblemDetails from the NF handler |
| `nef_ti_subscriptions_list` | PASS | 404 AF is not found | ProblemDetails from the NF handler |
| `nrf_nf_discover` | PASS | 2xx | {"validityPeriod":100,"nfInstances":[{"nfInstanceId":"7ae70361-9ce1-4d12-a9d3-ff |
| `nrf_nf_instance_deregister` | PASS | 404 RESOURCE_URI_STRUCTURE_NOT_FOUND | ProblemDetails from the NF handler |
| `nrf_nf_instance_get` | PASS | 404 Mongoapi not found | ProblemDetails from the NF handler |
| `nrf_nf_instances_list` | PASS | 2xx | {"nfType":"AMF","_link":{"item":[{"href":"http://127.0.0.10:8000/nnrf-nfm/v1/nf- |
| `nssf_network_slice_info_get` | PASS | 2xx | {} |
| `nssf_nssai_availability_delete` | PASS | 404 AMF ID '00000000-0000-4000-8000-000000000000' does not exist | ProblemDetails from the NF handler |
| `pcf_am_policy_association_get` | PASS | 404 CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `pcf_am_policy_get` | PASS | 404 CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `pcf_app_session_delete` | PASS | 404 APPLICATION_SESSION_CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `pcf_app_session_get` | PASS | 404 APPLICATION_SESSION_CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `pcf_sm_policy_delete` | PASS | 404 CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `pcf_sm_policy_get` | PASS | 404 CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `smf_sm_context_release` | PASS | 404 {"jsonData":{"error":{"type":"Resource Not Found","title":"SMContext R | ProblemDetails from the NF handler |
| `smf_ue_pdu_session_info_get` | PASS | 404 null | ProblemDetails from the NF handler |
| `smf_up_nodes_links_list` | PASS | 2xx | {"upNodes":{"UPF":{"type":"UPF","nodeID":"127.0.0.8","addr":"","anIP":"","dnn":" |
| `smf_user_plane_info_get` | PASS | 2xx | {"upNodes":{"UPF":{"type":"UPF","nodeID":"127.0.0.8","addr":"127.0.0.8","anIP":" |
| `udm_am_data_get` | PASS | 2xx | {"gpsis":["msisdn-0900000000"],"subscribedUeAmbr":{"uplink":"1 Gbps","downlink": |
| `udm_amf_3gpp_registration_get` | PASS | 404 DATA_NOT_FOUND | ProblemDetails from the NF handler |
| `udm_nssai_get` | PASS | 2xx | {"defaultSingleNssais":[{"sst":1,"sd":"010203"}]} |
| `udm_sm_data_get` | PASS | 2xx | [{"singleNssai":{"sst":1,"sd":"010203"},"dnnConfigurations":{"internet":{"pduSes |
| `udm_smf_select_data_get` | PASS | 2xx | {"subscribedSnssaiInfos":{"01010203":{"dnnInfos":[{"dnn":"internet"}]}}} |
| `udm_subscriber_data_get` | PASS | 2xx | {"amData":{"gpsis":["msisdn-0900000000"],"subscribedUeAmbr":{"uplink":"1 Gbps"," |
| `udm_ue_context_in_smf_get` | PASS | 2xx | {} |
| `udr_am_subscription_data_get` | PASS | 2xx | {"gpsis":["msisdn-0900000000"],"nssai":{"defaultSingleNssais":[{"sd":"010203","s |
| `udr_auth_subscription_get` | PASS | 2xx | {"authenticationManagementField":"8000","authenticationMethod":"5G_AKA","encOpcK |
| `udr_bdt_policy_data_list` | PASS | 2xx | null |
| `udr_influence_data_list` | PASS | 2xx | [] |
| `udr_pfd_get` | PASS | 404 DATA_NOT_FOUND | ProblemDetails from the NF handler |
| `udr_pfds_list` | PASS | 2xx | null |
| `udr_provisioned_data_get` | PASS | 2xx | {"amData":{"gpsis":["msisdn-0900000000"],"subscribedUeAmbr":{"uplink":"1 Gbps"," |
| `udr_sm_subscription_data_get` | PASS | 2xx | [{"singleNssai":{"sst":1,"sd":"010203"},"dnnConfigurations":{"internet":{"pduSes |
| `udr_smf_registrations_get` | PASS | 2xx | null |
| `udr_ue_am_policy_data_get` | PASS | 2xx | {"subscCats":["free5gc"],"ueId":"imsi-208930000000001"} |
| `udr_ue_policy_set_get` | PASS | 404 DATA_NOT_FOUND | ProblemDetails from the NF handler |
| `udr_ue_sm_policy_data_get` | PASS | 404 DATA_NOT_FOUND | ProblemDetails from the NF handler |

### OAuth2 enabled

OAuth2 on: 56 tools — KNOWN: 1, PASS: 55

| Tool | Verdict | Observed | Note |
|---|---|---|---|
| `amf_n1n2_message_status_get` | PASS | 404 CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `amf_ue_context_get` | PASS | 404 CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `amf_ue_context_release` | PASS | 404 CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `amf_ue_get` | PASS | 404 CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `amf_ue_list` | PASS | 2xx | null |
| `ausf_ue_auth_initiate` | PASS | 2xx | {"authType":"5G_AKA","5gAuthData":{"rand":"26fc6233a1a9913feb49df10a3783bb8","hx |
| `bsf_pcf_binding_delete` | PASS | 404 RESOURCE_NOT_FOUND | ProblemDetails from the NF handler |
| `bsf_pcf_binding_get` | PASS | 404 RESOURCE_NOT_FOUND | ProblemDetails from the NF handler |
| `bsf_pcf_bindings_list` | PASS | 2xx | {} |
| `bsf_pcf_ue_binding_delete` | PASS | 404 RESOURCE_NOT_FOUND | ProblemDetails from the NF handler |
| `bsf_pcf_ue_bindings_list` | PASS | 2xx | [] |
| `chf_charging_data_release` | PASS | 400 {"status":400} | ProblemDetails from the NF handler |
| `chf_charging_data_update` | PASS | 400 {"status":400} | ProblemDetails from the NF handler |
| `nef_pfd_application_get` | PASS | 404 DATA_NOT_FOUND | ProblemDetails from the NF handler |
| `nef_pfd_applications_list` | PASS | 2xx | null |
| `nef_pfd_transaction_delete` | PASS | 404 AF not found | ProblemDetails from the NF handler |
| `nef_pfd_transaction_get` | PASS | 404 AF not found | ProblemDetails from the NF handler |
| `nef_pfd_transactions_list` | PASS | 404 Given AF is not existed | ProblemDetails from the NF handler |
| `nef_ti_subscription_delete` | PASS | 404 AF is not found | ProblemDetails from the NF handler |
| `nef_ti_subscription_get` | PASS | 404 AF is not found | ProblemDetails from the NF handler |
| `nef_ti_subscriptions_list` | PASS | 404 AF is not found | ProblemDetails from the NF handler |
| `nrf_nf_discover` | PASS | 2xx | {"validityPeriod":100,"nfInstances":[{"nfInstanceId":"379c4aba-46fb-47dd-881f-c6 |
| `nrf_nf_instance_deregister` | PASS | 404 RESOURCE_URI_STRUCTURE_NOT_FOUND | ProblemDetails from the NF handler |
| `nrf_nf_instance_get` | PASS | 404 Mongoapi not found | ProblemDetails from the NF handler |
| `nrf_nf_instances_list` | PASS | 2xx | {"nfType":"AMF","_link":{"item":[{"href":"http://127.0.0.10:8000/nnrf-nfm/v1/nf- |
| `nssf_network_slice_info_get` | PASS | 2xx | {} |
| `nssf_nssai_availability_delete` | PASS | 404 AMF ID '00000000-0000-4000-8000-000000000000' does not exist | ProblemDetails from the NF handler |
| `pcf_am_policy_association_get` | PASS | 404 CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `pcf_am_policy_get` | KNOWN | 0 oauth2: NRF refused token for scope "npcf-oam": 400 invalid_scope | free5gc PCF cannot advertise npcf-oam |
| `pcf_app_session_delete` | PASS | 404 APPLICATION_SESSION_CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `pcf_app_session_get` | PASS | 404 APPLICATION_SESSION_CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `pcf_sm_policy_delete` | PASS | 404 CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `pcf_sm_policy_get` | PASS | 404 CONTEXT_NOT_FOUND | ProblemDetails from the NF handler |
| `smf_sm_context_release` | PASS | 404 {"jsonData":{"error":{"type":"Resource Not Found","title":"SMContext R | ProblemDetails from the NF handler |
| `smf_ue_pdu_session_info_get` | PASS | 404 null | ProblemDetails from the NF handler |
| `smf_up_nodes_links_list` | PASS | 2xx | {"upNodes":{"UPF":{"type":"UPF","nodeID":"127.0.0.8","addr":"","anIP":"","dnn":" |
| `smf_user_plane_info_get` | PASS | 2xx | {"upNodes":{"UPF":{"type":"UPF","nodeID":"127.0.0.8","addr":"127.0.0.8","anIP":" |
| `udm_am_data_get` | PASS | 2xx | {"gpsis":["msisdn-0900000000"],"subscribedUeAmbr":{"uplink":"1 Gbps","downlink": |
| `udm_amf_3gpp_registration_get` | PASS | 404 DATA_NOT_FOUND | ProblemDetails from the NF handler |
| `udm_nssai_get` | PASS | 2xx | {"defaultSingleNssais":[{"sst":1,"sd":"010203"}]} |
| `udm_sm_data_get` | PASS | 2xx | [{"singleNssai":{"sst":1,"sd":"010203"},"dnnConfigurations":{"internet":{"pduSes |
| `udm_smf_select_data_get` | PASS | 2xx | {"subscribedSnssaiInfos":{"01010203":{"dnnInfos":[{"dnn":"internet"}]}}} |
| `udm_subscriber_data_get` | PASS | 2xx | {"amData":{"gpsis":["msisdn-0900000000"],"subscribedUeAmbr":{"uplink":"1 Gbps"," |
| `udm_ue_context_in_smf_get` | PASS | 2xx | {} |
| `udr_am_subscription_data_get` | PASS | 2xx | {"gpsis":["msisdn-0900000000"],"nssai":{"defaultSingleNssais":[{"sd":"010203","s |
| `udr_auth_subscription_get` | PASS | 2xx | {"authenticationManagementField":"8000","authenticationMethod":"5G_AKA","encOpcK |
| `udr_bdt_policy_data_list` | PASS | 2xx | null |
| `udr_influence_data_list` | PASS | 2xx | [] |
| `udr_pfd_get` | PASS | 404 DATA_NOT_FOUND | ProblemDetails from the NF handler |
| `udr_pfds_list` | PASS | 2xx | null |
| `udr_provisioned_data_get` | PASS | 2xx | {"amData":{"gpsis":["msisdn-0900000000"],"subscribedUeAmbr":{"uplink":"1 Gbps"," |
| `udr_sm_subscription_data_get` | PASS | 2xx | [{"singleNssai":{"sst":1,"sd":"010203"},"dnnConfigurations":{"internet":{"pduSes |
| `udr_smf_registrations_get` | PASS | 2xx | null |
| `udr_ue_am_policy_data_get` | PASS | 2xx | {"subscCats":["free5gc"],"ueId":"imsi-208930000000001"} |
| `udr_ue_policy_set_get` | PASS | 404 DATA_NOT_FOUND | ProblemDetails from the NF handler |
| `udr_ue_sm_policy_data_get` | PASS | 404 DATA_NOT_FOUND | ProblemDetails from the NF handler |

`ausf_ue_auth_initiate` runs AUSF → UDM → UDR and returns a 5G-AKA vector in both runs. The two CHF `400` answers come from the deliberately empty `ChargingDataRequest`.

## 2. Kustomize deployment against the towards5gs chart (minikube)

`make deploy-minikube` replaced the previous 12 per-NF deployments in namespace `free5gc-mcp` with the single `free5gc-mcp` Deployment (ConfigMap with the towards5gs service URLs, existing `free5gc-mcp-auth` Secret, NetworkPolicy). The pod became ready; `/health` reports `AMF, SMF, NRF, PCF, UDM, UDR, AUSF, NSSF`; `/mcp` without a token returns 401.

The towards5gs chart runs free5gc v3.0.x, which serves UDM SDM, UDR and NSSF selection under older API versions and has no SMF `user-plane-info` endpoint, so 20 tools get `404 page not found` there. 21 tools reach a handler (5 return data, 16 return ProblemDetails). A re-run gave the same result; probing the chart's NFs directly confirms the cause:

| Request against towards5gs | Result |
|---|---|
| `GET /nudm-sdm/v2/{supi}/am-data` / `GET /nudm-sdm/v1/{supi}/am-data` | 404 page not found / ProblemDetails `DATA_NOT_FOUND` |
| `GET /nudr-dr/v2/policy-data/bdt-data` / `…/v1/…` | 404 page not found / 200 |
| `GET /nnssf-nsselection/v2/network-slice-information` / `…/v1/…` | 404 page not found / handler (500 without parameters) |
| `GET /nsmf-oam/v1/user-plane-info/` | 404 page not found (endpoint added in later free5gc) |


| Tool | Result on towards5gs (free5gc v3.0.x) |
|---|---|
| `amf_n1n2_message_status_get` | NF 404 CONTEXT_NOT_FOUND |
| `amf_ue_context_get` | NF 404 CONTEXT_NOT_FOUND |
| `amf_ue_context_release` | NF 404 CONTEXT_NOT_FOUND |
| `amf_ue_get` | NF 404 CONTEXT_NOT_FOUND |
| `amf_ue_list` | 2xx |
| `ausf_ue_auth_initiate` | NF 403 AV_GENERATION_PROBLEM |
| `nrf_nf_discover` | 2xx |
| `nrf_nf_instance_deregister` | NF 404 RESOURCE_URI_STRUCTURE_NOT_FOUND |
| `nrf_nf_instance_get` | NF 404 UNSPECIFIED |
| `nrf_nf_instances_list` | 2xx |
| `nssf_network_slice_info_get` | no route (404 page not found) |
| `nssf_nssai_availability_delete` | NF 500 |
| `pcf_am_policy_association_get` | NF 404 CONTEXT_NOT_FOUND |
| `pcf_am_policy_get` | NF 404 CONTEXT_NOT_FOUND |
| `pcf_app_session_delete` | NF 404 APPLICATION_SESSION_CONTEXT_NOT_FOUND |
| `pcf_app_session_get` | NF 404 APPLICATION_SESSION_CONTEXT_NOT_FOUND |
| `pcf_sm_policy_delete` | NF 404 CONTEXT_NOT_FOUND |
| `pcf_sm_policy_get` | NF 404 CONTEXT_NOT_FOUND |
| `smf_sm_context_release` | 2xx |
| `smf_ue_pdu_session_info_get` | NF 404 null |
| `smf_up_nodes_links_list` | 2xx |
| `smf_user_plane_info_get` | no route (404 page not found) |
| `udm_am_data_get` | no route (404 page not found) |
| `udm_amf_3gpp_registration_get` | NF 404 DATA_NOT_FOUND |
| `udm_nssai_get` | no route (404 page not found) |
| `udm_sm_data_get` | no route (404 page not found) |
| `udm_smf_select_data_get` | no route (404 page not found) |
| `udm_subscriber_data_get` | no route (404 page not found) |
| `udm_ue_context_in_smf_get` | no route (404 page not found) |
| `udr_am_subscription_data_get` | no route (404 page not found) |
| `udr_auth_subscription_get` | no route (404 page not found) |
| `udr_bdt_policy_data_list` | no route (404 page not found) |
| `udr_influence_data_list` | no route (404 page not found) |
| `udr_pfd_get` | no route (404 page not found) |
| `udr_pfds_list` | no route (404 page not found) |
| `udr_provisioned_data_get` | no route (404 page not found) |
| `udr_sm_subscription_data_get` | no route (404 page not found) |
| `udr_smf_registrations_get` | no route (404 page not found) |
| `udr_ue_am_policy_data_get` | no route (404 page not found) |
| `udr_ue_policy_set_get` | no route (404 page not found) |
| `udr_ue_sm_policy_data_get` | no route (404 page not found) |

## 3. NetworkPolicy (kindnet)

Probe pods with `curl` against the free5gc-mcp pod:

| Source | Result |
|---|---|
| pod in `free5gc-mcp` | 200 |
| pod in `default` (no label), pod IP | blocked (200 with the policy removed) |
| pod in a namespace labelled `free5gc-mcp/access=allowed`, pod IP | 200 |
| same, Service ClusterIP | 200 |

Environment note: from an alpine (musl) pod in another namespace, the name forms behave as follows (re-run with the policy in place, labelled namespace):

| Name | Result |
|---|---|
| `free5gc-mcp.free5gc-mcp` | 200 |
| `free5gc-mcp.free5gc-mcp.svc` | 200 |
| `free5gc-mcp.free5gc-mcp.svc.cluster.local` | fails (musl only) |
| `free5gc-mcp.free5gc-mcp.svc.cluster.local.` | 200 |

The failure comes from the host search domain `hgw.local` that this minikube node inherits, combined with musl's resolver; a glibc pod (`mongo:6.0`) resolves the same name. It also happens with the policy removed and for other services (e.g. the towards5gs NRF), so it is unrelated to free5gc-mcp. Clients should use `free5gc-mcp.free5gc-mcp` or the trailing-dot FQDN.

## Known limitations

- `pcf_am_policy_get` with OAuth2 (re-run: unchanged). The PCF OAM route group checks scope `npcf-oam` (`internal/sbi/server.go`), `oauth.VerifyOAuth` requires that exact service name in the token scope, but the PCF config validator (`pkg/factory/config.go`) only accepts the seven `npcf-*` services without `npcf-oam`, so the PCF never advertises it and the NRF answers `invalid_scope`. This needs a free5gc change (allow `npcf-oam` in the validator, or exempt the OAM group); nothing on the MCP side can obtain such a token.
- OAuth2 needs the consumer NF to be registered in the NRF and its certificate in the NRF cert directory (operator setup; automated only in the e2e core).
- No UPF tools (go-upf has no management API).
- free5gc v3.0.x (towards5gs) uses older API versions for several services.
