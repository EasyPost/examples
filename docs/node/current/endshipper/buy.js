const EasyPostClient = require('@easypost/api');

const client = new EasyPostClient('EASYPOST_API_KEY');

(async () => {
  // Or use the shipment returned by Create a Shipment
  const shipment = await client.Shipment.create({
    to_address: { id: 'adr_...' },
    from_address: { id: 'adr_...' },
    parcel: { id: 'prcl_...' },
  });

  // Create already returns rates, so buy from that response without a retrieve
  const boughtShipment = await client.Shipment.buy(
    shipment.id,
    shipment.lowestRate(),
    null,
    'es_...',
  );

  console.log(boughtShipment);
})();
