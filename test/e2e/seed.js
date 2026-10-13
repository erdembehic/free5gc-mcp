// Test subscriber imsi-208930000000001 (PLMN 208/93) for the MCP end-to-end test.
const ue = "imsi-208930000000001", plmn = "20893";
const snssai = { sst: 1, sd: "010203" };
const upsert = (coll, doc) => db.getCollection(coll).replaceOne({ ueId: ue }, doc, { upsert: true });
upsert("subscriptionData.provisionedData.amData", {
  ueId: ue, servingPlmnId: plmn, gpsis: ["msisdn-0900000000"],
  subscribedUeAmbr: { uplink: "1 Gbps", downlink: "2 Gbps" },
  nssai: { defaultSingleNssais: [snssai] },
});
upsert("subscriptionData.provisionedData.smData", {
  ueId: ue, servingPlmnId: plmn, singleNssai: snssai,
  dnnConfigurations: { internet: {
    pduSessionTypes: { defaultSessionType: "IPV4", allowedSessionTypes: ["IPV4"] },
    sscModes: { defaultSscMode: "SSC_MODE_1", allowedSscModes: ["SSC_MODE_1"] },
    "5gQosProfile": { "5qi": 9, arp: { priorityLevel: 8, preemptCap: "", preemptVuln: "" }, priorityLevel: 8 },
    sessionAmbr: { uplink: "1 Gbps", downlink: "2 Gbps" },
  } },
});
upsert("subscriptionData.provisionedData.smfSelectionSubscriptionData", {
  ueId: ue, servingPlmnId: plmn, subscribedSnssaiInfos: { "01010203": { dnnInfos: [{ dnn: "internet" }] } },
});
upsert("subscriptionData.authenticationData.authenticationSubscription", {
  ueId: ue, authenticationMethod: "5G_AKA",
  encPermanentKey: "8baf473f2f8fd09487cccbd7097c6862", encOpcKey: "8e27b6af0e692e750f32667a3b14605d",
  sequenceNumber: { sqn: "000000000023", sqnScheme: "NON_TIME_BASED", lastIndexes: { ausf: 0 } },
  authenticationManagementField: "8000",
});
upsert("policyData.ues.amData", { ueId: ue, subscCats: ["free5gc"] });
print("seeded " + ue);
