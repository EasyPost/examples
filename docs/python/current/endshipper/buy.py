import easypost

client = easypost.EasyPostClient("EASYPOST_API_KEY")

# Or use the shipment returned by Create a Shipment
shipment = client.shipment.create(
    to_address={"id": "adr_..."},
    from_address={"id": "adr_..."},
    parcel={"id": "prcl_..."},
)

# Create already returns rates, so buy from that response without a retrieve
bought_shipment = client.shipment.buy(
    shipment.id,
    rate=shipment.lowest_rate(),
    end_shipper_id="es_...",
)

print(bought_shipment)
