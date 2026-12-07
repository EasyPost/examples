import easypost

client = easypost.EasyPostClient("EASYPOST_API_KEY")

# Use the following, or the shipment returned by Create a Shipment
shipment = client.shipment.create(
    to_address={"id": "adr_..."},
    from_address={"id": "adr_..."},
    parcel={"id": "prcl_..."},
)

bought_shipment = client.shipment.buy(
    shipment.id,
    rate=shipment.lowest_rate(),
    end_shipper_id="es_...",
)

print(bought_shipment)
