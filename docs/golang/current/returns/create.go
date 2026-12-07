package example

import (
	"fmt"

	"github.com/EasyPost/easypost-go/v6"
)

func create() {
	client := easypost.New("EASYPOST_API_KEY")

	toAddress := &easypost.Address{ID: "adr_..."}
	fromAddress := &easypost.Address{ID: "adr_..."}
	parcel := &easypost.Parcel{ID: "prcl_..."}

	shipment, _ := client.CreateShipment(
		&easypost.Shipment{
			ToAddress:   fromAddress,
			FromAddress: toAddress,
			Parcel:      parcel,
			IsReturn:    true,
		},
	)

	fmt.Println(shipment)
}
