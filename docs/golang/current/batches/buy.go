package example

import (
	"fmt"

	"github.com/EasyPost/easypost-go/v6"
)

func buy() {
	client := easypost.New("EASYPOST_API_KEY")

	batch, _ := client.BuyBatch("batch_...")

	fmt.Println(batch)
}
