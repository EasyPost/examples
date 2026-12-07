<?php

$client = new \EasyPost\EasyPostClient('EASYPOST_API_KEY');

// Or use the shipment returned by Create a Shipment
$shipment = $client->shipment->create([
    'to_address' => ['id' => 'adr_...'],
    'from_address' => ['id' => 'adr_...'],
    'parcel' => ['id' => 'prcl_...'],
]);

// Create already returns rates, so buy from that response without a retrieve
$boughtShipment = $client->shipment->buy(
    $shipment->id,
    [
        'rate' => $shipment->lowestRate(),
        'end_shipper_id' => 'es_...'
    ]
);

echo $boughtShipment;
