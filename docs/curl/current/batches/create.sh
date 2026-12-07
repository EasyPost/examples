curl -X POST https://api.easypost.com/v2/batches \
  -u "EASYPOST_API_KEY": \
  -H 'Content-Type: application/json' \
  -d '{
    "batch": {
      "shipments": [
        {
          "id": "shp_..."
        },
        {
          "id": "shp_..."
        }
      ]
    }
  }'

# or create with full shipment details so the batch can be bought
curl -X POST https://api.easypost.com/v2/batches \
  -u "EASYPOST_API_KEY": \
  -H 'Content-Type: application/json' \
  -d '{
    "batch": {
      "shipments": [
        {
          "from_address": {"id": "adr_..."},
          "to_address": {"id": "adr_..."},
          "parcel": {"id": "prcl_..."},
          "service": "GroundAdvantage",
          "carrier": "USPS",
          "carrier_accounts": ["ca_..."]
        }
      ]
    }
  }'
