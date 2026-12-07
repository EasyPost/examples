package example

import (
	"fmt"

	"github.com/EasyPost/easypost-go/v6"
)

func addShipments() {
	client := easypost.New("EASYPOST_API_KEY")

	shipment := &easypost.Shipment{ID: "shp_..."}

	batch, _ := client.AddShipmentsToBatch("batch_...", shipment)

	fmt.Println(batch)
}
