<?php

$client = new \EasyPost\EasyPostClient('EASYPOST_API_KEY');

// Use the following, or the shipment returned by Create a Shipment
$shipment = $client->shipment->create([
    'to_address' => ['id' => 'adr_...'],
    'from_address' => ['id' => 'adr_...'],
    'parcel' => ['id' => 'prcl_...'],
]);

$boughtShipment = $client->shipment->buy(
    $shipment->id,
    [
        'rate' => $shipment->lowestRate(),
        'insurance' => 249.99
    ]
);

echo $boughtShipment;
