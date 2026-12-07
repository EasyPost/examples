package example

import (
	"fmt"

	"github.com/EasyPost/easypost-go/v6"
)

func buy() {
	client := easypost.New("EASYPOST_API_KEY")

	lumaRequest := &easypost.LumaRequest{
		Shipment:        easypost.Shipment{ID: "shp_..."},
		RulesetName:     "ruleset_...",
		PlannedShipDate: "2025-07-21",
		DeliverByDate:   "2025-07-25",
		PersistLabel:    false,
	}

	shipment, _ := client.BuyLumaShipment("shp_...", lumaRequest)

	fmt.Println(shipment)
}
