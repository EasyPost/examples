require 'easypost'

client = EasyPost::Client.new(api_key: 'EASYPOST_API_KEY')

batch = client.batch.create(
  shipments: [
    { id: 'shp_...' },
    { id: 'shp_...' },
  ],
)

puts batch

# or create with full shipment details so the batch can be bought

batch = client.batch.create(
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
)

puts batch
