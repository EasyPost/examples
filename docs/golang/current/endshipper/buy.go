package example

import (
	"fmt"

	"github.com/EasyPost/easypost-go/v6"
)

func buy() {
	client := easypost.New("EASYPOST_API_KEY")

	// Use the following, or the shipment returned by Create a Shipment
	shipment, _ := client.CreateShipment(
		&easypost.Shipment{
			ToAddress: &easypost.Address{
				ID: "adr_...",
			},
			FromAddress: &easypost.Address{
				ID: "adr_...",
			},
			Parcel: &easypost.Parcel{
				ID: "prcl_...",
			},
		},
	)

	rate, _ := client.LowestShipmentRate(shipment)

	shipment, _ = client.BuyShipmentWithEndShipper(shipment.ID, &rate, "0", "es_...")

	fmt.Println(shipment)
}
