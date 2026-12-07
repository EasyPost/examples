<?php

$client = new \EasyPost\EasyPostClient('EASYPOST_API_KEY');

// Buy only after the batch state is created (a webhook Event is sent then)
$batch = $client->batch->buy('batch_...');

echo $batch;
