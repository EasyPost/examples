package example

import (
	"fmt"

	"github.com/EasyPost/easypost-go/v6"
)

func create() {
	client := easypost.New("EASYPOST_API_KEY")

	shipment := &easypost.Shipment{ID: "shp_..."}

	batch, _ := client.CreateBatch(shipment)

	fmt.Println(batch)

	// or create with full shipment details so the batch can be bought

	batch, _ = client.CreateBatch(
		&easypost.Shipment{
			FromAddress: &easypost.Address{
				ID: "adr_...",
			},
			ToAddress: &easypost.Address{
				ID: "adr_...",
			},
			Parcel: &easypost.Parcel{
				ID: "prcl_...",
			},
			Service:           "GroundAdvantage",
			Carrier:           "USPS",
			CarrierAccountIDs: []string{"ca_..."},
		},
	)

	fmt.Println(batch)
}
