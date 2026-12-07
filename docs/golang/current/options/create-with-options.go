package example

import (
	"fmt"

	"github.com/EasyPost/easypost-go/v6"
)

func createWithOptions() {
	client := easypost.New("EASYPOST_API_KEY")

	toAddress := &easypost.Address{ID: "adr_..."}
	fromAddress := &easypost.Address{ID: "adr_..."}
	parcel := &easypost.Parcel{ID: "prcl_..."}

	shipment, _ := client.CreateShipment(
		&easypost.Shipment{
			ToAddress:   toAddress,
			FromAddress: fromAddress,
			Parcel:      parcel,
			Options: &easypost.ShipmentOptions{
				PrintCustom1: "Custom label message",
			},
		},
	)

	fmt.Println(shipment)
}
