# frozen_string_literal: true

require 'easypost'

client = EasyPost::Client.new(api_key: 'EASYPOST_API_KEY')

shipment = client.shipment.buy_luma(
  'shp_...',
  ruleset_name: 'ruleset_...',
  planned_ship_date: '2025-07-16',
  deliver_by_date: '2025-07-18',
)

puts shipment
