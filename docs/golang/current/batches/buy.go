package example

import (
	"fmt"

	"github.com/EasyPost/easypost-go/v6"
)

func buy() {
	client := easypost.New("EASYPOST_API_KEY")

	// Buy only after the batch state is created (a webhook Event is sent then)
	batch, _ := client.BuyBatch("batch_...")

	fmt.Println(batch)
}
