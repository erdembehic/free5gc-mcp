# free5gc-mcp — Kullanım Kılavuzu

Yapılandırma tablosu, güvenlik modeli ve tool referansının tamamı [README.md](../README.md) içinde. Bu belge pratik kullanım içindir; örnek çıktılar free5gc v4.3.0'a karşı alınmıştır. İngilizce sürüm: [usage.md](usage.md).

## Çalıştırma

Tek binary bütün NF'leri sunar. Hangi NF'lerin `<NF>_BASE_URL`'si verilmişse yalnız onlar açılır; tek bir URL verirseniz NF başına bir sunucu elde edersiniz.

```bash
export MCP_AUTH_TOKEN=$(openssl rand -hex 32)
make image
docker run --rm -p 127.0.0.1:8000:8000 -e MCP_AUTH_TOKEN \
  -e NRF_BASE_URL=http://127.0.0.10:8000 -e AMF_BASE_URL=http://127.0.0.18:8000 \
  free5gc-mcp:1.2.0
```

Docker Compose: `deploy/compose/.env.example` dosyasını `.env` olarak kopyalayıp doldurun, ardından `docker compose up --build`.

Kubernetes (minikube, towards5gs chart):

```bash
make deploy-minikube
kubectl -n free5gc-mcp get secret free5gc-mcp-auth -o jsonpath='{.data.token}' | base64 -d
kubectl label namespace <istemci-ns> free5gc-mcp/access=allowed     # NetworkPolicy
kubectl -n free5gc-mcp port-forward svc/free5gc-mcp 8000:8000
```

## İstek deseni

```bash
mcp() {  # mcp <tool> '<json-args>'
  curl -s -X POST "${MCP_URL:-http://127.0.0.1:8000}/mcp" \
    -H "Authorization: Bearer $MCP_AUTH_TOKEN" \
    -H "Content-Type: application/json" -H "Accept: application/json, text/event-stream" \
    -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/call\",\"params\":{\"name\":\"$1\",\"arguments\":$2}}"
}
```

- `GET /health` token istemez: `{"nfs":["AMF","NRF"],"server":"free5gc-mcp","status":"healthy","version":"1.2.0"}`
- `/mcp` token'sız ya da yanlış token'la `401` döner.
- Hazır bir koleksiyon: `MCP_AUTH_TOKEN=... scripts/mcp-curl.sh [nrf|amf|udm|...]`

## Hata formatı

```json
{"error":true,"code":"AMF_API_ERROR","status":404,"detail":"CONTEXT_NOT_FOUND",
 "endpoint":"/namf-oam/v1/registered-ue-context/imsi-208930000000001","method":"GET"}
```

`status: 0` yanıt alınamadığı anlamına gelir (bağlantı, TLS, OAuth2 token, 10 MiB sınırı). `INVALID_ARGUMENT`, zorunlu argümanın eksik olduğunu gösterir; bu durumda NF çağrılmaz. Path argümanları escape edilir:

```bash
mcp nrf_nf_instance_get '{"nf_instance_id":"?nf-type=AMF"}'
# {"code":"NRF_API_ERROR","detail":"UNSPECIFIED","endpoint":"/nnrf-nfm/v1/nf-instances/%3Fnf-type=AMF",...,"status":404}
```

## Salt-okunur mod

`MCP_READ_ONLY=true` durum değiştiren 13 tool'u kaydetmez: `amf_ue_context_release`, `ausf_ue_auth_initiate`, `bsf_pcf_binding_delete`, `bsf_pcf_ue_binding_delete`, `chf_charging_data_release`, `chf_charging_data_update`, `nef_pfd_transaction_delete`, `nef_ti_subscription_delete`, `nrf_nf_instance_deregister`, `nssf_nssai_availability_delete`, `pcf_app_session_delete`, `pcf_sm_policy_delete`, `smf_sm_context_release`. Kubernetes base'de açıktır, minikube overlay'i kapatır.

## OAuth2

free5gc varsayılan olarak `oauth: true` ile gelir; NF'ler NRF token'ı olmayan çağrıları 401 ile reddeder. Yapılacaklar:

1. NRF'ye bir AF kaydedin: `PUT /nnrf-nfm/v1/nf-instances/$ID` gövdesi `{"nfInstanceId":"$ID","nfType":"AF","nfStatus":"REGISTERED"}`.
2. NRF sertifika dizinine `af_$ID.pem` koyun (URI SAN `urn:uuid:$ID`).
3. MCP ortamına `OAUTH_ENABLED=true`, `OAUTH_NF_INSTANCE_ID=$ID` ekleyin.

Bu adımlar `test/e2e/start-core.sh` içinde otomatik yapılır; örnek olarak oradan bakabilirsiniz. OAuth2 açıkken `pcf_am_policy_get` kullanılamaz: PCF `npcf-oam`'ı ilan edemediği için NRF token vermez.

## Örnekler (abone `imsi-208930000000001`, PLMN 208/93)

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
# yazma: yeni 5G-AKA vektörü üretir, abonenin SQN'ini ilerletir
```

UDM SDM tool'larında `plmn_id` verin; free5gc veriyi PLMN'e göre arar, yoksa `DATA_NOT_FOUND` döner.

## Uçtan uca test

```bash
make e2e-images FREE5GC_DIR=/path/to/free5gc   # NF submodule'leriyle birlikte free5gc checkout
make e2e                                       # minikube; raporlar test/e2e/out/
```

## Bilinen sınırlar

- towards5gs chart'ı free5gc v3.0.x çalıştırır; bazı servisler eski API sürümlerinde olduğu için 41 tool'dan 20'si orada `404 page not found` alır.
- UPF için tool yok; go-upf'in yönetim API'si yoktur.
- free5gc'de 501 dönen işlemler için tool yoktur; liste README'deki "Not exposed" bölümünde.
