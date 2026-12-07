require 'easypost'

client = EasyPost::Client.new(api_key: 'EASYPOST_API_KEY')

# Use the following, or the shipment returned by Create a Shipment
shipment = client.shipment.create(
  to_address: { id: 'adr_...' },
  from_address: { id: 'adr_...' },
  parcel: { id: 'prcl_...' },
)

bought_shipment = client.shipment.buy(
  shipment.id,
  rate: shipment.lowest_rate,
  insurance: '249.99',
)

puts bought_shipment
