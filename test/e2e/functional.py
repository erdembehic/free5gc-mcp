#!/usr/bin/env python3
"""Functional test: creates real resources in the free5gc core and checks that the tools act on them.

e2e.py proves that every tool reaches its free5gc handler; most of them can only get a
"not found" answer there because the test core has no UE. This test first creates the
resource a tool reads or deletes (NF profile, UECM registrations, PCF AM/SM policies and an
application session, BSF bindings, NSSAI availability, NEF traffic influence and PFDs,
converged charging data, UDR policy data) directly over the SBI from inside the core pod,
then calls the tool and requires a successful answer with the expected content. Delete and
release tools are followed by a read that must now fail.

Tools that need a UE attached through a gNB (AMF UE contexts, N1N2 messages, SMF SM
contexts) cannot be covered without a RAN simulator and are reported as SKIP.

Run with NRF OAuth2 disabled, after run.sh (or with the core deployed and seeded):
  functional.py --url http://127.0.0.1:19900/mcp --token TOKEN [--namespace free5gc-e2e] [--out report.md]
"""
import argparse
import json
import re
import subprocess
import sys
import urllib.request
import uuid

SUPI = "imsi-208930000000001"
PLMN = {"mcc": "208", "mnc": "93"}
SNSSAI = {"sst": 1, "sd": "010203"}
UE_IP = "10.60.0.1"
AF_ID = "af-functional"
APP_ID = "app-functional"
NSSF_AMF_ID = "469de254-2fe5-4ca0-8381-af3f500af77c"  # amfList entry in the stock nssfcfg.yaml

NRF, AMF, SMF, UDM, UDR = "127.0.0.10", "127.0.0.18", "127.0.0.2", "127.0.0.3", "127.0.0.4"
PCF, NEF, BSF, NSSF, CHF = "127.0.0.7", "127.0.0.5", "127.0.0.15", "127.0.0.31", "127.0.0.113"

SKIP = {
    "amf_ue_list": "needs a UE registered through a gNB",
    "amf_ue_get": "needs a UE registered through a gNB",
    "amf_ue_context_get": "needs a UE registered through a gNB",
    "amf_ue_context_release": "needs a UE registered through a gNB",
    "amf_n1n2_message_status_get": "needs a UE and an N1N2 transfer",
    "smf_ue_pdu_session_info_get": "needs a PDU session (gNB, UE and UPF)",
    "smf_sm_context_release": "needs a PDU session (gNB, UE and UPF)",
}


class Runner:
    def __init__(self, url, token, namespace):
        self.url, self.token, self.ns = url, token, namespace
        self.results = []  # (tool, verdict, detail)

    # --- free5gc SBI, called from inside the core pod (127.0.0.x addresses) ---
    def sbi(self, method, host, path, body=None):
        cmd = ["kubectl", "-n", self.ns, "exec", "deploy/free5gc-core", "-c", "core", "--",
               "curl", "-s", "-i", "-X", method, f"http://{host}:8000{path}"]
        if body is not None:
            cmd += ["-H", "Content-Type: application/json", "-d", json.dumps(body)]
        out = subprocess.run(cmd, capture_output=True, text=True, check=True).stdout
        head, _, payload = out.replace("\r\n", "\n").partition("\n\n")
        status = int(head.split()[1]) if head.startswith("HTTP/") else 0
        loc = re.search(r"^Location:\s*(\S+)", head, re.I | re.M)
        if status >= 300:
            raise RuntimeError(f"seed {method} {path} -> {status} {payload[:200]}")
        return status, (loc.group(1) if loc else ""), payload

    def mongo(self, script):
        subprocess.run(["kubectl", "-n", self.ns, "exec", "deploy/free5gc-core", "-c", "mongo", "--",
                        "mongosh", "--quiet", "free5gc", "--eval", script], check=True, capture_output=True)

    # --- MCP ---
    def call(self, tool, args):
        req = {"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": tool, "arguments": args}}
        r = urllib.request.Request(self.url, data=json.dumps(req).encode(), method="POST", headers={
            "Authorization": "Bearer " + self.token, "Content-Type": "application/json",
            "Accept": "application/json, text/event-stream"})
        with urllib.request.urlopen(r, timeout=30) as resp:
            body = resp.read().decode()
        if body.startswith("event:") or body.startswith("data:"):
            body = next(line[5:] for line in body.splitlines() if line.startswith("data:"))
        res = json.loads(body)["result"]
        return bool(res.get("isError")), res["content"][0]["text"]

    def expect(self, tool, args, contains=None, error=False):
        """Calls a tool; it must succeed (and contain `contains`) or, with error=True, fail."""
        try:
            is_err, text = self.call(tool, args)
        except Exception as exc:  # noqa: BLE001 - reported as a failure
            self.results.append((tool, "FAIL", f"call failed: {exc}"))
            return None
        ok = is_err if error else (not is_err and (contains is None or contains in text))
        what = "error as expected" if error else "ok"
        detail = (what + ": " if ok else "") + text.replace("\n", " ")[:110]
        self.results.append((tool, "PASS" if ok else "FAIL", detail))
        return text

    def step(self, name, fn):
        try:
            fn()
        except Exception as exc:  # noqa: BLE001 - a broken seed fails the tools of that step
            self.results.append((name, "FAIL", f"seed failed: {exc}"))


def run(r: Runner):
    # NRF: register a throw-away AF profile, read it, deregister it, read again.
    def nrf():
        nf_id = str(uuid.uuid4())
        r.sbi("PUT", NRF, f"/nnrf-nfm/v1/nf-instances/{nf_id}",
              {"nfInstanceId": nf_id, "nfType": "AF", "nfStatus": "REGISTERED", "ipv4Addresses": ["127.0.0.98"]})
        r.expect("nrf_nf_instance_get", {"nf_instance_id": nf_id}, contains=nf_id)
        r.expect("nrf_nf_instances_list", {"nf_type": "AF"}, contains=nf_id)
        r.expect("nrf_nf_discover", {"target_nf_type": "UDM", "requester_nf_type": "AMF"}, contains='"UDM"')
        r.expect("nrf_nf_instance_deregister", {"nf_instance_id": nf_id})
        r.results.append(("nrf_nf_instance_deregister (verify)", *verify(r, "nrf_nf_instance_get",
                                                                         {"nf_instance_id": nf_id})))
    r.step("nrf", nrf)

    # UDM UECM: AMF and SMF registrations for the subscriber.
    def uecm():
        r.sbi("PUT", UDM, f"/nudm-uecm/v1/{SUPI}/registrations/amf-3gpp-access", {
            "amfInstanceId": str(uuid.uuid4()), "deregCallbackUri": f"http://{AMF}:8000/dereg",
            "guami": {"plmnId": PLMN, "amfId": "cafe00"}, "ratType": "NR"})
        r.expect("udm_amf_3gpp_registration_get", {"ue_id": SUPI}, contains="amfInstanceId")
        r.sbi("PUT", UDM, f"/nudm-uecm/v1/{SUPI}/registrations/smf-registrations/1", {
            "smfInstanceId": str(uuid.uuid4()), "pduSessionId": 1, "singleNssai": SNSSAI,
            "dnn": "internet", "plmnId": PLMN})
        r.expect("udm_ue_context_in_smf_get", {"supi": SUPI}, contains="pduSessions")
        r.expect("udr_smf_registrations_get", {"ue_id": SUPI, "serving_plmn_id": "20893"}, contains="smfInstanceId")
    r.step("uecm", uecm)

    # PCF AM policy association (the PCF reads the UE's AM policy data from the UDR).
    def am_policy():
        _, loc, _ = r.sbi("POST", PCF, "/npcf-am-policy-control/v1/policies", {
            "notificationUri": f"http://{AMF}:8000/am-policy", "supi": SUPI, "suppFeat": "",
            "servingPlmn": PLMN, "accessType": "3GPP_ACCESS", "ratType": "NR"})
        pol_id = loc.rstrip("/").rsplit("/", 1)[-1]
        r.expect("pcf_am_policy_association_get", {"pol_asso_id": pol_id})  # free5gc answers 200 {}
        r.expect("pcf_am_policy_get", {"supi": SUPI}, contains=pol_id)
    r.step("am_policy", am_policy)

    # PCF SM policy + application session on the UE address, BSF binding created by the PCF.
    def sm_policy():
        r.mongo(f'db.getCollection("policyData.ues.smData").replaceOne({{ueId:"{SUPI}"}},'
                f'{{ueId:"{SUPI}",smPolicySnssaiData:{{"01010203":{{snssai:{{sst:1,sd:"010203"}},'
                f'smPolicyDnnData:{{internet:{{dnn:"internet"}}}}}}}}}},{{upsert:true}})')
        r.mongo(f'db.getCollection("policyData.ues.uePolicySet").replaceOne({{ueId:"{SUPI}"}},'
                f'{{ueId:"{SUPI}",subscCats:["free5gc"],uePolicySections:{{}},upsis:["1"]}},{{upsert:true}})')
        r.expect("udr_ue_sm_policy_data_get", {"ue_id": SUPI, "snssai": json.dumps(SNSSAI), "dnn": "internet"},
                 contains="smPolicySnssaiData")
        r.expect("udr_ue_policy_set_get", {"ue_id": SUPI}, contains="subscCats")
        _, loc, _ = r.sbi("POST", PCF, "/npcf-smpolicycontrol/v1/sm-policies", {
            "supi": SUPI, "pduSessionId": 1, "pduSessionType": "IPV4", "dnn": "internet",
            "notificationUri": f"http://{SMF}:8000/sm-policy", "sliceInfo": SNSSAI, "ipv4Address": UE_IP,
            "servingNetwork": PLMN, "ratType": "NR", "accessType": "3GPP_ACCESS",
            "subsSessAmbr": {"uplink": "1 Gbps", "downlink": "2 Gbps"},
            "subsDefQos": {"5qi": 9, "arp": {"priorityLevel": 8, "preemptCap": "NOT_PREEMPT",
                                             "preemptVuln": "NOT_PREEMPTABLE"}, "priorityLevel": 8}})
        sm_id = loc.rstrip("/").rsplit("/", 1)[-1]
        r.expect("pcf_sm_policy_get", {"sm_policy_id": sm_id}, contains="policy")
        _, loc, _ = r.sbi("POST", PCF, "/npcf-policyauthorization/v1/app-sessions", {"ascReqData": {
            "notifUri": "http://127.0.0.99:8000/app-session", "suppFeat": "0", "ueIpv4": UE_IP,
            "dnn": "internet", "sliceInfo": SNSSAI, "medComponents": {"1": {
                "medCompN": 1, "fStatus": "ENABLED", "medType": "AUDIO", "marBwDl": "64 Kbps", "marBwUl": "64 Kbps",
                "medSubComps": {"1": {"fNum": 1, "fStatus": "ENABLED",
                                      "fDescs": ["permit out 17 from 8.8.8.8 to 10.60.0.1 5000"]}}}}}})
        app_id = loc.rstrip("/").rsplit("/", 1)[-1]
        r.expect("pcf_app_session_get", {"app_session_id": app_id}, contains="ascReqData")
        r.expect("pcf_app_session_delete", {"app_session_id": app_id, "body": {}})
        r.results.append(("pcf_app_session_delete (verify)",
                          *verify(r, "pcf_app_session_get", {"app_session_id": app_id})))
        r.expect("pcf_sm_policy_delete", {"sm_policy_id": sm_id, "body": {}})
        r.results.append(("pcf_sm_policy_delete (verify)", *verify(r, "pcf_sm_policy_get", {"sm_policy_id": sm_id})))
    r.step("sm_policy", sm_policy)

    # BSF: session binding and UE binding.
    def bsf():
        _, loc, _ = r.sbi("POST", BSF, "/nbsf-management/v1/pcfBindings", {
            "supi": SUPI, "dnn": "internet", "snssai": SNSSAI, "ipv4Addr": "10.60.0.77",
            "pcfFqdn": "pcf.free5gc.org", "pcfIpEndPoints": [{"ipv4Address": PCF, "port": 8000}]})
        bid = loc.rstrip("/").rsplit("/", 1)[-1]
        r.expect("bsf_pcf_bindings_list", {"ipv4_addr": "10.60.0.77"}, contains="10.60.0.77")
        r.expect("bsf_pcf_binding_get", {"binding_id": bid}, contains="10.60.0.77")
        r.expect("bsf_pcf_binding_delete", {"binding_id": bid})
        r.results.append(("bsf_pcf_binding_delete (verify)", *verify(r, "bsf_pcf_binding_get", {"binding_id": bid})))
        _, loc, _ = r.sbi("POST", BSF, "/nbsf-management/v1/pcf-ue-bindings", {
            "supi": SUPI, "pcfForUeFqdn": "pcf.free5gc.org",
            "pcfForUeIpEndPoints": [{"ipv4Address": PCF, "port": 8000}]})
        uid = loc.rstrip("/").rsplit("/", 1)[-1]
        r.expect("bsf_pcf_ue_bindings_list", {"supi": SUPI}, contains="pcfForUeFqdn")
        r.expect("bsf_pcf_ue_binding_delete", {"binding_id": uid})
    r.step("bsf", bsf)

    # NSSF: NSSAI availability of a configured AMF.
    def nssf():
        r.sbi("PUT", NSSF, f"/nnssf-nssaiavailability/v1/nssai-availability/{NSSF_AMF_ID}", {
            "supportedNssaiAvailabilityData": [{"tai": {"plmnId": PLMN, "tac": "000001"},
                                                "supportedSnssaiList": [SNSSAI]}]})
        r.expect("nssf_nssai_availability_delete", {"nf_id": NSSF_AMF_ID})
        # The stock NSSF answers {} for this query (no slice restrictions configured).
        r.expect("nssf_network_slice_info_get", {
            "nf_type": "AMF", "nf_id": NSSF_AMF_ID, "home_plmn_id": json.dumps(PLMN),
            "slice_info_for_registration": json.dumps({"subscribedNssai": [
                {"subscribedSnssai": SNSSAI, "defaultIndication": True}]})})
    r.step("nssf", nssf)

    # NEF: traffic influence for any UE (stored in the UDR) and a PFD transaction (stored in the UDR).
    def nef():
        _, loc, _ = r.sbi("POST", NEF, f"/3gpp-traffic-influence/v1/{AF_ID}/subscriptions", {
            "afServiceId": "svc", "dnn": "internet", "snssai": SNSSAI, "anyUeInd": True,
            "notificationDestination": "http://127.0.0.99:8000/ti",
            "trafficFilters": [{"flowId": 1, "flowDescriptions": ["permit out ip from 10.60.0.1 to 8.8.8.8"]}],
            "trafficRoutes": [{"dnai": "mec"}]})
        sub_id = loc.rstrip("/").rsplit("/", 1)[-1]
        r.expect("nef_ti_subscriptions_list", {"af_id": AF_ID}, contains="trafficRoutes")
        r.expect("nef_ti_subscription_get", {"af_id": AF_ID, "sub_id": sub_id}, contains="trafficRoutes")
        r.expect("udr_influence_data_list", {"supis": SUPI}, contains="mec")
        _, _, payload = r.sbi("POST", NEF, f"/3gpp-pfd-management/v1/{AF_ID}/transactions", {"pfdDatas": {APP_ID: {
            "externalAppId": APP_ID, "pfds": {"pfd1": {"pfdId": "pfd1",
                                                     "flowDescriptions": ["permit in ip from 10.68.28.39 80 to any"]}}}}})
        trans_id = json.loads(payload)["self"].rstrip("/").rsplit("/", 1)[-1]  # NEF sets no Location header
        r.expect("nef_pfd_transactions_list", {"scs_as_id": AF_ID}, contains=APP_ID)
        r.expect("nef_pfd_transaction_get", {"scs_as_id": AF_ID, "trans_id": trans_id}, contains=APP_ID)
        r.expect("nef_pfd_applications_list", {}, contains=APP_ID)
        r.expect("nef_pfd_application_get", {"app_id": APP_ID}, contains="pfd1")
        r.expect("udr_pfds_list", {}, contains=APP_ID)
        r.expect("udr_pfd_get", {"app_id": APP_ID}, contains="pfd1")
        r.expect("nef_pfd_transaction_delete", {"scs_as_id": AF_ID, "trans_id": trans_id})
        r.results.append(("nef_pfd_transaction_delete (verify)",
                          *verify(r, "nef_pfd_transaction_get", {"scs_as_id": AF_ID, "trans_id": trans_id})))
        r.expect("nef_ti_subscription_delete", {"af_id": AF_ID, "sub_id": sub_id})
        r.results.append(("nef_ti_subscription_delete (verify)",
                          *verify(r, "nef_ti_subscription_get", {"af_id": AF_ID, "sub_id": sub_id})))
    r.step("nef", nef)

    # CHF: open a converged charging session, update it, release it.
    def chf():
        req = {"subscriberIdentifier": SUPI, "nfConsumerIdentification": {
            "nodeFunctionality": "SMF", "nFName": "SMF", "nFIPv4Address": SMF},
            "invocationTimeStamp": "2026-12-12T10:00:00Z", "invocationSequenceNumber": 1,
            "notifyUri": f"http://{SMF}:8000/chf",
            "multipleUnitUsage": [{"ratingGroup": 1, "requestedUnit": {"totalVolume": 1000}}],
            "pDUSessionChargingInformation": {"chargingId": 1, "pduSessionInformation": {
                "pduSessionID": 1, "networkSlicingInfo": {"sNSSAI": SNSSAI}, "dnnId": "internet",
                "servingNetworkFunctionID": {"servingNetworkFunctionInformation": {"nodeFunctionality": "SMF"}}}}}
        _, loc, _ = r.sbi("POST", CHF, "/nchf-convergedcharging/v3/chargingdata", req)
        ref = loc.rstrip("/").rsplit("/", 1)[-1]
        r.expect("chf_charging_data_update", {"charging_data_ref": ref,
                                              "body": {**req, "invocationSequenceNumber": 2}})
        r.expect("chf_charging_data_release", {"charging_data_ref": ref,
                                               "body": {**req, "invocationSequenceNumber": 3}})
    r.step("chf", chf)

    # Read tools whose data comes from the seeded subscriber or the stock configuration.
    plmn = json.dumps(PLMN)
    for tool, args, contains in [
        ("udm_am_data_get", {"supi": SUPI, "plmn_id": plmn}, "subscribedUeAmbr"),
        ("udm_sm_data_get", {"supi": SUPI, "plmn_id": plmn, "single_nssai": json.dumps(SNSSAI), "dnn": "internet"},
         "dnnConfigurations"),
        ("udm_nssai_get", {"supi": SUPI, "plmn_id": plmn}, "defaultSingleNssais"),
        ("udm_smf_select_data_get", {"supi": SUPI, "plmn_id": plmn}, "subscribedSnssaiInfos"),
        ("udm_subscriber_data_get", {"supi": SUPI, "dataset_names": "AM,SMF_SEL", "plmn_id": plmn}, "amData"),
        ("udr_am_subscription_data_get", {"ue_id": SUPI, "serving_plmn_id": "20893"}, "subscribedUeAmbr"),
        ("udr_sm_subscription_data_get", {"ue_id": SUPI, "serving_plmn_id": "20893"}, "dnnConfigurations"),
        ("udr_provisioned_data_get", {"ue_id": SUPI, "serving_plmn_id": "20893"}, "amData"),
        ("udr_auth_subscription_get", {"ue_id": SUPI, "serving_plmn_id": "20893"}, "5G_AKA"),
        ("udr_ue_am_policy_data_get", {"ue_id": SUPI}, "subscCats"),
        ("udr_bdt_policy_data_list", {}, None),
        ("smf_user_plane_info_get", {}, "upNodes"),
        ("smf_up_nodes_links_list", {}, "upNodes"),
        ("ausf_ue_auth_initiate", {"supi_or_suci": SUPI,
                                   "serving_network_name": "5G:mnc093.mcc208.3gppnetwork.org"}, "5G_AKA"),
    ]:
        r.expect(tool, args, contains=contains)

    for tool, why in SKIP.items():
        r.results.append((tool, "SKIP", why))


def verify(r, tool, args):
    """After a delete: the read must now fail."""
    is_err, text = r.call(tool, args)
    return ("PASS", "gone: " + text[:100]) if is_err else ("FAIL", "still present: " + text[:100])


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--url", required=True)
    ap.add_argument("--token", required=True)
    ap.add_argument("--namespace", default="free5gc-e2e")
    ap.add_argument("--out")
    a = ap.parse_args()

    r = Runner(a.url, a.token, a.namespace)
    run(r)

    counts = {}
    for _, v, _ in r.results:
        counts[v] = counts.get(v, 0) + 1
    tools = {t.split(" ")[0] for t, v, _ in r.results if v != "SKIP" and not t.endswith(")") and "_" in t}
    summary = (f"Functional: {len(r.results)} checks — " + ", ".join(f"{k}: {counts[k]}" for k in sorted(counts))
               + f" — {len(tools)} tools exercised on real resources, {len(SKIP)} skipped")
    lines = [summary, "", "| Check | Verdict | Detail |", "|---|---|---|"]
    for t, v, d in r.results:
        lines.append(f"| `{t}` | {v} | {d.replace('|', '/')} |")
    for t, v, d in r.results:
        print(f"{v:5}  {t:42} {d[:90]}")
    print("\n" + summary)
    if a.out:
        with open(a.out, "w") as f:
            f.write("\n".join(lines) + "\n")
    sys.exit(1 if counts.get("FAIL") else 0)


if __name__ == "__main__":
    main()
