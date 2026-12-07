import easypost

client = easypost.EasyPostClient("EASYPOST_API_KEY")

updated_user = client.user.update("user_...", recharge_threshold="50.00")

print(updated_user)
