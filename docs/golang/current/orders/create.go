package example

import (
	"fmt"

	"github.com/EasyPost/easypost-go/v6"
)

func create() {
	client := easypost.New("EASYPOST_API_KEY")

	toAddress := &easypost.Address{ID: "adr_..."}
	fromAddress := &easypost.Address{ID: "adr_..."}
	firstShipment := &easypost.Shipment{
		Parcel: &easypost.Parcel{
			Weight: 10.2,
		},
	}
	secondShipment := &easypost.Shipment{
		Parcel: &easypost.Parcel{
			PredefinedPackage: "FedExBox",
			Weight:            17.5,
		},
	}

	order, _ := client.CreateOrder(
		&easypost.Order{
			ToAddress:   toAddress,
			FromAddress: fromAddress,
			Shipments: []*easypost.Shipment{
				firstShipment,
				secondShipment,
			},
		},
	)

	fmt.Println(order)
}
