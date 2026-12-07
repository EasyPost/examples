const EasyPostClient = require('@easypost/api');

const client = new EasyPostClient('EASYPOST_API_KEY');

(async () => {
  // Buy only after the batch state is created (a webhook Event is sent then)
  const batch = await client.Batch.buy('batch_...');

  console.log(batch);
})();
