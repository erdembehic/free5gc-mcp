#!/bin/sh
# Starts the free5gc NFs with the stock config (127.0.0.x addresses inside the pod).
# F5GC_OAUTH=true enables NRF OAuth2 and registers AF_ID as an OAuth2 consumer with a certificate.
set -eu
cd /free5gc

if [ "${F5GC_OAUTH:-false}" = "true" ]; then
  sed -i 's/^\(    oauth:\).*/\1 true/' config/nrfcfg.yaml
  openssl req -x509 -newkey rsa:2048 -nodes -keyout /tmp/af.key -days 30 -subj "/CN=AF" \
    -addext "subjectAltName=URI:urn:uuid:${AF_ID},DNS:AF" -out "cert/af_${AF_ID}.pem" 2>/dev/null
else
  sed -i 's/^\(    oauth:\).*/\1 false/' config/nrfcfg.yaml
fi

until curl -s -o /dev/null --max-time 1 http://127.0.0.1:27017; do sleep 1; done

./bin/nrf -c config/nrfcfg.yaml &
until curl -s -o /dev/null http://127.0.0.10:8000/nnrf-nfm/v1/; do sleep 1; done

if [ "${F5GC_OAUTH:-false}" = "true" ]; then
  curl -s -o /dev/null -w "AF ${AF_ID} registered: %{http_code}\n" -X PUT -H "Content-Type: application/json" \
    "http://127.0.0.10:8000/nnrf-nfm/v1/nf-instances/${AF_ID}" \
    -d "{\"nfInstanceId\":\"${AF_ID}\",\"nfType\":\"AF\",\"nfStatus\":\"REGISTERED\",\"ipv4Addresses\":[\"127.0.0.99\"]}"
fi

for nf in amf smf udr pcf udm nssf ausf chf nef bsf; do
  ./bin/$nf -c config/${nf}cfg.yaml &
  sleep 1
done
echo "free5gc core started (oauth=${F5GC_OAUTH:-false})"
wait
