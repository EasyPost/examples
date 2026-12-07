# Buy only after the batch state is created (a webhook Event is sent then)
curl -X POST https://api.easypost.com/v2/batches/batch_.../buy \
  -u "EASYPOST_API_KEY":
