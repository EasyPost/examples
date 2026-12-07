const EasyPostClient = require('@easypost/api');

const client = new EasyPostClient('EASYPOST_API_KEY');

(async () => {
  let batch = await client.Batch.create({
    shipments: [{ id: 'shp_...' }, { id: 'shp_...' }],
  });

  // or create with full shipment details so the batch can be bought

  batch = await client.Batch.create({
    shipments: [
      {
        from_address: { id: 'adr_...' },
        to_address: { id: 'adr_...' },
        parcel: { id: 'prcl_...' },
        service: 'GroundAdvantage',
        carrier: 'USPS',
        carrier_accounts: ['ca_...'],
      },
    ],
  });

  console.log(batch);
})();
