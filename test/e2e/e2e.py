#!/usr/bin/env python3
"""Calls every free5gc-mcp tool against a running free5gc core and checks the outcome.

A tool passes when its request reaches the real free5gc handler: tools in EXPECT_OK must
succeed, all others must get a ProblemDetails answer from the NF (the test core has no
attached UE or PDU session). "404 page not found", 501 and transport errors fail.

Usage: e2e.py --url http://127.0.0.1:9000/mcp --token TOKEN --mode off|on [--out report.md]
"""
import argparse
import json
import sys
import urllib.request

SUPI, PLMN = "imsi-208930000000001", "20893"
PLMN_JSON = '{"mcc":"208","mnc":"93"}'
UUID0 = "00000000-0000-4000-8000-000000000000"

ARGS = {
    "amf_n1n2_message_status_get": {"ue_context_id": SUPI, "n1n2_message_id": "1"},
    "amf_ue_context_get": {"ue_context_id": SUPI},
    "amf_ue_context_release": {"ue_context_id": SUPI, "body": {"ngapCause": {"group": 0, "value": 0}}},
    "amf_ue_get": {"supi": SUPI},
    "amf_ue_list": {},
    "ausf_ue_auth_initiate": {"supi_or_suci": SUPI, "serving_network_name": "5G:mnc093.mcc208.3gppnetwork.org"},
    "bsf_pcf_bindings_list": {"ipv4_addr": "10.60.0.1"},
    "bsf_pcf_binding_get": {"binding_id": "x"},
    "bsf_pcf_binding_delete": {"binding_id": "x"},
    "bsf_pcf_ue_bindings_list": {"supi": SUPI},
    "bsf_pcf_ue_binding_delete": {"binding_id": "x"},
    "chf_charging_data_update": {"charging_data_ref": "1", "body": {}},
    "chf_charging_data_release": {"charging_data_ref": "1", "body": {}},
    "nef_pfd_applications_list": {},
    "nef_pfd_application_get": {"app_id": "app1"},
    "nef_pfd_transactions_list": {"scs_as_id": "af1"},
    "nef_pfd_transaction_get": {"scs_as_id": "af1", "trans_id": "1"},
    "nef_pfd_transaction_delete": {"scs_as_id": "af1", "trans_id": "1"},
    "nef_ti_subscriptions_list": {"af_id": "af1"},
    "nef_ti_subscription_get": {"af_id": "af1", "sub_id": "1"},
    "nef_ti_subscription_delete": {"af_id": "af1", "sub_id": "1"},
    "nrf_nf_instances_list": {"nf_type": "AMF"},
    "nrf_nf_instance_get": {"nf_instance_id": UUID0},
    "nrf_nf_instance_deregister": {"nf_instance_id": UUID0},
    "nrf_nf_discover": {"target_nf_type": "AMF", "requester_nf_type": "SMF"},
    "nssf_network_slice_info_get": {
        "nf_type": "AMF", "nf_id": UUID0, "home_plmn_id": PLMN_JSON,
        "slice_info_for_registration":
            '{"subscribedNssai":[{"subscribedSnssai":{"sst":1,"sd":"010203"},"defaultIndication":true}]}',
    },
    "nssf_nssai_availability_delete": {"nf_id": UUID0},
    "pcf_am_policy_association_get": {"pol_asso_id": "x"},
    "pcf_am_policy_get": {"supi": SUPI},
    "pcf_sm_policy_get": {"sm_policy_id": "x"},
    "pcf_sm_policy_delete": {"sm_policy_id": "x", "body": {}},
    "pcf_app_session_get": {"app_session_id": "x"},
    "pcf_app_session_delete": {"app_session_id": "x", "body": {}},
    "smf_ue_pdu_session_info_get": {"sm_context_ref": "x"},
    "smf_user_plane_info_get": {},
    "smf_up_nodes_links_list": {},
    "smf_sm_context_release": {"sm_context_ref": "x"},
    "udm_subscriber_data_get": {"supi": SUPI, "dataset_names": "AM,SMF_SEL", "plmn_id": PLMN_JSON},
    "udm_am_data_get": {"supi": SUPI, "plmn_id": PLMN_JSON},
    "udm_sm_data_get": {"supi": SUPI, "plmn_id": PLMN_JSON, "single_nssai": '{"sst":1,"sd":"010203"}',
                        "dnn": "internet"},
    "udm_nssai_get": {"supi": SUPI, "plmn_id": PLMN_JSON},
    "udm_smf_select_data_get": {"supi": SUPI, "plmn_id": PLMN_JSON},
    "udm_ue_context_in_smf_get": {"supi": SUPI},
    "udm_amf_3gpp_registration_get": {"ue_id": SUPI},
    "udr_pfds_list": {},
    "udr_pfd_get": {"app_id": "app1"},
    "udr_influence_data_list": {"supis": SUPI},
    "udr_ue_am_policy_data_get": {"ue_id": SUPI},
    "udr_ue_sm_policy_data_get": {"ue_id": SUPI, "snssai": '{"sst":1,"sd":"010203"}', "dnn": "internet"},
    "udr_ue_policy_set_get": {"ue_id": SUPI},
    "udr_bdt_policy_data_list": {},
    "udr_provisioned_data_get": {"ue_id": SUPI, "serving_plmn_id": PLMN},
    "udr_am_subscription_data_get": {"ue_id": SUPI, "serving_plmn_id": PLMN},
    "udr_sm_subscription_data_get": {"ue_id": SUPI, "serving_plmn_id": PLMN},
    "udr_auth_subscription_get": {"ue_id": SUPI, "serving_plmn_id": PLMN},
    "udr_smf_registrations_get": {"ue_id": SUPI, "serving_plmn_id": PLMN},
}

EXPECT_OK = {
    "amf_ue_list", "ausf_ue_auth_initiate", "bsf_pcf_bindings_list", "bsf_pcf_ue_bindings_list",
    "nef_pfd_applications_list", "nrf_nf_discover", "nrf_nf_instances_list", "nssf_network_slice_info_get",
    "smf_up_nodes_links_list", "smf_user_plane_info_get", "udm_am_data_get", "udm_nssai_get",
    "udm_sm_data_get", "udm_smf_select_data_get", "udm_subscriber_data_get", "udm_ue_context_in_smf_get",
    "udr_am_subscription_data_get", "udr_auth_subscription_get", "udr_bdt_policy_data_list",
    "udr_influence_data_list", "udr_pfds_list", "udr_provisioned_data_get", "udr_sm_subscription_data_get",
    "udr_smf_registrations_get", "udr_ue_am_policy_data_get",
}

# Known free5gc limitation: PCF guards /npcf-oam with scope npcf-oam but cannot advertise it.
KNOWN_OAUTH_FAILURES = {"pcf_am_policy_get"}


def rpc(url, token, method, params=None):
    body = {"jsonrpc": "2.0", "id": 1, "method": method}
    if params is not None:
        body["params"] = params
    req = urllib.request.Request(url, json.dumps(body).encode(), {
        "Content-Type": "application/json", "Accept": "application/json, text/event-stream",
        "Authorization": "Bearer " + token})
    with urllib.request.urlopen(req, timeout=30) as r:
        return json.loads(r.read())


def classify(name, res, mode):
    text = res["content"][0]["text"]
    if not res.get("isError"):
        return ("PASS" if name in EXPECT_OK else "PASS (2xx)"), "2xx", text[:80]
    err = json.loads(text)
    status, detail = err.get("status"), str(err.get("detail"))
    observed = f"{status} {detail[:70]}"
    if mode == "on" and name in KNOWN_OAUTH_FAILURES and "invalid_scope" in detail:
        return "KNOWN", observed, "free5gc PCF cannot advertise npcf-oam"
    if detail.startswith("404 page not found") or status in (0, 501) or (status or 0) >= 500:
        return "FAIL", observed, "request did not reach a working handler"
    if name in EXPECT_OK:
        return "FAIL", observed, "expected a successful response"
    return "PASS", observed, "ProblemDetails from the NF handler"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--url", required=True)
    ap.add_argument("--token", required=True)
    ap.add_argument("--mode", choices=["off", "on"], required=True)
    ap.add_argument("--out")
    a = ap.parse_args()

    tools = sorted(t["name"] for t in rpc(a.url, a.token, "tools/list")["result"]["tools"])
    if set(tools) != set(ARGS):
        sys.exit(f"tool set mismatch: missing args {set(tools) - set(ARGS)}, stale args {set(ARGS) - set(tools)}")

    rows, counts = [], {}
    for name in tools:
        res = rpc(a.url, a.token, "tools/call", {"name": name, "arguments": ARGS[name]})["result"]
        verdict, observed, note = classify(name, res, a.mode)
        counts[verdict] = counts.get(verdict, 0) + 1
        rows.append((name, verdict, observed.replace("|", "\\|"), note.replace("|", "\\|")))
        print(f"{verdict:10s} {name:34s} {observed}")

    summary = ", ".join(f"{k}: {v}" for k, v in sorted(counts.items()))
    print(f"\nOAuth2 {a.mode}: {len(tools)} tools — {summary}")
    if a.out:
        with open(a.out, "w") as f:
            f.write(f"OAuth2 {a.mode}: {len(tools)} tools — {summary}\n\n")
            f.write("| Tool | Verdict | Observed | Note |\n|---|---|---|---|\n")
            for r in rows:
                f.write("| `{}` | {} | {} | {} |\n".format(*r))
    sys.exit(1 if counts.get("FAIL") else 0)


if __name__ == "__main__":
    main()
