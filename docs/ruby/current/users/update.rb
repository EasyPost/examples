require 'easypost'

client = EasyPost::Client.new(api_key: 'EASYPOST_API_KEY')

user = client.user.update('user_...', recharge_amount: '50.00')

puts user
