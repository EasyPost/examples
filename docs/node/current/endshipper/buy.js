const EasyPostClient = require('@easypost/api');

const client = new EasyPostClient('EASYPOST_API_KEY');

(async () => {
  // Use the following, or the shipment returned by Create a Shipment
  const shipment = await client.Shipment.create({
    to_address: { id: 'adr_...' },
    from_address: { id: 'adr_...' },
    parcel: { id: 'prcl_...' },
  });

  const boughtShipment = await client.Shipment.buy(
    shipment.id,
    shipment.lowestRate(),
    null,
    'es_...',
  );

  console.log(boughtShipment);
})();
