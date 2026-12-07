require 'easypost'

client = EasyPost::Client.new(api_key: 'EASYPOST_API_KEY')

# Buy only after the batch state is created (a webhook Event is sent then)
batch = client.batch.buy('batch_...')

puts batch
